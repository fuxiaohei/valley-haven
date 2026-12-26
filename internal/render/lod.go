package render

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
)

// Near-camera LOD thresholds, measured as projected object height in pixels
// at the current viewport height. Each pair is enter/exit so the switch has
// hysteresis and cannot flicker while the camera drifts around the boundary.
var naturalLODThresholds = struct {
	treeEnter, treeExit     float32
	bushEnter, bushExit     float32
	rockEnter, rockExit     float32
	grassEnter, grassExit   float32
	flowerEnter, flowerExit float32
}{
	treeEnter: 260, treeExit: 195,
	bushEnter: 36, bushExit: 25,
	rockEnter: 32, rockExit: 22,
	grassEnter: 15, grassExit: 10,
	flowerEnter: 13, flowerExit: 9,
}

// Near-camera cottage yard threshold, using projected hut width so a yard
// switches as a whole and keeps its fence/cottage in the same LOD.
var buildingLODThresholds = struct{ enter, exit float32 }{enter: 95, exit: 72}

// naturalLODState records which natural props currently use the detailed
// near-camera meshes. Slices are indexed like mapgen.Map.Trees/Bushes/Rocks.
type naturalLODState struct {
	ready  bool
	trees  []bool
	bushes []bool
	rocks  []bool
	tufts  []bool
}

// lodCacheKey captures everything the LOD selection functions read: the
// camera position (projected pixel size depends only on camera position and
// viewport height) and the map revision (props and structures changed).
type lodCacheKey struct {
	posX, posY, posZ float32
	viewH            int
	rev              uint64
}

// lodCache holds reusable LOD selection scratch state so camera motion and
// steady frames do not allocate fresh bool slices or rebuild temporary maps.
type lodCache struct {
	naturalScratch   naturalLODState
	buildingScratch  []bool
	naturalKey       lodCacheKey
	naturalKeyValid  bool
	buildingKey      lodCacheKey
	buildingKeyValid bool
}

func makeLODCacheKey(cam *scene3d.Camera, viewH int, rev uint64) lodCacheKey {
	return lodCacheKey{posX: cam.Pos.X, posY: cam.Pos.Y, posZ: cam.Pos.Z, viewH: viewH, rev: rev}
}

func resizeBoolSlice(s []bool, n int) []bool {
	if cap(s) >= n {
		s = s[:n]
	} else {
		s = make([]bool, n)
	}
	for i := range s {
		s[i] = false
	}
	return s
}

type propInstanceBatch struct {
	transforms []math3d.Mat4
	colors     []core.Color
	materials  []math3d.Vec4
}

func (b *propInstanceBatch) add(pos geom.Vec3, rotY, scale float32, color [3]float32, material math3d.Vec4) {
	b.addScaled(pos, rotY, math3d.Vec3{X: scale, Y: scale, Z: scale}, color, material)
}

func (b *propInstanceBatch) addScaled(pos geom.Vec3, rotY float32, scale math3d.Vec3, color [3]float32, material math3d.Vec4) {
	b.addScaledColor(pos, rotY, scale, mesh.LinearInstanceColor(color), material)
}

func (b *propInstanceBatch) addColor(pos geom.Vec3, rotY, scale float32, color core.Color, material math3d.Vec4) {
	b.addScaledColor(pos, rotY, math3d.Vec3{X: scale, Y: scale, Z: scale}, color, material)
}

func (b *propInstanceBatch) addScaledColor(pos geom.Vec3, rotY float32, scale math3d.Vec3, color core.Color, material math3d.Vec4) {
	q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
	b.transforms = append(b.transforms, math3d.TRS(
		math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, scale))
	b.colors = append(b.colors, color)
	b.materials = append(b.materials, material)
}

// makePropTransform builds the instance matrix shared by initial upload and
// incremental LOD moves. It matches the previous TRS used for every natural
// prop so cached records upload bit-identically.
func makePropTransform(pos geom.Vec3, rotY float32, scale math3d.Vec3) math3d.Mat4 {
	q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
	return math3d.TRS(math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, scale)
}

