package mapgen

import (
	"math"

	"valleyhaven/internal/build"
	"valleyhaven/internal/theme"
)

// WheatStageForSeason maps the valley's seasonal cycle to the four designed
// crop stages: spring shoots, summer full growth, early-autumn harvest and
// late-autumn/winter withered stalks.
func WheatStageForSeason(season int) build.CropStage {
	switch season {
	case SeasonSpring:
		return build.CropGrowing
	case SeasonSummer:
		return build.CropFull
	case SeasonEarly:
		return build.CropHarvest
	case SeasonLate, SeasonEarlyWinter, SeasonDeepWinter:
		return build.CropWithered
	default:
		return build.CropHarvest
	}
}

// WheatStage returns the current crop stage for this map's season.
func (m *Map) WheatStage() build.CropStage {
	return WheatStageForSeason(m.Params.Season)
}

type tileField struct {
	center   Vec2
	poly     []Vec2
	seed     uint64
	rowX     float32
	rowZ     float32
	px0, px1 int
	pz0, pz1 int
}

// farmRowBasis returns the shared in-row unit direction for a farm, derived
// only from the structure seed. Field furrows and wheat clump rows both use
// this direction so ground rows and crop rows never cross.
func farmRowBasis(seed uint64) (float32, float32) {
	h := seed ^ 0x9e3779b97f4a7c15
	h ^= h >> 29
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	switch h & 3 {
	case 0:
		return 1, 0
	case 1:
		return 0, 1
	case 2:
		return 0.70710678, 0.70710678
	default:
		return 0.70710678, -0.70710678
	}
}

// farmLook is the painted ground look underneath a farm's 3D crop layer.
// Colours are sRGB like the rest of the albedo texture.
type farmLook struct {
	stage                 build.CropStage
	baseA, baseB          rgb
	shade, highlight      rgb
	edgeSoil, edgeGreen   rgb
	laneFreq, laneWeight  float32
	furrowWeight, spotMix float32
	edgeBand              float32
}

func farmLookForSeason(season int) farmLook {
	return farmLookForSeasonWithPalette(season, theme.ValleyPalette())
}

