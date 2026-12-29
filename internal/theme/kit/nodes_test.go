package kit

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

var resourceNodeOrder = []string{
	"resource-tree-broadleaf",
	"resource-berry-bush",
	"resource-mushroom-patch",
	"resource-herb-patch",
	"resource-fishing-spot",
	"resource-ground-branches",
	"resource-rubble-pile",
	"resource-beehive",
}

var preyNodeOrder = []string{
	"resource-game-rabbit",
	"resource-game-deer",
	"resource-game-boar",
}

// allNodeOrder is the ASSETS §4.7 order: 8 resource nodes then 3 prey habitats.
var allNodeOrder = append(append([]string{}, resourceNodeOrder...), preyNodeOrder...)

func nodePartTriangles(a StateAsset, parts ...animation.PartID) int {
	want := make(map[animation.PartID]bool, len(parts))
	for _, p := range parts {
		want[p] = true
	}
	total := 0
	for _, p := range a.Parts {
		if want[p.Part] {
			total += len(p.Mesh.Indices) / 3
		}
	}
	return total
}

func nodeSampleAt(t *testing.T, asset StateAsset, state string) animation.StageState {
	t.Helper()
	anchor, ok := asset.Anchor(state)
	if !ok {
		t.Fatalf("%s: missing %q anchor", asset.ID, state)
	}
	return asset.Timeline.Sample(anchor.Progress, 0)
}

