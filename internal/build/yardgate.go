package build

import (
	"math"
	"sort"

	"valleyhaven/internal/geom"
)

// YardGateWidth is the clear opening width between the two gate posts. The
// opening is resolved along the yard boundary in world space so LOD0 and LOD1
// fences, ground painting and contact/shadows all agree on the same gate.
const YardGateWidth = float32(1.10)

// YardGateInfo is the shared world-space yard gate opening. EndA and EndB lie
// on the yard boundary polygon; Center is the midpoint of the opening and
// Inward points into the yard from the opening.
type YardGateInfo struct {
	Valid      bool
	Center     geom.Vec2
	EndA       geom.Vec2
	EndB       geom.Vec2
	Inward     geom.Vec2
	Width      float32
	ArcCenter  float32
	ArcA, ArcB float32
	Perimeter  float32
}

type boundaryArc struct {
	poly  []geom.Vec2
	dist  []float32
	total float32
}

func newBoundaryArc(poly []geom.Vec2) *boundaryArc {
	if len(poly) < 3 {
		return nil
	}
	dist := make([]float32, len(poly)+1)
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		dist[i+1] = dist[i] + float32(math.Hypot(float64(b.X-a.X), float64(b.Z-a.Z)))
	}
	if dist[len(poly)] < 0.5 {
		return nil
	}
	return &boundaryArc{poly: poly, dist: dist, total: dist[len(poly)]}
}

func wrapArc(s, total float32) float32 {
	if total <= 0 {
		return 0
	}
	s = float32(math.Mod(float64(s), float64(total)))
	if s < 0 {
		s += total
	}
	return s
}

// sample returns the boundary point and unit tangent at arc length s.
func (b *boundaryArc) sample(s float32) (pos, tangent geom.Vec2) {
	s = wrapArc(s, b.total)
	edge := sort.Search(len(b.poly), func(i int) bool { return b.dist[i+1] >= s })
	if edge >= len(b.poly) {
		edge = len(b.poly) - 1
	}
	a := b.poly[edge]
	c := b.poly[(edge+1)%len(b.poly)]
	l := b.dist[edge+1] - b.dist[edge]
	t := float32(0)
	if l > 1e-6 {
		t = clamp01((s - b.dist[edge]) / l)
	}
	dx, dz := c.X-a.X, c.Z-a.Z
	pos = geom.Vec2{X: a.X + dx*t, Z: a.Z + dz*t}
	if l > 1e-6 {
		tangent = geom.Vec2{X: dx / l, Z: dz / l}
	}
	return pos, tangent
}

// project returns the arc length and distance of the nearest boundary point.
func (b *boundaryArc) project(p geom.Vec2) (float32, float32) {
	best := float32(math.MaxFloat32)
	bestS := float32(0)
	for i, a := range b.poly {
		c := b.poly[(i+1)%len(b.poly)]
		dx, dz := c.X-a.X, c.Z-a.Z
		l2 := dx*dx + dz*dz
		t := float32(0)
		if l2 > 1e-9 {
			t = clamp01(((p.X-a.X)*dx + (p.Z-a.Z)*dz) / l2)
		}
		qx, qz := a.X+dx*t, a.Z+dz*t
		d := float32(math.Hypot(float64(p.X-qx), float64(p.Z-qz)))
		if d < best {
			best = d
			bestS = b.dist[i] + t*(b.dist[i+1]-b.dist[i])
		}
	}
	return bestS, best
}

func gateSegmentValid(poly []geom.Vec2, a, c geom.Vec2, width float32) bool {
	chord := float32(math.Hypot(float64(c.X-a.X), float64(c.Z-a.Z)))
	if chord < width*0.66 || chord > width*1.25 {
		return false
	}
	for i := 1; i < 5; i++ {
		t := float32(i) / 5
		x := a.X + (c.X-a.X)*t
		z := a.Z + (c.Z-a.Z)*t
		if PointInPoly(x, z, poly) {
			continue
		}
		if PolygonEdgeDistance(x, z, poly) > 0.08 {
			return false
		}
	}
	return true
}

