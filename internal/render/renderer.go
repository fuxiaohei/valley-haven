// Package render owns the GPU renderer, custom WGSL shaders, terrain/water
// mesh construction and render integration for Valleyhaven. Orbit camera math
// and operating-camera target selection live in internal/render/camera.
package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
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
	// Near-camera LOD0 natural prop meshes sit after the shared grass/flower/
	// stalk slots so the original LOD1 layout never moves.
	lodBroadleafStart int
	lodBroadleafCount int
	lodConiferStart   int
	lodConiferCount   int
	lodBushStart      int
	lodBushCount      int
	lodRockStart      int
	lodRockCount      int
	lodGrass          int
	lodFlower         int
	total             int
}

// customProp is a map-dependent procedural structure mesh (a thatched cottage
// size variant or a farm's fence loop) with its own instance buffer and
// uploaded vertex/index buffers.
type customProp struct {
	label      string
	vb, ib     *gpu.Buffer
	indexCount uint32
	instances  *compactInstanceBuffer
	count      uint32
	bounds     math3d.AABB
	// mode selects the specialized props pipeline (leaf/stone/simple) matching
	// this batch's material flags; 0 keeps the general wood/yard/stone shader.
	mode int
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

// renderer owns every GPU resource for the valley view. setup() runs on the
// gpu.View OnReady callback (and again after device loss); uploadMap() rebuilds
// the map-dependent mesh, textures and instance buffers when a new map is
// generated.
type Renderer struct {
	cx  *core.Scope
	dev *gpu.Device
	// theme is the immutable asset/material description for the next Setup.
	// The zero value falls back to the valley bundle, so renderer-only tests
	// keep compiling without a catalog.
	theme kit.Bundle
	// fogStart is camera distance to target + ~22m, written into scene.fade.z.
	fogStart float32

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
	heightSampler  *render3d.GPUSampler
	heightLayout   *gpu.BindGroupLayout

	terrainPipe     *gpu.Pipeline
	waterPipe       *gpu.Pipeline
	waterEarlyPipe  *gpu.Pipeline
	waterDeepPipe   *gpu.Pipeline
	shadowMaskPipe  *gpu.Pipeline
	shadowRoofPipe  *gpu.Pipeline
	shadowPostPipe  *gpu.Pipeline
	shadowTreePipe  *gpu.Pipeline
	shadowSmallPipe *gpu.Pipeline
	contactPipe     *gpu.Pipeline
	shadowApplyPipe *gpu.Pipeline
	propsPipe       *gpu.Pipeline
	propsLeafPipe   *gpu.Pipeline
	propsStonePipe  *gpu.Pipeline
	propsSimplePipe *gpu.Pipeline

	// shadeOffBG is the 1x1 zero-coverage fallback bound for the terrain's
	// canopy-shade group when the shade layer is toggled off: no shade means
	// black (0 coverage), anything else would darken the whole map.
	shadeOffBG  *gpu.BindGroup
	shadeOffTex *render3d.GPUTexture

	// shadowLayers gates the 0.1.6 shadow layers (contact/shade/dir) for
	// art-review ablations. Test tooling via VALLEYHAVEN_SHADOW_LAYERS only.
	shadowLayers    ShadowLayers
	shadowLayersSet bool
	compositePipe   *gpu.Pipeline
	compositeLB     *gpu.BindGroupLayout
	compositeVB     *gpu.Buffer
	postPipe        *gpu.Pipeline
	// Test/art-fixture switch only. Zero value keeps the single production
	// grade enabled; production code never turns it off or exposes an option.
	postGradeDisabled bool
	// 0.2.2 nearby precipitation particles: one transparent instanced pipeline
	// and two upload slots (main/previous and next crossfade side).
	precipPipe    *gpu.Pipeline
	precipBufs    [2]*gpu.Buffer
	precipScratch []byte
	// 0.2.4 seasonal petals/leaves: one transparent instanced pipeline and two
	// upload slots (main/previous and next crossfade side). CPU instance
	// scratch and candidate scratch are reused every frame.
	fallingPipe       *gpu.Pipeline
	fallingBufs       [2]*gpu.Buffer
	fallingScratch    []byte
	fallingCandidates []fallingCandidate
	fallingLastCount  int
	// 0.2.5 ambient life (fireflies, butterflies, one bird flock): one shared
	// transparent instanced pipeline and two upload slots for the crossfade
	// sides. Scratch buffers are reused every frame.
	lifePipe       *gpu.Pipeline
	lifeBufs       [2]*gpu.Buffer
	lifeScratch    []byte
	lifeCandidates []lifeCandidate
	lifeEligible   []lifeEligible
	lifeLast       lifeCounts
	// 0.2.3 art-fixture switch only: non-nil forces one atmosphere state for
	// both season sides so a review shot can isolate the cloud timing or
	// reproduce the pre-0.2.3 baseline. Production never sets it.
	atmosphereFixture *environment.Atmosphere
	// 0.1.9-2 render-time style switches (zero value = production defaults).
	sdan    SdanTuning
	sdanSet bool
	// 0.1.6 r02 directional shadow receiver: caster silhouettes rasterise into
	// a view-fitted world-space orthographic coverage texture, now sampled
	// directly by the terrain pass (folded in Phase 4) to seed the scene alpha
	// mask.
	shadowPatchVB         *gpu.Buffer
	shadowPatchIB         *gpu.Buffer
	shadowPatchIndices    uint32
	shadowMaskMapLayout   *gpu.BindGroupLayout
	terrainShadowLayout   *gpu.BindGroupLayout
	shadowMaskMapBG       *gpu.BindGroup
	shadowMaskBuf         *gpu.Buffer
	shadowMaskTargets     [2]*gpu.RenderTarget
	shadowPostMaskTargets [2]*gpu.RenderTarget
	// Phase 4: mask render cache (per crossfade slot) and mapping uniform
	// dedupe. Mask targets are retained and only redrawn when the mapping,
	// sun/shadow lighting or directional caster batches change.
	shadowMaskCache       [2]shadowMaskCacheEntry
	shadowCasterVersion   uint64
	shadowMapWritten      shadowMaskMapping
	shadowMapWrittenValid bool

	propMeshes []uploadedPropMesh
	propBounds []math3d.AABB
	layouts    propLayouts

	// Isolated title-screen asset preview diorama (branch/sprig prototypes).
	// Built lazily on first use and kept out of mapResources so it never
	// touches map upload, LOD or shadow caches.
	previewBatches []*customProp
	previewReady   bool
	previewKey     string

	// 0.1.8 review style; the zero value is the production presentation
	// (plaster facade, reduced layered thatch, light fence, extra props).
	yardStyle buildmesh.YardStyle
	// yardStyleSet is only true when an art fixture explicitly selected a
	// review style through SetYardStyle; production uses the theme provider.
	yardStyleSet bool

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

	// Offscreen scene target used for the fullscreen color-grade pass.
	postRT        *gpu.RenderTarget
	postBG        *gpu.BindGroup
	postW         int
	postH         int
	resourceStats renderResourceCounters
	perf          renderPerfCounters
	shadowBounds  shadowBoundsCache
	lod           lodCache

	// Streaming albedo texture accumulated from background generator tiles.
	stream            *albedoStream
	commitStreamToken uint64

	// samples is the active surface sample count (4 when the device supports
	// MSAA4x, otherwise 1). Every pipeline targeting the swapchain and the
	// season-transition targets share it.
	samples int
}

func (r *Renderer) closePostTarget() {
	if r.postRT != nil {
		log.Printf("renderer: closing post target %dx%d", r.postW, r.postH)
		_ = r.postRT.Close()
		r.postRT = nil
		r.resourceStats.postClosed.Add(1)
	}
	r.postBG = nil
	r.postW, r.postH = 0, 0
}

func (r *Renderer) closeTransitionTargets() {
	closed := false
	if r.transOld != nil {
		log.Printf("renderer: closing transition target %dx%d", r.transW, r.transH)
		_ = r.transOld.Close()
		r.transOld = nil
		closed = true
	}
	if r.transNew != nil {
		_ = r.transNew.Close()
		r.transNew = nil
		closed = true
	}
	if closed {
		r.resourceStats.transitionClosed.Add(1)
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
	r.closePostTarget()
	if r.terrainPipe != nil {
		_ = r.terrainPipe.Close()
		r.terrainPipe = nil
	}
	if r.waterPipe != nil {
		_ = r.waterPipe.Close()
		r.waterPipe = nil
	}
	if r.waterEarlyPipe != nil {
		_ = r.waterEarlyPipe.Close()
		r.waterEarlyPipe = nil
	}
	if r.waterDeepPipe != nil {
		_ = r.waterDeepPipe.Close()
		r.waterDeepPipe = nil
	}
	if r.shadowMaskPipe != nil {
		_ = r.shadowMaskPipe.Close()
		r.shadowMaskPipe = nil
	}
	if r.shadowRoofPipe != nil {
		_ = r.shadowRoofPipe.Close()
		r.shadowRoofPipe = nil
	}
	if r.shadowPostPipe != nil {
		_ = r.shadowPostPipe.Close()
		r.shadowPostPipe = nil
	}
	if r.shadowTreePipe != nil {
		_ = r.shadowTreePipe.Close()
		r.shadowTreePipe = nil
	}
	if r.shadowSmallPipe != nil {
		_ = r.shadowSmallPipe.Close()
		r.shadowSmallPipe = nil
	}
	if r.contactPipe != nil {
		_ = r.contactPipe.Close()
		r.contactPipe = nil
	}
	if r.shadowApplyPipe != nil {
		_ = r.shadowApplyPipe.Close()
		r.shadowApplyPipe = nil
	}
	if r.shadeOffTex != nil {
		_ = r.shadeOffTex.Close()
		r.shadeOffTex = nil
	}
	if r.shadowPatchVB != nil {
		_ = r.shadowPatchVB.Close()
		r.shadowPatchVB = nil
	}
	if r.shadowPatchIB != nil {
		_ = r.shadowPatchIB.Close()
		r.shadowPatchIB = nil
	}
	if r.shadowMaskBuf != nil {
		_ = r.shadowMaskBuf.Close()
		r.shadowMaskBuf = nil
	}
	for i := range r.shadowMaskTargets {
		if r.shadowMaskTargets[i] != nil {
			_ = r.shadowMaskTargets[i].Close()
			r.shadowMaskTargets[i] = nil
		}
		if r.shadowPostMaskTargets[i] != nil {
			_ = r.shadowPostMaskTargets[i].Close()
			r.shadowPostMaskTargets[i] = nil
		}
	}
	r.shadowMaskMapLayout = nil
	r.terrainShadowLayout = nil
	r.shadowMaskMapBG = nil
	r.shadowMaskCache = [2]shadowMaskCacheEntry{}
	r.shadowCasterVersion = 0
	r.shadowMapWritten = shadowMaskMapping{}
	r.shadowMapWrittenValid = false
	r.shadowBounds = shadowBoundsCache{}
	r.lod = lodCache{}
	if r.propsPipe != nil {
		_ = r.propsPipe.Close()
		r.propsPipe = nil
	}
	if r.propsLeafPipe != nil {
		_ = r.propsLeafPipe.Close()
		r.propsLeafPipe = nil
	}
	if r.propsStonePipe != nil {
		_ = r.propsStonePipe.Close()
		r.propsStonePipe = nil
	}
	if r.propsSimplePipe != nil {
		_ = r.propsSimplePipe.Close()
		r.propsSimplePipe = nil
	}
	if r.compositePipe != nil {
		_ = r.compositePipe.Close()
		r.compositePipe = nil
	}
	if r.postPipe != nil {
		_ = r.postPipe.Close()
		r.postPipe = nil
	}
	if r.precipPipe != nil {
		_ = r.precipPipe.Close()
		r.precipPipe = nil
	}
	for i := range r.precipBufs {
		if r.precipBufs[i] != nil {
			_ = r.precipBufs[i].Close()
			r.precipBufs[i] = nil
		}
	}
	r.precipScratch = nil
	if r.fallingPipe != nil {
		_ = r.fallingPipe.Close()
		r.fallingPipe = nil
	}
	for i := range r.fallingBufs {
		if r.fallingBufs[i] != nil {
			_ = r.fallingBufs[i].Close()
			r.fallingBufs[i] = nil
		}
	}
	r.fallingScratch = nil
	r.fallingCandidates = nil
	if r.lifePipe != nil {
		_ = r.lifePipe.Close()
		r.lifePipe = nil
	}
	for i := range r.lifeBufs {
		if r.lifeBufs[i] != nil {
			_ = r.lifeBufs[i].Close()
			r.lifeBufs[i] = nil
		}
	}
	r.lifeScratch = nil
	r.lifeCandidates = nil
	r.lifeEligible = nil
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
	r.propBounds = nil
	r.closePreview()
	if r.sampler != nil {
		_ = r.sampler.Close()
		r.sampler = nil
	}
	if r.heightSampler != nil {
		_ = r.heightSampler.Close()
		r.heightSampler = nil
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
	r.shadeOffBG = nil
	r.sceneLayout = nil
	r.heightLayout = nil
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
	r.samples = 1
	if dev.Features().MSAA4x {
		r.samples = 4
	}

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
	// The packed height map samples nearest with manual bilinear interpolation
	// in the shadow vertex shader; filtering packed 16-bit values would corrupt
	// them at texel boundaries. The shared texture layout only declares
	// fragment visibility, so the vertex read needs its own layout.
	heightOpts := render3d.SamplerNearestClamp()
	heightOpts.Label = "valley.height_sampler"
	heightOpts.Retained = true
	if r.heightSampler, err = render3d.NewGPUSampler(cx, dev, heightOpts); err != nil {
		return fmt.Errorf("height sampler: %w", err)
	}
	r.heightLayout, err = dev.CreateBindGroupLayoutDesc(cx, gpu.BindGroupLayoutDesc{
		Label: "valley.height_layout",
		Entries: []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageVertex | gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageVertex | gpu.StageFragment, Type: gpu.BindingSampler},
		},
	})
	if err != nil {
		return fmt.Errorf("height layout: %w", err)
	}

	// World-space shadow mask mapping + sampling layouts (r02): the mask pass
	// only needs the mapping uniform; the terrain receiver samples the mask
	// texture with that same mapping.
	r.shadowMaskMapLayout, err = dev.CreateBindGroupLayoutDesc(cx, gpu.BindGroupLayoutDesc{
		Label: "valley.shadow_mask_map",
		Entries: []gpu.BindGroupLayoutEntry{{
			Binding: 0, Visibility: gpu.StageVertex, Type: gpu.BindingUniform,
		}},
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("shadow mask map layout: %w", err)
	}
	// Terrain group 2 combines albedo sampling with the directional shadow
	// lookup (uniform + both masks + sampler). The device limit is 4 bind
	// groups, so the folded receiver uses the existing terrain bind groups
	// instead of adding a fifth.
	r.terrainShadowLayout, err = dev.CreateBindGroupLayoutDesc(cx, gpu.BindGroupLayoutDesc{
		Label: "valley.terrain_shadow",
		Entries: []gpu.BindGroupLayoutEntry{
			{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 1, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
			{Binding: 2, Visibility: gpu.StageFragment, Type: gpu.BindingUniform},
			{Binding: 3, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 4, Visibility: gpu.StageFragment, Type: gpu.BindingTexture},
			{Binding: 5, Visibility: gpu.StageFragment, Type: gpu.BindingSampler},
		},
		Retained: true,
	})
	if err != nil {
		return fmt.Errorf("terrain shadow layout: %w", err)
	}
	if r.shadowMaskBuf, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.shadow_mask_map_uniform",
		Size:     16,
		Usage:    gpu.UsageUniform | gpu.UsageCopyDst,
		Retained: true,
	}); err != nil {
		return fmt.Errorf("shadow mask uniform: %w", err)
	}
	if r.shadowMaskMapBG, err = dev.CreateBindGroupDesc(cx, gpu.BindGroupDesc{
		Label:  "valley.shadow_mask_map_group",
		Layout: r.shadowMaskMapLayout,
		Entries: []gpu.BindGroupEntry{{
			Binding: 0, Buffer: r.shadowMaskBuf,
		}},
	}); err != nil {
		return fmt.Errorf("shadow mask map group: %w", err)
	}
	for i := range r.shadowMaskTargets {
		rt, err := dev.CreateRenderTarget(cx, gpu.RenderTargetDesc{
			Label:       fmt.Sprintf("valley.shadow_mask_%d", i),
			Width:       shadowMaskRes,
			Height:      shadowMaskRes,
			ColorFormat: gpu.FormatR8Unorm,
			Retained:    true,
		})
		if err != nil {
			return fmt.Errorf("shadow mask target %d: %w", i, err)
		}
		r.shadowMaskTargets[i] = rt
		postRT, err := dev.CreateRenderTarget(cx, gpu.RenderTargetDesc{
			Label:       fmt.Sprintf("valley.shadow_post_mask_%d", i),
			Width:       shadowPostMaskRes,
			Height:      shadowPostMaskRes,
			ColorFormat: gpu.FormatR8Unorm,
			Retained:    true,
		})
		if err != nil {
			return fmt.Errorf("shadow post mask target %d: %w", i, err)
		}
		r.shadowPostMaskTargets[i] = postRT
	}

	// 1x1 zero-coverage fallback for the terrain's canopy-shade group when the
	// 0.1.6 shade layer is toggled off: black = no canopy, no shader branch.
	offTex, err := render3d.UploadTexturePixels(cx, dev, render3d.PixelBuffer{
		Width: 1, Height: 1, Format: gpu.FormatRGBA8Unorm, Pixels: []byte{0, 0, 0, 255},
	}, render3d.TextureUpload{Label: "valley.shade_off", Retained: true})
	if err != nil {
		return fmt.Errorf("shade off texture: %w", err)
	}
	r.shadeOffTex = offTex
	if r.shadeOffBG, err = render3d.BindTexture(cx, dev, r.texLayout, offTex, r.sampler); err != nil {
		return fmt.Errorf("shade off bind group: %w", err)
	}

	// Compile the three WGSL programs.
	terrainSrc, err := r.materialTerrainSource()
	if err != nil {
		return fmt.Errorf("terrain material: %w", err)
	}
	terrainMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.terrain", Source: render3d.CameraWGSL + terrainSrc})
	if err != nil {
		return fmt.Errorf("terrain shader: %w", err)
	}

	targets := []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}}
	depth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: true, DepthCompare: gpu.CompareLess}
	// Terrain writes opaque color and seeds the scene alpha channel with
	// directional shadow coverage (alpha replace: the target was cleared to 0
	// and terrain is the first scene draw), replacing the old second
	// terrain-mesh receiver pass.
	terrainBlend := &gpu.BlendState{
		Color: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendZero, Operation: gpu.BlendAdd},
		Alpha: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendZero, Operation: gpu.BlendAdd},
	}
	terrainTargets := []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: terrainBlend}}

	r.terrainPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.terrain",
		Vertex:        gpu.ShaderStage{Module: terrainMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: terrainMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout, r.terrainShadowLayout, r.texLayout},
		VertexBuffers: []gpu.VertexBufferLayout{render3d.MeshVertexLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullBack},
		DepthStencil:  depth,
		Targets:       terrainTargets,
		SampleCount:   r.samples,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("terrain pipeline: %w", err)
	}
	makeWaterPipe := func(mode int, label string) (*gpu.Pipeline, error) {
		src, err := r.materialWaterSource(mode)
		if err != nil {
			return nil, fmt.Errorf("%s material: %w", label, err)
		}
		mod, err := gpu.CompileShader(gpu.ShaderDesc{Label: label, Source: render3d.CameraWGSL + src})
		if err != nil {
			return nil, fmt.Errorf("%s shader: %w", label, err)
		}
		pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
			Label:         label,
			Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout, r.texLayout},
			VertexBuffers: []gpu.VertexBufferLayout{render3d.MeshVertexLayout()},
			Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
			DepthStencil:  depth,
			Targets:       targets,
			SampleCount:   r.samples,
			Retained:      true,
		})
		if err != nil {
			return nil, fmt.Errorf("%s pipeline: %w", label, err)
		}
		return pipe, nil
	}
	if r.waterPipe, err = makeWaterPipe(waterModeNormal, "valley.water"); err != nil {
		return err
	}
	if r.waterEarlyPipe, err = makeWaterPipe(waterModeEarlyWinter, "valley.water.early_winter"); err != nil {
		return err
	}
	if r.waterDeepPipe, err = makeWaterPipe(waterModeDeepWinter, "valley.water.deep_winter"); err != nil {
		return err
	}
	makePropsPipe := func(mode int, label string) (*gpu.Pipeline, error) {
		src, err := r.materialPropsSource(mode)
		if err != nil {
			return nil, fmt.Errorf("%s material: %w", label, err)
		}
		mod, err := gpu.CompileShader(gpu.ShaderDesc{Label: label, Source: render3d.CameraWGSL + src})
		if err != nil {
			return nil, fmt.Errorf("%s shader: %w", label, err)
		}
		pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
			Label:    label,
			Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:  []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
			VertexBuffers: []gpu.VertexBufferLayout{
				mesh.PropVertexLayout(),
				propInstanceLayout(),
			},
			Primitive:    gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
			DepthStencil: depth,
			Targets:      targets,
			SampleCount:  r.samples,
			Retained:     true,
		})
		if err != nil {
			return nil, fmt.Errorf("%s pipeline: %w", label, err)
		}
		return pipe, nil
	}
	if r.propsPipe, err = makePropsPipe(propModeGeneral, "valley.props"); err != nil {
		return err
	}
	if r.propsLeafPipe, err = makePropsPipe(propModeLeaf, "valley.props.leaf"); err != nil {
		return err
	}
	if r.propsStonePipe, err = makePropsPipe(propModeStone, "valley.props.stone"); err != nil {
		return err
	}
	if r.propsSimplePipe, err = makePropsPipe(propModeSimple, "valley.props.simple"); err != nil {
		return err
	}

	// 0.1.6 r02 dir layer: single-quad swept patch for the world-space mask
	// pass (the shader is affine in the corner coordinate); the terrain mesh
	// receiver does the depth-exact sampling.
	patchVerts, patchIdx, patchIndices := buildShadowPatchBuffers()
	if r.shadowPatchVB, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.shadow_patch.vb",
		Data:     patchVerts,
		Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
		Retained: true,
	}); err != nil {
		return fmt.Errorf("shadow patch vb: %w", err)
	}
	if r.shadowPatchIB, err = dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    "valley.shadow_patch.ib",
		Data:     patchIdx,
		Usage:    gpu.UsageIndex | gpu.UsageCopyDst,
		Retained: true,
	}); err != nil {
		return fmt.Errorf("shadow patch ib: %w", err)
	}
	r.shadowPatchIndices = patchIndices
	maskBlend := &gpu.BlendState{
		Color: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendOne, Operation: gpu.BlendMax},
		Alpha: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendOne, Operation: gpu.BlendMax},
	}
	makeShadowPipe := func(mode int, label string) (*gpu.Pipeline, error) {
		mod, err := gpu.CompileShader(gpu.ShaderDesc{Label: label, Source: render3d.CameraWGSL + shadowMaskWGSLForMode(mode)})
		if err != nil {
			return nil, fmt.Errorf("%s shader: %w", label, err)
		}
		pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
			Label:    label,
			Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
			Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
			Layouts:  []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout, r.shadowMaskMapLayout},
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
			Primitive:   gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
			Targets:     []gpu.ColorTargetState{{Format: gpu.FormatR8Unorm, Blend: maskBlend}},
			SampleCount: 1,
			Retained:    true,
		})
		if err != nil {
			return nil, fmt.Errorf("%s pipeline: %w", label, err)
		}
		return pipe, nil
	}
	if r.shadowMaskPipe, err = makeShadowPipe(shadowModeGeneral, "valley.shadow_mask"); err != nil {
		return err
	}
	if r.shadowRoofPipe, err = makeShadowPipe(shadowModeRoof, "valley.shadow_mask.roof"); err != nil {
		return err
	}
	if r.shadowPostPipe, err = makeShadowPipe(shadowModePost, "valley.shadow_mask.post"); err != nil {
		return err
	}
	if r.shadowTreePipe, err = makeShadowPipe(shadowModeTree, "valley.shadow_mask.tree"); err != nil {
		return err
	}
	if r.shadowSmallPipe, err = makeShadowPipe(shadowModeSmall, "valley.shadow_mask.small"); err != nil {
		return err
	}

	// Shadow/contact coverage accumulates in the target alpha channel with
	// MAX blending; the overlay applies it once so overlapping casters never
	// stack darker patches.
	shadowBlend := &gpu.BlendState{
		Color: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendOne, Operation: gpu.BlendAdd},
		Alpha: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendOne, Operation: gpu.BlendMax},
	}
	shadowTargets := []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: shadowBlend, WriteMask: gpu.ColorWriteAlpha}}
	shadowDepth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual}

	// 0.1.6 contact layer: terrain-conforming foot darkening as one baked
	// world-space mesh (position on the terrain, normal.y = strength,
	// uv = patch-local radial coordinate). Alpha-blended like the shadows.
	contactMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.contact", Source: render3d.CameraWGSL + contactWGSL})
	if err != nil {
		return fmt.Errorf("contact shader: %w", err)
	}
	r.contactPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.contact",
		Vertex:        gpu.ShaderStage{Module: contactMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: contactMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout, r.heightLayout},
		VertexBuffers: []gpu.VertexBufferLayout{render3d.MeshVertexLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil:  shadowDepth,
		Targets:       shadowTargets,
		SampleCount:   r.samples,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("contact pipeline: %w", err)
	}

	// Apply the accumulated MAX shadow/contact coverage once with the shadow
	// tint, consuming destination alpha as the blend factor and resetting the
	// target alpha to opaque before props draw. Applies to the terrain/water
	// color already in the scene target; a zero mask leaves pixels untouched.
	applyMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.shadow_apply", Source: render3d.CameraWGSL + shadowApplyWGSL})
	if err != nil {
		return fmt.Errorf("shadow apply shader: %w", err)
	}
	applyBlend := &gpu.BlendState{
		Color: gpu.BlendComponent{SrcFactor: gpu.BlendDstAlpha, DstFactor: gpu.BlendOneMinusDstAlpha, Operation: gpu.BlendAdd},
		Alpha: gpu.BlendComponent{SrcFactor: gpu.BlendOne, DstFactor: gpu.BlendZero, Operation: gpu.BlendAdd},
	}
	applyDepth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareAlways}
	r.shadowApplyPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:        "valley.shadow_apply",
		Vertex:       gpu.ShaderStage{Module: applyMod, EntryPoint: "vs_main"},
		Fragment:     gpu.ShaderStage{Module: applyMod, EntryPoint: "fs_main"},
		Layouts:      []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		Primitive:    gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil: applyDepth,
		Targets:      []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: applyBlend}},
		SampleCount:  r.samples,
		Retained:     true,
	})
	if err != nil {
		return fmt.Errorf("shadow apply pipeline: %w", err)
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
		Primitive:   gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		Targets:     targets,
		SampleCount: r.samples,
		Retained:    true,
	})
	if err != nil {
		return fmt.Errorf("composite pipeline: %w", err)
	}

	// Fullscreen post-process color grade (scene -> offscreen -> surface).
	postSrc, err := r.materialPostSource()
	if err != nil {
		return fmt.Errorf("post material: %w", err)
	}
	postMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.post", Source: postSrc})
	if err != nil {
		return fmt.Errorf("post shader: %w", err)
	}
	r.postPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:    "valley.post",
		Vertex:   gpu.ShaderStage{Module: postMod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: postMod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{r.sceneLayout, r.texLayout},
		VertexBuffers: []gpu.VertexBufferLayout{{
			Stride:   16,
			StepMode: gpu.StepVertex,
			Attributes: []gpu.VertexAttribute{
				{Format: gpu.VertexFloat32x2, Offset: 0, Location: 0},
				{Format: gpu.VertexFloat32x2, Offset: 8, Location: 1},
			},
		}},
		Primitive:   gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		Targets:     targets,
		SampleCount: r.samples,
		Retained:    true,
	})
	if err != nil {
		return fmt.Errorf("post pipeline: %w", err)
	}

	// Nearby rain/snow particles: transparent instanced quads, depth-tested
	// against the opaque scene without writing depth. They draw inside each
	// scene/transition pass before the existing post/composite grade.
	precipMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.precip", Source: render3d.CameraWGSL + commonWGSL + precipWGSL})
	if err != nil {
		return fmt.Errorf("precip shader: %w", err)
	}
	precipDepth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual}
	r.precipPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.precip",
		Vertex:        gpu.ShaderStage{Module: precipMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: precipMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{precipInstanceLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil:  precipDepth,
		Targets:       []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: gpu.BlendAlpha()}},
		SampleCount:   r.samples,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("precip pipeline: %w", err)
	}
	for i := range r.precipBufs {
		r.precipBufs[i], err = dev.CreateBuffer(cx, gpu.BufferDesc{
			Label:    fmt.Sprintf("valley.precip_instances_%d", i),
			Size:     precipMaxInstances * precipInstanceStride,
			Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
			Retained: true,
		})
		if err != nil {
			return fmt.Errorf("precip instance buffer %d: %w", i, err)
		}
	}

	// 0.2.4 seasonal falling petals/leaves: one extra transparent instanced
	// batch, depth-tested against opaque vegetation, drawn before precipitation.
	fallingMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.falling", Source: render3d.CameraWGSL + commonWGSL + fallingWGSL})
	if err != nil {
		return fmt.Errorf("falling shader: %w", err)
	}
	fallingDepth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual}
	r.fallingPipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.falling",
		Vertex:        gpu.ShaderStage{Module: fallingMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: fallingMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{fallingInstanceLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil:  fallingDepth,
		Targets:       []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: gpu.BlendAlpha()}},
		SampleCount:   r.samples,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("falling pipeline: %w", err)
	}
	for i := range r.fallingBufs {
		r.fallingBufs[i], err = dev.CreateBuffer(cx, gpu.BufferDesc{
			Label:    fmt.Sprintf("valley.falling_instances_%d", i),
			Size:     fallingMaxInstances * fallingInstanceStride,
			Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
			Retained: true,
		})
		if err != nil {
			return fmt.Errorf("falling instance buffer %d: %w", i, err)
		}
	}

	// 0.2.5 ambient life: one extra transparent instanced batch for fireflies,
	// butterflies and the single bird flock, depth-tested against the scene and
	// drawn after falling leaves / before precipitation.
	lifeMod, err := gpu.CompileShader(gpu.ShaderDesc{Label: "valley.life", Source: render3d.CameraWGSL + commonWGSL + lifeWGSL})
	if err != nil {
		return fmt.Errorf("ambient life shader: %w", err)
	}
	lifeDepth := &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual}
	r.lifePipe, err = dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         "valley.life",
		Vertex:        gpu.ShaderStage{Module: lifeMod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: lifeMod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{lifeInstanceLayout()},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil:  lifeDepth,
		Targets:       []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: gpu.BlendAlpha()}},
		SampleCount:   r.samples,
		Retained:      true,
	})
	if err != nil {
		return fmt.Errorf("ambient life pipeline: %w", err)
	}
	for i := range r.lifeBufs {
		r.lifeBufs[i], err = dev.CreateBuffer(cx, gpu.BufferDesc{
			Label:    fmt.Sprintf("valley.life_instances_%d", i),
			Size:     (lifeFireflyMax + lifeButterflyMax + lifeBirdMax) * lifeInstanceStride,
			Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
			Retained: true,
		})
		if err != nil {
			return fmt.Errorf("ambient life instance buffer %d: %w", i, err)
		}
	}

	// Static procedural prop meshes.
	if err := r.uploadPropMeshes(); err != nil {
		return err
	}
	r.uploadedRev = 0
	r.ready = true
	return nil
}

