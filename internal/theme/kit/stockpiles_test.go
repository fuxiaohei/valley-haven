package kit

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"valleyhaven/internal/animation"
)

var stockpileOrder = []string{
	"stock-log-pile",
	"stock-plank-pile",
	"stock-stone-pile",
	"stock-grain-sacks",
	"stock-fodder-pile",
	"stock-wool-cloth",
	"stock-tool-rack",
	"stock-barrel",
}

func stockpileTimelinePart(a StateAsset, part animation.PartID) (animation.StagePart, bool) {
	for _, tp := range a.Timeline.Parts {
		if tp.Part == part {
			return tp, true
		}
	}
	return animation.StagePart{}, false
}

func stockpileLayerTotal(a StateAsset) int {
	n := 0
	for _, p := range a.Parts {
		if p.Part == stockpilePartStructure {
			continue
		}
		n++
	}
	return n
}

func visibleStockpileLayers(a StateAsset, sampled animation.StageState) int {
	n := 0
	for part, st := range sampled.Parts {
		if part == stockpilePartStructure || !st.Visible {
			continue
		}
		n++
	}
	return n
}

func TestValleyStockpilesMatchContract(t *testing.T) {
	b := ValleyBundle()
	if err := b.Validate(); err != nil {
		t.Fatalf("valley bundle with stockpiles invalid: %v", err)
	}
	want := []struct {
		id        string
		layers    int
		tris      int
		budget    int
		structure bool
		contents  []string
	}{
		{"stock-log-pile", 3, 672, 700, false, []string{"item-log"}},
		{"stock-plank-pile", 4, 480, 600, false, []string{"item-plank"}},
		{"stock-stone-pile", 3, 468, 560, false, []string{"item-stone"}},
		{"stock-grain-sacks", 3, 658, 700, false, []string{"item-flour"}},
		{"stock-fodder-pile", 3, 594, 600, false, nil},
		{"stock-wool-cloth", 2, 688, 700, false, []string{"item-wool", "item-cloth"}},
		{"stock-tool-rack", 3, 680, 1000, true, []string{"item-axe-crude", "item-hammer-crude", "item-hoe-crude", "item-shears-crude", "item-tongs-crude"}},
		{"stock-barrel", 2, 408, 480, true, []string{"item-ale", "item-wine"}},
	}
	if len(b.Stockpiles.IDs) != len(want) {
		t.Fatalf("stockpile IDs = %v, want %d stockpiles", b.Stockpiles.IDs, len(want))
	}
	for i, w := range want {
		if b.Stockpiles.IDs[i] != w.id {
			t.Fatalf("stockpile[%d] = %q, want %q", i, b.Stockpiles.IDs[i], w.id)
		}
		a, ok := b.Stockpiles.Find(w.id)
		if !ok {
			t.Fatalf("missing stockpile %q", w.id)
		}
		if a.NameKey != "preview.asset."+w.id {
			t.Fatalf("%s name key = %q", w.id, a.NameKey)
		}
		if a.PreviewGroup != "stockpiles" {
			t.Fatalf("%s preview group = %q, want stockpiles", w.id, a.PreviewGroup)
		}
		if a.Idle != nil || len(a.Mounts) != 0 {
			t.Fatalf("%s must be static_with_state without mounts", w.id)
		}
		wantAnchors := []StateAnchor{
			{State: "empty", Progress: 0},
			{State: "half", Progress: .5},
			{State: "full", Progress: 1},
		}
		if !reflect.DeepEqual(a.Anchors, wantAnchors) {
			t.Fatalf("%s anchors = %+v, want %+v", w.id, a.Anchors, wantAnchors)
		}
		if _, ok := a.Anchor("grow"); ok {
			t.Fatalf("%s unexpectedly has a node grow anchor", w.id)
		}
		wantAdd := float32(w.layers) * stockpileAddPerLayer
		wantRemove := float32(w.layers) * stockpileRemovePerLayer
		if got, ok := a.Duration("add"); !ok || got != wantAdd {
			t.Fatalf("%s add duration = %v (ok=%v), want %v", w.id, got, ok, wantAdd)
		}
		if got, ok := a.Duration("remove"); !ok || got != wantRemove {
			t.Fatalf("%s remove duration = %v (ok=%v), want %v", w.id, got, ok, wantRemove)
		}
		if len(a.Durations) != 2 {
			t.Fatalf("%s durations = %+v, want add/remove only", w.id, a.Durations)
		}
		if !reflect.DeepEqual(a.Contents, w.contents) {
			t.Fatalf("%s contents = %v, want %v", w.id, a.Contents, w.contents)
		}
		for _, ref := range a.Contents {
			if _, ok := b.Items.Asset(ref); !ok {
				t.Fatalf("%s content %q is not in the theme item provider", w.id, ref)
			}
		}
		if err := a.Timeline.Validate(); err != nil {
			t.Fatalf("%s timeline invalid: %v", w.id, err)
		}
		if got := stockpileLayerTotal(a); got != w.layers {
			t.Fatalf("%s layer parts = %d, want %d", w.id, got, w.layers)
		}
		structureSeen := false
		layerIndex := 0
		tris := 0
		for _, p := range a.Parts {
			tris += len(p.Mesh.Indices) / 3
			tp, ok := stockpileTimelinePart(a, p.Part)
			if !ok {
				t.Fatalf("%s part %q has no timeline window", w.id, p.Part)
			}
			if p.Part == stockpilePartStructure {
				structureSeen = true
				if tp.Start != 0 || tp.End != 1 || tp.FadeIn != 0 || tp.FadeOut != 0 {
					t.Fatalf("%s structure must stay visible across the full timeline: %+v", w.id, tp)
				}
				continue
			}
			wantPart := stockpileLayerPart(layerIndex)
			if p.Part != wantPart {
				t.Fatalf("%s part[%d] = %q, want %q (bottom-to-top order)", w.id, layerIndex, p.Part, wantPart)
			}
			if wantStart := float32(layerIndex) / float32(w.layers); tp.Start != wantStart || tp.End != 1 || tp.FadeIn != stockpileLayerFade {
				t.Fatalf("%s layer %d window = %+v, want start %v end 1 fade %v", w.id, layerIndex, tp, wantStart, stockpileLayerFade)
			}
			layerIndex++
		}
		if layerIndex != w.layers {
			t.Fatalf("%s timeline layers = %d, want %d", w.id, layerIndex, w.layers)
		}
		if structureSeen != w.structure {
			t.Fatalf("%s structure presence = %v, want %v", w.id, structureSeen, w.structure)
		}
		if tris != w.tris || tris > w.budget {
			t.Fatalf("%s full state = %d triangles, want %d and <= budget %d", w.id, tris, w.tris, w.budget)
		}
	}
}

