package preview

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/theme/proof"
)

func previewApprox(a, b, eps float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func meshBytes(m *mesh.PropMesh) []byte {
	v, i := m.Pack()
	return append(v, i...)
}

func checkSampleStaticBatches(t *testing.T, batches []Batch) {
	t.Helper()
	labels := map[string]bool{}
	for _, b := range batches {
		if b.Label == "" {
			t.Fatalf("static batch has empty label")
		}
		if labels[b.Label] {
			t.Fatalf("duplicate static batch label %q", b.Label)
		}
		labels[b.Label] = true
		if b.Mesh == nil || len(b.Mesh.Vertices) == 0 || len(b.Mesh.Indices) == 0 {
			t.Fatalf("static batch %q is empty", b.Label)
		}
		if len(b.Mesh.Indices)%3 != 0 {
			t.Fatalf("static batch %q index count not triangles", b.Label)
		}
		if len(b.Transforms) != len(b.Colors) || len(b.Transforms) != len(b.Materials) || len(b.Transforms) == 0 {
			t.Fatalf("static batch %q instance arrays = %d/%d/%d", b.Label, len(b.Transforms), len(b.Colors), len(b.Materials))
		}
		for _, idx := range b.Mesh.Indices {
			if int(idx) >= len(b.Mesh.Vertices) {
				t.Fatalf("static batch %q index %d out of range %d", b.Label, idx, len(b.Mesh.Vertices))
			}
		}
		for vi, v := range b.Mesh.Vertices {
			for _, f := range []float32{
				v.Pos.X, v.Pos.Y, v.Pos.Z,
				v.Normal.X, v.Normal.Y, v.Normal.Z,
				v.Color.X, v.Color.Y, v.Color.Z, v.Color.W,
			} {
				if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
					t.Fatalf("static batch %q vertex %d non-finite", b.Label, vi)
				}
			}
			n2 := v.Normal.X*v.Normal.X + v.Normal.Y*v.Normal.Y + v.Normal.Z*v.Normal.Z
			if n2 < 0.1 || n2 > 4 {
				t.Fatalf("static batch %q vertex %d invalid normal length^2 %v", b.Label, vi, n2)
			}
		}
	}
	for _, want := range []string{"ground", "cottage", "tree", "item-log"} {
		if !labels[want] {
			t.Fatalf("sample scene missing static batch %q (have %v)", want, labels)
		}
	}
	if labels["item-axe-crude"] {
		t.Fatalf("crude axe must be attached to the actor hand, not a static ground batch")
	}
}

