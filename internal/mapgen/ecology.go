package mapgen

import "math"

// Groves share part of their seasonal timing. The rest is per-tree so a grove
// changes color gradually rather than all trees switching at its boundary.
func foliageColor(r *rng, season int, grove float32) [3]float32 {
	x := r.float()*0.69 + grove*0.31
	if season == SeasonSpring {
		// Fresh lime greens with a band of blossoming pink/cream crowns and a
		// few chartreuse tips; grove noise makes blossom clusters contiguous.
		switch {
		case x < 0.70:
			return pickColor(r, 0x7fbf4a, 0x94cd58, 0x6fb344, 0xa3d665, 0x88c452, 0x99d05e)
		case x < 0.855:
			return pickColor(r, 0xffe4ec, 0xf7bfd1, 0xffd4df, 0xf4aec7, 0xfff0e6)
		default:
			return pickColor(r, 0xc7dc5b, 0xd3e46a, 0xb9d24f, 0xdfe97c)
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
		return pickColor(r, 0x719f37, 0x91b83c, 0x84ac39, 0x619940, 0x9eb642, 0x76ae49, 0x669c34)
	case x < gold:
		return pickColor(r, 0xf5c04b, 0xecac3e, 0xdba235, 0xdcbc3f, 0xf3ca53)
	default:
		return pickColor(r, 0xe98643, 0xe99a49, 0xda703d, 0xe88a3b, 0xce6331)
	}
}

func pickConiferColor(r *rng, season int) [3]float32 {
	if season == SeasonSpring {
		return pickColor(r, 0x5aa36b, 0x64ae74, 0x69b57b, 0x4f9a65, 0x76bd82)
	}
	return pickColor(r, 0x49905c, 0x529966, 0x539e70, 0x3f835a, 0x67ab72)
}

func pickColor(r *rng, colors ...uint32) [3]float32 {
	c := colors[r.intn(len(colors))]
	jitter := r.rangeFloat(-0.034, 0.034)
	return [3]float32{clamp01(float32(c>>16)/255 + jitter), clamp01(float32(c>>8&255)/255 + jitter), clamp01(float32(c&255)/255 + jitter)}
}

// Broad swaths of longer grass, with small single-species drifts rather than
// isolated multicolored dots. Test every offset, not just the cluster center.
func (m *Map) placeGroundCover(p Params) {
	r := newRNG(p.Seed ^ 0x5ed9)
	grassPalette := []uint32{0x8cb93e, 0xa6c849, 0x77aa36, 0xadc04c, 0x90b743}
	flowerPalette := []uint32{0xfff9db, 0xfff8ee, 0xfbd04b, 0xff8867, 0x9f9afa, 0x8cb6fc}
	flowerChance, stalkChance, flowerScale := float32(0.031), float32(0.055), float32(0.92)
	if p.Season == SeasonSpring {
		grassPalette = []uint32{0xa9d953, 0xb9e060, 0x96cd4a, 0xc4e46d, 0xa2d456}
		flowerPalette = []uint32{0xfff7f2, 0xffd7e4, 0xf7a8c4, 0xfff1b8, 0xfbd04b, 0xd9c4ff, 0xb8d4ff, 0xff9f8a}
		flowerChance, stalkChance, flowerScale = 0.095, 0.022, 1.0
	}
	const step = float32(0.88)
	half := float32(WorldHalf * 0.88)
	for gz := -half; gz < half; gz += step {
		for gx := -half; gx < half; gx += step {
			x, z := gx+r.float()*step, gz+r.float()*step
			h := m.HeightAt(x, z) - m.WaterAt(x, z)
			if h < 0.05 || h > 5.2 || m.SampleGrid(m.Slope, x, z) > 0.56 {
				continue
			}
			patch := smoothstep(0.31, 0.72, fbm(x*0.18, z*0.18, p.Seed^0x419, 2))
			if !r.chance(0.075 + 0.66*patch) {
				continue
			}
			kind := uint8(0)
			count := 1 + r.intn(3) + int(3*patch*patch)
			color := pickColor(&r, grassPalette...)
			scale := 0.63 + patch*0.48
			if r.chance(flowerChance) {
				kind = 1
				color = pickColor(&r, flowerPalette...)
				count = 4 + r.intn(9)
				scale = flowerScale
			} else if r.chance(stalkChance) {
				kind = 2
				color = pickColor(&r, 0xefd374, 0xdbc251, 0xf8de72)
				scale = 0.92
			}
			for i := 0; i < count; i++ {
				a := r.rangeFloat(0, 2*math.Pi)
				d := r.rangeFloat(0.16, 0.39) * float32(math.Sqrt(float64(i)))
				px, pz := x+d*float32(math.Cos(float64(a))), z+d*float32(math.Sin(float64(a)))
				y := m.HeightAt(px, pz)
				if y < m.WaterAt(px, pz)+0.04 || m.SampleGrid(m.Slope, px, pz) > 0.58 || m.PathDistance(px, pz) < 1 || m.FieldAt(px, pz, 0.25) != nil {
					continue
				}
				m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{px, y, pz}, Scale: scale * r.rangeFloat(0.64, 1.26), RotY: r.rangeFloat(0, 2*math.Pi), Kind: kind, Color: color})
			}
		}
	}
}

// Shore stones and reeds use their own random stream, independent of the
// high-altitude rock budget. Partly submerged groups break the waterline.
func (m *Map) dressBanks() {
	r := newRNG(m.Params.Seed ^ 0x7127)
	reeds := []uint32{0x7daa40, 0x699944, 0xa1b943}
	if m.Params.Season == SeasonSpring {
		reeds = []uint32{0x8cc44d, 0x7ab348, 0xb0d85c}
	}
	for i, dist := range m.bankDistance {
		high := m.WaterSurface[i] > m.WaterY+0.05
		if dist > 0.65 || m.Heights[i] < m.WaterSurface[i] || !r.chance(0.24) && !high {
			continue
		}
		x, z := float32(i%gridCount)*cellSize-WorldHalf, float32(i/gridCount)*cellSize-WorldHalf
		stones := high || r.chance(0.48)
		count := 4 + r.intn(6)
		for j := 0; j < count; j++ {
			px, pz := x+r.rangeFloat(-0.85, 0.85), z+r.rangeFloat(-0.85, 0.85)
			y := m.HeightAt(px, pz)
			level := m.WaterAt(px, pz)
			if y < level-0.12 || y > level+0.55 || m.FieldAt(px, pz, 0.35) != nil || m.PathDistance(px, pz) < 1.1 {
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
				m.Rocks = append(m.Rocks, Rock{Pos: Vec3{px, y, pz}, Scale: s, RotY: angle, Variant: uint8(r.intn(4)), Color: pickColor(&r, 0xb8b3a1, 0x9e9d90, 0xd6c7ae)})
			} else {
				m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{px, y, pz}, Scale: r.rangeFloat(1.15, 2.3), RotY: angle, Color: pickColor(&r, reeds...)})
			}
		}
	}
}
