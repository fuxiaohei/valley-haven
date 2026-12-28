package mesh

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// This file holds the small, reusable low-poly construction primitives shared
// by characters, items, sample buildings and later 0.3.x asset meshes. All
// helpers append flat-shaded geometry with vertex alpha 0 (baked colour, no
// instance tint / material tag). Callers that need a material tag can still
// adjust vertices after the helper returns.

func color4(c math3d.Vec3) math3d.Vec4 {
	return math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0}
}

func shadeColor(c math3d.Vec3, k float32) math3d.Vec3 {
	return math3d.Vec3{X: c.X * k, Y: c.Y * k, Z: c.Z * k}
}

func finiteColor(c math3d.Vec3) bool {
	return isFiniteFloat(c.X) && isFiniteFloat(c.Y) && isFiniteFloat(c.Z)
}

func appendQuadNormal(b *PropMesh, p0, p1, p2, p3, n, c math3d.Vec3) {
	if b == nil || !finiteColor(c) {
		return
	}
	geo := p1.Sub(p0).Cross(p2.Sub(p0))
	if geo.Dot(geo) < 1e-12 {
		geo = p2.Sub(p0).Cross(p3.Sub(p0))
	}
	if geo.Dot(geo) < 1e-12 {
		return
	}
	if n.Dot(n) < 1e-12 {
		n = geo
	}
	n = n.Norm()
	col := color4(c)
	base := uint32(len(b.Vertices))
	b.Vertices = append(b.Vertices,
		PropVertex{Pos: p0, Normal: n, Color: col},
		PropVertex{Pos: p1, Normal: n, Color: col},
		PropVertex{Pos: p2, Normal: n, Color: col},
		PropVertex{Pos: p3, Normal: n, Color: col},
	)
	b.Indices = append(b.Indices, base, base+1, base+2, base, base+2, base+3)
}

// AppendQuad appends a flat-shaded quad (two triangles) with an explicit
// normal. Degenerate quads are skipped.
func AppendQuad(b *PropMesh, p0, p1, p2, p3, normal, color math3d.Vec3) {
	appendQuadNormal(b, p0, p1, p2, p3, normal, color)
}

// AppendBox appends an axis-aligned box between min and max with subtle baked
// face shading so small forms read under flat ambient light. Bounds are
// normalized; zero-volume boxes are skipped.
func AppendBox(b *PropMesh, min, max, color math3d.Vec3) {
	if b == nil || !finiteColor(color) {
		return
	}
	x0, x1 := min.X, max.X
	y0, y1 := min.Y, max.Y
	z0, z1 := min.Z, max.Z
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	if z1 < z0 {
		z0, z1 = z1, z0
	}
	if x1 == x0 || y1 == y0 || z1 == z0 {
		return
	}
	top := shadeColor(color, 1.04)
	front := color
	back := shadeColor(color, 0.88)
	right := shadeColor(color, 0.96)
	left := shadeColor(color, 0.91)
	bottom := shadeColor(color, 0.72)
	appendQuadNormal(b,
		math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0},
		math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1},
		math3d.Vec3Up(), top)
	appendQuadNormal(b,
		math3d.Vec3{X: x0, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y0, Z: z1},
		math3d.Vec3{X: x1, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z1},
		math3d.Vec3{Z: 1}, front)
	appendQuadNormal(b,
		math3d.Vec3{X: x1, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y0, Z: z0},
		math3d.Vec3{X: x0, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z0},
		math3d.Vec3{Z: -1}, back)
	appendQuadNormal(b,
		math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x1, Y: y0, Z: z0},
		math3d.Vec3{X: x1, Y: y1, Z: z0}, math3d.Vec3{X: x1, Y: y1, Z: z1},
		math3d.Vec3{X: 1}, right)
	appendQuadNormal(b,
		math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x0, Y: y0, Z: z1},
		math3d.Vec3{X: x0, Y: y1, Z: z1}, math3d.Vec3{X: x0, Y: y1, Z: z0},
		math3d.Vec3{X: -1}, left)
	appendQuadNormal(b,
		math3d.Vec3{X: x0, Y: y0, Z: z0}, math3d.Vec3{X: x1, Y: y0, Z: z0},
		math3d.Vec3{X: x1, Y: y0, Z: z1}, math3d.Vec3{X: x0, Y: y0, Z: z1},
		math3d.Vec3{X: 0, Y: -1, Z: 0}, bottom)
}