// propsPipelineForMode returns the specialized props pipeline for a material
// mode, falling back to the general pipeline if a variant was not created.
func (r *Renderer) propsPipelineForMode(mode int) *gpu.Pipeline {
	pick := func(p *gpu.Pipeline) *gpu.Pipeline {
		if p != nil && p.Valid() {
			return p
		}
		return r.propsPipe
	}
	switch mode {
	case propModeLeaf:
		return pick(r.propsLeafPipe)
	case propModeStone:
		return pick(r.propsStonePipe)
	case propModeSimple:
		return pick(r.propsSimplePipe)
	default:
		return r.propsPipe
	}
}

// propsPipelineForSlot picks the material pipeline for one natural prop mesh
// slot from its known scene layout (rocks = stone, grass/flowers/stalks =
// simple, trees/bushes = leaf, everything else general).
func (r *Renderer) propsPipelineForSlot(slot int) *gpu.Pipeline {
	l := &r.layouts
	switch {
	case (slot >= l.rockStart && slot < l.grass) || (slot >= l.lodRockStart && slot < l.lodGrass):
		return r.propsPipelineForMode(propModeStone)
	case (slot >= l.grass && slot <= l.stalk) || slot == l.lodGrass || slot == l.lodFlower:
		return r.propsPipelineForMode(propModeSimple)
	case (slot >= l.broadleafStart && slot < l.rockStart) || (slot >= l.lodBroadleafStart && slot < l.lodRockStart):
		return r.propsPipelineForMode(propModeLeaf)
	default:
		return r.propsPipe
	}
}