func nodeSampleSignature(t *testing.T, asset StateAsset, state string) string {
	t.Helper()
	sampled := nodeSampleAt(t, asset, state)
	parts := make([]string, 0, len(sampled.Parts))
	for part, ps := range sampled.Parts {
		if ps.Visible {
			parts = append(parts, fmt.Sprintf("%s@%.3f/%.3f", part, ps.Alpha, ps.Transform.EffectiveScale().X))
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func requireNodePartVisible(t *testing.T, asset StateAsset, state string, sampled animation.StageState, part animation.PartID, minAlpha float32) {
	t.Helper()
	ps, ok := sampled.Parts[part]
	if !ok {
		t.Fatalf("%s %s: missing part %q", asset.ID, state, part)
	}
	if !ps.Visible || ps.Alpha < minAlpha {
		t.Fatalf("%s %s: part %q visible=%v alpha=%v, want >= %v", asset.ID, state, part, ps.Visible, ps.Alpha, minAlpha)
	}
}

func TestValleyNodesMatchResourceContract(t *testing.T) {
	b := ValleyBundle()
	if err := b.Validate(); err != nil {
		t.Fatalf("valley bundle with nodes invalid: %v", err)
	}
	if len(b.Nodes.IDs) != len(allNodeOrder) {
		t.Fatalf("node IDs = %v, want %d nodes (8 resources + 3 prey)", b.Nodes.IDs, len(allNodeOrder))
	}
	for i, id := range allNodeOrder {
		if b.Nodes.IDs[i] != id {
			t.Fatalf("node[%d] = %q, want %q", i, b.Nodes.IDs[i], id)
		}
	}
	idleDuration := map[string]float32{
		"resource-mushroom-patch": 1.6,
		"resource-herb-patch":     1.8,
		"resource-fishing-spot":   2.4,
		"resource-beehive":        2.0,
	}
	wantDurations := map[string][3]float32{
		"resource-tree-broadleaf":  {4.0, .4, 8.0},
		"resource-berry-bush":      {2.0, .3, 4.0},
		"resource-mushroom-patch":  {1.6, .3, 3.0},
		"resource-herb-patch":      {1.8, .3, 3.2},
		"resource-fishing-spot":    {1.2, .3, 2.4},
		"resource-ground-branches": {.8, .2, 1.6},
		"resource-rubble-pile":     {1.0, .3, 2.0},
		"resource-beehive":         {2.0, .3, 4.0},
	}
	wantAnchors := []StateAnchor{
		{State: "grow", Progress: nodeAnchorGrow},
		{State: "full", Progress: nodeAnchorFull},
		{State: "depleted", Progress: nodeAnchorDepleted},
		{State: "regrow", Progress: nodeAnchorRegrow},
	}
	for _, id := range resourceNodeOrder {
		a, ok := b.Nodes.Find(id)
		if !ok {
			t.Fatalf("missing node %q", id)
		}
		if a.NameKey != "preview.asset."+id {
			t.Fatalf("%s name key = %q", id, a.NameKey)
		}
		if a.PreviewGroup != "resources" {
			t.Fatalf("%s preview group = %q, want resources", id, a.PreviewGroup)
		}
		if len(a.Mounts) != 0 || len(a.Contents) != 0 {
			t.Fatalf("%s has unexpected mounts/contents", id)
		}
		if len(a.Anchors) != len(wantAnchors) {
			t.Fatalf("%s anchors = %+v, want %d", id, a.Anchors, len(wantAnchors))
		}
		for _, want := range wantAnchors {
			got, ok := a.Anchor(want.State)
			if !ok || got != want {
				t.Fatalf("%s anchor %q = %+v, want %+v", id, want.State, got, want)
			}
		}
		for i, state := range []string{"grow", "depleted", "regrow"} {
			got, ok := a.Duration(state)
			if !ok || got != wantDurations[id][i] {
				t.Fatalf("%s duration %q = %v (ok=%v), want %v", id, state, got, ok, wantDurations[id][i])
			}
		}
		if _, ok := a.Duration("unknown"); ok {
			t.Fatalf("%s reported an unknown state duration", id)
		}
		if want, ok := idleDuration[id]; ok {
			if a.Idle == nil {
				t.Fatalf("%s missing idle clip", id)
			}
			if a.Idle.ID != "idle" || !a.Idle.Loop || a.Idle.Duration != want {
				t.Fatalf("%s idle = %q loop=%v duration=%v, want idle/%v", id, a.Idle.ID, a.Idle.Loop, a.Idle.Duration, want)
			}
			if err := a.Idle.Validate(); err != nil {
				t.Fatalf("%s idle clip invalid: %v", id, err)
			}
		} else if a.Idle != nil {
			t.Fatalf("%s has an idle clip; wind-driven/static nodes must stay clip-free", id)
		}
	}
}

func TestValleyNodeAnchorsSampleDistinctStates(t *testing.T) {
	b := ValleyBundle()
	harvest := map[string]animation.PartID{
		"resource-tree-broadleaf":  nodePartAdult,
		"resource-berry-bush":      nodePartBerriesGrow,
		"resource-mushroom-patch":  nodePartCapsGrow,
		"resource-herb-patch":      nodePartHerbsGrow,
		"resource-fishing-spot":    nodePartBobberGrow,
		"resource-ground-branches": nodePartBranchesGrow,
		"resource-rubble-pile":     nodePartRockGrow,
		"resource-beehive":         nodePartBeesGrow,
	}
	grow := map[string]animation.PartID{
		"resource-tree-broadleaf":  nodePartYoung,
		"resource-berry-bush":      nodePartBerriesGrow,
		"resource-mushroom-patch":  nodePartCapsGrow,
		"resource-herb-patch":      nodePartHerbsGrow,
		"resource-fishing-spot":    nodePartBobberGrow,
		"resource-ground-branches": nodePartBranchesGrow,
		"resource-rubble-pile":     nodePartGravelGrow,
		"resource-beehive":         nodePartBeesGrow,
	}
	regrow := map[string]animation.PartID{
		"resource-tree-broadleaf":  nodePartAdultRegrow,
		"resource-berry-bush":      nodePartBerriesRegrow,
		"resource-mushroom-patch":  nodePartCapsRegrow,
		"resource-herb-patch":      nodePartHerbsRegrow,
		"resource-fishing-spot":    nodePartBobberRegrow,
		"resource-ground-branches": nodePartBranchesRegrow,
		"resource-rubble-pile":     nodePartGravelRegrow,
		"resource-beehive":         nodePartBeesRegrow,
	}
	depletedParts := map[string][]animation.PartID{
		"resource-tree-broadleaf":  {nodePartStump, nodePartStumpGround},
		"resource-berry-bush":      {nodePartBush},
		"resource-mushroom-patch":  {nodePartGrass},
		"resource-herb-patch":      {},
		"resource-fishing-spot":    {nodePartBank},
		"resource-ground-branches": {},
		"resource-rubble-pile":     {nodePartResidue},
		"resource-beehive":         {nodePartHive},
	}
	for _, id := range resourceNodeOrder {
		a, _ := b.Nodes.Find(id)
		signatures := map[string]string{}
		seen := map[string]string{}
		for _, state := range []string{"grow", "full", "depleted", "regrow"} {
			sig := nodeSampleSignature(t, a, state)
			if sig == "" && state != "depleted" {
				t.Fatalf("%s state %q has no visible parts", id, state)
			}
			if again := nodeSampleSignature(t, a, state); again != sig {
				t.Fatalf("%s state %q is not deterministic: %q vs %q", id, state, sig, again)
			}
			if other, dup := seen[sig]; dup {
				t.Fatalf("%s states %q and %q sample identically (%s)", id, state, other, sig)
			}
			seen[sig] = state
			signatures[state] = sig
		}
		full := nodeSampleAt(t, a, "full")
		requireNodePartVisible(t, a, "full", full, harvest[id], .99)

		depleted := nodeSampleAt(t, a, "depleted")
		if ps, ok := depleted.Parts[harvest[id]]; ok && ps.Visible {
			t.Fatalf("%s depleted still shows harvest part %q", id, harvest[id])
		}
		for _, part := range depletedParts[id] {
			requireNodePartVisible(t, a, "depleted", depleted, part, .99)
		}

		growSample := nodeSampleAt(t, a, "grow")
		requireNodePartVisible(t, a, "grow", growSample, grow[id], .01)
		regrowSample := nodeSampleAt(t, a, "regrow")
		requireNodePartVisible(t, a, "regrow", regrowSample, regrow[id], .01)
	}
}

func TestValleyNodesReuseNaturalAssets(t *testing.T) {
	b := ValleyBundle()
	findPart := func(nodeID string, part animation.PartID) *mesh.PropMesh {
		t.Helper()
		a, ok := b.Nodes.Find(nodeID)
		if !ok {
			t.Fatalf("missing node %q", nodeID)
		}
		for _, p := range a.Parts {
			if p.Part == part {
				return p.Mesh
			}
		}
		t.Fatalf("%s missing part %q", nodeID, part)
		return nil
	}
	for _, tc := range []struct {
		node string
		part animation.PartID
		want *mesh.PropMesh
	}{
		{"resource-tree-broadleaf", nodePartSapling, b.Natural.BroadleafFar[3]},
		{"resource-tree-broadleaf", nodePartYoung, b.Natural.BroadleafFar[3]},
		{"resource-tree-broadleaf", nodePartYoungRegrow, b.Natural.BroadleafFar[3]},
		{"resource-tree-broadleaf", nodePartAdult, b.Natural.Broadleaf[3]},
		{"resource-tree-broadleaf", nodePartAdultRegrow, b.Natural.Broadleaf[3]},
		{"resource-berry-bush", nodePartBush, b.Natural.Bush[0]},
		{"resource-mushroom-patch", nodePartGrass, b.Natural.Grass},
		{"resource-rubble-pile", nodePartRockGrow, b.Natural.Rock[0]},
		{"resource-rubble-pile", nodePartRockRegrow, b.Natural.Rock[0]},
	} {
		if got := findPart(tc.node, tc.part); got != tc.want {
			t.Fatalf("%s part %q did not reuse the Natural mesh (clone or replacement)", tc.node, tc.part)
		}
	}
	// The 0.3.0 Natural surface keeps its variant counts; nodes add only the
	// new state pieces and never resize or duplicate the shared mesh lists.
	if len(b.Natural.Broadleaf) != 6 || len(b.Natural.BroadleafFar) != 6 ||
		len(b.Natural.Bush) != 2 || len(b.Natural.Rock) != 4 {
		t.Fatalf("natural variant counts changed: broadleaf=%d far=%d bush=%d rock=%d",
			len(b.Natural.Broadleaf), len(b.Natural.BroadleafFar), len(b.Natural.Bush), len(b.Natural.Rock))
	}
}

func TestValleyNodeBudgets(t *testing.T) {
	b := ValleyBundle()
	node := func(id string) StateAsset {
		a, ok := b.Nodes.Find(id)
		if !ok {
			t.Fatalf("missing node %q", id)
		}
		return a
	}
	cases := []struct {
		id     string
		parts  []animation.PartID
		budget int
		why    string
	}{
		{"resource-tree-broadleaf", []animation.PartID{nodePartStump, nodePartStumpGround}, 120, "new stump + ground pieces"},
		{"resource-berry-bush", []animation.PartID{nodePartBush, nodePartBerriesGrow}, 650, "reused Natural.Bush (468) + berries (180)"},
		{"resource-mushroom-patch", []animation.PartID{nodePartGrass, nodePartCapsGrow}, 200, "grass (39) + caps (148)"},
		{"resource-herb-patch", []animation.PartID{nodePartHerbsGrow}, 200, "new herb clusters"},
		{"resource-fishing-spot", []animation.PartID{nodePartBank, nodePartLineGrow, nodePartBobberGrow}, 140, "bank + line + bobber"},
		{"resource-ground-branches", []animation.PartID{nodePartBranchesGrow}, 90, "fallen branches"},
		{"resource-rubble-pile", []animation.PartID{nodePartRockGrow, nodePartGravelGrow}, 260, "reused rock (80) + gravel (56)"},
		{"resource-beehive", []animation.PartID{nodePartHive, nodePartBeesGrow}, 240, "hive body (176) + bees (40)"},
	}
	for _, tc := range cases {
		got := nodePartTriangles(node(tc.id), tc.parts...)
		if got > tc.budget {
			t.Fatalf("%s %s = %d triangles, budget %d", tc.id, tc.why, got, tc.budget)
		}
	}
}

func TestValleyNodeIdleLoopsSeam(t *testing.T) {
	b := ValleyBundle()
	checked := 0
	for _, id := range resourceNodeOrder {
		a, _ := b.Nodes.Find(id)
		if a.Idle == nil {
			continue
		}
		checked++
		if err := a.Idle.Validate(); err != nil {
			t.Fatalf("%s idle invalid: %v", id, err)
		}
		start := a.Idle.Sample(0)
		end := a.Idle.Sample(a.Idle.Duration)
		quarter := a.Idle.Sample(a.Idle.Duration * .25)
		moved := false
		for _, tr := range a.Idle.Tracks {
			s, e, q := start.For(tr.Part), end.For(tr.Part), quarter.For(tr.Part)
			for _, pair := range [][2]animation.Transform{{s, e}} {
				if !nodeTransformNear(pair[0], pair[1]) {
					t.Fatalf("%s idle seam %q: %+v vs %+v", id, tr.Part, pair[0], pair[1])
				}
			}
			if !nodeTransformNear(s, q) {
				moved = true
			}
		}
		if !moved {
			t.Fatalf("%s idle never moves", id)
		}
	}
	if checked != 4 {
		t.Fatalf("idle clips = %d, want 4 (mushroom, herb, fishing, beehive)", checked)
	}
}

func nodeTransformNear(a, b animation.Transform) bool {
	near := func(x, y float32) bool { return math.Abs(float64(x-y)) < 1e-4 }
	return near(a.Pos.X, b.Pos.X) && near(a.Pos.Y, b.Pos.Y) && near(a.Pos.Z, b.Pos.Z) &&
		near(a.Rot.X, b.Rot.X) && near(a.Rot.Y, b.Rot.Y) && near(a.Rot.Z, b.Rot.Z) &&
		near(a.EffectiveScale().X, b.EffectiveScale().X) &&
		near(a.EffectiveScale().Y, b.EffectiveScale().Y) &&
		near(a.EffectiveScale().Z, b.EffectiveScale().Z)
}

func TestStateAnchorFallback(t *testing.T) {
	a, ok := ValleyBundle().Nodes.Find("resource-tree-broadleaf")
	if !ok {
		t.Fatal("missing tree node")
	}
	full, _ := a.Anchor("full")
	for _, state := range []string{"", "unknown-state"} {
		got, ok := a.AnchorForState(state)
		if !ok || got != full {
			t.Fatalf("AnchorForState(%q) = %+v, want full %+v", state, got, full)
		}
	}
	depleted, _ := a.Anchor("depleted")
	if got, ok := a.AnchorForState("depleted"); !ok || got != depleted {
		t.Fatalf("known anchor did not win: %+v", got)
	}
	firstOnly := StateAsset{Anchors: []StateAnchor{{State: "empty", Progress: .25}}}
	if got, ok := firstOnly.AnchorForState("missing"); !ok || got.State != "empty" {
		t.Fatalf("fallback without full anchor = %+v, ok=%v", got, ok)
	}
	if _, ok := (StateAsset{}).AnchorForState("missing"); ok {
		t.Fatal("asset without anchors reported a fallback anchor")
	}
}

func TestValleyPreyNodesEmbedActors(t *testing.T) {
	b := ValleyBundle()
	if err := b.Validate(); err != nil {
		t.Fatalf("valley bundle with prey nodes invalid: %v", err)
	}
	wants := []struct {
		id                           string
		idle, startle, run, runSpeed float32
		budget                       int
	}{
		{"resource-game-rabbit", 2.2, .6, .6, 3.20, 280},
		{"resource-game-deer", 2.4, .7, .65, 2.80, 750},
		{"resource-game-boar", 2.3, .6, .6, 2.40, 650},
	}
	wantAnchors := []StateAnchor{
		{State: "full", Progress: nodeAnchorFull},
		{State: "depleted", Progress: nodeAnchorDepleted},
		{State: "regrow", Progress: nodeAnchorRegrow},
	}
	for _, w := range wants {
		a, ok := b.Nodes.Find(w.id)
		if !ok {
			t.Fatalf("missing prey node %q", w.id)
		}
		if a.Actor == nil || a.Actor.Model == nil {
			t.Fatalf("%s missing embedded actor", w.id)
		}
		model := a.Actor.Model
		if model.ID != w.id || model.NameKey != "preview.asset."+w.id {
			t.Fatalf("%s actor ID/name = %q/%q", w.id, model.ID, model.NameKey)
		}
		if err := model.Validate(); err != nil {
			t.Fatalf("%s actor model invalid: %v", w.id, err)
		}
		if len(a.Actor.Mounts) != 0 {
			t.Fatalf("%s actor mounts = %v, want none", w.id, a.Actor.Mounts)
		}
		if len(a.Actor.ClipOrder) != 3 || a.Actor.ClipOrder[0] != animation.ClipID("idle") ||
			a.Actor.ClipOrder[1] != animation.ClipID("startle") || a.Actor.ClipOrder[2] != animation.ClipID("run") {
			t.Fatalf("%s actor clip order = %v, want idle/startle/run", w.id, a.Actor.ClipOrder)
		}
		if len(a.Anchors) != len(wantAnchors) {
			t.Fatalf("%s anchors = %+v, want full/depleted/regrow", w.id, a.Anchors)
		}
		for _, want := range wantAnchors {
			got, ok := a.Anchor(want.State)
			if !ok || got != want {
				t.Fatalf("%s anchor %q = %+v, want %+v", w.id, want.State, got, want)
			}
		}
		if _, ok := a.Anchor("grow"); ok {
			t.Fatalf("%s prey habitat unexpectedly has a grow anchor", w.id)
		}
		for _, d := range []StateDuration{{State: "depleted", Seconds: .4}, {State: "regrow", Seconds: 1.6}} {
			got, ok := a.Duration(d.State)
			if !ok || got != d.Seconds {
				t.Fatalf("%s duration %q = %v (ok=%v), want %v", w.id, d.State, got, ok, d.Seconds)
			}
		}
		if _, ok := a.Duration("grow"); ok {
			t.Fatalf("%s prey habitat unexpectedly has a grow duration", w.id)
		}
		for cid, dur := range map[animation.ClipID]float32{"idle": w.idle, "startle": w.startle, "run": w.run} {
			c, ok := model.Clips[cid]
			if !ok {
				t.Fatalf("%s actor missing clip %q", w.id, cid)
			}
			if c.Duration != dur || c.Loop != (cid != "startle") || c.RootSpeed != map[animation.ClipID]float32{"idle": 0, "startle": 0, "run": w.runSpeed}[cid] {
				t.Fatalf("%s actor clip %q = %+v", w.id, cid, c)
			}
		}
		tris := 0
		for _, p := range model.Parts {
			tris += len(p.Mesh.Indices) / 3
		}
		if tris > w.budget {
			t.Fatalf("%s actor tris = %d, budget %d", w.id, tris, w.budget)
		}
		if a.Idle != nil {
			t.Fatalf("%s node-level Idle should be nil; the embedded actor owns idle", w.id)
		}
		if len(a.Parts) != 2 {
			t.Fatalf("%s parts = %d, want grass + habitat", w.id, len(a.Parts))
		}
		grass := false
		for _, p := range a.Parts {
			switch p.Part {
			case nodePartGrass:
				if p.Mesh != b.Natural.Grass {
					t.Fatalf("%s grass part does not reuse Natural.Grass", w.id)
				}
				grass = true
			case nodePartHabitat:
				if p.Mesh == nil {
					t.Fatalf("%s habitat mesh is nil", w.id)
				}
			default:
				t.Fatalf("%s unexpected part %q", w.id, p.Part)
			}
		}
		if !grass {
			t.Fatalf("%s missing grass part", w.id)
		}
		// State sampling: habitat parts stay visible while the actor alpha is
		// driven only by progress (full 1, depleted 0, regrow back to 1).
		full, _ := a.Anchor("full")
		depleted, _ := a.Anchor("depleted")
		regrow, _ := a.Anchor("regrow")
		if got := a.Actor.AlphaAt(full.Progress); got != 1 {
			t.Fatalf("%s actor alpha at full = %v, want 1", w.id, got)
		}
		if got := a.Actor.AlphaAt(depleted.Progress); got != 0 {
			t.Fatalf("%s actor alpha at depleted = %v, want 0", w.id, got)
		}
		if got := a.Actor.AlphaAt(regrow.Progress); got < .99 {
			t.Fatalf("%s actor alpha at regrow = %v, want ~1", w.id, got)
		}
		if mid := a.Actor.AlphaAt((full.Progress + depleted.Progress) / 2); mid <= 0 || mid >= 1 {
			t.Fatalf("%s actor fade midpoint alpha = %v, want between 0 and 1", w.id, mid)
		}
		for _, state := range []string{"full", "depleted", "regrow"} {
			sampled := nodeSampleAt(t, a, state)
			requireNodePartVisible(t, a, state, sampled, nodePartGrass, .99)
			requireNodePartVisible(t, a, state, sampled, nodePartHabitat, .99)
		}
		got, ok := a.AnchorForState("unknown-state")
		if !ok || got != full {
			t.Fatalf("%s unknown state fallback = %+v, want full", w.id, got)
		}
		if a.Actor.AlphaAt(got.Progress) != 1 {
			t.Fatalf("%s unknown state does not resolve to a visible actor", w.id)
		}
	}
}
