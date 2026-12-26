package render

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
)

// mapResources owns the GPU resources built from one generated map. Keeping
// the previous set alive briefly lets season switches crossfade instead of
// cutting abruptly.
type mapResources struct {
	terrainMesh      *render3d.GPUMesh
	waterMesh        *render3d.GPUMesh
	albedo           albedoResource
	waterMapTex      *render3d.GPUTexture
	waterBG          *gpu.BindGroup
	instances        []*render3d.InstanceBuffer
	instCounts       []uint32
	custom           []*customProp // farm fences + wheat stalk batches
	farmKey          uint64
	shadows          *render3d.InstanceBuffer
	shadowCount      uint32
	smallShadows     *render3d.InstanceBuffer
	smallShadowCount uint32
	postShadows      *render3d.InstanceBuffer
	postShadowCount  uint32
	contactMesh      *render3d.GPUMesh // 0.1.6 contact layer: baked foot darkening
	shadeGrid        []float32         // 0.1.6 shade layer: canopy coverage, shadeRes²
	shadeTex         *render3d.GPUTexture
	shadeBG          *gpu.BindGroup
	heightTex        *render3d.GPUTexture // packed 16-bit terrain heights, 257²
	heightBG         *gpu.BindGroup
	// Building overlays are isolated so adding a cottage can rebuild just
	// these few buffers without touching terrain, textures, props or fences.
	buildings           []*customProp
	buildingShadows     *render3d.InstanceBuffer
	buildingShadowCount uint32
	buildingKey         uint64
	buildingLOD         []bool
	buildingLODReady    bool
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
	lod                 naturalLODState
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
	if m.smallShadows != nil {
		_ = m.smallShadows.Close()
	}
	if m.postShadows != nil {
		_ = m.postShadows.Close()
	}
	if m.contactMesh != nil {
		_ = m.contactMesh.Close()
	}
	if m.shadeTex != nil {
		_ = m.shadeTex.Close()
	}
	if m.heightTex != nil {
		_ = m.heightTex.Close()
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
	res.buildingLOD = nil
	res.buildingLODReady = false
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
	if res.smallShadows != nil {
		_ = res.smallShadows.Close()
		res.smallShadows = nil
	}
	res.smallShadowCount = 0
	if res.postShadows != nil {
		_ = res.postShadows.Close()
		res.postShadows = nil
	}
	res.postShadowCount = 0
	res.lod = naturalLODState{}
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
	// The canopy shade map feeds the terrain shader and the ground-cover
	// colours; it stays empty when the shade layer is toggled off so an
	// ablation run shows exactly the 0.1.5 ground.
	var shade []float32
	if strength := effectiveSdanTuning(r.sdan, r.sdanSet).ShadeStrength; r.ShadowLayers().Shade && strength > 0 {
		shade = buildShadeMap(m)
		if strength < 1 {
			for i := range shade {
				shade[i] *= strength
			}
		}
	}
	lists := make([]instList, r.layouts.total)
	addScaledColor := func(idx int, pos geom.Vec3, rotY float32, scale math3d.Vec3, color core.Color) {
		q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
		tf := math3d.TRS(math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, scale)
		lists[idx].transforms = append(lists[idx].transforms, tf)
		lists[idx].colors = append(lists[idx].colors, color)
		// x: leafy crowns and shrubs; y: flexible meadow plants; z: stone
		// (snow-capped in deep winter). Wood and stone must not inherit leaf
		// highlights or wind from their tint.
		lists[idx].material = append(lists[idx].material, r.layouts.naturalMaterial(idx))
	}
	addScaled := func(idx int, pos geom.Vec3, rotY float32, scale math3d.Vec3, color [3]float32) {
		addScaledColor(idx, pos, rotY, scale, mesh.LinearInstanceColor(color))
	}
	add := func(idx int, pos geom.Vec3, rotY, scale float32, color [3]float32) {
		addScaled(idx, pos, rotY, math3d.Vec3{X: scale, Y: scale, Z: scale}, color)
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
		scale := treeInstanceScale(t)
		if t.Kind == mapgen.TreeConifer {
			v := pick(t.Pos.X, t.Pos.Z, r.layouts.coniferCount)
			addScaled(r.layouts.coniferStart+v, t.Pos, t.RotY, scale, t.Color)
		} else {
			v := pick(t.Pos.X, t.Pos.Z, r.layouts.broadleafCount)
			addScaled(r.layouts.broadleafStart+v, t.Pos, t.RotY, scale, t.Color)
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
		add(r.layouts.rockStart+v, geom.Vec3{X: rk.Pos.X, Y: rk.Pos.Y - 0.10*rk.Scale, Z: rk.Pos.Z}, rk.RotY, rk.Scale, rk.Color)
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
		// Ground cover under the canopy darkens with the shade layer so
		// clumps never pop against the darkened forest floor.
		col := shadeTuftColor(tf.Color, shadeAt(shade, tf.Pos.X, tf.Pos.Z))
		addScaledColor(slot, tf.Pos, tf.RotY, math3d.Vec3{X: tf.Scale, Y: tf.Scale, Z: tf.Scale}, col)
	}

	// 0.1.6 dir layer instances: custom = (castHeight, footU, footV, strength),
	// color = (shape, corner/3, variant seed, 1). Shape 0 is the oriented
	// rounded box for cottage roofs, 1 the small swept post disc, 2/3/4/5 the
	// broadleaf canopy cluster, conifer tier stack, bush clusters and faceted
	// rock footprint. Natural instances carry their own RotY and anisotropic
	// crown scale so the shadow follows the visible body.
	//
	// Trees and small props live in separate instance buffers so the r02
	// terrain-grid receiver can pick a small grid for bushes/rocks/posts and a
	// larger one only for tree crowns. Cottage roofs and cottage fence posts
	// share the building buffer so their LOD refresh stays local.
	var treeShadows, smallShadows shadowInstanceBatch
	for i := range m.Trees {
		t := &m.Trees[i]
		ts := treeInstanceScale(t)
		// Follow the tree's own height/width jitter and variant so the shadow
		// silhouette belongs to the visible canopy.
		hs := ts.Y
		if t.Kind == mapgen.TreeConifer {
			v := pick(t.Pos.X, t.Pos.Z, r.layouts.coniferCount)
			treeShadows.addShadow(t.Pos, t.RotY, 5.40*hs, 1.90*ts.X, 1.90*ts.Z, 0.22, 3, byte(v), 0)
		} else {
			v := pick(t.Pos.X, t.Pos.Z, r.layouts.broadleafCount)
			treeShadows.addShadow(t.Pos, t.RotY, 4.90*hs, 2.45*ts.X, 2.45*ts.Z, 0.22, 2, byte(v), 0)
		}
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		v := pick(b.Pos.X, b.Pos.Z, r.layouts.bushCount)
		smallShadows.addShadow(b.Pos, b.RotY, 0.82*b.Scale, 0.98*b.Scale, 0.98*b.Scale, 0.17, 4, byte(v), 0)
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		v := int(rk.Variant) % r.layouts.rockCount
		if v < 0 {
			v += r.layouts.rockCount
		}
		smallShadows.addShadow(rk.Pos, rk.RotY, 0.55*rk.Scale, 0.96*rk.Scale, 0.96*rk.Scale, 0.24, 5, byte(v), 0)
	}
	// Fence posts (farm + cottage) live in their own batch because thin post
	// shadows use a separate higher-resolution mask (see uploadPostShadows).
	if len(treeShadows.transforms) > 0 {
		r.perf.instanceBuffersCreated.Add(1)
	}
	if buf, count, err := treeShadows.upload(r.cx, dev, "valley.shadows"); err != nil {
		setErr(err)
	} else if buf != nil {
		res.shadows = buf
		res.shadowCount = count
	}
	if len(smallShadows.transforms) > 0 {
		r.perf.instanceBuffersCreated.Add(1)
	}
	if buf, count, err := smallShadows.upload(r.cx, dev, "valley.small_shadows"); err != nil {
		setErr(err)
	} else if buf != nil {
		res.smallShadows = buf
		res.smallShadowCount = count
	}
	res.instances = make([]*render3d.InstanceBuffer, r.layouts.total)
	res.instCounts = make([]uint32, r.layouts.total)
	for i := range lists {
		n := len(lists[i].transforms)
		if n == 0 {
			continue
		}
		r.perf.instanceBuffersCreated.Add(1)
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
	res.lod = naturalLODState{
		ready:  true,
		trees:  make([]bool, len(m.Trees)),
		bushes: make([]bool, len(m.Bushes)),
		rocks:  make([]bool, len(m.Rocks)),
		tufts:  make([]bool, len(m.Tufts)),
	}
	if err := r.uploadShadeMap(dev, m, res, shade); err != nil {
		setErr(err)
	}

	return firstErr
}

// heightTexturePixels packs the map's height grid into RGBA8 texels: R:G hold
// the 16-bit height over the [-8, 56] m range in millimetre steps. The
// shadow vertex shader samples it nearest with manual bilinear interpolation.
func heightTexturePixels(m *mapgen.Map) []byte {
	n := mapgen.GridResolution + 1
	px := make([]byte, n*n*4)
	for i, h := range m.Heights {
		v := uint32(clampF3201((h+8)/64)*65535 + 0.5)
		px[i*4], px[i*4+1], px[i*4+3] = byte(v>>8), byte(v), 255
	}
	return px
}

// uploadHeightMap uploads the packed terrain height grid used by the 0.1.6
// dir layer to bend moving shadows onto the ground. Heights only change with
// the map geometry, so it rides the full map upload, never the incremental
// prop or structure updates.
func (r *Renderer) uploadHeightMap(dev *gpu.Device, m *mapgen.Map, res *mapResources) error {
	n := mapgen.GridResolution + 1
	tex, err := render3d.UploadTexturePixels(r.cx, dev, render3d.PixelBuffer{
		Width:  n,
		Height: n,
		Format: gpu.FormatRGBA8Unorm,
		Pixels: heightTexturePixels(m),
	}, render3d.TextureUpload{Label: "valley.heights", SRGB: false, Mipmaps: false, Retained: true})
	if err != nil {
		return fmt.Errorf("height texture: %w", err)
	}
	bg, err := render3d.BindTexture(r.cx, dev, r.heightLayout, tex, r.heightSampler)
	if err != nil {
		_ = tex.Close()
		return fmt.Errorf("height bind group: %w", err)
	}
	if res.heightTex != nil {
		_ = res.heightTex.Close()
	}
	res.heightTex, res.heightBG = tex, bg
	return nil
}

// uploadShadeMap uploads the 0.1.6 canopy shade map for m and swaps it into
// res. It rides the prop-instance rebuild: every tree change (yard clearing,
// placement, forest density) rebuilds it, so no stale shade survives an edit.
// A nil grid (shade layer off) leaves the terrain on the zero-coverage
// fallback and keeps ground-cover colours untouched.
func (r *Renderer) uploadShadeMap(dev *gpu.Device, m *mapgen.Map, res *mapResources, grid []float32) error {
	if grid == nil {
		if res.shadeTex != nil {
			_ = res.shadeTex.Close()
		}
		res.shadeGrid, res.shadeTex, res.shadeBG = nil, nil, nil
		return nil
	}
	tex, err := render3d.UploadTexturePixels(r.cx, dev, render3d.PixelBuffer{
		Width:  shadeRes,
		Height: shadeRes,
		Format: gpu.FormatRGBA8Unorm,
		Pixels: shadeTexturePixels(grid),
	}, render3d.TextureUpload{Label: "valley.shade", SRGB: false, Mipmaps: false, Retained: true})
	if err != nil {
		return fmt.Errorf("shade map texture: %w", err)
	}
	bg, err := render3d.BindTexture(r.cx, dev, r.texLayout, tex, r.sampler)
	if err != nil {
		_ = tex.Close()
		return fmt.Errorf("shade map bind group: %w", err)
	}
	if res.shadeTex != nil {
		_ = res.shadeTex.Close()
	}
	res.shadeGrid = grid
	res.shadeTex = tex
	res.shadeBG = bg
	return nil
}

// uploadContactShadows rebuilds the baked 0.1.6 contact layer (terrain-
// conforming foot darkening) from the current map. Natural props, buildings
// and fences all feed it, so every path that rebuilds one of those batches
// rebuilds it too: clearing a tree, placing a cottage or repainting a farm
// never leaves a stale foot behind. Terrain, textures and prop instances are
// untouched.
func (r *Renderer) uploadContactShadows(dev *gpu.Device, m *mapgen.Map, res *mapResources) error {
	rebuildStart := time.Now()
	cm := buildContactMeshStyled(m, res.buildingLOD, r.yardStyle.Fence)
	if len(cm.Indices) == 0 {
		if res.contactMesh != nil {
			_ = res.contactMesh.Close()
			res.contactMesh = nil
		}
		return nil
	}
	gm, err := render3d.UploadMesh(r.cx, dev, cm, render3d.MeshUpload{Label: "valley.contact", Retained: true})
	if err != nil {
		return fmt.Errorf("contact mesh: %w", err)
	}
	if res.contactMesh != nil {
		_ = res.contactMesh.Close()
	}
	res.contactMesh = gm
	r.perf.contactRebuilds.Add(1)
	r.perf.contactRebuildNanos.Add(time.Since(rebuildStart).Nanoseconds())
	return nil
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
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	structureMaterial := math3d.Vec4{Z: 1} // stone flag: snow caps in deep winter
	for fi := range m.Structures {
		st := &m.Structures[fi]
		if st.Kind != build.StructureFarm || len(st.Poly) == 0 {
			continue
		}
		poly := make([][2]float32, len(st.Poly))
		for i, p := range st.Poly {
			poly[i] = [2]float32{p.X, p.Z}
		}
		mesh := buildmesh.FenceMeshStyled(poly, m.HeightAt, false, r.yardStyle.Fence)
		if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
			continue
		}
		cp, err := r.uploadCustomProp(dev, fmt.Sprintf("valley.farm_fence_%d", fi), mesh,
			[]math3d.Mat4{math3d.TRS(math3d.Vec3{}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})},
			[]core.Color{white}, []math3d.Vec4{structureMaterial})
		if err != nil {
			setErr(err)
			continue
		}
		res.custom = append(res.custom, cp)
	}
	// Farm wheat is drawn as instanced clump batches grouped by procedural
	// variant for the current crop stage. custom.x enables leaf lighting (soft
	// backlit straw/heads); custom.y < 0.5 selects the sparse, slow, per-clump
	// wheat sway instead of the meadow's broader wind wave.
	wheatVariants := buildmesh.WheatVariants(m.WheatStage())
	type wheatBatch struct {
		transforms []math3d.Mat4
		colors     []core.Color
		materials  []math3d.Vec4
	}
	batches := make([]wheatBatch, len(wheatVariants))
	for fi := range m.Structures {
		st := &m.Structures[fi]
		if st.Kind != build.StructureFarm {
			continue
		}
		for _, tf := range m.FarmWheat(st) {
			vi := int(tf.Variant) % len(wheatVariants)
			q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), tf.RotY)
			batches[vi].transforms = append(batches[vi].transforms, math3d.TRS(
				math3d.Vec3{X: tf.Pos.X, Y: tf.Pos.Y, Z: tf.Pos.Z}, q,
				math3d.Vec3{X: tf.Scale, Y: tf.Scale, Z: tf.Scale}))
			batches[vi].colors = append(batches[vi].colors, mesh.LinearInstanceColor(tf.Color))
			batches[vi].materials = append(batches[vi].materials, math3d.Vec4{X: 1, Y: 0.25})
		}
	}
	for vi, batch := range batches {
		if len(batch.transforms) == 0 {
			continue
		}
		cp, err := r.uploadCustomProp(dev, fmt.Sprintf("valley.farm_wheat_%d", vi), wheatVariants[vi], batch.transforms, batch.colors, batch.materials)
		if err != nil {
			setErr(err)
		} else {
			res.custom = append(res.custom, cp)
		}
	}
	res.farmKey = m.StructureKey(build.StructureFarm)
	return firstErr
}