func farmLookForSeasonWithPalette(season int, pal theme.Palette) farmLook {
	look := farmLook{
		stage:        WheatStageForSeason(season),
		baseA:        rgb{0.59, 0.47, 0.23},
		baseB:        rgb{0.80, 0.67, 0.34},
		shade:        rgb{0.41, 0.33, 0.17},
		highlight:    rgb{0.93, 0.82, 0.50},
		edgeSoil:     rgb{0.56, 0.48, 0.26},
		edgeGreen:    rgb{0.47, 0.53, 0.27},
		laneFreq:     3.1,
		laneWeight:   0.16,
		furrowWeight: 0.34,
		spotMix:      0.24,
		edgeBand:     0.56,
	}
	switch look.stage {
	case build.CropGrowing:
		// Spring: warm, damp tilled soil with visible furrows and newly
		// sprouting seedlings — never a dark green lawn. The soil is cooler
		// and more regular than the dirt road palette.
		look.baseA = rgb{0.32, 0.25, 0.165}
		look.baseB = rgb{0.54, 0.43, 0.285}
		look.shade = rgb{0.21, 0.16, 0.105}
		look.highlight = rgb{0.66, 0.56, 0.39}
		look.edgeSoil = rgb{0.40, 0.33, 0.22}
		look.edgeGreen = rgb{0.42, 0.45, 0.26}
		look.laneWeight = 0.26
		look.furrowWeight = 0.54
		look.spotMix = 0.26
	case build.CropFull:
		look.baseA = rgb{0.30, 0.30, 0.16}
		look.baseB = rgb{0.49, 0.48, 0.24}
		look.shade = rgb{0.19, 0.21, 0.12}
		look.highlight = rgb{0.69, 0.65, 0.35}
		look.edgeSoil = rgb{0.43, 0.39, 0.24}
		look.edgeGreen = rgb{0.45, 0.54, 0.26}
		look.laneWeight = 0.20
		look.furrowWeight = 0.42
	case build.CropHarvest:
		look.laneFreq = 3.4
		look.laneWeight = 0.14
		look.furrowWeight = 0.30
		look.spotMix = 0.26
	case build.CropWithered:
		look.baseA = rgb{0.44, 0.37, 0.26}
		look.baseB = rgb{0.63, 0.55, 0.39}
		look.shade = rgb{0.28, 0.24, 0.17}
		look.highlight = rgb{0.75, 0.68, 0.52}
		look.edgeSoil = rgb{0.47, 0.42, 0.30}
		look.edgeGreen = rgb{0.48, 0.47, 0.31}
		look.laneWeight = 0.20
		look.furrowWeight = 0.28
		look.spotMix = 0.34
	}
	switch season {
	case SeasonEarlyWinter:
		look.baseA = rgb{0.56, 0.54, 0.46}
		look.baseB = rgb{0.72, 0.70, 0.61}
		look.shade = rgb{0.40, 0.40, 0.36}
		look.highlight = rgb{0.82, 0.82, 0.76}
		look.edgeSoil = rgb{0.55, 0.54, 0.47}
		look.edgeGreen = rgb{0.56, 0.58, 0.48}
	case SeasonDeepWinter:
		look.baseA = rgb{0.76, 0.82, 0.88}
		look.baseB = rgb{0.90, 0.93, 0.96}
		look.shade = rgb{0.58, 0.66, 0.77}
		look.highlight = rgb{0.96, 0.98, 1.0}
		look.edgeSoil = rgb{0.72, 0.78, 0.84}
		look.edgeGreen = rgb{0.78, 0.83, 0.88}
		look.furrowWeight = 0.26
		look.spotMix = 0.16
	}
	fp := pal.Farm[season]
	look.baseA = mapRGB(fp.BaseA)
	look.baseB = mapRGB(fp.BaseB)
	look.shade = mapRGB(fp.Shade)
	look.highlight = mapRGB(fp.Highlight)
	look.edgeSoil = mapRGB(fp.EdgeSoil)
	look.edgeGreen = mapRGB(fp.EdgeGreen)
	return look
}

// farmFields collects player-built farm polygons with pixel bounding boxes.
func farmFields(m *Map, size int) []tileField {
	l := m.layout()
	fields := make([]tileField, 0, len(m.Structures))
	for si := range m.Structures {
		st := &m.Structures[si]
		if st.Kind != build.StructureFarm || len(st.Poly) < 3 {
			continue
		}
		minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
		rowX, rowZ := farmRowBasis(st.Seed)
		tf := tileField{
			center: Vec2{X: st.Pos.X, Z: st.Pos.Z},
			poly:   st.Poly,
			seed:   st.Seed,
			rowX:   rowX,
			rowZ:   rowZ,
		}
		tf.px0 = int((minX+l.Half)/l.Span()*float32(size)) - 1
		tf.px1 = int((maxX+l.Half)/l.Span()*float32(size)) + 1
		tf.pz0 = int((minZ+l.Half)/l.Span()*float32(size)) - 1
		tf.pz1 = int((maxZ+l.Half)/l.Span()*float32(size)) + 1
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
		fields = append(fields, tf)
	}
	return fields
}

