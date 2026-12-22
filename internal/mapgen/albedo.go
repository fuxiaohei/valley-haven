package mapgen

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

type tileField struct {
	center   Vec2
	halfW    float32
	halfH    float32
	kind     int
	seed     uint64
	cs, sn   float32
	poly     []Vec2
	px0, px1 int
	pz0, pz1 int
}

// fieldWheatColors returns the two alternating wheat-stripe colors for the
// given season. Shared by full map generation and incremental farm painting.
func fieldWheatColors(season int) (rgb, rgb) {
	c1 := rgb{0.878, 0.776, 0.310}
	c2 := rgb{0.780, 0.675, 0.267}
	switch season {
	case SeasonEarlyWinter:
		c1 = rgb{0.800, 0.756, 0.618}
		c2 = rgb{0.690, 0.650, 0.532}
	case SeasonDeepWinter:
		c1 = rgb{0.900, 0.912, 0.922}
		c2 = rgb{0.790, 0.832, 0.872}
	}
	return c1, c2
}

// renderAlbedo paints the sRGB albedo plus alpha detail mask in independent
// world tiles. Tiles whose input signatures match base (same seed, season and
// resolution) are copied without repainting. Completed tiles are passed to
// onTile as soon as they are ready so the caller can stream them to the GPU.
func (m *Map) renderAlbedo(p Params, base *Map, onTile func(AlbedoTileUpdate)) {
	size := m.AlbedoResolution()
	albedo := make([]byte, size*size*4)
	seed := p.Seed
	waterY := m.WaterY
	snowLine := waterY + p.MountainHeight*0.78
	snowRimMin := float32(0.35)
	slopeCut := float32(0.58)
	winter := p.Season == SeasonEarlyWinter || p.Season == SeasonDeepWinter
	earlyWinter := p.Season == SeasonEarlyWinter
	deepWinter := p.Season == SeasonDeepWinter
	if earlyWinter {
		snowLine = waterY + p.MountainHeight*0.50
		snowRimMin = 0.20
		slopeCut = 0.72
	} else if deepWinter {
		snowLine = waterY + p.MountainHeight*0.20
		snowRimMin = 0.08
		slopeCut = 0.80
	}

	cDry := rgb{0.778, 0.806, 0.406}
	cLight := rgb{0.691, 0.784, 0.354}
	cMid := rgb{0.577, 0.731, 0.315}
	cLush := rgb{0.441, 0.672, 0.293}
	cDeep := rgb{0.346, 0.582, 0.259}
	switch p.Season {
	case SeasonSpring:
		cDry = rgb{0.760, 0.842, 0.431}
		cLight = rgb{0.682, 0.828, 0.392}
		cMid = rgb{0.561, 0.773, 0.341}
		cLush = rgb{0.396, 0.686, 0.298}
		cDeep = rgb{0.302, 0.592, 0.267}
	case SeasonLate:
		cLight = rgb{0.754, 0.750, 0.367}
		cMid = rgb{0.646, 0.707, 0.314}
	case SeasonSummer:
		cMid = rgb{0.546, 0.781, 0.301}
	case SeasonEarlyWinter:
		cDry = rgb{0.760, 0.752, 0.700}
		cLight = rgb{0.704, 0.728, 0.682}
		cMid = rgb{0.626, 0.674, 0.640}
		cLush = rgb{0.548, 0.620, 0.596}
		cDeep = rgb{0.466, 0.552, 0.542}
	case SeasonDeepWinter:
		cDry = rgb{0.800, 0.846, 0.886}
		cLight = rgb{0.880, 0.912, 0.940}
		cMid = rgb{0.916, 0.938, 0.956}
		cLush = rgb{0.854, 0.896, 0.934}
		cDeep = rgb{0.774, 0.842, 0.900}
	}

	cSand := rgb{0.851, 0.796, 0.588}
	cWetSand := rgb{0.741, 0.686, 0.502}
	cUnder := rgb{0.204, 0.384, 0.353}

	cPath := rgb{0.788, 0.667, 0.443}
	cPathLight := rgb{0.855, 0.753, 0.541}

	cFieldWheat, cFieldWheat2 := fieldWheatColors(p.Season)
	cFieldCrop := rgb{0.565, 0.753, 0.286}
	cFieldCrop2 := rgb{0.475, 0.663, 0.235}
	cFieldFallow := rgb{0.757, 0.663, 0.400}
	cFieldFallow2 := rgb{0.678, 0.588, 0.341}

	cRockLight := rgb{0.824, 0.788, 0.714}
	cRockMid := rgb{0.647, 0.616, 0.553}
	cRockDark := rgb{0.435, 0.416, 0.373}
	cSnow := rgb{0.965, 0.957, 0.929}
	cSnowShade := rgb{0.831, 0.843, 0.847}

	if earlyWinter {
		cSand = rgb{0.820, 0.800, 0.722}
		cWetSand = rgb{0.640, 0.642, 0.604}
		cUnder = rgb{0.228, 0.360, 0.392}
		cPath = rgb{0.722, 0.662, 0.560}
		cPathLight = rgb{0.818, 0.778, 0.690}
		cFieldCrop = rgb{0.640, 0.706, 0.640}
		cFieldCrop2 = rgb{0.548, 0.618, 0.566}
		cFieldFallow = rgb{0.716, 0.688, 0.616}
		cFieldFallow2 = rgb{0.626, 0.600, 0.542}
		cRockLight = rgb{0.822, 0.804, 0.764}
		cRockMid = rgb{0.622, 0.624, 0.594}
		cRockDark = rgb{0.420, 0.432, 0.420}
		cSnow = rgb{0.944, 0.952, 0.958}
		cSnowShade = rgb{0.804, 0.852, 0.900}
	} else if deepWinter {
		cSand = rgb{0.840, 0.872, 0.892}
		cWetSand = rgb{0.672, 0.742, 0.800}
		cUnder = rgb{0.402, 0.562, 0.662}
		cPath = rgb{0.790, 0.822, 0.850}
		cPathLight = rgb{0.880, 0.902, 0.922}
		cFieldCrop = rgb{0.852, 0.882, 0.870}
		cFieldCrop2 = rgb{0.752, 0.812, 0.840}
		cFieldFallow = rgb{0.880, 0.902, 0.922}
		cFieldFallow2 = rgb{0.782, 0.822, 0.862}
		cRockLight = rgb{0.860, 0.860, 0.852}
		cRockMid = rgb{0.642, 0.672, 0.702}
		cRockDark = rgb{0.422, 0.452, 0.492}
		cSnow = rgb{0.970, 0.974, 0.976}
		cSnowShade = rgb{0.820, 0.880, 0.940}
	}

	shadowTint := [3]byte{52, 78, 48}
	if earlyWinter {
		shadowTint = [3]byte{58, 72, 84}
	} else if deepWinter {
		shadowTint = [3]byte{92, 122, 170}
	}

	smooth := smoothNoiseFor(seed)
	// All shipped albedo sizes are divisible by AlbedoTileGrid. If a future
	// resolution is not, fall back to one whole-image tile so no pixels are
	// skipped; the renderer will simply reject the oversized tile and do a
	// normal full upload instead of streaming.
	grid := AlbedoTileGrid
	if size%grid != 0 {
		grid = 1
	}
	tileCount := grid * grid
	tilePx := size / grid

	// Decide which tiles can be copied from the previous map.
	reuse := make([]bool, tileCount)
	reusePossible := grid == AlbedoTileGrid && base != nil && base != m &&
		base.AlbedoResolution() == size &&
		base.Params.Seed == p.Seed &&
		base.Params.Season == p.Season &&
		len(base.Albedo) == len(albedo)
	reused := 0
	if reusePossible {
		for i := range reuse {
			reuse[i] = base.AlbedoTileSigs[i] == m.AlbedoTileSigs[i]
			if reuse[i] {
				reused++
			}
		}
	}
	m.AlbedoReusedTiles = reused

	// Precompute natural field + painted farm overlays with pixel bounding boxes.
	fields := make([]tileField, 0, len(m.Fields)+len(m.Structures))
	clampTileBox := func(tf *tileField, minX, minZ, maxX, maxZ float32) {
		tf.px0 = int((minX+WorldHalf)/WorldSize*float32(size)) - 1
		tf.px1 = int((maxX+WorldHalf)/WorldSize*float32(size)) + 1
		tf.pz0 = int((minZ+WorldHalf)/WorldSize*float32(size)) - 1
		tf.pz1 = int((maxZ+WorldHalf)/WorldSize*float32(size)) + 1
		if tf.px0 < 0 {
			tf.px0 = 0
		}
		if tf.pz0 < 0 {
			tf.pz0 = 0
		}
		if tf.px1 >= size {
			tf.px1 = size - 1
		}
		if tf.pz1 >= size {
			tf.pz1 = size - 1
		}
	}
	for fi := range m.Fields {
		f := &m.Fields[fi]
		cs := float32(math.Cos(float64(f.Rot)))
		sn := float32(math.Sin(float64(f.Rot)))
		ex := abs32(cs)*f.HalfW + abs32(sn)*f.HalfH
		ez := abs32(sn)*f.HalfW + abs32(cs)*f.HalfH
		tf := tileField{
			center: f.Center, halfW: f.HalfW, halfH: f.HalfH,
			kind: f.Kind, seed: f.Seed, cs: cs, sn: sn,
		}
		clampTileBox(&tf, f.Center.X-ex, f.Center.Z-ez, f.Center.X+ex, f.Center.Z+ez)
		fields = append(fields, tf)
	}
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != StructureFarm || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := polyBounds(st.Poly)
		tf := tileField{
			center: Vec2{X: st.Pos.X, Z: st.Pos.Z},
			kind:   0, seed: st.Seed, cs: 1, sn: 0, poly: st.Poly,
		}
		clampTileBox(&tf, minX, minZ, maxX, maxZ)
		fields = append(fields, tf)
	}

	// Path mask pixels bucketed by tile, preserving original touch order.
	pathMask, pathByTile := m.buildPathMaskBuckets(size, grid)

	// Tuft shadow indices bucketed by the tiles they can touch.
	tuftByTile := make([][]int, tileCount)
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		cx := t.Pos.X - 0.07
		cz := t.Pos.Z + 0.10
		radius := float32(0.24) * t.Scale
		bound := radius*1.38*1.25 + 0.5
		tx0, tx1 := tileRange(cx-bound, cx+bound, grid)
		ty0, ty1 := tileRange(cz-bound, cz+bound, grid)
		for ty := ty0; ty <= ty1; ty++ {
			for tx := tx0; tx <= tx1; tx++ {
				tuftByTile[ty*grid+tx] = append(tuftByTile[ty*grid+tx], ti)
			}
		}
	}

	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	var nextTile atomic.Int32
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				ti := int(nextTile.Add(1)) - 1
				if ti >= tileCount {
					return
				}
				if m.aborted() {
					return
				}
				tx := ti % grid
				ty := ti / grid
				px0 := tx * tilePx
				px1 := px0 + tilePx
				py0 := ty * tilePx
				py1 := py0 + tilePx

				if reuse[ti] {
					rowBytes := tilePx * 4
					for py := py0; py < py1; py++ {
						src := (py*size + px0) * 4
						copy(albedo[src:src+rowBytes], base.Albedo[src:src+rowBytes])
					}
				} else {
					// Base per-pixel paint pass inside this tile.
					for py := py0; py < py1; py++ {
						if py&15 == 0 && m.aborted() {
							return
						}
						v := (float32(py)+0.5)/float32(size)*2 - 1
						z := v * WorldHalf
						for px := px0; px < px1; px++ {
							u := (float32(px)+0.5)/float32(size)*2 - 1
							x := u * WorldHalf

							h := m.HeightAt(x, z)
							waterY := m.WaterAt(x, z)
							slope := m.SampleGrid(m.Slope, x, z)
							moisture := m.SampleGrid(m.Moisture, x, z)
							rim := m.SampleGrid(m.Rim, x, z)

							nMacro := sampleSmoothNoise(smooth.macro, x, z)
							nMeso := sampleSmoothNoise(smooth.meso, x, z)
							nFine := valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303)
							grain := (nFine - 0.5) * 0.10

							var col rgb
							meadow := float32(0)
							if h < waterY {
								t := clamp01((waterY-h)/1.8 + 0.2*(nMeso-0.5))
								col = mixRGB(cUnder, cWetSand, (1-t)*0.35)
							} else {
								t := clamp01(0.52 + 0.37*(moisture-0.71) + 0.72*(nMacro-0.5) + 0.47*(nMeso-0.5) + 0.16*(nFine-0.5))
								switch {
								case t < 0.3:
									col = mixRGB(cDry, cLight, t/0.3)
								case t < 0.55:
									col = mixRGB(cLight, cMid, (t-0.3)/0.25)
								case t < 0.78:
									col = mixRGB(cMid, cLush, (t-0.55)/0.23)
								default:
									col = mixRGB(cLush, cDeep, (t-0.78)/0.22)
								}
								col.r += (nMeso - 0.5) * 0.055
								col.g += (nMeso - 0.5) * 0.04
								col.b += (nMacro - 0.5) * 0.02
								stroke := valueNoise(6*x+2*z, 3*z-x, seed^0xdb3)
								blade := (stroke-0.5)*0.093 + grain*0.38
								bladeR, bladeG, bladeB := float32(1), float32(0.83), float32(0.44)
								if winter {
									bladeR, bladeG, bladeB = 0.56, 0.66, 0.80
								}
								col.r += blade * bladeR
								col.g += blade * bladeG
								col.b += blade * bladeB

								distance := m.SampleGrid(m.bankDistance, x, z)
								shoreNoise := (nMeso-0.5)*1.6 + (nFine-0.5)*0.77 + (stroke-0.5)*0.24
								sand := 1 - smoothstep(0.64, 1.98, distance+shoreNoise)
								meadow = 1 - sand
								if sand > 0 {
									sc := mixRGB(cWetSand, cSand, smoothstep(0.0, 0.45, h-waterY))
									sc.r += grain * 0.6
									sc.g += grain * 0.6
									col = mixRGB(col, sc, sand)
								}
								if earlyWinter {
									frostNoise := valueNoise(x*0.07+2.7, z*0.07+6.2, seed^0x707)
									frost := smoothstep(0.42, 0.72, 0.48*frostNoise+0.24*nMeso+0.16*nMacro+0.20*smoothstep(0.06, 0.52, rim)+0.12*smoothstep(3, 12, h-waterY))
									if frost > 0 {
										fr := mixRGB(cSnowShade, cSnow, smoothstep(0.35, 0.80, nFine*0.5+frostNoise*0.5))
										col = mixRGB(col, fr, frost*0.68)
									}
								} else if deepWinter {
									drift := valueNoise(x*0.055+5.3, z*0.055+1.7, seed^0x808)
									col = mixRGB(col, rgb{0.860, 0.906, 0.946}, smoothstep(0.50, 0.84, drift)*0.46)
									hollow := valueNoise(x*0.12+8.4, z*0.12+2.9, seed^0x818)
									col = mixRGB(col, rgb{0.776, 0.836, 0.886}, smoothstep(0.58, 0.86, hollow)*0.30)
									spark := valueNoise(x*1.7+3.1, z*1.7+6.7, seed^0x909)
									col.r += (spark - 0.5) * 0.020
									col.g += (spark - 0.5) * 0.020
									col.b += (spark - 0.5) * 0.016
								}
							}

							mountainAmt := smoothstep(0.24, 0.58, rim+(nMeso-0.5)*0.18)
							cliffAmt := smoothstep(0.58, 1.10, slope+(nMeso-0.5)*0.22)
							rockAmt := max32(mountainAmt, cliffAmt)
							if rockAmt > 0 {
								band := sampleSmoothNoise(smooth.band, x, z)
								strata := 0.5 + 0.5*float32(math.Sin(float64(h*0.55+band*5.5+x*0.015)))
								rc := mixRGB(cRockDark, cRockMid, smoothstep(0.1, 0.75, strata))
								rc = mixRGB(rc, cRockLight, smoothstep(0.55, 0.95, nFine*0.5+band*0.5))
								rc.r += (nMeso - 0.5) * 0.06
								rc.g += (nMeso - 0.5) * 0.06
								rc.b += (nMeso - 0.5) * 0.05
								col = mixRGB(col, rc, rockAmt*0.96)
							}
							if h > snowLine-1.5 && rim > snowRimMin {
								snowAmt := smoothstep(snowLine-2.0, snowLine+2.5, h+(nMeso-0.5)*1.5)
								snowAmt *= 1 - slopeCut*smoothstep(0.95, 1.65, slope)
								if snowAmt > 0 {
									sn := mixRGB(cSnowShade, cSnow, smoothstep(0.35, 0.85, nFine*0.5+nMeso*0.5))
									col = mixRGB(col, sn, snowAmt)
								}
							}

							shade := 1 - 0.10*smoothstep(0.35, 0.85, rim)
							shade += 0.055 * (sampleSmoothNoise(smooth.shade, x, z) - 0.5)
							col.r *= shade
							col.g *= shade
							col.b *= shade

							detail := float32(1)
							if earlyWinter {
								detail = 0.42
							} else if deepWinter {
								detail = 0
							}
							i := (py*size + px) * 4
							albedo[i+0] = colorByte(col.r)
							albedo[i+1] = colorByte(col.g)
							albedo[i+2] = colorByte(col.b)
							albedo[i+3] = colorByte(meadow * detail * (1 - rockAmt))
						}
					}

					// Crop field overlays clipped to this tile.
					for fi := range fields {
						if m.aborted() {
							return
						}
						fd := &fields[fi]
						if fd.px0 >= px1 || fd.px1 < px0 || fd.pz0 >= py1 || fd.pz1 < py0 {
							continue
						}
						cs, sn := fd.cs, fd.sn
						fpz0 := max(fd.pz0, py0)
						fpz1 := min(fd.pz1, py1-1)
						fpx0 := max(fd.px0, px0)
						fpx1 := min(fd.px1, px1-1)
						for py := fpz0; py <= fpz1; py++ {
							v := (float32(py)+0.5)/float32(size)*2 - 1
							z := v * WorldHalf
							for px := fpx0; px <= fpx1; px++ {
								u := (float32(px)+0.5)/float32(size)*2 - 1
								x := u * WorldHalf
								if m.HeightAt(x, z) <= m.WaterAt(x, z)+0.12 {
									continue
								}
								dx := x - fd.center.X
								dz := z - fd.center.Z
								lx := dx*cs + dz*sn
								lz := -dx*sn + dz*cs
								var fade float32
								if len(fd.poly) > 0 {
									if !pointInPoly(x, z, fd.poly) {
										continue
									}
									dist := polygonEdgeDistance(x, z, fd.poly)
									fade = 0.52 + 0.48*smoothstep(0, 0.32, dist)
								} else {
									qx := abs32(lx) / fd.halfW
									qz := abs32(lz) / fd.halfH
									edge := max32(qx, qz)
									if edge >= 1.0 {
										continue
									}
									fade = 1 - smoothstep(0.95, 1.0, edge)
									if fade <= 0 {
										continue
									}
								}
								var fc rgb
								switch fd.kind {
								case 0:
									nFine := valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303)
									s := 0.5 + 0.5*float32(math.Sin(float64((lx*1.1+lz*0.35)*3.4)))
									fc = mixRGB(cFieldWheat, cFieldWheat2, s*0.8+0.1*(nFine-0.5))
									furrow := float32(math.Abs(math.Sin(float64((lx*1.1 + lz*0.35) * 5.2))))
									if furrow < 0.22 {
										fc = rgb{fc.r * 0.88, fc.g * 0.86, fc.b * 0.80}
									}
								case 1:
									s := 0.5 + 0.5*float32(math.Sin(float64((lx*1.4+lz*0.3)*3.1)))
									fc = mixRGB(cFieldCrop, cFieldCrop2, s)
									furrow := float32(math.Abs(math.Sin(float64((lx*1.4 + lz*0.3) * 5.6))))
									if furrow < 0.25 {
										fc = rgb{fc.r * 0.86, fc.g * 0.88, fc.b * 0.82}
									}
								default:
									s := fbm(x*0.4+3.1, z*0.4+7.7, fd.seed, 2)
									fc = mixRGB(cFieldFallow, cFieldFallow2, s)
									row := float32(math.Sin(float64(lx*4.2+lz*1.1))) * 0.5
									fc.r += row * 0.025
									fc.g += row * 0.025
								}
								i := (py*size + px) * 4
								baseCol := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
								out := mixRGB(baseCol, fc, fade*0.93)
								albedo[i] = colorByte(out.r)
								albedo[i+1] = colorByte(out.g)
								albedo[i+2] = colorByte(out.b)
								albedo[i+3] = 0
							}
						}
					}

					// Dirt trail pixels belonging to this tile.
					for j, pi := range pathByTile[ti] {
						if j&255 == 255 && m.aborted() {
							return
						}
						px := int(pi) % size
						py := int(pi) / size
						u := (float32(px)+0.5)/float32(size)*2 - 1
						v := (float32(py)+0.5)/float32(size)*2 - 1
						x := u * WorldHalf
						z := v * WorldHalf
						h := m.HeightAt(x, z)
						slope := m.SampleGrid(m.Slope, x, z)
						if h <= m.WaterAt(x, z)+0.15 || slope >= 1.2 {
							continue
						}
						mask := float32(pathMask[pi]) / 255
						if mask <= 0 {
							continue
						}
						pn := fbm(x*0.5+2.2, z*0.5+9.4, seed^0x404, 2)
						pc := mixRGB(cPath, cPathLight, smoothstep(0.35, 0.75, pn))
						grain := (valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303) - 0.5) * 0.10
						pc.r += grain * 0.8
						pc.g += grain * 0.8
						pc.b += grain * 0.5
						edge := smoothstep(70, 91, max(abs32(x), abs32(z)))
						if edge > 0 {
							chips := valueNoise(x*4.6, z*4.6, seed^0x197)
							stone := smoothstep(0.55, 0.85, chips)
							gravel := mixRGB(rgb{0.59, 0.49, 0.34}, rgb{0.92, 0.85, 0.68}, stone)
							pc = mixRGB(pc, gravel, edge*(0.33+0.54*(1-mask)))
						}
						i := int(pi) * 4
						baseCol := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
						out := mixRGB(baseCol, pc, mask*0.90)
						albedo[i] = colorByte(out.r)
						albedo[i+1] = colorByte(out.g)
						albedo[i+2] = colorByte(out.b)
						albedo[i+3] = 0
					}

					// Tuft contact shadows clipped to this tile.
					for _, tIndex := range tuftByTile[ti] {
						t := &m.Tufts[tIndex]
						radius := float32(0.24) * t.Scale
						paintSoftShadow(albedo, size, t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, shadowTint, px0, py0, px1, py1)
					}
				}

				if onTile != nil {
					rowBytes := tilePx * 4
					pix := make([]byte, tilePx*tilePx*4)
					for row := 0; row < tilePx; row++ {
						src := ((py0+row)*size + px0) * 4
						copy(pix[row*rowBytes:(row+1)*rowBytes], albedo[src:src+rowBytes])
					}
					onTile(AlbedoTileUpdate{Resolution: size, Index: ti, Size: tilePx, Pixels: pix})
				}
			}
		}()
	}
	wg.Wait()
	if m.aborted() {
		return
	}
	m.Albedo = albedo
}

func tileRange(minV, maxV float32, grid int) (int, int) {
	tileWorld := float32(WorldSize) / float32(grid)
	a := int(math.Floor(float64((minV + WorldHalf) / tileWorld)))
	b := int(math.Floor(float64((maxV + WorldHalf) / tileWorld)))
	if a < 0 {
		a = 0
	}
	if b >= grid {
		b = grid - 1
	}
	if a >= grid {
		a = grid - 1
	}
	if b < 0 {
		b = 0
	}
	return a, b
}
