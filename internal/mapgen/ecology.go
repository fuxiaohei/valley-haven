package mapgen

import "math"

// Groves share part of their seasonal timing. The rest is per-tree so a grove
// changes color gradually rather than all trees switching at its boundary.
func foliageColor(r *rng, season int, grove float32) [3]float32 {
	// Grove noise carries almost half the decision so groves share a colour
	// and season shift together instead of mixing per tree.
	x := r.float()*0.52 + grove*0.48
	if season == SeasonSpring {
		// 0.1.4 B: olive spring greens (#879D3D family) hold the canopy
		// quieter than lime; a compact rose/cream blossom band and muted
		// chartreuse tips keep the spring identity.
		switch {
		case x < 0.71:
			return pickColor(r, 0x5b7d3b, 0x668b42, 0x527438, 0x6f9448, 0x5d8240, 0x688d45)
		case x < 0.82:
			return pickColor(r, 0xf6d6de, 0xf2c2d0, 0xf8dde2, 0xedb3c4, 0xf5e4d6)
		default:
			return pickColor(r, 0x97a95e, 0xa3b36a, 0x8d9f57, 0xaabd74)
		}
	}
	switch season {
	case SeasonEarlyWinter:
		// Frost has dulled the canopy: cold sage, faded straw and a little rust.
		switch {
		case x < 0.56:
			return pickColor(r, 0x7f8d7b, 0x738374, 0x8b9885, 0x6b7b6e, 0x89927f)
		case x < 0.84:
			return pickColor(r, 0xb4aa8c, 0xa89e80, 0xc0b596, 0x9b9174)
		default:
			return pickColor(r, 0x97745d, 0x8b6955, 0xa27d65, 0x81614f)
		}
	case SeasonDeepWinter:
		// Snow-laden crowns; a fifth of the trees still holds copper leaves.
		switch {
		case x < 0.80:
			return pickColor(r, 0xf2f4f2, 0xe5ecef, 0xf8f7f1, 0xdce5eb, 0xeff2f3)
		default:
			return pickColor(r, 0xb8895c, 0xaa7850, 0xc49668, 0x9f7049)
		}
	}
	green, gold := float32(0.72), float32(0.855)
	switch season {
	case SeasonSummer:
		green, gold = 0.95, 1
	case SeasonLate:
		green, gold = 0.45, 0.74
	}
	switch {
	case x < green:
		return pickColor(r, 0x4f7a38, 0x5c8840, 0x497336, 0x648e45, 0x547f3c, 0x6a9148, 0x4b773a)
	case x < gold:
		return pickColor(r, 0xe2a83b, 0xd48c32, 0xc9762e, 0xdcb04c, 0xcf7f36)
	default:
		return pickColor(r, 0xd9783f, 0xce6a36, 0xc26032, 0xd97e46, 0xb85a2e)
	}
}

func pickConiferColor(r *rng, season int) [3]float32 {
	switch season {
	case SeasonSpring:
		// 0.1.4 B: spruce green stays distinct from broadleaf olive while
		// dropping the bright teal highlights (#497B48 family).
		return pickColor(r, 0x2f5846, 0x355f4c, 0x284d3f, 0x2d5c4c, 0x31624f)
	case SeasonEarlyWinter:
		return pickColor(r, 0x547663, 0x4b6d5a, 0x5f7f6b, 0x456753, 0x5a7c67)
	case SeasonDeepWinter:
		return pickColor(r, 0x396558, 0x335e52, 0x416e62, 0x2e564b, 0x3c6a5c)
	}
	return pickColor(r, 0x2c5a48, 0x32624f, 0x356a55, 0x27503f, 0x3d745e)
}

func pickColor(r *rng, colors ...uint32) [3]float32 {
	c := colors[r.intn(len(colors))]
	jitter := r.rangeFloat(-0.034, 0.034)
	return [3]float32{clamp01(float32(c>>16)/255 + jitter), clamp01(float32(c>>8&255)/255 + jitter), clamp01(float32(c&255)/255 + jitter)}
}

