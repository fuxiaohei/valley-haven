package render

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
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

// makePropTransform builds the TRS matrix used for every natural prop when
// its pre-packed instance record is cached at map upload.
func makePropTransform(pos geom.Vec3, rotY float32, scale math3d.Vec3) math3d.Mat4 {
	q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), rotY)
	return math3d.TRS(math3d.Vec3{X: pos.X, Y: pos.Y, Z: pos.Z}, q, scale)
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
