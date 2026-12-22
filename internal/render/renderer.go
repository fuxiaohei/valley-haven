// Package render owns the GPU renderer, custom WGSL shaders, terrain/water mesh construction and the orbit camera for Valleyhaven.
package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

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

// customProp is a map-dependent procedural structure mesh (a thatched cottage
// size variant or a farm's fence loop) with its own instance buffer and
// uploaded vertex/index buffers.
type customProp struct {
	label      string
	vb, ib     *gpu.Buffer
	indexCount uint32
	instances  *render3d.InstanceBuffer
	count      uint32
}

func (c *customProp) close() {
	if c == nil {
		return
	}
	if c.vb != nil {
		_ = c.vb.Close()
	}
	if c.ib != nil {
		_ = c.ib.Close()
	}
	if c.instances != nil {
		_ = c.instances.Close()
	}
}

// mapResources owns the GPU resources built from one generated map. Keeping
// the previous set alive briefly lets season switches crossfade instead of
// cutting abruptly.
type mapResources struct {
	terrainMesh *render3d.GPUMesh
	waterMesh   *render3d.GPUMesh
	albedo      albedoResource
	waterMapTex *render3d.GPUTexture
	waterBG     *gpu.BindGroup
	instances   []*render3d.InstanceBuffer
	instCounts  []uint32
	custom      []*customProp // farm fences + wheat stalk batches
	farmKey     uint64
	shadows     *render3d.InstanceBuffer
	shadowCount uint32
	// Building overlays are isolated so adding a cottage can rebuild just
	// these few buffers without touching terrain, textures, props or fences.
	buildings           []*customProp
	buildingShadows     *render3d.InstanceBuffer
	buildingShadowCount uint32
	buildingKey         uint64
	rev                 uint64
	season              int
	params              mapgen.Params
	geometryKey         uint64
	surfaceKey          uint64
	propKey             uint64
	albedoRes           int
	waterMapRes         int
	waterY              float32
	riverX              float32
	riverZ              float32
}

func (m *mapResources) close() {
	if m.terrainMesh != nil {
		_ = m.terrainMesh.Close()
	}
	if m.waterMesh != nil {
		_ = m.waterMesh.Close()
	}
	m.albedo.close()
	if m.waterMapTex != nil {
		_ = m.waterMapTex.Close()
	}
	for _, b := range m.instances {
		if b != nil {
			_ = b.Close()
		}
	}
	for _, c := range m.custom {
		c.close()
	}
	if m.shadows != nil {
		_ = m.shadows.Close()
	}
	for _, c := range m.buildings {
		c.close()
	}
	if m.buildingShadows != nil {
		_ = m.buildingShadows.Close()
	}
	*m = mapResources{}
}

func clearBuildingResources(res *mapResources) {
	for _, c := range res.buildings {
		c.close()
	}
	res.buildings = nil
	if res.buildingShadows != nil {
		_ = res.buildingShadows.Close()
		res.buildingShadows = nil
	}
	res.buildingShadowCount = 0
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

	camBuf         *render3d.CameraBuffer
	sceneLayout    *gpu.BindGroupLayout
	sceneBuf       *gpu.Buffer
	sceneGroup     *gpu.BindGroup
	prevSceneBuf   *gpu.Buffer
	prevSceneGroup *gpu.BindGroup
	texLayout      *gpu.BindGroupLayout
	sampler        *render3d.GPUSampler

	terrainPipe   *gpu.Pipeline
	waterPipe     *gpu.Pipeline
	shadowPipe    *gpu.Pipeline
	propsPipe     *gpu.Pipeline
	compositePipe *gpu.Pipeline
	compositeLB   *gpu.BindGroupLayout
	compositeVB   *gpu.Buffer
	shadowMeshVB  *gpu.Buffer
	shadowMeshIB  *gpu.Buffer
	shadowIndices uint32

	propMeshes []uploadedPropMesh
	layouts    propLayouts

	// Map-dependent resources. previous is populated when a season switch
	// starts and held until the crossfade finishes.
	current              mapResources
	previous             mapResources
	hasPrevious          bool
	keepPreviousOnUpload bool
	uploadedRev          uint64
	uploadCount          int
	lastErr              error

	// Offscreen targets for the old/new crossfade composite.
	transOld *gpu.RenderTarget
	transNew *gpu.RenderTarget
	transW   int
	transH   int
	transBG  *gpu.BindGroup

	// Streaming albedo texture accumulated from background generator tiles.
	stream            *albedoStream
	commitStreamToken uint64
}

func (r *Renderer) closeTransitionTargets() {
	if r.transOld != nil {
		_ = r.transOld.Close()
		r.transOld = nil
	}
	if r.transNew != nil {
		_ = r.transNew.Close()
		r.transNew = nil
	}
	r.transBG = nil
	r.transW, r.transH = 0, 0
}

