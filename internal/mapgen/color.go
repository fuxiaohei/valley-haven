package mapgen

import (
	"math"
	"runtime"
	"sync"
)

// SunDir is the direction toward the sun in world space (normalized by the
// renderer). The baked ground shadows in the albedo use the same direction so
// they agree with the real-time lighting of trees and terrain.
var SunDir = [3]float32{0.35, 0.80, -0.50}

// shadowOffsetWorld returns the ground offset of a shadow from a tree canopy
// of the given height, in world units, assuming a flat ground.
func shadowOffsetWorld(height float32) (dx, dz float32) {
	return -SunDir[0] / SunDir[1] * height, -SunDir[2] / SunDir[1] * height
}

type rgb struct{ r, g, b float32 }

func mixRGB(a, b rgb, t float32) rgb {
	t = clamp01(t)
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func (m *Map) renderAlbedo(p Params) {
	size := AlbedoSize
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

	cSand := rgb{0.851, 0.796, 0.588} // #d9cb96
	cWetSand := rgb{0.741, 0.686, 0.502}
	cUnder := rgb{0.204, 0.384, 0.353}

	cPath := rgb{0.788, 0.667, 0.443}      // #c9aa71
	cPathLight := rgb{0.855, 0.753, 0.541} // #dac08a

	cFieldWheat := rgb{0.878, 0.776, 0.310} // #e0c64f
	cFieldWheat2 := rgb{0.780, 0.675, 0.267}
	cFieldCrop := rgb{0.565, 0.753, 0.286} // #90c049
	cFieldCrop2 := rgb{0.475, 0.663, 0.235}
	cFieldFallow := rgb{0.757, 0.663, 0.400}
	cFieldFallow2 := rgb{0.678, 0.588, 0.341}

	cRockLight := rgb{0.824, 0.788, 0.714} // #d2c9b6
	cRockMid := rgb{0.647, 0.616, 0.553}   // #a59d8d
	cRockDark := rgb{0.435, 0.416, 0.373}  // #6f6a5f
	cSnow := rgb{0.965, 0.957, 0.929}
	cSnowShade := rgb{0.831, 0.843, 0.847}

	if earlyWinter {
		cSand = rgb{0.820, 0.800, 0.722}
		cWetSand = rgb{0.640, 0.642, 0.604}
		cUnder = rgb{0.228, 0.360, 0.392}
		cPath = rgb{0.722, 0.662, 0.560}
		cPathLight = rgb{0.818, 0.778, 0.690}
		cFieldWheat = rgb{0.800, 0.756, 0.618}
		cFieldWheat2 = rgb{0.690, 0.650, 0.532}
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
		cFieldWheat = rgb{0.900, 0.912, 0.922}
		cFieldWheat2 = rgb{0.790, 0.832, 0.872}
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

	// Per-pixel base pass: grass / underwater / shore / rock / snow. Rows are
	// independent, so painting runs on a handful of goroutines with identical
	// output regardless of scheduling. Fields and trails are painted in later
	// passes so this hot loop only computes the ground itself.
	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for py := worker; py < size; py += workers {
				v := (float32(py)+0.5)/float32(size)*2 - 1
				z := v * WorldHalf
				for px := 0; px < size; px++ {
					u := (float32(px)+0.5)/float32(size)*2 - 1
					x := u * WorldHalf

					h := m.HeightAt(x, z)
					waterY := m.WaterAt(x, z)
					slope := m.SampleGrid(m.Slope, x, z)
					moisture := m.SampleGrid(m.Moisture, x, z)
					rim := m.SampleGrid(m.Rim, x, z)

					nMacro := fbm(x*0.028+7.1, z*0.028+2.3, seed^0x101, 3)
					nMeso := fbm(x*0.11+1.9, z*0.11+5.7, seed^0x202, 3)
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
						// Short oblique brush marks break up the broad meadow washes.
						stroke := valueNoise(6*x+2*z, 3*z-x, seed^0xdb3)
						blade := (stroke-0.5)*0.093 + grain*0.38
						bladeR, bladeG, bladeB := float32(1), float32(0.83), float32(0.44)
						if winter {
							// Frosted grass and snow drifts take cool blue shadows
							// rather than the warm straw tint used by the other seasons.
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
							// First hoarfrost: patchy pale films on low meadows and
							// rising ground, denser toward the foot of the rim.
							frostNoise := valueNoise(x*0.07+2.7, z*0.07+6.2, seed^0x707)
							frost := smoothstep(0.42, 0.72, 0.48*frostNoise+0.24*nMeso+0.16*nMacro+0.20*smoothstep(0.06, 0.52, rim)+0.12*smoothstep(3, 12, h-waterY))
							if frost > 0 {
								fr := mixRGB(cSnowShade, cSnow, smoothstep(0.35, 0.80, nFine*0.5+frostNoise*0.5))
								col = mixRGB(col, fr, frost*0.68)
							}
						} else if deepWinter {
							// Wind-packed drifts and faint melt hollows keep the
							// snowfield from reading as a flat white fill.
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
						band := fbm(x*0.07+1.3, z*0.07+4.9, seed^0x505, 3)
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
					shade += 0.055 * (fbm(x*0.017+4.4, z*0.017+1.8, seed^0x606, 2) - 0.5)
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
		}(worker)
	}
	wg.Wait()

	// Crop fields: stamp each field's rotated rectangle directly instead of
	// checking every field for every pixel.
	for fi := range m.Fields {
		f := &m.Fields[fi]
		cs := float32(math.Cos(float64(f.Rot)))
		sn := float32(math.Sin(float64(f.Rot)))
		ex := abs32(cs)*f.HalfW + abs32(sn)*f.HalfH
		ez := abs32(sn)*f.HalfW + abs32(cs)*f.HalfH
		px0 := int((f.Center.X-ex+WorldHalf)/WorldSize*float32(size)) - 1
		px1 := int((f.Center.X+ex+WorldHalf)/WorldSize*float32(size)) + 1
		pz0 := int((f.Center.Z-ez+WorldHalf)/WorldSize*float32(size)) - 1
		pz1 := int((f.Center.Z+ez+WorldHalf)/WorldSize*float32(size)) + 1
		if px0 < 0 {
			px0 = 0
		}
		if pz0 < 0 {
			pz0 = 0
		}
		if px1 >= size {
			px1 = size - 1
		}
		if pz1 >= size {
			pz1 = size - 1
		}
		for py := pz0; py <= pz1; py++ {
			v := (float32(py)+0.5)/float32(size)*2 - 1
			z := v * WorldHalf
			for px := px0; px <= px1; px++ {
				u := (float32(px)+0.5)/float32(size)*2 - 1
				x := u * WorldHalf
				if m.HeightAt(x, z) <= m.WaterAt(x, z)+0.12 {
					continue
				}
				dx := x - f.Center.X
				dz := z - f.Center.Z
				lx := dx*cs + dz*sn
				lz := -dx*sn + dz*cs
				qx := abs32(lx) / f.HalfW
				qz := abs32(lz) / f.HalfH
				edge := max32(qx, qz)
				if edge >= 1.0 {
					continue
				}
				fade := 1 - smoothstep(0.95, 1.0, edge)
				if fade <= 0 {
					continue
				}
				var fc rgb
				switch f.Kind {
				case 0: // wheat rows
					nFine := valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303)
					s := 0.5 + 0.5*float32(math.Sin(float64((lx*1.1+lz*0.35)*3.4)))
					fc = mixRGB(cFieldWheat, cFieldWheat2, s*0.8+0.1*(nFine-0.5))
					furrow := float32(math.Abs(math.Sin(float64((lx*1.1 + lz*0.35) * 5.2))))
					if furrow < 0.22 {
						fc = rgb{fc.r * 0.88, fc.g * 0.86, fc.b * 0.80}
					}
				case 1: // green crop rows
					s := 0.5 + 0.5*float32(math.Sin(float64((lx*1.4+lz*0.3)*3.1)))
					fc = mixRGB(cFieldCrop, cFieldCrop2, s)
					furrow := float32(math.Abs(math.Sin(float64((lx*1.4 + lz*0.3) * 5.6))))
					if furrow < 0.25 {
						fc = rgb{fc.r * 0.86, fc.g * 0.88, fc.b * 0.82}
					}
				default: // fallow / tilled
					s := fbm(x*0.4+3.1, z*0.4+7.7, f.Seed, 2)
					fc = mixRGB(cFieldFallow, cFieldFallow2, s)
					row := float32(math.Sin(float64(lx*4.2+lz*1.1))) * 0.5
					fc.r += row * 0.025
					fc.g += row * 0.025
				}
				i := (py*size + px) * 4
				base := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
				out := mixRGB(base, fc, fade*0.93)
				albedo[i] = colorByte(out.r)
				albedo[i+1] = colorByte(out.g)
				albedo[i+2] = colorByte(out.b)
				albedo[i+3] = 0
			}
		}
	}

	// Dirt trails: stamp the mask once, then blend only touched pixels.
	pathMask, pathTouched := m.buildPathMask(size)
	for _, pi := range pathTouched {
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
		// Exposed gravel and a narrower worn center on the outer trails.
		edge := smoothstep(70, 91, max(abs32(x), abs32(z)))
		if edge > 0 {
			chips := valueNoise(x*4.6, z*4.6, seed^0x197)
			stone := smoothstep(0.55, 0.85, chips)
			gravel := mixRGB(rgb{0.59, 0.49, 0.34}, rgb{0.92, 0.85, 0.68}, stone)
			pc = mixRGB(pc, gravel, edge*(0.33+0.54*(1-mask)))
		}
		i := int(pi) * 4
		base := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
		out := mixRGB(base, pc, mask*0.90)
		albedo[i] = colorByte(out.r)
		albedo[i+1] = colorByte(out.g)
		albedo[i+2] = colorByte(out.b)
		albedo[i+3] = 0
	}

	// Bake soft ground shadows from trees, bushes and rocks.
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for i := range m.Trees {
		t := &m.Trees[i]
		rad := 1.48 * t.Scale
		if t.Kind == TreeConifer {
			rad = 1.16 * t.Scale
		}
		dx, dz := shadowOffsetWorld(2.92 * t.Scale)
		// Orient cast shadows with the sun, not the tree's random yaw.
		paintSoftShadow(albedo, size, t.Pos.X+dx, t.Pos.Z+dz, rad+0.64*t.Scale, rad, shadowAngle, 0.27, shadowTint)
		paintSoftShadow(albedo, size, t.Pos.X+dx*0.38, t.Pos.Z+dz*0.38, 1.44*t.Scale, 0.55*t.Scale, shadowAngle, 0.14, shadowTint)
		paintSoftShadow(albedo, size, t.Pos.X, t.Pos.Z, 0.46*t.Scale, 0.46*t.Scale, 0, 0.30, shadowTint)
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		rad := 0.55 * b.Scale
		dx, dz := shadowOffsetWorld(0.55 * b.Scale)
		paintSoftShadow(albedo, size, b.Pos.X+dx, b.Pos.Z+dz, rad*1.3, rad*1.1, b.RotY, 0.18, shadowTint)
	}
	for i := range m.Rocks {
		r := &m.Rocks[i]
		rad := 0.6 * r.Scale
		dx, dz := shadowOffsetWorld(0.45 * r.Scale)
		paintSoftShadow(albedo, size, r.Pos.X+dx, r.Pos.Z+dz, rad*1.25, rad*1.0, r.RotY, 0.22, shadowTint)
	}
	for _, tuft := range m.Tufts {
		radius := 0.24 * tuft.Scale
		paintSoftShadow(albedo, size, tuft.Pos.X-0.07, tuft.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, shadowTint)
	}

	m.Albedo = albedo
}

// buildPathMask rasterizes every trail segment's bounding box into a per-pixel
// mask (0..255), returning the touched pixel indices for the bright color pass.
func (m *Map) buildPathMask(size int) ([]uint8, []int32) {
	mask := make([]uint8, size*size)
	var touched []int32
	seed := m.Params.Seed
	for _, path := range m.Paths {
		for i := 0; i+1 < len(path.Points); i++ {
			a, b := path.Points[i], path.Points[i+1]
			pad := path.Width + 0.45
			px0 := int((min32(a.X, b.X)-pad+WorldHalf)/WorldSize*float32(size)) - 1
			px1 := int((max32(a.X, b.X)+pad+WorldHalf)/WorldSize*float32(size)) + 1
			pz0 := int((min32(a.Z, b.Z)-pad+WorldHalf)/WorldSize*float32(size)) - 1
			pz1 := int((max32(a.Z, b.Z)+pad+WorldHalf)/WorldSize*float32(size)) + 1
			if px0 < 0 {
				px0 = 0
			}
			if pz0 < 0 {
				pz0 = 0
			}
			if px1 >= size {
				px1 = size - 1
			}
			if pz1 >= size {
				pz1 = size - 1
			}
			for py := pz0; py <= pz1; py++ {
				v := (float32(py)+0.5)/float32(size)*2 - 1
				z := v * WorldHalf
				for px := px0; px <= px1; px++ {
					u := (float32(px)+0.5)/float32(size)*2 - 1
					x := u * WorldHalf
					d := pointSegmentDistance(x, z, a.X, a.Z, b.X, b.Z)
					d += (valueNoise(x*0.8+1.7, z*0.8+4.1, seed^0x909) - 0.5) * 0.35
					edge := smoothstep(70, 91, max(abs32(x), abs32(z)))
					d += edge * (valueNoise(x*3.2, z*3.2, seed^0x321) - 0.5) * 0.33
					mk := 1 - smoothstep(path.Width*(0.35+0.22*edge), path.Width, d)
					if mk <= 0 {
						continue
					}
					idx := py*size + px
					v8 := clampByte(mk * 255)
					if v8 > mask[idx] {
						if mask[idx] == 0 {
							touched = append(touched, int32(idx))
						}
						mask[idx] = v8
					}
				}
			}
		}
	}
	return mask, touched
}

func (m *Map) pathMaskAt(x, z float32) float32 {
	best := float32(0)
	for _, path := range m.Paths {
		for i := 0; i+1 < len(path.Points); i++ {
			d := pointSegmentDistance(x, z, path.Points[i].X, path.Points[i].Z, path.Points[i+1].X, path.Points[i+1].Z)
			// Wobble the edge a little so the trail does not look ruler-straight.
			d += (valueNoise(x*0.8+1.7, z*0.8+4.1, m.Params.Seed^0x909) - 0.5) * 0.35
			mask := 1 - smoothstep(path.Width*0.35, path.Width, d)
			if mask > best {
				best = mask
			}
		}
	}
	return best
}

// paintSoftShadow darkens a soft ellipse in the albedo buffer around world
// position (wx,wz). The ellipse is rotated by rot (radians) and lerps toward
// tint, which lets winter snow keep cool blue shadows instead of green ones.
func paintSoftShadow(albedo []byte, size int, wx, wz, rx, rz, rot, strength float32, tint [3]byte) {
	cs := float32(math.Cos(float64(rot)))
	sn := float32(math.Sin(float64(rot)))
	rad := max32(rx, rz) * 1.25
	px0 := int((wx-rad+WorldHalf)/WorldSize*float32(size)) - 1
	px1 := int((wx+rad+WorldHalf)/WorldSize*float32(size)) + 1
	pz0 := int((wz-rad+WorldHalf)/WorldSize*float32(size)) - 1
	pz1 := int((wz+rad+WorldHalf)/WorldSize*float32(size)) + 1
	if px0 < 0 {
		px0 = 0
	}
	if pz0 < 0 {
		pz0 = 0
	}
	if px1 >= size {
		px1 = size - 1
	}
	if pz1 >= size {
		pz1 = size - 1
	}
	for py := pz0; py <= pz1; py++ {
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * WorldHalf
		for px := px0; px <= px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			x := u * WorldHalf
			dx := x - wx
			dz := z - wz
			lx := dx*cs + dz*sn
			lz := -dx*sn + dz*cs
			q := (lx/rx)*(lx/rx) + (lz/rz)*(lz/rz)
			if q >= 1 {
				continue
			}
			if rx > 1 {
				q += (valueNoise(x*2.8, z*2.8, 0x5ca) - 0.5) * 0.26
			}
			fall := 1 - smoothstep(0.37, 1.0, q)
			// Retain cool skylight under overlapping crowns instead of
			// multiplying an already shaded forest floor down to black.
			i := (py*size + px) * 4
			amt := strength * fall * 1.45
			albedo[i] = clampByte(lerp(float32(albedo[i]), float32(tint[0]), amt))
			albedo[i+1] = clampByte(lerp(float32(albedo[i+1]), float32(tint[1]), amt))
			albedo[i+2] = clampByte(lerp(float32(albedo[i+2]), float32(tint[2]), amt))
		}
	}
}

func (m *Map) renderWaterMap() {
	size := WaterMapSize
	pix := make([]byte, size*size*4)
	for py := 0; py < size; py++ {
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * WorldHalf
		for px := 0; px < size; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			x := u * WorldHalf
			h := m.HeightAt(x, z)
			i := (py*size + px) * 4
			depth := clamp01((m.WaterAt(x, z) - h) / 1.35)
			shore := 1 - smoothstep(0.25, 2.6, m.SampleGrid(m.bankDistance, x, z))
			pix[i+0] = clampByte(depth * 255)
			pix[i+1] = clampByte(shore * 255)
			pix[i+2] = colorByte(m.SampleGrid(m.Lake, x, z))
			pix[i+3] = 255
		}
	}
	m.WaterMap = pix
}

func colorByte(v float32) byte {
	return clampByte(v * 255)
}

func clampByte(v float32) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v + 0.5)
}