// clearingField marks open sunlit meadows kept mostly free of trees. It is
// shared by tree/bush placement and ground cover so clearings read as open
// flower-rich glades while the surrounding woods stay dense.
func clearingField(x, z float32, seed uint64) float32 {
	return smoothstep(0.58, 0.84, fbm(x*0.048+4.7, z*0.048+8.3, seed^0x7a11, 2))
}

// coverSiftStrength is the final 0.1.5-B ordinary-grass sift strength applied to
// open meadow/slope centers (1 = full target reduction). 0.50/0.70 are the
// test tiers; the chosen tier is confirmed against fixed-region center counts.
const coverSiftStrength = float32(0.62)

// coverPriority is a stable per-center ordering in [0,1] drawn from an
// independent position/seed hash. It consumes no placement RNG, so stronger
// sifts always keep a subset of weaker sifts and no later grass, flower or
// stalk center moves. Spatial patch cohesion comes from the continuous weight
// in springGrassSiftWeight rather than per-center random drift.
func coverPriority(x, z float32, seed uint64) float32 {
	return layoutHash(seed, x, z, 0x51f7)
}

// coverSiftOut is the single threshold predicate used by placeGroundCover.
// Because priority and regional weight are fixed before strength is applied,
// a stronger strength always removes a superset of the weaker sift.
func coverSiftOut(priority, weight, strength float32) bool {
	return priority < strength*weight
}

// springGrassSiftWeight returns how strongly an ordinary grass center sits in
// the target area for 0.1.5-B. Open lawns/slopes are thinned most; a continuous
// low-frequency patch field concentrates removals into connected quiet lawns
// instead of an evenly speckled thinning. Forest edge stays relatively rich,
// dense forest only loses bright grass, flower meadows are protected
// independently and bank margins/reeds are never included in this path.
func springGrassSiftWeight(m *Map, x, z float32, seed uint64, forest, clearing, flowerPatch float32) float32 {
	bank := m.SampleGrid(m.bankDistance, x, z)
	if bank < 2.6 {
		return 0
	}
	patch := smoothstep(0.28, 0.74, fbm(x*0.11+5.3, z*0.11+2.1, seed^0x91c3, 2))
	weight := (0.92 + 0.18*clearing) * (0.25 + 1.55*patch)
	edge := smoothstep(0.10, 0.28, forest) * (1 - smoothstep(0.40, 0.60, forest))
	interior := smoothstep(0.52, 0.82, forest)
	weight *= 1 - 0.55*edge
	weight *= 1 - 0.15*interior
	weight *= 1 - 0.50*flowerPatch
	if bank < 4.0 {
		weight *= smoothstep(2.6, 4.0, bank)
	}
	weight *= 1.18
	if weight < 0 {
		return 0
	}
	if weight > 2.1 {
		return 2.1
	}
	return weight
}

// layoutHash is a small deterministic hash for flower-cluster sub-layouts.
// It uses an independent stream from the main placement rng so changing a
// flower cluster's shape never shifts later grass, flowers or stalks.
func layoutHash(seed uint64, x, z float32, k uint64) float32 {
	h := (seed ^ 0x6a09e667f3bcc909) ^ k*0x9e3779b97f4a7c15 ^
		uint64(math.Float32bits(x))*0xc2b2ae3d27d4eb4f ^
		uint64(math.Float32bits(z))*0x165667b19e3779f9
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float32(h>>40) / float32(1<<24)
}

