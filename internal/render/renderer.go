// Package render owns the GPU renderer, custom WGSL shaders, terrain/water mesh construction and the orbit camera for Valleyhaven.
package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/assets"
	"valleyhaven/internal/mapgen"
)

// DepthFormat is the depth attachment format shared by the app view and pipelines.
const DepthFormat = gpu.FormatDepth24Plus

// uploadedPropMesh is one procedural prop mesh uploaded to the GPU.
type uploadedPropMesh struct {
	vb         *gpu.Buffer
	ib         *gpu.Buffer
	indexCount uint32
}

type propLayouts struct {
	broadleafStart int
	broadleafCount int
	coniferStart   int
	coniferCount   int
	bushStart      int
	bushCount      int
	rockStart      int
	rockCount      int
	grass          int
	flower         int
	stalk          int
	total          int
}

// renderer owns every GPU resource for the valley view. setup() runs on the
// gpu.View OnReady callback (and again after device loss); uploadMap() rebuilds
// the map-dependent mesh, textures and instance buffers when a new map is
// generated.
type Renderer struct {
	cx  *core.Scope
	dev *gpu.Device

	width, height int
	frames        int
	ready         bool

	camBuf      *render3d.CameraBuffer
	sceneLayout *gpu.BindGroupLayout
	sceneBuf    *gpu.Buffer
	sceneGroup  *gpu.BindGroup
	texLayout   *gpu.BindGroupLayout
	sampler     *render3d.GPUSampler

	terrainPipe *gpu.Pipeline
	waterPipe   *gpu.Pipeline
	propsPipe   *gpu.Pipeline

	propMeshes []uploadedPropMesh
	layouts    propLayouts

	// Map-dependent resources.
	terrainMesh *render3d.GPUMesh
	waterMesh   *render3d.GPUMesh
	albedoTex   *render3d.GPUTexture
	waterMapTex *render3d.GPUTexture
	terrainBG   *gpu.BindGroup
	waterBG     *gpu.BindGroup
	instances   []*render3d.InstanceBuffer
	instCounts  []uint32
	uploadedRev uint64
	uploadCount int
	lastErr     error
}

func (r *Renderer) closeMapResources() {
	if r.terrainMesh != nil {
		_ = r.terrainMesh.Close()
		r.terrainMesh = nil
	}
	if r.waterMesh != nil {
		_ = r.waterMesh.Close()
		r.waterMesh = nil
	}
	if r.albedoTex != nil {
		_ = r.albedoTex.Close()
		r.albedoTex = nil
	}
	if r.waterMapTex != nil {
		_ = r.waterMapTex.Close()
		r.waterMapTex = nil
	}
	for _, b := range r.instances {
		if b != nil {
			_ = b.Close()
		}
	}
	r.instances = nil
	r.instCounts = nil
	r.terrainBG = nil
	r.waterBG = nil
}

func (r *Renderer) closeAll() {
	r.closeMapResources()
	if r.terrainPipe != nil {
		_ = r.terrainPipe.Close()
		r.terrainPipe = nil
	}
	if r.waterPipe != nil {
		_ = r.waterPipe.Close()
		r.waterPipe = nil
	}
	if r.propsPipe != nil {
		_ = r.propsPipe.Close()
		r.propsPipe = nil
	}
	for i := range r.propMeshes {
		if r.propMeshes[i].vb != nil {
			_ = r.propMeshes[i].vb.Close()
		}
		if r.propMeshes[i].ib != nil {
			_ = r.propMeshes[i].ib.Close()
		}
	}
	r.propMeshes = nil
	if r.sampler != nil {
		_ = r.sampler.Close()
		r.sampler = nil
	}
	if r.camBuf != nil {
		_ = r.camBuf.Close()
		r.camBuf = nil
	}
	if r.sceneBuf != nil {
		_ = r.sceneBuf.Close()
		r.sceneBuf = nil
	}
	r.sceneGroup = nil
	r.sceneLayout = nil
	r.texLayout = nil
	r.ready = false
}