func (r *Renderer) closeAll() {
	r.current.close()
	r.previous.close()
	r.discardAlbedoStream()
	r.hasPrevious = false
	r.keepPreviousOnUpload = false
	r.closeTransitionTargets()
	if r.terrainPipe != nil {
		_ = r.terrainPipe.Close()
		r.terrainPipe = nil
	}
	if r.waterPipe != nil {
		_ = r.waterPipe.Close()
		r.waterPipe = nil
	}
	if r.shadowPipe != nil {
		_ = r.shadowPipe.Close()
		r.shadowPipe = nil
	}
	if r.shadowMeshVB != nil {
		_ = r.shadowMeshVB.Close()
		r.shadowMeshVB = nil
	}
	if r.shadowMeshIB != nil {
		_ = r.shadowMeshIB.Close()
		r.shadowMeshIB = nil
	}
	if r.propsPipe != nil {
		_ = r.propsPipe.Close()
		r.propsPipe = nil
	}
	if r.compositePipe != nil {
		_ = r.compositePipe.Close()
		r.compositePipe = nil
	}
	if r.compositeVB != nil {
		_ = r.compositeVB.Close()
		r.compositeVB = nil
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
	if r.prevSceneBuf != nil {
		_ = r.prevSceneBuf.Close()
		r.prevSceneBuf = nil
	}
	r.sceneGroup = nil
	r.prevSceneGroup = nil
	r.sceneLayout = nil
	r.compositeLB = nil
	r.texLayout = nil
	r.uploadedRev = 0
	r.uploadCount = 0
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
	r.prevSceneBuf, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.prev_scene_uniform",
		Size:     sceneUniformSize,
		Usage:    gpu.UsageUniform | gpu.UsageCopyDst,
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("previous scene buffer: %w", err)
	}
	r.prevSceneGroup, err = dev.CreateBindGroupDesc(cx, gpu.BindGroupDesc{
		Label:  "valley.prev_scene_group",
		Layout: r.sceneLayout,
		Entries: []gpu.BindGroupEntry{{
			Binding: 0,
			Buffer:  r.prevSceneBuf,
		}},
	})
	if err != nil {
		return fmt.Errorf("previous scene bind group: %w", err)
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
	shadowMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.shadows", Source: render3d.CameraWGSL + shadowWGSL})
	if err != nil {
		return fmt.Errorf("shadow shader: %w", err)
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

	// Dynamic ground shadows: a unit quad stretched along the sun/moon
	// direction per caster instance.
	quadVerts := make([]byte, 4*8)
	for i, v := range [][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		binary.LittleEndian.PutUint32(quadVerts[i*8:], math.Float32bits(v[0]))
		binary.LittleEndian.PutUint32(quadVerts[i*8+4:], math.Float32bits(v[1]))
	}
	quadIdx := make([]byte, 6*4)
	for i, idx := range []uint32{0, 1, 2, 0, 2, 3} {
		binary.LittleEndian.PutUint32(quadIdx[i*4:], idx)
	}
	if r.shadowMeshVB, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.shadow_quad.vb",
		Data:     quadVerts,
		Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
		Retained: true,
	}); err != nil {
		return fmt.Errorf("shadow quad vb: %w", err)
	}
	if r.shadowMeshIB, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.shadow_quad.ib",
		Data:     quadIdx,
		Usage:    gpu.UsageIndex | gpu.UsageCopyDst,
		Retained: true,
	}); err != nil {
		return fmt.Errorf("shadow quad ib: %w", err)
	}
	r.shadowIndices = 6
	shadowTargets := []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: gpu.BlendAlpha()}}
	shadowDepth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual}
	r.shadowPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:    "valley.shadows",
		Vertex:   gpu.ShaderStage{Module: shadowMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: shadowMod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{
			{
				Stride:   8,
				StepMode: gpu.StepVertex,
				Attributes: []gpu.VertexAttribute{
					{Format: gpu.VertexFloat32x2, Offset: 0, Location: 0},
				},
			},
			render3d.InstancedMeshLayout(),
		},
		Primitive:    gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil: shadowDepth,
		Targets:      shadowTargets,
		Retained:     true,
	})
	if err != nil {
		return fmt.Errorf("shadow pipeline: %w", err)
	}

	// Crossfade composite: mixes the previous and current map color targets.
	compMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.composite", Source: compositeWGSL})
	if err != nil {
		return fmt.Errorf("composite shader: %w", err)
	}
	r.compositeLB, err = dev.CreateBindGroupLayoutDesc(cx, gpu.BindGroupLayoutDesc{
		Label: "valley.composite",
		Entries: []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 2, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
		},
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("composite layout: %w", err)
	}
	// Fullscreen triangle with matching texture coordinates.
	compVerts := make([]byte, 3*16)
	for i, v := range [][4]float32{
		{-1, -1, 0, 1},
		{3, -1, 2, 1},
		{-1, 3, 0, -1},
	} {
		for j, f := range v {
			binary.LittleEndian.PutUint32(compVerts[i*16+j*4:], math.Float32bits(f))
		}
	}
	r.compositeVB, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.composite_vb",
		Data:     compVerts,
		Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("composite vertex buffer: %w", err)
	}
	r.compositePipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:    "valley.composite",
		Vertex:   gpu.ShaderStage{Module: compMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: compMod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{r.sceneLayout, r.compositeLB},
		VertexBuffers: []gpu.VertexBufferLayout{{
			Stride:   16,
			StepMode: gpu.StepVertex,
			Attributes: []gpu.VertexAttribute{
				{Format: gpu.VertexFloat32x2, Offset: 0, Location: 0},
				{Format: gpu.VertexFloat32x2, Offset: 8, Location: 1},
			},
		}},
		Primitive: gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		Targets:   targets,
		Retained:  true,
	})
	if err != nil {
		return fmt.Errorf("composite pipeline: %w", err)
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

// uploadSurfaceTextures creates the albedo (sRGB, mipmapped) and water-map
// textures for m and swaps them into res. Existing textures stay alive if the
// upload fails.
func (r *Renderer) uploadSurfaceTextures(dev *gpu.Device, res *mapResources, m *mapgen.Map) error {
	albedoSize := m.AlbedoResolution()
	var albedo albedoResource
	if promoted, ok := r.promoteStream(dev, m); ok {
		albedo = *promoted
	} else {
		r.discardAlbedoStream()
		full, err := r.createFullAlbedo(dev, m.Albedo, albedoSize)
		if err != nil {
			return fmt.Errorf("albedo texture: %w", err)
		}
		albedo = *full
	}
	waterSize := m.WaterMapResolution()
	waterMap, err := render3d.UploadTexturePixels(r.cx, dev, render3d.PixelBuffer{
		Width:  waterSize,
		Height: waterSize,
		Format: gpu.FormatRGBA8Unorm,
		Pixels: m.WaterMap,
	}, render3d.TextureUpload{Label: "valley.water_map", SRGB: false, Mipmaps: true, Retained: true})
	if err != nil {
		albedo.close()
		return fmt.Errorf("water map texture: %w", err)
	}
	waterBG, err := render3d.BindTexture(r.cx, dev, r.texLayout, waterMap, r.sampler)
	if err != nil {
		albedo.close()
		_ = waterMap.Close()
		return fmt.Errorf("water map bind group: %w", err)
	}
	res.albedo.close()
	if res.waterMapTex != nil {
		_ = res.waterMapTex.Close()
	}
	res.albedo = albedo
	res.waterMapTex = waterMap
	res.waterBG = waterBG
	res.albedoRes = albedoSize
	res.waterMapRes = waterSize
	return nil
}

// clearInstances closes the prop and shadow instance buffers on res.
func clearInstances(res *mapResources) {
	for _, b := range res.instances {
		if b != nil {
			_ = b.Close()
		}
	}
	res.instances = nil
	res.instCounts = nil
	if res.shadows != nil {
		_ = res.shadows.Close()
		res.shadows = nil
	}
	res.shadowCount = 0
}

// uploadInstances rebuilds the prop instance buffers and dynamic shadow
// instances for m into res, closing any previous ones first.
func (r *Renderer) uploadInstances(dev *gpu.Device, m *mapgen.Map, res *mapResources) error {
	clearInstances(res)
	var firstErr error
	setErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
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
		// x: leafy crowns and shrubs; y: flexible meadow plants; z: stone
		// (snow-capped in deep winter). Wood and stone must not inherit leaf
		// highlights or wind from their tint.
		var material math3d.Vec4
		if idx < r.layouts.rockStart {
			material.X = 1
		} else if idx >= r.layouts.grass {
			material.Y = 1
		} else {
			material.Z = 1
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

	// Build the dynamic ground-shadow instances. custom = (castHeight,
	// radialSize, strength, majorLength); the shader stretches each ellipse
	// along the current sun/moon direction.
	var shadowTransforms []math3d.Mat4
	var shadowCustom []math3d.Vec4
	addShadow := func(pos mapgen.Vec3, height, rad, strength, major float32) {
		tf := math3d.TRS(
			math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z},
			math3d.QuatIdentity(),
			math3d.Vec3{X: 1, Y: 1, Z: 1},
		)
		shadowTransforms = append(shadowTransforms, tf)
		shadowCustom = append(shadowCustom, math3d.Vec4{X: height, Y: rad, Z: strength, W: major})
	}
	for i := range m.Trees {
		t := &m.Trees[i]
		if t.Kind == mapgen.TreeConifer {
			rad := float32(1.90) * t.Scale
			addShadow(t.Pos, 5.40*t.Scale, rad, 0.22, rad+0.70*t.Scale)
		} else {
			rad := float32(2.45) * t.Scale
			addShadow(t.Pos, 4.90*t.Scale, rad, 0.22, rad+0.90*t.Scale)
		}
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		rad := float32(0.90) * b.Scale
		addShadow(b.Pos, 0.82*b.Scale, rad, 0.14, rad*1.20)
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		rad := float32(0.60) * rk.Scale
		addShadow(rk.Pos, 0.45*rk.Scale, rad, 0.18, rad*1.25)
	}
	if len(shadowTransforms) > 0 {
		buf, err := render3d.NewInstanceBuffer(r.cx, dev, render3d.InstanceBufferOptions{
			Label:    "valley.shadows",
			Capacity: len(shadowTransforms),
			Retained: true,
		})
		if err != nil {
			setErr(err)
		} else if err := buf.Write(shadowTransforms, nil, shadowCustom); err != nil {
			setErr(err)
			_ = buf.Close()
		} else {
			res.shadows = buf
			res.shadowCount = uint32(len(shadowTransforms))
		}
	}

	res.instances = make([]*render3d.InstanceBuffer, r.layouts.total)
	res.instCounts = make([]uint32, r.layouts.total)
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
		res.instances[i] = buf
		res.instCounts[i] = uint32(n)
	}

	return firstErr
}

