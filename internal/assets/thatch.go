package assets

import "github.com/nsgo-dev/nsgo-game/pkg/math3d"

// Local ridge height includes the gentle sag of the timber between gables.
func ridgeY(x float32) float32 { return 2.69 + 0.030*x*x }

func (b *structureBuilder) thatch(seed uint64) {
	straw := shadeLin(HexLinear(0xf1bf73), 0.93+0.12*mapgenHash(seed))
	first := len(b.m.Vertices)
	for _, s := range []float32{-1, 1} {
		b.reeds(seed, s, straw)
		seed += 733
	}
	// Save the ridge coordinate before the yard is rotated and batched.
	// These vertices are never instance-tinted. Zero marks other materials.
	for i := first; i < len(b.m.Vertices); i++ {
		v := &b.m.Vertices[i]
		v.Color.W = 0.5 + 0.25*v.Pos.X
	}
	b.ridge(seed)
}

// Three courses of cut reed. Each sheaf has sun-bleached tips, a shaded
// root under the previous course, and a few longer stalks over the edge.
// Keep their lighting normals independent of the uneven cut lengths.
func (b *structureBuilder) reeds(seed uint64, side float32, straw math3d.Vec3) {
	const count = 84
	const span = float32(1.655)
	type strand [6]math3d.Vec3
	var prev strand
	for i := 0; i <= count; i++ {
		hash := func(k uint64) float32 { return mapgenHash(seed + uint64(i)*137 + k*977) }
		u := float32(i) / count
		if i > 0 && i < count {
			u += 0.58 * (hash(81) - 0.5) / count
		}
		x := (2*u - 1) * span
		var a strand
		a[0] = math3d.Vec3{X: x, Y: ridgeY(x)}
		for j, t := range [...]float32{0.09, 0.39, 0.70, 1} {
			t -= 0.067 * hash(uint64(j))
			y := ridgeY(x)*(1-t) + 1.57*t + 0.08*t*(1-t) - 0.025*hash(uint64(j+11))
			a[1+j] = math3d.Vec3{X: x, Y: y, Z: side * 1.145 * t}
		}
		a[5] = math3d.Vec3{X: x, Y: 1.395 + 0.047*hash(14), Z: a[4].Z - 0.06*side}
		if i == 0 || i == count {
			// Rounded, thick verge and the dark lining beneath the gable overhang.
			normal := math3d.Vec3{X: 2*u - 1}
			low := math3d.Vec3{Y: -0.207}
			lip := normal.Scale(0.052).Add(math3d.Vec3{Y: -0.094})
			shift := normal.Scale(-0.35)
			for j := 0; j < 4; j++ {
				p, q := a[j], a[j+1]
				l, r := p.Add(low), q.Add(low)
				if j == 3 {
					r = a[5]
				}
				b.quadRaw(p, q, q.Add(lip), p.Add(lip), normal.Add(math3d.Vec3{Y: 0.56}), shadeLin(straw, 0.93))
				b.quadRaw(p.Add(lip), q.Add(lip), r, l, normal, shadeLin(straw, 0.62))
				b.quadRaw(l, r, r.Add(shift), l.Add(shift), math3d.Vec3{Y: -1}, shadeLin(straw, 0.23))
			}
			// Exposed rafter tails under the two corners.
			b.beam(math3d.Vec3{X: x * 0.81, Y: 1.445, Z: side * 0.949}, math3d.Vec3{X: x * 1.024, Y: 1.445, Z: side * 0.949}, 0.114, 0.11, HexLinear(0x8c5734))
		}
		if i > 0 {
			tone := 0.92 + 0.15*hash(17)
			b.quadHint(prev[0], a[0], a[1], prev[1], math3d.Vec3Up(), shadeLin(straw, tone*0.82))
			for j := 1; j < 4; j++ {
				p, q, r, v := prev[j], a[j], a[j+1], prev[j+1]
				n := math3d.Vec3{Y: 1, Z: side * (0.89 + float32(j)*0.066)}
				col := shadeLin(straw, tone*(1.13-0.053*float32(j)+0.20*(hash(uint64(19+j))-0.5)))
				// Taper the overlap to zero at each verge so it meets the end cap.
				tipR, tipL := r, v
				if j < 3 {
					if i < count {
						tipR.Y += 0.024
					}
					if i > 1 {
						tipL.Y += 0.024
					}
				}
				first := len(b.m.Vertices)
				b.quadRaw(p, q, tipR, tipL, n, col)
				for k := first; k < first+2; k++ {
					c := &b.m.Vertices[k].Color
					c.X *= 0.81
					c.Y *= 0.76
					c.Z *= 0.71
				}
				if j < 3 {
					edge := shadeLin(col, 0.75)
					if i > 1 {
						b.triRaw(tipL, r, v, n, edge)
					}
					if i < count {
						b.triRaw(tipL, tipR, r, n, edge)
					}
				}
				// A torn fringe rather than a row of evenly cut teeth.
				for k := 0; k < 2; k++ {
					v := hash(uint64(27 + j + k*100))
					root := tipL.Add(tipR.Sub(tipL).Scale(0.38 * float32(k)))
					other := root.Add(tipR.Sub(tipL).Scale(0.62))
					mid := root.Add(other).Scale(0.5)
					drop := 0.02 + 0.10*v
					if j == 3 {
						drop += 0.105 * hash(uint64(72+k))
					}
					mid.Y -= drop
					mid.Z += side * min(1.18-abs32(mid.Z), drop*1.02)
					mid.X += 0.034 * (hash(uint64(40+j+k*100)) - 0.5)
					b.triRaw(root, other, mid, n, shadeLin(col, 0.83+0.28*hash(uint64(49+j+k*100))))
				}
			}
			b.quadRaw(prev[4], a[4], a[5], prev[5], math3d.Vec3{Z: side}, shadeLin(straw, tone*0.71))
			b.quadRaw(prev[5], a[5], math3d.Vec3{X: x, Y: 1.47, Z: side * 0.76}, math3d.Vec3{X: prev[5].X, Y: 1.47, Z: side * 0.76}, math3d.Vec3{Y: -1}, shadeLin(straw, 0.26))
		}
		prev = a
	}
}