// flowerClusterMember places one flower tuft in an asymmetric 2-3 lobe group
// with varied size and edge dropouts. Some centers stay small/sparse, others
// carry one fuller lobe; this breaks the regular colored-ball cluster while
// keeping the same petal palette, center count and main RNG consumption.
func flowerClusterMember(x, z, spread float32, seed uint64, i int) (px, pz, sizeMul, rotMul float32, keep bool) {
	axis := layoutHash(seed, x, z, 0x101) * 2 * math.Pi
	lobes := 2 + int(layoutHash(seed, x, z, 0x102)*2)
	if lobes < 2 {
		lobes = 2
	}
	ca, sa := float32(math.Cos(float64(axis))), float32(math.Sin(float64(axis)))
	lobe := i % lobes
	ii := uint64(i)
	lobeT := (float32(lobe)-float32(lobes-1)*0.5)*0.78 + (layoutHash(seed, x, z, 0x200+ii)-0.5)*0.44
	perp := (layoutHash(seed, x, z, 0x300+ii) - 0.5) * 0.72
	localA := layoutHash(seed, x, z, 0x400+ii) * 2 * math.Pi
	localR := 0.08 + 0.27*float32(math.Sqrt(float64(layoutHash(seed, x, z, 0x500+ii))))
	t := lobeT
	p := perp
	// dx,dz are in spread units (about [-0.9, 0.9]).
	dx := ca*t - sa*p + float32(math.Cos(float64(localA)))*localR
	dz := sa*t + ca*p + float32(math.Sin(float64(localA)))*localR
	px, pz = x+dx*spread, z+dz*spread
	sizeMul = 0.62 + 0.56*layoutHash(seed, x, z, 0x600+ii)
	rotMul = layoutHash(seed, x, z, 0x700+ii) * 2 * math.Pi
	centerKeep := 0.42 + 0.27*layoutHash(seed, x, z, 0x110)
	lobeKeep := 0.38 + 0.62*layoutHash(seed, x, z, 0x120+uint64(lobe))
	keep = i == 0 || layoutHash(seed, x, z, 0x800+ii) < centerKeep*lobeKeep
	return
}

