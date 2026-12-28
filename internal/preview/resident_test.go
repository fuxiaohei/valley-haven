package preview

import (
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/theme/kit"
)

func TestResidentSceneHasOneVariantAndCanonicalClips(t *testing.T) {
	bundle := kit.ValleyBundle()
	ids := ResidentAssetIDs(bundle)
	if len(ids) != 20 || ids[0] != "resident-start-a" || ids[len(ids)-1] != "resident-youth" {
		t.Fatalf("ResidentAssetIDs = %v, want the 20 frozen variants", ids)
	}
	scene := AnimatedSceneWithAsset(1, SeasonSpring, CategoryResidents, "", bundle)
	if len(scene.Static) != 1 || scene.Static[0].Label != "ground" || scene.Static[0].Mesh == nil {
		t.Fatalf("resident scene static = %+v, want one neutral ground batch", scene.Static)
	}
	if len(scene.Actors) != 1 {
		t.Fatalf("resident scene actors = %d, want 1", len(scene.Actors))
	}
	actor := scene.Actors[0]
	if actor.AssetID != "resident-start-a" || actor.Model == nil {
		t.Fatalf("default resident actor = %q/%v", actor.AssetID, actor.Model)
	}
	if actor.DefaultClip != character.ClipIdle {
		t.Fatalf("default resident clip = %q, want idle", actor.DefaultClip)
	}
	wantClips := character.ResidentClipIDs()
	if len(actor.Clips) != len(wantClips) || len(wantClips) != 28 {
		t.Fatalf("resident clips = %d, want 28", len(actor.Clips))
	}
	for i, id := range wantClips {
		if actor.Clips[i] != id {
			t.Fatalf("resident clip[%d] = %q, want %q", i, actor.Clips[i], id)
		}
		if _, ok := actor.Model.Clips[id]; !ok {
			t.Fatalf("resident model missing clip %q", id)
		}
	}
	foundAxe := false
	for _, att := range actor.Attachments {
		if att.ItemID != "item-axe-crude" {
			continue
		}
		foundAxe = true
		if att.ToolTag != character.ToolAxe || att.Mount != character.MountHandRTool {
			t.Fatalf("axe attachment = %+v", att)
		}
		if att.Mesh == nil || !att.Local.IsFinite() {
			t.Fatalf("axe attachment mesh/local invalid")
		}
	}
	if !foundAxe {
		t.Fatalf("resident scene missing axe attachment metadata")
	}
	// Selected variant is resolved from the asset ID; unknown IDs fall back
	// to the first valid resident.
	selected := AnimatedSceneWithAsset(3, SeasonDeepWinter, CategoryResidents, "resident-job-priest", bundle)
	if len(selected.Actors) != 1 || selected.Actors[0].AssetID != "resident-job-priest" ||
		selected.Actors[0].Model.NameKey != "preview.asset.resident-job-priest" {
		t.Fatalf("selected resident = %+v", selected.Actors)
	}
	fallback := AnimatedSceneWithAsset(1, SeasonSpring, CategoryResidents, "missing-resident", bundle)
	if len(fallback.Actors) != 1 || fallback.Actors[0].AssetID != "resident-start-a" {
		t.Fatalf("unknown resident fallback = %+v", fallback.Actors)
	}
	wrapper := AnimatedSceneWithTheme(1, SeasonSpring, CategoryResidents, bundle)
	if len(wrapper.Actors) != 1 || wrapper.Actors[0].AssetID != "resident-start-a" {
		t.Fatalf("AnimatedSceneWithTheme residents wrapper = %+v", wrapper.Actors)
	}
	// The actor poses come from the same deterministic model path.
	for _, id := range []animation.ClipID{character.ClipIdle, character.ClipWalk, character.ClipSleep} {
		c, ok := actor.Model.Clip(id)
		if !ok || c.Validate() != nil {
			t.Fatalf("resident clip %q invalid", id)
		}
	}
}
