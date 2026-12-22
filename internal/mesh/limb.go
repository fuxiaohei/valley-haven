package mesh

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// AppendLimb adds an angled tapered prism between two points, used for trunk
// forks and visible lower branches. Vertex color alpha stays 0 so the wood
// keeps its baked brown color instead of taking the foliage instance tint.
func AppendLimb(b *PropMesh, from, to math3d.Vec3, r0, r1 float32, sides int, baseColor math3d.Vec3) {
	axis := to.Sub(from)
	if axis.Dot(axis) < 1e-8 {
		return
	}
	axis = axis.Norm()
	ref := math3d.Vec3{Z: 1}
	if Abs32(axis.Z) > 0.92 {
		ref = math3d.Vec3{X: 1}
	}
	u := axis.Cross(ref).Norm()
	v := axis.Cross(u).Norm()
	base := uint32(len(b.Vertices))
	for i := 0; i <= sides; i++ {
		a := float32(i) / float32(sides) * 2 * math.Pi
		cs, sn := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		dir := u.Scale(cs).Add(v.Scale(sn))
		n := dir
		b.Vertices = append(b.Vertices,
			PropVertex{
				Pos:    from.Add(dir.Scale(r0)),
				Normal: n,
				Color:  math3d.Vec4{X: baseColor.X * 0.72, Y: baseColor.Y * 0.72, Z: baseColor.Z * 0.72, W: 0},
			},
			PropVertex{
				Pos:    to.Add(dir.Scale(r1)),
				Normal: n,
				Color:  math3d.Vec4{X: baseColor.X, Y: baseColor.Y, Z: baseColor.Z, W: 0},
			},
		)
	}
	for i := 0; i < sides; i++ {
		a := base + uint32(i*2)
		bIdx := a + 1
		c := base + uint32((i+1)*2)
		d := c + 1
		b.Indices = append(b.Indices, a, c, bIdx, bIdx, c, d)
	}
}