func clearFarmResources(res *mapResources) {
	for _, c := range res.custom {
		c.close()
	}
	res.custom = nil
}

// uploadFarmResources rebuilds only the farm overlay batches (fence meshes and
// instanced wheat stalks) from custom structures. Natural prop instance buffers
// stay untouched so placing a farm never rearranges trees, rocks or ground cover.
func (r *Renderer) uploadFarmResources(dev *gpu.Device, m *mapgen.Map, res *mapResources) error {
	clearFarmResources(res)
	var firstErr error
	setErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	white := assets.LinearInstanceColor([3]float32{1, 1, 1})
	structureMaterial := math3d.Vec4{Z: 1} // stone flag: snow caps in deep winter
	for fi := range m.Structures {
		st := &m.Structures[fi]
		if st.Kind != mapgen.StructureFarm || len(st.Poly) == 0 {
			continue
		}
		poly := make([][2]float32, len(st.Poly))
		for i, p := range st.Poly {
			poly[i] = [2]float32{p.X, p.Z}
		}
		mesh := assets.FenceMesh(poly, m.HeightAt)
		if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
			continue
		}
		cp, err := uploadCustomProp(r.cx, dev, fmt.Sprintf("valley.farm_fence_%d", fi), mesh,
			[]math3d.Mat4{math3d.TRS(math3d.Vec3{}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})},
			[]core.Color{white}, []math3d.Vec4{structureMaterial})
		if err != nil {
			setErr(err)
			continue
		}
		res.custom = append(res.custom, cp)
	}
	// Farm wheat stalks are drawn as their own instanced batch using StalkMesh
	// with wind enabled; natural ground cover stays in its original buffers.
	var transforms []math3d.Mat4
	var colors []core.Color
	var materials []math3d.Vec4
	for fi := range m.Structures {
		st := &m.Structures[fi]
		if st.Kind != mapgen.StructureFarm {
			continue
		}
		for _, tf := range m.FarmWheat(st) {
			q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), tf.RotY)
			transforms = append(transforms, math3d.TRS(
				math3d.Vec3{X: tf.Pos.X, Y: tf.Pos.Y, Z: tf.Pos.Z}, q,
				math3d.Vec3{X: tf.Scale, Y: tf.Scale, Z: tf.Scale}))
			colors = append(colors, assets.LinearInstanceColor(tf.Color))
			materials = append(materials, math3d.Vec4{Y: 1})
		}
	}
	if len(transforms) > 0 {
		cp, err := uploadCustomProp(r.cx, dev, "valley.farm_wheat", assets.StalkMesh(), transforms, colors, materials)
		if err != nil {
			setErr(err)
		} else {
			res.custom = append(res.custom, cp)
		}
	}
	res.farmKey = m.StructureKey(mapgen.StructureFarm)
	return firstErr
}