// paintFarmTile overlays the stage-specific field ground inside the
// inclusive-exclusive pixel rectangle [px0,px1) × [py0,py1). Used by full
// generation and incremental yard repainting so nearby farms survive unchanged.
func paintFarmTile(albedo []byte, size int, m *Map, fields []tileField, look farmLook, seed uint64, px0, py0, px1, py1 int) {
	half := m.layout().Half
	for fi := range fields {
		fd := &fields[fi]
		if fd.px0 >= px1 || fd.px1 < px0 || fd.pz0 >= py1 || fd.pz1 < py0 {
			continue
		}
		fpz0 := max(fd.pz0, py0)
		fpz1 := min(fd.pz1, py1-1)
		fpx0 := max(fd.px0, px0)
		fpx1 := min(fd.px1, px1-1)
		for py := fpz0; py <= fpz1; py++ {
			v := (float32(py)+0.5)/float32(size)*2 - 1
			z := v * half
			for px := fpx0; px <= fpx1; px++ {
				u := (float32(px)+0.5)/float32(size)*2 - 1
				x := u * half
				if !build.PointInPoly(x, z, fd.poly) {
					continue
				}
				dist := build.PolygonEdgeDistance(x, z, fd.poly)
				lx, lz := x-fd.center.X, z-fd.center.Z
				nWide := valueNoise(x*0.24+4.1, z*0.24+8.3, seed^0x3a1)
				nMid := valueNoise(x*0.88+1.7, z*0.88+5.6, seed^0x4b2)
				nFine := valueNoise(x*3.7+3.4, z*3.7+9.1, seed^0x5c3)
				nSpot := valueNoise(x*7.8+6.5, z*7.8+2.2, seed^0x6d4)

				along := lx*fd.rowX + lz*fd.rowZ
				across := -lx*fd.rowZ + lz*fd.rowX
				_ = along
				fc := mixRGB(look.baseA, look.baseB, clamp01(0.50*nMid+0.36*nWide+0.14*nFine))
				lane := 0.5 + 0.5*float32(math.Sin(float64(across*look.laneFreq*0.78+nWide*2.1)))
				fc = mixRGB(fc, mixRGB(look.shade, look.highlight, nFine), (lane-0.5)*look.laneWeight+0.5*look.laneWeight)
				furrow := float32(math.Abs(math.Sin(float64(across*6.0 + (nMid-0.5)*0.9))))
				if furrow < 0.22+0.09*nFine {
					fc = mixRGB(fc, look.shade, look.furrowWeight*(1-furrow/0.31))
				}
				if nSpot > 0.73 {
					fc = mixRGB(fc, look.highlight, look.spotMix*(nSpot-0.73)/0.27)
				} else if nSpot < 0.26 {
					fc = mixRGB(fc, look.shade, look.spotMix*(0.26-nSpot)/0.26)
				}

				// A worn, slightly grassy border follows the fence with an
				// irregular edge instead of a uniform rectangle fade.
				edgeNoise := 0.24 + 0.44*nMid + 0.22*nWide
				border := 1 - smoothstep(0.05, look.edgeBand+0.22, dist*(1.0+0.30*(nFine-0.5))+edgeNoise*0.20)
				if border > 0 {
					edgeCol := mixRGB(look.edgeSoil, look.edgeGreen, clamp01(0.35+0.55*nFine))
					fc = mixRGB(fc, edgeCol, border*0.62)
				}
				fade := 0.48 + 0.52*smoothstep(0.02, 0.44, dist+0.14*(nMid-0.5))
				i := (py*size + px) * 4
				baseCol := rgb{float32(albedo[i]) / 255, float32(albedo[i+1]) / 255, float32(albedo[i+2]) / 255}
				out := mixRGB(baseCol, fc, fade*0.95)
				albedo[i] = colorByte(out.r)
				albedo[i+1] = colorByte(out.g)
				albedo[i+2] = colorByte(out.b)
				albedo[i+3] = 0
			}
		}
	}
}

// WheatInstance is one deterministic 3D wheat clump placed inside a farm.
// Variant selects one of three procedural clump meshes for the current stage.
type WheatInstance struct {
	Pos     Vec3
	Scale   float32
	RotY    float32
	Variant uint8
	Color   [3]float32
}

type wheatPlacement struct {
	step, density                  float32
	scaleLo, scaleHi               float32
	edgeMargin                     float32
	edgeScale                      float32
	patchGap, patchScale           float32
	deepColors, colors, paleColors []uint32
	edgeColors                     []uint32
}

