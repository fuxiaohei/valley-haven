package build

import (
	"math"

	"valleyhaven/internal/geom"
)

// cellBoundaryLoops traces the outer (and hole) boundary loops of a cell set as
// ordered grid vertex coordinates. The largest-area loop is the outer rim.
func cellBoundaryLoops(cells []GridCell) [][][2]int {
	if len(cells) == 0 {
		return nil
	}
	outgoing := make(map[[2]int][][2]int, len(cells)*2)
	add := func(x, z, dx, dz int) {
		from := [2]int{x, z}
		outgoing[from] = append(outgoing[from], [2]int{x + dx, z + dz})
	}
	set := make(map[GridCell]struct{}, len(cells))
	for _, c := range cells {
		set[c] = struct{}{}
	}
	sorted := NormalizeCells(cells)
	for _, c := range sorted {
		if _, ok := set[GridCell{X: c.X, Z: c.Z - 1}]; !ok {
			add(c.X, c.Z, 1, 0)
		}
		if _, ok := set[GridCell{X: c.X + 1, Z: c.Z}]; !ok {
			add(c.X+1, c.Z, 0, 1)
		}
		if _, ok := set[GridCell{X: c.X, Z: c.Z + 1}]; !ok {
			add(c.X+1, c.Z+1, -1, 0)
		}
		if _, ok := set[GridCell{X: c.X - 1, Z: c.Z}]; !ok {
			add(c.X, c.Z+1, 0, -1)
		}
	}
	var loops [][][2]int
	for len(outgoing) > 0 {
		// Start from the lexicographically smallest remaining vertex so the
		// returned polygon start/orientation is deterministic across runs.
		var start [2]int
		first := true
		for v := range outgoing {
			if first || v[0] < start[0] || (v[0] == start[0] && v[1] < start[1]) {
				start, first = v, false
			}
		}
		loop := [][2]int{start}
		cur := start
		for {
			outs := outgoing[cur]
			if len(outs) == 0 {
				break
			}
			next := outs[0]
			if len(outs) == 1 {
				delete(outgoing, cur)
			} else {
				outgoing[cur] = outs[1:]
			}
			if next == start {
				break
			}
			loop = append(loop, next)
			cur = next
		}
		if len(loop) >= 3 {
			loops = append(loops, loop)
		}
	}
	return loops
}

func polygonSignedAreaAbs(loop [][2]int) float64 {
	var sum float64
	for i := range loop {
		j := (i + 1) % len(loop)
		sum += float64(loop[i][0]*loop[j][1] - loop[j][0]*loop[i][1])
	}
	if sum < 0 {
		sum = -sum
	}
	return sum
}

// StructurePolygonForCells turns a painted cell mask into a boundary polygon.
// With opts.Smooth it relaxes the staircase, bends long runs, then samples
// a closed spline and simplifies it. Without Smooth it returns the exact
// 90-degree union outline.
func StructurePolygonForCells(cells []GridCell, opts BoundaryOptions) []geom.Vec2 {
	loops := cellBoundaryLoops(cells)
	if len(loops) == 0 {
		return nil
	}
	best := loops[0]
	bestArea := polygonSignedAreaAbs(best)
	for _, l := range loops[1:] {
		if a := polygonSignedAreaAbs(l); a > bestArea {
			best, bestArea = l, a
		}
	}
	raw := make([]geom.Vec2, len(best))
	for i, v := range best {
		raw[i] = geom.Vec2{
			X: float32(v[0]) * BuildingModule,
			Z: float32(v[1]) * BuildingModule,
		}
	}
	if !opts.Smooth {
		return raw
	}
	opts = opts.normalized()
	pts := raw
	if opts.Organic {
		pts = organicRim(raw)
	}
	for i := 0; i < opts.CornerCuts; i++ {
		pts = chaikinClosed(pts)
	}
	out := rdpClosed(pts, opts.Simplify)
	if len(out) < 4 {
		return pts
	}
	return out
}

// FarmPolygonForCells is the default smooth farm boundary convenience wrapper.
func FarmPolygonForCells(cells []GridCell) []geom.Vec2 {
	return StructurePolygonForCells(cells, StructureFarm.DefaultBoundary())
}

func lerpVec2(a, b geom.Vec2, t float32) geom.Vec2 {
	return geom.Vec2{X: a.X + (b.X-a.X)*t, Z: a.Z + (b.Z-a.Z)*t}
}

