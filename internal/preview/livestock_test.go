package preview

import (
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/theme/kit"
)

func TestLivestockSceneHasCanonicalSpeciesAndClips(t *testing.T) {
	bundle := kit.ValleyBundle()
	ids := LivestockAssetIDs(bundle)
	if len(ids) != 6 || ids[0] != "animal-cow" || ids[1] != "animal-beef" || ids[2] != "animal-sheep" ||
		ids[3] != "animal-pig" || ids[4] != "animal-chicken" || ids[5] != "animal-rooster" {
		t.Fatalf("LivestockAssetIDs = %v, want the 6 livestock models in order", ids)
	}
	scene := AnimatedSceneWithSelection(1, SeasonSpring, CategoryLivestock, "", "", bundle)
	if len(scene.Static) != 1 || scene.Static[0].Label != "ground" || scene.Static[0].Mesh == nil {
		t.Fatalf("livestock scene static = %+v, want one neutral ground batch", scene.Static)
	}
	if len(scene.Actors) != 1 {
		t.Fatalf("livestock scene actors = %d, want 1", len(scene.Actors))
	}
	actor := scene.Actors[0]
	if actor.AssetID != "animal-cow" || actor.Model == nil {
		t.Fatalf("default livestock actor = %q/%v", actor.AssetID, actor.Model)
	}
	if actor.DefaultClip != character.ClipIdle {
		t.Fatalf("default livestock clip = %q, want idle", actor.DefaultClip)
	}
	if len(actor.Attachments) != 0 {
		t.Fatalf("livestock attachments = %d, want 0", len(actor.Attachments))
	}
	for _, species := range []struct {
		id    string
		clips []animation.ClipID
	}{
		{"animal-cow", character.GrazerClipIDs()},
		{"animal-beef", character.GrazerClipIDs()},
		{"animal-sheep", character.GrazerClipIDs()},
		{"animal-pig", character.GrazerClipIDs()},
		{"animal-chicken", character.PoultryClipIDs()},
		{"animal-rooster", character.PoultryClipIDs()},
	} {
		selected := AnimatedSceneWithSelection(3, SeasonDeepWinter, CategoryLivestock, species.id, "", bundle)
		if len(selected.Actors) != 1 {
			t.Fatalf("%s selected actors = %d", species.id, len(selected.Actors))
		}
		a := selected.Actors[0]
		if a.AssetID != species.id || a.Model == nil || a.Model.PreviewGroup != "livestock" {
			t.Fatalf("selected livestock = %+v", a)
		}
		if len(a.Clips) != len(species.clips) || len(species.clips) != 5 {
			t.Fatalf("%s clips = %d, want 5", species.id, len(a.Clips))
		}
		for i, id := range species.clips {
			if a.Clips[i] != id {
				t.Fatalf("%s clip[%d] = %q, want %q", species.id, i, a.Clips[i], id)
			}
			if _, ok := a.Model.Clips[id]; !ok {
				t.Fatalf("%s model missing clip %q", species.id, id)
			}
		}
		if _, ok := a.Model.Clips[character.ClipStartle]; !ok {
			t.Fatalf("%s missing startle", species.id)
		}
		walk := a.Model.Clips[character.ClipWalk]
		if walk.RootSpeed <= 0 {
			t.Fatalf("%s walk root speed = %v", species.id, walk.RootSpeed)
		}
		for _, at := range []float32{0, .25, .5, .75, 1} {
			_ = a.Model.Pose(a.Clips[0], at*5)
		}
	}
	fallback := AnimatedSceneWithSelection(1, SeasonSpring, CategoryLivestock, "missing-animal", "", bundle)
	if len(fallback.Actors) != 1 || fallback.Actors[0].AssetID != "animal-cow" {
		t.Fatalf("unknown livestock fallback = %+v", fallback.Actors)
	}
	wrapper := AnimatedSceneWithTheme(1, SeasonSpring, CategoryLivestock, bundle)
	if len(wrapper.Actors) != 1 || wrapper.Actors[0].AssetID != "animal-cow" {
		t.Fatalf("AnimatedSceneWithTheme livestock wrapper = %+v", wrapper.Actors)
	}
}

func TestAllLivestockPreviewAssetsSelectable(t *testing.T) {
	bundle := kit.ValleyBundle()
	for _, id := range LivestockAssetIDs(bundle) {
		scene := AnimatedSceneWithSelection(5, SeasonSummer, CategoryLivestock, id, "ignored-mount", bundle)
		if len(scene.Actors) != 1 || scene.Actors[0].AssetID != id {
			t.Fatalf("selecting livestock %q gave actors %+v", id, scene.Actors)
		}
		model := scene.Actors[0].Model
		if err := model.Validate(); err != nil {
			t.Fatalf("preview model %q Validate: %v", id, err)
		}
	}
}