// waterPipelineForSeason picks the season-specialized water pipeline so the
// normal/early-winter/deep-winter branches are folded at compile time.
func (r *Renderer) waterPipelineForSeason(season int) *gpu.Pipeline {
	pick := func(p *gpu.Pipeline) *gpu.Pipeline {
		if p != nil && p.Valid() {
			return p
		}
		return r.waterPipe
	}
	switch waterModeForSeason(season) {
	case waterModeEarlyWinter:
		return pick(r.waterEarlyPipe)
	case waterModeDeepWinter:
		return pick(r.waterDeepPipe)
	default:
		return r.waterPipe
	}
}

// propModeForMaterials classifies an instance batch by its custom material
// flags. Batches with yard materials or mixed leaf+stone stay on the general
// shader; uniform stone/leaf/simple batches use the folded variants.
func propModeForMaterials(materials []math3d.Vec4) int {
	hasYard, hasStone, hasLeaf := false, false, false
	for _, m := range materials {
		if m.W > 0.5 {
			hasYard = true
		}
		if m.Z > 0.5 {
			hasStone = true
		}
		if m.X > 0.5 {
			hasLeaf = true
		}
	}
	if hasYard || (hasStone && hasLeaf) {
		return propModeGeneral
	}
	if hasStone {
		return propModeStone
	}
	if hasLeaf {
		return propModeLeaf
	}
	return propModeSimple
}

