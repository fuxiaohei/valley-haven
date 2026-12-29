package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
)

const (
	edgeFogBand     = float32(14)
	edgeFogStrength = float32(0.55)
)

// sceneState bundles one season side's per-frame shading inputs. The main
// scene, each side of a season crossfade and the asset preview all write the
// same uniform layout from it, so the lighting, precipitation and atmosphere
// samples can never drift apart.
type sceneState struct {
	light      environment.DayLighting
	precip     [4]float32
	atmosphere [4]float32
	// wind is the packed scene.wind uniform (main axis X/Z, base strength,
	// gust phase seed). windState keeps the full CPU wind for precipitation
	// and falling particles; both sides of a transition share the axis,
	// gust seed and local turn while each season side samples its own
	// weather-boosted strength.
	wind      [4]float32
	windState environment.Wind
	// night is the appended 0.2.5 vec4: sunset window progress, sunrise
	// window progress, rainy-night warmth and star visibility. life carries
	// the resolved ambient-life weights for this season side (birds,
	// butterflies, fireflies); the build-preview rule already lives in them.
	night [4]float32
	life  environment.AmbientLife
	// aerial is the 0.2.3 aerial-perspective gate (1 = on). Zero keeps the
	// pre-0.2.3 baseline for previews and the art-review effects-off fixture.
	aerial float32
}

func (r *Renderer) writeSceneWithLight(dev *gpu.Device, buf *gpu.Buffer, elapsed float32, res *mapResources, fade float32, st sceneState, fogStart float32) {
	var data [sceneUniformSize]byte
	put4 := func(off int, x, y, z, w float32) {
		binary.LittleEndian.PutUint32(data[off+0:], math.Float32bits(x))
		binary.LittleEndian.PutUint32(data[off+4:], math.Float32bits(y))
		binary.LittleEndian.PutUint32(data[off+8:], math.Float32bits(z))
		binary.LittleEndian.PutUint32(data[off+12:], math.Float32bits(w))
	}
	light := st.light
	tune := effectiveSdanTuning(r.sdan, r.sdanSet)
	sunIntensity := light.SunIntensity * tune.SunScale
	ambient := [3]float32{light.Ambient[0] * tune.AmbientScale, light.Ambient[1] * tune.AmbientScale, light.Ambient[2] * tune.AmbientScale}
	put4(0, light.SunDir[0], light.SunDir[1], light.SunDir[2], sunIntensity) // sun_dir.w = direct light intensity
	// Pre-scale the direct light colour by intensity once per frame so every
	// terrain/water/prop fragment avoids the redundant per-fragment multiply.
	// scene.sun_dir.w stays for the shadow-mask light fade/uniform contract.
	put4(16, light.SunColor[0]*sunIntensity, light.SunColor[1]*sunIntensity, light.SunColor[2]*sunIntensity, 0)
	// ambient.rgb holds the already-combined linear ambient vector; alpha = 1.
	put4(32, ambient[0], ambient[1], ambient[2], 1.0)
	sky := mesh.SRGBLinear(light.Sky)
	put4(48, sky.X, sky.Y, sky.Z, light.FogRate) // sky/fog color (linear) + fog rate
	put4(64, elapsed, res.waterY, res.riverX, res.riverZ)
	// fade.z carries the camera-target fog start so the focal ground stays
	// clear while far ridges dissolve into cool haze; fade.w gates the folded
	// directional shadow sampling in the terrain shader.
	dirFlag := float32(0)
	if r.ShadowLayers().Dir {
		dirFlag = 1
	}
	put4(80, fade, float32(res.season), fogStart, dirFlag)
	put4(96, light.ShadowTint[0], light.ShadowTint[1], light.ShadowTint[2], light.ShadowOpacity)
	// Precompute the linear haze/fog reference mix once per frame (was three
	// srgb_to_linear pow() calls in every terrain/water/prop fragment).
	haze := mesh.SRGBLinear([3]float32{0.62, 0.72, 0.72})
	fogR := sky.X + (haze.X-sky.X)*0.35
	fogG := sky.Y + (haze.Y-sky.Y)*0.35
	fogB := sky.Z + (haze.Z-sky.Z)*0.35
	put4(112, fogR, fogG, fogB, 0)
	// Layout vector: world half extent, height cells, edge fog band (m), edge
	// fog strength. The shaders derive span, stride and height texel mapping.
	layout := res.params.Layout()
	put4(128, layout.Half, float32(layout.Cells), edgeFogBand, edgeFogStrength)
	// Daylight-only directional shadow weight; moonlight keeps lighting and
	// contact shadows but draws zero directional coverage. y gates the 0.2.3
	// extra aerial perspective: 1 in the live scene, 0 for previews and the
	// art-review effects-off fixture (the zero-value sceneState).
	put4(144, light.DayShadow, st.aerial, st.windState.LocalTurn, 0)
	// Surface response: current rain/snow intensity, accumulated wetness and
	// fresh snow (0..1). Never part of the shadow cache key or map revision.
	put4(160, st.precip[0], st.precip[1], st.precip[2], st.precip[3])
	// 0.2.3 air: cloud-shadow field offset X/Z, peak direct-light reduction,
	// low-valley fog strength. Presentation only: never in the shadow-mask
	// cache key, map revision or any generation input.
	put4(176, st.atmosphere[0], st.atmosphere[1], st.atmosphere[2], st.atmosphere[3])
	// 0.2.4 wind: fixed main axis X/Z, base strength, gust phase seed.
	// day_shadow.z carries the slow local deflection angle in radians so the
	// shaders and CPU particle helpers consume the same direction.
	put4(192, st.wind[0], st.wind[1], st.wind[2], st.wind[3])
	// 0.2.5 night: sunset/dawn window progress, rainy-night amber weight and
	// star visibility. Presentation only; never in the shadow cache key,
	// map revision or any generation input.
	put4(208, st.night[0], st.night[1], st.night[2], st.night[3])
	dev.WriteBuffer(buf, 0, data[:])
}

