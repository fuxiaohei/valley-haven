package buildmesh

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// A compact woodpile for both the saw yard and the dry side of the porch.
// Show the sawn ends, leaving the opposite ends against the wall.
func (b *structureBuilder) splitWood(cx, back float32) {
	for row := 0; row < 3; row++ {
		for i := 0; i < 5-row; i++ {
			h := mesh.Hash(uint64(98 + row*31 + i))
			x := cx + .183*(float32(i)+.5*float32(row)-2)
			y := .094 + .157*float32(row)
			end := math3d.Vec3{X: x, Y: y, Z: back + .38 + .13*h}
			rim := func(j int) math3d.Vec3 {
				a := float64(j)*math.Pi/3 + float64(h)*.25
				return end.Add(math3d.Vec3{X: .098 * float32(math.Cos(a)), Y: .092 * float32(math.Sin(a))})
			}
			for j := 0; j < 6; j++ {
				p, q := rim(j), rim(j+1)
				a, d := p, q
				a.Z, d.Z = back, back
				if j < 3 || i == 0 || i == 4-row || row > 0 {
					b.quadHint(p, q, d, a, p.Sub(end), shadeLin(sBark, .66+.5*h))
				}
				b.triRaw(end, p, q, math3d.Vec3{Z: 1}, shadeLin(sEndGrain, .67+.48*h))
			}
		}
	}
}

func (b *structureBuilder) flowerBox(cx, z float32) {
	first := len(b.m.Vertices)
	for i := 0; i < 34; i++ {
		h := mesh.Hash(uint64(100 + i))
		x := cx - .529 + float32(i)*.031
		base := math3d.Vec3{X: x, Y: .917, Z: z + .084*h}
		tip := base.Add(math3d.Vec3{X: .22 * (h - .5), Y: .095 + .19*mesh.Hash(uint64(i)), Z: .18 * mesh.Hash(uint64(i+53))})
		b.triHint(base, base.Add(math3d.Vec3{X: .097}), tip, math3d.Vec3{Y: .5, Z: 1}, shadeLin(mesh.HexLinear(0x98af42), .48+.65*h))
		if i%3 == 1 {
			col := mesh.HexLinear(0xffbf48)
			if h > .58 {
				col = mesh.HexLinear(0xffecd2)
			}
			b.quadRaw(tip.Add(math3d.Vec3{Y: -.039}), tip.Add(math3d.Vec3{X: .051, Z: .018}), tip.Add(math3d.Vec3{Y: .05}), tip.Add(math3d.Vec3{X: -.046, Z: .017}), math3d.Vec3{Y: .71, Z: .71}, col)
		}
	}
	b.mark(first, len(b.m.Vertices), matGrass)
}

func (b *structureBuilder) hallDoorstep() {
	// A low work bench on the left and a stack of dry billets on the right.
	for _, x := range []float32{-3.22, -2.05} {
		b.box(x-.065, 0, 2.55, x+.065, .41, 2.86, sWoodDark)
	}
	for i := 0; i < 2; i++ {
		z := 2.51 + .206*float32(i)
		b.box(-3.42, .405, z, -1.86, .482, z+.195, shadeLin(sWoodLight, .91+.11*float32(i)))
	}
	b.splitWood(2.73, 2.5)
	// Staved pail beside the bench, with iron hoops and recessed water.
	p := func(y float32) math3d.Vec3 { return math3d.Vec3{X: -1.58, Y: y, Z: 2.8} }
	mesh.AppendLimb(b.m, p(0), p(.365), .159, .195, 8, sWood)
	for _, y := range []float32{.068, .307} {
		r := .164 + .105*y
		mesh.AppendLimb(b.m, p(y), p(y+.026), r, r, 8, sIron)
	}
	rim := func(i int) math3d.Vec3 {
		a := math.Pi * float64(i) / 4
		return p(.365).Add(math3d.Vec3{X: .195 * float32(math.Cos(a)), Z: .195 * float32(math.Sin(a))})
	}
	inner := func(v math3d.Vec3) math3d.Vec3 { return mixLin(p(.1), v, .88) }
	for i := 0; i < 8; i++ {
		a, d := rim(i), rim(i+1)
		b.quadHint(a, d, inner(d), inner(a), math3d.Vec3Up(), sWoodDark)
		b.triRaw(p(inner(a).Y), inner(d), inner(a), math3d.Vec3Up(), sGlass)
	}
}