// buildingLocalCells converts a building's absolute grid cells to the
// footprint-local 0-based cell list and a stable shape key shared by every
// cottage with the same polyomino outline.
func buildingLocalCells(b *mapgen.Structure) ([][2]int, string) {
	if len(b.Cells) == 0 {
		return nil, ""
	}
	minX, minZ := b.Cells[0].X, b.Cells[0].Z
	for _, c := range b.Cells[1:] {
		if c.X < minX {
			minX = c.X
		}
		if c.Z < minZ {
			minZ = c.Z
		}
	}
	rel := make([][2]int, len(b.Cells))
	var key strings.Builder
	for i, c := range b.Cells {
		rx, rz := c.X-minX, c.Z-minZ
		rel[i] = [2]int{rx, rz}
		fmt.Fprintf(&key, "%d,%d;", rx, rz)
	}
	return rel, key.String()
}

// uploadBuildingResources rebuilds only the cottage mesh groups, their
// instances and their shadow buffer from cottage Structures. Terrain, textures,
// natural props and farm overlays stay untouched so placement is cheap.
func (r *Renderer) uploadBuildingResources(dev *gpu.Device, m *mapgen.Map, res *mapResources) error {
	clearBuildingResources(res)
	type cottageGroup struct {
		cells          [][2]int
		poly           [][2]float32
		boundarySmooth bool
		transforms     []math3d.Mat4
		colors         []core.Color
		materials      []math3d.Vec4
	}
	type cottageOrder struct {
		key   string
		group *cottageGroup
	}
	var groups []cottageOrder
	byKey := make(map[string]*cottageGroup, len(m.Structures))
	white := assets.LinearInstanceColor([3]float32{1, 1, 1})
	structureMaterial := math3d.Vec4{Z: 1}
	var shadowTransforms []math3d.Mat4
	var shadowCustom []math3d.Vec4
	for i := range m.Structures {
		b := &m.Structures[i]
		if b.Kind != mapgen.StructureCottage {
			continue
		}
		cells, key := buildingLocalCells(b)
		if len(cells) == 0 {
			continue
		}
		// Boundary options change mesh walls/openings even for the same cells.
		key = fmt.Sprintf("%s|%v,%v,%d,%.4f", key, b.Boundary.Smooth, b.Boundary.Organic, b.Boundary.CornerCuts, b.Boundary.Simplify)
		g := byKey[key]
		if g == nil {
			g = &cottageGroup{cells: cells, boundarySmooth: b.Boundary.Smooth}
			if b.Boundary.Smooth && len(b.Poly) >= 3 {
				g.poly = make([][2]float32, len(b.Poly))
				for pi, pt := range b.Poly {
					g.poly[pi] = [2]float32{pt.X - b.Pos.X, pt.Z - b.Pos.Z}
				}
			}
			byKey[key] = g
			groups = append(groups, cottageOrder{key: key, group: g})
		}
		q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), b.Rot)
		bPos := math3d.Vec3{X: b.Pos.X, Y: b.Pos.Y, Z: b.Pos.Z}
		g.transforms = append(g.transforms, math3d.TRS(bPos, q, math3d.Vec3{X: 1, Y: 1, Z: 1}))
		g.colors = append(g.colors, white)
		g.materials = append(g.materials, structureMaterial)
		halfMin := min32(b.Width, b.Depth) * 0.5
		halfMax := max32(b.Width, b.Depth) * 0.5
		shadowTransforms = append(shadowTransforms, math3d.TRS(
			bPos,
			math3d.QuatIdentity(),
			math3d.Vec3{X: 1, Y: 1, Z: 1},
		))
		shadowCustom = append(shadowCustom, math3d.Vec4{
			X: assets.CottageCellsHeight(cells) * 0.82,
			Y: halfMin * 0.84,
			Z: 0.26,
			W: halfMax * 0.72,
		})
	}
	var firstErr error
	setErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	for gi, cg := range groups {
		var mesh *assets.PropMesh
		if cg.group.boundarySmooth && len(cg.group.poly) >= 3 {
			mesh = assets.CottageMeshCellsBoundary(cg.group.cells, cg.group.poly)
		} else {
			mesh = assets.CottageMeshCells(cg.group.cells)
		}
		cp, err := uploadCustomProp(r.cx, dev, fmt.Sprintf("valley.cottage_%d_%d", gi, len(cg.group.transforms)),
			mesh, cg.group.transforms, cg.group.colors, cg.group.materials)
		if err != nil {
			setErr(err)
			continue
		}
		res.buildings = append(res.buildings, cp)
	}
	if len(shadowTransforms) > 0 {
		buf, err := render3d.NewInstanceBuffer(r.cx, dev, render3d.InstanceBufferOptions{
			Label:    "valley.building_shadows",
			Capacity: len(shadowTransforms),
			Retained: true,
		})
		if err != nil {
			setErr(err)
		} else if err := buf.Write(shadowTransforms, nil, shadowCustom); err != nil {
			setErr(err)
			_ = buf.Close()
		} else {
			res.buildingShadows = buf
			res.buildingShadowCount = uint32(len(shadowTransforms))
		}
	}
	res.buildingKey = m.StructureKey(mapgen.StructureCottage)
	return firstErr
}

