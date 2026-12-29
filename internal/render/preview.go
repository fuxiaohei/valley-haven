package render

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/preview"
)

// previewTimeOfDay matches the valley's default late-morning key so the
// in-game vegetation is judged under the same light as the valley.
const previewTimeOfDay = float32(0.40)

func (r *Renderer) closePreview() {
	for _, b := range r.previewBatches {
		b.close()
	}
	r.previewBatches = nil
	for ai := range r.previewActors {
		r.previewActors[ai].close()
	}
	r.previewActors = nil
	for bi := range r.previewBuildings {
		for pi := range r.previewBuildings[bi].parts {
			r.previewBuildings[bi].parts[pi].close()
		}
	}
	r.previewBuildings = nil
	for si := range r.previewStates {
		r.previewStates[si].close()
	}
	r.previewStates = nil
	r.previewAnimTime = 0
	r.previewLastTime = 0
	r.previewHasTime = false
	r.previewReady = false
	r.previewKey = ""
	r.perf.previewSlots.Store(0)
}

// previewStagePart is the upload-facing shape shared by building stages and
// StateAsset stage parts. Both run on the same one-instance dynamic buffer
// path; only the sampling (building timeline vs. state progress) differs.
type previewStagePart struct {
	part animation.PartID
	mesh *mesh.PropMesh
	// color/material tint stage meshes that reuse Natural foliage, grass or
	// rock surfaces (leaf/bush = X, grass = Y, rock = Z). Zero values keep the
	// white general-shader path used by built parts and buildings.
	color    core.Color
	material math3d.Vec4
}

// previewStageDefaults fills the legacy white general-shader values for a
// stage part that did not request a natural-surface tint.
func (p previewStagePart) defaults() previewStagePart {
	if p.color == 0 {
		p.color = core.Color(0xffffffff)
	}
	if p.material == (math3d.Vec4{}) {
		p.material = math3d.Vec4{W: 1}
	}
	return p
}

// uploadPreviewStageParts uploads a reusable stage-part set and returns the
// corresponding dynamic buffers. On error the partially uploaded props are
// closed before returning; the caller still owns cleanup of the rest of the
// preview.
func (r *Renderer) uploadPreviewStageParts(dev *gpu.Device, labelPrefix string, parts []previewStagePart) ([]previewPartGPU, error) {
	identity := math3d.Mat4Identity()
	out := make([]previewPartGPU, 0, len(parts))
	for _, raw := range parts {
		part := raw.defaults()
		cp, err := r.uploadCustomProp(dev, labelPrefix+string(part.part), part.mesh,
			[]math3d.Mat4{identity}, []core.Color{part.color}, []math3d.Vec4{part.material})
		if err != nil {
			for i := range out {
				out[i].close()
			}
			return nil, fmt.Errorf("preview stage %s%s: %w", labelPrefix, part.part, err)
		}
		out = append(out, previewPartGPU{part: part.part, prop: cp, color: part.color, material: part.material})
	}
	return out, nil
}

// uploadPreviewActor uploads one actor's part meshes, attachment meshes and
// single-instance dynamic buffers. The caller owns the returned GPU bundle
// and must close it through closePreview (or previewActorGPU.close on error).
func (r *Renderer) uploadPreviewActor(dev *gpu.Device, actorSpec preview.ActorSpec) (previewActorGPU, error) {
	actor := previewActorGPU{spec: actorSpec}
	white := core.Color(0xffffffff)
	dynamicMat := math3d.Vec4{W: 1}
	identity := math3d.Mat4Identity()
	if actorSpec.Model != nil {
		for _, part := range actorSpec.Model.Parts {
			label := "valley.preview.actor." + actorSpec.Label + "." + string(part.ID)
			cp, err := r.uploadCustomProp(dev, label, part.Mesh,
				[]math3d.Mat4{identity}, []core.Color{white}, []math3d.Vec4{dynamicMat})
			if err != nil {
				actor.close()
				return previewActorGPU{}, fmt.Errorf("preview actor %s part %s: %w", actorSpec.Label, part.ID, err)
			}
			actor.parts = append(actor.parts, previewPartGPU{part: part.ID, prop: cp})
		}
		for _, att := range actorSpec.Attachments {
			label := "valley.preview.actor." + actorSpec.Label + ".attach." + att.ItemID
			cp, err := r.uploadCustomProp(dev, label, att.Mesh,
				[]math3d.Mat4{identity}, []core.Color{white}, []math3d.Vec4{dynamicMat})
			if err != nil {
				actor.close()
				return previewActorGPU{}, fmt.Errorf("preview actor %s attachment %s: %w", actorSpec.Label, att.ItemID, err)
			}
			actor.attachments = append(actor.attachments, previewAttachmentGPU{
				mount: att.Mount, local: att.Local, toolTag: att.ToolTag, prop: cp,
			})
		}
	}
	return actor, nil
}

