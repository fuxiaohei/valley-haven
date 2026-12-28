package mapgen

import (
	"math"
	"sort"

	"valleyhaven/internal/build"
)

// Yard ground painting (0.1.7 step 3). A yard reads as a lived-in place
// without relying on its fence: low-contrast worn ground inside the polygon,
// an irregular soil collar at each wall base, a trampled patch in front of
// every door and (for the main cottage) a short, pale worn path from the door
// to the inside of the shared gate. Every mark stays inside the yard polygon;
// nothing outside the fence changes.
//
// The same yard plans drive yard weed zoning (step 1 choice C), so ground,
// path and surviving tufts agree on the door, wall footprints and gate.

type yardHutGeom struct {
	h        build.Cottage
	scale    float32
	front    Vec2
	wallCX   float32
	wallHX   float32
	wallHZ   float32
	doorFace Vec2
}

type yardPlan struct {
	st       *build.Structure
	gate     build.YardGateInfo
	path     []Vec2
	pathOK   bool
	pathMinX float32
	pathMaxX float32
	pathMinZ float32
	pathMaxZ float32
	huts     []yardHutGeom
}

type yardField struct {
	plan     *yardPlan
	px0, px1 int
	pz0, pz1 int
}

const (
	yardSeedTint = uint64(0x1701)
	yardSeedRing = uint64(0x1702)
	yardSeedPath = uint64(0x1703)
)

func newYardHutGeom(h build.Cottage) yardHutGeom {
	scale := h.Width / 4
	front := Vec2{X: -h.Right.Z, Z: h.Right.X}
	// Matches the cottage mesh's frame offset and wall half extents.
	wallCX := float32(-0.12) * scale
	wallHX := float32(1.35) * scale
	wallHZ := float32(0.80) * h.Depth / 2.36
	doorX := wallCX - h.DoorSpread()*scale
	wise := Vec2{X: h.Right.X, Z: h.Right.Z}
	doorFace := Vec2{
		X: h.Pos.X + wise.X*doorX + front.X*wallHZ,
		Z: h.Pos.Z + wise.Z*doorX + front.Z*wallHZ,
	}
	return yardHutGeom{
		h: h, scale: scale, front: front, wallCX: wallCX,
		wallHX: wallHX, wallHZ: wallHZ, doorFace: doorFace,
	}
}

func (g yardHutGeom) local(x, z float32) (float32, float32) {
	dx, dz := x-g.h.Pos.X, z-g.h.Pos.Z
	return dx*g.h.Right.X + dz*g.h.Right.Z, dx*g.front.X + dz*g.front.Z
}

// wallSDF is the signed distance to the cottage wall rectangle in world units.
func (g yardHutGeom) wallSDF(x, z float32) float32 {
	lx, lz := g.local(x, z)
	qx := float32(math.Abs(float64(lx-g.wallCX))) - g.wallHX
	qz := float32(math.Abs(float64(lz))) - g.wallHZ
	ox, oz := max(qx, 0), max(qz, 0)
	return float32(math.Sqrt(float64(ox*ox+oz*oz))) + min(max(qx, qz), 0)
}

func yardPathDistanceCapped(x, z float32, pts []Vec2, cap float32) float32 {
	best2 := cap * cap
	for i := 0; i+1 < len(pts); i++ {
		ax, az := pts[i].X, pts[i].Z
		bx, bz := pts[i+1].X, pts[i+1].Z
		dx, dz := bx-ax, bz-az
		l2 := dx*dx + dz*dz
		t := float32(0)
		if l2 > 1e-9 {
			t = clamp01(((x-ax)*dx + (z-az)*dz) / l2)
		}
		qx, qz := ax+dx*t, az+dz*t
		ex, ez := x-qx, z-qz
		d2 := ex*ex + ez*ez
		if d2 < best2 {
			best2 = d2
		}
	}
	if best2 >= cap*cap {
		return cap
	}
	return float32(math.Sqrt(float64(best2)))
}

