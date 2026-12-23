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
		if look := farmLookForSeason(season); look.stage != WheatStageForSeason(season) {
			t.Fatalf("season %d farm look stage = %v", season, look.stage)
		}
	}
}