// packSceneSurface builds the scene.surface vec4: current rain intensity,
// current snow intensity, ground wetness and fresh snow. Precipitation comes
// from WeatherState.Precip/PrecipIntensity (not the HUD icon thresholds).
func packSceneSurface(w environment.WeatherState, s environment.SurfaceState) [4]float32 {
	var rain, snow float32
	switch w.Precip {
	case environment.PrecipitationRain:
		rain = w.PrecipIntensity
	case environment.PrecipitationSnow:
		snow = w.PrecipIntensity
	}
	return [4]float32{clamp01F32(rain), clamp01F32(snow), clamp01F32(s.Wetness), clamp01F32(s.FreshSnow)}
}

func clamp01F32(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// packSceneAtmosphere builds scene.atmosphere: cloud-shadow offset X/Z, the
// peak direct-light reduction (0..0.30) and low-valley fog strength 0..1.
func packSceneAtmosphere(a environment.Atmosphere) [4]float32 {
	return [4]float32{
		a.CloudOffsetX,
		a.CloudOffsetZ,
		clamp01F32(a.CloudShadow),
		clamp01F32(a.LowFog),
	}
}

// packSceneNight builds scene.night: sunset-window progress, sunrise-window
// progress, rainy-night warmth and star visibility, all clamped 0..1.
func packSceneNight(l environment.AmbientLife) [4]float32 {
	return [4]float32{
		clamp01F32(l.WindowDusk),
		clamp01F32(l.WindowDawn),
		clamp01F32(l.RainWarm),
		clamp01F32(l.Starlight),
	}
}

// packSceneWind builds scene.wind: fixed main axis X/Z, base strength and
// gust phase seed. The slow local turn rides in day_shadow.z.
func packSceneWind(w environment.Wind) [4]float32 {
	return [4]float32{
		w.AxisX,
		w.AxisZ,
		clamp01F32(w.Strength),
		clamp01F32(w.GustSeed),
	}
}

// previewSceneState builds the asset-preview shading inputs. The preview
// keeps the old fixed light and zero precipitation/atmosphere (its old
// writeScene wrapper default), so it never receives cloud shadows or fog.
func previewSceneState(tod float32, season int) sceneState {
	return sceneState{light: environment.LightingAt(tod, season)}
}

// writeScene evaluates one season's lighting for the asset preview and any
// caller that only has a time-of-day; the main Draw path precomputes light
// once and calls writeSceneWithLight so uniform, clear and shadow keys share
// the same sample.
func (r *Renderer) writeScene(dev *gpu.Device, buf *gpu.Buffer, elapsed float32, res *mapResources, fade, tod, fogStart float32) {
	r.writeSceneWithLight(dev, buf, elapsed, res, fade, previewSceneState(tod, res.season), fogStart)
}

// BeginTransition keeps the currently uploaded map GPU resources alive when
// the next map revision arrives, so Draw can crossfade from it to the new map.
func (r *Renderer) BeginTransition() {
	if r != nil {
		r.keepPreviousOnUpload = true
	}
}

// CancelTransition clears a pending transition request without touching the
// currently uploaded map.
func (r *Renderer) CancelTransition() {
	if r != nil {
		r.keepPreviousOnUpload = false
	}
}

// writeShadowMaskMapping updates the world-space orthographic mask rectangle
// for the current camera before any mask/receiver pass runs this frame.
func (r *Renderer) writeShadowMaskMapping(dev *gpu.Device, cam *scene3d.Camera, w, h int, worldHalf float32) {
	if dev == nil || r.shadowMaskBuf == nil {
		return
	}
	m := r.shadowMaskMappingFor(cam, float32(w), float32(h), worldHalf)
	if r.shadowMapWrittenValid && r.shadowMapWritten == m {
		return
	}
	var data [16]byte
	binary.LittleEndian.PutUint32(data[0:], math.Float32bits(m.CenterX))
	binary.LittleEndian.PutUint32(data[4:], math.Float32bits(m.CenterZ))
	binary.LittleEndian.PutUint32(data[8:], math.Float32bits(m.Half))
	binary.LittleEndian.PutUint32(data[12:], 0)
	dev.WriteBuffer(r.shadowMaskBuf, 0, data[:])
	r.shadowMapWritten = m
	r.shadowMapWrittenValid = true
}

// renderShadowMask rasterises directional caster silhouettes into the
// view-fitted world-space mask targets for slot 0/1. Large casters go into
// the main mask; fence posts go into a higher-resolution mask so their thin
// silhouettes stay crisp. Both passes have no depth attachment and blend
// coverage with MAX, so overlaps keep the strongest single coverage.
func (r *Renderer) renderShadowMask(frame *gpu.Frame, res *mapResources, sceneGroup *gpu.BindGroup, slot int, light environment.DayLighting) error {
	if !r.ShadowLayers().Dir || r.shadowMaskPipe == nil || !r.shadowMaskPipe.Valid() ||
		r.shadowPatchVB == nil || r.shadowPatchIB == nil || r.shadowMaskMapBG == nil ||
		slot < 0 || slot >= len(r.shadowMaskTargets) || r.shadowMaskTargets[slot] == nil || r.shadowPostMaskTargets[slot] == nil {
		return nil
	}
	if res == nil {
		return nil
	}
	key := r.shadowMaskKeyFor(res, light)
	if r.shadowMaskCache[slot].valid && r.shadowMaskCache[slot].key == key {
		return nil
	}
	// Clear and redraw both masks: a scene without fence posts (e.g. the
	// title-screen backdrop or forest camera) must not leave stale or
	// uninitialised post-mask texels sampled as full coverage.
	r.perf.shadowMaskRenders.Add(1)
	if err := r.drawShadowMaskPass(frame, sceneGroup, r.shadowMaskTargets[slot], "valley.shadow_mask", [3]shadowMaskBatch{
		{res.shadows, res.shadowCount, r.shadowTreePipe},
		{res.smallShadows, res.smallShadowCount, r.shadowSmallPipe},
		{res.buildingShadows, res.buildingShadowCount, r.shadowRoofPipe},
	}); err != nil {
		return err
	}
	if err := r.drawShadowMaskPass(frame, sceneGroup, r.shadowPostMaskTargets[slot], "valley.shadow_post_mask", [3]shadowMaskBatch{
		{res.postShadows, res.postShadowCount, r.shadowPostPipe},
	}); err != nil {
		return err
	}
	r.shadowMaskCache[slot] = shadowMaskCacheEntry{valid: true, key: key}
	return nil
}

// shadowMaskBatch is one instance buffer drawn into a shadow mask target.
type shadowMaskBatch struct {
	buf   *render3d.InstanceBuffer
	count uint32
	pipe  *gpu.Pipeline
}

// drawShadowMaskPass clears rt and rasterises up to three instance batches.
// It takes the batch list by value so the per-frame mask path allocates
// nothing.
func (r *Renderer) drawShadowMaskPass(frame *gpu.Frame, sceneGroup *gpu.BindGroup, rt *gpu.RenderTarget, label string, batches [3]shadowMaskBatch) error {
	pass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label: label,
		ColorAttachments: []gpu.ColorAttachment{{
			Texture:    rt.Color,
			LoadOp:     gpu.LoadClear,
			StoreOp:    gpu.StoreStore,
			ClearColor: core.RGBA(0, 0),
		}},
	})
	if pass == nil {
		return errors.New("valley: begin shadow mask pass failed")
	}
	pass.SetBindGroup(0, r.camBuf.BindGroup())
	pass.SetBindGroup(1, sceneGroup)
	pass.SetBindGroup(2, r.shadowMaskMapBG)
	pass.SetVertexBuffer(0, r.shadowPatchVB, 0)
	pass.SetIndexBuffer(r.shadowPatchIB, gpu.IndexUint32, 0)
	var activePipe *gpu.Pipeline
	for _, b := range batches {
		if b.buf == nil || !b.buf.Valid() || b.count == 0 {
			continue
		}
		pipe := b.pipe
		if pipe == nil || !pipe.Valid() {
			pipe = r.shadowMaskPipe
		}
		if pipe != activePipe {
			pass.SetPipeline(pipe)
			activePipe = pipe
		}
		pass.SetVertexBuffer(1, b.buf.Buffer(), 0)
		pass.DrawIndexedInstanced(r.shadowPatchIndices, b.count, 0, 0, 0)
		r.countDraw(int(r.shadowPatchIndices/3)*int(b.count), int(b.count))
	}
	pass.End()
	return nil
}