// setup prepares the device-level resources: layouts, shaders, pipelines,
// static prop meshes, and the sampler. It is safe to call again after device
// loss; everything is rebuilt from scratch.
func (r *Renderer) Setup(cx *core.Scope, dev *gpu.Device, width, height int) error {
	if dev == nil {
		return errors.New("nil gpu device")
	}
	r.closeAll()
	r.cx = cx
	r.dev = dev
	r.width = max(width, 1)
	r.height = max(height, 1)

	var err error
	if r.camBuf, err = render3d.NewCameraBuffer(cx, dev); err != nil {
		return fmt.Errorf("camera buffer: %w", err)
	}
	r.sceneLayout, err = dev.CreateBindGroupLayoutDesc(cx, gpu.BindGroupLayoutDesc{
		Label: "valley.scene",
		Entries: []gpu.BindGroupLayoutEntry{{
			Binding:    0,
			Visibility: gpu.StageVertex | gpu.StageFragment,
			Type:       gpu.BindingUniform,
		}},
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("scene layout: %w", err)
	}
	r.sceneBuf, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.scene_uniform",
		Size:     sceneUniformSize,
		Usage:    gpu.UsageUniform | gpu.UsageCopyDst,
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("scene buffer: %w", err)
	}
	r.sceneGroup, err = dev.CreateBindGroupDesc(cx, gpu.BindGroupDesc{
		Label:  "valley.scene_group",
		Layout: r.sceneLayout,
		Entries: []gpu.BindGroupEntry{{
			Binding: 0,
			Buffer:  r.sceneBuf,
		}},
	})
	if err != nil {
		return fmt.Errorf("scene bind group: %w", err)
	}
	r.texLayout, err = render3d.TextureBindingLayout(cx, dev)
	if err != nil {
		return fmt.Errorf("texture layout: %w", err)
	}
	samplerOpts := render3d.SamplerLinearClamp()
	samplerOpts.Label = "valley.sampler"
	samplerOpts.Retained = true
	samplerOpts.MaxAnisotropy = 4
	if r.sampler, err = render3d.NewGPUSampler(cx, dev, samplerOpts); err != nil {
		return fmt.Errorf("sampler: %w", err)
	}

	// Compile the three WGSL programs.
	terrainMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.terrain", Source: render3d.CameraWGSL + terrainWGSL})
	if err != nil {
		return fmt.Errorf("terrain shader: %w", err)
	}
	waterMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.water", Source: render3d.CameraWGSL + waterWGSL})
	if err != nil {
		return fmt.Errorf("water shader: %w", err)
	}
	propsMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.props", Source: render3d.CameraWGSL + propsWGSL})
	if err != nil {
		return fmt.Errorf("props shader: %w", err)
	}

	targets := []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}}
	depth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: true, DepthCompare: gpu.CompareLess}

	r.terrainPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.terrain",
		Vertex:        gpu.ShaderStage{Module: terrainMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: terrainMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout, r.texLayout},
		VertexBuffers: []gpu.VertexBufferLayout{render3d.MeshVertexLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullBack},
		DepthStencil:  depth,
		Targets:       targets,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("terrain pipeline: %w", err)
	}
	r.waterPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.water",
		Vertex:        gpu.ShaderStage{Module: waterMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: waterMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout, r.texLayout},
		VertexBuffers: []gpu.VertexBufferLayout{render3d.MeshVertexLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil:  depth,
		Targets:       targets,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("water pipeline: %w", err)
	}
	r.propsPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:    "valley.props",
		Vertex:   gpu.ShaderStage{Module: propsMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: propsMod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{
			assets.PropVertexLayout(),
			render3d.InstancedMeshLayout(),
		},
		Primitive:    gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil: depth,
		Targets:      targets,
		Retained:     true,
	})
	if err != nil {
		return fmt.Errorf("props pipeline: %w", err)
	}

	// Static procedural prop meshes.
	if err := r.uploadPropMeshes(); err != nil {
		return err
	}
	r.uploadedRev = 0
	r.ready = true
	return nil
}

