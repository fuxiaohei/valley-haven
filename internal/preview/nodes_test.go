package preview

import (
	"reflect"
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/theme/kit"
)

var previewResourceIDs = []string{
	"resource-tree-broadleaf",
	"resource-berry-bush",
	"resource-mushroom-patch",
	"resource-herb-patch",
	"resource-fishing-spot",
	"resource-ground-branches",
	"resource-rubble-pile",
	"resource-beehive",
	"resource-game-rabbit",
	"resource-game-deer",
	"resource-game-boar",
}

var previewStockpileIDs = []string{
	"stock-log-pile",
	"stock-plank-pile",
	"stock-stone-pile",
	"stock-grain-sacks",
	"stock-fodder-pile",
	"stock-wool-cloth",
	"stock-tool-rack",
	"stock-barrel",
}

func TestNodeAssetGroupsAndFallback(t *testing.T) {
	b := kit.ValleyBundle()
	if got := NodeGroups(); !reflect.DeepEqual(got, []string{NodeGroupResources, NodeGroupStockpiles}) {
		t.Fatalf("NodeGroups = %v", got)
	}
	if got := NodeAssetIDs(b, NodeGroupResources); !reflect.DeepEqual(got, previewResourceIDs) {
		t.Fatalf("resources IDs = %v", got)
	}
	if got := NodeAssetIDs(b, NodeGroupStockpiles); !reflect.DeepEqual(got, previewStockpileIDs) {
		t.Fatalf("stockpiles IDs = %v", got)
	}
	if got := NodeAssetIDs(b, ""); !reflect.DeepEqual(got, previewResourceIDs) {
		t.Fatalf("empty group IDs = %v, want resources", got)
	}
	if got := NodeGroupDefault(b, NodeGroupResources); got != "resource-tree-broadleaf" {
		t.Fatalf("resources default = %q", got)
	}
	if got := NodeGroupDefault(b, NodeGroupStockpiles); got != "stock-log-pile" {
		t.Fatalf("stockpiles default = %q", got)
	}
	if got := NodeAssetGroup(b, "resource-game-rabbit"); got != NodeGroupResources {
		t.Fatalf("rabbit group = %q", got)
	}
	if got := NodeAssetGroup(b, "stock-barrel"); got != NodeGroupStockpiles {
		t.Fatalf("barrel group = %q", got)
	}
	if got := NodeAssetGroup(b, "missing"); got != "" {
		t.Fatalf("missing group = %q", got)
	}
	// A custom bundle without a nodes provider still resolves the built-in
	// groups deterministically.
	custom := kit.Bundle{ID: "custom-no-nodes"}
	if got := NodeAssetIDs(custom, NodeGroupResources); !reflect.DeepEqual(got, previewResourceIDs) {
		t.Fatalf("fallback resource IDs = %v", got)
	}
	if a := nodePreviewAsset(custom, ""); a.ID != "resource-tree-broadleaf" {
		t.Fatalf("fallback node asset = %q", a.ID)
	}
}