// naturalPropInstance is the immutable per-prop instance record cached at map
// upload plus its current natural-instance slot and position within that slot.
// The transform and colour never change when the prop crosses the LOD
// threshold; only the slot it lives in changes.
type naturalPropInstance struct {
	transform math3d.Mat4
	color     core.Color
	farSlot   int32
	nearSlot  int32
	curSlot   int32
	pos       int32
}

// naturalPropCache holds the CPU-side instance data for natural props and the
// per-slot member/array state used by incremental LOD updates. Buffers are
// persistent: a LOD switch only moves flipped props between slot arrays and
// rewrites the affected slot buffers.
type naturalPropCache struct {
	ready        bool
	props        []naturalPropInstance
	batches      []propInstanceBatch // indexed by prop mesh slot; current members
	slotMembers  [][]int32           // per-slot prop IDs parallel to batches
	maxSlotCount []int               // maximum members a slot can ever hold
	tuftProp     []int32             // map tuft index -> prop ID (-1 for stalks)
	treeBase     int32
	bushBase     int32
	rockBase     int32
	dirtySlots   []int
	dirtyFlags   []bool
}

func (c *naturalPropCache) markDirty(slot int) {
	if slot < 0 || slot >= len(c.dirtyFlags) || c.dirtyFlags[slot] {
		return
	}
	c.dirtyFlags[slot] = true
	c.dirtySlots = append(c.dirtySlots, slot)
}

// moveProp relocates one cached prop between its far and near slot arrays in
// O(1): swap-remove from the old slot and append to the new one, marking both
// slots dirty for the next GPU write.
func (c *naturalPropCache) moveProp(id int32, near bool, l propLayouts) {
	if id < 0 || int(id) >= len(c.props) {
		return
	}
	p := &c.props[id]
	to := p.farSlot
	if near {
		to = p.nearSlot
	}
	from := p.curSlot
	if from == to {
		return
	}
	fromSlot, toSlot := int(from), int(to)
	bf := &c.batches[fromSlot]
	pos := int(p.pos)
	last := len(bf.transforms) - 1
	if pos < 0 || pos > last {
		return
	}
	if pos != last {
		bf.transforms[pos] = bf.transforms[last]
		bf.colors[pos] = bf.colors[last]
		// Materials are constant within a mesh slot; no copy needed, but keep
		// the slice length aligned by truncating below.
		members := c.slotMembers[fromSlot]
		movedID := members[last]
		members[pos] = movedID
		c.props[movedID].pos = int32(pos)
	}
	bf.transforms = bf.transforms[:last]
	bf.colors = bf.colors[:last]
	bf.materials = bf.materials[:last]
	c.slotMembers[fromSlot] = c.slotMembers[fromSlot][:last]

	bt := &c.batches[toSlot]
	p.pos = int32(len(bt.transforms))
	bt.transforms = append(bt.transforms, p.transform)
	bt.colors = append(bt.colors, p.color)
	bt.materials = append(bt.materials, l.naturalMaterial(toSlot))
	c.slotMembers[toSlot] = append(c.slotMembers[toSlot], id)
	p.curSlot = to
	c.markDirty(fromSlot)
	c.markDirty(toSlot)
}

// naturalMaterial keeps leaf crowns, stone boulders and flexible meadow
// plants on their original shader paths across both LOD variants.
func (l propLayouts) naturalMaterial(idx int) math3d.Vec4 {
	switch {
	case (idx >= l.grass && idx <= l.stalk) || idx == l.lodGrass || idx == l.lodFlower:
		return math3d.Vec4{Y: 1}
	case (idx >= l.rockStart && idx < l.grass) || (idx >= l.lodRockStart && idx < l.lodGrass):
		return math3d.Vec4{Z: 1}
	default:
		return math3d.Vec4{X: 1}
	}
}

func (l propLayouts) naturalSlots() []int {
	var out []int
	add := func(start, count int) {
		for i := 0; i < count; i++ {
			out = append(out, start+i)
		}
	}
	add(l.broadleafStart, l.broadleafCount)
	add(l.coniferStart, l.coniferCount)
	add(l.bushStart, l.bushCount)
	add(l.rockStart, l.rockCount)
	add(l.lodBroadleafStart, l.lodBroadleafCount)
	add(l.lodConiferStart, l.lodConiferCount)
	add(l.lodBushStart, l.lodBushCount)
	add(l.lodRockStart, l.lodRockCount)
	add(l.grass, 1)
	add(l.flower, 1)
	add(l.lodGrass, 1)
	add(l.lodFlower, 1)
	return out
}