func (r *Renderer) uploadPropMeshes() error {
	broadleaf := assets.BroadleafVariants()
	conifer := assets.ConiferVariants()
	bushed := assets.BushVariants()
	rocks := assets.RockVariants()
	grass := assets.GrassTuftMesh()
	flower := assets.FlowerMesh()
	stalk := assets.StalkMesh()

	all := make([]*assets.PropMesh, 0, len(broadleaf)+len(conifer)+len(bushed)+len(rocks)+3)
	l := propLayouts{}
	l.broadleafStart = len(all)
	all = append(all, broadleaf...)
	l.broadleafCount = len(broadleaf)
	l.coniferStart = len(all)
	all = append(all, conifer...)
	l.coniferCount = len(conifer)
	l.bushStart = len(all)
	all = append(all, bushed...)
	l.bushCount = len(bushed)
	l.rockStart = len(all)
	all = append(all, rocks...)
	l.rockCount = len(rocks)
	l.grass = len(all)
	all = append(all, grass)
	l.flower = len(all)
	all = append(all, flower)
	l.stalk = len(all)
	all = append(all, stalk)
	l.total = len(all)
	r.layouts = l

	r.propMeshes = make([]uploadedPropMesh, len(all))
	for i, mesh := range all {
		vbBytes, ibBytes := mesh.Pack()
		vb, err := r.dev.CreateBuffer(r.cx, gpu.BufferDesc{
			Label:    fmt.Sprintf("valley.prop%d.vb", i),
			Data:     vbBytes,
			Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
			Retained: true,
		})
		if err != nil {
			return fmt.Errorf("prop vertex buffer %d: %w", i, err)
		}
		ib, err := r.dev.CreateBuffer(r.cx, gpu.BufferDesc{
			Label:    fmt.Sprintf("valley.prop%d.ib", i),
			Data:     ibBytes,
			Usage:    gpu.UsageIndex | gpu.UsageCopyDst,
			Retained: true,
		})
		if err != nil {
			_ = vb.Close()
			return fmt.Errorf("prop index buffer %d: %w", i, err)
		}
		r.propMeshes[i] = uploadedPropMesh{vb: vb, ib: ib, indexCount: uint32(len(mesh.Indices))}
	}
	return nil
}