func gateCandidate(st *Structure, h Cottage, arc *boundaryArc, s float32) (YardGateInfo, bool) {
	if arc.total < YardGateWidth+0.45 {
		return YardGateInfo{}, false
	}
	sC := wrapArc(s, arc.total)
	sA := wrapArc(sC-YardGateWidth/2, arc.total)
	sB := wrapArc(sC+YardGateWidth/2, arc.total)
	center, tangent := arc.sample(sC)
	a, _ := arc.sample(sA)
	b, _ := arc.sample(sB)
	if !gateSegmentValid(st.Poly, a, b, YardGateWidth) {
		return YardGateInfo{}, false
	}
	mid := geom.Vec2{X: (a.X + b.X) * 0.5, Z: (a.Z + b.Z) * 0.5}
	inward := geom.Vec2{X: -tangent.Z, Z: tangent.X}
	if inward.X == 0 && inward.Z == 0 {
		inward = geom.Vec2{X: st.Pos.X - mid.X, Z: st.Pos.Z - mid.Z}
	}
	if !PointInPoly(mid.X+inward.X*0.18, mid.Z+inward.Z*0.18, st.Poly) {
		inward = geom.Vec2{X: -inward.X, Z: -inward.Z}
	}
	if !PointInPoly(mid.X+inward.X*0.18, mid.Z+inward.Z*0.18, st.Poly) {
		// Very narrow rim: fall back to the direction toward the yard centre.
		dx, dz := st.Pos.X-mid.X, st.Pos.Z-mid.Z
		l := float32(math.Hypot(float64(dx), float64(dz)))
		if l < 1e-4 {
			return YardGateInfo{}, false
		}
		inward = geom.Vec2{X: dx / l, Z: dz / l}
	}
	width := float32(math.Hypot(float64(b.X-a.X), float64(b.Z-a.Z)))
	_ = center
	return YardGateInfo{
		Valid:     true,
		Center:    mid,
		EndA:      a,
		EndB:      b,
		Inward:    inward,
		Width:     width,
		ArcCenter: sC,
		ArcA:      sA,
		ArcB:      sB,
		Perimeter: arc.total,
	}, true
}

// YardGate resolves the shared gate opening for a resolved cottage yard. It
// uses the main cottage front and door axis, independent of fence post spacing
// or render LOD. When the preferred front segment is unavailable it falls back
// to the valid outer segment nearest the main door; if none exists it returns
// Valid=false so the fence stays closed.
func YardGate(st *Structure) YardGateInfo {
	if st == nil || st.Kind != StructureCottage || len(st.Poly) < 3 || len(st.Huts) == 0 {
		return YardGateInfo{}
	}
	arc := newBoundaryArc(st.Poly)
	if arc == nil {
		return YardGateInfo{}
	}
	h := st.Huts[0]
	front := geom.Vec2{X: -h.Right.Z, Z: h.Right.X}
	// Match the cottage wall frame offset used by the building meshes: the
	// door axis sits slightly toward the leanto side of the ridge.
	doorSideOffset := (-0.12 - h.DoorSpread()) * h.Width / 4
	steps := max(16, int(math.Ceil(float64(arc.total)/0.08)))
	if steps > 2400 {
		steps = 2400
	}
	bestScore := float32(math.MaxFloat32)
	bestS := float32(0)
	foundFront := false
	for i := 0; i < steps; i++ {
		s := arc.total * float32(i) / float32(steps)
		pos, _ := arc.sample(s)
		dx, dz := pos.X-h.Pos.X, pos.Z-h.Pos.Z
		side := dx*h.Right.X + dz*h.Right.Z - doorSideOffset
		frontDist := dx*front.X + dz*front.Z
		if frontDist <= h.Depth*0.5 {
			continue
		}
		score := frontDist + 4*abs32(side)
		if !foundFront || score < bestScore {
			bestS, bestScore, foundFront = s, score, true
		}
	}
	if foundFront {
		if cand, ok := gateCandidate(st, h, arc, bestS); ok {
			return cand
		}
		// Rare curved/concave case: the highest-scoring sample has no valid
		// chord, so keep scanning for the next valid candidate.
		var best YardGateInfo
		bestScore = float32(math.MaxFloat32)
		for i := 0; i < steps; i++ {
			s := arc.total * float32(i) / float32(steps)
			pos, _ := arc.sample(s)
			dx, dz := pos.X-h.Pos.X, pos.Z-h.Pos.Z
			side := dx*h.Right.X + dz*h.Right.Z - doorSideOffset
			frontDist := dx*front.X + dz*front.Z
			if frontDist <= h.Depth*0.5 {
				continue
			}
			cand, ok := gateCandidate(st, h, arc, s)
			if !ok {
				continue
			}
			score := frontDist + 4*abs32(side)
			if score < bestScore {
				best, bestScore = cand, score
			}
		}
		if best.Valid {
			return best
		}
	}
	// Fallback: nearest valid outer segment to the main door, never the back.
	var best YardGateInfo
	doorRef := geom.Vec2{
		X: h.Pos.X + front.X*(h.Depth*0.5),
		Z: h.Pos.Z + front.Z*(h.Depth*0.5),
	}
	bestDist := float32(math.MaxFloat32)
	for i := 0; i < steps; i++ {
		s := arc.total * float32(i) / float32(steps)
		pos, _ := arc.sample(s)
		dx, dz := pos.X-h.Pos.X, pos.Z-h.Pos.Z
		if dx*front.X+dz*front.Z <= 0 {
			continue
		}
		cand, ok := gateCandidate(st, h, arc, s)
		if !ok {
			continue
		}
		dist := float32(math.Hypot(float64(cand.Center.X-doorRef.X), float64(cand.Center.Z-doorRef.Z)))
		if dist < bestDist {
			best, bestDist = cand, dist
		}
	}
	return best
}
