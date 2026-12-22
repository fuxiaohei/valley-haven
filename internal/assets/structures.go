package assets

import (
	"math"
	"sort"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// structureBuilder accumulates flat-shaded, vertex-colored world/local
// geometry for player-placed structures. Vertex alpha stays 0 so structures
// keep their baked colors and never inherit leaf highlights or wind.
type structureBuilder struct {
	m *PropMesh
}

func shadeLin(c math3d.Vec3, f float32) math3d.Vec3 {
	return math3d.Vec3{X: c.X * f, Y: c.Y * f, Z: c.Z * f}
}

func (b *structureBuilder) quadRaw(p0, p1, p2, p3 math3d.Vec3, n math3d.Vec3, c math3d.Vec3) {
	base := uint32(len(b.m.Vertices))
	n = n.Norm()
	col := math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0}
	for _, p := range [...]math3d.Vec3{p0, p1, p2, p3} {
		b.m.Vertices = append(b.m.Vertices, PropVertex{Pos: p, Normal: n, Color: col})
	}
	b.m.Indices = append(b.m.Indices, base, base+1, base+2, base, base+2, base+3)
}

func (b *structureBuilder) triRaw(p0, p1, p2, n math3d.Vec3, c math3d.Vec3) {
	base := uint32(len(b.m.Vertices))
	n = n.Norm()
	col := math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0}
	for _, p := range [...]math3d.Vec3{p0, p1, p2} {
		b.m.Vertices = append(b.m.Vertices, PropVertex{Pos: p, Normal: n, Color: col})
	}
	b.m.Indices = append(b.m.Indices, base, base+1, base+2)
}

func faceNormal(p0, p1, p2 math3d.Vec3) math3d.Vec3 {
	return p1.Sub(p0).Cross(p2.Sub(p0)).Norm()
}

// quadHint adds a quad whose normal is flipped to agree with hint.
func (b *structureBuilder) quadHint(p0, p1, p2, p3 math3d.Vec3, hint math3d.Vec3, c math3d.Vec3) {
	n := faceNormal(p0, p1, p2)
	if n.Dot(hint) < 0 {
		n = n.Neg()
	}
	b.quadRaw(p0, p1, p2, p3, n, c)
}

func (b *structureBuilder) triHint(p0, p1, p2, hint math3d.Vec3, c math3d.Vec3) {
	n := faceNormal(p0, p1, p2)
	if n.Dot(hint) < 0 {
		n = n.Neg()
	}
	b.triRaw(p0, p1, p2, n, c)
}

// box adds an axis-aligned box with a slight baked face shading difference so
// small forms read under flat ambient light.
func (b *structureBuilder) box(x0, y0, z0, x1, y1, z1 float32, c math3d.Vec3) {
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	if z1 < z0 {
		z0, z1 = z1, z0
	}
	top := shadeLin(c, 1.04)
	front := c
	back := shadeLin(c, 0.88)
	right := shadeLin(c, 0.96)
	left := shadeLin(c, 0.91)
	bottom := shadeLin(c, 0.72)
	b.quadRaw(math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3Up(), top)
	b.quadRaw(math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3{Z: 1}, front)
	b.quadRaw(math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{Z: -1}, back)
	b.quadRaw(math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: 1}, right)
	b.quadRaw(math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: -1}, left)
	b.quadRaw(math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: 0, Y: -1, Z: 0}, bottom)
}

// beam adds an oriented rectangular beam between a and b, with width across
// the horizontal perpendicular and height along the local up-ish direction.
func (b *structureBuilder) beam(a, bEnd math3d.Vec3, width, height float32, c math3d.Vec3) {
	axis := bEnd.Sub(a)
	if axis.Dot(axis) < 1e-8 {
		return
	}
	f := axis.Norm()
	up := math3d.Vec3Up()
	side := up.Cross(f)
	if side.Dot(side) < 1e-6 {
		side = math3d.Vec3{X: 1}
	}
	side = side.Norm()
	up2 := f.Cross(side).Norm()
	hw, hh := width*0.5, height*0.5
	corner := func(p math3d.Vec3, s, u float32) math3d.Vec3 {
		return p.Add(side.Scale(s * hw)).Add(up2.Scale(u * hh))
	}
	a0 := corner(a, -1, -1)
	a1 := corner(a, 1, -1)
	a2 := corner(a, 1, 1)
	a3 := corner(a, -1, 1)
	b0 := corner(bEnd, -1, -1)
	b1 := corner(bEnd, 1, -1)
	b2 := corner(bEnd, 1, 1)
	b3 := corner(bEnd, -1, 1)
	sd := shadeLin(c, 0.88)
	su := shadeLin(c, 1.04)
	b.quadRaw(a0, b0, b1, a1, up2.Neg(), sd)
	b.quadRaw(a1, b1, b2, a2, side, c)
	b.quadRaw(a2, b2, b3, a3, up2, su)
	b.quadRaw(a3, b3, b0, a0, side.Neg(), shadeLin(c, 0.94))
	b.quadRaw(a0, a1, a2, a3, f.Neg(), shadeLin(c, 0.86))
	b.quadRaw(b0, b1, b2, b3, f, c)
}

// ---- fenced yard with small huts from arbitrary module cells ----------------

