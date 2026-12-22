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

// ---- thatched cottage from arbitrary module cells --------------------------

const structureModule = float32(1.5)

type cottageGridRect struct {
	x0, z0, x1, z1 int // inclusive cell coordinates
}

func prepareCottageCells(cells [][2]int) (norm [][2]int, cols, rows int, ok bool) {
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
	// deterministic order
	for i := 1; i < len(norm); i++ {
		for j := i; j > 0 && cellLess(norm[j], norm[j-1]); j-- {
			norm[j], norm[j-1] = norm[j-1], norm[j]
		}
	}
	return norm, maxX - minX + 1, maxZ - minZ + 1, true
}

func cellLess(a, b [2]int) bool {
	if a[1] != b[1] {
		return a[1] < b[1]
	}
	return a[0] < b[0]
}

// decomposeCottageCells partitions the polyomino into disjoint grid-aligned
// rectangles. Row-first and column-first greedy passes are tried and the one
// with fewer roof wings wins (a solid 4x3 block stays a single wing; an L-shape
// becomes two crossed wings).
func decomposeCottageCells(cells [][2]int, cols, rows int) []cottageGridRect {
	grid := make([][]bool, rows)
	for z := range grid {
		grid[z] = make([]bool, cols)
	}
	for _, c := range cells {
		if c[1] >= 0 && c[1] < rows && c[0] >= 0 && c[0] < cols {
			grid[c[1]][c[0]] = true
		}
	}
	greedy := func(rowFirst bool) []cottageGridRect {
		used := make([][]bool, rows)
		for z := range used {
			used[z] = make([]bool, cols)
		}
		var out []cottageGridRect
		free := func(x, z int) bool {
			return x >= 0 && x < cols && z >= 0 && z < rows && grid[z][x] && !used[z][x]
		}
		mark := func(r cottageGridRect) {
			for z := r.z0; z <= r.z1; z++ {
				for x := r.x0; x <= r.x1; x++ {
					used[z][x] = true
				}
			}
			out = append(out, r)
		}
		if rowFirst {
			for z := 0; z < rows; z++ {
				for x := 0; x < cols; x++ {
					if !free(x, z) {
						continue
					}
					x1 := x
					for free(x1+1, z) {
						x1++
					}
					z1 := z
					for {
						ok := true
						for xx := x; xx <= x1; xx++ {
							if !free(xx, z1+1) {
								ok = false
								break
							}
						}
						if !ok {
							break
						}
						z1++
					}
					mark(cottageGridRect{x, z, x1, z1})
				}
			}
		} else {
			for x := 0; x < cols; x++ {
				for z := 0; z < rows; z++ {
					if !free(x, z) {
						continue
					}
					z1 := z
					for free(x, z1+1) {
						z1++
					}
					x1 := x
					for {
						ok := true
						for zz := z; zz <= z1; zz++ {
							if !free(x1+1, zz) {
								ok = false
								break
							}
						}
						if !ok {
							break
						}
						x1++
					}
					mark(cottageGridRect{x, z, x1, z1})
				}
			}
		}
		return out
	}
	r := greedy(true)
	c := greedy(false)
	if len(c) < len(r) {
		return c
	}
	return r
}

// wingSpec describes one hipped thatch roof wing in building-local coordinates.
type wingSpec struct {
	w, d                float32
	cx, cz              float32
	eaveY, ridgeY       float32
	ex0, ex1, ez0, ez1  float32
	ex, ez              [4]float32
	ridgeX              bool
	ridgeLen            float32
	exA, exB, ezA, ezB  float32 // ridge endpoints on the long axis
	overhang, thickness float32
}

func makeWingSpec(r cottageGridRect, cols, rows int, wallTop float32) wingSpec {
	const module = structureModule
	w := float32(r.x1-r.x0+1) * module
	d := float32(r.z1-r.z0+1) * module
	cx := -float32(cols)*module*0.5 + (float32(r.x0)+float32(r.x1+1))*0.5*module
	cz := -float32(rows)*module*0.5 + (float32(r.z0)+float32(r.z1+1))*0.5*module
	const overhang = float32(0.44)
	ex0, ex1 := cx-w*0.5-overhang, cx+w*0.5+overhang
	ez0, ez1 := cz-d*0.5-overhang, cz+d*0.5+overhang
	minDim := w
	if d < minDim {
		minDim = d
	}
	rise := clampRangeF((minDim*0.5+overhang)*0.82, 1.15, 2.65)
	eaveY := wallTop - 0.13
	ridgeY := eaveY + rise
	s := wingSpec{
		w: w, d: d, cx: cx, cz: cz, eaveY: eaveY, ridgeY: ridgeY,
		ex0: ex0, ex1: ex1, ez0: ez0, ez1: ez1,
		overhang: overhang, thickness: 0.22,
	}
	s.ex = [4]float32{ex0, ex1, ex1, ex0}
	s.ez = [4]float32{ez0, ez0, ez1, ez1}
	if w >= d {
		s.ridgeX = true
		s.ridgeLen = w - d
		s.exA, s.exB = cx-s.ridgeLen*0.5, cx+s.ridgeLen*0.5
		s.ezA, s.ezB = cz, cz
	} else {
		s.ridgeX = false
		s.ridgeLen = d - w
		s.exA, s.exB = cx, cx
		s.ezA, s.ezB = cz-s.ridgeLen*0.5, cz+s.ridgeLen*0.5
	}
	return s
}

// CottageCellsHeight returns the tallest roof ridge height above the cottage
// base for the given relative module cell set, used for shadow sizing.
func CottageCellsHeight(cells [][2]int) float32 {
	norm, cols, rows, ok := prepareCottageCells(cells)
	if !ok {
		return 4.0
	}
	_ = norm
	const wallTop = float32(0.20) + 2.45
	rects := decomposeCottageCells(norm, cols, rows)
	best := float32(0)
	for _, r := range rects {
		s := makeWingSpec(r, cols, rows, wallTop)
		if s.ridgeY+0.22 > best {
			best = s.ridgeY + 0.22
		}
	}
	if best <= 0 {
		return 4.0
	}
	return best
}