func wheatPlacementForSeason(season int) wheatPlacement {
	p := wheatPlacement{
		step: 0.42, density: 1.0, scaleLo: 0.86, scaleHi: 1.12,
		edgeMargin: 0.30, edgeScale: 0.78, patchGap: 0.0, patchScale: 0.22,
		deepColors: []uint32{0xc9923c, 0xd49e43, 0xbf8b36, 0xd7a54c},
		colors:     []uint32{0xe4ad4c, 0xecbb5d, 0xdca346, 0xf0c469, 0xe8b356, 0xc4ba62},
		paleColors: []uint32{0xf0cb7a, 0xf3d488, 0xf7de9c, 0xebc574},
		edgeColors: []uint32{0xb9b968, 0xa9b35c, 0xc8c070, 0xd3c471},
	}
	stage := WheatStageForSeason(season)
	switch stage {
	case build.CropGrowing:
		p.step, p.density = 0.54, 0.84
		p.scaleLo, p.scaleHi = 0.84, 1.14
		p.edgeScale = 0.82
		p.deepColors = []uint32{0x578b34, 0x63a03c, 0x5c9338}
		p.colors = []uint32{0x73aa40, 0x82b74b, 0x8ec258, 0x6da23c}
		p.paleColors = []uint32{0xa3cf65, 0xb4d976, 0x9ac95c}
		p.edgeColors = []uint32{0x85bd52, 0x76ad47, 0x97c862}
	case build.CropFull:
		p.step, p.density = 0.45, 0.95
		p.scaleLo, p.scaleHi = 0.88, 1.16
		p.deepColors = []uint32{0x7e9a42, 0x8ba646, 0x91a64c}
		p.colors = []uint32{0xa9b655, 0xb8bd5d, 0xc7ba57, 0x9fb24e}
		p.paleColors = []uint32{0xd0c873, 0xdbd28c, 0xd6ca7c}
		p.edgeColors = []uint32{0xa5b75c, 0x91a957, 0xc2b968}
	case build.CropHarvest:
		// The reference harvest field: dense, tall golden wheat with pale
		// straw swaths and a slightly greener, shorter band by the fence.
		p.step, p.density = 0.42, 1.0
		p.scaleLo, p.scaleHi = 0.86, 1.12
	case build.CropWithered:
		p.step, p.density = 0.48, 0.82
		p.scaleLo, p.scaleHi = 0.80, 1.12
		p.edgeScale = 0.84
		p.patchGap, p.patchScale = 0.28, 0.25
		p.deepColors = []uint32{0x7d6647, 0x8a7050, 0x756048}
		p.colors = []uint32{0x9c845c, 0xa99268, 0x8f7955, 0xb39a6c}
		p.paleColors = []uint32{0xbfa87e, 0xcbb690, 0xb69f77}
		p.edgeColors = []uint32{0x8e7b59, 0x9c8661, 0x7f6c4d}
		if season == SeasonEarlyWinter {
			p.step, p.density = 0.50, 0.78
			p.scaleLo, p.scaleHi = 0.78, 1.08
			p.edgeScale = 0.86
			p.patchGap, p.patchScale = 0.32, 0.28
			p.deepColors = []uint32{0x7f7769, 0x8b8273, 0x797164}
			p.colors = []uint32{0x9a9282, 0xa69d8a, 0x8d8577, 0xaaa08c}
			p.paleColors = []uint32{0xb8ad97, 0xc4b9a3, 0xbcb09a}
			p.edgeColors = []uint32{0x928b7b, 0xa09885, 0x827a6d}
		} else if season == SeasonDeepWinter {
			p.step, p.density = 0.52, 0.68
			p.scaleLo, p.scaleHi = 0.74, 1.02
			p.edgeScale = 0.88
			p.patchGap, p.patchScale = 0.36, 0.30
			p.deepColors = []uint32{0x99968d, 0xa5a299, 0x8f8c84}
			p.colors = []uint32{0xb8b5aa, 0xc4c1b5, 0xa6a399, 0xcecbbf}
			p.paleColors = []uint32{0xd7d5ca, 0xe0ded4, 0xdcdacf}
			p.edgeColors = []uint32{0xaaa89f, 0xb6b3a8, 0x9d9b93}
		}
	}
	return p
}