const (
	structureModule   = float32(1.5)
	yardBaseY         = float32(0.14)
	yardWallMargin    = float32(0.24)
	yardHutGap        = float32(0.36)
	yardRoofOverhang  = float32(0.20)
	yardRoofThickness = float32(0.11)
	yardMinHutDim     = float32(0.62)
)

type yardHut struct {
	cx, cz      float32
	w, d, wallH float32
	shingle     bool
	chimney     bool
	doorOff     float32
	seed        uint64
}

type yardRoofPalette struct {
	base, light, dark, under math3d.Vec3
}

func pickYardRoofPalette(shingle bool) yardRoofPalette {
	if shingle {
		return yardRoofPalette{
			base:  HexLinear(0x8b908b),
			light: HexLinear(0xaab0a9),
			dark:  HexLinear(0x6b706c),
			under: HexLinear(0x4d5250),
		}
	}
	return yardRoofPalette{
		base:  HexLinear(0xd9b25f),
		light: HexLinear(0xe7c574),
		dark:  HexLinear(0xb98c47),
		under: HexLinear(0x8d6b39),
	}
}

// normalizeYardCells converts absolute module cells to a deterministic
// 0-based grid and returns its column/row extents.
func normalizeYardCells(cells [][2]int) (norm [][2]int, cols, rows int, ok bool) {
	if len(cells) == 0 {
		return nil, 0, 0, false
	}
	minX, minZ := cells[0][0], cells[0][1]
	maxX, maxZ := minX, minZ
	seen := make(map[[2]int]struct{}, len(cells))
	for _, c := range cells {
		if c[0] < minX {
			minX = c[0]
		}
		if c[0] > maxX {
			maxX = c[0]
		}
		if c[1] < minZ {
			minZ = c[1]
		}
		if c[1] > maxZ {
			maxZ = c[1]
		}
		seen[c] = struct{}{}
	}
	for c := range seen {
		norm = append(norm, [2]int{c[0] - minX, c[1] - minZ})
	}
	sort.Slice(norm, func(i, j int) bool {
		if norm[i][1] != norm[j][1] {
			return norm[i][1] < norm[j][1]
		}
		return norm[i][0] < norm[j][0]
	})
	return norm, maxX - minX + 1, maxZ - minZ + 1, true
}

func yardCellsHash(cells [][2]int) uint64 {
	h := uint64(0x6d5a56d2c7e1a9f3)
	for _, c := range cells {
		h ^= uint64(uint32(c[0]))<<32 | uint64(uint32(c[1]))
		h *= 0x9e3779b97f4a7c15
		h ^= h >> 29
	}
	h ^= uint64(len(cells)) * 0x94d049bb133111eb
	return h
}

func localPolyBounds(poly [][2]float32) (minX, minZ, maxX, maxZ float32) {
	minX, maxX = poly[0][0], poly[0][0]
	minZ, maxZ = poly[0][1], poly[0][1]
	for _, p := range poly[1:] {
		if p[0] < minX {
			minX = p[0]
		}
		if p[0] > maxX {
			maxX = p[0]
		}
		if p[1] < minZ {
			minZ = p[1]
		}
		if p[1] > maxZ {
			maxZ = p[1]
		}
	}
	return
}

func localPolyArea(poly [][2]float32) float32 {
	var sum float32
	for i := range poly {
		j := (i + 1) % len(poly)
		sum += poly[i][0]*poly[j][1] - poly[j][0]*poly[i][1]
	}
	if sum < 0 {
		sum = -sum
	}
	return sum * 0.5
}

func localPointInPoly(x, z float32, poly [][2]float32) bool {
	inside := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		xi, zi := poly[i][0], poly[i][1]
		xj, zj := poly[j][0], poly[j][1]
		if (zi > z) != (zj > z) && x < (xj-xi)*(z-zi)/(zj-zi)+xi {
			inside = !inside
		}
	}
	return inside
}

func localSegmentDistance(px, pz, ax, az, bx, bz float32) float32 {
	vx, vz := bx-ax, bz-az
	t := float32(0)
	if denom := vx*vx + vz*vz; denom > 1e-8 {
		t = clampRangeF(((px-ax)*vx+(pz-az)*vz)/denom, 0, 1)
	}
	dx, dz := px-(ax+vx*t), pz-(az+vz*t)
	return float32(math.Sqrt(float64(dx*dx + dz*dz)))
}

func localPolyEdgeDistance(x, z float32, poly [][2]float32) float32 {
	best := float32(1e9)
	for i := range poly {
		j := (i + 1) % len(poly)
		d := localSegmentDistance(x, z, poly[i][0], poly[i][1], poly[j][0], poly[j][1])
		if d < best {
			best = d
		}
	}
	return best
}