func TestNodeSceneDescriptions(t *testing.T) {
	b := kit.ValleyBundle()
	for _, group := range []string{NodeGroupResources, NodeGroupStockpiles} {
		for _, id := range NodeAssetIDs(b, group) {
			scene := AnimatedSceneWithSelection(17, SeasonSpring, CategoryNodes, id, "", b)
			if len(scene.Static) != 1 {
				t.Fatalf("%s static batches = %d, want neutral ground", id, len(scene.Static))
			}
			if len(scene.Actors) != 0 || len(scene.Buildings) != 0 {
				t.Fatalf("%s unexpected top-level actors/buildings", id)
			}
			if len(scene.States) != 1 {
				t.Fatalf("%s states = %d, want 1", id, len(scene.States))
			}
			spec := scene.States[0]
			if spec.AssetID != id || spec.Asset.ID != id {
				t.Fatalf("state asset = %q/%q, want %q", spec.AssetID, spec.Asset.ID, id)
			}
			if spec.Transform != samplePlacement(0, 0, 0, 0, 1) {
				t.Fatalf("%s state transform = %v, want identity placement", id, spec.Transform)
			}
			if spec.Asset.PreviewGroup != group {
				t.Fatalf("%s preview group = %q, want %q", id, spec.Asset.PreviewGroup, group)
			}
			wantActor := id == "resource-game-rabbit" || id == "resource-game-deer" || id == "resource-game-boar"
			if (spec.Actor != nil) != wantActor {
				t.Fatalf("%s embedded actor = %v, want %v", id, spec.Actor != nil, wantActor)
			}
			if wantActor {
				if spec.Actor.Model == nil || spec.Actor.Model.ID != id {
					t.Fatalf("%s actor model = %+v", id, spec.Actor.Model)
				}
				if !reflect.DeepEqual(spec.Actor.Clips, []animation.ClipID{"idle", "startle", "run"}) {
					t.Fatalf("%s actor clips = %v", id, spec.Actor.Clips)
				}
				if spec.Actor.DefaultClip != "idle" {
					t.Fatalf("%s default clip = %q", id, spec.Actor.DefaultClip)
				}
				if len(spec.Actor.Attachments) != 0 {
					t.Fatalf("%s actor attachments = %d, want none", id, len(spec.Actor.Attachments))
				}
			}
		}
	}
}

func TestNodeSceneFallbackAndSeedDecoration(t *testing.T) {
	b := kit.ValleyBundle()
	for _, assetID := range []string{"", "does-not-exist", "resident-start-a"} {
		scene := AnimatedSceneWithSelection(1, SeasonSpring, CategoryNodes, assetID, "", b)
		if len(scene.States) != 1 || scene.States[0].AssetID != "resource-tree-broadleaf" {
			t.Fatalf("node fallback for %q = %+v", assetID, scene.States)
		}
	}
	// A stockpile ID selects that stockpile even though the resources group is
	// the category default; empty/unknown IDs always use the resource default.
	if scene := AnimatedSceneWithSelection(1, SeasonSpring, CategoryNodes, "stock-barrel", "", b); len(scene.States) != 1 || scene.States[0].AssetID != "stock-barrel" {
		t.Fatalf("explicit stockpile selection = %+v", scene.States)
	}
	first := AnimatedSceneWithSelection(1, SeasonSpring, CategoryNodes, "resource-game-deer", "", b)
	sameSeason := AnimatedSceneWithSelection(999, SeasonSpring, CategoryNodes, "resource-game-deer", "", b)
	if !reflect.DeepEqual(first.States, sameSeason.States) {
		t.Fatalf("seed changed the selected node/actor description")
	}
	// A season switch must keep the selected asset and embedded actor while
	// refreshing the Natural-surface tints from the seasonal preview palette.
	summer := AnimatedSceneWithSelection(999, SeasonSummer, CategoryNodes, "resource-game-deer", "", b)
	fs, ss := first.States[0], summer.States[0]
	if fs.AssetID != ss.AssetID || fs.Asset.ID != ss.Asset.ID || fs.Actor == nil || ss.Actor == nil ||
		fs.Actor.AssetID != ss.Actor.AssetID || fs.Actor.Model != ss.Actor.Model {
		t.Fatalf("season changed the selected node/actor: %+v vs %+v", fs, ss)
	}
	if !reflect.DeepEqual(fs.Transform, ss.Transform) || !reflect.DeepEqual(fs.Asset.Parts, ss.Asset.Parts) {
		t.Fatal("season changed the node stage parts or placement")
	}
	if len(fs.PartTints) == 0 || len(ss.PartTints) == 0 {
		t.Fatal("node natural-surface part tints missing")
	}
	// Empty/unknown clip in the embedded actor still resolves to idle through
	// the shared actor sampling helpers (checked in render tests).
}