func checkSampleAnimatedScene(t *testing.T, scene AnimatedScene) {
	t.Helper()
	checkSampleStaticBatches(t, scene.Static)
	if len(scene.Actors) != 1 {
		t.Fatalf("sample actors = %d, want 1", len(scene.Actors))
	}
	actor := scene.Actors[0]
	if actor.Label != "resident" {
		t.Fatalf("actor label = %q, want resident", actor.Label)
	}
	if actor.AssetID != "resident-base" || actor.Model == nil || actor.Model.ID != "resident-base" {
		t.Fatalf("actor asset/model = %q/%v", actor.AssetID, actor.Model)
	}
	if len(actor.Clips) != 4 {
		t.Fatalf("actor clips = %d, want 4: %v", len(actor.Clips), actor.Clips)
	}
	for i, want := range []animation.ClipID{character.ClipIdle, character.ClipWalk, character.ClipCarryWalk, character.ClipChop} {
		if actor.Clips[i] != want {
			t.Fatalf("actor clip[%d] = %q, want %q", i, actor.Clips[i], want)
		}
		if _, ok := actor.Model.Clips[want]; !ok {
			t.Fatalf("actor model missing clip %q", want)
		}
	}
	if actor.DefaultClip != character.ClipIdle {
		t.Fatalf("actor default clip = %q, want idle", actor.DefaultClip)
	}
	if len(actor.Model.Parts) == 0 {
		t.Fatalf("actor model has no parts")
	}
	if err := actor.Model.Validate(); err != nil {
		t.Fatalf("actor model Validate: %v", err)
	}
	if len(actor.Attachments) != 1 {
		t.Fatalf("actor attachments = %d, want 1 (crude axe on hand_r_tool)", len(actor.Attachments))
	}
	att := actor.Attachments[0]
	if att.ItemID != "item-axe-crude" {
		t.Fatalf("actor attachment item = %q, want item-axe-crude", att.ItemID)
	}
	if att.Mount != character.MountHandRTool {
		t.Fatalf("actor attachment mount = %q, want hand_r_tool", att.Mount)
	}
	if att.Mesh == nil || len(att.Mesh.Vertices) == 0 || len(att.Mesh.Indices) == 0 {
		t.Fatalf("actor attachment mesh empty")
	}
	if !att.Local.Pos.IsZero() {
		t.Fatalf("actor attachment local position = %+v, want zero (grip origin at mount)", att.Local.Pos)
	}
	if !previewApprox(att.Local.Rot.X, float32(math.Pi/2), 1e-5) || att.Local.Rot.Y != 0 || !previewApprox(att.Local.Rot.Z, -math.Pi/2, 1e-5) {
		t.Fatalf("actor attachment local rotation = %+v, want (pi/2, 0, -pi/2)", att.Local.Rot)
	}
	if sc := att.Local.EffectiveScale(); sc != (animation.V(1, 1, 1)) {
		t.Fatalf("actor attachment local scale = %+v, want 1", sc)
	}

	if len(scene.Buildings) != 3 {
		t.Fatalf("sample buildings = %d, want 3", len(scene.Buildings))
	}
	wantBuildings := []struct {
		label, id string
		stages    int
	}{
		{"main-hall", "bld-main-hall-lv1", 10},
		{"lumber-camp", "bld-lumber-camp", 4},
		{"stockpile", "bld-stockpile-yard", 4},
	}
	for i, want := range wantBuildings {
		bs := scene.Buildings[i]
		if bs.Label != want.label || bs.AssetID != want.id || bs.Asset.ID != want.id {
			t.Fatalf("building[%d] = %q/%q/%q, want %q/%q", i, bs.Label, bs.AssetID, bs.Asset.ID, want.label, want.id)
		}
		if len(bs.Asset.Stages) != want.stages {
			t.Fatalf("building %q stages = %d, want %d", want.id, len(bs.Asset.Stages), want.stages)
		}
		if len(bs.Asset.Timeline.Parts) != len(bs.Asset.Stages) {
			t.Fatalf("building %q timeline parts = %d, stages = %d", want.id, len(bs.Asset.Timeline.Parts), len(bs.Asset.Stages))
		}
		if err := bs.Asset.Timeline.Validate(); err != nil {
			t.Fatalf("building %q timeline Validate: %v", want.id, err)
		}
		if bs.Asset.Finished == nil || len(bs.Asset.Finished.Vertices) == 0 || len(bs.Asset.Finished.Indices) == 0 {
			t.Fatalf("building %q finished mesh empty", want.id)
		}
		for si, sm := range bs.Asset.Stages {
			if sm.Part == "" || sm.Stage == "" || sm.Mesh == nil || len(sm.Mesh.Vertices) == 0 || len(sm.Mesh.Indices) == 0 {
				t.Fatalf("building %q stage[%d] invalid: %+v", want.id, si, sm)
			}
		}
		if bs.Transform == identityTransform() && want.id == "bld-main-hall-lv1" {
			t.Fatalf("main hall placement is identity; expected jittered scene placement")
		}
	}
}

func TestSampleSceneHasStaticActorsAndBuildings(t *testing.T) {
	bundle := kit.ValleyBundle()
	scene := AnimatedSceneWithTheme(11, SeasonSpring, CategorySample, bundle)
	checkSampleAnimatedScene(t, scene)
	if len(scene.Static) < 5 {
		t.Fatalf("sample static batches = %d, want ground + grass + cottage + tree + log item", len(scene.Static))
	}
	// SceneWithTheme sample keeps the same static batches as the legacy entry.
	legacy := SceneWithTheme(11, SeasonSpring, CategorySample, bundle)
	if len(legacy) != len(scene.Static) {
		t.Fatalf("SceneWithTheme sample static batches = %d, animated Static = %d", len(legacy), len(scene.Static))
	}
	for i := range legacy {
		if legacy[i].Label != scene.Static[i].Label || !bytes.Equal(meshBytes(legacy[i].Mesh), meshBytes(scene.Static[i].Mesh)) {
			t.Fatalf("legacy sample batch %d differs from AnimatedScene static", i)
		}
	}
}