// yardPathDistance is kept as the uncapped helper for weed zoning/tests.
func yardPathDistance(x, z float32, pts []Vec2) float32 {
	return yardPathDistanceCapped(x, z, pts, 1e9)
}

// buildYardPath traces a short curved path from the main door to just inside
// the shared gate. Every sample must stay inside the yard polygon and outside
// all hut walls; otherwise no path is drawn and the yard falls back to the
// door trample patch only.
func buildYardPath(st *build.Structure, gate build.YardGateInfo, huts []yardHutGeom) ([]Vec2, bool) {
	if !gate.Valid || len(huts) == 0 || len(st.Poly) < 3 {
		return nil, false
	}
	main := huts[0]
	start := Vec2{
		X: main.doorFace.X + main.front.X*0.18,
		Z: main.doorFace.Z + main.front.Z*0.18,
	}
	// Use the shared gate's inward normal so the endpoint sits inside the
	// polygon along the gate's actual opening, not along a chord to the yard
	// centroid (which persistent review R1 found could leave the polygon in
	// multi-hut shared yards).
	inward := Vec2{X: gate.Inward.X, Z: gate.Inward.Z}
	if il := float32(math.Hypot(float64(inward.X), float64(inward.Z))); il > 1e-4 {
		inward = Vec2{X: inward.X / il, Z: inward.Z / il}
	} else {
		toYard := Vec2{X: st.Pos.X - gate.Center.X, Z: st.Pos.Z - gate.Center.Z}
		l := float32(math.Hypot(float64(toYard.X), float64(toYard.Z)))
		if l < 1e-4 {
			return nil, false
		}
		inward = Vec2{X: toYard.X / l, Z: toYard.Z / l}
	}
	end := Vec2{
		X: gate.Center.X + inward.X*0.58,
		Z: gate.Center.Z + inward.Z*0.58,
	}
	mid := Vec2{X: (start.X + end.X) * 0.5, Z: (start.Z + end.Z) * 0.5}
	dx, dz := end.X-start.X, end.Z-start.Z
	perp := Vec2{X: -dz, Z: dx}
	pl := float32(math.Hypot(float64(perp.X), float64(perp.Z)))
	if pl > 1e-4 {
		// A gentle bend keeps the trail from reading as a ruler line while
		// staying short enough to remain a yard path.
		mid.X += perp.X / pl * 0.22
		mid.Z += perp.Z / pl * 0.22
	}
	pts := make([]Vec2, 0, 25)
	for i := 0; i <= 24; i++ {
		t := float32(i) / 24
		a := Vec2{X: start.X + (mid.X-start.X)*t, Z: start.Z + (mid.Z-start.Z)*t}
		b := Vec2{X: mid.X + (end.X-mid.X)*t, Z: mid.Z + (end.Z-mid.Z)*t}
		p := Vec2{X: a.X + (b.X-a.X)*t, Z: a.Z + (b.Z-a.Z)*t}
		if !build.PointInPoly(p.X, p.Z, st.Poly) {
			return nil, false
		}
		for _, h := range huts {
			if h.wallSDF(p.X, p.Z) < -0.02 {
				return nil, false
			}
		}
		pts = append(pts, p)
	}
	return pts, true
}

// YardGatePath returns the shared short worn path from the main door to just
// inside the yard gate. Tests and proposal overlays call the same rule used by
// the painter so the accepted proposal and the final yard cannot diverge.
func YardGatePath(st *build.Structure, gate build.YardGateInfo) ([]Vec2, bool) {
	if st == nil || st.Kind != build.StructureCottage || len(st.Poly) < 3 || len(st.Huts) == 0 {
		return nil, false
	}
	huts := make([]yardHutGeom, 0, len(st.Huts))
	for _, h := range st.Huts {
		huts = append(huts, newYardHutGeom(h))
	}
	return buildYardPath(st, gate, huts)
}

