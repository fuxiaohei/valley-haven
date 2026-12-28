package kit

import (
	"strings"
	"testing"

	"valleyhaven/internal/build"
	"valleyhaven/internal/character"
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

func TestValleyBundleExposesSampleAssets(t *testing.T) {
	b := ValleyBundle()
	if err := b.Validate(); err != nil {
		t.Fatalf("ValleyBundle Validate: %v", err)
	}
	// Buildings: three sample assets with stage meshes, timelines and mounts.
	wantBuildings := map[string]int{
		"bld-main-hall-lv1":  10,
		"bld-lumber-camp":    4,
		"bld-stockpile-yard": 4,
	}
	for id, wantStages := range wantBuildings {
		asset, ok := b.Buildings.Find(id)
		if !ok {
			t.Fatalf("building %q missing from ValleyBundle", id)
		}
		if asset.ID != id {
			t.Fatalf("building %q returned ID %q", id, asset.ID)
		}
		if len(asset.Stages) != wantStages {
			t.Fatalf("building %q stages = %d, want %d", id, len(asset.Stages), wantStages)
		}
		if len(asset.Timeline.Parts) != wantStages {
			t.Fatalf("building %q timeline parts = %d, want %d", id, len(asset.Timeline.Parts), wantStages)
		}
		state := asset.Timeline.Sample(1, 0)
		if len(state.Parts) != len(asset.Stages) {
			t.Fatalf("building %q timeline sample parts = %d", id, len(state.Parts))
		}
		if len(asset.Finished.Vertices) == 0 {
			t.Fatalf("building %q finished mesh empty", id)
		}
	}
	mainHall, _ := b.Buildings.Find("bld-main-hall-lv1")
	if len(mainHall.Timeline.Parts) == 0 || mainHall.Timeline.Parts[0].Stage == "" {
		t.Fatalf("main hall timeline has no stage labels")
	}
	lumber, _ := b.Buildings.Find("bld-lumber-camp")
	if len(lumber.Mounts) == 0 {
		t.Fatalf("lumber camp has no mounts")
	}
	stockpile, _ := b.Buildings.Find("bld-stockpile-yard")
	if len(stockpile.Mounts) == 0 {
		t.Fatalf("stockpile has no mounts")
	}
	// Items: crude axe and raw log.
	for _, id := range []string{"item-axe-crude", "item-log"} {
		m, ok := b.Items.Find(id)
		if !ok {
			t.Fatalf("item %q missing from ValleyBundle", id)
		}
		if m == nil || len(m.Vertices) == 0 || len(m.Indices) == 0 {
			t.Fatalf("item %q has empty mesh", id)
		}
		if _, ok := b.Items.Find("missing-" + id); ok {
			t.Fatalf("unknown item id unexpectedly found")
		}
	}
	// Character: resident-base with the four 0.3.0 clips and mounts.
	model, ok := b.Characters.Find("resident-base")
	if !ok || model == nil {
		t.Fatalf("resident-base missing from ValleyBundle")
	}
	if len(model.Clips) != 4 {
		t.Fatalf("resident-base clips = %d, want 4", len(model.Clips))
	}
	for id, clip := range model.Clips {
		if clip.Duration <= 0 {
			t.Fatalf("clip %q duration = %v, want > 0", id, clip.Duration)
		}
	}
	if len(model.Mounts) != 2 {
		t.Fatalf("resident-base mounts = %d, want 2", len(model.Mounts))
	}
	if _, ok := b.Characters.Find("missing-character"); ok {
		t.Fatalf("unknown character id unexpectedly found")
	}
}

func TestBundleValidationRequiresAssetProviders(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Bundle)
		want string
	}{
		{"nil buildings lookup", func(b *Bundle) { b.Buildings.Lookup = nil }, "missing building provider"},
		{"empty building IDs", func(b *Bundle) { b.Buildings.IDs = nil }, "building provider has no assets"},
		{"duplicate building ID", func(b *Bundle) { b.Buildings.IDs = append(b.Buildings.IDs, b.Buildings.IDs[0]) }, "listed twice"},
		{"missing building lookup", func(b *Bundle) {
			orig := b.Buildings.Lookup
			b.Buildings.Lookup = func(id string) (BuildingAsset, bool) {
				if id == "bld-main-hall-lv1" {
					return BuildingAsset{}, false
				}
				return orig(id)
			}
		}, "bld-main-hall-lv1"},
		{"nil items lookup", func(b *Bundle) { b.Items.Lookup = nil }, "missing item provider"},
		{"empty item IDs", func(b *Bundle) { b.Items.IDs = nil }, "item provider has no assets"},
		{"missing item lookup", func(b *Bundle) {
			orig := b.Items.Lookup
			b.Items.Lookup = func(id string) (*mesh.PropMesh, bool) {
				if id == "item-log" {
					return nil, false
				}
				return orig(id)
			}
		}, "item-log"},
		{"nil characters lookup", func(b *Bundle) { b.Characters.Lookup = nil }, "missing character provider"},
		{"empty character IDs", func(b *Bundle) { b.Characters.IDs = nil }, "character provider has no assets"},
		{"missing character lookup", func(b *Bundle) {
			orig := b.Characters.Lookup
			b.Characters.Lookup = func(id string) (*character.Model, bool) {
				if id == "resident-base" {
					return nil, false
				}
				return orig(id)
			}
		}, "resident-base"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := ValleyBundle()
			tc.mut(&b)
			err := b.Validate()
			if err == nil {
				t.Fatalf("Validate accepted invalid bundle (%s)", tc.name)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func TestBundleValidationLocatesBadSampleAsset(t *testing.T) {
	t.Run("building mesh", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Buildings.Lookup
		b.Buildings.Lookup = func(id string) (BuildingAsset, bool) {
			a, ok := orig(id)
			if id == "bld-main-hall-lv1" {
				a.Finished = nil
			}
			return a, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "bld-main-hall-lv1") || !strings.Contains(err.Error(), "finished mesh") {
			t.Fatalf("building mesh validation = %v", err)
		}
	})
	t.Run("building stage mesh", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Buildings.Lookup
		b.Buildings.Lookup = func(id string) (BuildingAsset, bool) {
			a, ok := orig(id)
			if id == "bld-lumber-camp" {
				a.Stages[0].Mesh = nil
			}
			return a, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "bld-lumber-camp") || !strings.Contains(err.Error(), "stage") {
			t.Fatalf("building stage validation = %v", err)
		}
	})
	t.Run("building timeline mismatch", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Buildings.Lookup
		b.Buildings.Lookup = func(id string) (BuildingAsset, bool) {
			a, ok := orig(id)
			if id == "bld-stockpile-yard" {
				a.Timeline.Parts = a.Timeline.Parts[:len(a.Timeline.Parts)-1]
			}
			return a, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "bld-stockpile-yard") || !strings.Contains(err.Error(), "timeline") {
			t.Fatalf("building timeline validation = %v", err)
		}
	})
	t.Run("building wrong returned ID", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Buildings.Lookup
		b.Buildings.Lookup = func(id string) (BuildingAsset, bool) {
			a, ok := orig(id)
			if id == "bld-main-hall-lv1" {
				a.ID = "other"
			}
			return a, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "bld-main-hall-lv1") {
			t.Fatalf("building ID mismatch validation = %v", err)
		}
	})
	t.Run("item nil mesh", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Items.Lookup
		b.Items.Lookup = func(id string) (*mesh.PropMesh, bool) {
			if id == "item-axe-crude" {
				return nil, true
			}
			return orig(id)
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "item-axe-crude") || !strings.Contains(err.Error(), "item") {
			t.Fatalf("item validation = %v", err)
		}
	})
	t.Run("item missing mesh", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Items.Lookup
		b.Items.Lookup = func(id string) (*mesh.PropMesh, bool) {
			if id == "item-log" {
				return &mesh.PropMesh{}, true
			}
			return orig(id)
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "item-log") {
			t.Fatalf("empty item mesh validation = %v", err)
		}
	})
	t.Run("character nil model", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Characters.Lookup
		b.Characters.Lookup = func(id string) (*character.Model, bool) {
			if id == "resident-base" {
				return nil, true
			}
			return orig(id)
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "resident-base") || !strings.Contains(err.Error(), "nil model") {
			t.Fatalf("character nil validation = %v", err)
		}
	})
	t.Run("character too few clips", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Characters.Lookup
		b.Characters.Lookup = func(id string) (*character.Model, bool) {
			m, ok := orig(id)
			if ok && m != nil {
				delete(m.Clips, "chop")
			}
			return m, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "resident-base") || !strings.Contains(err.Error(), "clip") {
			t.Fatalf("character clip count validation = %v", err)
		}
	})
	t.Run("character invalid model", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Characters.Lookup
		b.Characters.Lookup = func(id string) (*character.Model, bool) {
			m, ok := orig(id)
			if ok && m != nil && len(m.Parts) > 0 {
				m.Parts[0].Mesh = nil
			}
			return m, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "resident-base") {
			t.Fatalf("character invalid model validation = %v", err)
		}
	})
	t.Run("character wrong model ID", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Characters.Lookup
		b.Characters.Lookup = func(id string) (*character.Model, bool) {
			m, ok := orig(id)
			if ok && m != nil {
				m.ID = "other"
			}
			return m, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "resident-base") {
			t.Fatalf("character ID validation = %v", err)
		}
	})
}

func TestAssetSetsZeroValueSafe(t *testing.T) {
	var bs BuildingSet
	if _, ok := bs.Find("bld-main-hall-lv1"); ok {
		t.Fatalf("zero BuildingSet.Find returned ok")
	}
	var is ItemSet
	if _, ok := is.Find("item-log"); ok {
		t.Fatalf("zero ItemSet.Find returned ok")
	}
	var cs CharacterSet
	if _, ok := cs.Find("resident-base"); ok {
		t.Fatalf("zero CharacterSet.Find returned ok")
	}
	// A zero Bundle must fail validation rather than panic.
	var b Bundle
	if err := b.Validate(); err == nil {
		t.Fatalf("zero Bundle passed validation")
	}
}