func TestSampleSceneMatchesThemeAssetData(t *testing.T) {
	bundle := kit.ValleyBundle()
	scene := AnimatedSceneWithTheme(7, SeasonSummer, CategorySample, bundle)
	checkSampleAnimatedScene(t, scene)

	// Actor model matches the theme's resident-base asset (parts/clips/mounts).
	model, ok := bundle.Characters.Find("resident-base")
	if !ok || model == nil {
		t.Fatalf("bundle character missing")
	}
	actor := scene.Actors[0]
	if len(actor.Model.Parts) != len(model.Parts) {
		t.Fatalf("actor parts = %d, theme model parts = %d", len(actor.Model.Parts), len(model.Parts))
	}
	for i := range model.Parts {
		if actor.Model.Parts[i].ID != model.Parts[i].ID || !bytes.Equal(meshBytes(actor.Model.Parts[i].Mesh), meshBytes(model.Parts[i].Mesh)) {
			t.Fatalf("actor part %d differs from theme model", i)
		}
	}
	if !reflect.DeepEqual(actor.Model.Clips, model.Clips) {
		t.Fatalf("actor clips differ from theme model")
	}

	// Building specs carry the exact theme assets (mesh bytes + timeline).
	for _, bs := range scene.Buildings {
		asset, ok := bundle.Buildings.Find(bs.AssetID)
		if !ok {
			t.Fatalf("bundle building %q missing", bs.AssetID)
		}
		if !bytes.Equal(meshBytes(bs.Asset.Finished), meshBytes(asset.Finished)) {
			t.Fatalf("building %q finished mesh differs from theme asset", bs.AssetID)
		}
		if !reflect.DeepEqual(bs.Asset.Timeline, asset.Timeline) {
			t.Fatalf("building %q timeline differs from theme asset", bs.AssetID)
		}
		if len(bs.Asset.Stages) != len(asset.Stages) {
			t.Fatalf("building %q stages differ from theme asset", bs.AssetID)
		}
		for i := range asset.Stages {
			if bs.Asset.Stages[i].Part != asset.Stages[i].Part || bs.Asset.Stages[i].Stage != asset.Stages[i].Stage || bs.Asset.Stages[i].Ephemeral != asset.Stages[i].Ephemeral {
				t.Fatalf("building %q stage[%d] metadata differs", bs.AssetID, i)
			}
			if !bytes.Equal(meshBytes(bs.Asset.Stages[i].Mesh), meshBytes(asset.Stages[i].Mesh)) {
				t.Fatalf("building %q stage[%d] mesh differs", bs.AssetID, i)
			}
		}
	}

	// Static tree/log and the actor's hand-attached axe are the theme's meshes.
	if len(bundle.Natural.Broadleaf) > 0 {
		axeRef, _ := bundle.Items.Find("item-axe-crude")
		att := actor.Attachments[0]
		if !bytes.Equal(meshBytes(att.Mesh), meshBytes(axeRef)) {
			t.Fatalf("actor axe attachment does not match ItemSet mesh")
		}
		for _, b := range scene.Static {
			if b.Label == "tree" && !bytes.Equal(meshBytes(b.Mesh), meshBytes(bundle.Natural.Broadleaf[0])) {
				t.Fatalf("sample tree does not match Natural.Broadleaf[0]")
			}
			if b.Label == "item-log" {
				item, _ := bundle.Items.Find("item-log")
				if !bytes.Equal(meshBytes(b.Mesh), meshBytes(item)) {
					t.Fatalf("sample log does not match ItemSet mesh")
				}
			}
		}
	}
}

