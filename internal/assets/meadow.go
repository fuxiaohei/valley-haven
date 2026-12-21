package assets

import "github.com/nsgo-dev/nsgo-game/pkg/math3d"

// The prop pipeline is two-sided. Share the five vertices along each bent
// blade and splay the roots so a tuft has a footprint even from directly above.
func GrassTuftMesh() *PropMesh {
	m := &PropMesh{}
	rng := mapgenRand{state: 0xabe}
	for i := 0; i < 13; i++ {
		d := radial(float32(i) * 2.4)
		width := math3d.Vec3{X: -d.Z, Z: d.X}.Scale(rng.rangeFloat(0.024, 0.052))
		root := d.Scale(rng.rangeFloat(0.01, 0.16))
		root.Y = -0.045
		tip := d.Scale(rng.rangeFloat(0.13, 0.35))
		tip.Y = rng.rangeFloat(0.21, 0.48) - 0.22*(tip.X*tip.X+tip.Z*tip.Z)
		mid := root.Scale(0.65).Add(tip.Scale(0.35))
		mid.Y = tip.Y * 0.65
		n := d.Scale(0.5).Add(math3d.Vec3Up()).Norm()
		base := uint32(len(m.Vertices))
		lo := math3d.Vec4{X: 0.28, Y: 0.39, Z: 0.26, W: 1}
		hi := math3d.Vec4{X: 1.36, Y: 1.2, Z: 0.95, W: 1}
		green := math3d.Vec4{X: 0.88, Y: 0.94, Z: 0.71, W: 1}
		m.Vertices = append(m.Vertices,
			PropVertex{root.Sub(width), n, lo}, PropVertex{root.Add(width), n, lo},
			PropVertex{mid.Sub(width.Scale(0.65)), n, green}, PropVertex{mid.Add(width.Scale(0.65)), n, green},
			PropVertex{tip, n, hi})
		m.Indices = append(m.Indices, base, base+1, base+2, base+1, base+3, base+2, base+2, base+3, base+4)
	}
	return m
}

// FlowerMesh makes a small group of daisies. Disc and stalk colors stay fixed
// while instance tint selects the petal color of the whole patch.
func FlowerMesh() *PropMesh {
	m := &PropMesh{}
	stem := HexLinear(0x649238)
	up := math3d.Vec3Up()
	for j := 0; j < 4; j++ {
		d := radial(float32(j) * 2.4)
		end := d.Scale(0.09 + float32(j)*0.051)
		end.Y = 0.37 - float32(j)*0.044
		appendLimb(m, math3d.Vec3{Y: -0.04}, end, 0.014, 0.01, 3, stem)
		n := up.Add(d.Scale(0.32)).Norm()
		center := uint32(len(m.Vertices))
		gold := math3d.Vec4{X: 1, Y: 0.53, Z: 0.04}
		m.Vertices = append(m.Vertices, PropVertex{end.Add(up.Scale(0.029)), n, gold})
		const petals = 6
		for k := 0; k < petals; k++ {
			v := radial(float32(k)*1.047198 + float32(j))
			v.Y = -0.32 * v.Dot(d)
			side := math3d.Vec3{X: -v.Z, Z: v.X}.Scale(0.049)
			tip := end.Add(v.Scale(0.102)).Add(up.Scale(0.026))
			white := math3d.Vec4{X: 1.18, Y: 1.15, Z: 1.15, W: 1}
			a := uint32(len(m.Vertices))
			b := center + 1 + uint32((k+1)%petals)*3
			m.Vertices = append(m.Vertices, PropVertex{end.Add(v.Scale(0.036)), n, gold},
				PropVertex{tip.Sub(side), n, white}, PropVertex{tip.Add(side), n, white})
			m.Indices = append(m.Indices, center, a, b, a, a+1, a+2, a, a+2, b)
		}
	}
	return m
}