// Broad swaths of longer grass, with small single-species drifts rather than
// isolated multicolored dots. Test every offset, not just the cluster center.
func (m *Map) placeGroundCover(p Params) {
	r := newRNG(p.Seed ^ 0x5ed9)
	grassPalette := []uint32{0x7f9b4d, 0x89a558, 0x738e45, 0x91aa5d, 0x819d50}
	// Flowers grow as colour-region drifts: low-frequency hue noise picks one
	// palette group so neighbouring clusters share a family instead of
	// sprinkling every colour together.
	flowerGroups := [][]uint32{
		{0xf2ead2, 0xefe6cc, 0xeedda0},
		{0xfbd04b, 0xff8867, 0xffb36b},
		{0x9f9afa, 0x8cb6fc, 0xb8c8ff},
	}
	// Ground cover and flowers grow in broad drifts instead of uniform speckles.
	flowerBase, flowerDrift, stalkChance, flowerScale := float32(0.012), float32(0.62), float32(0.055), float32(0.94)
	coverFactor := float32(1)
	switch p.Season {
	case SeasonSpring:
		// 0.1.4 A: muted spring grass instances blend into the warm base coat
		// instead of forming bright lime dots over the meadow.
		grassPalette = []uint32{0x849e52, 0x8ea958, 0x7b974d, 0x92ab5c, 0x869f54}
		flowerGroups = [][]uint32{
			{0xf2ead2, 0xeedd9e, 0xeadcc0},
			{0xffd7e4, 0xf7a8c4, 0xf3b6c6},
			{0xfbd04b, 0xff9f8a, 0xffc266},
			{0xd9c4ff, 0xb8d4ff, 0xc9bdf2},
		}
		flowerBase, flowerDrift, stalkChance, flowerScale = 0.016, 0.86, 0.022, 1.02
	case SeasonEarlyWinter:
		grassPalette = []uint32{0xaba57c, 0xb9b288, 0x959571, 0xc3ba90, 0x8e916f}
		flowerBase, flowerDrift, stalkChance = 0, 0, 0.085
		coverFactor = 0.56
	case SeasonDeepWinter:
		grassPalette = []uint32{0xd2d7d3, 0xc4cdce, 0xdfe2db, 0xbcc6c7}
		flowerBase, flowerDrift, stalkChance = 0, 0, 0.34
		coverFactor = 0.20
	}
	const step = float32(0.88)
	half := float32(m.layout().Half * 0.88)
	for gz := -half; gz < half; gz += step {
		if m.aborted() {
			return
		}
		for gx := -half; gx < half; gx += step {
			x, z := gx+r.float()*step, gz+r.float()*step
			h := m.HeightAt(x, z) - m.WaterAt(x, z)
			if h < 0.05 || h > 5.2 || m.SampleGrid(m.Slope, x, z) > 0.56 {
				continue
			}
			drift := smoothstep(0.36, 0.72, fbm(x*0.13+1.7, z*0.13+4.3, p.Seed^0x5b3, 2))
			patch := smoothstep(0.31, 0.72, fbm(x*0.18, z*0.18, p.Seed^0x419, 2))
			clearing := clearingField(x, z, p.Seed)
			forest := smoothstep(0.42, 0.80, m.SampleGrid(m.Forest, x, z))
			// Sparse ground between dense clumps reads as one meadow with
			// clumps instead of an even scatter; deep woods stay quieter and
			// open clearings keep a low dotted meadow instead of bare lawn.
			cover := (1 - 0.30*forest) * (0.020 + 0.74*drift*drift + 0.20*clearing)
			if !r.chance(cover * coverFactor) {
				continue
			}
			kind := uint8(0)
			count := 2 + r.intn(2) + int(1.5+4.6*drift*drift+1.4*patch)
			color := pickColor(&r, grassPalette...)
			scale := 0.62 + drift*0.46 + patch*0.12
			spread := 0.20 + drift*0.15
			flowerChance := float32(0)
			flowerPatch := float32(0)
			if flowerBase > 0 || flowerDrift > 0 {
				flowerPatch = smoothstep(0.54, 0.80, fbm(x*0.105+8.2, z*0.105+2.6, p.Seed^0xf1a, 2))
				flowerChance = (flowerBase + flowerDrift*flowerPatch*flowerPatch) * (0.55 + 1.15*clearing) * (1 - 0.35*forest)
				if r.chance(flowerChance) {
					kind = 1
					hue := clamp01(valueNoise(x*0.048+3.1, z*0.048+7.4, p.Seed^0xf22) + r.rangeFloat(-0.06, 0.06))
					gi := int(hue * float32(len(flowerGroups)))
					if gi >= len(flowerGroups) {
						gi = len(flowerGroups) - 1
					}
					color = pickColor(&r, flowerGroups[gi]...)
					count = 8 + r.intn(6) + int(6*flowerPatch)
					scale = flowerScale * (0.86 + 0.30*flowerPatch)
					spread = 0.24 + 0.22*flowerPatch
				} else if r.chance(stalkChance * (0.12 + 1.05*drift)) {
					kind = 2
					color = pickColor(&r, 0xefd374, 0xdbc251, 0xf8de72)
					switch p.Season {
					case SeasonEarlyWinter:
						color = pickColor(&r, 0xb9a676, 0xa79668, 0xc8b585)
					case SeasonDeepWinter:
						color = pickColor(&r, 0xb3a07b, 0xa3906c, 0xc2b08b)
					}
					count = 1 + r.intn(2) + int(2.0*drift)
					scale = 0.92
					spread = 0.14 + drift*0.10
				}
			} else if r.chance(stalkChance * (0.12 + 1.05*drift)) {
				kind = 2
				color = pickColor(&r, 0xefd374, 0xdbc251, 0xf8de72)
				switch p.Season {
				case SeasonEarlyWinter:
					color = pickColor(&r, 0xb9a676, 0xa79668, 0xc8b585)
				case SeasonDeepWinter:
					color = pickColor(&r, 0xb3a07b, 0xa3906c, 0xc2b08b)
				}
				count = 1 + r.intn(2) + int(2.0*drift)
				scale = 0.92
				spread = 0.14 + drift*0.10
			}
			centerStart := len(m.Tufts)
			for i := 0; i < count; i++ {
				a := r.rangeFloat(0, 2*math.Pi)
				d := spread * float32(math.Sqrt(float64(i)+0.35)/float64(count))
				px, pz := x+d*float32(math.Cos(float64(a))), z+d*float32(math.Sin(float64(a)))
				y := m.HeightAt(px, pz)
				if y < m.WaterAt(px, pz)+0.04 || m.SampleGrid(m.Slope, px, pz) > 0.58 {
					continue
				}
				// Consume the exact original member draws first so every later
				// center keeps its r02 position, flower or stalk.
				memberScale := r.rangeFloat(0.64, 1.26)
				memberRot := r.rangeFloat(0, 2*math.Pi)
				if kind == 1 {
					// 0.1.5-C: flower clusters use an independent stable layout
					// (asymmetric lobes, size variation, edge gaps).
					fx, fz, sizeMul, rotMul, keep := flowerClusterMember(x, z, spread, p.Seed, i)
					fy := m.HeightAt(fx, fz)
					if !keep || fy < m.WaterAt(fx, fz)+0.04 || m.SampleGrid(m.Slope, fx, fz) > 0.58 {
						continue
					}
					m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{X: fx, Y: fy, Z: fz}, Scale: scale * memberScale * sizeMul, RotY: memberRot + rotMul, Kind: kind, Color: color})
					continue
				}
				m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{X: px, Y: y, Z: pz}, Scale: scale * memberScale, RotY: memberRot, Kind: kind, Color: color})
			}
			// 0.1.5-B: after every member's RNG draws were consumed exactly as
			// before, sift whole ordinary-grass centers only. Flowers/stalks
			// and dressBanks reeds never enter this path; forest-edge and bank
			// weights protect them, and skipped centers cannot shift later RNG.
			if p.Season == SeasonSpring && kind == 0 {
				weight := springGrassSiftWeight(m, x, z, p.Seed, forest, clearing, flowerPatch)
				if coverSiftOut(coverPriority(x, z, p.Seed), weight, coverSiftStrength) {
					m.Tufts = m.Tufts[:centerStart]
				}
			}
		}
	}
}