// localCellBoundary traces the outer boundary loop of the module cells in
// local coordinates centered on the cell bounding box.
func localCellBoundary(norm [][2]int, cols, rows int) [][2]float32 {
	outgoing := make(map[[2]int][][2]int, len(norm)*2)
	set := make(map[[2]int]struct{}, len(norm))
	for _, c := range norm {
		set[c] = struct{}{}
	}
	add := func(x, z, dx, dz int) {
		from := [2]int{x, z}
		outgoing[from] = append(outgoing[from], [2]int{x + dx, z + dz})
	}
	for _, c := range norm {
		x, z := c[0], c[1]
		if _, ok := set[[2]int{x, z - 1}]; !ok {
			add(x, z, 1, 0)
		}
		if _, ok := set[[2]int{x + 1, z}]; !ok {
			add(x+1, z, 0, 1)
		}
		if _, ok := set[[2]int{x, z + 1}]; !ok {
			add(x+1, z+1, -1, 0)
		}
		if _, ok := set[[2]int{x - 1, z}]; !ok {
			add(x, z+1, 0, -1)
		}
	}
	var loops [][][2]int
	for len(outgoing) > 0 {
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
	if len(loops) == 0 {
		return nil
	}
	best := loops[0]
	bestArea := float32(0)
	for _, loop := range loops {
		var a float32
		for i := range loop {
			j := (i + 1) % len(loop)
			a += float32(loop[i][0]*loop[j][1] - loop[j][0]*loop[i][1])
		}
		if a < 0 {
			a = -a
		}
		if a > bestArea {
			best, bestArea = loop, a
		}
	}
	ox := float32(cols) * structureModule * 0.5
	oz := float32(rows) * structureModule * 0.5
	poly := make([][2]float32, len(best))
	for i, v := range best {
		poly[i] = [2]float32{float32(v[0])*structureModule - ox, float32(v[1])*structureModule - oz}
	}
	return poly
}

func yardHutFits(cx, cz, w, d float32, poly [][2]float32, margin float32) bool {
	x0, x1 := cx-w*0.5, cx+w*0.5
	z0, z1 := cz-d*0.5, cz+d*0.5
	corners := [4][2]float32{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}}
	for _, p := range corners {
		if !localPointInPoly(p[0], p[1], poly) || localPolyEdgeDistance(p[0], p[1], poly) < margin {
			return false
		}
	}
	// Concave yards can bite into an edge even when all corners are inside.
	mids := [4][2]float32{{cx, z0}, {x1, cz}, {cx, z1}, {x0, cz}}
	for _, p := range mids {
		if !localPointInPoly(p[0], p[1], poly) || localPolyEdgeDistance(p[0], p[1], poly) < margin*0.55 {
			return false
		}
	}
	return localPointInPoly(cx, cz, poly)
}

// yardHuts lays out several small detached huts inside a fenced plot. The
// painted cell outline is the yard boundary; each hut is a simple square or
// rectangular module-sized cottage scattered with walkable gaps inside it.
func yardHuts(cells [][2]int, poly [][2]float32) (huts []yardHut, localPoly [][2]float32) {
	norm, cols, rows, ok := normalizeYardCells(cells)
	if !ok {
		return nil, nil
	}
	if len(poly) >= 3 {
		localPoly = poly
	} else {
		localPoly = localCellBoundary(norm, cols, rows)
	}
	if len(localPoly) < 3 {
		return nil, localPoly
	}
	seed := yardCellsHash(norm)
	rng := mapgenRand{state: seed ^ 0x5a17c0de9e3779b9}
	area := localPolyArea(localPoly)
	if area < 1.2 {
		area = float32(len(norm)) * structureModule * structureModule
	}
	sizeScale := clampRangeF(float32(math.Sqrt(float64(area)))/4.5, 0.82, 1.12)
	target := int(math.Round(float64(area / 4.3)))
	if target < 1 {
		target = 1
	}
	if target > 9 {
		target = 9
	}
	minX, minZ, maxX, maxZ := localPolyBounds(localPoly)
	availW := maxX - minX - 2*yardWallMargin
	availD := maxZ - minZ - 2*yardWallMargin
	cellCenters := make([][2]float32, len(norm))
	for i, c := range norm {
		cellCenters[i] = [2]float32{
			(float32(c[0]) + 0.5 - float32(cols)*0.5) * structureModule,
			(float32(c[1]) + 0.5 - float32(rows)*0.5) * structureModule,
		}
	}
	overlap := func(cx, cz, w, d float32) bool {
		for _, h := range huts {
			if abs32F(cx-h.cx) < (w+h.w)*0.5+yardHutGap && abs32F(cz-h.cz) < (d+h.d)*0.5+yardHutGap {
				return true
			}
		}
		return false
	}
	for i := 0; i < target; i++ {
		longBias := rng.nextUint64()%2 == 0
		var w, d float32
		if longBias {
			w = rng.rangeFloat(1.90, 2.50) * sizeScale
			d = rng.rangeFloat(1.04, 1.32) * sizeScale
		} else {
			w = rng.rangeFloat(1.18, 1.52) * sizeScale
			d = rng.rangeFloat(1.04, 1.32) * sizeScale
		}
		if rng.nextUint64()%2 == 0 {
			w, d = d, w
		}
		if availW > 0 && w > availW {
			w = availW
		}
		if availD > 0 && d > availD {
			d = availD
		}
		placed := false
		for round := 0; round < 8 && !placed; round++ {
			scale := 1 - 0.085*float32(round)
			sw, sd := w*scale, d*scale
			if sw < yardMinHutDim {
				sw = yardMinHutDim
			}
			if sd < yardMinHutDim {
				sd = yardMinHutDim
			}
			if sw > availW {
				sw = availW
			}
			if sd > availD {
				sd = availD
			}
			if sw < yardMinHutDim || sd < yardMinHutDim {
				break
			}
			placeAt := func(cx, cz float32) bool {
				if !yardHutFits(cx, cz, sw, sd, localPoly, yardWallMargin) || overlap(cx, cz, sw, sd) {
					return false
				}
				huts = append(huts, yardHut{
					cx:      cx,
					cz:      cz,
					w:       sw,
					d:       sd,
					wallH:   1.54 + rng.rangeFloat(0, 0.13),
					shingle: rng.nextUint64()%100 < 28,
					doorOff: rng.rangeFloat(-0.16, 0.16),
					seed:    rng.nextUint64(),
				})
				placed = true
				return true
			}
			for tries := 0; tries < 48 && !placed; tries++ {
				anchor := cellCenters[rng.nextUint64()%uint64(len(cellCenters))]
				cx := anchor[0] + rng.rangeFloat(-0.42, 0.42)
				cz := anchor[1] + rng.rangeFloat(-0.42, 0.42)
				cx = clampRangeF(cx, minX+0.1, maxX-0.1)
				cz = clampRangeF(cz, minZ+0.1, maxZ-0.1)
				placeAt(cx, cz)
			}
			// Fallback scan fills narrow arms where random hits are rare.
			if !placed {
				const step = float32(0.16)
				xStart := minX + yardWallMargin + rng.rangeFloat(0, step)
				zStart := minZ + yardWallMargin + rng.rangeFloat(0, step)
				for cz := zStart; cz <= maxZ-yardWallMargin && !placed; cz += step {
					for cx := xStart; cx <= maxX-yardWallMargin && !placed; cx += step {
						placeAt(cx, cz)
					}
				}
			}
		}
	}
	// A very narrow two-cell plot still deserves one tiny shed: shrink until
	// it fits rather than returning an empty fenced yard.
	if len(huts) == 0 {
		for _, dim := range []float32{1.08, 0.94, 0.82, 0.70} {
			for tries := 0; tries < 160; tries++ {
				anchor := cellCenters[rng.nextUint64()%uint64(len(cellCenters))]
				cx := anchor[0] + rng.rangeFloat(-0.4, 0.4)
				cz := anchor[1] + rng.rangeFloat(-0.4, 0.4)
				if yardHutFits(cx, cz, dim, dim, localPoly, 0.16) {
					huts = append(huts, yardHut{
						cx: cx, cz: cz, w: dim, d: dim, wallH: 1.48,
						shingle: rng.nextUint64()%100 < 28, doorOff: 0, seed: rng.nextUint64(),
					})
					break
				}
			}
			if len(huts) > 0 {
				break
			}
		}
	}
	if len(huts) > 0 {
		// Put the stone chimney on the largest roof in the yard.
		best := 0
		for i := 1; i < len(huts); i++ {
			if huts[i].w*huts[i].d > huts[best].w*huts[best].d {
				best = i
			}
		}
		huts[best].chimney = true
	}
	return huts, localPoly
}

