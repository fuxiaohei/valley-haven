package render

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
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
	r.previewReady = false
	r.previewKey = ""
}

func (r *Renderer) ensurePreview(dev *gpu.Device, seed uint64, season int, category string) error {
	themeKey := r.activeTheme()
	key := strconv.FormatUint(seed, 10) + ":" + strconv.Itoa(season) + ":" + category + ":" + string(themeKey.ID) + ":" + strconv.FormatUint(uint64(themeKey.Materials.Version), 10)
	if r.previewReady && r.previewKey == key {
		return nil
	}
	if r.cx == nil || dev == nil {
		return errors.New("valley preview: renderer not ready")
	}
	r.closePreview()
	batches := preview.SceneWithTheme(seed, season, category, themeKey)
	for _, b := range batches {
		cp, err := r.uploadCustomProp(dev, "valley.preview."+b.Label, b.Mesh, b.Transforms, b.Colors, b.Materials)
		if err != nil {
			r.closePreview()
			return fmt.Errorf("preview batch %s: %w", b.Label, err)
		}
		r.previewBatches = append(r.previewBatches, cp)
	}
	r.previewReady = true
	r.previewKey = key
	return nil
}

// DrawAssetPreview renders the isolated asset preview diorama used by the
// title screen's Asset Preview entry. It reuses the existing prop pipeline, lighting
// uniforms and fullscreen grade but never uploads a map, so the normal valley
// render path and its caches remain untouched. The next Draw call resumes the
// valley exactly where it left off.
func (r *Renderer) DrawAssetPreview(frame *gpu.Frame, cam *scene3d.Camera, elapsed float32, seed uint64, season int, category string) error {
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
	r.width, r.height = w, h
	r.beginFrameWork()
	if err := r.ensurePreview(dev, seed, season, category); err != nil {
		return err
	}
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
	for _, b := range r.previewBatches {
		if b == nil || b.vb == nil || b.ib == nil || b.instances == nil || b.count == 0 {
			continue
		}
		if !b.vb.Valid() || !b.ib.Valid() {
			continue
		}
		pipe := r.propsPipelineForMode(b.mode)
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