func (r *Renderer) ensurePreview(dev *gpu.Device, seed uint64, season int, category, asset, mount string) error {
	themeKey := r.activeTheme()
	key := strconv.FormatUint(seed, 10) + ":" + strconv.Itoa(season) + ":" + category + ":" + asset + ":" + mount + ":" + string(themeKey.ID) + ":" + strconv.FormatUint(uint64(themeKey.Materials.Version), 10)
	if r.previewReady && r.previewKey == key {
		return nil
	}
	if r.cx == nil || dev == nil {
		return errors.New("valley preview: renderer not ready")
	}
	r.closePreview()
	scene := preview.AnimatedSceneWithSelection(seed, season, category, asset, mount, themeKey)
	for _, b := range scene.Static {
		cp, err := r.uploadCustomProp(dev, "valley.preview."+b.Label, b.Mesh, b.Transforms, b.Colors, b.Materials)
		if err != nil {
			r.closePreview()
			return fmt.Errorf("preview batch %s: %w", b.Label, err)
		}
		r.previewBatches = append(r.previewBatches, cp)
	}
	// Dynamic actor/building/state part meshes are uploaded once; only their
	// one-instance buffers are rewritten per frame (see preview_anim.go).
	// Material.W=1 selects the general shader without instance tint and keeps
	// the vertex wind branch (is_tree) off for characters and buildings.
	for _, actorSpec := range scene.Actors {
		actor, err := r.uploadPreviewActor(dev, actorSpec)
		if err != nil {
			r.closePreview()
			return err
		}
		r.previewActors = append(r.previewActors, actor)
	}
	for _, buildingSpec := range scene.Buildings {
		stageParts := make([]previewStagePart, 0, len(buildingSpec.Asset.Stages))
		for _, sm := range buildingSpec.Asset.Stages {
			stageParts = append(stageParts, previewStagePart{part: sm.Part, mesh: sm.Mesh})
		}
		parts, err := r.uploadPreviewStageParts(dev, "valley.preview.building."+buildingSpec.Label+".", stageParts)
		if err != nil {
			r.closePreview()
			return err
		}
		r.previewBuildings = append(r.previewBuildings, previewBuildingGPU{spec: buildingSpec, parts: parts})
	}
	// State assets (resource nodes, prey habitats and stockpiles) reuse the
	// building stage-part path. Every stage mesh is uploaded once; switching
	// state or clip only updates these one-instance dynamic buffers.
	for _, stateSpec := range scene.States {
		stageParts := make([]previewStagePart, 0, len(stateSpec.Asset.Parts))
		for _, sm := range stateSpec.Asset.Parts {
			part := previewStagePart{part: sm.Part, mesh: sm.Mesh}
			if tint, ok := stateSpec.PartTints[sm.Part]; ok {
				part.color, part.material = tint.Color, tint.Material
			}
			stageParts = append(stageParts, part)
		}
		parts, err := r.uploadPreviewStageParts(dev, "valley.preview.state."+stateSpec.Label+".", stageParts)
		if err != nil {
			r.closePreview()
			return err
		}
		stateGPU := previewStateGPU{spec: stateSpec, parts: parts}
		if stateSpec.Actor != nil {
			actor, err := r.uploadPreviewActor(dev, *stateSpec.Actor)
			if err != nil {
				stateGPU.close()
				r.closePreview()
				return err
			}
			stateGPU.actor = &actor
		}
		r.previewStates = append(r.previewStates, stateGPU)
	}
	r.previewReady = true
	r.previewKey = key
	r.perf.previewSlots.Store(previewUploadSlots(r))
	r.perf.previewBuilds.Add(1)
	return nil
}