// A curved ridge log with continuous bark strips, circular end grain and
// paired rope loops. The grass is attached to the roof, not the terrain.
func (b *structureBuilder) ridge(seed uint64) {
	wood := HexLinear(0x995c36)
	const radius = float32(0.089)
	const end = float32(1.83)
	center := func(x float32) math3d.Vec3 { return math3d.Vec3{X: x, Y: ridgeY(x) + 0.066} }
	ring := [...]math3d.Vec3{{Y: 1}, {Y: 0.81, Z: 0.59}, {Y: 0.31, Z: 0.95}, {Y: -0.31, Z: 0.95}, {Y: -0.81, Z: 0.59}, {Y: -1}, {Y: -0.81, Z: -0.59}, {Y: -0.31, Z: -0.95}, {Y: 0.31, Z: -0.95}, {Y: 0.81, Z: -0.59}}
	for i, n := range ring {
		m := ring[(i+1)%len(ring)]
		a, c := n.Scale(radius), m.Scale(radius)
		col := shadeLin(wood, 0.79+0.32*mapgenHash(seed+uint64(i)*6))
		for j := -6; j < 6; j++ {
			p, q := center(end*float32(j)/6), center(end*float32(j+1)/6)
			b.quadRaw(p.Add(a), q.Add(a), q.Add(c), p.Add(c), n.Add(m), col)
		}
		for _, s := range []float32{-1, 1} {
			p := center(end * s)
			b.triRaw(p, p.Add(a), p.Add(c), math3d.Vec3{X: s}, HexLinear(0x844d2c))
		}
	}
	for _, anchor := range []float32{-1.63, -0.58, 0.57, 1.63} {
		for _, dx := range []float32{-0.018, 0.018} {
			p := center(anchor + dx)
			rope := HexLinear(0xdaac70)
			for i, n := range ring {
				m := ring[(i+1)%len(ring)]
				appendLimb(b.m, p.Add(n.Scale(0.101)), p.Add(m.Scale(0.101)), 0.016, 0.016, 5, rope)
			}
			for _, s := range []float32{-1, 1} {
				appendLimb(b.m, p.Add(math3d.Vec3{Z: s * 0.101}), p.Add(math3d.Vec3{X: -0.042, Y: -0.217, Z: s * 0.171}), 0.016, 0.012, 5, rope)
			}
		}
	}
	for _, s := range []float32{-1, 1} {
		// A strip of sod beds the pole. Short shoots grow beside the bark;
		// taller ones break the silhouette on the far side of the ridge.
		var lastRoot, lastEdge math3d.Vec3
		for i := 0; i <= 112; i++ {
			x := -1.65 + 3.30*float32(i)/112
			v := mapgenHash(seed + uint64(i)*47)
			green := shadeLin(HexLinear(0x9eaa40), 0.60+0.48*v)
			root := math3d.Vec3{X: x, Y: ridgeY(x) + 0.02, Z: s * 0.047}
			edge := root.Add(math3d.Vec3{Y: -0.106 - 0.047*v, Z: s * (0.091 + 0.05*v)})
			if i > 0 {
				lean := mapgenHash(seed+uint64(i)*97) - 0.5
				n := math3d.Vec3{Y: 1, Z: 0.72 * s}
				b.quadRaw(lastRoot, root, edge, lastEdge, n, green)
				tip := edge.Add(math3d.Vec3{X: 0.07 * (v - 0.6), Y: -0.026 - 0.033*v, Z: s * 0.069})
				b.triRaw(lastEdge, edge, tip, n, shadeLin(green, 1.09))
				base := edge.Add(root.Sub(edge).Scale(0.48))
				blade := base.Add(math3d.Vec3{X: 0.19 * lean, Y: 0.035 + 0.076*v, Z: s * 0.062})
				b.triRaw(base, base.Add(math3d.Vec3{X: -0.029}), blade, n, shadeLin(green, 1.32))
				if v > 0.38 {
					base = root.Add(math3d.Vec3{Y: -0.044, Z: s * 0.053})
					blade = base.Add(math3d.Vec3{X: 0.24 * lean, Y: 0.038 + 0.167*v*v, Z: s * 0.056})
					b.triRaw(base, base.Add(math3d.Vec3{X: -0.022}), blade, n, shadeLin(green, 1.24))
				}
			}
			lastRoot, lastEdge = root, edge
		}
		seed += 19
	}
}
