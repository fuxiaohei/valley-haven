package preview

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// appendNeedle adds one minimal low-poly conifer needle: a folded kite with
// two triangles (root, two flanks, pointed tip). Used in dense fans it keeps
// pine/spruce silhouettes feathery without the triangle cost of full leaves.
func appendNeedle(m *mesh.PropMesh, root, dir, face math3d.Vec3, length, halfWidth, light float32, base, tip math3d.Vec3, seed uint64) {
	hz := func(k uint64) float32 { return mesh.Hash(seed ^ (k * 0x9e3779b97f4a7c15)) }
	fd := safeNorm(dir, up())
	f := face.Sub(fd.Scale(face.Dot(fd)))
	f = safeNorm(f, up())
	if f.Dot(up()) < 0.22 {
		f = safeNorm(f.Add(up().Scale(0.55)), up())
	}
	side := safeNorm(f.Cross(fd), radial(0))
	length *= 0.84 + 0.30*hz(1)
	hw := halfWidth * (0.84 + 0.30*hz(2))
	mid := root.Add(fd.Scale(length * (0.42 + 0.08*hz(3))))
	tipPos := root.Add(fd.Scale(length)).Add(f.Scale(-length * 0.03 * hz(4)))
	left := mid.Sub(side.Scale(hw))
	right := mid.Add(side.Scale(hw))
	nRoot := safeNorm(f.Add(fd.Scale(0.05)), up())
	nL := safeNorm(f.Scale(0.86).Sub(side.Scale(0.36)).Add(fd.Scale(0.10)), up())
	nR := safeNorm(f.Scale(0.86).Add(side.Scale(0.36)).Add(fd.Scale(0.10)), up())
	nTip := safeNorm(f.Scale(0.72).Add(fd.Scale(0.38)), up())
	shade := light * (0.86 + 0.26*hz(5))
	col := func(k, bright float32) math3d.Vec4 {
		c := lerp3(base, tip, smooth01(k))
		b := bright * shade
		return math3d.Vec4{X: c.X * b, Y: c.Y * b, Z: c.Z * b, W: 1}
	}
	idx := uint32(len(m.Vertices))
	m.Vertices = append(m.Vertices,
		mesh.PropVertex{Pos: root, Normal: nRoot, Color: col(0.08, 0.62)},
		mesh.PropVertex{Pos: left, Normal: nL, Color: col(0.48, 0.92)},
		mesh.PropVertex{Pos: right, Normal: nR, Color: col(0.48, 0.92)},
		mesh.PropVertex{Pos: tipPos, Normal: nTip, Color: col(0.98, 1.12)},
	)
	m.Indices = append(m.Indices, idx, idx+1, idx+3, idx, idx+3, idx+2)
}

// appendConiferLeaf adds one downward/outward conifer leaf with a raised
// midrib (four triangles). Conifer tiers scatter many of these over a dark
// low-poly skirt so the silhouette keeps the old downward-stacked bough
// orientation while each edge is made from detailed leaves.
func appendConiferLeaf(m *mesh.PropMesh, root, dir, face math3d.Vec3, length, halfWidth, light float32, base, tip math3d.Vec3, seed uint64) {
	hz := func(k uint64) float32 { return mesh.Hash(seed ^ (k * 0x9e3779b97f4a7c15)) }
	fd := safeNorm(dir, up())
	f := face.Sub(fd.Scale(face.Dot(fd)))
	f = safeNorm(f, up())
	if f.Dot(up()) < 0.25 {
		f = safeNorm(f.Add(up().Scale(0.55)), up())
	}
	side := safeNorm(f.Cross(fd), radial(0))
	length *= 0.86 + 0.28*hz(1)
	hw := halfWidth * (0.86 + 0.28*hz(2))
	mid := root.Add(fd.Scale(length * (0.42 + 0.08*hz(3)))).Add(f.Scale(length * 0.035))
	ridge := hw * 0.30
	tipPos := root.Add(fd.Scale(length)).Add(f.Scale(-length * 0.035 * hz(4)))
	nRoot := safeNorm(f.Add(fd.Scale(0.06)), up())
	nL := safeNorm(f.Scale(0.90).Sub(side.Scale(0.38)).Add(fd.Scale(0.10)), up())
	nC := safeNorm(f.Scale(0.96).Add(fd.Scale(0.08)), up())
	nR := safeNorm(f.Scale(0.90).Add(side.Scale(0.38)).Add(fd.Scale(0.10)), up())
	nTip := safeNorm(f.Scale(0.74).Add(fd.Scale(0.40)), up())
	shade := light * (0.88 + 0.22*hz(5))
	col := func(k, bright float32) math3d.Vec4 {
		c := lerp3(base, tip, smooth01(k))
		b := bright * shade
		return math3d.Vec4{X: c.X * b, Y: c.Y * b, Z: c.Z * b, W: 1}
	}
	idx := uint32(len(m.Vertices))
	m.Vertices = append(m.Vertices,
		mesh.PropVertex{Pos: root, Normal: nRoot, Color: col(0.06, 0.64)},
		mesh.PropVertex{Pos: mid.Sub(side.Scale(hw)).Sub(f.Scale(ridge * 0.35)), Normal: nL, Color: col(0.46, 0.90)},
		mesh.PropVertex{Pos: mid.Add(f.Scale(ridge)), Normal: nC, Color: col(0.46, 1.08)},
		mesh.PropVertex{Pos: mid.Add(side.Scale(hw)).Sub(f.Scale(ridge * 0.35)), Normal: nR, Color: col(0.46, 0.90)},
		mesh.PropVertex{Pos: tipPos, Normal: nTip, Color: col(0.98, 1.12)},
	)
	m.Indices = append(m.Indices,
		idx, idx+1, idx+2, idx, idx+2, idx+3,
		idx+1, idx+4, idx+2, idx+2, idx+4, idx+3,
	)
}