// uploadCustomProp uploads a map-dependent structure mesh and its instance
// buffer so it draws through the shared instanced props pipeline.
func uploadCustomProp(cx *core.Scope, dev *gpu.Device, label string, mesh *assets.PropMesh, transforms []math3d.Mat4, colors []core.Color, materials []math3d.Vec4) (*customProp, error) {
	vbBytes, ibBytes := mesh.Pack()
	vb, err := dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    label + ".vb",
		Data:     vbBytes,
		Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
		Retained: true,
	})
	if err != nil {
		return nil, fmt.Errorf("%s vertex buffer: %w", label, err)
	}
	ib, err := dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    label + ".ib",
		Data:     ibBytes,
		Usage:    gpu.UsageIndex | gpu.UsageCopyDst,
		Retained: true,
	})
	if err != nil {
		_ = vb.Close()
		return nil, fmt.Errorf("%s index buffer: %w", label, err)
	}
	inst, err := render3d.NewInstanceBuffer(cx, dev, render3d.InstanceBufferOptions{
		Label:    label + ".instances",
		Capacity: len(transforms),
		Retained: true,
	})
	if err != nil {
		_ = vb.Close()
		_ = ib.Close()
		return nil, fmt.Errorf("%s instance buffer: %w", label, err)
	}
	if err := inst.Write(transforms, colors, materials); err != nil {
		_ = vb.Close()
		_ = ib.Close()
		_ = inst.Close()
		return nil, fmt.Errorf("%s instance data: %w", label, err)
	}
	return &customProp{
		label:      label,
		vb:         vb,
		ib:         ib,
		indexCount: uint32(len(mesh.Indices)),
		instances:  inst,
		count:      uint32(len(transforms)),
	}, nil
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// updateMap updates the currently uploaded map in place when its geometry
// (heights/water/fields) matches the previous map. Only changed layers are
// rebuilt: surface textures when SurfaceKey/resolution changed, and prop/shadow
// instances when PropKey changed. Returns false when a full rebuild is needed.
func (r *Renderer) updateMap(dev *gpu.Device, m *mapgen.Map, rev uint64) bool {
	if !r.ready || dev == nil || m == nil || r.current.terrainMesh == nil || r.current.waterMesh == nil || !r.current.albedo.valid() {
		return false
	}
	if r.current.geometryKey != m.Params.GeometryKey() {
		return false
	}
	start := time.Now()
	surf := m.Params.SurfaceKey()
	props := m.Params.PropKey()
	textures := false
	if r.current.surfaceKey != surf || r.current.albedoRes != m.AlbedoResolution() || r.current.waterMapRes != m.WaterMapResolution() {
		if err := r.uploadSurfaceTextures(dev, &r.current, m); err != nil {
			r.lastErr = err
			log.Printf("map surface update failed: rev=%d %v", rev, err)
			return false
		}
		r.current.surfaceKey = surf
		textures = true
	} else if r.stream != nil {
		// A pending stream is not needed if the existing texture is reused.
		r.discardAlbedoStream()
	}
	rebuilt := false
	if r.current.propKey != props {
		if err := r.uploadInstances(dev, m, &r.current); err != nil {
			r.lastErr = err
			log.Printf("map instance update failed: rev=%d %v", rev, err)
			return false
		}
		r.current.propKey = props
		rebuilt = true
	}
	buildings := false
	if r.current.buildingKey != m.StructureKey(mapgen.StructureCottage) {
		if err := r.uploadBuildingResources(dev, m, &r.current); err != nil {
			r.lastErr = err
			log.Printf("map building update failed: rev=%d %v", rev, err)
			return false
		}
		buildings = true
	}
	farms := false
	if r.current.farmKey != m.StructureKey(mapgen.StructureFarm) {
		if err := r.uploadFarmResources(dev, m, &r.current); err != nil {
			r.lastErr = err
			log.Printf("map farm update failed: rev=%d %v", rev, err)
			return false
		}
		farms = true
	}
	r.current.params = m.Params
	r.current.season = m.Params.Season
	r.current.waterY = m.WaterY
	r.current.riverX = m.River.Direction.X
	r.current.riverZ = m.River.Direction.Z
	r.current.rev = rev
	r.uploadedRev = rev
	r.uploadCount++
	log.Printf("map updated: rev=%d textures=%v instances=%v buildings=%v farms=%v albedo=%d upload=%s",
		rev, textures, rebuilt, buildings, farms, m.AlbedoResolution(), time.Since(start).Round(time.Millisecond))
	return true
}