// The same grid shape can have different bends and elevations in different
// places. Batch yards in world space and cast a shadow per roof, not per plot.
func (r *Renderer) uploadBuildingResources(dev *gpu.Device, m *mapgen.Map, res *mapResources) error {
	clearBuildingResources(res)
	var firstErr error
	setErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if err := r.uploadBuildingShadows(dev, m, res, nil); err != nil {
		setErr(err)
	}
	if err := r.uploadBuildingLODBatches(dev, m, res, nil); err != nil {
		setErr(err)
	}
	res.buildingLOD = make([]bool, len(m.Structures))
	res.buildingLODReady = true
	res.buildingKey = m.StructureKey(build.StructureCottage)
	return firstErr
}

// Fence post directional shadow constants. The fence post is ~0.11 m wide;
// the directional silhouette uses that half-width with a narrow fade so rows
// of posts stay individual thin shadows instead of wide flat bars (r01 R2).
const (
	fencePostShadowHeight   = float32(0.78)
	fencePostShadowRadius   = float32(0.050)
	fencePostShadowStrength = float32(0.26)
)

// buildBuildingShadowBatch collects cottage roof sweeps plus cottage fence
// post shadows. near is the current building LOD state: the yard fence style
// decides LOD0/LOD1 post spacing (0.86/1.56 m for the 0.1.8 light fence,
// 0.66/1.24 m for the legacy style), so post shadows must follow the same
// spacing the fence mesh actually draws.
func buildBuildingShadowBatch(m *mapgen.Map, near []bool) shadowInstanceBatch {
	var batch shadowInstanceBatch
	for i := range m.Structures {
		b := &m.Structures[i]
		if b.Kind != build.StructureCottage {
			continue
		}
		for _, h := range b.Huts {
			// The instance matrix columns carry hut.Right (local X) and its
			// perpendicular (local Z) so the swept footprint reads the hut's
			// orientation on the ground.
			batch.addInstance(hutShadowTransform(h), h.Width*0.61, h.Width*0.56, h.Depth*0.56, 0.44, 0, 0, 0.22)
		}
	}
	return batch
}