func hutRoofSpec(h yardHut) (eaveY, ridgeY, rise float32) {
	wallTop := yardBaseY + h.wallH
	eaveY = wallTop - 0.02
	rise = clampRangeF((min32(h.w, h.d)*0.5+yardRoofOverhang)*0.68, 0.34, 0.92)
	ridgeY = eaveY + rise
	return
}

// CottageCellsHeight returns the tallest hut ridge above the yard base, used
// for the soft compound shadow.
func CottageCellsHeight(cells [][2]int) float32 {
	huts, _ := yardHuts(cells, nil)
	best := float32(0)
	for _, h := range huts {
		_, ridgeY, _ := hutRoofSpec(h)
		if ridgeY+0.12 > best {
			best = ridgeY + 0.12
		}
	}
	if best <= 0 {
		return 2.7
	}
	return best
}

// CottageMeshCells builds a fenced yard (strict grid boundary, Smooth=false)
// containing several small detached huts instead of one building covering
// every painted cell.
func CottageMeshCells(cells [][2]int) *PropMesh {
	return cottageMeshCells(cells, nil)
}

// CottageMeshCellsBoundary builds a yard whose fence follows the supplied
// local-space smoothed polygon while the scattered huts sit inside it. Local
// origin is the footprint bounding-box center at ground y=0.
func CottageMeshCellsBoundary(cells [][2]int, poly [][2]float32) *PropMesh {
	return cottageMeshCells(cells, poly)
}

func appendPropMesh(dst, src *PropMesh) {
	if len(src.Vertices) == 0 {
		return
	}
	base := uint32(len(dst.Vertices))
	dst.Vertices = append(dst.Vertices, src.Vertices...)
	for _, idx := range src.Indices {
		dst.Indices = append(dst.Indices, base+idx)
	}
}