// uploadMap uploads the heightfield mesh, terrain/water textures and all prop
// instance buffers for m. It replaces resources from a previous map.
func (r *Renderer) uploadMap(dev *gpu.Device, m *mapgen.Map, rev uint64) {
	if !r.ready || dev == nil || m == nil {
		return
	}
	r.closeMapResources()
	r.dev = dev
	var firstErr error
	setErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	// Terrain mesh.
	terrain, err := render3d.UploadMesh(r.cx, dev, buildTerrainMesh(m), render3d.MeshUpload{Label: "valley.terrain", Retained: true})
	setErr(err)
	if terrain != nil {
		r.terrainMesh = terrain
	}
	// Lake and sloping stream share the same wet-cell mesh.
	water, err := render3d.UploadMesh(r.cx, dev, waterPlaneMesh(m), render3d.MeshUpload{Label: "valley.water", Retained: true})
	setErr(err)
	if water != nil {
		r.waterMesh = water
	}
	// Albedo texture (sRGB, mipmapped) and water depth map.
	albedo, err := render3d.UploadTexturePixels(r.cx, dev, render3d.PixelBuffer{
		Width:  mapgen.AlbedoSize,
		Height: mapgen.AlbedoSize,
		Format: gpu.FormatRGBA8Unorm,
		Pixels: m.Albedo,
	}, render3d.TextureUpload{Label: "valley.albedo", SRGB: true, Mipmaps: true, Retained: true})
	setErr(err)
	if albedo != nil {
		r.albedoTex = albedo
		group, err := render3d.BindTexture(r.cx, dev, r.texLayout, albedo, r.sampler)
		setErr(err)
		if group != nil {
			r.terrainBG = group
		}
	}
	waterMap, err := render3d.UploadTexturePixels(r.cx, dev, render3d.PixelBuffer{
		Width:  mapgen.WaterMapSize,
		Height: mapgen.WaterMapSize,
		Format: gpu.FormatRGBA8Unorm,
		Pixels: m.WaterMap,
	}, render3d.TextureUpload{Label: "valley.water_map", SRGB: false, Mipmaps: true, Retained: true})
	setErr(err)
	if waterMap != nil {
		r.waterMapTex = waterMap
		group, err := render3d.BindTexture(r.cx, dev, r.texLayout, waterMap, r.sampler)
		setErr(err)
		if group != nil {
			r.waterBG = group
		}
	}

	// Build instances grouped by prop mesh.
	type instList struct {
		transforms []math3d.Mat4
		colors     []core.Color
		material   []math3d.Vec4
	}
	lists := make([]instList, r.layouts.total)
	add := func(idx int, pos mapgen.Vec3, rotY, scale float32, color [3]float32) {
		q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
		tf := math3d.TRS(math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, math3d.Vec3{X: scale, Y: scale, Z: scale})
		lists[idx].transforms = append(lists[idx].transforms, tf)
		lists[idx].colors = append(lists[idx].colors, assets.LinearInstanceColor(color))
		// x: leafy crowns and shrubs; y: flexible meadow plants. Stone and
		// wood must not inherit leaf highlights or wind from their tint.
		var material math3d.Vec4
		if idx < r.layouts.rockStart {
			material.X = 1
		} else if idx >= r.layouts.grass {
			material.Y = 1
		}
		lists[idx].material = append(lists[idx].material, material)
	}
	pick := func(x, z float32, n int) int {
		if n <= 1 {
			return 0
		}
		h := float64(pickVariantHash(x, z))
		v := int((h - math.Floor(h)) * float64(n))
		if v >= n {
			v = n - 1
		}
		return v
	}
	for i := range m.Trees {
		t := &m.Trees[i]
		if t.Kind == mapgen.TreeConifer {
			v := pick(t.Pos.X, t.Pos.Z, r.layouts.coniferCount)
			add(r.layouts.coniferStart+v, t.Pos, t.RotY, t.Scale, t.Color)
		} else {
			v := pick(t.Pos.X, t.Pos.Z, r.layouts.broadleafCount)
			add(r.layouts.broadleafStart+v, t.Pos, t.RotY, t.Scale, t.Color)
		}
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		v := pick(b.Pos.X, b.Pos.Z, r.layouts.bushCount)
		add(r.layouts.bushStart+v, b.Pos, b.RotY, b.Scale, b.Color)
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		v := int(rk.Variant) % r.layouts.rockCount
		if v < 0 {
			v = -v
		}
		add(r.layouts.rockStart+v, mapgen.Vec3{X: rk.Pos.X, Y: rk.Pos.Y - 0.10*rk.Scale, Z: rk.Pos.Z}, rk.RotY, rk.Scale, rk.Color)
	}
	for i := range m.Tufts {
		tf := &m.Tufts[i]
		slot := r.layouts.grass
		switch tf.Kind {
		case 1:
			slot = r.layouts.flower
		case 2:
			slot = r.layouts.stalk
		}
		add(slot, tf.Pos, tf.RotY, tf.Scale, tf.Color)
	}

	r.instances = make([]*render3d.InstanceBuffer, r.layouts.total)
	r.instCounts = make([]uint32, r.layouts.total)
	for i := range lists {
		n := len(lists[i].transforms)
		if n == 0 {
			continue
		}
		buf, err := render3d.NewInstanceBuffer(r.cx, dev, render3d.InstanceBufferOptions{
			Label:    fmt.Sprintf("valley.inst%d", i),
			Capacity: n,
			Retained: true,
		})
		if err != nil {
			setErr(err)
			continue
		}
		if err := buf.Write(lists[i].transforms, lists[i].colors, lists[i].material); err != nil {
			setErr(err)
			_ = buf.Close()
			continue
		}
		r.instances[i] = buf
		r.instCounts[i] = uint32(n)
	}

	r.uploadedRev = rev
	r.uploadCount++
	if firstErr != nil {
		r.lastErr = firstErr
	}
}

// pickVariantHash returns a deterministic [0,1) hash from a ground position.
func pickVariantHash(x, z float32) float64 {
	h := uint64(math.Float32bits(x))*0x9e3779b97f4a7c15 ^ uint64(math.Float32bits(z))*0xc2b2ae3d27d4eb4f
	h ^= h >> 29
	h *= 0x94d049bb133111eb
	h ^= h >> 32
	return float64(h>>40) / float64(1<<24)
}