// buildPostShadowBatch collects every fence post shadow (cottage yards follow
// the building LOD spacing; farm fences are always coarse). They are drawn
// into the high-resolution post mask so thin shadows stay crisp (r02 R2).
func buildPostShadowBatch(m *mapgen.Map, near []bool) (shadowInstanceBatch, int) {
	return buildPostShadowBatchStyled(m, near, buildmesh.DefaultYardStyle().Fence)
}

func buildPostShadowBatchStyled(m *mapgen.Map, near []bool, fence buildmesh.FenceStyle) (shadowInstanceBatch, int) {
	var batch shadowInstanceBatch
	posts := 0
	for i := range m.Structures {
		b := &m.Structures[i]
		if (b.Kind != build.StructureCottage && b.Kind != build.StructureFarm) || len(b.Poly) == 0 {
			continue
		}
		poly := make([][2]float32, len(b.Poly))
		for j, p := range b.Poly {
			poly[j] = [2]float32{p.X, p.Z}
		}
		detail := b.Kind == build.StructureCottage && i < len(near) && near[i]
		var gate build.YardGateInfo
		if b.Kind == build.StructureCottage {
			gate = build.YardGate(b)
		}
		for _, p := range buildmesh.FencePostPositionsStyled(poly, m.HeightAt, detail, fence, gate) {
			batch.addShadow(geom.Vec3{X: p.X, Y: p.Y, Z: p.Z}, 0, fencePostShadowHeight, fencePostShadowRadius, fencePostShadowRadius, fencePostShadowStrength, 1, 0, 0)
			posts++
		}
	}
	return batch, posts
}