// AppendRoofPanel appends a thin solid slab whose top face is the quad
// p0→p1→p2→p3 and whose bottom face is offset by -normal*thickness. The
// top face normal is derived from the winding; ordering the points so the
// normal points up/outward is the caller's responsibility. Degenerate faces
// are skipped; thickness <= 0 emits the top face only.
func AppendRoofPanel(b *PropMesh, p0, p1, p2, p3 math3d.Vec3, thickness float32, color math3d.Vec3) {
	if b == nil || !finiteColor(color) {
		return
	}
	n := p1.Sub(p0).Cross(p2.Sub(p0))
	if n.Dot(n) < 1e-12 {
		n = p2.Sub(p0).Cross(p3.Sub(p0))
	}
	if n.Dot(n) < 1e-12 {
		return
	}
	n = n.Norm()
	if thickness <= 0 || !isFiniteFloat(thickness) {
		appendQuadNormal(b, p0, p1, p2, p3, n, color)
		return
	}
	offset := n.Scale(thickness)
	q0, q1, q2, q3 := p0.Sub(offset), p1.Sub(offset), p2.Sub(offset), p3.Sub(offset)
	appendQuadNormal(b, p0, p1, p2, p3, n, shadeColor(color, 1.04))
	appendQuadNormal(b, q3, q2, q1, q0, n.Neg(), shadeColor(color, 0.78))
	top := [4]math3d.Vec3{p0, p1, p2, p3}
	bot := [4]math3d.Vec3{q0, q1, q2, q3}
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		e := top[j].Sub(top[i])
		sideN := e.Cross(n)
		if sideN.Dot(sideN) < 1e-12 {
			continue
		}
		appendQuadNormal(b, top[i], top[j], bot[j], bot[i], sideN, shadeColor(color, 0.90))
	}
}