// previewUploadSlots counts the uploaded preview GPU props: static batches,
// actor/state part meshes and item attachments. It mirrors the resources
// closePreview releases and is diagnostic only.
func previewUploadSlots(r *Renderer) int64 {
	slots := int64(len(r.previewBatches))
	for i := range r.previewActors {
		slots += int64(len(r.previewActors[i].parts) + len(r.previewActors[i].attachments))
	}
	for i := range r.previewBuildings {
		slots += int64(len(r.previewBuildings[i].parts))
	}
	for i := range r.previewStates {
		slots += int64(len(r.previewStates[i].parts))
		if r.previewStates[i].actor != nil {
			slots += int64(len(r.previewStates[i].actor.parts) + len(r.previewStates[i].actor.attachments))
		}
	}
	return slots
}

// DrawAssetPreview renders the isolated asset preview diorama used by the
// title screen's Asset Preview entry. It reuses the existing prop pipeline, lighting
// uniforms and fullscreen grade but never uploads a map, so the normal valley
// render path and its caches remain untouched. The next Draw call resumes the
// valley exactly where it left off.
func (r *Renderer) DrawAssetPreview(frame *gpu.Frame, cam *scene3d.Camera, elapsed float32, seed uint64, season int, category string) error {
	return r.DrawAssetPreviewState(frame, cam, elapsed, seed, season, category, DefaultPreviewAnimState())
}

