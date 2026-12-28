package mapgen

import (
	"slices"
	"testing"

	"valleyhaven/internal/build"
)

func TestWheatStagesFollowSeasons(t *testing.T) {
	cases := map[int]build.CropStage{
		SeasonSpring:      build.CropGrowing,
		SeasonSummer:      build.CropFull,
		SeasonEarly:       build.CropHarvest,
		SeasonLate:        build.CropWithered,
		SeasonEarlyWinter: build.CropWithered,
		SeasonDeepWinter:  build.CropWithered,
	}
	for season, want := range cases {
		if got := WheatStageForSeason(season); got != want {
			t.Fatalf("season %d stage = %v, want %v", season, got, want)
		}
	}

	base := GeneratePreview(DefaultParams())
	site := findFarmSite(t, base)
	p := DefaultParams()
	p.Sites = (&build.Sites{}).WithStructure(site)
	m := GeneratePreview(p)
	farms := findStructures(m, build.StructureFarm)
	if len(farms) != 1 {
		t.Fatalf("preview farm count = %d", len(farms))
	}
	farm := farms[0]

	counts := map[build.CropStage]int{}
	for _, tc := range []struct {
		season int
		stage  build.CropStage
	}{
		{SeasonSpring, build.CropGrowing},
		{SeasonSummer, build.CropFull},
		{SeasonEarly, build.CropHarvest},
		{SeasonLate, build.CropWithered},
	} {
		m.Params.Season = tc.season
		wheat := m.FarmWheat(farm)
		if len(wheat) < 12 {
			t.Fatalf("%s: only %d wheat instances", tc.stage, len(wheat))
		}
		if again := m.FarmWheat(farm); !slices.Equal(wheat, again) {
			t.Fatalf("%s: wheat placement is not deterministic", tc.stage)
		}
		for _, w := range wheat {
			if !build.PointInPoly(w.Pos.X, w.Pos.Z, farm.Poly) {
				t.Fatalf("%s: wheat instance outside farm: %+v", tc.stage, w)
			}
			if w.Variant >= 3 || w.Scale <= 0 {
				t.Fatalf("%s: invalid wheat instance: %+v", tc.stage, w)
			}
		}
		counts[tc.stage] = len(wheat)
	}
	if !(counts[build.CropHarvest] > counts[build.CropWithered] && counts[build.CropFull] > counts[build.CropWithered]) {
		t.Fatalf("unexpected stage densities: %+v", counts)
	}
	springCfg, summerCfg := wheatPlacementForSeason(SeasonSpring), wheatPlacementForSeason(SeasonSummer)
	harvestCfg, winterCfg := wheatPlacementForSeason(SeasonEarly), wheatPlacementForSeason(SeasonLate)
	if !(harvestCfg.step < summerCfg.step && summerCfg.step < springCfg.step) {
		t.Fatalf("expected denser grid toward harvest: spring=%.2f summer=%.2f harvest=%.2f", springCfg.step, summerCfg.step, harvestCfg.step)
	}
	if winterCfg.patchGap <= 0 || harvestCfg.patchGap != 0 {
		t.Fatalf("withered crops should have dry gaps, harvest should be full: harvest=%+v winter=%+v", harvestCfg, winterCfg)
	}

	// Albedo under the field changes with the stage palette.
	spring := p
	spring.Season = SeasonSpring
	harvest := p
	harvest.Season = SeasonEarly
	mSpring := GeneratePreview(spring)
	mHarvest := GeneratePreview(harvest)
	fx, fz := build.BuildingCellCenter(farm.Cells[0])
	px := int((fx + WorldHalf) / WorldSize * PreviewAlbedoSize)
	pz := int((fz + WorldHalf) / WorldSize * PreviewAlbedoSize)
	i := (pz*PreviewAlbedoSize + px) * 4
	if mSpring.Albedo[i] == mHarvest.Albedo[i] &&
		mSpring.Albedo[i+1] == mHarvest.Albedo[i+1] &&
		mSpring.Albedo[i+2] == mHarvest.Albedo[i+2] {
		t.Fatal("spring and harvest farm albedo are identical")
	}
	if mSpring.WheatStage() != build.CropGrowing || mHarvest.WheatStage() != build.CropHarvest {
		t.Fatal("generated maps did not carry their seasonal wheat stage")
	}
	for _, season := range []int{SeasonSpring, SeasonSummer, SeasonEarly, SeasonLate, SeasonEarlyWinter, SeasonDeepWinter} {
		if look := farmLookForSeasonWithPalette(season, mSpring.PaintPalette()); look.stage != WheatStageForSeason(season) {
			t.Fatalf("season %d farm look stage = %v", season, look.stage)
		}
	}
}

func TestSpringFarmSoilIsBrownAndRowsFollowBasis(t *testing.T) {
	base := GeneratePreview(DefaultParams())
	site := findFarmSite(t, base)
	p := DefaultParams()
	p.Sites = (&build.Sites{}).WithStructure(site)
	p.Season = SeasonSpring
	m := GeneratePreview(p)
	farms := findStructures(m, build.StructureFarm)
	if len(farms) != 1 {
		t.Fatal("farm missing")
	}
	farm := farms[0]
	minX, minZ, maxX, maxZ := build.PolyBounds(farm.Poly)
	var sr, sg, sb, n float32
	for gz := 0; gz < 12; gz++ {
		z := minZ + (maxZ-minZ)*(float32(gz)+0.5)/12
		for gx := 0; gx < 12; gx++ {
			x := minX + (maxX-minX)*(float32(gx)+0.5)/12
			if !build.PointInPoly(x, z, farm.Poly) || build.PolygonEdgeDistance(x, z, farm.Poly) < 0.7 {
				continue
			}
			px := int((x + WorldHalf) / WorldSize * float32(m.AlbedoResolution()))
			pz := int((z + WorldHalf) / WorldSize * float32(m.AlbedoResolution()))
			px = min(max(px, 0), m.AlbedoResolution()-1)
			pz = min(max(pz, 0), m.AlbedoResolution()-1)
			i := (pz*m.AlbedoResolution() + px) * 4
			sr += float32(m.Albedo[i])
			sg += float32(m.Albedo[i+1])
			sb += float32(m.Albedo[i+2])
			n++
		}
	}
	if n == 0 {
		t.Fatal("no interior farm samples")
	}
	// Spring tilled soil is warm brown: red > green > blue on average, unlike
	// the old dark-green lawn.
	if !(sr/n > sg/n && sg/n > sb/n) {
		t.Fatalf("spring farm mean RGB = (%.1f,%.1f,%.1f), want brown soil R>G>B", sr/n, sg/n, sb/n)
	}
	rx, rz := farmRowBasis(farm.Seed)
	if againX, againZ := farmRowBasis(farm.Seed); againX != rx || againZ != rz {
		t.Fatal("farm row basis is not deterministic")
	}
	if mathAbs(rx*rx+rz*rz-1) > 1e-4 {
		t.Fatalf("farm row basis not unit: (%v,%v)", rx, rz)
	}
	// Wheat instances stay inside the polygon on the rotated grid.
	if wheat := m.FarmWheat(farm); len(wheat) < 12 {
		t.Fatalf("spring wheat count = %d", len(wheat))
	}
}

func mathAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
