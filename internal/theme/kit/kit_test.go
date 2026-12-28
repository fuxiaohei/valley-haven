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
	if len(b.Characters.IDs) != 1+len(variants) {
		t.Fatalf("character provider IDs = %d, want resident-base + %d variants", len(b.Characters.IDs), len(variants))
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
				if _, ok := asset.Mount(info.PrimaryMount); !ok {
					t.Fatalf("item %q lacks action %q primary mount %q", id, asset.UseClip, info.PrimaryMount)
				}
			}
		}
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
	a.Contents = []string{"item-log"}
	return a
}

func TestBundleStateSlotsOptionalAndValidated(t *testing.T) {
	b := ValleyBundle()
	if b.Nodes.Lookup != nil || b.Stockpiles.Lookup != nil {
		t.Fatalf("valley bundle unexpectedly registers state providers before steps 10/12")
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