// DrawAssetPreviewState renders the preview with an explicit animation state
// (clip, building mode, paused). Static dioramas ignore the state; the sample
// category samples actor poses and building stage timelines per frame.
func (r *Renderer) DrawAssetPreviewState(frame *gpu.Frame, cam *scene3d.Camera, elapsed float32, seed uint64, season int, category string, state PreviewAnimState) error {
	if r == nil || !r.ready || r.dev == nil || frame == nil || cam == nil {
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
	state = NormalizePreviewAnimState(state)
	r.width, r.height = w, h
	r.beginFrameWork()
	if err := r.ensurePreview(dev, seed, season, category, state.Asset, state.Mount); err != nil {
		return err
	}
	// Advance the preview animation clock (paused holds the sampled frame) and
	// rewrite only actor/building dynamic instance buffers.
	r.previewAnimTime, r.previewLastTime, r.previewHasTime = advancePreviewAnimTime(
		r.previewAnimTime, r.previewLastTime, elapsed, state.Paused, r.previewHasTime)
	if state.UseSampleTime && !state.Paused && previewFinite(state.SampleTime) {
		r.previewAnimTime = max(0, state.SampleTime)
	}
	r.updatePreviewAnimation(state)
	cam.SetViewport(float32(w), float32(h))
	r.camBuf.WriteCamera(cam)
	// A minimal season shell gives writeScene the lighting inputs; no map
	// textures, instance buffers or shadow layers are required here.
	shell := mapResources{season: season}
	r.writeScene(dev, r.sceneBuf, elapsed, &shell, 1, previewTimeOfDay, 80)
	clear := previewClearColor(season)

	if r.postAvailable() {
		if err := r.ensurePostTarget(w, h); err != nil {
			return err
		}
		rt := r.postRT
		pass := frame.BeginRenderPass(gpu.RenderPassDesc{
			Label: "valley.preview",
			ColorAttachments: []gpu.ColorAttachment{{
				Texture:       rt.Color,
				ResolveTarget: rt.Resolve,
				LoadOp:        gpu.LoadClear,
				StoreOp:       gpu.StoreStore,
				ClearColor:    clear,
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
			return errors.New("valley: begin preview render pass failed")
		}
		r.drawPreviewScene(pass)
		pass.End()
		if err := r.drawPostPass(frame); err != nil {
			return err
		}
		frame.Submit()
		r.frames++
		return nil
	}
	pass := frame.BeginRenderPass(gpu.RenderPassDesc{Label: "valley.preview"})
	if pass == nil {
		return errors.New("valley: begin preview render pass failed")
	}
	pass.ClearColor(clear)
	pass.ClearDepth(1)
	r.drawPreviewScene(pass)
	pass.End()
	frame.Submit()
	r.frames++
	return nil
}

func (r *Renderer) drawPreviewScene(pass *gpu.RenderPass) {
	if r.propsPipe == nil || !r.propsPipe.Valid() {
		return
	}
	pass.SetBindGroup(0, r.camBuf.BindGroup())
	pass.SetBindGroup(1, r.sceneGroup)
	var activePipe *gpu.Pipeline
	draw := func(b *customProp) {
		if b == nil || b.vb == nil || b.ib == nil || b.instances == nil || b.count == 0 {
			return
		}
		if !b.vb.Valid() || !b.ib.Valid() {
			return
		}
		pipe := r.propsPipelineForMode(b.mode)
		if b.alphaBlend && r.previewAlphaPipe != nil && r.previewAlphaPipe.Valid() {
			pipe = r.previewAlphaPipe
		}
		if pipe == nil || !pipe.Valid() {
			pipe = r.propsPipe
		}
		if pipe != activePipe {
			pass.SetPipeline(pipe)
			activePipe = pipe
		}
		pass.SetVertexBuffer(0, b.vb, 0)
		pass.SetVertexBuffer(1, b.instances.Buffer(), 0)
		pass.SetIndexBuffer(b.ib, gpu.IndexUint32, 0)
		pass.DrawIndexedInstanced(b.indexCount, b.count, 0, 0, 0)
		r.countDraw(int(b.indexCount/3)*int(b.count), int(b.count))
	}
	for _, b := range r.previewBatches {
		draw(b)
	}
	for ai := range r.previewActors {
		for pi := range r.previewActors[ai].parts {
			draw(r.previewActors[ai].parts[pi].prop)
		}
		for pi := range r.previewActors[ai].attachments {
			draw(r.previewActors[ai].attachments[pi].prop)
		}
	}
	// State layers and state actors use the preview alpha pipeline when they
	// fade; draw solid parts before translucent ones so depth writes settle
	// first while faded layers remain visible.
	for _, blend := range []bool{false, true} {
		for si := range r.previewStates {
			st := &r.previewStates[si]
			for _, part := range st.parts {
				if part.prop != nil && part.prop.alphaBlend == blend {
					draw(part.prop)
				}
			}
			if st.actor == nil {
				continue
			}
			for _, part := range st.actor.parts {
				if part.prop != nil && part.prop.alphaBlend == blend {
					draw(part.prop)
				}
			}
			for _, att := range st.actor.attachments {
				if att.prop != nil && att.prop.alphaBlend == blend {
					draw(att.prop)
				}
			}
		}
	}
	// Draw solid walls before fading scaffolds, which do not write depth.
	for _, blend := range []bool{false, true} {
		for bi := range r.previewBuildings {
			for _, part := range r.previewBuildings[bi].parts {
				if part.prop != nil && part.prop.alphaBlend == blend {
					draw(part.prop)
				}
			}
		}
	}
}

// previewClearColor matches sky_fog_color() in the prop shader so the horizon
// of the large preview ground melts into the clear color exactly like fog.
func previewClearColor(season int) core.Color {
	light := environment.LightingAt(previewTimeOfDay, season)
	sky := mesh.SRGBLinear(light.Sky)
	haze := mesh.SRGBLinear([3]float32{0.62, 0.72, 0.72})
	fog := sky.Scale(0.65).Add(haze.Scale(0.35))
	toSRGB := func(c float32) uint32 {
		c = max(0, min(1, c))
		var v float32
		if c <= 0.0031308 {
			v = 12.92 * c
		} else {
			v = 1.055*float32(math.Pow(float64(c), 1.0/2.4)) - 0.055
		}
		return uint32(max(0, min(1, v))*255 + 0.5)
	}
	return core.RGBA(toSRGB(fog.X)<<16|toSRGB(fog.Y)<<8|toSRGB(fog.Z), 1)
}