func TestSampleSceneSeedChangesLayoutOnly(t *testing.T) {
	bundle := kit.ValleyBundle()
	a := AnimatedSceneWithTheme(1, SeasonSpring, CategorySample, bundle)
	b := AnimatedSceneWithTheme(2, SeasonSpring, CategorySample, bundle)
	checkSampleAnimatedScene(t, a)
	checkSampleAnimatedScene(t, b)

	// Asset IDs and animation data do not depend on the layout seed.
	if len(a.Actors) != len(b.Actors) || len(a.Buildings) != len(b.Buildings) {
		t.Fatalf("seed changed actor/building counts")
	}
	if a.Actors[0].AssetID != b.Actors[0].AssetID || a.Actors[0].DefaultClip != b.Actors[0].DefaultClip || !reflect.DeepEqual(a.Actors[0].Clips, b.Actors[0].Clips) {
		t.Fatalf("seed changed actor asset/animation metadata")
	}
	if len(a.Actors[0].Attachments) != 1 || len(b.Actors[0].Attachments) != 1 {
		t.Fatalf("seed changed actor attachment count")
	}
	if a.Actors[0].Attachments[0].ItemID != b.Actors[0].Attachments[0].ItemID ||
		a.Actors[0].Attachments[0].Mount != b.Actors[0].Attachments[0].Mount ||
		!reflect.DeepEqual(a.Actors[0].Attachments[0].Local, b.Actors[0].Attachments[0].Local) ||
		!bytes.Equal(meshBytes(a.Actors[0].Attachments[0].Mesh), meshBytes(b.Actors[0].Attachments[0].Mesh)) {
		t.Fatalf("seed changed actor attachment data")
	}
	if !reflect.DeepEqual(a.Actors[0].Model.Clips, b.Actors[0].Model.Clips) {
		t.Fatalf("seed changed actor clip data")
	}
	for i := range a.Buildings {
		if a.Buildings[i].AssetID != b.Buildings[i].AssetID || !reflect.DeepEqual(a.Buildings[i].Asset.Timeline, b.Buildings[i].Asset.Timeline) {
			t.Fatalf("seed changed building %d asset ID/timeline", i)
		}
		for j := range a.Buildings[i].Asset.Stages {
			if !bytes.Equal(meshBytes(a.Buildings[i].Asset.Stages[j].Mesh), meshBytes(b.Buildings[i].Asset.Stages[j].Mesh)) {
				t.Fatalf("seed changed building %d stage %d mesh", i, j)
			}
		}
	}

	// Layout/placement actually changes with the seed.
	layoutChanged := false
	for i := range a.Buildings {
		if a.Buildings[i].Transform != b.Buildings[i].Transform {
			layoutChanged = true
		}
	}
	if a.Actors[0].Transform == b.Actors[0].Transform {
		t.Fatalf("seed did not move the actor")
	}
	if !layoutChanged {
		t.Fatalf("seed did not move any building placement")
	}
	staticA := map[string]Batch{}
	for _, bat := range a.Static {
		staticA[bat.Label] = bat
	}
	staticB := map[string]Batch{}
	for _, bat := range b.Static {
		staticB[bat.Label] = bat
	}
	// Cottage and tree placements should jitter with seed.
	for _, label := range []string{"cottage", "tree"} {
		ba, oka := staticA[label]
		bb, okb := staticB[label]
		if !oka || !okb || len(ba.Transforms) == 0 || len(bb.Transforms) == 0 {
			t.Fatalf("missing %q batch for layout comparison", label)
		}
		if ba.Transforms[0] == bb.Transforms[0] {
			t.Fatalf("%q placement did not change with seed", label)
		}
	}

	// Same seed is byte-deterministic across every static batch + dynamic data.
	for seed := uint64(1); seed <= 3; seed++ {
		s1 := AnimatedSceneWithTheme(seed, SeasonSpring, CategorySample, bundle)
		s2 := AnimatedSceneWithTheme(seed, SeasonSpring, CategorySample, bundle)
		if len(s1.Static) != len(s2.Static) || len(s1.Actors) != len(s2.Actors) || len(s1.Buildings) != len(s2.Buildings) {
			t.Fatalf("seed %d sample layout not deterministic", seed)
		}
		for i := range s1.Static {
			if s1.Static[i].Label != s2.Static[i].Label || !bytes.Equal(meshBytes(s1.Static[i].Mesh), meshBytes(s2.Static[i].Mesh)) ||
				!reflect.DeepEqual(s1.Static[i].Transforms, s2.Static[i].Transforms) ||
				!reflect.DeepEqual(s1.Static[i].Colors, s2.Static[i].Colors) ||
				!reflect.DeepEqual(s1.Static[i].Materials, s2.Static[i].Materials) {
				t.Fatalf("seed %d static batch %d not deterministic", seed, i)
			}
		}
		for i := range s1.Buildings {
			if s1.Buildings[i].Transform != s2.Buildings[i].Transform {
				t.Fatalf("seed %d building %d placement not deterministic", seed, i)
			}
		}
		if s1.Actors[0].Transform != s2.Actors[0].Transform {
			t.Fatalf("seed %d actor placement not deterministic", seed)
		}
	}
}

