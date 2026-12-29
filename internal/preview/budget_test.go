package preview

import (
	"testing"

	"valleyhaven/internal/theme/kit"
)

// previewSceneStats counts the GPU scene a preview category submits: static
// instances (mesh triangles per instance), movable actor/attachment/building/
// state parts and upload slots (one static batch or dynamic part each).
// It mirrors RenderPerfStats.PreviewSlots / PreviewDynamicPeak.
func previewSceneStats(s AnimatedScene) (tris, parts, slots int) {
	for _, b := range s.Static {
		tris += len(b.Mesh.Indices) / 3 * len(b.Transforms)
	}
	slots = len(s.Static)
	for _, a := range s.Actors {
		for _, p := range a.Model.Parts {
			parts++
			tris += len(p.Mesh.Indices) / 3
		}
		for _, att := range a.Attachments {
			parts++
			tris += len(att.Mesh.Indices) / 3
		}
	}
	for _, b := range s.Buildings {
		for _, st := range b.Asset.Stages {
			parts++
			tris += len(st.Mesh.Indices) / 3
		}
	}
	for _, st := range s.States {
		for _, p := range st.Asset.Parts {
			parts++
			tris += len(p.Mesh.Indices) / 3
		}
		if st.Actor != nil {
			for _, p := range st.Actor.Model.Parts {
				parts++
				tris += len(p.Mesh.Indices) / 3
			}
			for _, att := range st.Actor.Attachments {
				parts++
				tris += len(att.Mesh.Indices) / 3
			}
		}
	}
	return tris, parts, slots + parts
}

// TestPreviewSceneBudgets guards the 0.3.1 step-15 recorded preview scene
// maxima (docs/ASSETS.md §4.9 and docs/plans/0.3.1.md step 15). A new asset
// or attachment set that raises the preview cost has to update the recorded
// table deliberately.
func TestPreviewSceneBudgets(t *testing.T) {
	b := kit.ValleyBundle()
	cases := []struct {
		name              string
		category          string
		ids               []string
		count             int
		maxTris, maxParts int
		maxSlots          int
	}{
		{"residents", CategoryResidents, ResidentAssetIDs(b), 20, 3354, 27, 28},
		{"livestock", CategoryLivestock, LivestockAssetIDs(b), 6, 2170, 18, 19},
		{"items", CategoryItems, ItemAssetIDs(b), 53, 2176, 14, 15},
		{"nodes resources", CategoryNodes, NodeAssetIDs(b, NodeGroupResources), 11, 3405, 14, 15},
	}
	for _, tc := range cases {
		if len(tc.ids) != tc.count {
			t.Fatalf("%s: %d assets, want %d", tc.name, len(tc.ids), tc.count)
		}
		for _, id := range tc.ids {
			scene := AnimatedSceneWithSelection(427, 2, tc.category, id, "", b)
			tris, parts, slots := previewSceneStats(scene)
			if tris > tc.maxTris || parts > tc.maxParts || slots > tc.maxSlots {
				t.Fatalf("%s %q: tris=%d parts=%d slots=%d exceed recorded maxima %d/%d/%d",
					tc.name, id, tris, parts, slots, tc.maxTris, tc.maxParts, tc.maxSlots)
			}
		}
	}

	// Stockpiles use the same nodes category but the stockpile group.
	stockIDs := NodeAssetIDs(b, NodeGroupStockpiles)
	if len(stockIDs) != 8 {
		t.Fatalf("stockpiles: %d assets, want 8", len(stockIDs))
	}
	for _, id := range stockIDs {
		scene := AnimatedSceneWithSelection(427, 2, CategoryNodes, id, "", b)
		tris, parts, slots := previewSceneStats(scene)
		if tris > 1840 || parts > 4 || slots > 5 {
			t.Fatalf("stockpile %q: tris=%d parts=%d slots=%d exceed recorded maxima 1840/4/5", id, tris, parts, slots)
		}
	}
}