func newYardPlan(st *build.Structure) *yardPlan {
	if st == nil || st.Kind != build.StructureCottage || len(st.Poly) < 3 || len(st.Huts) == 0 {
		return nil
	}
	plan := &yardPlan{st: st, gate: build.YardGate(st)}
	for _, h := range st.Huts {
		plan.huts = append(plan.huts, newYardHutGeom(h))
	}
	plan.path, plan.pathOK = buildYardPath(st, plan.gate, plan.huts)
	if plan.pathOK {
		plan.pathMinX, plan.pathMinZ = plan.path[0].X, plan.path[0].Z
		plan.pathMaxX, plan.pathMaxZ = plan.pathMinX, plan.pathMinZ
		for _, q := range plan.path[1:] {
			if q.X < plan.pathMinX {
				plan.pathMinX = q.X
			}
			if q.X > plan.pathMaxX {
				plan.pathMaxX = q.X
			}
			if q.Z < plan.pathMinZ {
				plan.pathMinZ = q.Z
			}
			if q.Z > plan.pathMaxZ {
				plan.pathMaxZ = q.Z
			}
		}
		plan.pathMinX -= 0.85
		plan.pathMaxX += 0.85
		plan.pathMinZ -= 0.85
		plan.pathMaxZ += 0.85
	}
	return plan
}

// yardFields collects player-built cottage yards with pixel bounding boxes.
func yardFields(m *Map, size int) []yardField {
	l := m.layout()
	fields := make([]yardField, 0, len(m.Structures))
	for si := range m.Structures {
		st := &m.Structures[si]
		plan := newYardPlan(st)
		if plan == nil {
			continue
		}
		minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
		yf := yardField{plan: plan}
		yf.px0 = int(math.Floor(float64((minX+l.Half)/l.Span()*float32(size)))) - 1
		yf.px1 = int(math.Ceil(float64((maxX+l.Half)/l.Span()*float32(size)))) + 1
		yf.pz0 = int(math.Floor(float64((minZ+l.Half)/l.Span()*float32(size)))) - 1
		yf.pz1 = int(math.Ceil(float64((maxZ+l.Half)/l.Span()*float32(size)))) + 1
		if yf.px0 < 0 {
			yf.px0 = 0
		}
		if yf.pz0 < 0 {
			yf.pz0 = 0
		}
		if yf.px1 >= size {
			yf.px1 = size - 1
		}
		if yf.pz1 >= size {
			yf.pz1 = size - 1
		}
		fields = append(fields, yf)
	}
	return fields
}

