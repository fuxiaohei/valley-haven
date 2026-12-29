package kit

import (
	"math"
	"strings"
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/build"
	"valleyhaven/internal/character"
	"valleyhaven/internal/items"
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
		{"nil items metadata lookup", func(b *Bundle) { b.Items.LookupAsset = nil }, "missing item provider"},
		{"empty item IDs", func(b *Bundle) { b.Items.IDs = nil }, "item provider has no assets"},
		{"missing item lookup", func(b *Bundle) {
			orig := b.Items.LookupAsset
			b.Items.LookupAsset = func(id string) (ItemAsset, bool) {
				if id == "item-log" {
					return ItemAsset{}, false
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
		orig := b.Items.LookupAsset
		b.Items.LookupAsset = func(id string) (ItemAsset, bool) {
			a, ok := orig(id)
			if id == "item-axe-crude" {
				a.Mesh = nil
			}
			return a, ok
		}
		err := b.Validate()
		if err == nil || !strings.Contains(err.Error(), "item-axe-crude") || !strings.Contains(err.Error(), "item") {
			t.Fatalf("item validation = %v", err)
		}
	})
	t.Run("item missing mesh", func(t *testing.T) {
		b := ValleyBundle()
		orig := b.Items.LookupAsset
		b.Items.LookupAsset = func(id string) (ItemAsset, bool) {
			a, ok := orig(id)
			if id == "item-log" {
				a.Mesh = &mesh.PropMesh{}
			}
			return a, ok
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

func TestValleyBundleItemMetadata(t *testing.T) {
	b := ValleyBundle()
	axe, ok := b.Items.Asset("item-axe-crude")
	if !ok {
		t.Fatalf("item-axe-crude metadata missing")
	}
	if axe.ID != "item-axe-crude" || axe.NameKey != "preview.asset.item-axe-crude" ||
		axe.PreviewGroup != "items" || axe.IconKey != "icon-item-axe" ||
		axe.UseClip != character.ClipChop || axe.ToolTag != "axe" {
		t.Fatalf("axe metadata = %+v", axe)
	}
	if axe.Mesh == nil || len(axe.Mesh.Vertices) == 0 || len(axe.Mesh.Indices) == 0 {
		t.Fatalf("axe metadata has empty mesh")
	}
	if len(axe.Mounts) != 1 || axe.Mounts[0].Mount != character.MountHandRTool || !axe.Mounts[0].Local.IsFinite() {
		t.Fatalf("axe mounts = %+v, want one finite hand_r_tool grip", axe.Mounts)
	}
	if def, ok := axe.DefaultMount(); !ok || def.Mount != character.MountHandRTool {
		t.Fatalf("axe default mount = %+v, ok=%v", def, ok)
	}
	if _, ok := axe.Mount(character.MountBackCarry); ok {
		t.Fatalf("axe unexpectedly exposes back_carry mount")
	}

	logItem, ok := b.Items.Asset("item-log")
	if !ok {
		t.Fatalf("item-log metadata missing")
	}
	if logItem.ID != "item-log" || logItem.NameKey != "preview.asset.item-log" ||
		logItem.PreviewGroup != "items" || logItem.IconKey != "icon-item-log" ||
		logItem.UseClip != "" || logItem.ToolTag != "" {
		t.Fatalf("log metadata = %+v", logItem)
	}
	if logItem.Mesh == nil || len(logItem.Mesh.Vertices) == 0 {
		t.Fatalf("log metadata has empty mesh")
	}
	if len(logItem.Mounts) != 2 || logItem.Mounts[0].Mount != character.MountBackCarry {
		t.Fatalf("log mounts = %+v, want back_carry default + hand_r_tool", logItem.Mounts)
	}
	for _, m := range logItem.Mounts {
		if !m.Local.IsFinite() {
			t.Fatalf("log mount %q has non-finite local transform", m.Mount)
		}
	}
	if _, ok := logItem.Mount(character.MountHandRTool); !ok {
		t.Fatalf("log is missing hand_r_tool mount")
	}
	if _, ok := b.Items.Asset("item-missing"); ok {
		t.Fatalf("unknown item metadata unexpectedly found")
	}

	// The 0.3.0 mesh query still works and resolves to the same asset mesh.
	if m, ok := b.Items.Find("item-log"); !ok || m == nil || len(m.Vertices) == 0 {
		t.Fatalf("legacy Find(item-log) failed after metadata migration")
	}

	// Legacy mesh-only providers keep working for Find, but expose no metadata.
	legacyMesh := items.Log()
	legacy := ItemSet{IDs: []string{"legacy"}, Lookup: func(id string) (*mesh.PropMesh, bool) {
		if id == "legacy" {
			return legacyMesh, true
		}
		return nil, false
	}}
	if got, ok := legacy.Find("legacy"); !ok || got != legacyMesh {
		t.Fatalf("legacy ItemSet.Find failed")
	}
	if _, ok := legacy.Asset("legacy"); ok {
		t.Fatalf("legacy mesh-only ItemSet exposed metadata")
	}
	// Metadata-only providers still answer Find through the asset mesh.
	metaOnly := ItemSet{IDs: []string{"item-axe-crude"}, LookupAsset: b.Items.LookupAsset}
	if m, ok := metaOnly.Find("item-axe-crude"); !ok || m == nil || len(m.Vertices) == 0 {
		t.Fatalf("metadata-only ItemSet.Find failed")
	}
}

func TestValleyCharactersIncludeResidentVariants(t *testing.T) {
	b := ValleyBundle()
	variants := character.ResidentVariants()
	livestock := character.Livestock()
	if len(b.Characters.IDs) != 1+len(variants)+len(livestock) {
		t.Fatalf("character provider IDs = %d, want resident-base + %d variants + %d livestock", len(b.Characters.IDs), len(variants), len(livestock))
	}
	if b.Characters.IDs[0] != "resident-base" {
		t.Fatalf("character provider first ID = %q, want resident-base", b.Characters.IDs[0])
	}
	for i, want := range variants {
		if b.Characters.IDs[i+1] != want.ID {
			t.Fatalf("character provider ID[%d] = %q, want %q", i+1, b.Characters.IDs[i+1], want.ID)
		}
		got, ok := b.Characters.Find(want.ID)
		if !ok || got == nil {
			t.Fatalf("resident variant %q missing from ValleyBundle", want.ID)
		}
		if got.NameKey != want.NameKey || got.PreviewGroup != "residents" {
			t.Fatalf("resident variant %q metadata = %q/%q", want.ID, got.NameKey, got.PreviewGroup)
		}
		if len(got.Mounts) != 3 || len(got.Clips) != 28 || len(got.ClipOrder) != 28 {
			t.Fatalf("resident variant %q mounts/clips/order = %d/%d/%d", want.ID, len(got.Mounts), len(got.Clips), len(got.ClipOrder))
		}
	}
}

func TestValleyCharactersIncludeLivestock(t *testing.T) {
	b := ValleyBundle()
	livestock := character.Livestock()
	wantOrder := []string{"animal-cow", "animal-beef", "animal-sheep", "animal-pig", "animal-chicken", "animal-rooster"}
	if len(livestock) != len(wantOrder) {
		t.Fatalf("character.Livestock count = %d, want %d", len(livestock), len(wantOrder))
	}
	offset := len(b.Characters.IDs) - len(livestock)
	if offset != 1+len(character.ResidentVariants()) {
		t.Fatalf("livestock start offset = %d, want resident-base + resident variants", offset)
	}
	for i, id := range wantOrder {
		if got := b.Characters.IDs[offset+i]; got != id {
			t.Fatalf("character provider livestock[%d] = %q, want %q", i, got, id)
		}
		model, ok := b.Characters.Find(id)
		if !ok || model == nil {
			t.Fatalf("livestock %q missing from ValleyBundle", id)
		}
		if model.NameKey != "preview.asset."+id || model.PreviewGroup != "livestock" {
			t.Fatalf("livestock %q metadata = %q/%q", id, model.NameKey, model.PreviewGroup)
		}
		if len(model.Mounts) != 0 || len(model.Clips) != 5 || len(model.ClipOrder) != 5 {
			t.Fatalf("livestock %q mounts/clips/order = %d/%d/%d, want 0/5/5", id, len(model.Mounts), len(model.Clips), len(model.ClipOrder))
		}
		if _, ok := model.Clips[character.ClipIdle]; !ok {
			t.Fatalf("livestock %q missing idle", id)
		}
		if _, ok := model.Clips[character.ClipWalk]; !ok {
			t.Fatalf("livestock %q missing walk", id)
		}
		if _, ok := model.Clips[character.ClipStartle]; !ok {
			t.Fatalf("livestock %q missing startle", id)
		}
		if _, ok := model.Clips[character.ClipRest]; !ok {
			t.Fatalf("livestock %q missing rest", id)
		}
		walk := model.Clips[character.ClipWalk]
		if walk.RootSpeed <= 0 {
			t.Fatalf("livestock %q walk root speed = %v", id, walk.RootSpeed)
		}
	}
}

func TestItemMountsAlignWithResidentActionMetadata(t *testing.T) {
	b := ValleyBundle()
	axe, ok := b.Items.Asset("item-axe-crude")
	if !ok {
		t.Fatalf("sanity: sample items missing")
	}
	chop, ok := character.ActionInfoFor(character.ClipChop)
	if !ok {
		t.Fatalf("chop missing from ActionInfos")
	}
	if chop.ToolTag != character.ToolAxe || chop.PrimaryMount != character.MountHandRTool {
		t.Fatalf("chop metadata = %+v", chop)
	}
	axeMount, ok := axe.Mount(chop.PrimaryMount)
	if !ok || !axeMount.Local.IsFinite() {
		t.Fatalf("axe metadata lacks finite %q mount", chop.PrimaryMount)
	}
	// The right-hand axe grip keeps the 0.3.0 sample rotation: handle +Y to
	// hand +Z (Rx +90°) and blade +X to hand -Y (Rz -90°).
	wantRot := animation.V(math.Pi/2, 0, -math.Pi/2)
	if math.Abs(float64(axeMount.Local.Rot.X-wantRot.X)) > 1e-5 ||
		math.Abs(float64(axeMount.Local.Rot.Y-wantRot.Y)) > 1e-5 ||
		math.Abs(float64(axeMount.Local.Rot.Z-wantRot.Z)) > 1e-5 {
		t.Fatalf("axe grip rotation = %+v, want %+v", axeMount.Local.Rot, wantRot)
	}
	logItem, ok := b.Items.Asset("item-log")
	if !ok {
		t.Fatalf("sanity: item-log missing")
	}
	carry, ok := character.ActionInfoFor(character.ClipCarryWalk)
	if !ok {
		t.Fatalf("carry-walk missing from ActionInfos")
	}
	if carry.PrimaryMount != character.MountBackCarry {
		t.Fatalf("carry-walk primary mount = %q, want back_carry", carry.PrimaryMount)
	}
	if def, ok := logItem.DefaultMount(); !ok || def.Mount != carry.PrimaryMount || !def.Local.IsFinite() {
		t.Fatalf("item-log default mount = %+v (ok=%v), want finite %q", def, ok, carry.PrimaryMount)
	}
	if _, ok := logItem.Mount(character.MountHandRTool); !ok {
		t.Fatalf("item-log missing alternate hand_r_tool mount")
	}
	// Every item use clip/mount must resolve against the 0.3.1 resident models.
	models := b.Characters
	clipSet := map[animation.ClipID]bool{}
	mountSet := map[character.MountID]bool{}
	for _, id := range models.IDs {
		m, ok := models.Find(id)
		if !ok || m == nil {
			continue
		}
		for clip := range m.Clips {
			clipSet[clip] = true
		}
		for _, mt := range m.Mounts {
			mountSet[mt.ID] = true
		}
	}
	for _, id := range b.Items.IDs {
		asset, _ := b.Items.Asset(id)
		for _, mt := range asset.Mounts {
			if !mountSet[mt.Mount] {
				t.Fatalf("item %q mount %q not declared by any resident model", id, mt.Mount)
			}
		}
		if asset.UseClip != "" && !clipSet[asset.UseClip] {
			t.Fatalf("item %q use clip %q not declared by any resident model", id, asset.UseClip)
		}
		if asset.UseClip != "" {
			info, ok := character.ActionInfoFor(asset.UseClip)
			if !ok {
				t.Fatalf("item %q use clip %q missing from ActionInfos", id, asset.UseClip)
			}
			if info.ToolTag != "" && string(info.ToolTag) != asset.ToolTag {
				t.Fatalf("item %q tool tag %q != action %q tag %q", id, asset.ToolTag, asset.UseClip, info.ToolTag)
			}
			if info.PrimaryMount != "" {
				_, hasPrimary := asset.Mount(info.PrimaryMount)
				hasSecondary := false
				if info.SecondaryMount != "" {
					_, hasSecondary = asset.Mount(info.SecondaryMount)
				}
				if !hasPrimary && !hasSecondary {
					t.Fatalf("item %q lacks action %q primary %q and secondary %q mounts", id, asset.UseClip, info.PrimaryMount, info.SecondaryMount)
				}
			}
		}
	}
}

func TestValleyToolsMatchFrozenContract(t *testing.T) {
	b := ValleyBundle()
	type useMeta struct {
		clip  animation.ClipID
		tag   string
		mount character.MountID
		icon  string
	}
	byClass := map[items.ToolClass]useMeta{
		items.ToolClassAxe:              {character.ClipChop, string(character.ToolAxe), character.MountHandRTool, "icon-item-axe"},
		items.ToolClassPickaxe:          {character.ClipMine, string(character.ToolPickaxe), character.MountHandRTool, "icon-item-pickaxe"},
		items.ToolClassFishingRod:       {character.ClipFish, string(character.ToolFishingRod), character.MountHandRTool, "icon-item-fishing-rod"},
		items.ToolClassHoe:              {character.ClipFarmHoe, string(character.ToolHoe), character.MountHandRTool, "icon-item-hoe"},
		items.ToolClassScythe:           {character.ClipFarmHarvest, string(character.ToolScythe), character.MountHandRTool, "icon-item-scythe"},
		items.ToolClassHammer:           {character.ClipBuildHammer, string(character.ToolHammer), character.MountHandRTool, "icon-item-hammer"},
		items.ToolClassBlacksmithHammer: {character.ClipBlacksmith, string(character.ToolForgeTools), character.MountHandRTool, "icon-item-blacksmith-hammer"},
		items.ToolClassTongs:            {character.ClipBlacksmith, string(character.ToolForgeTools), character.MountHandLTool, "icon-item-tongs"},
		items.ToolClassShepherdStaff:    {character.ClipPasture, string(character.ToolShepherdStaff), character.MountHandRTool, "icon-item-shepherd-staff"},
		items.ToolClassHuntingBow:       {character.ClipHuntBow, string(character.ToolHuntingBow), character.MountHandLTool, "icon-item-hunting-bow"},
		items.ToolClassMilkingBucket:    {character.ClipMilk, string(character.ToolMilkingBucket), character.MountHandLTool, "icon-item-milking-bucket"},
		items.ToolClassShears:           {character.ClipShear, string(character.ToolShears), character.MountHandRTool, "icon-item-shears"},
	}
	specs := items.Tools()
	if len(specs) != 24 {
		t.Fatalf("items.Tools() = %d, want 24", len(specs))
	}
	wantGrip := animation.V(math.Pi/2, 0, -math.Pi/2)
	for _, spec := range specs {
		meta, ok := byClass[spec.Class]
		if !ok {
			t.Fatalf("tool %q has unexpected class %q", spec.ID, spec.Class)
		}
		asset, ok := b.Items.Asset(spec.ID)
		if !ok {
			t.Fatalf("ValleyBundle.Items missing tool %q", spec.ID)
		}
		if asset.ID != spec.ID || asset.NameKey != "preview.asset."+spec.ID ||
			asset.PreviewGroup != "items" || asset.IconKey != meta.icon {
			t.Fatalf("tool %q metadata = %+v", spec.ID, asset)
		}
		if asset.UseClip != meta.clip || asset.ToolTag != meta.tag {
			t.Fatalf("tool %q clip/tag = %q/%q, want %q/%q", spec.ID, asset.UseClip, asset.ToolTag, meta.clip, meta.tag)
		}
		if len(asset.Mounts) != 1 {
			t.Fatalf("tool %q mounts = %+v, want one preset grip", spec.ID, asset.Mounts)
		}
		m := asset.Mounts[0]
		if m.Mount != meta.mount {
			t.Fatalf("tool %q mount = %q, want %q", spec.ID, m.Mount, meta.mount)
		}
		if !m.Local.IsFinite() || m.Local.Pos != (animation.V(0, 0, 0)) ||
			math.Abs(float64(m.Local.Rot.X-wantGrip.X)) > 1e-5 ||
			math.Abs(float64(m.Local.Rot.Y-wantGrip.Y)) > 1e-5 ||
			math.Abs(float64(m.Local.Rot.Z-wantGrip.Z)) > 1e-5 {
			t.Fatalf("tool %q grip local = %+v, want origin + shared rotation %+v", spec.ID, m.Local, wantGrip)
		}
		info, ok := character.ActionInfoFor(asset.UseClip)
		if !ok || string(info.ToolTag) != asset.ToolTag {
			t.Fatalf("tool %q use clip %q does not declare tag %q", spec.ID, asset.UseClip, asset.ToolTag)
		}
		if m.Mount != info.PrimaryMount && m.Mount != info.SecondaryMount {
			t.Fatalf("tool %q mount %q is neither %q primary nor %q secondary", spec.ID, m.Mount, info.PrimaryMount, info.SecondaryMount)
		}
		if asset.Mesh == nil || len(asset.Mesh.Vertices) == 0 || len(asset.Mesh.Indices) == 0 {
			t.Fatalf("tool %q metadata has an empty mesh", spec.ID)
		}
		if tris := len(asset.Mesh.Indices) / 3; tris <= 0 || tris > spec.Budget {
			t.Fatalf("tool %q triangles = %d, want 1..%d", spec.ID, tris, spec.Budget)
		}
		// The 0.3.0 legacy mesh lookup must keep finding each tool.
		if m, ok := b.Items.Find(spec.ID); !ok || m == nil || len(m.Vertices) == 0 {
			t.Fatalf("legacy Find(%q) failed", spec.ID)
		}
	}
	// The provider IDs start with the 24 canonical tools, then the 29 frozen
	// items (including item-log) in item-catalog order.
	goods := items.Items()
	if len(b.Items.IDs) != len(specs)+len(goods) || len(goods) != 29 {
		t.Fatalf("item provider IDs = %d, want %d tools + %d items", len(b.Items.IDs), len(specs), len(goods))
	}
	for i, spec := range specs {
		if b.Items.IDs[i] != spec.ID {
			t.Fatalf("item provider ID[%d] = %q, want tool %q", i, b.Items.IDs[i], spec.ID)
		}
	}
	for i, spec := range goods {
		if got := b.Items.IDs[len(specs)+i]; got != spec.ID {
			t.Fatalf("item provider ID[%d] = %q, want item %q", len(specs)+i, got, spec.ID)
		}
	}
	// For every tool action, the matching assets together cover the action's
	// required primary mount and any secondary (off-hand) mount.
	for _, info := range character.ActionInfos() {
		if info.ToolTag == "" {
			continue
		}
		primary, secondary := 0, 0
		for _, spec := range specs {
			asset, _ := b.Items.Asset(spec.ID)
			if asset.ToolTag != string(info.ToolTag) {
				continue
			}
			if _, ok := asset.Mount(info.PrimaryMount); ok {
				primary++
			}
			if info.SecondaryMount != "" {
				if _, ok := asset.Mount(info.SecondaryMount); ok {
					secondary++
				}
			}
		}
		if primary == 0 {
			t.Fatalf("tool tag %q has no asset for action %q primary mount %q", info.ToolTag, info.Clip, info.PrimaryMount)
		}
		if info.SecondaryMount != "" && secondary == 0 {
			t.Fatalf("tool tag %q has no asset for action %q secondary mount %q", info.ToolTag, info.Clip, info.SecondaryMount)
		}
		if info.ToolTag == character.ToolForgeTools && (primary != 2 || secondary != 2) {
			t.Fatalf("forge-tools mount coverage = primary:%d secondary:%d, want 2/2 (crude+upgraded hammer/tongs)", primary, secondary)
		}
	}
}

func TestValleyItemAssetsMatchFrozenContract(t *testing.T) {
	b := ValleyBundle()
	type wantItem struct {
		group items.ItemGroup
		clip  animation.ClipID
		def   character.MountID
	}
	want := []struct {
		id string
		wantItem
	}{
		{"item-stick", wantItem{items.ItemGroupRaw, "", character.MountHandRTool}},
		{"item-log", wantItem{items.ItemGroupRaw, "", character.MountBackCarry}},
		{"item-plank", wantItem{items.ItemGroupRaw, "", character.MountHandRTool}},
		{"item-stone", wantItem{items.ItemGroupRaw, "", character.MountHandRTool}},
		{"item-brick", wantItem{items.ItemGroupRaw, "", character.MountHandRTool}},
		{"item-lime", wantItem{items.ItemGroupRaw, "", character.MountBackCarry}},
		{"item-charcoal", wantItem{items.ItemGroupRaw, "", character.MountBackCarry}},
		{"item-berries", wantItem{items.ItemGroupFarm, character.ClipEat, character.MountHandRTool}},
		{"item-mushroom", wantItem{items.ItemGroupFarm, character.ClipEat, character.MountHandRTool}},
		{"item-herb", wantItem{items.ItemGroupFarm, character.ClipHeal, character.MountHandRTool}},
		{"item-fish", wantItem{items.ItemGroupFarm, character.ClipEat, character.MountHandRTool}},
		{"item-game", wantItem{items.ItemGroupFarm, "", character.MountBackCarry}},
		{"item-wheat", wantItem{items.ItemGroupFarm, "", character.MountHandRTool}},
		{"item-vegetable", wantItem{items.ItemGroupFarm, character.ClipEat, character.MountHandRTool}},
		{"item-fruit", wantItem{items.ItemGroupFarm, character.ClipEat, character.MountHandRTool}},
		{"item-grapes", wantItem{items.ItemGroupFarm, character.ClipEat, character.MountHandRTool}},
		{"item-flour", wantItem{items.ItemGroupFood, character.ClipBake, character.MountHandRTool}},
		{"item-bread", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-meal", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-honey", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-egg", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-milk", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-meat", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-ale", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-wine", wantItem{items.ItemGroupFood, character.ClipEat, character.MountHandRTool}},
		{"item-wool", wantItem{items.ItemGroupTextile, "", character.MountHandRTool}},
		{"item-leather", wantItem{items.ItemGroupTextile, "", character.MountHandRTool}},
		{"item-cloth", wantItem{items.ItemGroupTextile, "", character.MountHandRTool}},
		{"item-clothes", wantItem{items.ItemGroupTextile, "", character.MountHandRTool}},
	}
	specs := items.Items()
	if len(specs) != 29 || len(want) != 29 {
		t.Fatalf("item catalog = %d (want list %d), want 29", len(specs), len(want))
	}
	seenName := map[string]bool{}
	for i, w := range want {
		spec := specs[i]
		if spec.ID != w.id {
			t.Fatalf("item[%d] = %q, want %q", i, spec.ID, w.id)
		}
		if spec.Group != w.group {
			t.Fatalf("item %q group = %q, want %q", w.id, spec.Group, w.group)
		}
		asset, ok := b.Items.Asset(w.id)
		if !ok {
			t.Fatalf("ValleyBundle.Items missing item %q", w.id)
		}
		if asset.ID != w.id || asset.NameKey != "preview.asset."+w.id ||
			asset.PreviewGroup != "items" || asset.IconKey != spec.IconKey ||
			asset.UseClip != w.clip || asset.ToolTag != "" {
			t.Fatalf("item %q metadata = %+v, want clip %q", w.id, asset, w.clip)
		}
		if seenName[asset.NameKey] {
			t.Fatalf("duplicate item name key %q", asset.NameKey)
		}
		seenName[asset.NameKey] = true
		if asset.Mesh == nil || len(asset.Mesh.Vertices) == 0 || len(asset.Mesh.Indices) == 0 {
			t.Fatalf("item %q metadata has an empty mesh", w.id)
		}
		if tris := len(asset.Mesh.Indices) / 3; tris <= 0 || tris > spec.Budget {
			t.Fatalf("item %q triangles = %d, want 1..%d", w.id, tris, spec.Budget)
		}
		// Every item has a hand mount and, except the hand-only meal, a back
		// mount. The default must come first and match the frozen table.
		backAllowed := w.id != "item-meal"
		wantMounts := 1
		if backAllowed {
			wantMounts = 2
		}
		if len(asset.Mounts) != wantMounts {
			t.Fatalf("item %q mounts = %d, want %d", w.id, len(asset.Mounts), wantMounts)
		}
		if asset.Mounts[0].Mount != w.def {
			t.Fatalf("item %q default mount = %q, want %q", w.id, asset.Mounts[0].Mount, w.def)
		}
		hand, hasHand := asset.Mount(character.MountHandRTool)
		back, hasBack := asset.Mount(character.MountBackCarry)
		if !hasHand {
			t.Fatalf("item %q lacks hand_r_tool mount", w.id)
		}
		if backAllowed != hasBack {
			t.Fatalf("item %q back mount present = %v, want %v", w.id, hasBack, backAllowed)
		}
		for _, m := range asset.Mounts {
			if !m.Local.IsFinite() {
				t.Fatalf("item %q mount %q has non-finite local transform", w.id, m.Mount)
			}
			// Items hang upright on their mounts; only tools use the hand
			// rotation, and no item introduces arbitrary spin.
			if m.Local.Rot != (animation.V(0, 0, 0)) {
				t.Fatalf("item %q mount %q local rotation = %+v, want zero", w.id, m.Mount, m.Local.Rot)
			}
			if m.Mount == character.MountBackCarry && !back.Local.IsFinite() {
				t.Fatalf("item %q back transform invalid", w.id)
			}
		}
		if !hand.Local.IsFinite() {
			t.Fatalf("item %q hand transform invalid", w.id)
		}
		// Every registered use clip exists in the character action table and
		// the item exposes the mount that the eat action optionally names.
		if asset.UseClip != "" {
			info, ok := character.ActionInfoFor(asset.UseClip)
			if !ok {
				t.Fatalf("item %q use clip %q missing from ActionInfos", w.id, asset.UseClip)
			}
			if info.PrimaryMount != "" {
				if _, ok := asset.Mount(info.PrimaryMount); !ok {
					t.Fatalf("item %q lacks action %q primary mount %q", w.id, asset.UseClip, info.PrimaryMount)
				}
			}
		}
		if m, ok := b.Items.Find(w.id); !ok || m == nil || len(m.Vertices) == 0 {
			t.Fatalf("legacy Find(%q) failed", w.id)
		}
	}
	// Sanity-check the named use-clip clusters from ASSETS §4.6.
	for _, id := range []string{"item-berries", "item-bread", "item-meal", "item-ale", "item-wine"} {
		asset, _ := b.Items.Asset(id)
		if asset.UseClip != character.ClipEat {
			t.Fatalf("%q use clip = %q, want eat", id, asset.UseClip)
		}
	}
	if asset, _ := b.Items.Asset("item-herb"); asset.UseClip != character.ClipHeal {
		t.Fatalf("item-herb use clip = %q, want heal", asset.UseClip)
	}
	if asset, _ := b.Items.Asset("item-flour"); asset.UseClip != character.ClipBake {
		t.Fatalf("item-flour use clip = %q, want bake", asset.UseClip)
	}
	if asset, _ := b.Items.Asset("item-meal"); len(asset.Mounts) != 1 || asset.Mounts[0].Mount != character.MountHandRTool {
		t.Fatalf("item-meal mounts = %+v, want hand_r_tool only", asset.Mounts)
	}
}

func mutateItemBundle(id string, mutate func(*ItemAsset)) Bundle {
	b := ValleyBundle()
	orig := b.Items.LookupAsset
	b.Items.LookupAsset = func(itemID string) (ItemAsset, bool) {
		a, ok := orig(itemID)
		if ok && itemID == id {
			mutate(&a)
		}
		return a, ok
	}
	return b
}

func TestBundleValidationLocatesBadItemMetadata(t *testing.T) {
	identity := animation.IdentityTransform()
	cases := []struct {
		name string
		want string
		mut  func(*ItemAsset)
	}{
		{"empty name key", "name key", func(a *ItemAsset) { a.NameKey = " " }},
		{"empty preview group", "preview group", func(a *ItemAsset) { a.PreviewGroup = "" }},
		{"empty icon key", "icon key", func(a *ItemAsset) { a.IconKey = "" }},
		{"nil mesh", "mesh", func(a *ItemAsset) { a.Mesh = nil }},
		{"no mounts", "no mounts", func(a *ItemAsset) { a.Mounts = nil }},
		{"empty mount ID", "empty ID", func(a *ItemAsset) { a.Mounts[0].Mount = "" }},
		{"unknown mount", "unknown mount", func(a *ItemAsset) {
			a.Mounts = []ItemMount{{Mount: "hand_unknown", Local: identity}}
		}},
		{"duplicate mount", "duplicate mount", func(a *ItemAsset) {
			a.Mounts = append(a.Mounts, a.Mounts[0])
		}},
		{"non-finite mount local", "non-finite", func(a *ItemAsset) {
			a.Mounts[0].Local.Pos.X = float32(math.NaN())
		}},
		{"unknown use clip", "unknown use clip", func(a *ItemAsset) { a.UseClip = "missing-clip" }},
		{"wrong returned ID", "item-axe-crude", func(a *ItemAsset) { a.ID = "other" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := mutateItemBundle("item-axe-crude", tc.mut)
			err := b.Validate()
			if err == nil {
				t.Fatalf("Validate accepted invalid item (%s)", tc.name)
			}
			msg := err.Error()
			for _, want := range []string{"valley", "item", "item-axe-crude", tc.want} {
				if !strings.Contains(msg, want) {
					t.Fatalf("error %q does not contain %q", msg, want)
				}
			}
		})
	}
}

func testStateAsset(id string, m *mesh.PropMesh) StateAsset {
	identity := animation.IdentityTransform()
	return StateAsset{
		ID:           id,
		NameKey:      "preview.asset." + id,
		PreviewGroup: "resources",
		Parts: []StateStageMesh{
			{Part: "full", Stage: "full", Mesh: m},
			{Part: "depleted", Stage: "depleted", Mesh: m},
		},
		Timeline: animation.StageTimeline{Parts: []animation.StagePart{
			{Part: "full", Stage: "full", Start: 0, End: 0.6, From: identity, To: identity},
			{Part: "depleted", Stage: "depleted", Start: 0.6, End: 1, From: identity, To: identity},
		}},
		Idle: &animation.Clip{
			ID: "idle", Duration: 1, Loop: true,
			Tracks: []animation.Track{{Part: "full", Keys: []animation.Keyframe{
				{Time: 0, Transform: identity},
				{Time: 1, Transform: identity},
			}}},
		},
		Anchors: []StateAnchor{
			{State: "full", Progress: 0.25},
			{State: "depleted", Progress: 0.8},
		},
		Durations: []StateDuration{
			{State: "grow", Seconds: 1},
			{State: "depleted", Seconds: .2},
			{State: "regrow", Seconds: 1},
		},
	}
}

func testStockAsset(id string, m *mesh.PropMesh) StateAsset {
	a := testStateAsset(id, m)
	a.PreviewGroup = "stockpiles"
	a.Anchors = []StateAnchor{
		{State: "empty", Progress: 0},
		{State: "half", Progress: 0.5},
		{State: "full", Progress: 1},
	}
	a.Durations = []StateDuration{
		{State: "add", Seconds: 1.2},
		{State: "remove", Seconds: 1},
	}
	a.Contents = []string{"item-log"}
	return a
}

func TestBundleStateSlotsOptionalAndValidated(t *testing.T) {
	b := ValleyBundle()
	if b.Nodes.Lookup == nil {
		t.Fatal("valley bundle missing the step 10 node provider")
	}
	if b.Stockpiles.Lookup == nil {
		t.Fatal("valley bundle missing the step 12 stockpile provider")
	}
	// Both state slots became required when valley gained their providers; an
	// empty slot is a validation error naming the missing provider.
	missing := b
	missing.Nodes = StateSet{}
	if err := missing.Validate(); err == nil || !strings.Contains(err.Error(), "missing node provider") {
		t.Fatalf("bundle without node provider = %v, want missing node provider", err)
	}
	missingStock := b
	missingStock.Stockpiles = StateSet{}
	if err := missingStock.Validate(); err == nil || !strings.Contains(err.Error(), "missing stockpile provider") {
		t.Fatalf("bundle without stockpile provider = %v, want missing stockpile provider", err)
	}
	b.Nodes = StateSet{
		IDs: []string{"resource-test"},
		Lookup: func(id string) (StateAsset, bool) {
			if id != "resource-test" {
				return StateAsset{}, false
			}
			return testStateAsset(id, items.Axe()), true
		},
	}
	b.Stockpiles = StateSet{
		IDs: []string{"stock-test"},
		Lookup: func(id string) (StateAsset, bool) {
			if id != "stock-test" {
				return StateAsset{}, false
			}
			return testStockAsset(id, items.Log()), true
		},
	}
	if err := b.Validate(); err != nil {
		t.Fatalf("valid state providers rejected: %v", err)
	}
	node, ok := b.Nodes.Find("resource-test")
	if !ok || node.ID != "resource-test" || len(node.Anchors) != 2 || node.Idle == nil {
		t.Fatalf("node lookup = %+v, ok=%v", node, ok)
	}
	if _, ok := b.Nodes.Find("missing"); ok {
		t.Fatalf("unknown node lookup returned ok")
	}
	stock, ok := b.Stockpiles.Find("stock-test")
	if !ok || stock.ID != "stock-test" || len(stock.Anchors) != 3 || len(stock.Contents) != 1 {
		t.Fatalf("stockpile lookup = %+v, ok=%v", stock, ok)
	}
}

func TestBundleValidationLocatesBadStateAssets(t *testing.T) {
	degenerate := func(b *Bundle, set func(*StateAsset)) {
		b.Nodes = StateSet{
			IDs: []string{"resource-test"},
			Lookup: func(id string) (StateAsset, bool) {
				if id != "resource-test" {
					return StateAsset{}, false
				}
				a := testStateAsset(id, items.Axe())
				set(&a)
				return a, true
			},
		}
	}
	cases := []struct {
		name string
		want string
		mut  func(*StateAsset)
	}{
		{"missing mesh", "stage mesh", func(a *StateAsset) { a.Parts[0].Mesh = nil }},
		{"timeline mismatch", "timeline", func(a *StateAsset) { a.Timeline.Parts = a.Timeline.Parts[:1] }},
		{"duplicate part", "duplicate stage mesh", func(a *StateAsset) { a.Parts[1].Part = a.Parts[0].Part }},
		{"idle undeclared part", "undeclared part", func(a *StateAsset) { a.Idle.Tracks[0].Part = "missing" }},
		{"missing anchors", "state anchor", func(a *StateAsset) { a.Anchors = nil }},
		{"duplicate anchor", "duplicate state anchor", func(a *StateAsset) { a.Anchors = append(a.Anchors, a.Anchors[0]) }},
		{"bad anchor progress", "progress", func(a *StateAsset) { a.Anchors[0].Progress = 1.5 }},
		{"empty anchor state", "empty state", func(a *StateAsset) { a.Anchors[0].State = " " }},
		{"empty name key", "name key", func(a *StateAsset) { a.NameKey = " " }},
		{"empty preview group", "preview group", func(a *StateAsset) { a.PreviewGroup = "" }},
		{"unknown mount parent", "unknown parent", func(a *StateAsset) {
			a.Mounts = []StateMount{{ID: "m", Parent: "missing", Offset: animation.IdentityTransform()}}
		}},
		{"non-finite mount offset", "non-finite", func(a *StateAsset) {
			a.Mounts = []StateMount{{
				ID: "m", Parent: a.Parts[0].Part,
				Offset: animation.Transform{Pos: animation.V(float32(math.NaN()), 0, 0)},
			}}
		}},
		{"empty content reference", "content reference", func(a *StateAsset) { a.Contents = []string{" "} }},
		{"duplicate duration state", "duplicate state duration", func(a *StateAsset) {
			a.Durations = append(a.Durations, a.Durations[0])
		}},
		{"empty duration state", "empty state", func(a *StateAsset) { a.Durations[0].State = " " }},
		{"bad duration seconds", "invalid seconds", func(a *StateAsset) { a.Durations[0].Seconds = 0 }},
		{"non-finite duration seconds", "invalid seconds", func(a *StateAsset) {
			a.Durations[1].Seconds = float32(math.NaN())
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := ValleyBundle()
			degenerate(&b, tc.mut)
			err := b.Validate()
			if err == nil {
				t.Fatalf("Validate accepted invalid node (%s)", tc.name)
			}
			msg := err.Error()
			for _, want := range []string{"valley", "node", "resource-test", tc.want} {
				if !strings.Contains(msg, want) {
					t.Fatalf("error %q does not contain %q", msg, want)
				}
			}
		})
	}
	t.Run("stockpile missing content item", func(t *testing.T) {
		b := ValleyBundle()
		b.Stockpiles = StateSet{
			IDs: []string{"stock-test"},
			Lookup: func(id string) (StateAsset, bool) {
				a := testStockAsset(id, items.Log())
				a.Contents = []string{"item-missing"}
				return a, true
			},
		}
		err := b.Validate()
		if err == nil {
			t.Fatalf("missing stockpile content item accepted")
		}
		msg := err.Error()
		for _, want := range []string{"valley", "stockpile", "stock-test", "item-missing"} {
			if !strings.Contains(msg, want) {
				t.Fatalf("error %q does not contain %q", msg, want)
			}
		}
	})
	t.Run("stockpile content reference resolves", func(t *testing.T) {
		b := ValleyBundle()
		b.Stockpiles = StateSet{
			IDs: []string{"stock-test"},
			Lookup: func(id string) (StateAsset, bool) {
				return testStockAsset(id, items.Log()), true
			},
		}
		if err := b.Validate(); err != nil {
			t.Fatalf("valid stockpile content reference rejected: %v", err)
		}
	})
}

func TestBundleValidationLocatesBadNodeActors(t *testing.T) {
	base := ValleyBundle()
	original, ok := base.Nodes.Find("resource-game-rabbit")
	if !ok || original.Actor == nil {
		t.Fatal("valley bundle missing the rabbit prey actor fixture")
	}
	cases := []struct {
		name string
		want string
		mut  func(*StateAsset)
	}{
		{"nil model", "nil model", func(a *StateAsset) { a.Actor.Model = nil }},
		{"empty model", "empty ID", func(a *StateAsset) {
			a.Actor.Model = &character.Model{}
		}},
		{"model without clips", "has no clips", func(a *StateAsset) {
			m := *a.Actor.Model
			m.Clips = nil
			a.Actor.Model = &m
		}},
		{"missing run clip", "missing \"run\" clip", func(a *StateAsset) {
			a.Actor.ClipOrder = []animation.ClipID{"idle", "startle"}
		}},
		{"unknown actor clip", "unknown clip", func(a *StateAsset) {
			a.Actor.ClipOrder = append(a.Actor.ClipOrder, "walk")
		}},
		{"duplicate actor clip", "duplicate clip", func(a *StateAsset) {
			a.Actor.ClipOrder = []animation.ClipID{"idle", "idle", "startle", "run"}
		}},
		{"no actor windows", "no visible windows", func(a *StateAsset) { a.Actor.Visible = nil }},
		{"bad actor window", "invalid range", func(a *StateAsset) {
			a.Actor.Visible[0].Start = .60
			a.Actor.Visible[0].End = .50
		}},
		{"bad actor fade", "invalid fade", func(a *StateAsset) { a.Actor.Visible[0].FadeIn = -1 }},
		{"unknown actor mount", "unknown mount", func(a *StateAsset) {
			a.Actor.Mounts = []character.MountID{"hand_r_tool"}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := original
			actor := *a.Actor
			// Deep-copy the mutable slices so each subtest starts clean.
			actor.ClipOrder = append([]animation.ClipID(nil), actor.ClipOrder...)
			actor.Visible = append([]ActorWindow(nil), actor.Visible...)
			a.Actor = &actor
			tc.mut(&a)
			b := ValleyBundle()
			b.Nodes = StateSet{
				IDs: []string{a.ID},
				Lookup: func(id string) (StateAsset, bool) {
					if id != a.ID {
						return StateAsset{}, false
					}
					return a, true
				},
			}
			err := b.Validate()
			if err == nil {
				t.Fatalf("Validate accepted invalid node actor (%s)", tc.name)
			}
			msg := err.Error()
			for _, want := range []string{"valley", "node", a.ID, tc.want} {
				if !strings.Contains(msg, want) {
					t.Fatalf("error %q does not contain %q", msg, want)
				}
			}
		})
	}
}

func TestBundleStateProviderValidation(t *testing.T) {
	validNode := func(id string) (StateAsset, bool) {
		if id != "resource-test" {
			return StateAsset{}, false
		}
		return testStateAsset(id, items.Axe()), true
	}
	cases := []struct {
		name string
		want string
		set  func(*Bundle)
	}{
		{"node IDs without lookup", "missing node provider", func(b *Bundle) {
			b.Nodes = StateSet{IDs: []string{"resource-test"}}
		}},
		{"node lookup without IDs", "node provider has no assets", func(b *Bundle) {
			b.Nodes = StateSet{Lookup: validNode}
		}},
		{"duplicate node ID", "listed twice", func(b *Bundle) {
			b.Nodes = StateSet{IDs: []string{"resource-test", "resource-test"}, Lookup: validNode}
		}},
		{"node missing from lookup", "resource-test", func(b *Bundle) {
			b.Nodes = StateSet{IDs: []string{"resource-test"}, Lookup: func(string) (StateAsset, bool) {
				return StateAsset{}, false
			}}
		}},
		{"node wrong returned ID", "provider returned ID", func(b *Bundle) {
			b.Nodes = StateSet{IDs: []string{"resource-test"}, Lookup: func(id string) (StateAsset, bool) {
				a := testStateAsset(id, items.Axe())
				a.ID = "other"
				return a, true
			}}
		}},
		{"node missing state duration", "missing \"grow\" state duration", func(b *Bundle) {
			b.Nodes = StateSet{IDs: []string{"resource-test"}, Lookup: func(id string) (StateAsset, bool) {
				a := testStateAsset(id, items.Axe())
				a.Durations = []StateDuration{
					{State: "depleted", Seconds: .2},
					{State: "regrow", Seconds: 1},
				}
				return a, true
			}}
		}},
		{"stockpile lookup without IDs", "stockpile provider has no assets", func(b *Bundle) {
			b.Stockpiles = StateSet{Lookup: func(string) (StateAsset, bool) {
				return StateAsset{}, false
			}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := ValleyBundle()
			tc.set(&b)
			err := b.Validate()
			if err == nil {
				t.Fatalf("Validate accepted invalid state provider (%s)", tc.name)
			}
			msg := err.Error()
			for _, want := range []string{"valley", tc.want} {
				if !strings.Contains(msg, want) {
					t.Fatalf("error %q does not contain %q", msg, want)
				}
			}
		})
	}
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
	if _, ok := is.Asset("item-log"); ok {
		t.Fatalf("zero ItemSet.Asset returned ok")
	}
	var cs CharacterSet
	if _, ok := cs.Find("resident-base"); ok {
		t.Fatalf("zero CharacterSet.Find returned ok")
	}
	var ss StateSet
	if _, ok := ss.Find("resource-test"); ok {
		t.Fatalf("zero StateSet.Find returned ok")
	}
	var item ItemAsset
	if _, ok := item.DefaultMount(); ok {
		t.Fatalf("zero ItemAsset.DefaultMount returned ok")
	}
	// A zero Bundle must fail validation rather than panic.
	var b Bundle
	if err := b.Validate(); err == nil {
		t.Fatalf("zero Bundle passed validation")
	}
}

// A valid local grip can still tip a bucket or drive a long blade through
// the ground. Sample the composed attachment on every resident rig.
func TestResidentToolClearance(t *testing.T) {
	b := ValleyBundle()
	for _, id := range b.Characters.IDs {
		m, ok := b.Characters.Find(id)
		if !ok || m.PreviewGroup != "residents" {
			continue
		}
		for _, spec := range items.Tools() {
			if spec.Class != items.ToolClassMilkingBucket && spec.Class != items.ToolClassScythe {
				continue
			}
			asset, ok := b.Items.Asset(spec.ID)
			if !ok {
				t.Fatalf("missing %s", spec.ID)
			}
			h, ok := asset.DefaultMount()
			if !ok {
				t.Fatalf("missing grip for %s", spec.ID)
			}
			clip := m.Clips[asset.UseClip]
			for i := 0; i <= 64; i++ {
				at := clip.Duration * float32(i) / 64
				hand, ok := m.Pose(asset.UseClip, at).MountTransform(h.Mount)
				if !ok {
					t.Fatalf("%s missing %s", id, h.Mount)
				}
				grip := animation.ComposeTransform(hand, h.Local)
				height := func(x, y, z float32) float32 {
					offset := animation.NewTransform(animation.V(x, y, z), animation.V(0, 0, 0), animation.V(1, 1, 1))
					return animation.ComposeTransform(grip, offset).Pos.Y
				}
				if spec.Class == items.ToolClassMilkingBucket {
					if height(0, 1, 0)-grip.Pos.Y < .99 {
						t.Fatalf("%s tips %s at %.3fs", id, spec.ID, at)
					}
					continue
				}
				for _, v := range asset.Mesh.Vertices {
					if y := height(v.Pos.X, v.Pos.Y, v.Pos.Z); y < 0 {
						t.Fatalf("%s sinks %s to %.3fm at %.3fs", id, spec.ID, y, at)
					}
				}
			}
		}
	}
}

func TestCarryProportions(t *testing.T) {
	set := ValleyItems()
	for id, want := range map[string]float32{"item-mushroom": 1.65, "item-egg": 1.8, "item-berries": 1.55, "item-log": 1, "item-plank": 1, "item-flour": .9} {
		asset, ok := set.Asset(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		for _, mount := range asset.Mounts {
			if got := mount.Local.EffectiveScale(); got != animation.V(want, want, want) {
				t.Errorf("%s %s scale = %v, want %g uniformly", id, mount.Mount, got, want)
			}
		}
	}
}