func pickPropVariant(x, z float32, n int) int {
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

func projectedPixels(camPos math3d.Vec3, x, y, z, span, pxPerMeter float32) float32 {
	dx, dy, dz := x-camPos.X, y-camPos.Y, z-camPos.Z
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
	if dist < 1 {
		dist = 1
	}
	return span / dist * pxPerMeter
}

func lodNear(pixels, enter, exit float32, was bool) bool {
	if was {
		return pixels >= exit
	}
	return pixels >= enter
}

// selectNaturalLOD decides which trees, bushes and rocks belong on the
// near-camera LOD0 meshes. It uses projected screen height rather than a raw
// world distance so zooming and viewport size both raise or lower detail in
// the way the player expects.
func selectNaturalLOD(m *mapgen.Map, cam *scene3d.Camera, viewH int, prev naturalLODState) (naturalLODState, bool) {
	var next naturalLODState
	changed := selectNaturalLODInto(m, cam, viewH, prev, &next)
	return next, changed
}

// selectNaturalLODInto is selectNaturalLOD writing into dst, reusing dst's
// slices when their capacity already covers the map so steady camera motion
// allocates nothing.
func selectNaturalLODInto(m *mapgen.Map, cam *scene3d.Camera, viewH int, prev naturalLODState, dst *naturalLODState) bool {
	next := *dst
	next.ready = true
	next.trees = resizeBoolSlice(next.trees, len(m.Trees))
	next.bushes = resizeBoolSlice(next.bushes, len(m.Bushes))
	next.rocks = resizeBoolSlice(next.rocks, len(m.Rocks))
	next.tufts = resizeBoolSlice(next.tufts, len(m.Tufts))
	*dst = next
	if cam == nil || viewH <= 0 {
		return false
	}
	pxPerMeter := float32(viewH) / (2 * float32(math.Tan(float64(camFOV)*0.5)))
	changed := false
	hadPrev := func(s []bool, n int) bool { return len(s) == n }
	for i := range m.Trees {
		t := &m.Trees[i]
		span := float32(8.5) * t.Scale
		if t.Kind == mapgen.TreeConifer {
			span = float32(13.0) * t.Scale
		}
		px := projectedPixels(cam.Pos, t.Pos.X, t.Pos.Y+span*0.5, t.Pos.Z, span, pxPerMeter)
		was := hadPrev(prev.trees, len(m.Trees)) && prev.trees[i]
		next.trees[i] = lodNear(px, naturalLODThresholds.treeEnter, naturalLODThresholds.treeExit, was)
		changed = changed || (was != next.trees[i])
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		span := float32(0.95) * b.Scale
		px := projectedPixels(cam.Pos, b.Pos.X, b.Pos.Y+span*0.5, b.Pos.Z, span, pxPerMeter)
		was := hadPrev(prev.bushes, len(m.Bushes)) && prev.bushes[i]
		next.bushes[i] = lodNear(px, naturalLODThresholds.bushEnter, naturalLODThresholds.bushExit, was)
		changed = changed || (was != next.bushes[i])
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		span := float32(0.80) * rk.Scale
		px := projectedPixels(cam.Pos, rk.Pos.X, rk.Pos.Y+span*0.5, rk.Pos.Z, span, pxPerMeter)
		was := hadPrev(prev.rocks, len(m.Rocks)) && prev.rocks[i]
		next.rocks[i] = lodNear(px, naturalLODThresholds.rockEnter, naturalLODThresholds.rockExit, was)
		changed = changed || (was != next.rocks[i])
	}
	for i := range m.Tufts {
		tf := &m.Tufts[i]
		if tf.Kind != 0 && tf.Kind != 1 { // grass and flowers only; tall stalks stay LOD1
			continue
		}
		span := float32(0.42) * tf.Scale
		enter, exit := naturalLODThresholds.grassEnter, naturalLODThresholds.grassExit
		if tf.Kind == 1 {
			span = float32(0.40) * tf.Scale
			enter, exit = naturalLODThresholds.flowerEnter, naturalLODThresholds.flowerExit
		}
		px := projectedPixels(cam.Pos, tf.Pos.X, tf.Pos.Y+span*0.5, tf.Pos.Z, span, pxPerMeter)
		was := hadPrev(prev.tufts, len(m.Tufts)) && prev.tufts[i]
		next.tufts[i] = lodNear(px, enter, exit, was)
		changed = changed || (was != next.tufts[i])
	}
	return changed
}

// updateNaturalLOD moves only the props whose near/far state changed between
// persistent per-slot instance arrays, then rewrites only the affected slot
// buffers. The per-prop transforms/colours are cached from map upload; camera
// drags no longer regenerate all instances or reallocate GPU buffers.
func (r *Renderer) updateNaturalLOD(dev *gpu.Device, m *mapgen.Map, res *mapResources, cam *scene3d.Camera, viewH int) error {
	if dev == nil || m == nil || res == nil || !res.lod.ready || len(res.instances) != r.layouts.total {
		return nil
	}
	var key lodCacheKey
	keyValid := cam != nil
	if keyValid {
		key = makeLODCacheKey(cam, viewH, res.rev)
		if r.lod.naturalKeyValid && r.lod.naturalKey == key {
			return nil
		}
	}
	changed := selectNaturalLODInto(m, cam, viewH, res.lod, &r.lod.naturalScratch)
	if !changed {
		if keyValid {
			r.lod.naturalKey, r.lod.naturalKeyValid = key, true
		}
		return nil
	}
	rebuildStart := time.Now()
	next := r.lod.naturalScratch
	nc := &res.natural
	if !nc.ready || len(nc.batches) != r.layouts.total {
		// The incremental cache is built by uploadInstances; without it there
		// is nothing safe to move, so leave the previous LOD state in place.
		return nil
	}
	nc.dirtySlots = nc.dirtySlots[:0]
	prev := res.lod
	hadPrev := func(s []bool, n int) bool { return len(s) == n }
	hadTrees := hadPrev(prev.trees, len(m.Trees))
	for i := range m.Trees {
		was := hadTrees && prev.trees[i]
		if was != next.trees[i] {
			nc.moveProp(nc.treeBase+int32(i), next.trees[i], r.layouts)
		}
	}
	hadBushes := hadPrev(prev.bushes, len(m.Bushes))
	for i := range m.Bushes {
		was := hadBushes && prev.bushes[i]
		if was != next.bushes[i] {
			nc.moveProp(nc.bushBase+int32(i), next.bushes[i], r.layouts)
		}
	}
	hadRocks := hadPrev(prev.rocks, len(m.Rocks))
	for i := range m.Rocks {
		was := hadRocks && prev.rocks[i]
		if was != next.rocks[i] {
			nc.moveProp(nc.rockBase+int32(i), next.rocks[i], r.layouts)
		}
	}
	hadTufts := hadPrev(prev.tufts, len(m.Tufts))
	for i := range m.Tufts {
		id := nc.tuftProp[i]
		if id < 0 {
			continue
		}
		was := hadTufts && prev.tufts[i]
		if was != next.tufts[i] {
			nc.moveProp(id, next.tufts[i], r.layouts)
		}
	}
	// Rewrite only the slot buffers that actually changed, in place.
	for _, slot := range nc.dirtySlots {
		nc.dirtyFlags[slot] = false
		batch := &nc.batches[slot]
		n := len(batch.transforms)
		if n == 0 {
			res.instCounts[slot] = 0
			continue
		}
		buf := res.instances[slot]
		if buf == nil {
			capWant := nc.maxSlotCount[slot]
			if capWant < n {
				capWant = n
			}
			r.perf.instanceBuffersCreated.Add(1)
			created, err := render3d.NewInstanceBuffer(r.cx, dev, render3d.InstanceBufferOptions{
				Label:    fmt.Sprintf("valley.inst%d", slot),
				Capacity: capWant,
				Retained: true,
			})
			if err != nil {
				return fmt.Errorf("natural lod slot %d: %w", slot, err)
			}
			res.instances[slot] = created
			buf = created
		}
		if err := buf.Write(batch.transforms, batch.colors, batch.materials); err != nil {
			return fmt.Errorf("natural lod slot %d: %w", slot, err)
		}
		res.instCounts[slot] = uint32(n)
	}
	old := res.lod
	res.lod = next
	r.lod.naturalScratch = old
	if keyValid {
		r.lod.naturalKey, r.lod.naturalKeyValid = key, true
	}
	r.perf.naturalLODRebuilds.Add(1)
	r.perf.naturalLODRebuildNanos.Add(time.Since(rebuildStart).Nanoseconds())
	return nil
}

// selectBuildingLOD chooses whole cottage yards for the detailed LOD0 mesh.
// It projects the largest hut width at the camera and uses hysteresis so a
// yard flicks once instead of swapping back and forth across the boundary.
func selectBuildingLOD(m *mapgen.Map, cam *scene3d.Camera, viewH int, prev []bool, ready bool) ([]bool, bool) {
	var next []bool
	changed := selectBuildingLODInto(m, cam, viewH, prev, ready, &next)
	return next, changed
}

// selectBuildingLODInto is selectBuildingLOD writing into dst, reusing its
// slice capacity across calls.
func selectBuildingLODInto(m *mapgen.Map, cam *scene3d.Camera, viewH int, prev []bool, ready bool, dst *[]bool) bool {
	next := resizeBoolSlice(*dst, len(m.Structures))
	*dst = next
	if cam == nil || viewH <= 0 {
		return false
	}
	pxPerMeter := float32(viewH) / (2 * float32(math.Tan(float64(camFOV)*0.5)))
	changed := false
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != build.StructureCottage || len(st.Huts) == 0 {
			continue
		}
		best := float32(0)
		for _, h := range st.Huts {
			span := h.Width
			if h.Depth > span {
				span = h.Depth
			}
			px := projectedPixels(cam.Pos, h.Pos.X, h.Pos.Y+0.8, h.Pos.Z, span, pxPerMeter)
			if px > best {
				best = px
			}
		}
		was := ready && i < len(prev) && prev[i]
		next[i] = lodNear(best, buildingLODThresholds.enter, buildingLODThresholds.exit, was)
		changed = changed || (was != next[i])
	}
	return changed
}