func (r *Renderer) uploadPropMeshes() error {
	n := r.activeTheme().Natural
	broadleaf := n.Broadleaf
	conifer := n.Conifer
	bushed := n.Bush
	rocks := n.Rock
	grass := n.Grass
	flower := n.Flower
	stalk := n.Stalk
	broadleafHD := n.BroadleafDetail
	coniferHD := n.ConiferDetail
	bushHD := n.BushDetail
	rockHD := n.RockDetail
	grassHD := n.GrassDetail
	flowerHD := n.FlowerDetail

	all := make([]*mesh.PropMesh, 0, len(broadleaf)+len(conifer)+len(bushed)+len(rocks)+3+
		len(broadleafHD)+len(coniferHD)+len(bushHD)+len(rockHD)+2)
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
	l.lodBroadleafStart = len(all)
	all = append(all, broadleafHD...)
	l.lodBroadleafCount = len(broadleafHD)
	l.lodConiferStart = len(all)
	all = append(all, coniferHD...)
	l.lodConiferCount = len(coniferHD)
	l.lodBushStart = len(all)
	all = append(all, bushHD...)
	l.lodBushCount = len(bushHD)
	l.lodRockStart = len(all)
	all = append(all, rockHD...)
	l.lodRockCount = len(rockHD)
	l.lodGrass = len(all)
	all = append(all, grassHD)
	l.lodFlower = len(all)
	all = append(all, flowerHD)
	l.total = len(all)
	r.layouts = l

	r.propMeshes = make([]uploadedPropMesh, len(all))
	r.propBounds = make([]math3d.AABB, len(all))
	for i, mesh := range all {
		bounds := math3d.AABBEmpty()
		for _, v := range mesh.Vertices {
			bounds = bounds.ExpandPoint(math3d.Vec3{X: v.Pos.X, Y: v.Pos.Y, Z: v.Pos.Z})
		}
		r.propBounds[i] = bounds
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