// uploadPostShadows replaces the fence post shadow instances. It is called
// whenever structures, LOD or farm state changes.
func (r *Renderer) uploadPostShadows(dev *gpu.Device, m *mapgen.Map, res *mapResources, near []bool) (int, error) {
	if res.postShadows != nil {
		_ = res.postShadows.Close()
		res.postShadows = nil
	}
	res.postShadowCount = 0
	batch, posts := buildPostShadowBatchStyled(m, near, r.yardStyle.Fence)
	if len(batch.transforms) > 0 {
		r.perf.instanceBuffersCreated.Add(1)
	}
	buf, count, err := batch.upload(r.cx, dev, "valley.post_shadows")
	if err != nil {
		return 0, err
	}
	if buf != nil {
		res.postShadows = buf
		res.postShadowCount = count
	}
	return posts, nil
}

// uploadBuildingShadows replaces the cottage roof shadow instances.
func (r *Renderer) uploadBuildingShadows(dev *gpu.Device, m *mapgen.Map, res *mapResources, near []bool) error {
	if res.buildingShadows != nil {
		_ = res.buildingShadows.Close()
		res.buildingShadows = nil
	}
	res.buildingShadowCount = 0
	batch := buildBuildingShadowBatch(m, near)
	if len(batch.transforms) > 0 {
		r.perf.instanceBuffersCreated.Add(1)
	}
	buf, count, err := batch.upload(r.cx, dev, "valley.building_shadows")
	if err != nil {
		return err
	}
	if buf != nil {
		res.buildingShadows = buf
		res.buildingShadowCount = count
	}
	return nil
}

