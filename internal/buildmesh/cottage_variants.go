package buildmesh

import (
	"math"

	"valleyhaven/internal/mesh"
)

// Two full door recesses share a central window and a continuous lintel.
func (b *structureBuilder) hallFront(f facade, spread float32) {
	oak := mesh.HexLinear(0x854725)
	for _, span := range [][2]float32{{-wallX, -spread - .25}, {-spread + .25, spread - .25}, {spread + .25, wallX}} {
		start := len(b.m.Vertices)
		b.box(span[0], sill, .58, span[1], plate, wallZ, mesh.HexLinear(0xffedcc))
		if b.style.Facade == FacadePlaster {
			b.mark(start, len(b.m.Vertices), matPlaster)
		}
	}
	f.box(-wallX, 1.34, wallX, plate, .07, oak)
	f.window(0)
	for _, x := range []float32{-spread, spread} {
		first := len(b.m.Vertices)
		b.entrance()
		for j := first; j < len(b.m.Vertices); j++ {
			v := &b.m.Vertices[j]
			v.Pos.X = x + v.Pos.X*.78
			v.Normal.X /= .78
			v.Normal = v.Normal.Norm()
		}
	}
}

func (b *structureBuilder) chimney() {
	start := len(b.m.Vertices)
	stone := mesh.HexLinear(0xffedcf)
	b.box(-1.26, 2.43, -.32, -.94, 3.10, .02, stone)
	b.box(-1.30, 3.07, -.36, -.90, 3.16, .06, stone)
	b.box(-1.21, 3.16, -.27, -.99, 3.17, -.03, mesh.HexLinear(0x422a21))
	b.mark(start, len(b.m.Vertices), matStone)
}

// Bend only the corner squares in plan. The straight runs, ridge and
// door positions stay fixed. Concentric square contours become arcs.
func (b *structureBuilder) roundCorners(first int, halfX, halfZ, r float32) {
	for i := first; i < len(b.m.Vertices); i++ {
		v := &b.m.Vertices[i]
		x, z := mesh.Abs32(v.Pos.X)-(halfX-r), mesh.Abs32(v.Pos.Z)-(halfZ-r)
		if x <= 0 || z <= 0 {
			continue
		}
		d := float32(math.Hypot(float64(x), float64(z)))
		k := max(x, z) / d
		sx, sz := float32(1), float32(1)
		if v.Pos.X < 0 {
			sx = -1
		}
		if v.Pos.Z < 0 {
			sz = -1
		}
		v.Pos.X += sx * x * (k - 1)
		v.Pos.Z += sz * z * (k - 1)
		if v.Normal.X*sx+v.Normal.Z*sz > 0 {
			h := float32(math.Hypot(float64(v.Normal.X), float64(v.Normal.Z)))
			v.Normal.X, v.Normal.Z = sx*x*h/d, sz*z*h/d
		}
	}
}
