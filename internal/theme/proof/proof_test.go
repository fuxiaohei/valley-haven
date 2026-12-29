package proof

import "testing"

func TestProofBundleInheritsSampleAssetsAndValidates(t *testing.T) {
	b := Bundle()
	if err := b.Validate(); err != nil {
		t.Fatalf("proof Bundle Validate: %v", err)
	}
	if b.ID == "" {
		t.Fatalf("proof bundle has empty ID")
	}
	// Proof reuses valley's asset providers rather than duplicating art.
	for _, id := range []string{"bld-main-hall-lv1", "bld-lumber-camp", "bld-stockpile-yard"} {
		asset, ok := b.Buildings.Find(id)
		if !ok {
			t.Fatalf("proof bundle missing building %q", id)
		}
		if len(asset.Stages) == 0 || len(asset.Timeline.Parts) == 0 {
			t.Fatalf("proof building %q has no stages/timeline", id)
		}
	}
	for _, id := range []string{"item-axe-crude", "item-log"} {
		if m, ok := b.Items.Find(id); !ok || m == nil || len(m.Vertices) == 0 {
			t.Fatalf("proof bundle missing/empty item %q", id)
		}
	}
	model, ok := b.Characters.Find("resident-base")
	if !ok || model == nil {
		t.Fatalf("proof bundle missing resident-base")
	}
	if len(model.Clips) < 4 {
		t.Fatalf("proof resident clips = %d, want >= 4", len(model.Clips))
	}
	for _, id := range []string{"animal-cow", "animal-beef", "animal-sheep", "animal-pig", "animal-chicken", "animal-rooster"} {
		animal, ok := b.Characters.Find(id)
		if !ok || animal == nil {
			t.Fatalf("proof bundle missing livestock %q", id)
		}
		if animal.PreviewGroup != "livestock" || len(animal.Clips) != 5 {
			t.Fatalf("proof livestock %q group/clips = %q/%d", id, animal.PreviewGroup, len(animal.Clips))
		}
	}
	// Proof's own overrides still hold after inheriting the asset slots.
	if b.Materials.ID != "proof" {
		t.Fatalf("proof material ID = %q, want proof", b.Materials.ID)
	}
	if b.UI.Accent == 0 {
		t.Fatalf("proof UI accent unexpectedly zero")
	}
}