// CottageMeshCells builds the strict grid-edge cottage variant (BoundaryOptions
// Smooth=false): walls and timber posts follow every 90-degree cell edge.
func CottageMeshCells(cells [][2]int) *PropMesh {
	return cottageMeshCells(cells, nil)
}

// CottageMeshCellsBoundary builds the smooth-outline cottage variant: walls,
// posts, door and windows follow the supplied local-space smoothed polygon
// while the roof wings/chimney still derive from the module cells. Local space
// matches CottageMeshCells (origin = footprint bbox center at ground y=0).
func CottageMeshCellsBoundary(cells [][2]int, poly [][2]float32) *PropMesh {
	return cottageMeshCells(cells, poly)
}

func cottageMeshCells(cells [][2]int, poly [][2]float32) *PropMesh {
	b := &structureBuilder{m: &PropMesh{}}
	norm, cols, rows, ok := prepareCottageCells(cells)
	if !ok {
		return b.m
	}
	const module = structureModule
	plaster := HexLinear(0xf1e6cf)
	timber := HexLinear(0x6b472d)
	timberDark := HexLinear(0x563720)
	stone := HexLinear(0x938c7f)
	stoneLight := HexLinear(0xa8a092)
	thatch := HexLinear(0xd9b25f)
	thatchLight := HexLinear(0xe7c574)
	thatchDark := HexLinear(0xb98c47)
	thatchUnder := HexLinear(0x8d6b39)
	doorCol := HexLinear(0x6a4529)
	doorDark := HexLinear(0x51331d)
	pane := HexLinear(0x3f5152)
	paneGlint := HexLinear(0x6f8d8c)
	brass := HexLinear(0xd6b25f)

	const y0 = float32(0.20)
	const wallH = float32(2.45)
	const wallTop = y0 + wallH
	const wallThickness = float32(0.16)

	localX := func(gx int) float32 { return -float32(cols)*module*0.5 + float32(gx)*module }
	localZ := func(gz int) float32 { return -float32(rows)*module*0.5 + float32(gz)*module }

	plasterShade := HexLinear(0xe4d7bd)
	if len(poly) >= 3 {
		// Smooth / curved boundary shell: walls, plinth, timber ribbons, posts
		// and openings follow the supplied polygon; roof wings stay cell based.
		type polyEdge struct {
			a, b       [2]float32
			tx, tz     float32
			ox, oz     float32
			length     float32
			start      float32
			midX, midZ float32
		}
		var area2 float32
		pn := len(poly)
		for i := 0; i < pn; i++ {
			a, c := poly[i], poly[(i+1)%pn]
			area2 += a[0]*c[1] - c[0]*a[1]
		}
		orient := float32(1)
		if area2 < 0 {
			orient = -1
		}
		var pedges []polyEdge
		totalLen := float32(0)
		for i := 0; i < pn; i++ {
			a, c := poly[i], poly[(i+1)%pn]
			dx, dz := c[0]-a[0], c[1]-a[1]
			l := float32(math.Sqrt(float64(dx*dx + dz*dz)))
			if l < 1e-3 {
				continue
			}
			tx, tz := dx/l, dz/l
			ox, oz := tz*orient, -tx*orient
			pedges = append(pedges, polyEdge{
				a: a, b: c, tx: tx, tz: tz, ox: ox, oz: oz,
				length: l, start: totalLen,
				midX: (a[0] + c[0]) * 0.5, midZ: (a[1] + c[1]) * 0.5,
			})
			totalLen += l
		}
		if len(pedges) >= 3 {
			// Plaster wall ribbon with thickness, foundation plinth ribbon and
			// continuous timber sill/top plate ribbons along the polygon.
			for _, e := range pedges {
				o0x, o0z := e.a[0], e.a[1]
				o1x, o1z := e.b[0], e.b[1]
				i0x, i0z := e.a[0]-e.ox*wallThickness, e.a[1]-e.oz*wallThickness
				i1x, i1z := e.b[0]-e.ox*wallThickness, e.b[1]-e.oz*wallThickness
				b.quadHint(
					math3d.Vec3{X: o0x, Y: y0, Z: o0z}, math3d.Vec3{X: o1x, Y: y0, Z: o1z},
					math3d.Vec3{X: o1x, Y: wallTop, Z: o1z}, math3d.Vec3{X: o0x, Y: wallTop, Z: o0z},
					math3d.Vec3{X: e.ox, Z: e.oz}, plaster)
				b.quadHint(
					math3d.Vec3{X: i0x, Y: y0, Z: i0z}, math3d.Vec3{X: i1x, Y: y0, Z: i1z},
					math3d.Vec3{X: i1x, Y: wallTop, Z: i1z}, math3d.Vec3{X: i0x, Y: wallTop, Z: i0z},
					math3d.Vec3{X: -e.ox, Z: -e.oz}, plasterShade)
				b.quadHint(
					math3d.Vec3{X: o0x, Y: wallTop, Z: o0z}, math3d.Vec3{X: o1x, Y: wallTop, Z: o1z},
					math3d.Vec3{X: i1x, Y: wallTop, Z: i1z}, math3d.Vec3{X: i0x, Y: wallTop, Z: i0z},
					math3d.Vec3Up(), plasterShade)
				// Stone foundation band slightly proud of the wall.
				fx0, fz0 := e.a[0]+e.ox*0.12, e.a[1]+e.oz*0.12
				fx1, fz1 := e.b[0]+e.ox*0.12, e.b[1]+e.oz*0.12
				b.quadHint(
					math3d.Vec3{X: fx0, Y: -0.85, Z: fz0}, math3d.Vec3{X: fx1, Y: -0.85, Z: fz1},
					math3d.Vec3{X: fx1, Y: y0 + 0.04, Z: fz1}, math3d.Vec3{X: fx0, Y: y0 + 0.04, Z: fz0},
					math3d.Vec3{X: e.ox, Z: e.oz}, stone)
				b.quadHint(
					math3d.Vec3{X: fx0, Y: y0 + 0.04, Z: fz0}, math3d.Vec3{X: fx1, Y: y0 + 0.04, Z: fz1},
					math3d.Vec3{X: e.b[0], Y: y0 + 0.04, Z: e.b[1]}, math3d.Vec3{X: e.a[0], Y: y0 + 0.04, Z: e.a[1]},
					math3d.Vec3Up(), stoneLight)
			}
			ribbon := func(ya, yb, outOff, inOff float32, col math3d.Vec3) {
				for _, e := range pedges {
					ax, az := e.a[0]+e.ox*outOff, e.a[1]+e.oz*outOff
					bx, bz := e.b[0]+e.ox*outOff, e.b[1]+e.oz*outOff
					b.quadHint(
						math3d.Vec3{X: ax, Y: ya, Z: az}, math3d.Vec3{X: bx, Y: ya, Z: bz},
						math3d.Vec3{X: bx, Y: yb, Z: bz}, math3d.Vec3{X: ax, Y: yb, Z: az},
						math3d.Vec3{X: e.ox, Z: e.oz}, col)
					dx0, dz0 := e.a[0]+e.ox*inOff, e.a[1]+e.oz*inOff
					dx1, dz1 := e.b[0]+e.ox*inOff, e.b[1]+e.oz*inOff
					b.quadHint(
						math3d.Vec3{X: ax, Y: yb, Z: az}, math3d.Vec3{X: bx, Y: yb, Z: bz},
						math3d.Vec3{X: dx1, Y: yb, Z: dz1}, math3d.Vec3{X: dx0, Y: yb, Z: dz0},
						math3d.Vec3Up(), shadeLin(col, 1.08))
				}
			}
			ribbon(y0, y0+0.17, 0.055, -0.04, timber)
			ribbon(wallTop-0.20, wallTop, 0.055, -0.04, timberDark)

			orientedBox := func(cx, cz, tx, tz, ox, oz, halfAlong, out0, out1, ya, yb float32, col math3d.Vec3) {
				if out1 < out0 {
					out0, out1 = out1, out0
				}
				if yb < ya {
					ya, yb = yb, ya
				}
				pt := func(s, o, y float32) math3d.Vec3 {
					return math3d.Vec3{X: cx + tx*s + ox*o, Y: y, Z: cz + tz*s + oz*o}
				}
				a00 := pt(-halfAlong, out0, ya)
				b00 := pt(halfAlong, out0, ya)
				a10 := pt(-halfAlong, out1, ya)
				b10 := pt(halfAlong, out1, ya)
				a01 := pt(-halfAlong, out0, yb)
				b01 := pt(halfAlong, out0, yb)
				a11 := pt(-halfAlong, out1, yb)
				b11 := pt(halfAlong, out1, yb)
				outHint := math3d.Vec3{X: ox, Z: oz}
				inHint := math3d.Vec3{X: -ox, Z: -oz}
				tanHint := math3d.Vec3{X: tx, Z: tz}
				b.quadHint(a10, b10, b11, a11, outHint, col)
				b.quadHint(a00, b00, b01, a01, inHint, shadeLin(col, 0.82))
				b.quadHint(b00, b10, b11, b01, tanHint, shadeLin(col, 0.92))
				b.quadHint(a00, a10, a11, a01, tanHint.Neg(), shadeLin(col, 0.94))
				b.quadHint(a01, b01, b11, a11, math3d.Vec3Up(), shadeLin(col, 1.06))
				b.quadHint(a00, b00, b10, a10, math3d.Vec3{Y: -1}, shadeLin(col, 0.72))
			}
			alongBox := func(e polyEdge, sCenter, halfAlong, out0, out1, ya, yb float32, col math3d.Vec3) {
				orientedBox(e.midX+e.tx*sCenter, e.midZ+e.tz*sCenter, e.tx, e.tz, e.ox, e.oz, halfAlong, out0, out1, ya, yb, col)
			}
			// Timber posts evenly spaced around the smooth perimeter.
			postCount := maxInt(4, int(math.Round(float64(totalLen/1.55))))
			for k := 0; k < postCount; k++ {
				dist := float32(k) * totalLen / float32(postCount)
				var pe polyEdge
				for _, e := range pedges {
					if dist >= e.start && dist <= e.start+e.length {
						pe = e
						break
					}
				}
				if pe.length == 0 {
					continue
				}
				t := (dist - pe.start) / pe.length
				px, pz := pe.a[0]+(pe.b[0]-pe.a[0])*t, pe.a[1]+(pe.b[1]-pe.a[1])*t
				orientedBox(px, pz, pe.tx, pe.tz, pe.ox, pe.oz, 0.085, -0.04, 0.125, y0, wallTop, timber)
			}
			// Pick the best camera-visible boundary edge for the door.
			doorEdge := -1
			doorScore := float32(-1e9)
			for i, e := range pedges {
				score := (e.oz*1.25 - e.ox*0.9) * min32(1.35, e.length)
				if e.oz < -0.2 {
					score -= 1.2
				}
				if score > doorScore {
					doorScore, doorEdge = score, i
				}
			}
			doorPos := [2]float32{}
			hasDoor := doorEdge >= 0
			if hasDoor {
				e := pedges[doorEdge]
				doorPos = [2]float32{e.midX, e.midZ}
				const doorH = float32(1.74)
				alongBox(e, 0, 0.43, 0.015, 0.075, y0, y0+doorH, doorCol)
				alongBox(e, -0.11, 0.025, 0.065, 0.09, y0+0.06, y0+doorH-0.06, doorDark)
				alongBox(e, 0.11, 0.025, 0.065, 0.09, y0+0.06, y0+doorH-0.06, doorDark)
				alongBox(e, -0.48, 0.05, -0.02, 0.10, y0, y0+doorH+0.10, timberDark)
				alongBox(e, 0.48, 0.05, -0.02, 0.10, y0, y0+doorH+0.10, timberDark)
				alongBox(e, 0, 0.54, -0.02, 0.11, y0+doorH, y0+doorH+0.14, timberDark)
				alongBox(e, 0.28, 0.03, 0.07, 0.11, y0+0.86, y0+0.95, brass)
				alongBox(e, 0, 0.53, 0.06, 0.62, -0.12, y0+0.01, stoneLight)
			}
			// Windows on visible faces, spaced along the perimeter.
			addWindowAt := func(e polyEdge) {
				w, h := float32(0.58), float32(0.60)
				ys := y0 + 0.98
				t := float32(0.07)
				alongBox(e, 0, w*0.5, 0.015, 0.055, ys, ys+h, pane)
				alongBox(e, -0.08, 0.093, 0.05, 0.07, ys+h*0.40, ys+h*0.82, paneGlint)
				alongBox(e, -(w*0.5 + t*0.5), t*0.5, -0.01, 0.09, ys-t, ys+h+t, timberDark)
				alongBox(e, w*0.5+t*0.5, t*0.5, -0.01, 0.09, ys-t, ys+h+t, timberDark)
				alongBox(e, 0, w*0.5+t+0.04, -0.01, 0.11, ys-t, ys, timber)
				alongBox(e, 0, w*0.5+t+0.03, -0.01, 0.10, ys+h, ys+h+t, timber)
				alongBox(e, 0, 0.022, 0.04, 0.08, ys, ys+h, timberDark)
				alongBox(e, 0, w*0.5, 0.04, 0.08, ys+h*0.5-0.022, ys+h*0.5+0.022, timberDark)
			}
			var winPos [][2]float32
			for pass := 0; pass < 2 && len(winPos) < 10; pass++ {
				for _, e := range pedges {
					if len(winPos) >= 10 || e.length < 0.42 {
						continue
					}
					if pass == 0 {
						if !(e.oz > 0.28 || e.ox < -0.28) {
							continue
						}
					}
					if hasDoor {
						dx, dz := e.midX-doorPos[0], e.midZ-doorPos[1]
						if dx*dx+dz*dz < 1.35*1.35 {
							continue
						}
					}
					tooClose := false
					for _, p := range winPos {
						dx, dz := e.midX-p[0], e.midZ-p[1]
						if dx*dx+dz*dz < 2.05*2.05 {
							tooClose = true
							break
						}
					}
					if tooClose {
						continue
					}
					addWindowAt(e)
					winPos = append(winPos, [2]float32{e.midX, e.midZ})
				}
			}
		}
	} else {
		cellSet := make(map[[2]int]struct{}, len(norm))
		for _, c := range norm {
			cellSet[[2]int{c[0], c[1]}] = struct{}{}
			b.box(localX(c[0]), -0.85, localZ(c[1]), localX(c[0]+1), y0, localZ(c[1]+1), stone)
		}

		// Collect exposed boundary edges of the polyomino.
		// dir: 0=+X, 1=-X, 2=+Z, 3=-Z.
		type boundaryEdge struct {
			gx, gz int
			dir    int
			x0, x1 float32
			z0, z1 float32
			// outward normal for nudge direction
		}
		var edges []boundaryEdge
		has := func(x, z int) bool {
			_, ok := cellSet[[2]int{x, z}]
			return ok
		}
		for _, c := range norm {
			x0, x1 := localX(c[0]), localX(c[0]+1)
			z0, z1 := localZ(c[1]), localZ(c[1]+1)
			if !has(c[0]+1, c[1]) {
				edges = append(edges, boundaryEdge{c[0], c[1], 0, x0, x1, z0, z1})
			}
			if !has(c[0]-1, c[1]) {
				edges = append(edges, boundaryEdge{c[0], c[1], 1, x0, x1, z0, z1})
			}
			if !has(c[0], c[1]+1) {
				edges = append(edges, boundaryEdge{c[0], c[1], 2, x0, x1, z0, z1})
			}
			if !has(c[0], c[1]-1) {
				edges = append(edges, boundaryEdge{c[0], c[1], 3, x0, x1, z0, z1})
			}
		}

		// Wall panels, stone plinth trim, timber sill/top plate, and posts.
		vertexSet := make(map[[2]int]struct{})
		for _, e := range edges {
			vertexSet[[2]int{e.gx, e.gz}] = struct{}{}
			vertexSet[[2]int{e.gx + 1, e.gz}] = struct{}{}
			vertexSet[[2]int{e.gx, e.gz + 1}] = struct{}{}
			vertexSet[[2]int{e.gx + 1, e.gz + 1}] = struct{}{}
			switch e.dir {
			case 0: // +X, wall on x=e.x1
				b.box(e.x1-wallThickness, y0, e.z0, e.x1, wallTop, e.z1, plaster)
				b.box(e.x1-0.01, -0.15, e.z0-0.03, e.x1+0.10, y0+0.04, e.z1+0.03, stoneLight)
				b.box(e.x1-0.17, y0, e.z0-0.04, e.x1+0.06, y0+0.17, e.z1+0.04, timber)
				b.box(e.x1-0.17, wallTop-0.20, e.z0-0.04, e.x1+0.06, wallTop, e.z1+0.04, timberDark)
			case 1: // -X, wall on x=e.x0
				b.box(e.x0, y0, e.z0, e.x0+wallThickness, wallTop, e.z1, plaster)
				b.box(e.x0-0.10, -0.15, e.z0-0.03, e.x0+0.01, y0+0.04, e.z1+0.03, stoneLight)
				b.box(e.x0-0.06, y0, e.z0-0.04, e.x0+0.17, y0+0.17, e.z1+0.04, timber)
				b.box(e.x0-0.06, wallTop-0.20, e.z0-0.04, e.x0+0.17, wallTop, e.z1+0.04, timberDark)
			case 2: // +Z, wall on z=e.z1
				b.box(e.x0, y0, e.z1-wallThickness, e.x1, wallTop, e.z1, plaster)
				b.box(e.x0-0.03, -0.15, e.z1-0.01, e.x1+0.03, y0+0.04, e.z1+0.10, stoneLight)
				b.box(e.x0-0.04, y0, e.z1-0.17, e.x1+0.04, y0+0.17, e.z1+0.06, timber)
				b.box(e.x0-0.04, wallTop-0.20, e.z1-0.17, e.x1+0.04, wallTop, e.z1+0.06, timberDark)
			case 3: // -Z, wall on z=e.z0
				b.box(e.x0, y0, e.z0, e.x1, wallTop, e.z0+wallThickness, plaster)
				b.box(e.x0-0.03, -0.15, e.z0-0.10, e.x1+0.03, y0+0.04, e.z0+0.01, stoneLight)
				b.box(e.x0-0.04, y0, e.z0-0.06, e.x1+0.04, y0+0.17, e.z0+0.17, timber)
				b.box(e.x0-0.04, wallTop-0.20, e.z0-0.06, e.x1+0.04, wallTop, e.z0+0.17, timberDark)
			}
		}
		vertexList := make([][2]int, 0, len(vertexSet))
		for v := range vertexSet {
			vertexList = append(vertexList, v)
		}
		sort.Slice(vertexList, func(i, j int) bool {
			if vertexList[i][1] != vertexList[j][1] {
				return vertexList[i][1] < vertexList[j][1]
			}
			return vertexList[i][0] < vertexList[j][0]
		})
		for _, v := range vertexList {
			x, z := localX(v[0]), localZ(v[1])
			b.box(x-0.085, y0, z-0.085, x+0.085, wallTop, z+0.085, timber)
		}

		edgeCenter := func(e boundaryEdge) float32 {
			if e.dir == 0 || e.dir == 1 {
				return (e.z0 + e.z1) * 0.5
			}
			return (e.x0 + e.x1) * 0.5
		}
		// outwardBox places a box on an exposed wall face. along is the coordinate
		// along the wall; out0/out1 are offsets along the outward normal.
		outwardBox := func(e boundaryEdge, alongCenter, halfAlong, out0, out1, ya, yb float32, col math3d.Vec3) {
			if out1 < out0 {
				out0, out1 = out1, out0
			}
			switch e.dir {
			case 0:
				b.box(e.x1+out0, ya, alongCenter-halfAlong, e.x1+out1, yb, alongCenter+halfAlong, col)
			case 1:
				b.box(e.x0-out1, ya, alongCenter-halfAlong, e.x0-out0, yb, alongCenter+halfAlong, col)
			case 2:
				b.box(alongCenter-halfAlong, ya, e.z1+out0, alongCenter+halfAlong, yb, e.z1+out1, col)
			case 3:
				b.box(alongCenter-halfAlong, ya, e.z0-out1, alongCenter+halfAlong, yb, e.z0-out0, col)
			}
		}

		// Pick one door edge, preferring +Z then -X (the default camera's visible
		// faces), centered on the building where possible.
		doorIdx := -1
		for _, wantDir := range [...]int{2, 1, 3, 0} {
			best := -1
			bestDist := float32(1e9)
			for i, e := range edges {
				if e.dir != wantDir {
					continue
				}
				d := abs32F(edgeCenter(e))
				if d < bestDist {
					bestDist, best = d, i
				}
			}
			if best >= 0 {
				doorIdx = best
				break
			}
		}
		if doorIdx >= 0 {
			e := edges[doorIdx]
			c := edgeCenter(e)
			doorW, doorH := float32(0.86), float32(1.74)
			outwardBox(e, c, doorW*0.5, 0.015, 0.075, y0, y0+doorH, doorCol)
			outwardBox(e, c-0.11, 0.025, 0.065, 0.09, y0+0.06, y0+doorH-0.06, doorDark)
			outwardBox(e, c+0.11, 0.025, 0.065, 0.09, y0+0.06, y0+doorH-0.06, doorDark)
			// Jambs and lintel.
			outwardBox(e, c-doorW*0.5-0.05, 0.05, -0.02, 0.10, y0, y0+doorH+0.10, timberDark)
			outwardBox(e, c+doorW*0.5+0.05, 0.05, -0.02, 0.10, y0, y0+doorH+0.10, timberDark)
			outwardBox(e, c, doorW*0.5+0.11, -0.02, 0.11, y0+doorH, y0+doorH+0.14, timberDark)
			// Brass handle.
			outwardBox(e, c+doorW*0.5-0.15, 0.03, 0.07, 0.11, y0+0.86, y0+0.95, brass)
			// Stone step outside.
			outwardBox(e, c, doorW*0.62, 0.06, 0.62, -0.12, y0+0.01, stoneLight)
		}

		// Windows on exposed faces, preferring +Z and -X, capped to avoid clutter.
		windows := 0
		addWindow := func(e boundaryEdge) {
			if windows >= 10 {
				return
			}
			c := edgeCenter(e)
			w, h := float32(0.58), float32(0.60)
			ys := y0 + 0.98
			outwardBox(e, c, w*0.5, 0.015, 0.055, ys, ys+h, pane)
			outwardBox(e, c-w*0.14, w*0.16, 0.05, 0.07, ys+h*0.40, ys+h*0.82, paneGlint)
			// Frame.
			t := float32(0.07)
			outwardBox(e, c-w*0.5-t*0.5, t*0.5, -0.01, 0.09, ys-t, ys+h+t, timberDark)
			outwardBox(e, c+w*0.5+t*0.5, t*0.5, -0.01, 0.09, ys-t, ys+h+t, timberDark)
			outwardBox(e, c, w*0.5+t+0.04, -0.01, 0.11, ys-t, ys, timber)
			outwardBox(e, c, w*0.5+t+0.03, -0.01, 0.10, ys+h, ys+h+t, timber)
			// Cross mullions.
			outwardBox(e, c, 0.022, 0.04, 0.08, ys, ys+h, timberDark)
			outwardBox(e, c, w*0.5, 0.04, 0.08, ys+h*0.5-0.022, ys+h*0.5+0.022, timberDark)
			windows++
		}
		for pass := 0; pass < 2; pass++ {
			for i, e := range edges {
				if i == doorIdx {
					continue
				}
				if pass == 0 {
					if e.dir == 2 || e.dir == 1 {
						addWindow(e)
					}
				} else if e.dir == 3 || e.dir == 0 {
					// Keep back/opposite faces sparse: alternate cells only.
					if (e.gx+e.gz)%2 == 0 {
						addWindow(e)
					}
				}
			}
		}
	}

	// Hollow roof: partition cells into wings and give each a hipped thatch roof.
	rects := decomposeCottageCells(norm, cols, rows)
	roofColor := func(seed int, i, j int, base math3d.Vec3) math3d.Vec3 {
		h := mapgenHash(uint64(seed*131+i*977+j*53) + 0x7a11)
		c := base
		if h < 0.40 {
			c = thatchLight
		} else if h > 0.70 {
			c = thatchDark
		}
		return shadeLin(c, 0.89+0.19*mapgenHash(uint64(seed*31+i*41+j*29)+0x339))
	}
	lerpF := func(a, b, t float32) float32 { return a + (b-a)*t }
	addTopQuad := func(p0, p1, p2, p3 math3d.Vec3, col math3d.Vec3) {
		b.quadHint(p0, p1, p2, p3, math3d.Vec3Up(), col)
		down := math3d.Vec3{Y: -0.22}
		b.quadRaw(p0.Add(down), p1.Add(down), p2.Add(down), p3.Add(down), math3d.Vec3{Y: -1}, thatchUnder)
	}
	addTopTri := func(p0, p1, p2 math3d.Vec3, hint math3d.Vec3, col math3d.Vec3) {
		b.triHint(p0, p1, p2, hint, col)
		down := math3d.Vec3{Y: -0.22}
		b.triRaw(p0.Add(down), p1.Add(down), p2.Add(down), math3d.Vec3{Y: -1}, thatchUnder)
	}
	addEaveFascia := func(p0, p1 math3d.Vec3, hint math3d.Vec3, col math3d.Vec3) {
		q0 := p0
		q1 := p1
		q2 := math3d.Vec3{X: p1.X, Y: p1.Y - 0.22, Z: p1.Z}
		q3 := math3d.Vec3{X: p0.X, Y: p0.Y - 0.22, Z: p0.Z}
		b.quadHint(q0, q1, q2, q3, hint, col)
	}
	for wi, r := range rects {
		s := makeWingSpec(r, cols, rows, wallTop)
		nFront := maxInt(2, int(math.Round(float64((s.ex1-s.ex0)/1.35))))
		nSide := maxInt(2, int(math.Round(float64((s.ez1-s.ez0)/1.35))))
		fasciaHatch := func(base float32, i int) math3d.Vec3 {
			return shadeLin(thatchDark, base+0.10*mapgenHash(uint64(wi*97+i*13)+0x5a))
		}
		apex := math3d.Vec3{X: s.cx, Y: s.ridgeY, Z: s.cz}
		if s.ridgeX {
			r0 := math3d.Vec3{X: s.exA, Y: s.ridgeY, Z: s.cz}
			r1 := math3d.Vec3{X: s.exB, Y: s.ridgeY, Z: s.cz}
			corners := [4]math3d.Vec3{
				{X: s.ex0, Y: s.eaveY, Z: s.ez0}, {X: s.ex1, Y: s.eaveY, Z: s.ez0},
				{X: s.ex1, Y: s.eaveY, Z: s.ez1}, {X: s.ex0, Y: s.eaveY, Z: s.ez1},
			}
			if s.ridgeLen > 0.02 {
				// Front (+Z) and back (-Z) trapezoids split into strips.
				for k := 0; k < nFront; k++ {
					u0, u1 := float32(k)/float32(nFront), float32(k+1)/float32(nFront)
					col := roofColor(wi, k, 0, thatch)
					// front: ridge at z=cz -> eave z=ez1
					rp0 := math3d.Vec3{X: lerpF(r0.X, r1.X, u0), Y: s.ridgeY, Z: s.cz}
					rp1 := math3d.Vec3{X: lerpF(r0.X, r1.X, u1), Y: s.ridgeY, Z: s.cz}
					ep1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez1}
					ep0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez1}
					addTopQuad(rp0, rp1, ep1, ep0, col)
					// back
					bp1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez0}
					bp0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez0}
					addTopQuad(rp1, rp0, bp0, bp1, roofColor(wi, k, 1, thatch))
				}
				// Hip ends.
				addTopTri(r1, corners[2], corners[1], math3d.Vec3{X: 1}, roofColor(wi, 0, 2, thatch))
				addTopTri(r0, corners[0], corners[3], math3d.Vec3{X: -1}, roofColor(wi, 0, 3, thatch))
				// Hip edge fascia closes the roof thickness on diagonals.
				addEaveFascia(r1, corners[2], math3d.Vec3{X: 1, Z: 0.4}, thatchDark)
				addEaveFascia(r1, corners[1], math3d.Vec3{X: 1, Z: -0.4}, thatchDark)
				addEaveFascia(r0, corners[3], math3d.Vec3{X: -1, Z: 0.4}, thatchDark)
				addEaveFascia(r0, corners[0], math3d.Vec3{X: -1, Z: -0.4}, thatchDark)
			} else {
				// Pyramid: 4 triangular faces from the apex.
				for k := 0; k < nFront; k++ {
					u0, u1 := float32(k)/float32(nFront), float32(k+1)/float32(nFront)
					ep0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez1}
					ep1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez1}
					addTopTri(apex, ep0, ep1, math3d.Vec3{Y: 1, Z: 1}, roofColor(wi, k, 0, thatch))
					bp0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez0}
					bp1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez0}
					addTopTri(apex, bp1, bp0, math3d.Vec3{Y: 1, Z: -1}, roofColor(wi, k, 1, thatch))
				}
				addTopTri(apex, corners[2], corners[1], math3d.Vec3{X: 1, Y: 0.4}, roofColor(wi, 0, 2, thatch))
				addTopTri(apex, corners[0], corners[3], math3d.Vec3{X: -1, Y: 0.4}, roofColor(wi, 0, 3, thatch))
				addEaveFascia(apex, corners[2], math3d.Vec3{X: 1}, thatchDark)
				addEaveFascia(apex, corners[1], math3d.Vec3{X: 1}, thatchDark)
				addEaveFascia(apex, corners[0], math3d.Vec3{X: -1}, thatchDark)
				addEaveFascia(apex, corners[3], math3d.Vec3{X: -1}, thatchDark)
			}
			// Eave fascia around the overhang rectangle.
			for k := 0; k < nFront; k++ {
				u0, u1 := float32(k)/float32(nFront), float32(k+1)/float32(nFront)
				a0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez1}
				a1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez1}
				addEaveFascia(a0, a1, math3d.Vec3{Z: 1}, fasciaHatch(0.93, k))
				b0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez0}
				b1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez0}
				addEaveFascia(b0, b1, math3d.Vec3{Z: -1}, fasciaHatch(0.88, k+17))
			}
			for k := 0; k < nSide; k++ {
				u0, u1 := float32(k)/float32(nSide), float32(k+1)/float32(nSide)
				a0 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
				a1 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
				addEaveFascia(a0, a1, math3d.Vec3{X: 1}, fasciaHatch(0.92, k+33))
				b0 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
				b1 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
				addEaveFascia(b0, b1, math3d.Vec3{X: -1}, fasciaHatch(0.87, k+51))
			}
		} else {
			// Ridge along Z: symmetric to ridgeX with axes swapped.
			r0 := math3d.Vec3{X: s.cx, Y: s.ridgeY, Z: s.ezA}
			r1 := math3d.Vec3{X: s.cx, Y: s.ridgeY, Z: s.ezB}
			corners := [4]math3d.Vec3{
				{X: s.ex0, Y: s.eaveY, Z: s.ez0}, {X: s.ex1, Y: s.eaveY, Z: s.ez0},
				{X: s.ex1, Y: s.eaveY, Z: s.ez1}, {X: s.ex0, Y: s.eaveY, Z: s.ez1},
			}
			if s.ridgeLen > 0.02 {
				for k := 0; k < nSide; k++ {
					u0, u1 := float32(k)/float32(nSide), float32(k+1)/float32(nSide)
					rp0 := math3d.Vec3{X: s.cx, Y: s.ridgeY, Z: lerpF(r0.Z, r1.Z, u0)}
					rp1 := math3d.Vec3{X: s.cx, Y: s.ridgeY, Z: lerpF(r0.Z, r1.Z, u1)}
					// +X face
					ep0 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
					ep1 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
					addTopQuad(rp0, rp1, ep1, ep0, roofColor(wi, k, 0, thatch))
					// -X face
					wp0 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
					wp1 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
					addTopQuad(rp1, rp0, wp0, wp1, roofColor(wi, k, 1, thatch))
				}
				addTopTri(r1, corners[2], corners[1], math3d.Vec3{Z: 1}, roofColor(wi, 0, 2, thatch))
				addTopTri(r0, corners[0], corners[3], math3d.Vec3{Z: -1}, roofColor(wi, 0, 3, thatch))
				addEaveFascia(r1, corners[2], math3d.Vec3{X: -0.4, Z: 1}, thatchDark)
				addEaveFascia(r1, corners[1], math3d.Vec3{X: 0.4, Z: 1}, thatchDark)
				addEaveFascia(r0, corners[3], math3d.Vec3{X: -0.4, Z: -1}, thatchDark)
				addEaveFascia(r0, corners[0], math3d.Vec3{X: 0.4, Z: -1}, thatchDark)
			} else {
				for k := 0; k < nSide; k++ {
					u0, u1 := float32(k)/float32(nSide), float32(k+1)/float32(nSide)
					ep0 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
					ep1 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
					addTopTri(apex, ep0, ep1, math3d.Vec3{X: 1, Y: 0.4}, roofColor(wi, k, 0, thatch))
					wp0 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
					wp1 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
					addTopTri(apex, wp1, wp0, math3d.Vec3{X: -1, Y: 0.4}, roofColor(wi, k, 1, thatch))
				}
				addTopTri(apex, corners[2], corners[1], math3d.Vec3{Z: 1, Y: 0.4}, roofColor(wi, 0, 2, thatch))
				addTopTri(apex, corners[0], corners[3], math3d.Vec3{Z: -1, Y: 0.4}, roofColor(wi, 0, 3, thatch))
				addEaveFascia(apex, corners[2], math3d.Vec3{Z: 1}, thatchDark)
				addEaveFascia(apex, corners[1], math3d.Vec3{Z: 1}, thatchDark)
				addEaveFascia(apex, corners[0], math3d.Vec3{Z: -1}, thatchDark)
				addEaveFascia(apex, corners[3], math3d.Vec3{Z: -1}, thatchDark)
			}
			for k := 0; k < nSide; k++ {
				u0, u1 := float32(k)/float32(nSide), float32(k+1)/float32(nSide)
				a0 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
				a1 := math3d.Vec3{X: s.ex1, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
				addEaveFascia(a0, a1, math3d.Vec3{X: 1}, fasciaHatch(0.93, k))
				b0 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u0)}
				b1 := math3d.Vec3{X: s.ex0, Y: s.eaveY, Z: lerpF(s.ez0, s.ez1, u1)}
				addEaveFascia(b0, b1, math3d.Vec3{X: -1}, fasciaHatch(0.88, k+17))
			}
			for k := 0; k < nFront; k++ {
				u0, u1 := float32(k)/float32(nFront), float32(k+1)/float32(nFront)
				a0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez1}
				a1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez1}
				addEaveFascia(a0, a1, math3d.Vec3{Z: 1}, fasciaHatch(0.92, k+33))
				b0 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u0), Y: s.eaveY, Z: s.ez0}
				b1 := math3d.Vec3{X: lerpF(s.ex0, s.ex1, u1), Y: s.eaveY, Z: s.ez0}
				addEaveFascia(b0, b1, math3d.Vec3{Z: -1}, fasciaHatch(0.87, k+51))
			}
		}

		// Ridge cap along the ridge (or a small apex cap for a pyramid).
		capHalf := float32(0.34)
		capH := float32(0.16)
		capY := func(off float32) float32 {
			t := 1 - abs32F(off)/capHalf
			if t < 0 {
				t = 0
			}
			return s.ridgeY - 0.03 + capH*t
		}
		if s.ridgeLen > 0.02 {
			prof := []float32{-capHalf, -capHalf * 0.45, 0, capHalf * 0.45, capHalf}
			nCap := maxInt(2, int(math.Round(float64(s.ridgeLen/1.1))))
			if s.ridgeX {
				for k := 0; k < nCap; k++ {
					u0 := s.exA - 0.05 + (s.ridgeLen+0.10)*float32(k)/float32(nCap)
					u1 := s.exA - 0.05 + (s.ridgeLen+0.10)*float32(k+1)/float32(nCap)
					for i := 0; i+1 < len(prof); i++ {
						z0, z1 := s.cz+prof[i], s.cz+prof[i+1]
						p0 := math3d.Vec3{X: u0, Y: capY(prof[i]), Z: z0}
						p1 := math3d.Vec3{X: u1, Y: capY(prof[i]), Z: z0}
						p2 := math3d.Vec3{X: u1, Y: capY(prof[i+1]), Z: z1}
						p3 := math3d.Vec3{X: u0, Y: capY(prof[i+1]), Z: z1}
						col := shadeLin(thatchLight, 0.84+0.22*mapgenHash(uint64(wi*53+k*17+i*7)+0x551))
						if i == 2 {
							col = shadeLin(thatch, 0.95)
						}
						b.quadHint(p0, p1, p2, p3, math3d.Vec3Up(), col)
					}
				}
			} else {
				for k := 0; k < nCap; k++ {
					u0 := s.ezA - 0.05 + (s.ridgeLen+0.10)*float32(k)/float32(nCap)
					u1 := s.ezA - 0.05 + (s.ridgeLen+0.10)*float32(k+1)/float32(nCap)
					for i := 0; i+1 < len(prof); i++ {
						x0, x1 := s.cx+prof[i], s.cx+prof[i+1]
						p0 := math3d.Vec3{X: x0, Y: capY(prof[i]), Z: u0}
						p1 := math3d.Vec3{X: x1, Y: capY(prof[i+1]), Z: u0}
						p2 := math3d.Vec3{X: x1, Y: capY(prof[i+1]), Z: u1}
						p3 := math3d.Vec3{X: x0, Y: capY(prof[i]), Z: u1}
						col := shadeLin(thatchLight, 0.84+0.22*mapgenHash(uint64(wi*53+k*17+i*7)+0x551))
						if i == 2 {
							col = shadeLin(thatch, 0.95)
						}
						b.quadHint(p0, p1, p2, p3, math3d.Vec3Up(), col)
					}
				}
			}
		} else {
			base := [4]math3d.Vec3{
				{X: s.cx - 0.30, Y: s.ridgeY - 0.03, Z: s.cz - 0.30},
				{X: s.cx + 0.30, Y: s.ridgeY - 0.03, Z: s.cz - 0.30},
				{X: s.cx + 0.30, Y: s.ridgeY - 0.03, Z: s.cz + 0.30},
				{X: s.cx - 0.30, Y: s.ridgeY - 0.03, Z: s.cz + 0.30},
			}
			apexCap := math3d.Vec3{X: s.cx, Y: s.ridgeY + 0.15, Z: s.cz}
			for i := 0; i < 4; i++ {
				b.triHint(apexCap, base[i], base[(i+1)%4], math3d.Vec3Up(), thatchLight)
			}
		}
	}

	// Stone chimney on the largest/first roof wing.
	if len(rects) > 0 {
		main := makeWingSpec(rects[0], cols, rows, wallTop)
		for _, r := range rects[1:] {
			s := makeWingSpec(r, cols, rows, wallTop)
			if s.w*s.d > main.w*main.d {
				main = s
			}
		}
		var chimX, chimZ float32
		if main.ridgeX {
			u := main.cx
			if main.ridgeLen > 0.4 {
				u = lerpF(main.exA, main.exB, 0.78)
			}
			chimX, chimZ = u, main.cz-0.16
		} else {
			u := main.cz
			if main.ridgeLen > 0.4 {
				u = lerpF(main.ezA, main.ezB, 0.78)
			}
			chimX, chimZ = main.cx-0.16, u
		}
		top := main.ridgeY + 0.34
		bot := main.ridgeY - 0.95
		cw := float32(0.22)
		b.box(chimX-cw, bot, chimZ-cw, chimX+cw, top, chimZ+cw, stone)
		b.box(chimX-cw-0.05, top, chimZ-cw-0.05, chimX+cw+0.05, top+0.11, chimZ+cw+0.05, stoneLight)
		b.box(chimX-cw*0.55, top+0.11, chimZ-cw*0.55, chimX+cw*0.55, top+0.13, chimZ+cw*0.55, timberDark)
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
