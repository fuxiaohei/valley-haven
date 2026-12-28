package mapgen

import "math"

// groundStyle captures the season palette, snow thresholds and cached smooth
// noise shared by the full albedo renderer and incremental yard repainting.
// Both paths call pixel so their output stays byte-for-byte identical.
type groundStyle struct {
	seed                            uint64
	layout                          Layout
	smooth                          *smoothNoiseFields
	winter, earlyWinter, deepWinter bool
	snowLine, snowRimMin, slopeCut  float32

	cDry, cLight, cMid, cLush, cDeep rgb
	cSand, cWetSand, cUnder          rgb
	cRockLight, cRockMid, cRockDark  rgb
	cSnow, cSnowShade                rgb
	cWinterDrift, cWinterHollow      rgb

	shadowTint [3]byte
}

func (m *Map) newGroundStyle() *groundStyle {
	p := m.Params
	seed := p.Seed
	waterY := m.WaterY
	snowLine := waterY + p.MountainHeight*0.78
	snowRimMin := float32(0.35)
	slopeCut := float32(0.58)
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
	g := &groundStyle{
		seed:        seed,
		layout:      m.layout(),
		smooth:      smoothNoiseFor(seed, m.layout()),
		winter:      earlyWinter || deepWinter,
		earlyWinter: earlyWinter,
		deepWinter:  deepWinter,
		snowLine:    snowLine,
		snowRimMin:  snowRimMin,
		slopeCut:    slopeCut,
	}
	// Every seasonal base colour comes from the active theme palette. The
	// switch, winter overrides and snow thresholds above are rules and stay
	// shared; only the resulting colours moved to internal/theme.
	gp := m.PaintPalette().Ground[p.Season]
	g.cDry = mapRGB(gp.Dry)
	g.cLight = mapRGB(gp.Light)
	g.cMid = mapRGB(gp.Mid)
	g.cLush = mapRGB(gp.Lush)
	g.cDeep = mapRGB(gp.Deep)
	g.cSand = mapRGB(gp.Sand)
	g.cWetSand = mapRGB(gp.WetSand)
	g.cUnder = mapRGB(gp.Under)
	g.cRockLight = mapRGB(gp.RockLight)
	g.cRockMid = mapRGB(gp.RockMid)
	g.cRockDark = mapRGB(gp.RockDark)
	g.cSnow = mapRGB(gp.Snow)
	g.cSnowShade = mapRGB(gp.SnowShade)
	g.cWinterDrift = mapRGB(gp.DeepDrift)
	g.cWinterHollow = mapRGB(gp.DeepHollow)
	g.shadowTint = gp.ShadowTint
	return g
}