func TestSampleSceneUsesThemeAndKeepsLayout(t *testing.T) {
	valley := AnimatedSceneWithTheme(9, SeasonSpring, CategorySample, kit.ValleyBundle())
	proofScene := AnimatedSceneWithTheme(9, SeasonSpring, CategorySample, proof.Bundle())
	checkSampleAnimatedScene(t, valley)
	checkSampleAnimatedScene(t, proofScene)
	if len(valley.Static) != len(proofScene.Static) || len(valley.Buildings) != len(proofScene.Buildings) {
		t.Fatalf("theme changed sample layout counts")
	}
	for i := range valley.Buildings {
		if valley.Buildings[i].Transform != proofScene.Buildings[i].Transform || valley.Buildings[i].AssetID != proofScene.Buildings[i].AssetID {
			t.Fatalf("proof changed building[%d] placement/ID", i)
		}
	}
	if valley.Actors[0].Transform != proofScene.Actors[0].Transform {
		t.Fatalf("proof changed actor placement")
	}
	// Ground batch colors must differ because proof overrides the preview palette.
	var valleyGround, proofGround Batch
	for _, b := range valley.Static {
		if b.Label == "ground" {
			valleyGround = b
		}
	}
	for _, b := range proofScene.Static {
		if b.Label == "ground" {
			proofGround = b
		}
	}
	if bytes.Equal(meshBytes(valleyGround.Mesh), meshBytes(proofGround.Mesh)) {
		t.Fatalf("proof theme produced same sample ground as valley")
	}
}

func TestAnimatedSceneWithThemeMixedAndCottageStayStatic(t *testing.T) {
	bundle := kit.ValleyBundle()
	for _, cat := range []string{CategoryMixed, CategoryCottage} {
		scene := AnimatedSceneWithTheme(4, SeasonSpring, cat, bundle)
		if len(scene.Actors) != 0 || len(scene.Buildings) != 0 {
			t.Fatalf("category %q unexpectedly has dynamic actors/buildings", cat)
		}
		legacy := SceneWithTheme(4, SeasonSpring, cat, bundle)
		if len(scene.Static) != len(legacy) {
			t.Fatalf("category %q Static length %d != SceneWithTheme %d", cat, len(scene.Static), len(legacy))
		}
		for i := range legacy {
			if scene.Static[i].Label != legacy[i].Label || !bytes.Equal(meshBytes(scene.Static[i].Mesh), meshBytes(legacy[i].Mesh)) {
				t.Fatalf("category %q batch %d differs between legacy and animated entry", cat, i)
			}
		}
	}
}

func TestSampleHallDoorstepClear(t *testing.T) {
	bundle := kit.ValleyBundle()
	for _, seed := range []uint64{1, 11, 72, 427} {
		scene := AnimatedSceneWithTheme(seed, SeasonSpring, CategorySample, bundle)
		var hall *BuildingSpec
		for i := range scene.Buildings {
			if scene.Buildings[i].AssetID == "bld-main-hall-lv1" {
				hall = &scene.Buildings[i]
			}
		}
		if hall == nil {
			t.Fatal("missing main hall")
		}
		local, ok := hall.Transform.Inverse()
		if !ok {
			t.Fatal("singular hall transform")
		}
		for _, b := range scene.Static {
			if b.Label != "grass" && b.Label != "wildflowers" {
				continue
			}
			for _, tf := range b.Transforms {
				p := local.TransformPoint(tf.TransformPoint(math3d.Vec3{}))
				if mesh.Abs32(p.X) < 1.1 && p.Z > 2.5 && p.Z < 4.4 {
					t.Fatalf("seed %d: %s in doorway at %+v", seed, b.Label, p)
				}
			}
		}
	}
}