// shadowStyleColor packs a directional-shadow instance style into its color
// attribute: R = shape kind, G = rounded-box corner radius / 3 m, B = variant
// seed byte, A = 1. Shape 0 is the hut rounded box, 1 the disc/post sweep,
// 2/3/4/5 the broadleaf/conifer/bush/rock silhouettes evaluated in the shader.
func shadowStyleColor(shape, seed byte, corner float32) core.Color {
	c := uint32(clampF3201(corner/3)*255 + 0.5)
	return core.Color(uint32(shape)<<24 | c<<16 | uint32(seed)<<8 | 0xff)
}

// hutShadowTransform builds the instance matrix for a hut's directional
// shadow: local X is hut.Right, local Z is the perpendicular (-Right.Z,
// Right.X) matching buildmesh's cottage transform, and local Y stays up. The
// shadow shader reads columns 0 and 2 as the footprint's U/V axes.
func hutShadowTransform(h build.Cottage) math3d.Mat4 {
	rx, rz := h.Right.X, h.Right.Z
	if l := float32(math.Hypot(float64(rx), float64(rz))); l > 1e-6 {
		rx, rz = rx/l, rz/l
	} else {
		rx, rz = 1, 0
	}
	return math3d.Mat4FromCols(
		math3d.Vec4{X: rx, Y: 0, Z: rz, W: 0},
		math3d.Vec4{X: 0, Y: 1, Z: 0, W: 0},
		math3d.Vec4{X: -rz, Y: 0, Z: rx, W: 0},
		math3d.Vec4{X: h.Pos.X, Y: h.Pos.Y, Z: h.Pos.Z, W: 1},
	)
}