// yardTileMask rasterizes the yard polygon over the tile-clipped bounding
// rectangle and builds a capped distance-to-edge field with a two-pass
// chamfer transform. The old per-pixel point-in-polygon + per-edge distance
// loop was the main cost of repainting a cottage tile during incremental
// placement; scanline fill + distance transform is O(pixels) instead of
// O(pixels * polygon edges) and keeps single placement inside the 0.1.7
// performance budget. Distances are capped at 1.2 m (enough for the yard
// tint and path edge fades).
func yardTileMask(poly []Vec2, size, px0, py0, px1, py1 int, l Layout) (inside []bool, dist []float32, w, h int) {
	w = px1 - px0 + 1
	h = py1 - py0 + 1
	if w <= 0 || h <= 0 {
		return nil, nil, 0, 0
	}
	inside = make([]bool, w*h)
	xs := make([]float32, 0, len(poly))
	for py := py0; py <= py1; py++ {
		z := ((float32(py)+0.5)/float32(size)*2 - 1) * l.Half
		xs = xs[:0]
		j := len(poly) - 1
		for i := 0; i < len(poly); i++ {
			az, az2 := poly[j].Z, poly[i].Z
			ax, bx := poly[j].X, poly[i].X
			if (az > z) != (az2 > z) {
				xs = append(xs, ax+(z-az)*(bx-ax)/(az2-az))
			}
			j = i
		}
		if len(xs) < 2 {
			continue
		}
		sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
		for k := 0; k+1 < len(xs); k += 2 {
			a, b := xs[k], xs[k+1]
			if b <= a {
				continue
			}
			ia := int(math.Ceil((float64(a+l.Half)/float64(l.Span()))*float64(size) - 0.5))
			ib := int(math.Floor((float64(b+l.Half)/float64(l.Span()))*float64(size) - 0.5))
			if ia < px0 {
				ia = px0
			}
			if ib > px1 {
				ib = px1
			}
			if ia > ib {
				continue
			}
			row := (py - py0) * w
			for px := ia; px <= ib; px++ {
				inside[row+px-px0] = true
			}
		}
	}
	const capM = float32(1.2)
	dist = make([]float32, w*h)
	for i, in := range inside {
		if in {
			dist[i] = capM
		}
	}
	pxM := l.Span() / float32(size)
	diagStep := pxM * 1.41421356
	relax := func(idx int, nIdx int, step float32) {
		if !inside[idx] {
			return
		}
		d := dist[nIdx] + step
		if d < dist[idx] {
			if d > capM {
				d = capM
			}
			dist[idx] = d
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if !inside[idx] {
				continue
			}
			if x > 0 {
				relax(idx, idx-1, pxM)
				if y > 0 {
					relax(idx, idx-w-1, diagStep)
				}
				if y+1 < h {
					relax(idx, idx+w-1, diagStep)
				}
			}
			if y > 0 {
				relax(idx, idx-w, pxM)
			}
			if y+1 < h && x+1 < w {
				relax(idx, idx+w+1, diagStep)
			}
		}
	}
	for y := h - 1; y >= 0; y-- {
		for x := w - 1; x >= 0; x-- {
			idx := y*w + x
			if !inside[idx] {
				continue
			}
			if x+1 < w {
				relax(idx, idx+1, pxM)
				if y > 0 {
					relax(idx, idx-w+1, diagStep)
				}
				if y+1 < h {
					relax(idx, idx+w+1, diagStep)
				}
			}
			if y < h-1 {
				relax(idx, idx+w, pxM)
			}
			if y > 0 && x > 0 {
				relax(idx, idx-w-1, diagStep)
			}
		}
	}
	return inside, dist, w, h
}

// paintYardTile overlays all yard ground inside the tile rectangle. It is
// called in the shared full-generation / incremental order before farm
// painting, remaining tuft shadows and roads.
func paintYardTile(albedo []byte, size int, m *Map, fields []yardField, px0, py0, px1, py1 int) {
	paintYardTileRegion(albedo, size, m, fields, px0, py0, px1, py1, px0, py0, px1, py1)
}

