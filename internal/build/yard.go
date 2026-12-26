package build

import (
	"math"

	"valleyhaven/internal/geom"
)

// Cottage describes the whole roof, not just the walls. Right is the ridge
// direction; the door faces the perpendicular (-Right.Z, Right.X).
type Cottage struct {
	Pos          geom.Vec3
	Right        geom.Vec2
	Width, Depth float32
	Seed         uint64
}

const CottageWidth = float32(4.2)

// Twin-entry cottages have two doors flanking a central window. Offsets are
// measured from the wall centre in units of the four-unit mesh frame.
func (h Cottage) DoorSpread() float32 {
	if h.Seed%3 == 1 {
		return 0.73
	}
	return 0
}

func (h Cottage) point(x, z float32) geom.Vec2 {
	return geom.Vec2{X: h.Pos.X + x*h.Right.X - z*h.Right.Z, Z: h.Pos.Z + x*h.Right.Z + z*h.Right.X}
}

// Test the entire expanded roof against the rim, including narrow concave
// bites between corners. The center has already been tested for inclusion.
// Local X, local Z and each edge normal are the separating axes for a
// rectangle and a line segment. Also measure free space in front of the door.
func (h Cottage) frontSpace(poly []geom.Vec2, margin float32) float32 {
	local := func(p geom.Vec2) (float32, float32) {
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

// layoutYard lays out a courtyard, not a packing problem. Try full-size roofs
// first, pointing into open space. Reserve room for one full brush stamp and
// stop rather than shrinking extra cottages to fill leftover corners.
func layoutYard(field Field, st *Structure) []Cottage {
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
	if len(st.Cells) >= 9 {
		budget = max(budget, CottageWidth*(CottageWidth*0.59))
	}
	target := min(3, 1+int(area/46))
	if target > 1 {
		if huts := courtyard(field, st, target, budget); huts != nil {
			return huts
		}
	}
	var anchors []geom.Vec2
	for _, c := range st.Cells {
		x, z := BuildingCellCenter(c)
		for _, dx := range [...]float32{0, BuildingModule / 2} {
			for _, dz := range [...]float32{0, BuildingModule / 2} {
				if PointInPoly(x+dx, z+dz, st.Poly) {
					anchors = append(anchors, geom.Vec2{X: x + dx, Z: z + dz})
				}
			}
		}
	}
	var huts []Cottage
	const diag = 0.70710678
	for i := 0; i < target; i++ {
		var best Cottage
		// Only legacy footprints without a full brush stamp may need
		// a smaller single roof. Never shrink additional wings to fit.
		for _, width := range [...]float32{CottageWidth, 3.5, 3, 2.55, 2.12, 1.85, 1.55, 1.18} {
			if i > 0 && width < CottageWidth {
				break
			}
			depth := width * 0.59
			if width*depth > budget {
				continue
			}
			bestScore := float32(-1e6)
			h := Cottage{Width: width, Depth: depth, Seed: st.Seed + uint64(i)*137}
			margin := min(float32(0.12), width*0.095)
			for _, p := range anchors {
				gap := float32(100)
				for _, prev := range huts {
					gap = min(gap, float32(math.Hypot(float64(p.X-prev.Pos.X), float64(p.Z-prev.Pos.Z)))-prev.radius()-h.radius())
				}
				if gap < 1.4 {
					continue
				}
				h.Pos = geom.Vec3{X: p.X, Y: field.HeightAt(p.X, p.Z), Z: p.Z}
				for _, axis := range [...]geom.Vec2{{X: 1}, {Z: 1}, {X: -1}, {Z: -1}, {X: diag, Z: diag}, {X: diag, Z: -diag}, {X: -diag, Z: diag}, {X: -diag, Z: -diag}} {
					h.Right = axis
					space := h.frontSpace(st.Poly, margin)
					if space < margin {
						continue
					}
					// Prefer a flat foundation and a clear apron leading into the yard.
					slope := foundationSlope(field, h)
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

// courtyard arranges a main hall and one or two wings around
// a clear approach to the gate. Try both handednesses and all cardinal
// fronts, using the site seed to break ties on level, symmetric plots.
func courtyard(field Field, st *Structure, count int, budget float32) []Cottage {
	const width = CottageWidth
	var best []Cottage
	bestSlope := float32(0.20)
	for k := 0; k < 8; k++ {
		choice := (int(st.Seed&7) + k) % 8
		axis := hutAxes[choice%4]
		side := float32(1)
		if choice >= 4 {
			side = -1
		}
		main := Cottage{Pos: st.Pos, Right: axis, Width: width, Depth: width * 0.59, Seed: st.Seed}
		shift := float32(0)
		if count == 2 {
			shift = -side * 0.43
		}
		p := main.point(shift*width, -0.64*width)
		main.Pos.X, main.Pos.Z = p.X, p.Z
		huts := []Cottage{main}
		for j := 1; j < count; j++ {
			if count == 3 {
				p = main.point(side*.95*width, 1.18*width)
			} else {
				p = main.point(side*1.07*width, 1.06*width)
			}
			huts = append(huts, Cottage{
				Pos:   geom.Vec3{X: p.X, Z: p.Z},
				Right: geom.Vec2{X: -axis.Z * side, Z: axis.X * side},
				Width: width, Depth: width * 0.59, Seed: st.Seed + uint64(j)*137,
			})
			side = -side
		}
		remaining, slope := budget, float32(0)
		for i := range huts {
			h := &huts[i]
			remaining -= h.Width * h.Depth
			if remaining < 0 || !PointInPoly(h.Pos.X, h.Pos.Z, st.Poly) || h.frontSpace(st.Poly, 0.16) < 1 {
				remaining = -1
				break
			}
			h.Pos.Y = field.HeightAt(h.Pos.X, h.Pos.Z)
			slope = max(slope, foundationSlope(field, *h))
		}
		if remaining >= 0 && slope < bestSlope {
			best, bestSlope = huts, slope
		}
	}
	return best
}

func foundationSlope(field Field, h Cottage) float32 {
	var slope float32
	for _, dx := range [...]float32{-0.4, 0.4} {
		for _, dz := range [...]float32{-0.4, 0.4} {
			q := h.point(dx*h.Width, dz*h.Depth)
			slope = max(slope, abs32(field.HeightAt(q.X, q.Z)-h.Pos.Y))
		}
	}
	return slope
}

// How far from a cottage's centre a road still pulls its door around.
// Beyond this range the cottage keeps the normal layoutYard orientation.
const roadFacingRange = float32(15.0)

var hutAxes = [...]geom.Vec2{
	{X: 1}, {Z: 1}, {X: -1}, {Z: -1},
	{X: 0.70710678, Z: 0.70710678},
	{X: 0.70710678, Z: -0.70710678},
	{X: -0.70710678, Z: 0.70710678},
	{X: -0.70710678, Z: -0.70710678},
}

func nearestRoadDirection(existing []Structure, from geom.Vec3) (geom.Vec2, bool) {
	var best geom.Vec2
	bestDist := float32(math.MaxFloat32)
	found := false
	for i := range existing {
		st := &existing[i]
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
				best = geom.Vec2{X: dx, Z: dz}
				found = true
			}
		}
	}
	if !found {
		return geom.Vec2{}, false
	}
	dist := float32(math.Sqrt(float64(bestDist)))
	if dist < 1e-4 || dist > roadFacingRange {
		return geom.Vec2{}, false
	}
	return geom.Vec2{X: best.X / dist, Z: best.Z / dist}, true
}

// OrientCottageToRoads is called once while a new cottage is created. It
// considers roads that already exist at that moment and turns the new cottage's
// doors toward the nearest road side when a valid orientation fits inside the
// unchanged yard rectangle. Once appended, a built cottage is never rotated by
// later road work; that keeps built doors stable and leaves future gameplay
// rules (for example requiring a road before building) to placement logic.
func OrientCottageToRoads(st *Structure, existing []Structure) bool {
	if st == nil || st.Kind != StructureCottage || len(st.Huts) == 0 || len(st.Poly) < 3 {
		return false
	}
	changed := false
	for hi := range st.Huts {
		h := &st.Huts[hi]
		dir, ok := nearestRoadDirection(existing, h.Pos)
		if !ok {
			continue
		}
		margin := min(float32(0.30), h.Width*0.095)
		frontDot := func(right geom.Vec2) float32 {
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