func TestValleyStockpileStateSampling(t *testing.T) {
	b := ValleyBundle()
	for _, id := range stockpileOrder {
		a, ok := b.Stockpiles.Find(id)
		if !ok {
			t.Fatalf("missing stockpile %q", id)
		}
		n := stockpileLayerTotal(a)
		structure := false
		for _, p := range a.Parts {
			if p.Part == stockpilePartStructure {
				structure = true
			}
		}
		sample := func(progress float32) animation.StageState {
			return a.Timeline.Sample(progress, 0)
		}
		at := func(progress float32) int {
			return visibleStockpileLayers(a, sample(progress))
		}
		empty, half, full := sample(0), sample(.5), sample(1)
		if got := visibleStockpileLayers(a, empty); got != 0 {
			t.Fatalf("%s empty shows %d content layers, want 0", id, got)
		}
		if want := (n + 1) / 2; visibleStockpileLayers(a, half) != want {
			t.Fatalf("%s half shows %d layers, want %d", id, visibleStockpileLayers(a, half), want)
		}
		if got := visibleStockpileLayers(a, full); got != n {
			t.Fatalf("%s full shows %d layers, want %d", id, got, n)
		}
		for part, st := range full.Parts {
			if part == stockpilePartStructure {
				continue
			}
			if !st.Visible || st.Alpha != 1 {
				t.Fatalf("%s full layer %q = visible:%v alpha:%v", id, part, st.Visible, st.Alpha)
			}
			scale := st.Transform.EffectiveScale()
			if math.Abs(float64(st.Transform.Pos.Y)) > 1e-5 || math.Abs(float64(scale.X-1)) > 1e-5 {
				t.Fatalf("%s full layer %q did not settle: pos=%+v scale=%+v", id, part, st.Transform.Pos, scale)
			}
		}
		for _, part := range []string{"empty", "half", "full"} {
			if !structure {
				continue
			}
			ss := sample(map[string]float32{"empty": 0, "half": .5, "full": 1}[part])
			st, ok := ss.Parts[stockpilePartStructure]
			if !ok || !st.Visible || st.Alpha != 1 {
				t.Fatalf("%s structure missing at %s: %+v", id, part, st)
			}
		}
		// Forward progress (add) only reveals content layers; reverse progress
		// (remove) only removes them, and both end at the empty anchor.
		prev := -1
		for i := 0; i <= 20; i++ {
			got := at(float32(i) / 20)
			if got < prev {
				t.Fatalf("%s add is not monotonic at %.2f: %d -> %d", id, float32(i)/20, prev, got)
			}
			prev = got
		}
		prev = n + 1
		for i := 20; i >= 0; i-- {
			got := at(float32(i) / 20)
			if got > prev {
				t.Fatalf("%s remove is not monotonic at %.2f: %d -> %d", id, float32(i)/20, prev, got)
			}
			prev = got
		}
		if !reflect.DeepEqual(sample(.5), sample(.5)) {
			t.Fatalf("%s half sample is not deterministic", id)
		}
		unknown, ok := a.AnchorForState("unknown-state")
		if !ok || unknown != (StateAnchor{State: "full", Progress: 1}) {
			t.Fatalf("%s unknown state fallback = %+v, ok=%v", id, unknown, ok)
		}
		if got := visibleStockpileLayers(a, sample(unknown.Progress)); got != n {
			t.Fatalf("%s unknown state fallback shows %d layers, want %d", id, got, n)
		}
	}
}