// Shore stones and reeds use their own random stream, independent of the
// high-altitude rock budget. Partly submerged groups break the waterline.
func (m *Map) dressBanks() {
	r := newRNG(m.Params.Seed ^ 0x7127)
	reeds := []uint32{0x6f8f45, 0x5f8240, 0x8ca35a}
	switch m.Params.Season {
	case SeasonSpring:
		reeds = []uint32{0x78994a, 0x6d8e46, 0x93ad62}
	case SeasonEarlyWinter:
		reeds = []uint32{0xb5a980, 0xa59973, 0xc3b78d}
	case SeasonDeepWinter:
		reeds = []uint32{0xc4baa0, 0xb5ab92, 0xd0c7af}
	}
	l := m.layout()
	stride, cellStep := l.Stride(), l.Step()
	for i, dist := range m.bankDistance {
		high := m.WaterSurface[i] > m.WaterY+0.05
		if dist > 0.65 || m.Heights[i] < m.WaterSurface[i] || !r.chance(0.24) && !high {
			continue
		}
		x, z := float32(i%stride)*cellStep-l.Half, float32(i/stride)*cellStep-l.Half
		stones := high || r.chance(0.48)
		count := 4 + r.intn(6)
		for j := 0; j < count; j++ {
			px, pz := x+r.rangeFloat(-0.85, 0.85), z+r.rangeFloat(-0.85, 0.85)
			y := m.HeightAt(px, pz)
			level := m.WaterAt(px, pz)
			if y < level-0.12 || y > level+0.55 {
				continue
			}
			angle := r.rangeFloat(0, 2*math.Pi)
			if stones {
				s := r.rangeFloat(0.18, 0.43)
				if j == 0 {
					s *= 2.3
				}
				if high {
					s *= 1.4
				}
				m.Rocks = append(m.Rocks, Rock{Pos: Vec3{X: px, Y: y, Z: pz}, Scale: s, RotY: angle, Variant: uint8(r.intn(4)), Color: pickColor(&r, 0x898e86, 0x7a827c, 0x93968b, 0x80857e)})
			} else {
				m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{X: px, Y: y, Z: pz}, Scale: r.rangeFloat(1.15, 2.3), RotY: angle, Color: pickColor(&r, reeds...)})
			}
		}
	}
}
