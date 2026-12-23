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
		return pickColor(r, 0x719f37, 0x91b83c, 0x84ac39, 0x619940, 0x9eb642, 0x76ae49, 0x669c34)
	case x < gold:
		return pickColor(r, 0xf5c04b, 0xecac3e, 0xdba235, 0xdcbc3f, 0xf3ca53)
	default:
		return pickColor(r, 0xe98643, 0xe99a49, 0xda703d, 0xe88a3b, 0xce6331)
	}
}

func pickConiferColor(r *rng, season int) [3]float32 {
	switch season {
	case SeasonSpring:
		return pickColor(r, 0x5aa36b, 0x64ae74, 0x69b57b, 0x4f9a65, 0x76bd82)
	case SeasonEarlyWinter:
		return pickColor(r, 0x547663, 0x4b6d5a, 0x5f7f6b, 0x456753, 0x5a7c67)
	case SeasonDeepWinter:
		return pickColor(r, 0x396558, 0x335e52, 0x416e62, 0x2e564b, 0x3c6a5c)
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
	// Ground cover and flowers grow in broad drifts instead of uniform speckles.
	flowerBase, flowerDrift, stalkChance, flowerScale := float32(0.018), float32(0.46), float32(0.055), float32(0.92)
	coverFactor := float32(1)
	switch p.Season {
	case SeasonSpring:
		grassPalette = []uint32{0xa9d953, 0xb9e060, 0x96cd4a, 0xc4e46d, 0xa2d456}
		flowerPalette = []uint32{0xfff7f2, 0xffd7e4, 0xf7a8c4, 0xfff1b8, 0xfbd04b, 0xd9c4ff, 0xb8d4ff, 0xff9f8a}
		flowerBase, flowerDrift, stalkChance, flowerScale = 0.032, 0.68, 0.022, 1.0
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
	half := float32(WorldHalf * 0.88)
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
			if !r.chance((0.035 + 0.62*drift) * coverFactor) {
				continue
			}
			kind := uint8(0)
			count := 1 + r.intn(3) + int(3.5*drift*drift+1.5*patch)
			color := pickColor(&r, grassPalette...)
			scale := 0.66 + drift*0.42 + patch*0.10
			spread := float32(0.18) + drift*0.12
			flowerChance := float32(0)
			if flowerBase > 0 || flowerDrift > 0 {
				flowerPatch := smoothstep(0.50, 0.78, fbm(x*0.105+8.2, z*0.105+2.6, p.Seed^0xf1a, 2))
				flowerChance = flowerBase + flowerDrift*flowerPatch*flowerPatch
				if r.chance(flowerChance) {
					kind = 1
					color = pickColor(&r, flowerPalette...)
					count = 5 + r.intn(7) + int(4*flowerPatch)
					scale = flowerScale * (0.88 + 0.24*flowerPatch)
					spread = 0.20 + flowerPatch*0.16
				} else if r.chance(stalkChance * (0.35 + 0.90*drift)) {
					kind = 2
					color = pickColor(&r, 0xefd374, 0xdbc251, 0xf8de72)
					switch p.Season {
					case SeasonEarlyWinter:
						color = pickColor(&r, 0xb9a676, 0xa79668, 0xc8b585)
					case SeasonDeepWinter:
						color = pickColor(&r, 0xb3a07b, 0xa3906c, 0xc2b08b)
					}
					scale = 0.92
				}
			} else if r.chance(stalkChance * (0.35 + 0.90*drift)) {
				kind = 2
				color = pickColor(&r, 0xefd374, 0xdbc251, 0xf8de72)
				scale = 0.92
			}
			for i := 0; i < count; i++ {
				a := r.rangeFloat(0, 2*math.Pi)
				d := r.rangeFloat(spread*0.55, spread) * float32(math.Sqrt(float64(i)))
				px, pz := x+d*float32(math.Cos(float64(a))), z+d*float32(math.Sin(float64(a)))
				y := m.HeightAt(px, pz)
				if y < m.WaterAt(px, pz)+0.04 || m.SampleGrid(m.Slope, px, pz) > 0.58 {
					continue
				}
				m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{X: px, Y: y, Z: pz}, Scale: scale * r.rangeFloat(0.64, 1.26), RotY: r.rangeFloat(0, 2*math.Pi), Kind: kind, Color: color})
			}
		}
	}
}

// Shore stones and reeds use their own random stream, independent of the
// high-altitude rock budget. Partly submerged groups break the waterline.
func (m *Map) dressBanks() {
	r := newRNG(m.Params.Seed ^ 0x7127)
	reeds := []uint32{0x7daa40, 0x699944, 0xa1b943}
	switch m.Params.Season {
	case SeasonSpring:
		reeds = []uint32{0x8cc44d, 0x7ab348, 0xb0d85c}
	case SeasonEarlyWinter:
		reeds = []uint32{0xb5a980, 0xa59973, 0xc3b78d}
	case SeasonDeepWinter:
		reeds = []uint32{0xc4baa0, 0xb5ab92, 0xd0c7af}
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
				m.Rocks = append(m.Rocks, Rock{Pos: Vec3{X: px, Y: y, Z: pz}, Scale: s, RotY: angle, Variant: uint8(r.intn(4)), Color: pickColor(&r, 0x8c8a7c, 0x7c8076, 0x99917f, 0x878577)})
			} else {
				m.Tufts = append(m.Tufts, Tuft{Pos: Vec3{X: px, Y: y, Z: pz}, Scale: r.rangeFloat(1.15, 2.3), RotY: angle, Color: pickColor(&r, reeds...)})
			}
		}
	}
}