func TestValleyStockpilesLeaveBuildingsIntact(t *testing.T) {
	b := ValleyBundle()
	if len(b.Buildings.IDs) == 0 {
		t.Fatal("valley bundle has no buildings")
	}
	buildingID := b.Buildings.IDs[0]
	before, ok := b.Buildings.Find(buildingID)
	if !ok {
		t.Fatalf("missing building %q", buildingID)
	}
	parts := append([]animation.StagePart(nil), before.Timeline.Parts...)
	for _, id := range b.Stockpiles.IDs {
		if id == buildingID {
			t.Fatalf("stockpile %q collides with a building ID", id)
		}
		a, _ := b.Stockpiles.Find(id)
		_ = a.Timeline.Sample(.5, .25)
		_ = before.Timeline.Sample(.5, .25)
	}
	after, ok := b.Buildings.Find(buildingID)
	if !ok || !reflect.DeepEqual(after.Timeline.Parts, parts) {
		t.Fatalf("stockpile sampling changed building %q stage timeline", buildingID)
	}
	if err := b.Validate(); err != nil {
		t.Fatalf("bundle invalid after sampling stockpiles and buildings: %v", err)
	}
}

func TestBundleValidationLocatesBadStockpiles(t *testing.T) {
	base := ValleyBundle()
	original, ok := base.Stockpiles.Find("stock-log-pile")
	if !ok {
		t.Fatal("valley bundle missing the log stockpile fixture")
	}
	cases := []struct {
		name string
		want string
		mut  func(*StateAsset)
	}{
		{"missing empty anchor", "missing \"empty\" state anchor", func(a *StateAsset) {
			a.Anchors = a.Anchors[1:]
		}},
		{"wrong half progress", "half anchor progress", func(a *StateAsset) {
			for i := range a.Anchors {
				if a.Anchors[i].State == "half" {
					a.Anchors[i].Progress = .4
				}
			}
		}},
		{"missing add duration", "missing \"add\" state duration", func(a *StateAsset) {
			a.Durations = a.Durations[1:]
		}},
		{"missing remove duration", "missing \"remove\" state duration", func(a *StateAsset) {
			a.Durations = a.Durations[:1]
		}},
		{"nil layer mesh", "stage mesh", func(a *StateAsset) {
			a.Parts[len(a.Parts)-1].Mesh = nil
		}},
		{"empty content reference", "content reference", func(a *StateAsset) {
			a.Contents = []string{" "}
		}},
		{"unknown content item", "item-missing", func(a *StateAsset) {
			a.Contents = []string{"item-missing"}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := original
			a.Anchors = append([]StateAnchor(nil), original.Anchors...)
			a.Durations = append([]StateDuration(nil), original.Durations...)
			a.Contents = append([]string(nil), original.Contents...)
			a.Parts = append([]StateStageMesh(nil), original.Parts...)
			a.Timeline.Parts = append([]animation.StagePart(nil), original.Timeline.Parts...)
			tc.mut(&a)
			b := ValleyBundle()
			b.Stockpiles = StateSet{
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
				t.Fatalf("Validate accepted invalid stockpile (%s)", tc.name)
			}
			msg := err.Error()
			for _, want := range []string{"valley", "stockpile", a.ID, tc.want} {
				if !strings.Contains(msg, want) {
					t.Fatalf("error %q does not contain %q", msg, want)
				}
			}
		})
	}
}
