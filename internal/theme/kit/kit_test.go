package kit

import (
	"strings"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme"
)

func TestValleyBundleValidates(t *testing.T) {
	b := ValleyBundle()
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if b.ID != theme.Valley {
		t.Fatalf("valley ID = %q", b.ID)
	}
}

func TestBundleValidationLocatesMissingSlot(t *testing.T) {
	b := ValleyBundle()
	b.Natural.Grass = nil
	err := b.Validate()
	if err == nil {
		t.Fatal("nil grass slot passed validation")
	}
	if got := err.Error(); got == "" || !strings.Contains(got, "grass") {
		t.Fatalf("validation error %q does not locate the grass slot", got)
	}
}

func TestBundleValidationRejectsEmptyWheatStage(t *testing.T) {
	b := ValleyBundle()
	orig := b.Structures.Wheat
	b.Structures.Wheat = func(stage build.CropStage) []*mesh.PropMesh {
		if stage == build.CropHarvest {
			return nil
		}
		return orig(stage)
	}
	if err := b.Validate(); err == nil || !strings.Contains(err.Error(), "wheat stage") {
		t.Fatalf("nil wheat stage validation = %v", err)
	}
}

func TestBundleValidationRequiresUISkin(t *testing.T) {
	b := ValleyBundle()
	b.UI.Complete = false
	if err := b.Validate(); err == nil || !strings.Contains(err.Error(), "UI skin") {
		t.Fatalf("missing UI skin marker validation = %v", err)
	}
}

func TestBundleValidationAllowsExplicitBlackUITokens(t *testing.T) {
	b := ValleyBundle()
	b.UI.DarkText = 0
	b.UI.SettingInk = 0
	b.UI.NGTitle = 0
	if err := b.Validate(); err != nil {
		t.Fatalf("complete UI skin with legal black tokens rejected: %v", err)
	}
}

func TestBundleValidationRequiresReachableFoliageSlots(t *testing.T) {
	for _, tc := range []struct {
		season int
		name   string
		clear  func(*theme.FoliagePalette)
	}{
		{mapgen.SeasonSpring, "blossom", func(f *theme.FoliagePalette) { f.Blossom = nil }},
		{mapgen.SeasonSummer, "gold", func(f *theme.FoliagePalette) { f.Gold = nil }},
		{mapgen.SeasonEarlyWinter, "straw", func(f *theme.FoliagePalette) { f.Straw = nil }},
		{mapgen.SeasonDeepWinter, "copper", func(f *theme.FoliagePalette) { f.Copper = nil }},
	} {
		b := ValleyBundle()
		f := b.Palette.Foliage[tc.season]
		tc.clear(&f)
		b.Palette.Foliage[tc.season] = f
		if err := b.Validate(); err == nil || !strings.Contains(err.Error(), tc.name) {
			t.Fatalf("season %d missing %s validation = %v", tc.season, tc.name, err)
		}
	}
}

func TestBundleValidationRejectsEmptyFlowerColorGroup(t *testing.T) {
	b := ValleyBundle()
	b.Palette.FlowerGroups[mapgen.SeasonSpring][0] = nil
	if err := b.Validate(); err == nil || !strings.Contains(err.Error(), "flower group") {
		t.Fatalf("empty flower group validation = %v", err)
	}
}
