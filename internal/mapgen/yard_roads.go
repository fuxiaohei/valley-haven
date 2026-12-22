package mapgen

import "math"

// How far from a cottage's centre a road still pulls its door around.
// Beyond this range the cottage keeps the normal layoutYard orientation.
const roadFacingRange = float32(15.0)

var hutAxes = [...]Vec2{
	{X: 1}, {Z: 1}, {X: -1}, {Z: -1},
	{X: 0.70710678, Z: 0.70710678},
	{X: 0.70710678, Z: -0.70710678},
	{X: -0.70710678, Z: 0.70710678},
	{X: -0.70710678, Z: -0.70710678},
}

func (m *Map) nearestRoadDirection(from Vec3) (Vec2, bool) {
	var best Vec2
	bestDist := float32(math.MaxFloat32)
	found := false
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != StructureRoad {
			continue
		}
		for _, c := range st.Cells {
			x := (float32(c.X) + 0.5) * BuildingModule
			z := (float32(c.Z) + 0.5) * BuildingModule
			dx, dz := x-from.X, z-from.Z
			d := dx*dx + dz*dz
			if d < bestDist {
				bestDist = d
				best = Vec2{X: dx, Z: dz}
				found = true
			}
		}
	}
	if !found {
		return Vec2{}, false
	}
	dist := float32(math.Sqrt(float64(bestDist)))
	if dist < 1e-4 || dist > roadFacingRange {
		return Vec2{}, false
	}
	return Vec2{X: best.X / dist, Z: best.Z / dist}, true
}

// orientCottageToRoads is called once while a new cottage is created. It
// considers roads that already exist at that moment and turns the new cottage's
// doors toward the nearest road side when a valid orientation fits inside the
// unchanged yard rectangle. Once appended, a built cottage is never rotated by
// later road work; that keeps built doors stable and leaves future gameplay
// rules (for example requiring a road before building) to placement logic.
func (m *Map) orientCottageToRoads(st *Structure) bool {
	if st == nil || st.Kind != StructureCottage || len(st.Huts) == 0 || len(st.Poly) < 3 {
		return false
	}
	changed := false
	for hi := range st.Huts {
		h := &st.Huts[hi]
		dir, ok := m.nearestRoadDirection(h.Pos)
		if !ok {
			continue
		}
		margin := min(float32(0.30), h.Width*0.095)
		frontDot := func(right Vec2) float32 {
			return -right.Z*dir.X + right.X*dir.Z
		}
		bestRight := h.Right
		bestDot := frontDot(h.Right)
		if bestDot >= 0.995 {
			continue
		}
		for _, axis := range hutAxes {
			cand := *h
			cand.Right = axis
			if cand.frontSpace(st.Poly, margin) < margin {
				continue
			}
			if dot := frontDot(axis); dot > 0.25 && dot > bestDot+0.12 {
				bestDot = dot
				bestRight = axis
			}
		}
		if bestRight != h.Right {
			h.Right = bestRight
			changed = true
		}
	}
	return changed
}