func (r *Renderer) writeScene(dev *gpu.Device, elapsed float32, m *mapgen.Map) {
	var buf [sceneUniformSize]byte
	put4 := func(off int, x, y, z, w float32) {
		binary.LittleEndian.PutUint32(buf[off+0:], math.Float32bits(x))
		binary.LittleEndian.PutUint32(buf[off+4:], math.Float32bits(y))
		binary.LittleEndian.PutUint32(buf[off+8:], math.Float32bits(z))
		binary.LittleEndian.PutUint32(buf[off+12:], math.Float32bits(w))
	}
	// Sun direction toward the sun, normalized.
	sx, sy, sz := mapgen.SunDir[0], mapgen.SunDir[1], mapgen.SunDir[2]
	l := float32(math.Sqrt(float64(sx*sx + sy*sy + sz*sz)))
	sx, sy, sz = sx/l, sy/l, sz/l
	put4(0, sx, sy, sz, 0.74)       // sun_dir.w = sun intensity
	put4(16, 1.0, 0.94, 0.82, 0)    // warm sunlight color (linear)
	put4(32, 1.0, 0.97, 0.93, 0.47) // warm ambient color + intensity
	sky := assets.SRGBLinear([3]float32{0.78, 0.87, 0.86})
	put4(48, sky.X, sky.Y, sky.Z, 0.00082) // sky/fog color + fog rate
	put4(64, elapsed, m.WaterY, m.River.Direction.X, m.River.Direction.Z)
	dev.WriteBuffer(r.sceneBuf, 0, buf[:])
}

// draw renders one frame of the valley. elapsed is the animation clock and m
// is the current generated map; rev lets the renderer avoid re-uploading the
// same map twice.
func (r *Renderer) Draw(frame *gpu.Frame, cam *scene3d.Camera, m *mapgen.Map, rev uint64, elapsed float32) error {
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
	r.width, r.height = w, h
	if r.uploadedRev != rev {
		r.uploadMap(dev, m, rev)
	}
	cam.SetViewport(float32(w), float32(h))
	r.camBuf.WriteCamera(cam)
	r.writeScene(dev, elapsed, m)

	pass := frame.BeginRenderPass(gpu.RenderPassDesc{Label: "valley.forward"})
	if pass == nil {
		return errors.New("valley: begin render pass failed")
	}
	pass.ClearColor(core.RGB(BackgroundColor))
	pass.ClearDepth(1)

	// Terrain (opaque, writes depth).
	if r.terrainMesh != nil && r.terrainMesh.Valid() && r.terrainBG != nil && r.terrainBG.Valid() && r.terrainPipe != nil && r.terrainPipe.Valid() {
		pass.SetPipeline(r.terrainPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, r.sceneGroup)
		pass.SetBindGroup(2, r.terrainBG)
		r.terrainMesh.Draw(pass)
	}
	// Water (opaque, depth-tested against the terrain).
	if r.waterMesh != nil && r.waterMesh.Valid() && r.waterBG != nil && r.waterBG.Valid() && r.waterPipe != nil && r.waterPipe.Valid() {
		pass.SetPipeline(r.waterPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, r.sceneGroup)
		pass.SetBindGroup(2, r.waterBG)
		r.waterMesh.Draw(pass)
	}
	// Instanced props.
	if r.propsPipe != nil && r.propsPipe.Valid() {
		pass.SetPipeline(r.propsPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, r.sceneGroup)
		for i := range r.propMeshes {
			if i >= len(r.instances) || r.instances[i] == nil || r.instCounts[i] == 0 {
				continue
			}
			pm := &r.propMeshes[i]
			if pm.vb == nil || pm.ib == nil || !pm.vb.Valid() || !pm.ib.Valid() {
				continue
			}
			pass.SetVertexBuffer(0, pm.vb, 0)
			pass.SetVertexBuffer(1, r.instances[i].Buffer(), 0)
			pass.SetIndexBuffer(pm.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(pm.indexCount, r.instCounts[i], 0, 0, 0)
		}
	}

	pass.End()
	frame.Submit()
	r.frames++
	return nil
}
