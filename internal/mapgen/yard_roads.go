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

// orientCottagesToRoads turns cottage doors toward the nearest road when a
// valid orientation exists inside the same yard rectangle. It only rotates
// models: hut centres, yard polygons and natural props stay untouched. With no
// nearby road (or no valid orientation) the existing design is preserved.
func (m *Map) orientCottagesToRoads() bool {
	changed := false
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != StructureCottage || len(st.Huts) == 0 || len(st.Poly) < 3 {
			continue
		}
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
	}
	return changed
}