func addYardHut(b *structureBuilder, h yardHut, pal yardRoofPalette) {
	plaster := HexLinear(0xf1e6cf)
	stone := HexLinear(0x938c7f)
	stoneLight := HexLinear(0xa8a092)
	timber := HexLinear(0x6b472d)
	timberDark := HexLinear(0x563720)
	doorCol := HexLinear(0x6a4529)
	doorDark := HexLinear(0x51331d)
	pane := HexLinear(0x3f5152)
	paneGlint := HexLinear(0x6f8d8c)
	brass := HexLinear(0xd6b25f)

	x0, x1 := h.cx-h.w*0.5, h.cx+h.w*0.5
	z0, z1 := h.cz-h.d*0.5, h.cz+h.d*0.5
	y0 := yardBaseY
	wallTop := y0 + h.wallH

	// Stone footing, plaster walls, corner posts and timber sill/top plates.
	b.box(x0-0.06, -0.55, z0-0.06, x1+0.06, y0+0.035, z1+0.06, stone)
	b.box(x0, y0, z0, x1, wallTop, z1, plaster)
	b.box(x0-0.035, y0, z0-0.035, x1+0.035, y0+0.12, z1+0.035, timber)
	b.box(x0-0.035, wallTop-0.13, z0-0.035, x1+0.035, wallTop, z1+0.035, timberDark)
	for _, px := range [2]float32{x0, x1} {
		for _, pz := range [2]float32{z0, z1} {
			b.box(px-0.06, y0, pz-0.06, px+0.06, wallTop, pz+0.06, timber)
		}
	}

	// Front (+Z) door with frame, planks, handle and stone step.
	doorW := min32(0.58, max32(0.34, h.w-0.58))
	doorH := min32(1.34, max32(0.78, h.wallH-0.32))
	doorX := clampRangeF(h.cx+h.doorOff, x0+doorW*0.5+0.10, x1-doorW*0.5-0.10)
	b.box(doorX-doorW*0.5, y0+0.02, z1, doorX+doorW*0.5, y0+doorH, z1+0.055, doorCol)
	b.box(doorX-doorW*0.5-0.07, y0, z1, doorX-doorW*0.5, y0+doorH+0.09, z1+0.09, timberDark)
	b.box(doorX+doorW*0.5, y0, z1, doorX+doorW*0.5+0.07, y0+doorH+0.09, z1+0.09, timberDark)
	b.box(doorX-doorW*0.5-0.09, y0+doorH, z1, doorX+doorW*0.5+0.09, y0+doorH+0.11, z1+0.095, timberDark)
	b.box(doorX-0.09, y0+0.05, z1+0.055, doorX-0.045, y0+doorH-0.04, z1+0.075, doorDark)
	b.box(doorX+0.045, y0+0.05, z1+0.055, doorX+0.09, y0+doorH-0.04, z1+0.075, doorDark)
	b.box(doorX+doorW*0.26, y0+0.64, z1+0.055, doorX+doorW*0.26+0.07, y0+0.72, z1+0.10, brass)
	b.box(doorX-doorW*0.62, -0.09, z1+0.06, doorX+doorW*0.62, y0+0.015, z1+0.34, stoneLight)

	// Small side windows on both gable walls when the walls are wide enough.
	winW := min32(0.34, max32(0, h.d-0.58))
	if winW >= 0.18 {
		wy := y0 + min32(0.86, h.wallH-0.48)
		wh := float32(0.34)
		wz := h.cz + clampRangeF(float32(h.seed%17)/17.0-0.5, -0.1, 0.1)
		addSide := func(sign float32) {
			var xa, xb float32
			if sign < 0 {
				xa, xb = x0-0.045, x0
			} else {
				xa, xb = x1, x1+0.045
			}
			b.box(xa, wy, wz-winW*0.5, xb, wy+wh, wz+winW*0.5, pane)
			b.box(xa, wy+wh*0.42, wz-winW*0.1, xb-0.015, wy+wh*0.78, wz+winW*0.1, paneGlint)
			t := float32(0.055)
			b.box(xa-0.015, wy-t, wz-winW*0.5-t, xb+0.01, wy, wz+winW*0.5+t, timberDark)
			b.box(xa-0.015, wy+wh, wz-winW*0.5-t, xb+0.01, wy+wh+t, wz+winW*0.5+t, timberDark)
			b.box(xa-0.015, wy, wz-winW*0.5-t, xb+0.01, wy+wh, wz-winW*0.5, timber)
			b.box(xa-0.015, wy, wz+winW*0.5, xb+0.01, wy+wh, wz+winW*0.5+t, timber)
			b.box(xa-0.012, wy, wz-0.018, xb+0.008, wy+wh, wz+0.018, timberDark)
			b.box(xa-0.012, wy+wh*0.5-0.018, wz-winW*0.5, xb+0.008, wy+wh*0.5+0.018, wz+winW*0.5, timberDark)
		}
		addSide(-1)
		addSide(1)
	}

	// Low hipped roof with eave fascia, split facets and raised ridge cap.
	eaveY, ridgeY, _ := hutRoofSpec(h)
	o := yardRoofOverhang
	ex0, ex1 := x0-o, x1+o
	ez0, ez1 := z0-o, z1+o
	thick := yardRoofThickness
	roofShade := func(salt uint64, base math3d.Vec3) math3d.Vec3 {
		return shadeLin(base, 0.86+0.22*mapgenHash(h.seed*131+salt))
	}
	addTopQuad := func(p0, p1, p2, p3 math3d.Vec3, col math3d.Vec3) {
		b.quadHint(p0, p1, p2, p3, math3d.Vec3Up(), col)
		down := math3d.Vec3{Y: -thick}
		b.quadRaw(p0.Add(down), p1.Add(down), p2.Add(down), p3.Add(down), math3d.Vec3{Y: -1}, pal.under)
	}
	addTopTri := func(p0, p1, p2 math3d.Vec3, hint math3d.Vec3, col math3d.Vec3) {
		b.triHint(p0, p1, p2, hint, col)
		down := math3d.Vec3{Y: -thick}
		b.triRaw(p0.Add(down), p1.Add(down), p2.Add(down), math3d.Vec3{Y: -1}, pal.under)
	}
	addEaveFascia := func(p0, p1 math3d.Vec3, hint math3d.Vec3, col math3d.Vec3) {
		b.quadHint(p0, p1, math3d.Vec3{X: p1.X, Y: p1.Y - thick, Z: p1.Z}, math3d.Vec3{X: p0.X, Y: p0.Y - thick, Z: p0.Z}, hint, col)
	}
	longX := h.w >= h.d
	ridgeLen := abs32F(h.w - h.d)
	apex := math3d.Vec3{X: h.cx, Y: ridgeY, Z: h.cz}
	corners := [4]math3d.Vec3{
		{X: ex0, Y: eaveY, Z: ez0}, {X: ex1, Y: eaveY, Z: ez0},
		{X: ex1, Y: eaveY, Z: ez1}, {X: ex0, Y: eaveY, Z: ez1},
	}
	if ridgeLen > 0.06 {
		if longX {
			r0 := math3d.Vec3{X: h.cx - ridgeLen*0.5, Y: ridgeY, Z: h.cz}
			r1 := math3d.Vec3{X: h.cx + ridgeLen*0.5, Y: ridgeY, Z: h.cz}
			segs := maxInt(2, int(math.Round(float64((ex1-ex0)/0.85))))
			for k := 0; k < segs; k++ {
				u0, u1 := float32(k)/float32(segs), float32(k+1)/float32(segs)
				lx0, lx1 := ex0+(ex1-ex0)*u0, ex0+(ex1-ex0)*u1
				rp0 := math3d.Vec3{X: r0.X + (r1.X-r0.X)*u0, Y: ridgeY, Z: h.cz}
				rp1 := math3d.Vec3{X: r0.X + (r1.X-r0.X)*u1, Y: ridgeY, Z: h.cz}
				addTopQuad(rp0, rp1, math3d.Vec3{X: lx1, Y: eaveY, Z: ez1}, math3d.Vec3{X: lx0, Y: eaveY, Z: ez1}, roofShade(uint64(k*17+1), pal.base))
				addTopQuad(rp1, rp0, math3d.Vec3{X: lx0, Y: eaveY, Z: ez0}, math3d.Vec3{X: lx1, Y: eaveY, Z: ez0}, roofShade(uint64(k*17+2), pal.dark))
			}
			addTopTri(r1, corners[2], corners[1], math3d.Vec3{X: 1}, roofShade(3, pal.base))
			addTopTri(r0, corners[0], corners[3], math3d.Vec3{X: -1}, roofShade(4, pal.dark))
			for k := 0; k < segs; k++ {
				u0, u1 := float32(k)/float32(segs), float32(k+1)/float32(segs)
				addEaveFascia(math3d.Vec3{X: ex0 + (ex1-ex0)*u0, Y: eaveY, Z: ez1}, math3d.Vec3{X: ex0 + (ex1-ex0)*u1, Y: eaveY, Z: ez1}, math3d.Vec3{Z: 1}, roofShade(uint64(k*7+5), pal.dark))
				addEaveFascia(math3d.Vec3{X: ex0 + (ex1-ex0)*u0, Y: eaveY, Z: ez0}, math3d.Vec3{X: ex0 + (ex1-ex0)*u1, Y: eaveY, Z: ez0}, math3d.Vec3{Z: -1}, roofShade(uint64(k*7+6), pal.dark))
			}
			sideSegs := maxInt(1, int(math.Round(float64((ez1-ez0)/0.85))))
			for k := 0; k < sideSegs; k++ {
				v0, v1 := float32(k)/float32(sideSegs), float32(k+1)/float32(sideSegs)
				addEaveFascia(math3d.Vec3{X: ex1, Y: eaveY, Z: ez0 + (ez1-ez0)*v0}, math3d.Vec3{X: ex1, Y: eaveY, Z: ez0 + (ez1-ez0)*v1}, math3d.Vec3{X: 1}, roofShade(uint64(k*7+7), pal.dark))
				addEaveFascia(math3d.Vec3{X: ex0, Y: eaveY, Z: ez0 + (ez1-ez0)*v0}, math3d.Vec3{X: ex0, Y: eaveY, Z: ez0 + (ez1-ez0)*v1}, math3d.Vec3{X: -1}, roofShade(uint64(k*7+8), pal.dark))
			}
			b.box(r0.X-0.07, ridgeY-0.02, h.cz-0.13, r1.X+0.07, ridgeY+0.10, h.cz+0.13, pal.light)
			b.box(r0.X-0.05, ridgeY+0.10, h.cz-0.06, r1.X+0.05, ridgeY+0.13, h.cz+0.06, pal.dark)
		} else {
			r0 := math3d.Vec3{X: h.cx, Y: ridgeY, Z: h.cz - ridgeLen*0.5}
			r1 := math3d.Vec3{X: h.cx, Y: ridgeY, Z: h.cz + ridgeLen*0.5}
			segs := maxInt(2, int(math.Round(float64((ez1-ez0)/0.85))))
			for k := 0; k < segs; k++ {
				u0, u1 := float32(k)/float32(segs), float32(k+1)/float32(segs)
				lz0, lz1 := ez0+(ez1-ez0)*u0, ez0+(ez1-ez0)*u1
				rp0 := math3d.Vec3{X: h.cx, Y: ridgeY, Z: r0.Z + (r1.Z-r0.Z)*u0}
				rp1 := math3d.Vec3{X: h.cx, Y: ridgeY, Z: r0.Z + (r1.Z-r0.Z)*u1}
				addTopQuad(rp0, rp1, math3d.Vec3{X: ex1, Y: eaveY, Z: lz1}, math3d.Vec3{X: ex1, Y: eaveY, Z: lz0}, roofShade(uint64(k*17+1), pal.base))
				addTopQuad(rp1, rp0, math3d.Vec3{X: ex0, Y: eaveY, Z: lz0}, math3d.Vec3{X: ex0, Y: eaveY, Z: lz1}, roofShade(uint64(k*17+2), pal.dark))
			}
			addTopTri(r1, corners[1], corners[2], math3d.Vec3{Z: 1}, roofShade(3, pal.base))
			addTopTri(r0, corners[3], corners[0], math3d.Vec3{Z: -1}, roofShade(4, pal.dark))
			for k := 0; k < segs; k++ {
				u0, u1 := float32(k)/float32(segs), float32(k+1)/float32(segs)
				addEaveFascia(math3d.Vec3{X: ex1, Y: eaveY, Z: ez0 + (ez1-ez0)*u0}, math3d.Vec3{X: ex1, Y: eaveY, Z: ez0 + (ez1-ez0)*u1}, math3d.Vec3{X: 1}, roofShade(uint64(k*7+5), pal.dark))
				addEaveFascia(math3d.Vec3{X: ex0, Y: eaveY, Z: ez0 + (ez1-ez0)*u0}, math3d.Vec3{X: ex0, Y: eaveY, Z: ez0 + (ez1-ez0)*u1}, math3d.Vec3{X: -1}, roofShade(uint64(k*7+6), pal.dark))
			}
			sideSegs := maxInt(1, int(math.Round(float64((ex1-ex0)/0.85))))
			for k := 0; k < sideSegs; k++ {
				v0, v1 := float32(k)/float32(sideSegs), float32(k+1)/float32(sideSegs)
				addEaveFascia(math3d.Vec3{X: ex0 + (ex1-ex0)*v0, Y: eaveY, Z: ez1}, math3d.Vec3{X: ex0 + (ex1-ex0)*v1, Y: eaveY, Z: ez1}, math3d.Vec3{Z: 1}, roofShade(uint64(k*7+7), pal.dark))
				addEaveFascia(math3d.Vec3{X: ex0 + (ex1-ex0)*v0, Y: eaveY, Z: ez0}, math3d.Vec3{X: ex0 + (ex1-ex0)*v1, Y: eaveY, Z: ez0}, math3d.Vec3{Z: -1}, roofShade(uint64(k*7+8), pal.dark))
			}
			b.box(h.cx-0.13, ridgeY-0.02, r0.Z-0.07, h.cx+0.13, ridgeY+0.10, r1.Z+0.07, pal.light)
			b.box(h.cx-0.06, ridgeY+0.10, r0.Z-0.05, h.cx+0.06, ridgeY+0.13, r1.Z+0.05, pal.dark)
		}
	} else {
		// Square hut: four hip facets meet at a small apex cap.
		addTopTri(apex, math3d.Vec3{X: ex0, Y: eaveY, Z: ez1}, math3d.Vec3{X: ex1, Y: eaveY, Z: ez1}, math3d.Vec3{Z: 1}, roofShade(1, pal.base))
		addTopTri(apex, math3d.Vec3{X: ex1, Y: eaveY, Z: ez0}, math3d.Vec3{X: ex0, Y: eaveY, Z: ez0}, math3d.Vec3{Z: -1}, roofShade(2, pal.dark))
		addTopTri(apex, math3d.Vec3{X: ex1, Y: eaveY, Z: ez0}, math3d.Vec3{X: ex1, Y: eaveY, Z: ez1}, math3d.Vec3{X: 1}, roofShade(3, pal.base))
		addTopTri(apex, math3d.Vec3{X: ex0, Y: eaveY, Z: ez1}, math3d.Vec3{X: ex0, Y: eaveY, Z: ez0}, math3d.Vec3{X: -1}, roofShade(4, pal.dark))
		addEaveFascia(math3d.Vec3{X: ex0, Y: eaveY, Z: ez1}, math3d.Vec3{X: ex1, Y: eaveY, Z: ez1}, math3d.Vec3{Z: 1}, pal.dark)
		addEaveFascia(math3d.Vec3{X: ex1, Y: eaveY, Z: ez0}, math3d.Vec3{X: ex0, Y: eaveY, Z: ez0}, math3d.Vec3{Z: -1}, pal.dark)
		addEaveFascia(math3d.Vec3{X: ex1, Y: eaveY, Z: ez0}, math3d.Vec3{X: ex1, Y: eaveY, Z: ez1}, math3d.Vec3{X: 1}, pal.dark)
		addEaveFascia(math3d.Vec3{X: ex0, Y: eaveY, Z: ez1}, math3d.Vec3{X: ex0, Y: eaveY, Z: ez0}, math3d.Vec3{X: -1}, pal.dark)
		b.box(h.cx-0.15, ridgeY-0.02, h.cz-0.15, h.cx+0.15, ridgeY+0.10, h.cz+0.15, pal.light)
	}

	if h.chimney {
		cw := float32(0.16)
		var chamX, chamZ float32
		if longX {
			chamX = h.cx + ridgeLen*0.22
			chamZ = h.cz - 0.10
		} else {
			chamX = h.cx - 0.10
			chamZ = h.cz + ridgeLen*0.20
		}
		b.box(chamX-cw, ridgeY-0.55, chamZ-cw, chamX+cw, ridgeY+0.30, chamZ+cw, stone)
		b.box(chamX-cw-0.04, ridgeY+0.30, chamZ-cw-0.04, chamX+cw+0.04, ridgeY+0.39, chamZ+cw+0.04, stoneLight)
		b.box(chamX-cw*0.55, ridgeY+0.39, chamZ-cw*0.55, chamX+cw*0.55, ridgeY+0.41, chamZ+cw*0.55, timberDark)
	}
}

