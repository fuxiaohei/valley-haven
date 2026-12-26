package render

import (
	"fmt"
	"log"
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
	next := naturalLODState{
		ready:  true,
		trees:  make([]bool, len(m.Trees)),
		bushes: make([]bool, len(m.Bushes)),
		rocks:  make([]bool, len(m.Rocks)),
		tufts:  make([]bool, len(m.Tufts)),
	}
	if cam == nil || viewH <= 0 {
		return next, false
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
	return next, changed
}

func naturalLODCounts(m *mapgen.Map, lod naturalLODState) (trees, bushes, rocks, grass, flowers int) {
	for _, near := range lod.trees {
		if near {
			trees++
		}
	}
	for _, near := range lod.bushes {
		if near {
			bushes++
		}
	}
	for _, near := range lod.rocks {
		if near {
			rocks++
		}
	}
	for i, near := range lod.tufts {
		if !near || i >= len(m.Tufts) {
			continue
		}
		switch m.Tufts[i].Kind {
		case 0:
			grass++
		case 1:
			flowers++
		}
	}
	return
}

func fillNaturalLODLists(m *mapgen.Map, l propLayouts, lod naturalLODState, lists []propInstanceBatch, shade []float32) {
	leafMat := l.naturalMaterial(l.broadleafStart)
	stoneMat := l.naturalMaterial(l.rockStart)
	near := func(s []bool, i int) bool { return i < len(s) && s[i] }
	for i := range m.Trees {
		t := &m.Trees[i]
		if t.Kind == mapgen.TreeConifer {
			v := pickPropVariant(t.Pos.X, t.Pos.Z, l.coniferCount)
			slot := l.coniferStart + v
			if near(lod.trees, i) {
				slot = l.lodConiferStart + v%l.lodConiferCount
			}
			lists[slot].addScaled(t.Pos, t.RotY, treeInstanceScale(t), t.Color, leafMat)
		} else {
			v := pickPropVariant(t.Pos.X, t.Pos.Z, l.broadleafCount)
			slot := l.broadleafStart + v
			if near(lod.trees, i) {
				slot = l.lodBroadleafStart + v%l.lodBroadleafCount
			}
			lists[slot].addScaled(t.Pos, t.RotY, treeInstanceScale(t), t.Color, leafMat)
		}
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		v := pickPropVariant(b.Pos.X, b.Pos.Z, l.bushCount)
		slot := l.bushStart + v
		if near(lod.bushes, i) {
			slot = l.lodBushStart + v%l.lodBushCount
		}
		lists[slot].add(b.Pos, b.RotY, b.Scale, b.Color, leafMat)
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		v := int(rk.Variant) % l.rockCount
		if v < 0 {
			v = -v
		}
		slot := l.rockStart + v
		if near(lod.rocks, i) {
			slot = l.lodRockStart + v%l.lodRockCount
		}
		pos := geom.Vec3{X: rk.Pos.X, Y: rk.Pos.Y - 0.10*rk.Scale, Z: rk.Pos.Z}
		lists[slot].add(pos, rk.RotY, rk.Scale, rk.Color, stoneMat)
	}
	grassMat := l.naturalMaterial(l.grass)
	for i := range m.Tufts {
		tf := &m.Tufts[i]
		col := shadeTuftColor(tf.Color, shadeAt(shade, tf.Pos.X, tf.Pos.Z))
		switch tf.Kind {
		case 0:
			slot := l.grass
			if near(lod.tufts, i) {
				slot = l.lodGrass
			}
			lists[slot].addColor(tf.Pos, tf.RotY, tf.Scale, col, grassMat)
		case 1:
			slot := l.flower
			if near(lod.tufts, i) {
				slot = l.lodFlower
			}
			lists[slot].addColor(tf.Pos, tf.RotY, tf.Scale, col, grassMat)
		}
	}
}

func uploadInstanceBatch(cx *core.Scope, dev *gpu.Device, label string, batch propInstanceBatch) (*render3d.InstanceBuffer, error) {
	if len(batch.transforms) == 0 {
		return nil, nil
	}
	buf, err := render3d.NewInstanceBuffer(cx, dev, render3d.InstanceBufferOptions{
		Label:    label,
		Capacity: len(batch.transforms),
		Retained: true,
	})
	if err != nil {
		return nil, err
	}
	if err := buf.Write(batch.transforms, batch.colors, batch.materials); err != nil {
		_ = buf.Close()
		return nil, err
	}
	return buf, nil
}

// updateNaturalLOD re-buckets the natural prop instance buffers when the
// near/far set changes. Ground cover and shadow buffers are never touched.
func (r *Renderer) updateNaturalLOD(dev *gpu.Device, m *mapgen.Map, res *mapResources, cam *scene3d.Camera, viewH int) error {
	if dev == nil || m == nil || res == nil || !res.lod.ready || len(res.instances) != r.layouts.total {
		return nil
	}
	next, changed := selectNaturalLOD(m, cam, viewH, res.lod)
	if !changed {
		return nil
	}
	rebuildStart := time.Now()
	lists := make([]propInstanceBatch, r.layouts.total)
	fillNaturalLODLists(m, r.layouts, next, lists, res.shadeGrid)
	lookup := map[int]propInstanceBatch{}
	for _, slot := range r.layouts.naturalSlots() {
		lookup[slot] = lists[slot]
	}
	for _, slot := range r.layouts.naturalSlots() {
		batch := lookup[slot]
		if res.instances[slot] != nil {
			_ = res.instances[slot].Close()
			res.instances[slot] = nil
			res.instCounts[slot] = 0
		}
		if len(batch.transforms) == 0 {
			continue
		}
		r.perf.instanceBuffersCreated.Add(1)
		buf, err := uploadInstanceBatch(r.cx, dev, fmt.Sprintf("valley.inst%d", slot), batch)
		if err != nil {
			return fmt.Errorf("natural lod slot %d: %w", slot, err)
		}
		res.instances[slot] = buf
		res.instCounts[slot] = uint32(len(batch.transforms))
	}
	res.lod = next
	r.perf.naturalLODRebuilds.Add(1)
	r.perf.naturalLODRebuildNanos.Add(time.Since(rebuildStart).Nanoseconds())
	trees, bushes, rocks, grass, flowers := naturalLODCounts(m, next)
	log.Printf("natural lod updated: lod0 trees=%d bushes=%d rocks=%d grass=%d flowers=%d", trees, bushes, rocks, grass, flowers)
	return nil
}

// selectBuildingLOD chooses whole cottage yards for the detailed LOD0 mesh.
// It projects the largest hut width at the camera and uses hysteresis so a
// yard flicks once instead of swapping back and forth across the boundary.
func selectBuildingLOD(m *mapgen.Map, cam *scene3d.Camera, viewH int, prev []bool, ready bool) ([]bool, bool) {
	next := make([]bool, len(m.Structures))
	if cam == nil || viewH <= 0 {
		return next, false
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
	return next, changed
}

// updateBuildingLOD rebuilds cottage yard batches only when the near set
// changes. Only the few near yards pay the LOD0 triangle cost; distant yards
// stay on the original mesh.
func (r *Renderer) updateBuildingLOD(dev *gpu.Device, m *mapgen.Map, res *mapResources, cam *scene3d.Camera, viewH int) error {
	if dev == nil || m == nil || res == nil || !res.buildingLODReady {
		return nil
	}
	next, changed := selectBuildingLOD(m, cam, viewH, res.buildingLOD, res.buildingLODReady)
	if !changed {
		return nil
	}
	rebuildStart := time.Now()
	if err := r.uploadBuildingLODBatches(dev, m, res, next); err != nil {
		return err
	}
	res.buildingLOD = next
	// Fence post shadows and foot contacts follow the same LOD spacing as the
	// yard mesh; otherwise a distant yard's coarse fence would still cast a
	// dense row of LOD0 post shadows (r01 R2).
	if err := r.uploadBuildingShadows(dev, m, res, next); err != nil {
		return err
	}
	posts, err := r.uploadPostShadows(dev, m, res, next)
	if err != nil {
		return err
	}
	if err := r.uploadContactShadows(dev, m, res); err != nil {
		return err
	}
	near := 0
	for _, v := range next {
		if v {
			near++
		}
	}
	r.perf.buildingLODRebuilds.Add(1)
	r.perf.buildingLODRebuildNanos.Add(time.Since(rebuildStart).Nanoseconds())
	log.Printf("building lod updated: lod0 yards=%d fence_post_shadows=%d rebuild_ms=%.3f", near, posts, float64(time.Since(rebuildStart).Microseconds())/1000)
	return nil
}