// pixel returns one base ground colour and its detail-mask alpha, before any
// farm wheat, yard lawn or baked tuft-shadow overlays.
func (g *groundStyle) pixel(m *Map, x, z float32) (rgb, float32) {
	seed := g.seed
	h := m.HeightAt(x, z)
	waterY := m.WaterAt(x, z)
	slope := m.SampleGrid(m.Slope, x, z)
	moisture := m.SampleGrid(m.Moisture, x, z)
	rim := m.SampleGrid(m.Rim, x, z)

	nMacro := sampleSmoothNoise(g.smooth.macro, x, z, g.layout)
	nMeso := sampleSmoothNoise(g.smooth.meso, x, z, g.layout)
	nFine := valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303)
	grain := (nFine - 0.5) * 0.10

	var col rgb
	meadow := float32(0)
	if h < waterY {
		t := clamp01((waterY-h)/1.8 + 0.2*(nMeso-0.5))
		col = mixRGB(g.cUnder, g.cWetSand, (1-t)*0.35)
	} else {
		t := clamp01(0.52 + 0.37*(moisture-0.71) + 0.72*(nMacro-0.5) + 0.47*(nMeso-0.5) + 0.16*(nFine-0.5))
		switch {
		case t < 0.3:
			col = mixRGB(g.cDry, g.cLight, t/0.3)
		case t < 0.55:
			col = mixRGB(g.cLight, g.cMid, (t-0.3)/0.25)
		case t < 0.78:
			col = mixRGB(g.cMid, g.cLush, (t-0.55)/0.23)
		default:
			col = mixRGB(g.cLush, g.cDeep, (t-0.78)/0.22)
		}
		col.r += (nMeso - 0.5) * 0.055
		col.g += (nMeso - 0.5) * 0.04
		col.b += (nMacro - 0.5) * 0.02
		stroke := valueNoise(6*x+2*z, 3*z-x, seed^0xdb3)
		blade := (stroke-0.5)*0.093 + grain*0.38
		bladeR, bladeG, bladeB := float32(1), float32(0.83), float32(0.44)
		if g.winter {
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
			sc := mixRGB(g.cWetSand, g.cSand, smoothstep(0.0, 0.45, h-waterY))
			sc.r += grain * 0.6
			sc.g += grain * 0.6
			col = mixRGB(col, sc, sand)
		}
		if g.earlyWinter {
			frostNoise := valueNoise(x*0.07+2.7, z*0.07+6.2, seed^0x707)
			frost := smoothstep(0.42, 0.72, 0.48*frostNoise+0.24*nMeso+0.16*nMacro+0.20*smoothstep(0.06, 0.52, rim)+0.12*smoothstep(3, 12, h-waterY))
			if frost > 0 {
				fr := mixRGB(g.cSnowShade, g.cSnow, smoothstep(0.35, 0.80, nFine*0.5+frostNoise*0.5))
				col = mixRGB(col, fr, frost*0.68)
			}
		} else if g.deepWinter {
			drift := valueNoise(x*0.055+5.3, z*0.055+1.7, seed^0x808)
			col = mixRGB(col, g.cWinterDrift, smoothstep(0.50, 0.84, drift)*0.46)
			hollow := valueNoise(x*0.12+8.4, z*0.12+2.9, seed^0x818)
			col = mixRGB(col, g.cWinterHollow, smoothstep(0.58, 0.86, hollow)*0.30)
			spark := valueNoise(x*1.7+3.1, z*1.7+6.7, seed^0x909)
			col.r += (spark - 0.5) * 0.020
			col.g += (spark - 0.5) * 0.020
			col.b += (spark - 0.5) * 0.016
		}
	}

	mountainAmt := smoothstep(0.24, 0.58, rim+(nMeso-0.5)*0.18)
	// Only genuine cliff faces expose rock. Low valley-floor creases are steep
	// enough to pass the gradient test but should stay grassy instead of
	// painting thin grey rock ribbons across the meadows.
	cliffAmt := smoothstep(0.86, 1.38, slope+(nMeso-0.5)*0.20) * smoothstep(0.10, 0.40, rim+0.35*slope)
	rockAmt := max32(mountainAmt, cliffAmt)
	if rockAmt > 0 {
		band := sampleSmoothNoise(g.smooth.band, x, z, g.layout)
		strata := 0.5 + 0.5*float32(math.Sin(float64(h*0.55+band*5.5+x*0.015)))
		rc := mixRGB(g.cRockDark, g.cRockMid, smoothstep(0.1, 0.75, strata))
		rc = mixRGB(rc, g.cRockLight, smoothstep(0.55, 0.95, nFine*0.5+band*0.5))
		rc.r += (nMeso - 0.5) * 0.06
		rc.g += (nMeso - 0.5) * 0.06
		rc.b += (nMeso - 0.5) * 0.05
		col = mixRGB(col, rc, rockAmt*0.96)
	}
	if h > g.snowLine-1.5 && rim > g.snowRimMin {
		snowAmt := smoothstep(g.snowLine-2.0, g.snowLine+2.5, h+(nMeso-0.5)*1.5)
		snowAmt *= 1 - g.slopeCut*smoothstep(0.95, 1.65, slope)
		if snowAmt > 0 {
			sn := mixRGB(g.cSnowShade, g.cSnow, smoothstep(0.35, 0.85, nFine*0.5+nMeso*0.5))
			col = mixRGB(col, sn, snowAmt)
		}
	}

	shade := 1 - 0.10*smoothstep(0.35, 0.85, rim)
	shade += 0.055 * (sampleSmoothNoise(g.smooth.shade, x, z, g.layout) - 0.5)
	col.r *= shade
	col.g *= shade
	col.b *= shade

	detail := float32(1)
	if g.earlyWinter {
		detail = 0.42
	} else if g.deepWinter {
		detail = 0
	}
	return col, meadow * detail * (1 - rockAmt)
}