// uploadMap uploads the heightfield mesh, terrain/water textures and all prop
// instance buffers for m into r.current. The caller has already closed or moved
// the previous current resources.
func (r *Renderer) uploadMap(dev *gpu.Device, m *mapgen.Map, rev uint64) {
	if !r.ready || dev == nil || m == nil {
		return
	}
	start := time.Now()
	r.dev = dev
	res := &r.current
	res.rev = rev
	res.season = m.Params.Season
	res.params = m.Params
	res.geometryKey = m.Params.GeometryKey()
	res.surfaceKey = m.Params.SurfaceKey()
	res.propKey = m.Params.PropKey()
	res.albedoRes = m.AlbedoResolution()
	res.waterMapRes = m.WaterMapResolution()
	res.waterY = m.WaterY
	res.riverX = m.River.Direction.X
	res.riverZ = m.River.Direction.Z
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
		res.terrainMesh = terrain
	}
	// Lake and sloping stream share the same wet-cell mesh.
	water, err := render3d.UploadMesh(r.cx, dev, waterPlaneMesh(m), render3d.MeshUpload{Label: "valley.water", Retained: true})
	setErr(err)
	if water != nil {
		res.waterMesh = water
	}
	// Upload albedo + water-map textures, replacing any older ones only once
	// the new uploads have succeeded.
	if res.waterMapTex != nil {
		_ = res.waterMapTex.Close()
		res.waterMapTex = nil
	}
	if err := r.uploadSurfaceTextures(dev, res, m); err != nil {
		setErr(err)
	}

	if err := r.uploadInstances(dev, m, res); err != nil {
		setErr(err)
	}
	if err := r.uploadBuildingResources(dev, m, res); err != nil {
		setErr(err)
	}
	if err := r.uploadFarmResources(dev, m, res); err != nil {
		setErr(err)
	}

	r.uploadedRev = rev
	r.uploadCount++
	if firstErr != nil {
		r.lastErr = firstErr
		log.Printf("map render upload failed: rev=%d %v", rev, firstErr)
	} else {
		log.Printf("map rendered: rev=%d trees=%d upload=%s", rev, m.Stats.Trees, time.Since(start).Round(time.Millisecond))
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

func (r *Renderer) writeScene(dev *gpu.Device, buf *gpu.Buffer, elapsed float32, res *mapResources, fade, tod float32) {
	var data [sceneUniformSize]byte
	put4 := func(off int, x, y, z, w float32) {
		binary.LittleEndian.PutUint32(data[off+0:], math.Float32bits(x))
		binary.LittleEndian.PutUint32(data[off+4:], math.Float32bits(y))
		binary.LittleEndian.PutUint32(data[off+8:], math.Float32bits(z))
		binary.LittleEndian.PutUint32(data[off+12:], math.Float32bits(w))
	}
	light := LightingAt(tod, res.season)
	put4(0, light.SunDir[0], light.SunDir[1], light.SunDir[2], light.SunIntensity) // sun_dir.w = direct light intensity
	put4(16, light.SunColor[0], light.SunColor[1], light.SunColor[2], 0)           // linear direct light color
	// ambient.rgb holds the already-combined linear ambient vector; alpha = 1.
	put4(32, light.Ambient[0], light.Ambient[1], light.Ambient[2], 1.0)
	sky := assets.SRGBLinear(light.Sky)
	put4(48, sky.X, sky.Y, sky.Z, light.FogRate) // sky/fog color (linear) + fog rate
	put4(64, elapsed, res.waterY, res.riverX, res.riverZ)
	put4(80, fade, float32(res.season), 0, 0) // crossfade progress + season for shader details
	put4(96, light.ShadowTint[0], light.ShadowTint[1], light.ShadowTint[2], light.ShadowOpacity)
	dev.WriteBuffer(buf, 0, data[:])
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

func (r *Renderer) drawScene(pass *gpu.RenderPass, res *mapResources, sceneGroup *gpu.BindGroup) {
	// Terrain (opaque, writes depth).
	if res.terrainMesh != nil && res.terrainMesh.Valid() && res.albedo.valid() && r.terrainPipe != nil && r.terrainPipe.Valid() {
		pass.SetPipeline(r.terrainPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		pass.SetBindGroup(2, res.albedo.bg)
		res.terrainMesh.Draw(pass)
	}
	// Water (opaque, depth-tested against the terrain).
	if res.waterMesh != nil && res.waterMesh.Valid() && res.waterBG != nil && res.waterBG.Valid() && r.waterPipe != nil && r.waterPipe.Valid() {
		pass.SetPipeline(r.waterPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		pass.SetBindGroup(2, res.waterBG)
		res.waterMesh.Draw(pass)
	}
	// Dynamic ground shadows (alpha-blended decals over terrain/water). Natural
	// props and buildings have separate buffers so adding a cottage does not
	// rebuild the forest's shadows.
	if r.shadowPipe != nil && r.shadowPipe.Valid() && r.shadowMeshVB != nil && r.shadowMeshIB != nil &&
		((res.shadows != nil && res.shadows.Valid() && res.shadowCount > 0) ||
			(res.buildingShadows != nil && res.buildingShadows.Valid() && res.buildingShadowCount > 0)) {
		pass.SetPipeline(r.shadowPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		pass.SetVertexBuffer(0, r.shadowMeshVB, 0)
		pass.SetIndexBuffer(r.shadowMeshIB, gpu.IndexUint32, 0)
		if res.shadows != nil && res.shadows.Valid() && res.shadowCount > 0 {
			pass.SetVertexBuffer(1, res.shadows.Buffer(), 0)
			pass.DrawIndexedInstanced(r.shadowIndices, res.shadowCount, 0, 0, 0)
		}
		if res.buildingShadows != nil && res.buildingShadows.Valid() && res.buildingShadowCount > 0 {
			pass.SetVertexBuffer(1, res.buildingShadows.Buffer(), 0)
			pass.DrawIndexedInstanced(r.shadowIndices, res.buildingShadowCount, 0, 0, 0)
		}
	}
	// Instanced props.
	if r.propsPipe != nil && r.propsPipe.Valid() {
		pass.SetPipeline(r.propsPipe)
		pass.SetBindGroup(0, r.camBuf.BindGroup())
		pass.SetBindGroup(1, sceneGroup)
		for i := range r.propMeshes {
			if i >= len(res.instances) || res.instances[i] == nil || res.instCounts[i] == 0 {
				continue
			}
			pm := &r.propMeshes[i]
			if pm.vb == nil || pm.ib == nil || !pm.vb.Valid() || !pm.ib.Valid() {
				continue
			}
			pass.SetVertexBuffer(0, pm.vb, 0)
			pass.SetVertexBuffer(1, res.instances[i].Buffer(), 0)
			pass.SetIndexBuffer(pm.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(pm.indexCount, res.instCounts[i], 0, 0, 0)
		}
		for _, cp := range res.custom {
			if cp == nil || cp.count == 0 || cp.vb == nil || cp.ib == nil || cp.instances == nil || cp.instances.Buffer() == nil {
				continue
			}
			if !cp.vb.Valid() || !cp.ib.Valid() {
				continue
			}
			pass.SetVertexBuffer(0, cp.vb, 0)
			pass.SetVertexBuffer(1, cp.instances.Buffer(), 0)
			pass.SetIndexBuffer(cp.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(cp.indexCount, cp.count, 0, 0, 0)
		}
		for _, cp := range res.buildings {
			if cp == nil || cp.count == 0 || cp.vb == nil || cp.ib == nil || cp.instances == nil || cp.instances.Buffer() == nil {
				continue
			}
			if !cp.vb.Valid() || !cp.ib.Valid() {
				continue
			}
			pass.SetVertexBuffer(0, cp.vb, 0)
			pass.SetVertexBuffer(1, cp.instances.Buffer(), 0)
			pass.SetIndexBuffer(cp.ib, gpu.IndexUint32, 0)
			pass.DrawIndexedInstanced(cp.indexCount, cp.count, 0, 0, 0)
		}
	}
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
		Retained:    true,
	})
	if err != nil {
		_ = oldRT.Close()
		return fmt.Errorf("transition new target: %w", err)
	}
	bg, err := r.dev.CreateBindGroupDesc(r.cx, gpu.BindGroupDesc{
		Label:  "valley.transition_bind",
		Layout: r.compositeLB,
		Entries: []gpu.BindGroupEntry{
			{Binding: 0, Texture: oldRT.Color},
			{Binding: 1, Texture: newRT.Color},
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
	return nil
}

func (r *Renderer) drawTransition(frame *gpu.Frame, w, h int, elapsed, fade, tod float32) error {
	if r.compositePipe == nil || !r.compositePipe.Valid() || r.compositeVB == nil || !r.compositeVB.Valid() {
		return errors.New("valley: transition composite pipeline unavailable")
	}
	if err := r.ensureTransitionTargets(w, h); err != nil {
		return err
	}
	clear := core.RGB(LightingAt(tod, r.current.season).ClearColor)
	r.writeScene(r.dev, r.prevSceneBuf, elapsed, &r.previous, 1, tod)
	r.writeScene(r.dev, r.sceneBuf, elapsed, &r.current, fade, tod)

	oldPass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label: "valley.transition.old",
		ColorAttachments: []gpu.ColorAttachment{{
			Texture:    r.transOld.Color,
			LoadOp:     gpu.LoadClear,
			StoreOp:    gpu.StoreStore,
			ClearColor: clear,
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
	r.drawScene(oldPass, &r.previous, r.prevSceneGroup)
	oldPass.End()

	newPass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label: "valley.transition.new",
		ColorAttachments: []gpu.ColorAttachment{{
			Texture:    r.transNew.Color,
			LoadOp:     gpu.LoadClear,
			StoreOp:    gpu.StoreStore,
			ClearColor: clear,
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
	r.drawScene(newPass, &r.current, r.sceneGroup)
	newPass.End()

	compPass := frame.BeginRenderPass(gpu.RenderPassDesc{
		Label: "valley.transition.composite",
		ColorAttachments: []gpu.ColorAttachment{{
			LoadOp:     gpu.LoadClear,
			StoreOp:    gpu.StoreStore,
			ClearColor: clear,
		}},
	})
	if compPass == nil {
		return errors.New("valley: begin composite pass failed")
	}
	compPass.SetPipeline(r.compositePipe)
	compPass.SetBindGroup(0, r.sceneGroup)
	compPass.SetBindGroup(1, r.transBG)
	compPass.SetVertexBuffer(0, r.compositeVB, 0)
	compPass.Draw(3, 0)
	compPass.End()

	frame.Submit()
	r.frames++
	return nil
}

// Draw renders one frame of the valley. elapsed is the animation clock and m
// is the current generated map; rev lets the renderer avoid re-uploading the
// same map twice. fade < 1 blends from the previously uploaded map to m.
func (r *Renderer) Draw(frame *gpu.Frame, cam *scene3d.Camera, m *mapgen.Map, rev uint64, elapsed float32, fade float32, tod float32) error {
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
		fast := false
		if !r.keepPreviousOnUpload && !r.hasPrevious {
			fast = r.updateMap(dev, m, rev)
		}
		if !fast {
			if r.keepPreviousOnUpload && r.uploadedRev != 0 {
				r.previous.close()
				r.previous = r.current
				r.current = mapResources{}
				r.hasPrevious = true
			} else {
				r.previous.close()
				r.previous = mapResources{}
				r.hasPrevious = false
				r.current.close()
				r.current = mapResources{}
			}
			r.keepPreviousOnUpload = false
			r.uploadMap(dev, m, rev)
		}
	}
	if fade >= 1 && r.hasPrevious {
		r.previous.close()
		r.hasPrevious = false
	}
	cam.SetViewport(float32(w), float32(h))
	r.camBuf.WriteCamera(cam)

	if fade < 1 && r.hasPrevious {
		if err := r.drawTransition(frame, w, h, elapsed, fade, tod); err == nil {
			return nil
		} else {
			r.lastErr = err
		}
	}

	light := LightingAt(tod, r.current.season)
	r.writeScene(dev, r.sceneBuf, elapsed, &r.current, 1, tod)
	pass := frame.BeginRenderPass(gpu.RenderPassDesc{Label: "valley.forward"})
	if pass == nil {
		return errors.New("valley: begin render pass failed")
	}
	pass.ClearColor(core.RGB(light.ClearColor))
	pass.ClearDepth(1)
	r.drawScene(pass, &r.current, r.sceneGroup)
	pass.End()
	frame.Submit()
	r.frames++
	return nil
}