// updateBuildingLOD rebuilds cottage yard batches only when the near set
// changes. Only the few near yards pay the LOD0 triangle cost; distant yards
// stay on the original mesh. An unchanged camera/map skips the selection scan.
func (r *Renderer) updateBuildingLOD(dev *gpu.Device, m *mapgen.Map, res *mapResources, cam *scene3d.Camera, viewH int) error {
	if dev == nil || m == nil || res == nil || !res.buildingLODReady {
		return nil
	}
	var key lodCacheKey
	keyValid := cam != nil
	if keyValid {
		key = makeLODCacheKey(cam, viewH, res.rev)
		if r.lod.buildingKeyValid && r.lod.buildingKey == key {
			return nil
		}
	}
	changed := selectBuildingLODInto(m, cam, viewH, res.buildingLOD, res.buildingLODReady, &r.lod.buildingScratch)
	if !changed {
		if keyValid {
			r.lod.buildingKey, r.lod.buildingKeyValid = key, true
		}
		return nil
	}
	rebuildStart := time.Now()
	next := r.lod.buildingScratch
	// Swap cached per-yard LOD meshes; roof shadows do not depend on LOD and
	// stay untouched. Only the switched yard recomputes its fence post list,
	// and only the small structure contact half is re-uploaded.
	if err := r.updateBuildingYardLOD(dev, m, res, next); err != nil {
		return err
	}
	old := res.buildingLOD
	res.buildingLOD = next
	r.lod.buildingScratch = old
	if _, err := r.uploadPostShadows(dev, m, res, next); err != nil {
		return err
	}
	if err := r.uploadStructureContactShadows(dev, m, res); err != nil {
		return err
	}
	if keyValid {
		r.lod.buildingKey, r.lod.buildingKeyValid = key, true
	}
	r.perf.buildingLODRebuilds.Add(1)
	r.perf.buildingLODRebuildNanos.Add(time.Since(rebuildStart).Nanoseconds())
	return nil
}