func isFiniteFloat(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func prismBasis(axis math3d.Vec3) (u, v math3d.Vec3, ok bool) {
	if axis.Dot(axis) < 1e-12 {
		return math3d.Vec3{}, math3d.Vec3{}, false
	}
	axis = axis.Norm()
	ref := math3d.Vec3{Z: 1}
	if Abs32(axis.Z) > 0.92 {
		ref = math3d.Vec3{X: 1}
	}
	u = axis.Cross(ref)
	if u.Dot(u) < 1e-12 {
		return math3d.Vec3{}, math3d.Vec3{}, false
	}
	u = u.Norm()
	v = axis.Cross(u)
	if v.Dot(v) < 1e-12 {
		return math3d.Vec3{}, math3d.Vec3{}, false
	}
	v = v.Norm()
	return u, v, true
}

func radialDir(u, v math3d.Vec3, i, sides int) math3d.Vec3 {
	a := float32(i) / float32(sides) * 2 * math.Pi
	return u.Scale(float32(math.Cos(float64(a)))).Add(v.Scale(float32(math.Sin(float64(a)))))
}

func appendDiskCap(b *PropMesh, center, axis math3d.Vec3, radius float32, sides int, color math3d.Vec3) {
	if radius <= 1e-5 {
		return
	}
	u, v, ok := prismBasis(axis)
	if !ok {
		return
	}
	n := axis.Norm()
	col := color4(color)
	base := uint32(len(b.Vertices))
	b.Vertices = append(b.Vertices, PropVertex{Pos: center, Normal: n, Color: col})
	for i := 0; i < sides; i++ {
		d := radialDir(u, v, i, sides)
		b.Vertices = append(b.Vertices, PropVertex{Pos: center.Add(d.Scale(radius)), Normal: n, Color: col})
	}
	for i := 0; i < sides; i++ {
		a := base + 1 + uint32(i)
		c := base + 1 + uint32((i+1)%sides)
		b.Indices = append(b.Indices, base, a, c)
	}
}

// AppendTaperedPrism appends a faceted closed prism between from and to with
// bottom radius r0 and top radius r1. Sides below 3 are raised to 3; a radius
// of zero on either end produces a point/cone without that end cap. The axis
// direction defines the outward normals; zero-length or non-finite input is
// skipped.
func AppendTaperedPrism(b *PropMesh, from, to math3d.Vec3, r0, r1 float32, sides int, color math3d.Vec3) {
	if b == nil {
		return
	}
	if sides < 3 {
		sides = 3
	}
	if !from.IsFinite() || !to.IsFinite() || !isFiniteFloat(r0) || !isFiniteFloat(r1) || r0 < 0 || r1 < 0 || !finiteColor(color) {
		return
	}
	axis := to.Sub(from)
	if axis.Dot(axis) < 1e-10 {
		return
	}
	axis = axis.Norm()
	u, v, ok := prismBasis(axis)
	if !ok {
		return
	}
	dirs := make([]math3d.Vec3, sides)
	for i := 0; i < sides; i++ {
		dirs[i] = radialDir(u, v, i, sides)
	}
	// Side faces: flat normals and slightly varied shading keep low-poly
	// silhouettes readable without smooth-normal blur.
	for i := 0; i < sides; i++ {
		j := (i + 1) % sides
		d0, d1 := dirs[i], dirs[j]
		a0 := from.Add(d0.Scale(r0))
		a1 := from.Add(d1.Scale(r0))
		b0 := to.Add(d0.Scale(r1))
		b1 := to.Add(d1.Scale(r1))
		var n math3d.Vec3
		if r0 > 1e-6 && r1 > 1e-6 {
			n = a1.Sub(a0).Cross(b0.Sub(a0))
			if n.Dot(n) < 1e-12 {
				n = d0.Add(d1)
			}
		} else {
			n = d0.Add(d1)
		}
		if n.Dot(n) < 1e-12 {
			continue
		}
		hint := d0.Add(d1)
		if n.Dot(hint) < 0 {
			n = n.Neg()
		}
		n = n.Norm()
		shade := float32(0.94)
		if i%2 == 1 {
			shade = 0.90
		}
		sideCol := shadeColor(color, shade)
		// Emit two triangles per side; using appendQuadNormal keeps one
		// consistent face normal for the quad.
		if r1 <= 1e-6 {
			// Cone side is a triangle (bottom quad degenerates to one top point).
			col := color4(sideCol)
			base := uint32(len(b.Vertices))
			b.Vertices = append(b.Vertices,
				PropVertex{Pos: a0, Normal: n, Color: col},
				PropVertex{Pos: a1, Normal: n, Color: col},
				PropVertex{Pos: to, Normal: n, Color: col},
			)
			b.Indices = append(b.Indices, base, base+1, base+2)
		} else if r0 <= 1e-6 {
			col := color4(sideCol)
			base := uint32(len(b.Vertices))
			b.Vertices = append(b.Vertices,
				PropVertex{Pos: from, Normal: n, Color: col},
				PropVertex{Pos: b1, Normal: n, Color: col},
				PropVertex{Pos: b0, Normal: n, Color: col},
			)
			b.Indices = append(b.Indices, base, base+1, base+2)
		} else {
			appendQuadNormal(b, a0, a1, b1, b0, n, sideCol)
		}
	}
	// Bottom cap faces -axis and lives at `from`; top cap faces +axis at `to`.
	appendDiskCap(b, from, axis.Neg(), r0, sides, shadeColor(color, 0.78))
	appendDiskCap(b, to, axis, r1, sides, shadeColor(color, 1.04))
}

// AppendCylinder appends a closed low-poly cylinder with equal radii at both
// ends.
func AppendCylinder(b *PropMesh, from, to math3d.Vec3, radius float32, sides int, color math3d.Vec3) {
	AppendTaperedPrism(b, from, to, radius, radius, sides, color)
}

// AppendCone appends a vertical cone rising from base along +Y by height.
func AppendCone(b *PropMesh, base math3d.Vec3, height, radius float32, sides int, color math3d.Vec3) {
	if !base.IsFinite() || !isFiniteFloat(height) || !isFiniteFloat(radius) || height == 0 || !finiteColor(color) {
		return
	}
	AppendTaperedPrism(b, base, base.Add(math3d.Vec3{X: 0, Y: height, Z: 0}), radius, 0, sides, color)
}
