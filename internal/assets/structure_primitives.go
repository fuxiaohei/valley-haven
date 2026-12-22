package assets

import "github.com/nsgo-dev/nsgo-game/pkg/math3d"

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