// FarmWheat returns deterministic 3D wheat clump instances inside a farm.
// Density, palette, height and mesh variant follow the map's seasonal crop
// stage; the renderer groups them by Variant into instanced batches.
func (m *Map) FarmWheat(st *build.Structure) []WheatInstance {
	if st == nil || st.Kind != build.StructureFarm || len(st.Poly) < 3 {
		return nil
	}
	cfg := wheatPlacementForSeason(m.Params.Season)
	var out []WheatInstance
	r := newRNG(st.Seed ^ 0x57841c ^ uint64(WheatStageForSeason(m.Params.Season))*0x9e37)
	minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
	rowX, rowZ := farmRowBasis(st.Seed)
	acrossX, acrossZ := -rowZ, rowX
	// Project the bounding box onto the row basis so the rotated grid still
	// covers the whole farm.
	minAlong, maxAlong := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	minAcross, maxAcross := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for _, cx := range [...]float32{minX, maxX} {
		for _, cz := range [...]float32{minZ, maxZ} {
			a := cx*rowX + cz*rowZ
			c := cx*acrossX + cz*acrossZ
			if a < minAlong {
				minAlong = a
			}
			if a > maxAlong {
				maxAlong = a
			}
			if c < minAcross {
				minAcross = c
			}
			if c > maxAcross {
				maxAcross = c
			}
		}
	}
	for ga := minAlong - 0.10; ga <= maxAlong+0.10; ga += cfg.step {
		for gc := minAcross - 0.10; gc <= maxAcross+0.10; gc += cfg.step {
			a := ga + r.rangeFloat(0.08, 0.92)*cfg.step
			c := gc + r.rangeFloat(0.08, 0.92)*cfg.step
			x := a*rowX + c*acrossX
			z := a*rowZ + c*acrossZ
			dist := build.PolygonEdgeDistance(x, z, st.Poly)
			if !build.PointInPoly(x, z, st.Poly) || dist < cfg.edgeMargin {
				continue
			}
			if cfg.density < 1 && !r.chance(cfg.density) {
				continue
			}
			patch := valueNoise(x*0.38+2.7, z*0.38+6.1, st.Seed^0x71c)
			if cfg.patchGap > 0 && patch < cfg.patchGap {
				continue
			}
			y := m.HeightAt(x, z)
			if y < m.WaterAt(x, z)+0.05 {
				continue
			}
			edge := smoothstep(cfg.edgeMargin, cfg.edgeMargin+0.62, dist)
			edgeMul := cfg.edgeScale + (1-cfg.edgeScale)*edge
			// Withered fields thin out toward the fence and in dry patches.
			if cfg.patchGap > 0 && edge < 0.55 && r.chance(0.18) {
				continue
			}
			scale := r.rangeFloat(cfg.scaleLo, cfg.scaleHi) * edgeMul
			if cfg.patchGap > 0 {
				scale *= 1 - cfg.patchScale*(1-smoothstep(cfg.patchGap, cfg.patchGap+0.16, patch))
			}
			tone := valueNoise(x*0.34+1.3, z*0.34+7.7, st.Seed^0x91e)
			scale *= 0.94 + 0.12*tone
			palette := cfg.colors
			if tone > 0.62 && len(cfg.paleColors) > 0 {
				palette = cfg.paleColors
			} else if tone < 0.38 && len(cfg.deepColors) > 0 {
				palette = cfg.deepColors
			}
			if len(cfg.edgeColors) > 0 && edge < 0.55 && r.chance(0.42-0.28*edge) {
				palette = cfg.edgeColors
			}
			out = append(out, WheatInstance{
				Pos:     Vec3{X: x, Y: y, Z: z},
				Scale:   scale,
				RotY:    r.rangeFloat(0, 2*math.Pi),
				Variant: uint8(r.intn(3)),
				Color:   pickColor(&r, palette...),
			})
		}
	}
	return out
}
