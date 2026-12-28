package buildmesh

import (
	"math"
	"valleyhaven/internal/mesh"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

// Local ridge height includes the gentle sag of the timber between gables.
func ridgeY(x float32) float32 { return 2.69 + 0.030*x*x }

func roofPoint(x, t, side float32) math3d.Vec3 {
	return math3d.Vec3{
		X: x,
		Y: ridgeY(x)*(1-t) + 1.57*t + 0.08*t*(1-t),
		Z: side * 1.145 * t,
	}
}

func roofNormal(side float32) math3d.Vec3 {
	return math3d.Vec3{Y: 1, Z: side * 0.95}.Norm()
}

func (b *structureBuilder) thatch(seed uint64) {
	straw := shadeLin(mesh.HexLinear(0xf0cb8a), 0.96+0.07*mesh.Hash(seed))
	first := len(b.m.Vertices)
	for _, s := range []float32{-1, 1} {
		b.reeds(seed, s, straw)
		seed += 733
	}
	// Save the ridge coordinate before the yard is rotated and batched.
	// Range 0.75 ± 0.05 * metres keeps it distinct from material tags < 0.5.
	for i := first; i < len(b.m.Vertices); i++ {
		v := &b.m.Vertices[i]
		coord := max(-1.9, min(1.9, v.Pos.X))
		v.Color.W = 0.75 + 0.05*coord
	}
	if b.style.Roof == RoofLayered {
		b.roundCorners(first, 1.69, 1.15, .39)
	}
	b.ridge(seed)
}

// Three overlapping courses of cut reed with a dark amber root, a sunlit
// golden body and a torn, lacy eave. Fine surface tufts break up the courses
// and give the roof facets that catch the light differently.
func (b *structureBuilder) reeds(seed uint64, side float32, straw math3d.Vec3) {
	count := 88
	if b.detail {
		count = 352
	}
	if b.style.Roof == RoofLayered {
		count = 56
		if b.detail {
			count = 168
		}
	}
	b.reedCourses(seed, side, straw, count, false)
}

// On wide roofs spend the overlap sidewalls on finer sheaves instead.
// The top faces share a seam and the projecting wisps still cast a lip.
func (b *structureBuilder) reedCourses(seed uint64, side float32, straw math3d.Vec3, count int, wide bool) {
	const span = float32(1.655)
	type strand [6]math3d.Vec3
	var prev strand
	for i := 0; i <= count; i++ {
		hash := func(k uint64) float32 { return mesh.Hash(seed + uint64(i)*137 + k*977) }
		u := float32(i) / float32(count)
		if i > 0 && i < count {
			u += 0.60 * (hash(81) - 0.5) / float32(count)
		}
		x := (2*u - 1) * span
		var a strand
		a[0] = math3d.Vec3{X: x, Y: ridgeY(x)}
		for j, t := range [...]float32{0.09, 0.39, 0.70, 1} {
			if wide {
				t -= .049 * hash(uint64(j))
				if j > 0 && j < 3 {
					// Stagger the course edges in small groups so the overlaps do not
					// form continuous stripes across the span of the hall.
					t += .082*(mesh.Hash(seed+uint64(i/3+73*j))-.5) + .031*float32(math.Sin(float64(x*7+float32(j)*2)))
				}
				if j == 0 {
					t = .035
				}
			} else {
				t -= 0.065 * hash(uint64(j))
			}
			p := roofPoint(x, t, side)
			p.Y -= 0.025 * hash(uint64(j+11))
			if j > 0 && j < 3 {
				// Gentle billow across the width of the roof.
				p.Y += 0.013 * float32(math.Sin(float64(x*5.2+float32(j)*1.9+side*0.8)))
			}
			a[1+j] = p
		}
		// The lower corners droop and flare like deeply layered eaves.
		corner := mesh.Clamp01((mesh.Abs32(x)/span - 0.70) / 0.30)
		corner = corner * corner * (3 - 2*corner)
		a[4].Y -= 0.078 * corner
		a[4].Z += side * 0.024 * corner
		a[5] = math3d.Vec3{X: x, Y: a[4].Y - 0.137 - 0.050*hash(14), Z: a[4].Z - 0.055*side}
		if i == 0 || i == count {
			// Rounded, thick verge and the dark lining beneath the gable overhang.
			normal := math3d.Vec3{X: 2*u - 1}
			low := math3d.Vec3{Y: -0.205}
			lip := normal.Scale(0.056).Add(math3d.Vec3{Y: -0.095})
			shift := normal.Scale(-0.35)
			for j := 0; j < 4; j++ {
				p, q := a[j], a[j+1]
				l, r := p.Add(low), q.Add(low)
				if j == 3 {
					r = a[5]
				}
				b.quadRaw(p, q, q.Add(lip), p.Add(lip), normal.Add(math3d.Vec3{Y: 0.56}), shadeLin(straw, 0.95))
				b.quadRaw(p.Add(lip), q.Add(lip), r, l, normal, shadeLin(straw, 0.66))
				b.quadRaw(l, r, r.Add(shift), l.Add(shift), math3d.Vec3{Y: -1}, shadeLin(straw, 0.23))
			}
			// Exposed rafter tails under the two corners.
			b.beam(math3d.Vec3{X: x * 0.81, Y: 1.455, Z: side * 0.949}, math3d.Vec3{X: x * 1.024, Y: 1.455, Z: side * 0.949}, 0.112, 0.108, mesh.HexLinear(0x8c6b50))
		}
		if i > 0 {
			tone := 0.91 + 0.16*hash(17)
			macro := 0.96 + 0.055*float32(math.Sin(float64(x*2.9+side*0.65)))
			for j := 1; j < 4; j++ {
				p, q := prev[j], a[j]
				r, v := a[j+1], prev[j+1]
				n := math3d.Vec3{
					X: -0.085 * float32(math.Cos(float64(x*5.2+float32(j)*1.9+side*0.8))),
					Y: 1,
					Z: side * (0.89 + 0.063*float32(j)),
				}
				col := shadeLin(straw, tone*macro*(1.032-0.017*float32(j)))
				// Taper the overlap to zero at each verge so it meets the end cap.
				tipR, tipL := r, v
				if j < 3 && !wide {
					if i < count {
						tipR.Y += 0.025
					}
					if i > 1 {
						tipL.Y += 0.025
					}
				}
				first := len(b.m.Vertices)
				b.quadRaw(p, q, tipR, tipL, n, col)
				b.setRGB(first, tintLin(col, math3d.Vec3{X: 0.58 + 0.07*hash(54+uint64(j)), Y: 0.49 + 0.06*hash(57+uint64(j)), Z: 0.38 + 0.05*hash(60+uint64(j))}))
				b.setRGB(first+1, tintLin(col, math3d.Vec3{X: 0.61 + 0.06*hash(63+uint64(j)), Y: 0.51 + 0.06*hash(66+uint64(j)), Z: 0.39 + 0.05*hash(69+uint64(j))}))
				b.setRGB(first+2, tintLin(col, math3d.Vec3{X: 1.10 + 0.11*hash(72+uint64(j)), Y: 1.03 + 0.09*hash(75+uint64(j)), Z: 0.84 + 0.07*hash(78+uint64(j))}))
				b.setRGB(first+3, tintLin(col, math3d.Vec3{X: 1.12 + 0.10*hash(81+uint64(j)), Y: 1.05 + 0.08*hash(84+uint64(j)), Z: 0.86 + 0.06*hash(87+uint64(j))}))
				if wide {
					// Soften the seam between sheaves. The fringe carries the sharp
					// highlights, the embedded stalks supply the underlying mass.
					for k := 0; k < 4; k++ {
						v := b.m.Vertices[first+k].Color
						b.setRGB(first+k, mixLin(math3d.Vec3{X: v.X, Y: v.Y, Z: v.Z}, col, .41))
					}
				}
				if j < 3 && !wide {
					edge := tintLin(col, math3d.Vec3{X: 0.76, Y: 0.63, Z: 0.46})
					if i > 1 {
						b.triRaw(tipL, r, v, n, edge)
					}
					if i < count {
						b.triRaw(tipL, tipR, r, n, edge)
					}
				}
				// Torn fringe: two overlapping wisps per sheaf plus a broad
				// scallop that curves the eave rather than sawing it evenly.
				wave := 0.5 + 0.5*float32(math.Sin(float64(x*4.8+side*0.95+float32(j)*0.7)))
				wisps := 2
				if wide && j < 3 {
					wisps = 1
				}
				if b.detail {
					wisps = 4
					if b.style.Roof == RoofLayered {
						wisps = 3
					}
				}
				for k := 0; k < wisps; k++ {
					hv := hash(uint64(27 + j + k*100))
					root := tipL.Add(tipR.Sub(tipL).Scale(0.36 * float32(k)))
					other := root.Add(tipR.Sub(tipL).Scale(0.62))
					mid := root.Add(other).Scale(0.5)
					drop := 0.020 + 0.066*hv + 0.020*wave
					if j == 3 {
						drop += 0.020 + 0.056*wave + 0.032*hash(uint64(72+k))
						drop += 0.052 * corner * (0.45 + 0.55*hash(uint64(75+k)))
					}
					if wide {
						// Scale the loose ends independently from the long roof slope.
						drop *= .31
						if j < 3 {
							// Carry the tip beyond the next slope instead of burying it.
							drop *= .75
							mid.Z += side * (.023 + .051*hv)
						}
						mid.X += .024 * (hv - .5)
					}
					mid.Y -= drop
					ext := min(1.175-mesh.Abs32(mid.Z), drop*0.90)
					if ext > 0 {
						mid.Z += side * ext
					} else {
						mid.Z -= side * 0.006
					}
					mid.X += 0.036 * (hash(uint64(40+j+k*100)) - 0.5)
					fringe := shadeLin(col, 0.92+0.22*hash(uint64(49+j+k*100)))
					first := len(b.m.Vertices)
					b.triRaw(root, other, mid, n, fringe)
					rootCol := tintLin(col, math3d.Vec3{X: 0.96, Y: 0.88, Z: 0.72})
					tipCol := tintLin(fringe, math3d.Vec3{X: 1.08, Y: 1.03, Z: 0.87})
					b.setRGB(first, rootCol)
					b.setRGB(first+1, rootCol)
					b.setRGB(first+2, tipCol)
				}
			}
			b.quadRaw(prev[4], a[4], a[5], prev[5], math3d.Vec3{Z: side}, shadeLin(straw, tone*0.68))
			b.quadRaw(prev[5], a[5], math3d.Vec3{X: x, Y: a[4].Y - 0.08, Z: side * 0.76}, math3d.Vec3{X: prev[5].X, Y: prev[4].Y - 0.08, Z: side * 0.76}, math3d.Vec3{Y: -1}, shadeLin(straw, 0.25))
		}
		prev = a
	}
	b.roofTufts(seed, side, span, straw)
}

// roofTufts adds small sculpted folds of loose straw over the surface. Each
// is a raised centre with lower wings, so the two faces catch slightly
// different light and break up the otherwise smooth thatch plane.
func (b *structureBuilder) roofTufts(seed uint64, side, span float32, straw math3d.Vec3) {
	bands := [3][2]float32{{0.10, 0.29}, {0.42, 0.60}, {0.72, 0.90}}
	n := roofNormal(side)
	tufts := 48
	if b.detail {
		tufts = 288
	}
	if b.style.Roof == RoofLayered {
		tufts = 24
		if b.detail {
			tufts = 96
		}
	}
	for k := 0; k < tufts; k++ {
		ha := mesh.Hash(seed + uint64(k)*317 + 11)
		hb := mesh.Hash(seed + uint64(k)*491 + 29)
		hc := mesh.Hash(seed + uint64(k)*617 + 53)
		band := bands[k%3]
		x := -1.47 + 2.94*ha
		t0 := band[0] + (band[1]-band[0])*hb
		t1 := min(0.94, t0+0.16+0.14*hc)
		tm := t0 + (t1-t0)*0.58
		dx := 0.10 * (hb - 0.5)
		hw := 0.028 + 0.042*hc
		base := roofPoint(x, t0, side).Add(n.Scale(0.030))
		tip := roofPoint(x+dx, t1, side).Add(n.Scale(0.038))
		left := roofPoint(x-hw, tm, side).Add(n.Scale(0.013))
		right := roofPoint(x+hw, tm, side).Add(n.Scale(0.013))
		tint := shadeLin(straw, 0.87+0.21*hc)
		if ha > 0.58 {
			tint = tintLin(tint, math3d.Vec3{X: 1.045, Y: 0.995, Z: 0.90})
		}
		rootCol := tintLin(tint, math3d.Vec3{X: 0.74, Y: 0.65, Z: 0.50})
		wingCol := tintLin(tint, math3d.Vec3{X: 0.98 + 0.045*hb, Y: 0.95 + 0.04*hb, Z: 0.84})
		tipCol := tintLin(tint, math3d.Vec3{X: 1.10, Y: 1.045, Z: 0.88})
		first := len(b.m.Vertices)
		b.triHint(base, tip, left, n, wingCol)
		b.setRGB(first, rootCol)
		b.setRGB(first+1, tipCol)
		b.setRGB(first+2, wingCol)
		first = len(b.m.Vertices)
		b.triHint(base, right, tip, n, wingCol)
		b.setRGB(first, rootCol)
		b.setRGB(first+1, wingCol)
		b.setRGB(first+2, tipCol)
	}
	_ = span
}

// A curved ridge log with continuous bark strips, circular end grain and
// crossed cream rope lashings. The grass is attached to the roof, not terrain.
func (b *structureBuilder) ridge(seed uint64) {
	wood := mesh.HexLinear(0x936e52)
	const radius = float32(0.089)
	const end = float32(1.83)
	center := func(x float32) math3d.Vec3 { return math3d.Vec3{X: x, Y: ridgeY(x) + 0.066} }
	ring := [...]math3d.Vec3{{Y: 1}, {Y: 0.81, Z: 0.59}, {Y: 0.31, Z: 0.95}, {Y: -0.31, Z: 0.95}, {Y: -0.81, Z: 0.59}, {Y: -1}, {Y: -0.81, Z: -0.59}, {Y: -0.31, Z: -0.95}, {Y: 0.31, Z: -0.95}, {Y: 0.81, Z: -0.59}}
	segs := 7
	if b.detail {
		segs = 28
	}
	if b.style.Roof == RoofLayered && b.detail {
		segs = 16
	}
	ropeSides := 6
	if b.detail {
		ropeSides = 10
		if b.style.Roof == RoofLayered {
			ropeSides = 8
		}
	}
	for i, n := range ring {
		m := ring[(i+1)%len(ring)]
		a, c := n.Scale(radius), m.Scale(radius)
		col := shadeLin(wood, 0.76+0.34*mesh.Hash(seed+uint64(i)*6))
		for j := -segs; j < segs; j++ {
			p, q := center(end*float32(j)/float32(segs)), center(end*float32(j+1)/float32(segs))
			b.quadRaw(p.Add(a), q.Add(a), q.Add(c), p.Add(c), n.Add(m), col)
		}
		for _, s := range []float32{-1, 1} {
			p := center(end * s)
			b.triRaw(p, p.Add(a), p.Add(c), math3d.Vec3{X: s}, mesh.HexLinear(0x866a52))
		}
	}
	// Concentric end-grain rings give the cut pole ends some age and weight.
	for _, s := range []float32{-1, 1} {
		p := center(end * s)
		for _, disc := range []struct {
			r, lift float32
			col     math3d.Vec3
		}{
			{0.057, 0.004, shadeLin(wood, 1.13)},
			{0.028, 0.008, shadeLin(wood, 0.57)},
		} {
			for i, n := range ring {
				m := ring[(i+1)%len(ring)]
				c := p.Add(math3d.Vec3{X: s * disc.lift})
				b.triRaw(c.Add(n.Scale(disc.r)), c.Add(m.Scale(disc.r)), c, math3d.Vec3{X: s}, disc.col)
			}
		}
	}
	rope := mesh.HexLinear(0xf1d29a)
	ropeFrom := len(b.m.Vertices)
	anchors := []float32{-1.58, -0.55, 0.54, 1.57}
	if b.detail {
		anchors = []float32{-1.63, -1.22, -0.82, -0.42, -0.02, 0.38, 0.80, 1.22, 1.62}
		if b.style.Roof == RoofLayered {
			anchors = []float32{-1.58, -0.56, 0.55, 1.58}
		}
	}
	for _, anchor := range anchors {
		for _, tilt := range []float32{-0.048, 0.048} {
			p := center(anchor)
			for i, n := range ring {
				m := ring[(i+1)%len(ring)]
				from := p.Add(n.Scale(0.098)).Add(math3d.Vec3{X: n.Z * tilt})
				to := p.Add(m.Scale(0.098)).Add(math3d.Vec3{X: m.Z * tilt})
				mesh.AppendLimb(b.m, from, to, 0.0125, 0.0125, ropeSides, rope)
			}
			// Short tucked-under tails keep the lashings reading as cord,
			// not guy-wires stretched across the whole roof.
			for _, s := range []float32{-1, 1} {
				from := p.Add(math3d.Vec3{X: s * tilt, Z: s * 0.098})
				to := roofPoint(anchor+s*tilt*0.8, 0.082, s).Add(roofNormal(s).Scale(0.030))
				mesh.AppendLimb(b.m, from, to, 0.012, 0.009, ropeSides, rope)
			}
		}
	}
	b.mark(ropeFrom, len(b.m.Vertices), matRope)
	grassFrom := len(b.m.Vertices)
	for _, s := range []float32{-1, 1} {
		// A graded strip of sod beds the pole. Low-frequency swell varies
		// width and height so it reads as a living clump instead of a ribbon.
		var lastRoot, lastEdge math3d.Vec3
		sodSteps := 116
		if b.detail {
			sodSteps = 464
		}
		if b.style.Roof == RoofLayered {
			sodSteps = 72
			if b.detail {
				sodSteps = 216
			}
		}
		for i := 0; i <= sodSteps; i++ {
			x := -1.65 + 3.30*float32(i)/float32(sodSteps)
			v := mesh.Hash(seed + uint64(i)*47)
			swell := 0.48 + 0.52*(0.5+0.5*float32(math.Sin(float64(x*2.8+s*0.8+float32(seed%7)*0.4))))
			green := mixLin(mesh.HexLinear(0x748233), mesh.HexLinear(0xb7bb55), 0.28+0.64*v)
			green = shadeLin(green, 0.82+0.24*swell)
			root := math3d.Vec3{X: x, Y: ridgeY(x) + 0.018, Z: s * 0.046}
			edge := root.Add(math3d.Vec3{Y: -0.042 - 0.100*swell*(0.62+0.38*v), Z: s * (0.045 + 0.075*swell + 0.024*v)})
			if i > 0 {
				lean := mesh.Hash(seed+uint64(i)*97) - 0.5
				n := math3d.Vec3{Y: 1, Z: 0.68 * s}
				first := len(b.m.Vertices)
				b.quadRaw(lastRoot, root, edge, lastEdge, n, green)
				b.setRGB(first, tintLin(green, math3d.Vec3{X: 0.72, Y: 0.78, Z: 0.66}))
				b.setRGB(first+1, tintLin(green, math3d.Vec3{X: 0.74, Y: 0.80, Z: 0.68}))
				b.setRGB(first+2, tintLin(green, math3d.Vec3{X: 1.10, Y: 1.06, Z: 0.82}))
				b.setRGB(first+3, tintLin(green, math3d.Vec3{X: 1.08, Y: 1.04, Z: 0.82}))
				tip := edge.Add(math3d.Vec3{X: 0.075 * (v - 0.6), Y: -0.024 - 0.034*v, Z: s * (0.052 + 0.022*v)})
				b.triRaw(lastEdge, edge, tip, n, shadeLin(green, 1.08))
				base := edge.Add(root.Sub(edge).Scale(0.48))
				if v > 0.30 {
					blade := base.Add(math3d.Vec3{X: 0.19 * lean, Y: (0.036 + 0.085*v) * swell, Z: s * (0.048 + 0.014*v)})
					first := len(b.m.Vertices)
					b.triRaw(base, base.Add(math3d.Vec3{X: -0.027}), blade, n, tintLin(green, math3d.Vec3{X: 1.16, Y: 1.12, Z: 0.82}))
					b.setRGB(first, green)
					b.setRGB(first+1, green)
				}
				if v > 0.76 {
					base = root.Add(math3d.Vec3{Y: -0.04, Z: s * 0.050})
					blade := base.Add(math3d.Vec3{X: 0.24 * lean, Y: (0.07 + 0.24*v*v) * swell, Z: s * 0.055})
					b.triRaw(base, base.Add(math3d.Vec3{X: -0.023}), blade, n, tintLin(green, math3d.Vec3{X: 1.18, Y: 1.14, Z: 0.85}))
				}
			}
			lastRoot, lastEdge = root, edge
		}
		seed += 19
	}
	b.mark(grassFrom, len(b.m.Vertices), matGrass)
}
