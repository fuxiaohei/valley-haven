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
	forgeItems := map[string]bool{}
	seenGrip := map[string]bool{}
	for _, att := range actor.Attachments {
		key := string(att.ToolTag) + ":" + string(att.Mount)
		if seenGrip[key] {
			t.Fatalf("resident preview attaches two tools to the same grip %q", key)
		}
		seenGrip[key] = true
		if att.ToolTag == character.ToolForgeTools {
			forgeItems[att.ItemID] = true
		}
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
	// Step 7 closes the tool loop: one default (crude) tool per tag and grip,
	// with both blacksmith tools present on opposite hands.
	if len(actor.Attachments) != 12 {
		t.Fatalf("resident attachments = %d, want 12 (11 tags, forge-tools uses both hands)", len(actor.Attachments))
	}
	for _, id := range []string{"item-blacksmith-hammer-crude", "item-tongs-crude"} {
		if !forgeItems[id] {
			t.Fatalf("resident forge-tools preview missing %q; attachments = %+v", id, actor.Attachments)
		}
	}
	if !forgeItems["item-blacksmith-hammer-crude"] || !forgeItems["item-tongs-crude"] || len(forgeItems) != 2 {
		t.Fatalf("resident forge-tools items = %v, want the crude hammer and tongs only", forgeItems)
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
