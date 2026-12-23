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
	lists := make([]instList, r.layouts.total)
	addScaled := func(idx int, pos geom.Vec3, rotY float32, scale math3d.Vec3, color [3]float32) {
		q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
		tf := math3d.TRS(math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, scale)
		lists[idx].transforms = append(lists[idx].transforms, tf)
		lists[idx].colors = append(lists[idx].colors, mesh.LinearInstanceColor(color))
		// x: leafy crowns and shrubs; y: flexible meadow plants; z: stone
		// (snow-capped in deep winter). Wood and stone must not inherit leaf
		// highlights or wind from their tint.
		lists[idx].material = append(lists[idx].material, r.layouts.naturalMaterial(idx))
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
		add(slot, tf.Pos, tf.RotY, tf.Scale, tf.Color)
	}

	// Build the dynamic ground-shadow instances. custom = (castHeight,
	// radialSize, strength, majorLength); the shader stretches each ellipse
	// along the current sun/moon direction.
	var shadowTransforms []math3d.Mat4
	var shadowCustom []math3d.Vec4
	addShadow := func(pos geom.Vec3, height, rad, strength, major float32) {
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
		ts := treeInstanceScale(t)
		// Follow the tree's own height/width jitter so the soft cast shadow
		// and the tight contact blob belong to the visible crown.
		hs := ts.Y
		ws := float32(math.Sqrt(float64((ts.X*ts.X + ts.Z*ts.Z) * 0.5)))
		if t.Kind == mapgen.TreeConifer {
			rad := float32(1.90) * ws
			addShadow(t.Pos, 5.40*hs, rad, 0.22, rad+0.70*ws)
		} else {
			rad := float32(2.45) * ws
			addShadow(t.Pos, 4.90*hs, rad, 0.22, rad+0.90*ws)
		}
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		rad := float32(0.98) * b.Scale
		addShadow(b.Pos, 0.82*b.Scale, rad, 0.17, rad*1.16)
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		rad := float32(0.96) * rk.Scale
		addShadow(rk.Pos, 0.55*rk.Scale, rad, 0.24, rad+0.28*rk.Scale)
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
	res.lod = naturalLODState{
		ready:  true,
		trees:  make([]bool, len(m.Trees)),
		bushes: make([]bool, len(m.Bushes)),
		rocks:  make([]bool, len(m.Rocks)),
		tufts:  make([]bool, len(m.Tufts)),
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
		mesh := buildmesh.FenceMesh(poly, m.HeightAt)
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
		cp, err := uploadCustomProp(r.cx, dev, fmt.Sprintf("valley.farm_wheat_%d", vi), wheatVariants[vi], batch.transforms, batch.colors, batch.materials)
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
	var shadowTransforms []math3d.Mat4
	var shadowCustom []math3d.Vec4
	for i := range m.Structures {
		b := &m.Structures[i]
		if b.Kind != build.StructureCottage {
			continue
		}
		for _, h := range b.Huts {
			pos := math3d.Vec3{X: h.Pos.X, Y: h.Pos.Y, Z: h.Pos.Z}
			shadowTransforms = append(shadowTransforms, math3d.TRS(pos, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1}))
			shadowCustom = append(shadowCustom, math3d.Vec4{X: h.Width * 0.61, Y: h.Depth * 0.81, Z: 0.44, W: h.Width * 0.56})
		}
	}
	var firstErr error
	setErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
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
	if err := r.uploadBuildingLODBatches(dev, m, res, nil); err != nil {
		setErr(err)
	}
	res.buildingLOD = make([]bool, len(m.Structures))
	res.buildingLODReady = true
	res.buildingKey = m.StructureKey(build.StructureCottage)
	return firstErr
}

// uploadBuildingLODBatches rebuilds only the cottage yard batches: structures
// selected in near use the detailed LOD0 mesh, all others keep LOD1. Shadows
// and the natural prop instance buffers are untouched.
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
			buildmesh.AppendYardDetailed(yards, b, m.HeightAt)
		} else {
			buildmesh.AppendYard(yards, b, m.HeightAt)
		}
	}
	if len(yards.Indices) == 0 {
		return nil
	}
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	structureMaterial := math3d.Vec4{Z: 1, W: 1} // snow receiver, yard with material/roof codes
	identity := math3d.TRS(math3d.Vec3{}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
	cp, err := uploadCustomProp(r.cx, dev, "valley.yards", yards, []math3d.Mat4{identity}, []core.Color{white}, []math3d.Vec4{structureMaterial})
	if err != nil {
		return err
	}
	res.buildings = append(res.buildings, cp)
	return nil
}

// uploadCustomProp uploads a map-dependent structure mesh and its instance
// buffer so it draws through the shared instanced props pipeline.
func uploadCustomProp(cx *core.Scope, dev *gpu.Device, label string, mesh *mesh.PropMesh, transforms []math3d.Mat4, colors []core.Color, materials []math3d.Vec4) (*customProp, error) {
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
