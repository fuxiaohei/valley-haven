package mapgen

import "math"

// Cottage describes the whole roof, not just the walls. Right is the ridge
// direction; the door faces the perpendicular (-Right.Z, Right.X).
type Cottage struct {
	Pos          Vec3
	Right        Vec2
	Width, Depth float32
	Seed         uint64
}

func (h Cottage) point(x, z float32) Vec2 {
	return Vec2{h.Pos.X + x*h.Right.X - z*h.Right.Z, h.Pos.Z + x*h.Right.Z + z*h.Right.X}
}

// Test the entire expanded roof against the rim, including narrow concave
// bites between corners. The center has already been tested for inclusion.
// Local X, local Z and each edge normal are the separating axes for a
// rectangle and a line segment. Also measure free space in front of the door.
func (h Cottage) frontSpace(poly []Vec2, margin float32) float32 {
	local := func(p Vec2) (float32, float32) {
		x, z := p.X-h.Pos.X, p.Z-h.Pos.Z
		return x*h.Right.X + z*h.Right.Z, z*h.Right.X - x*h.Right.Z
	}
	w, d := h.Width/2+margin, h.Depth/2+margin
	front := float32(1000)
	x, z := local(poly[len(poly)-1])
	for _, p := range poly {
		u, v := local(p)
		if min(x, u) <= w && max(x, u) >= -w && min(z, v) <= d && max(z, v) >= -d && abs32(x*v-u*z) <= w*abs32(v-z)+d*abs32(u-x) {
			return -1
		}
		if (x > 0) != (u > 0) {
			if dist := (z*u - v*x) / (u - x); dist > 0 {
				front = min(front, dist)
			}
		}
		x, z = u, v
	}
	return front - h.Depth/2
}

func (h Cottage) radius() float32 {
	return 0.5 * float32(math.Hypot(float64(h.Width), float64(h.Depth)))
}

// Lay out a courtyard, not a packing problem. Try full-size roofs first,
// pointing into open space. Leave at least half the plot uncovered, and stop
// rather than shrinking extra cottages to fill leftover corners.
func (m *Map) layoutYard(st *Structure) []Cottage {
	if len(st.Poly) < 3 {
		return nil
	}
	var area float32
	for i, p := range st.Poly {
		q := st.Poly[(i+1)%len(st.Poly)]
		area += (p.X-st.Pos.X)*(q.Z-st.Pos.Z) - (p.Z-st.Pos.Z)*(q.X-st.Pos.X)
	}
	area = abs32(area) * 0.5
	budget := area * 0.46
	target := min(3, 1+int(area/46))
	var anchors []Vec2
	for _, c := range st.Cells {
		x, z := BuildingCellCenter(c)
		for _, dx := range [...]float32{0, BuildingModule / 2} {
			for _, dz := range [...]float32{0, BuildingModule / 2} {
				if pointInPoly(x+dx, z+dz, st.Poly) {
					anchors = append(anchors, Vec2{x + dx, z + dz})
				}
			}
		}
	}
	var huts []Cottage
	const diag = 0.70710678
	for i := 0; i < target; i++ {
		var best Cottage
		for _, width := range [...]float32{4.6, 4.05, 3.5, 3, 2.55, 2.12, 1.85, 1.55, 1.18} {
			if i > 0 && width < 3 {
				break
			}
			depth := width * 0.59
			if width*depth > budget {
				continue
			}
			bestScore := float32(-1e6)
			h := Cottage{Width: width, Depth: depth, Seed: st.Seed + uint64(i)*137}
			margin := min(float32(0.30), width*0.095)
			for _, p := range anchors {
				gap := float32(100)
				for _, prev := range huts {
					gap = min(gap, float32(math.Hypot(float64(p.X-prev.Pos.X), float64(p.Z-prev.Pos.Z)))-prev.radius()-h.radius())
				}
				if gap < 1.4 {
					continue
				}
				h.Pos = Vec3{p.X, m.HeightAt(p.X, p.Z), p.Z}
				for _, axis := range [...]Vec2{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {diag, diag}, {diag, -diag}, {-diag, diag}, {-diag, -diag}} {
					h.Right = axis
					space := h.frontSpace(st.Poly, margin)
					if space < margin {
						continue
					}
					// Prefer a flat foundation and a clear apron leading into the yard.
					var slope float32
					for _, dx := range [...]float32{-0.4, 0.4} {
						for _, dz := range [...]float32{-0.4, 0.4} {
							q := h.point(dx*width, dz*depth)
							slope = max(slope, abs32(m.HeightAt(q.X, q.Z)-h.Pos.Y))
						}
					}
					score := min(space, 4) + 0.4*min(gap, 5) - 6*slope
					if abs32(axis.X) == diag {
						score -= 0.55
					}
					if score > bestScore {
						best, bestScore = h, score
					}
				}
			}
			if best.Width > 0 {
				break
			}
		}
		if best.Width == 0 {
			break
		}
		huts = append(huts, best)
		budget -= best.Width * best.Depth
	}
	return huts
}