// paintYardTileRegion computes the same per-tile yard masks as the full tile
// painter and writes only the half-open clip rectangle [clipX0,clipX1) ×
// [clipY0,clipY1). Expanding the mask region by the 1.2m distance cap keeps
// the clipped pixels byte-identical to a full-tile repaint; Phase 6 uses this
// for small placement dirty rects.
func paintYardTileRegion(albedo []byte, size int, m *Map, fields []yardField, tilePx0, tilePy0, tilePx1, tilePy1, clipPx0, clipPy0, clipPx1, clipPy1 int) {
	l := m.layout()
	yard := m.PaintPalette().Yard
	pxM := l.Span() / float32(size)
	maskMargin := int(math.Ceil(float64(1.2/pxM))) + 2
	for fi := range fields {
		yf := &fields[fi]
		if yf.px0 >= tilePx1 || yf.px1 < tilePx0 || yf.pz0 >= tilePy1 || yf.pz1 < tilePy0 {
			continue
		}
		plan := yf.plan
		st := plan.st
		// Full-tile field clip, matching the original paintYardTile bounds.
		fpx0 := max(yf.px0, tilePx0)
		fpx1 := min(yf.px1, tilePx1-1)
		fpz0 := max(yf.pz0, tilePy0)
		fpz1 := min(yf.pz1, tilePy1-1)
		if fpx0 > fpx1 || fpz0 > fpz1 {
			continue
		}
		// Clip to the region actually being repainted.
		cpx0 := max(fpx0, clipPx0)
		cpx1 := min(fpx1, clipPx1-1)
		cpz0 := max(fpz0, clipPy0)
		cpz1 := min(fpz1, clipPy1-1)
		if cpx0 > cpx1 || cpz0 > cpz1 {
			continue
		}
		// Expand the mask area by the distance cap so relaxation boundaries
		// cannot change inside the clip, but never beyond the original tile
		// field bounds (whose clipped edges define the full-tile result).
		ex0 := max(fpx0, cpx0-maskMargin)
		ex1 := min(fpx1, cpx1+maskMargin)
		ez0 := max(fpz0, cpz0-maskMargin)
		ez1 := min(fpz1, cpz1+maskMargin)
		maskInside, maskDist, maskW, _ := yardTileMask(st.Poly, size, ex0, ez0, ex1, ez1, l)
		if maskW == 0 {
			continue
		}
		for py := cpz0; py <= cpz1; py++ {
			z := ((float32(py)+0.5)/float32(size)*2 - 1) * l.Half
			row := (py - ez0) * maskW
			for px := cpx0; px <= cpx1; px++ {
				maskIdx := row + px - ex0
				if !maskInside[maskIdx] {
					continue
				}
				x := ((float32(px)+0.5)/float32(size)*2 - 1) * l.Half
				edgeDist := maskDist[maskIdx]
				i := (py*size + px) * 4
				old := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
				col := old
				alpha := float32(albedo[i+3]) / 255
				nWide := valueNoise(x*0.27+3.1, z*0.27+7.4, yardSeedTint)
				nMid := valueNoise(x*1.10+1.3, z*1.10+4.2, yardSeedRing)
				nFine := valueNoise(x*4.7+6.2, z*4.7+9.8, yardSeedPath)

				// Low-contrast worn yard ground with an irregular inner edge.
				yardMask := smoothstep(0.03, 0.85, edgeDist+0.26*(nMid-0.5))
				yardTint := mapRGB(yard.Tint)
				col = mixRGB(col, yardTint, 0.40*yardMask*(0.80+0.22*nWide))
				alpha *= 1 - 0.10*yardMask

				// Irregular soil ring around each wall base and a trampled
				// patch in front of every door.
				for _, hg := range plan.huts {
					sd := hg.wallSDF(x, z)
					if sd <= 0.62 {
						ring := 1 - smoothstep(0.02, 0.46+0.15*nMid, max(sd, 0))
						ring *= 0.76 + 0.24*nFine
						if ring > 0.001 {
							col = mixRGB(col, mapRGB(yard.Ring), 0.76*ring)
							alpha *= 1 - 0.78*ring
						}
					}
					lx, lz := hg.local(x, z)
					dx := abs32(lx-hg.wallCX) - hg.h.DoorSpread()*hg.scale
					dz := lz - (hg.wallHZ + 0.42)
					dn := float32(math.Hypot(float64(dx/(0.62+0.10*nMid)), float64(dz/0.62)))
					trample := 1 - smoothstep(0.55, 1.12+0.10*nFine, dn)
					if trample > 0.001 {
						trample *= 0.80 + 0.20*nMid
						col = mixRGB(col, mapRGB(yard.Trample), 0.80*trample)
						alpha *= 1 - 0.86*trample
					}
				}

				// Approved choice C: short worn path from the main door to
				// the inside of the gate. It never crosses the fence.
				if plan.pathOK && x >= plan.pathMinX && x <= plan.pathMaxX && z >= plan.pathMinZ && z <= plan.pathMaxZ {
					dist := yardPathDistanceCapped(x, z, plan.path, 0.80)
					width := float32(0.42)
					pw := 1 - smoothstep(width*0.45, width+0.16*nFine, dist+0.08*(nMid-0.5))
					if pw > 0.001 {
						pw *= 0.78 + 0.22*nWide
						// Leave a little grass near the fence edge so the path
						// stops short of a hard connection.
						pw *= 0.35 + 0.65*smoothstep(0.15, 0.55, edgeDist)
						col = mixRGB(col, mapRGB(yard.Path), 0.90*pw)
						alpha *= 1 - 0.88*pw
					}
				}

				albedo[i] = colorByte(col.r)
				albedo[i+1] = colorByte(col.g)
				albedo[i+2] = colorByte(col.b)
				albedo[i+3] = colorByte(alpha)
			}
		}
	}
}