func (r *Renderer) drawScene(pass *gpu.RenderPass, res *mapResources, sceneGroup, maskBG *gpu.BindGroup, frustum math3d.Frustum, precip precipDraw) {
	layers := r.ShadowLayers()
	// Terrain (opaque, writes depth). It also samples the directional shadow
	// masks at each visible terrain fragment and writes coverage into the scene
	// alpha channel, replacing the previous second terrain-mesh receiver pass.
	if res.terrainMesh != nil && res.terrainMesh.Valid() && res.albedo.valid() && r.terrainPipe != nil && r.terrainPipe.Valid() {
		shadeBG := res.shadeBG
		if !layers.Shade || shadeBG == nil {
			shadeBG = r.shadeOffBG
		}
		pass.SetPipeline(r.terrainPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		if maskBG != nil {
			pass.SetBindGroup(2, maskBG)
		}
		pass.SetBindGroup(3, shadeBG)
		res.terrainMesh.Draw(pass)
		r.countDraw(int(res.terrainMesh.Triangles()), 0)
	}
	// Water (opaque, depth-tested against the terrain).
	waterPipe := r.waterPipelineForSeason(res.season)
	if res.waterMesh != nil && res.waterMesh.Valid() && res.waterBG != nil && res.waterBG.Valid() && waterPipe != nil && waterPipe.Valid() {
		pass.SetPipeline(waterPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		pass.SetBindGroup(2, res.waterBG)
		res.waterMesh.Draw(pass)
		r.countDraw(int(res.waterMesh.Triangles()), 0)
	}
	// 0.1.6 contact layer: static terrain-conforming foot darkening, drawn
	// under the moving projection so the two can be toggled per the shadow
	// layer switch without rebuilding anything. Natural prop feet and
	// structure feet live in separate meshes so building LOD switches only
	// refresh the small structure half; both write the same MAX alpha mask.
	if layers.Contact && r.contactPipe != nil && r.contactPipe.Valid() &&
		(res.contactNatural != nil || res.contactStructure != nil) &&
		res.heightBG != nil && res.heightBG.Valid() {
		pass.SetPipeline(r.contactPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		pass.SetBindGroup(2, res.heightBG)
		if res.contactNatural != nil && res.contactNatural.Valid() {
			res.contactNatural.Draw(pass)
			r.countDraw(int(res.contactNatural.Triangles()), 0)
		}
		if res.contactStructure != nil && res.contactStructure.Valid() {
			res.contactStructure.Draw(pass)
			r.countDraw(int(res.contactStructure.Triangles()), 0)
		}
	}
	// Apply the MAX-accumulated shadow/contact coverage over the ground and
	// restore opaque alpha for the props pass.
	if r.shadowApplyPipe != nil && r.shadowApplyPipe.Valid() {
		pass.SetPipeline(r.shadowApplyPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		pass.Draw(3, 0)
		r.countDraw(1, 0)
	}
	// Instanced props: pick the material-folded pipeline per natural slot and
	// per custom batch, binding only when the pipeline actually changes.
	if r.propsPipe != nil && r.propsPipe.Valid() {
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		var activePipe *gpu.Pipeline
		setPropsPipe := func(p *gpu.Pipeline) {
			if p == nil || !p.Valid() {
				p = r.propsPipe
			}
			if p != activePipe {
				pass.SetPipeline(p)
				activePipe = p
			}
		}
		for i := range r.propMeshes {
			if i >= len(res.instances) || res.instances[i] == nil || res.instCounts[i] == 0 {
				continue
			}
			pm := &r.propMeshes[i]
			if pm.vb == nil || pm.ib == nil || !pm.vb.Valid() || !pm.ib.Valid() {
				continue
			}
			setPropsPipe(r.propsPipelineForSlot(i))
			pass.SetVertexBuffer(0, pm.vb, 0)
			pass.SetVertexBuffer(1, res.instances[i].Buffer(), 0)
			pass.SetIndexBuffer(pm.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(pm.indexCount, res.instCounts[i], 0, 0, 0)
			r.countDraw(int(pm.indexCount/3)*int(res.instCounts[i]), int(res.instCounts[i]))
		}
		for _, cp := range res.custom {
			if cp == nil || cp.count == 0 || cp.vb == nil || cp.ib == nil || cp.instances == nil || cp.instances.Buffer() == nil {
				continue
			}
			if !cp.vb.Valid() || !cp.ib.Valid() {
				continue
			}
			if !cp.bounds.Empty() && !frustum.IntersectsAABB(cp.bounds) {
				continue
			}
			setPropsPipe(r.propsPipelineForMode(cp.mode))
			pass.SetVertexBuffer(0, cp.vb, 0)
			pass.SetVertexBuffer(1, cp.instances.Buffer(), 0)
			pass.SetIndexBuffer(cp.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(cp.indexCount, cp.count, 0, 0, 0)
			r.countDraw(int(cp.indexCount/3)*int(cp.count), int(cp.count))
		}
		for _, cp := range res.buildings {
			if cp == nil || cp.count == 0 || cp.vb == nil || cp.ib == nil || cp.instances == nil || cp.instances.Buffer() == nil {
				continue
			}
			if !cp.vb.Valid() || !cp.ib.Valid() {
				continue
			}
			if !cp.bounds.Empty() && !frustum.IntersectsAABB(cp.bounds) {
				continue
			}
			setPropsPipe(r.propsPipelineForMode(cp.mode))
			pass.SetVertexBuffer(0, cp.vb, 0)
			pass.SetVertexBuffer(1, cp.instances.Buffer(), 0)
			pass.SetIndexBuffer(cp.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(cp.indexCount, cp.count, 0, 0, 0)
			r.countDraw(int(cp.indexCount/3)*int(cp.count), int(cp.count))
		}
	}
	// 0.2.4 seasonal petals/leaves draw after opaque vegetation and before
	// precipitation. They are depth-tested against roofs/trees/terrain, still
	// inside the scene pass so post/season compositing covers them exactly once.
	r.drawFalling(pass, sceneGroup, res, precip)
	// 0.2.5 ambient life (fireflies, birds, butterflies) shares one transparent
	// instanced batch between opaque vegetation and precipitation.
	r.drawAmbientLife(pass, sceneGroup, res, precip)
	// Nearby rain/snow particles draw after opaque geometry, still inside the
	// scene pass so depth occludes them behind roofs/terrain and the existing
	// post/season-composite path handles them exactly once.
	r.drawPrecipitation(pass, sceneGroup, res, precip)
}

func (r *Renderer) postAvailable() bool {
	return !r.postGradeDisabled && r.postPipe != nil && r.postPipe.Valid() && r.compositeVB != nil && r.compositeVB.Valid()
}

// SetPostGradeEnabled is a test/art-fixture switch for the 0.1.9 same-frame
// grade comparison. Production code never calls it; the zero value is enabled.
func (r *Renderer) SetPostGradeEnabled(enabled bool) {
	r.postGradeDisabled = !enabled
}

// PostGradeEnabled reports whether the single fullscreen grade is active.
func (r *Renderer) PostGradeEnabled() bool {
	return !r.postGradeDisabled && r.postPipe != nil && r.postPipe.Valid()
}

func (r *Renderer) ensurePostTarget(w, h int) error {
	if r.postRT != nil && r.postW == w && r.postH == h && r.postBG != nil {
		return nil
	}
	r.closePostTarget()
	rt, err := r.dev.CreateRenderTarget(r.cx, gpu.RenderTargetDesc{
		Label:       "valley.post.scene",
		Width:       uint32(w),
		Height:      uint32(h),
		ColorFormat: r.dev.SurfaceFormat(),
		DepthFormat: DepthFormat,
		SampleCount: r.samples,
		Retained:    true,
	})
	if err != nil {
		return fmt.Errorf("post scene target: %w", err)
	}
	color := rt.Color
	if rt.Resolve != nil {
		color = rt.Resolve
	}
	bg, err := r.dev.CreateBindGroupDesc(r.cx, gpu.BindGroupDesc{
		Label:  "valley.post_bind",
		Layout: r.texLayout,
		Entries: []gpu.BindGroupEntry{
			{Binding: 0, Texture: color},
			{Binding: 1, Sampler: r.sampler.Sampler()},
		},
	})
	if err != nil {
		_ = rt.Close()
		return fmt.Errorf("post bind group: %w", err)
	}
	r.postRT = rt
	r.postBG = bg
	r.postW, r.postH = w, h
	r.resourceStats.postCreated.Add(1)
	log.Printf("renderer: created post target %dx%d", w, h)
	return nil
}

func (r *Renderer) drawPostPass(frame *gpu.Frame) error {
	if r.postBG == nil {
		return errors.New("valley: post bind group unavailable")
	}
	pass := frame.BeginRenderPass(gpu.RenderPassDesc{Label: "valley.post"})
	if pass == nil {
		return errors.New("valley: begin post pass failed")
	}
	pass.SetPipeline(r.postPipe)
	pass.SetBindGroup(0, r.sceneGroup)
	pass.SetBindGroup(1, r.postBG)
	pass.SetVertexBuffer(0, r.compositeVB, 0)
	pass.Draw(3, 0)
	r.countDraw(1, 0)
	pass.End()
	return nil
}

func (r *Renderer) ensureTransitionTargets(w, h int) error {
	if r.transW == w && r.transH == h && r.transOld != nil && r.transOld.Valid() && r.transNew != nil && r.transNew.Valid() && r.transBG != nil && r.transBG.Valid() {
		return nil
	}
	r.closeTransitionTargets()
	oldRT, err := r.dev.CreateRenderTarget(r.cx, gpu.RenderTargetDesc{
		Label:       "valley.transition.old",
		Width:       uint32(w),
		Height:      uint32(h),
		ColorFormat: r.dev.SurfaceFormat(),
		DepthFormat: DepthFormat,
		SampleCount: r.samples,
		Retained:    true,
	})
	if err != nil {
		return fmt.Errorf("transition old target: %w", err)
	}
	newRT, err := r.dev.CreateRenderTarget(r.cx, gpu.RenderTargetDesc{
		Label:       "valley.transition.new",
		Width:       uint32(w),
		Height:      uint32(h),
		ColorFormat: r.dev.SurfaceFormat(),
		DepthFormat: DepthFormat,
		SampleCount: r.samples,
		Retained:    true,
	})
	if err != nil {
		_ = oldRT.Close()
		return fmt.Errorf("transition new target: %w", err)
	}
	oldSample, newSample := oldRT.Color, newRT.Color
	if oldRT.Resolve != nil {
		oldSample = oldRT.Resolve
	}
	if newRT.Resolve != nil {
		newSample = newRT.Resolve
	}
	bg, err := r.dev.CreateBindGroupDesc(r.cx, gpu.BindGroupDesc{
		Label:  "valley.transition_bind",
		Layout: r.compositeLB,
		Entries: []gpu.BindGroupEntry{
			{Binding: 0, Texture: oldSample},
			{Binding: 1, Texture: newSample},
			{Binding: 2, Sampler: r.sampler.Sampler()},
		},
	})
	if err != nil {
		_ = oldRT.Close()
		_ = newRT.Close()
		return fmt.Errorf("transition bind group: %w", err)
	}
	r.transOld = oldRT
	r.transNew = newRT
	r.transBG = bg
	r.transW, r.transH = w, h
	r.resourceStats.transitionCreated.Add(1)
	log.Printf("renderer: created transition targets %dx%d", w, h)
	return nil
}

func (r *Renderer) drawTransition(frame *gpu.Frame, w, h int, elapsed, fade float32, previousState, currentState sceneState, cam *scene3d.Camera, hidePrecip, fallingOK, lowSpec bool, frustum math3d.Frustum, worldUS int64) error {
	if r.compositePipe == nil || !r.compositePipe.Valid() || r.compositeVB == nil || !r.compositeVB.Valid() {
		return errors.New("valley: transition composite pipeline unavailable")
	}
	if err := r.ensureTransitionTargets(w, h); err != nil {
		return err
	}
	usePost := r.postAvailable()
	if usePost {
		if err := r.ensurePostTarget(w, h); err != nil {
			return err
		}
	}
	// Each side clears with its own season sky and samples the shared
	// time-of-day with its own season lighting; the composite then blends
	// colors and backgrounds by the existing fade weight.
	clearOld := core.RGBA(previousState.light.ClearColor, 0)
	clearNew := core.RGBA(currentState.light.ClearColor, 0)
	clearMixed := core.RGBA(mixClearColor(previousState.light.ClearColor, currentState.light.ClearColor, fade), 0)
	// The fog start comes from the current camera focus and is reused for both
	// sides of the season crossfade.
	r.writeSceneWithLight(r.dev, r.prevSceneBuf, elapsed, &r.previous, 1, previousState, r.fogStart)
	r.writeSceneWithLight(r.dev, r.sceneBuf, elapsed, &r.current, fade, currentState, r.fogStart)
	if err := r.renderShadowMask(frame, &r.previous, r.prevSceneGroup, 0, previousState.light); err != nil {
		return err
	}
	if err := r.renderShadowMask(frame, &r.current, r.sceneGroup, 1, currentState.light); err != nil {
		return err
	}

	oldPass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label: "valley.transition.old",
		ColorAttachments: []gpu.ColorAttachment{{
			Texture:       r.transOld.Color,
			ResolveTarget: r.transOld.Resolve,
			LoadOp:        gpu.LoadClear,
			StoreOp:       gpu.StoreStore,
			ClearColor:    clearOld,
		}},
		DepthStencil: &gpu.DepthStencilAttachment{
			Texture:       r.transOld.Depth,
			DepthLoadOp:   gpu.LoadClear,
			DepthStoreOp:  gpu.StoreStore,
			ClearDepth:    1,
			StencilLoadOp: gpu.LoadClear,
		},
	})
	if oldPass == nil {
		return errors.New("valley: begin old transition pass failed")
	}
	r.drawScene(oldPass, &r.previous, r.prevSceneGroup, r.previous.terrainShadowBG[0], frustum, precipDraw{cam: cam, elapsed: elapsed, surface: previousState.precip, slot: 0, hide: hidePrecip, wind: previousState.windState, falling: fallingOK, lowSpec: lowSpec, life: previousState.life, worldUS: worldUS})
	oldPass.End()

	newPass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label: "valley.transition.new",
		ColorAttachments: []gpu.ColorAttachment{{
			Texture:       r.transNew.Color,
			ResolveTarget: r.transNew.Resolve,
			LoadOp:        gpu.LoadClear,
			StoreOp:       gpu.StoreStore,
			ClearColor:    clearNew,
		}},
		DepthStencil: &gpu.DepthStencilAttachment{
			Texture:       r.transNew.Depth,
			DepthLoadOp:   gpu.LoadClear,
			DepthStoreOp:  gpu.StoreStore,
			ClearDepth:    1,
			StencilLoadOp: gpu.LoadClear,
		},
	})
	if newPass == nil {
		return errors.New("valley: begin new transition pass failed")
	}
	r.drawScene(newPass, &r.current, r.sceneGroup, r.current.terrainShadowBG[1], frustum, precipDraw{cam: cam, elapsed: elapsed, surface: currentState.precip, slot: 1, hide: hidePrecip, wind: currentState.windState, falling: fallingOK, lowSpec: lowSpec, life: currentState.life, worldUS: worldUS})
	newPass.End()

	compAttachments := []gpu.ColorAttachment{{
		LoadOp:     gpu.LoadClear,
		StoreOp:    gpu.StoreStore,
		ClearColor: clearMixed,
	}}
	if usePost {
		compAttachments[0].Texture = r.postRT.Color
		compAttachments[0].ResolveTarget = r.postRT.Resolve
	}
	compPass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label:            "valley.transition.composite",
		ColorAttachments: compAttachments,
	})
	if compPass == nil {
		return errors.New("valley: begin composite pass failed")
	}
	compPass.SetPipeline(r.compositePipe)
	compPass.SetBindGroup(0, r.sceneGroup)
	compPass.SetBindGroup(1, r.transBG)
	compPass.SetVertexBuffer(0, r.compositeVB, 0)
	compPass.Draw(3, 0)
	r.countDraw(1, 0)
	compPass.End()
	if usePost {
		if err := r.drawPostPass(frame); err != nil {
			return err
		}
	}

	frame.Submit()
	r.frames++
	return nil
}

// mixClearColor blends two packed sRGB clear colors by the same fade weight
// used by the transition composite so background clears never lead the sky.
func mixClearColor(prev, next uint32, t float32) uint32 {
	if t <= 0 {
		return prev
	}
	if t >= 1 {
		return next
	}
	channel := func(shift uint) uint32 {
		a := float32((prev >> shift) & 0xff)
		b := float32((next >> shift) & 0xff)
		return uint32(a + (b-a)*t + 0.5)
	}
	return channel(16)<<16 | channel(8)<<8 | channel(0)
}

// FrameTime is the read-only world-time snapshot the app passes to Draw:
// accumulated game microseconds, the displayed map seed and an optional
// explicit weather override (developer env or sandbox hand selection). The
// renderer derives both time of day and automatic weather from it so the
// simulation clock, weather timeline and shaders always agree.
type FrameTime struct {
	WorldUS            int64
	Seed               uint64
	WeatherOverride    environment.WeatherKind
	HasWeatherOverride bool
	// HasManualSurface carries a sandbox hand-selection's surface origin so
	// wetness/snow ramp from the recorded snapshot toward the selected weather.
	// Developer env overrides leave it false and use the fixed steady surface.
	HasManualSurface bool
	ManualSurface    environment.ManualSurface
	// HidePrecip suppresses nearby particles for loading/title surfaces while
	// still rendering the map and its surface response. 0.2.5 also uses it to
	// turn off the whole new ambient-life/window-light set on those surfaces.
	HidePrecip bool
	// WindMode is the optional developer wind override. It is presentation
	// only (never saved): calm stops the new sway and horizontal drift, east
	// locks the main axis to +X and gust also pins the gust starting phase.
	WindMode environment.WindMode
	// FallingOff disables petals/leaves (VALLEYHAVEN_FALLING=off or a loading
	// surface). Title/loading also set HidePrecip, which suppresses falling
	// independently of this flag.
	FallingOff bool
	// LowSpec selects the smaller falling budget and shorter fade range. It
	// never lowers wind sway, which stays a shared scene response.
	LowSpec bool
	// FaunaMode is the optional VALLEYHAVEN_FAUNA developer filter: auto,
	// off, or one species class. It only filters which ambient-life classes
	// render; time, weather and placement rules still apply.
	FaunaMode environment.FaunaMode
	// NightMode is the optional VALLEYHAVEN_NIGHT override. Off removes only
	// the new window light and star/moon visibility for same-frame comparison.
	NightMode environment.NightMode
	// HideLife is the active-build-preview rule: the near-ground fauna
	// (butterflies, fireflies) fades out, while the sky bird flock keeps flying
	// and window light stays on. Presentation only.
	HideLife bool
}

func (t FrameTime) weatherAt(season int) environment.WeatherState {
	if t.HasWeatherOverride && environment.WeatherKindAllowed(t.WeatherOverride, season) {
		return environment.WeatherLocked(t.WeatherOverride)
	}
	return environment.WeatherAt(t.Seed, t.WorldUS, season)
}

// surfaceAt resolves the ground response for one side of a frame. Each
// season side validates its own weather kind, so a snow hand-lock fading into
// spring never freezes the previous side into a disallowed snow state.
func (t FrameTime) surfaceAt(season int) environment.SurfaceState {
	if t.HasManualSurface && t.HasWeatherOverride &&
		t.ManualSurface.Kind == t.WeatherOverride &&
		environment.WeatherKindAllowed(t.ManualSurface.Kind, season) {
		return environment.ManualSurfaceAt(t.ManualSurface, t.WorldUS, season)
	}
	if t.HasWeatherOverride && environment.WeatherKindAllowed(t.WeatherOverride, season) {
		return environment.SurfaceSteady(t.WeatherOverride)
	}
	return environment.SurfaceAt(t.Seed, t.WorldUS, season)
}

// atmosphereAt derives one season side's cloud shadow and low fog from the
// already-sampled weather and clear-sky LightingAt baseline. Each side of a
// season crossfade uses its own sunrise window and weather strengths while
// sharing the same world-time cloud position.
func (t FrameTime) atmosphereAt(season int, weather environment.WeatherState, base environment.DayLighting) environment.Atmosphere {
	return environment.AtmosphereAtMode(t.Seed, t.WorldUS, season, weather, base, t.WindMode)
}

// windAt derives the per-frame wind for one season side from the same seed,
// accumulated world time and already-sampled weather. Both sides of a
// crossfade share the fixed axis, slow local turn and gust seed while each
// weather side keeps its own base strength.
func (t FrameTime) windAt(weather environment.WeatherState) environment.Wind {
	return environment.WindAtMode(t.Seed, t.WorldUS, weather, t.WindMode)
}

// ambientLifeAt resolves one season side's ambient-life weights from the
// shared clock, season and weather, then applies the developer overrides.
// Night=off removes only window light/starlight; the fauna filter only
// removes classes and leaves time/weather/placement rules intact.
func (t FrameTime) ambientLifeAt(season int, weather environment.WeatherState) environment.AmbientLife {
	life := environment.AmbientLifeAt(t.Seed, t.WorldUS, season, weather)
	if t.NightMode == environment.NightModeOff {
		life.WindowDusk, life.WindowDawn, life.RainWarm, life.Starlight = 0, 0, 0, 0
	}
	if !t.FaunaMode.Allows(environment.FaunaBirds) {
		life.BirdActivity = 0
	}
	if !t.FaunaMode.Allows(environment.FaunaButterflies) {
		life.ButterflyActivity = 0
	}
	if !t.FaunaMode.Allows(environment.FaunaFireflies) {
		life.FireflyActivity = 0
	}
	// Title/loading reuse the existing HidePrecip flag for the whole 0.2.5
	// effect set (window light, stars and fauna stay exactly as 0.2.4 there).
	// An active build preview (HideLife) only fades the near-ground fauna
	// (butterflies + fireflies); the sky bird flock keeps flying, and window
	// light keeps working while the player chooses a site.
	if t.HidePrecip {
		return environment.AmbientLife{}
	}
	if t.HideLife {
		life.ButterflyActivity, life.FireflyActivity = 0, 0
	}
	return life
}

// SetAtmosphereFixture forces one atmosphere state for both season sides, or
// nil restores the state derived from the frame snapshot. A zero Atmosphere
// renders the pre-0.2.3 baseline: no cloud shadow, no low fog and no extra
// aerial perspective. Test/art-fixture switch only; production never calls it.
func (r *Renderer) SetAtmosphereFixture(a *environment.Atmosphere) {
	if a == nil {
		r.atmosphereFixture = nil
		return
	}
	copied := *a
	r.atmosphereFixture = &copied
}

// sceneStateAt combines one season side's light, precipitation and atmosphere
// into the shared uniform state. The atmosphere fixture, when set, replaces
// the computed values; its zero value also turns the aerial-perspective gate
// off so the baseline matches 0.2.2.
func (r *Renderer) sceneStateAt(ft FrameTime, season int, weather environment.WeatherState, surface environment.SurfaceState, base environment.DayLighting) sceneState {
	wind := ft.windAt(weather)
	life := ft.ambientLifeAt(season, weather)
	st := sceneState{
		light:     environment.ApplyWeather(base, weather),
		precip:    packSceneSurface(weather, surface),
		wind:      packSceneWind(wind),
		windState: wind,
		night:     packSceneNight(life),
		life:      life,
		aerial:    1,
	}
	if r.atmosphereFixture != nil {
		st.atmosphere = packSceneAtmosphere(*r.atmosphereFixture)
		if *r.atmosphereFixture == (environment.Atmosphere{}) {
			st.aerial = 0
		}
		return st
	}
	st.atmosphere = packSceneAtmosphere(ft.atmosphereAt(season, weather, base))
	return st
}

// Draw renders one frame of the valley. elapsed is the animation clock and m
// is the current generated map; rev lets the renderer avoid re-uploading the
// same map twice. fade < 1 blends from the previously uploaded map to m.
func (r *Renderer) Draw(frame *gpu.Frame, cam *scene3d.Camera, m *mapgen.Map, rev uint64, elapsed float32, fade float32, ft FrameTime) error {
	if r == nil || !r.ready || r.dev == nil || frame == nil || cam == nil || m == nil {
		return nil
	}
	dev := frame.Device()
	if dev == nil {
		return nil
	}
	w, h := frame.Size()
	if w <= 0 || h <= 0 {
		return nil
	}
	// Leaving the asset preview releases its preview-only GPU resources on
	// the next map frame rather than keeping them until the next preview
	// rebuild or renderer teardown. Reopening the preview rebuilds it once.
	if r.previewReady {
		r.closePreview()
	}
	r.width, r.height = w, h
	r.beginFrameWork()
	// Offscreen transition targets are size-specific; release stale ones as
	// soon as the surface size changes instead of waiting for the next season
	// crossfade. The next transition recreates them at the new size.
	if r.transW != 0 && (r.transW != w || r.transH != h) {
		r.closeTransitionTargets()
	}
	if r.uploadedRev != rev {
		fast := false
		if !r.keepPreviousOnUpload && !r.hasPrevious {
			fast = r.updateMap(dev, m, rev)
		}
		if !fast {
			if r.keepPreviousOnUpload && r.uploadedRev != 0 {
				r.resourceStats.previousClosed.Add(1)
				r.previous.close()
				r.previous = r.current
				r.current = mapResources{}
				r.hasPrevious = true
			} else {
				if r.hasPrevious {
					r.resourceStats.previousClosed.Add(1)
				}
				r.previous.close()
				r.previous = mapResources{}
				r.hasPrevious = false
				r.current.close()
				r.current = mapResources{}
			}
			r.keepPreviousOnUpload = false
			if err := r.uploadMap(dev, m, rev); err != nil {
				r.lastErr = err
				return err
			}
		}
	}
	if fade >= 1 && r.hasPrevious {
		r.resourceStats.previousClosed.Add(1)
		r.previous.close()
		r.hasPrevious = false
	}
	if err := r.updateNaturalLOD(dev, m, &r.current, cam, h); err != nil {
		r.lastErr = err
		log.Printf("natural lod update failed: rev=%d %v", rev, err)
	}
	if r.hasPrevious {
		if err := r.rebuildNaturalVisibility(dev, &r.previous, cam); err != nil {
			r.lastErr = err
			log.Printf("previous visibility update failed: rev=%d %v", rev, err)
		}
	}
	if err := r.updateBuildingLOD(dev, m, &r.current, cam, h); err != nil {
		r.lastErr = err
		log.Printf("building lod update failed: rev=%d %v", rev, err)
	}
	cam.SetViewport(float32(w), float32(h))
	// Eye-to-target distance + a clear zone: focal ground stays haze-free,
	// distant ridges and map edges fade into cool fog. The orbit target sits at
	// y≈1.5m; intersect the forward ray with that horizontal plane.
	fwd := cam.Forward()
	distToTarget := float32(60)
	if fwd.Y < -0.05 {
		d := (1.5 - cam.Pos.Y) / fwd.Y
		if d > 0 {
			distToTarget = d
		}
	}
	r.fogStart = distToTarget + 22
	frustum := cam.Frustum()
	worldUS := ft.WorldUS
	r.camBuf.WriteCamera(cam)
	r.writeShadowMaskMapping(dev, cam, w, h, r.current.params.Layout().Half)
	if err := r.ensureTerrainShadowBG(dev, &r.current); err != nil {
		r.lastErr = err
		return err
	}
	if r.hasPrevious {
		if err := r.ensureTerrainShadowBG(dev, &r.previous); err != nil {
			r.lastErr = err
			return err
		}
	}

	tod := environment.DayFraction(ft.WorldUS)
	currentWeather := ft.weatherAt(r.current.season)
	currentSurface := ft.surfaceAt(r.current.season)
	currentBase := environment.LightingAt(tod, r.current.season)
	currentState := r.sceneStateAt(ft, r.current.season, currentWeather, currentSurface, currentBase)
	currentLight := currentState.light
	currentPrecip := currentState.precip
	fallingOK := !ft.HidePrecip && !ft.FallingOff
	if fade < 1 && r.hasPrevious {
		previousWeather := ft.weatherAt(r.previous.season)
		previousSurface := ft.surfaceAt(r.previous.season)
		previousBase := environment.LightingAt(tod, r.previous.season)
		previousState := r.sceneStateAt(ft, r.previous.season, previousWeather, previousSurface, previousBase)
		if err := r.drawTransition(frame, w, h, elapsed, fade, previousState, currentState, cam, ft.HidePrecip, fallingOK, ft.LowSpec, frustum, ft.WorldUS); err == nil {
			return nil
		} else {
			r.lastErr = err
		}
	}

	r.writeSceneWithLight(dev, r.sceneBuf, elapsed, &r.current, 1, currentState, r.fogStart)
	if err := r.renderShadowMask(frame, &r.current, r.sceneGroup, 0, currentLight); err != nil {
		return err
	}
	if r.postAvailable() {
		if err := r.ensurePostTarget(w, h); err != nil {
			return err
		}
		rt := r.postRT
		pass := frame.BeginRenderPass(gpu.RenderPassDesc{
			Label: "valley.forward",
			ColorAttachments: []gpu.ColorAttachment{{
				Texture:       rt.Color,
				ResolveTarget: rt.Resolve,
				LoadOp:        gpu.LoadClear,
				StoreOp:       gpu.StoreStore,
				ClearColor:    core.RGBA(currentLight.ClearColor, 0),
			}},
			DepthStencil: &gpu.DepthStencilAttachment{
				Texture:       rt.Depth,
				DepthLoadOp:   gpu.LoadClear,
				DepthStoreOp:  gpu.StoreStore,
				ClearDepth:    1,
				StencilLoadOp: gpu.LoadClear,
			},
		})
		if pass == nil {
			return errors.New("valley: begin render pass failed")
		}
		r.drawScene(pass, &r.current, r.sceneGroup, r.current.terrainShadowBG[0], frustum, precipDraw{cam: cam, elapsed: elapsed, surface: currentPrecip, slot: 0, hide: ft.HidePrecip, wind: currentState.windState, falling: fallingOK, lowSpec: ft.LowSpec, life: currentState.life, worldUS: worldUS})
		pass.End()
		if err := r.drawPostPass(frame); err != nil {
			return err
		}
		frame.Submit()
		r.frames++
		return nil
	}
	pass := frame.BeginRenderPass(gpu.RenderPassDesc{Label: "valley.forward"})
	if pass == nil {
		return errors.New("valley: begin render pass failed")
	}
	pass.ClearColor(core.RGBA(currentLight.ClearColor, 0))
	pass.ClearDepth(1)
	r.drawScene(pass, &r.current, r.sceneGroup, r.current.terrainShadowBG[0], frustum, precipDraw{cam: cam, elapsed: elapsed, surface: currentPrecip, slot: 0, hide: ft.HidePrecip, wind: currentState.windState, falling: fallingOK, lowSpec: ft.LowSpec, life: currentState.life, worldUS: worldUS})
	pass.End()
	frame.Submit()
	r.frames++
	return nil
}