func cottageMeshCells(cells [][2]int, poly [][2]float32) *PropMesh {
	b := &structureBuilder{m: &PropMesh{}}
	huts, localPoly := yardHuts(cells, poly)
	if len(localPoly) >= 3 {
		fence := FenceMesh(localPoly, func(x, z float32) float32 { return 0 })
		appendPropMesh(b.m, fence)
	}
	for _, h := range huts {
		addYardHut(b, h, pickYardRoofPalette(h.shingle))
	}
	return b.m
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---- wooden fence ----------------------------------------------------------

// FenceMesh builds a rustic post-and-rail fence around a world-space polygon
// (X,Z pairs), sampling heightAt so the fence follows the terrain. The mesh is
// already in world coordinates (draw it with an identity instance transform).
func FenceMesh(poly [][2]float32, heightAt func(x, z float32) float32) *PropMesh {
	b := &structureBuilder{m: &PropMesh{}}
	n := len(poly)
	if n < 3 || heightAt == nil {
		return b.m
	}
	type node struct {
		x, y, z float32
	}
	type segRef struct {
		a, b       [2]float32
		start, len float32
	}
	var segs []segRef
	total := float32(0)
	for i := 0; i < n; i++ {
		a := poly[i]
		c := poly[(i+1)%n]
		dx, dz := c[0]-a[0], c[1]-a[1]
		length := float32(math.Sqrt(float64(dx*dx + dz*dz)))
		if length < 0.02 {
			continue
		}
		segs = append(segs, segRef{a: a, b: c, start: total, len: length})
		total += length
	}
	if total < 0.5 || len(segs) == 0 {
		return b.m
	}
	// Resample the whole closed polyline by arc length so smooth/curved
	// polygons get evenly spaced fence posts instead of per-edge clusters.
	spacing := float32(1.65)
	count := int(math.Round(float64(total / spacing)))
	if count < 3 {
		count = 3
	}
	actual := total / float32(count)
	nodes := make([]node, 0, count)
	si := 0
	for i := 0; i < count; i++ {
		s := float32(i) * actual
		for si+1 < len(segs) && s >= segs[si].start+segs[si].len {
			si++
		}
		sg := segs[si]
		t := (s - sg.start) / sg.len
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		x := sg.a[0] + (sg.b[0]-sg.a[0])*t
		z := sg.a[1] + (sg.b[1]-sg.a[1])*t
		nodes = append(nodes, node{x: x, y: heightAt(x, z), z: z})
	}
	if len(nodes) < 2 {
		return b.m
	}
	wood := HexLinear(0x8a6238)
	woodLight := HexLinear(0xa37948)
	postW := float32(0.145)
	postTop := float32(0.96)
	postDepth := float32(0.30) // sunk into the ground
	for i, nd := range nodes {
		h := mapgenHash(uint64(i)*97 + 0x51)
		col := shadeLin(wood, 0.86+0.25*h)
		w := postW * (0.9 + 0.2*mapgenHash(uint64(i)*13+7))
		b.box(nd.x-w*0.5, nd.y-postDepth, nd.z-w*0.5, nd.x+w*0.5, nd.y+postTop+0.05*h, nd.z+w*0.5, col)
		// Slightly lighter pointed cap plane.
		capH := float32(0.045)
		b.quadRaw(
			math3d.Vec3{X: nd.x - w*0.62, Y: nd.y + postTop + 0.02, Z: nd.z - w*0.62},
			math3d.Vec3{X: nd.x + w*0.62, Y: nd.y + postTop + 0.02, Z: nd.z - w*0.62},
			math3d.Vec3{X: nd.x, Y: nd.y + postTop + capH + 0.06, Z: nd.z},
			math3d.Vec3{X: nd.x, Y: nd.y + postTop + capH + 0.06, Z: nd.z},
			math3d.Vec3Up(), woodLight)
	}
	// Two rails between consecutive posts.
	for i := range nodes {
		a := nodes[i]
		c := nodes[(i+1)%len(nodes)]
		h := mapgenHash(uint64(i)*211 + 0x93)
		railCol := shadeLin(wood, 0.9+0.18*h)
		for _, hgt := range [...]float32{0.34, 0.68} {
			pa := math3d.Vec3{X: a.x, Y: a.y + hgt, Z: a.z}
			pc := math3d.Vec3{X: c.x, Y: c.y + hgt, Z: c.z}
			// Inset ends a hair so rails tuck into the posts.
			dir := pc.Sub(pa)
			l := float32(math.Sqrt(float64(dir.Dot(dir))))
			if l > 0.2 {
				dir = dir.Norm().Scale(0.04)
				pa = pa.Add(dir)
				pc = pc.Sub(dir)
			}
			b.beam(pa, pc, 0.075+0.015*h, 0.12+0.02*h, railCol)
		}
	}
	return b.m
}

func clampRangeF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func abs32F(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