func chaikinClosed(pts []geom.Vec2) []geom.Vec2 {
	n := len(pts)
	if n < 3 {
		return pts
	}
	out := make([]geom.Vec2, 0, n*2)
	for i := 0; i < n; i++ {
		a, b := pts[i], pts[(i+1)%n]
		out = append(out, lerpVec2(a, b, 0.25), lerpVec2(a, b, 0.75))
	}
	return out
}

// organicRim operates on uniformly spaced grid vertices, before subdivision.
// Relax stair steps into diagonals. Bow straight runs inward with a continuous
// world-space field: extending a stroke won't change the phase on old edges.
// The outer rim is wound with the selected cells on its left in XZ.
func organicRim(raw []geom.Vec2) []geom.Vec2 {
	n := len(raw)
	out := make([]geom.Vec2, n)
	for i, p := range raw {
		prev, next := raw[(i+n-1)%n], raw[(i+1)%n]
		mid := lerpVec2(prev, next, 0.5)
		if mid != p {
			out[i] = lerpVec2(p, mid, 0.36)
			continue
		}
		x, z := float64(p.X), float64(p.Z)
		bow := float32(0.21 + 0.18*math.Sin(0.77*x+0.54*z) + 0.09*math.Sin(0.38*x-0.93*z))
		// Taper at turns to keep the smallest brush footprint usable.
		if raw[(i+n-2)%n] != lerpVec2(p, prev, 2) || raw[(i+2)%n] != lerpVec2(p, next, 2) {
			bow *= 0.32
		}
		out[i] = geom.Vec2{X: p.X - (next.Z-p.Z)*bow/BuildingModule, Z: p.Z + (next.X-p.X)*bow/BuildingModule}
	}
	return out
}

// rdpClosed simplifies a closed polygon with Ramer-Douglas-Peucker.
func rdpClosed(pts []geom.Vec2, eps float32) []geom.Vec2 {
	n := len(pts)
	if n < 4 {
		return pts
	}
	chain := make([]geom.Vec2, 0, n+1)
	chain = append(chain, pts...)
	chain = append(chain, pts[0])
	keep := make([]bool, len(chain))
	keep[0], keep[len(chain)-1] = true, true
	var mark func(lo, hi int)
	mark = func(lo, hi int) {
		if hi <= lo+1 {
			return
		}
		ax, az := chain[lo].X, chain[lo].Z
		bx, bz := chain[hi].X, chain[hi].Z
		bestIdx := -1
		bestDist := eps
		for i := lo + 1; i < hi; i++ {
			d := pointSegmentDistance(chain[i].X, chain[i].Z, ax, az, bx, bz)
			if d > bestDist {
				bestDist, bestIdx = d, i
			}
		}
		if bestIdx >= 0 {
			keep[bestIdx] = true
			mark(lo, bestIdx)
			mark(bestIdx, hi)
		}
	}
	mark(0, len(chain)-1)
	out := make([]geom.Vec2, 0, n)
	for i := 0; i < n; i++ {
		if keep[i] {
			out = append(out, pts[i])
		}
	}
	return out
}

func pointSegmentDistance(px, pz, ax, az, bx, bz float32) float32 {
	vx := bx - ax
	vz := bz - az
	wx := px - ax
	wz := pz - az
	denom := vx*vx + vz*vz
	t := float32(0)
	if denom > 1e-8 {
		t = clamp01((wx*vx + wz*vz) / denom)
	}
	dx := px - (ax + vx*t)
	dz := pz - (az + vz*t)
	return float32(math.Sqrt(float64(dx*dx + dz*dz)))
}

// PointInPoly reports whether (x,z) lies inside the XZ polygon.
func PointInPoly(x, z float32, poly []geom.Vec2) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		xi, zi := poly[i].X, poly[i].Z
		xj, zj := poly[j].X, poly[j].Z
		if (zi > z) != (zj > z) && x < (xj-xi)*(z-zi)/(zj-zi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}

// PolygonEdgeDistance returns the distance from (x,z) to the nearest polygon
// edge, in world units.
func PolygonEdgeDistance(x, z float32, poly []geom.Vec2) float32 {
	best := float32(1e9)
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		d := pointSegmentDistance(x, z, poly[j].X, poly[j].Z, poly[i].X, poly[i].Z)
		if d < best {
			best = d
		}
		j = i
	}
	return best
}

// PolyBounds returns the axis-aligned XZ bounds of poly.
func PolyBounds(poly []geom.Vec2) (minX, minZ, maxX, maxZ float32) {
	minX, minZ = poly[0].X, poly[0].Z
	maxX, maxZ = minX, minZ
	for _, p := range poly[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Z < minZ {
			minZ = p.Z
		}
		if p.Z > maxZ {
			maxZ = p.Z
		}
	}
	return
}
