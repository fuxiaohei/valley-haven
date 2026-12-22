package mapgen

import (
	"math"

	"valleyhaven/internal/build"
)

func pointInAnyArea(x, z float32, yards []*build.Structure) bool {
	for _, st := range yards {
		if len(st.Poly) >= 3 && build.PointInPoly(x, z, st.Poly) {
			return true
		}
	}
	return false
}

func filterOutsideAreas[T any](items []T, pos func(T) Vec3, yards []*build.Structure) ([]T, bool) {
	if len(items) == 0 || len(yards) == 0 {
		return items, false
	}
	out := items[:0]
	changed := false
	for _, item := range items {
		p := pos(item)
		if pointInAnyArea(p.X, p.Z, yards) {
			changed = true
			continue
		}
		out = append(out, item)
	}
	if !changed {
		return items, false
	}
	if len(out) == 0 {
		return nil, true
	}
	return out, true
}

// keepYardTuft decides which non-flower weeds survive inside a yard. It keeps
// roughly half of the grass clumps and tall stalks using a stable position hash
// (about the same in every season), while removing flowers entirely.
func keepYardTuft(t Tuft) bool {
	if t.Kind == 1 {
		return false
	}
	h := uint64(math.Float32bits(t.Pos.X))*0x9e3779b97f4a7c15 ^
		uint64(math.Float32bits(t.Pos.Z))*0xc2b2ae3d27d4eb4f ^
		uint64(t.Kind)*0x94d049bb133111eb
	h ^= h >> 29
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	return h&1 == 0
}

func filterYardWeeds(items []Tuft, yards []*build.Structure) ([]Tuft, bool) {
	if len(items) == 0 || len(yards) == 0 {
		return items, false
	}
	out := items[:0]
	changed := false
	for _, t := range items {
		if pointInAnyArea(t.Pos.X, t.Pos.Z, yards) && !keepYardTuft(t) {
			changed = true
			continue
		}
		out = append(out, t)
	}
	if !changed {
		return items, false
	}
	if len(out) == 0 {
		return nil, true
	}
	return out, true
}

// removeYardProps clears trees, bushes, rocks and flowers inside the fenced
// cottage yards, and thins the remaining non-flower weeds to about half. Every
// surviving prop keeps its original order, coordinates and colours; the weeds
// that stay are still baked as normal ground-level tufts and shadows.
func (m *Map) removeYardProps(yards []*build.Structure) bool {
	if len(yards) == 0 {
		return false
	}
	changed := false
	var c bool
	if m.Trees, c = filterOutsideAreas(m.Trees, func(t Tree) Vec3 { return t.Pos }, yards); c {
		changed = true
	}
	if m.Bushes, c = filterOutsideAreas(m.Bushes, func(b Bush) Vec3 { return b.Pos }, yards); c {
		changed = true
	}
	if m.Rocks, c = filterOutsideAreas(m.Rocks, func(r Rock) Vec3 { return r.Pos }, yards); c {
		changed = true
	}
	if m.Tufts, c = filterYardWeeds(m.Tufts, yards); c {
		changed = true
	}
	return changed
}

func (m *Map) clearYardProps(st *build.Structure) bool {
	if st == nil || st.Kind != build.StructureCottage || len(st.Poly) < 3 {
		return false
	}
	return m.removeYardProps([]*build.Structure{st})
}

// removeAllPropsIn clears every natural tree, bush, rock and tuft whose base
// lies inside one of the given areas. Surviving props outside keep their order.
func (m *Map) removeAllPropsIn(areas []*build.Structure) bool {
	if len(areas) == 0 {
		return false
	}
	changed := false
	var c bool
	if m.Trees, c = filterOutsideAreas(m.Trees, func(t Tree) Vec3 { return t.Pos }, areas); c {
		changed = true
	}
	if m.Bushes, c = filterOutsideAreas(m.Bushes, func(b Bush) Vec3 { return b.Pos }, areas); c {
		changed = true
	}
	if m.Rocks, c = filterOutsideAreas(m.Rocks, func(r Rock) Vec3 { return r.Pos }, areas); c {
		changed = true
	}
	if m.Tufts, c = filterOutsideAreas(m.Tufts, func(t Tuft) Vec3 { return t.Pos }, areas); c {
		changed = true
	}
	return changed
}

// clearFarmProps removes all natural props inside one farm polygon; crops are
// painted afterwards in place of the cleared ground cover.
func (m *Map) clearFarmProps(st *build.Structure) bool {
	if st == nil || st.Kind != build.StructureFarm || len(st.Poly) < 3 {
		return false
	}
	return m.removeAllPropsIn([]*build.Structure{st})
}

// clearFarmPropsAll clears every resolved farm during full generation before
// tile signatures, shadows and albedo overlays are computed.
func (m *Map) clearFarmPropsAll() bool {
	var farms []*build.Structure
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind == build.StructureFarm && len(st.Poly) >= 3 {
			farms = append(farms, st)
		}
	}
	return m.removeAllPropsIn(farms)
}

// clearRoadProps clears every natural prop inside one road footprint.
func (m *Map) clearRoadProps(st *build.Structure) bool {
	if st == nil || st.Kind != build.StructureRoad || len(st.Poly) < 3 {
		return false
	}
	return m.removeAllPropsIn([]*build.Structure{st})
}

// clearRoadPropsAll clears all resolved road footprints during generation.
func (m *Map) clearRoadPropsAll() bool {
	var roads []*build.Structure
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind == build.StructureRoad && len(st.Poly) >= 3 {
			roads = append(roads, st)
		}
	}
	return m.removeAllPropsIn(roads)
}

// clearYardPropsAll is called after natural placement during generation so
// every resolved cottage yard starts clean and no tuft shadows are baked there.
func (m *Map) clearYardPropsAll() bool {
	var yards []*build.Structure
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind == build.StructureCottage && len(st.Poly) >= 3 {
			yards = append(yards, st)
		}
	}
	return m.removeYardProps(yards)
}

// refreshPropStats recomputes natural prop counters after incremental yard
// cleanup; terrain/water scans in computeStats are unaffected.
func (m *Map) refreshPropStats() {
	m.Stats.Trees = len(m.Trees)
	m.Stats.Conifer, m.Stats.Broadleaf = 0, 0
	for _, t := range m.Trees {
		if t.Kind == TreeConifer {
			m.Stats.Conifer++
		} else {
			m.Stats.Broadleaf++
		}
	}
	m.Stats.Rocks = len(m.Rocks)
	m.Stats.Bushes = len(m.Bushes)
	m.Stats.Tufts = len(m.Tufts)
}