// uploadBuildingLODBatches rebuilds only the cottage yard mesh batches:
// structures selected in near use the detailed LOD0 mesh, all others keep
// LOD1. The caller refreshes building shadows and foot contacts with the same
// near set in updateBuildingLOD; natural prop instance buffers are untouched.
func (r *Renderer) uploadBuildingLODBatches(dev *gpu.Device, m *mapgen.Map, res *mapResources, near []bool) error {
	for _, c := range res.buildings {
		c.close()
	}
	res.buildings = nil
	yards := &mesh.PropMesh{}
	for i := range m.Structures {
		b := &m.Structures[i]
		if b.Kind != build.StructureCottage {
			continue
		}
		if i < len(near) && near[i] {
			buildmesh.AppendYardStyled(yards, b, m.HeightAt, true, r.yardStyle)
		} else {
			buildmesh.AppendYardStyled(yards, b, m.HeightAt, false, r.yardStyle)
		}
	}
	if len(yards.Indices) == 0 {
		return nil
	}
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	structureMaterial := math3d.Vec4{Z: 1, W: 1} // snow receiver, yard with material/roof codes
	identity := math3d.TRS(math3d.Vec3{}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
	cp, err := r.uploadCustomProp(dev, "valley.yards", yards, []math3d.Mat4{identity}, []core.Color{white}, []math3d.Vec4{structureMaterial})
	if err != nil {
		return err
	}
	res.buildings = append(res.buildings, cp)
	return nil
}

// uploadCustomProp uploads a map-dependent structure mesh and its instance
// buffer so it draws through the shared instanced props pipeline.
func (r *Renderer) uploadCustomProp(dev *gpu.Device, label string, mesh *mesh.PropMesh, transforms []math3d.Mat4, colors []core.Color, materials []math3d.Vec4) (*customProp, error) {
	cx := r.cx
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
	r.perf.instanceBuffersCreated.Add(1)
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
	if r.current.buildingKey != m.StructureKey(build.StructureCottage) {
		if err := r.uploadBuildingResources(dev, m, &r.current); err != nil {
			r.lastErr = err
			log.Printf("map building update failed: rev=%d %v", rev, err)
			return false
		}
		buildings = true
	}
	farms := false
	if r.current.farmKey != m.StructureKey(build.StructureFarm) {
		if err := r.uploadFarmResources(dev, m, &r.current); err != nil {
			r.lastErr = err
			log.Printf("map farm update failed: rev=%d %v", rev, err)
			return false
		}
		farms = true
	}
	// The contact mesh spans natural props, buildings and farm posts. Rebuild
	// it once after the per-layer updates instead of once per updated layer.
	if rebuilt || buildings || farms {
		if err := r.uploadContactShadows(dev, m, &r.current); err != nil {
			r.lastErr = err
			log.Printf("map contact update failed: rev=%d %v", rev, err)
			return false
		}
		if _, err := r.uploadPostShadows(dev, m, &r.current, r.current.buildingLOD); err != nil {
			r.lastErr = err
			log.Printf("map post shadow update failed: rev=%d %v", rev, err)
			return false
		}
	}
	r.current.params = m.Params
	r.current.season = m.Params.Season
	r.current.waterY = m.WaterY
	r.current.riverX = m.River.Direction.X
	r.current.riverZ = m.River.Direction.Z
	r.current.rev = rev
	r.uploadedRev = rev
	r.uploadCount++
	r.perf.mapUpdates.Add(1)
	r.perf.mapUpdateNanos.Add(time.Since(start).Nanoseconds())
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
	setErr(r.uploadHeightMap(dev, m, res))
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
	setErr(r.uploadContactShadows(dev, m, res))
	if _, err := r.uploadPostShadows(dev, m, res, res.buildingLOD); err != nil {
		setErr(err)
	}

	r.uploadedRev = rev
	r.uploadCount++
	r.perf.mapUploads.Add(1)
	if firstErr != nil {
		r.lastErr = firstErr
		log.Printf("map render upload failed: rev=%d %v", rev, firstErr)
	} else {
		log.Printf("map rendered: rev=%d trees=%d upload=%s", rev, m.Stats.Trees, time.Since(start).Round(time.Millisecond))
	}
}

// pickVariantHash returns a deterministic [0,1) hash from a ground position.
// treeInstanceScale breaks up repeated crown silhouettes without touching
// mapgen data: each tree gets a stable height and one stretched horizontal
// axis derived from its own position hash.
func treeInstanceScale(t *mapgen.Tree) math3d.Vec3 {
	a := float32(pickVariantHash(t.Pos.X+11.3, t.Pos.Z-7.9))
	b := float32(pickVariantHash(t.Pos.X-5.7, t.Pos.Z+13.1))
	c := float32(pickVariantHash(t.Pos.X+19.1, t.Pos.Z+2.3))
	width := t.Scale * (0.90 + 0.20*a)
	height := t.Scale * (0.88 + 0.22*c)
	return math3d.Vec3{
		X: width * (0.93 + 0.14*b),
		Y: height,
		Z: width * (1.07 - 0.14*b),
	}
}

func pickVariantHash(x, z float32) float64 {
	h := uint64(math.Float32bits(x))*0x9e3779b97f4a7c15 ^ uint64(math.Float32bits(z))*0xc2b2ae3d27d4eb4f
	h ^= h >> 29
	h *= 0x94d049bb133111eb
	h ^= h >> 32
	return float64(h>>40) / float64(1<<24)
}
