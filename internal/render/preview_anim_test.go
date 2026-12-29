package render

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/preview"
	"valleyhaven/internal/theme/kit"
)

func previewTestApprox(a, b, eps float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func previewTestVecApprox(got, want math3d.Vec3, eps float32) bool {
	return previewTestApprox(got.X, want.X, eps) && previewTestApprox(got.Y, want.Y, eps) && previewTestApprox(got.Z, want.Z, eps)
}

func previewTestMatFinite(m math3d.Mat4) bool {
	for _, v := range m {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return false
		}
	}
	return true
}

func previewTestActor(t *testing.T) preview.ActorSpec {
	t.Helper()
	scene := preview.AnimatedSceneWithTheme(11, preview.SeasonSpring, preview.CategorySample, kit.ValleyBundle())
	if len(scene.Actors) != 1 {
		t.Fatalf("sample actors = %d, want 1", len(scene.Actors))
	}
	return scene.Actors[0]
}

func previewTestMainHall(t *testing.T) preview.BuildingSpec {
	t.Helper()
	scene := preview.AnimatedSceneWithTheme(11, preview.SeasonSpring, preview.CategorySample, kit.ValleyBundle())
	for _, b := range scene.Buildings {
		if b.AssetID == "bld-main-hall-lv1" {
			return b
		}
	}
	t.Fatalf("sample scene missing main hall")
	return preview.BuildingSpec{}
}

func testPreviewAnimStateDefaultsAndNormalization(t *testing.T) {
	def := DefaultPreviewAnimState()
	if def.Clip != PreviewClipAuto || def.BuildingMode != PreviewBuildingBuild || def.Paused {
		t.Fatalf("default state = %+v", def)
	}
	got := NormalizePreviewAnimState(PreviewAnimState{})
	if got.Clip != PreviewClipAuto || got.BuildingMode != PreviewBuildingBuild {
		t.Fatalf("normalized empty state = %+v", got)
	}
	// Unknown explicit values are preserved for the fallback rules.
	raw := PreviewAnimState{Clip: "nope", BuildingMode: "weird", Paused: true}
	if got := NormalizePreviewAnimState(raw); got != raw {
		t.Fatalf("normalize changed explicit state: %+v -> %+v", raw, got)
	}
}

func testPreviewAnimTimeAdvanceAndPause(t *testing.T) {
	// First frame starts at t=0 regardless of initial elapsed.
	timeVal, last, init := advancePreviewAnimTime(0, 0, 12.5, false, false)
	if timeVal != 0 || last != 12.5 || !init {
		t.Fatalf("first frame = (%v,%v,%v), want (0,12.5,true)", timeVal, last, init)
	}
	// Subsequent frames advance by elapsed delta.
	timeVal, last, init = advancePreviewAnimTime(timeVal, last, 12.75, false, init)
	if !previewTestApprox(timeVal, 0.25, 1e-6) || last != 12.75 || !init {
		t.Fatalf("second frame = (%v,%v,%v), want (0.25,12.75,true)", timeVal, last, init)
	}
	// Paused holds the sampled time but still tracks last elapsed.
	timeVal, last, init = advancePreviewAnimTime(timeVal, last, 14.0, true, init)
	if !previewTestApprox(timeVal, 0.25, 1e-6) || last != 14.0 {
		t.Fatalf("paused frame = (%v,%v), want (0.25,14.0)", timeVal, last)
	}
	// Resuming only advances by the new small delta, not the paused gap.
	timeVal, last, init = advancePreviewAnimTime(timeVal, last, 14.1, false, init)
	if !previewTestApprox(timeVal, 0.35, 1e-6) || last != 14.1 {
		t.Fatalf("resumed frame = (%v,%v), want (0.35,14.1)", timeVal, last)
	}
	// Backward or non-finite elapsed never moves time backwards.
	timeVal, last, init = advancePreviewAnimTime(timeVal, last, 14.0, false, init)
	if !previewTestApprox(timeVal, 0.35, 1e-6) || last != 14.0 {
		t.Fatalf("backward elapsed = (%v,%v), want (0.35,14.0)", timeVal, last)
	}
	timeVal, last, init = advancePreviewAnimTime(float32(math.NaN()), 14.0, 14.5, false, init)
	if !previewTestApprox(timeVal, 0.5, 1e-6) || last != 14.5 {
		t.Fatalf("NaN animTime recovery = (%v,%v), want (0.5,14.5)", timeVal, last)
	}
	// NaN elapsed falls back to last (dt=0).
	timeVal, last, init = advancePreviewAnimTime(timeVal, last, float32(math.NaN()), false, init)
	if !previewTestApprox(timeVal, 0.5, 1e-6) || last != 14.5 {
		t.Fatalf("NaN elapsed = (%v,%v), want (0.5,14.5)", timeVal, last)
	}
}

func testAnimationTransformMat4(t *testing.T) {
	if got := animationTransformMat4(animation.Transform{}); !got.ApproxEqual(math3d.Mat4Identity(), 1e-6) {
		t.Fatalf("zero transform = %v, want identity", got)
	}
	tr := animation.Transform{
		Pos:   animation.V(1, 2, 3),
		Rot:   animation.V(0, 0, float32(math.Pi/2)),
		Scale: animation.V(2, 2, 2),
	}
	m := animationTransformMat4(tr)
	// Scale (1,0,0) -> (2,0,0), rotate +90° around Z -> (0,2,0), translate -> (1,4,3).
	if got := m.TransformPoint(math3d.Vec3{X: 1}); !previewTestVecApprox(got, math3d.Vec3{X: 1, Y: 4, Z: 3}, 1e-4) {
		t.Fatalf("TRS point = %+v, want (1,4,3)", got)
	}
	// Rx(+90°) maps +Y to +Z, matching the character Euler convention.
	rx := animationTransformMat4(animation.Transform{Rot: animation.V(float32(math.Pi/2), 0, 0)})
	if got := rx.TransformPoint(math3d.Vec3{Y: 1}); !previewTestVecApprox(got, math3d.Vec3{Z: 1}, 1e-4) {
		t.Fatalf("Rx point = %+v, want +Z", got)
	}
	// Non-finite transform falls back to identity.
	bad := animation.Transform{Pos: animation.V(float32(math.NaN()), 0, 0)}
	if got := animationTransformMat4(bad); !got.ApproxEqual(math3d.Mat4Identity(), 0) {
		t.Fatalf("non-finite transform did not fall back to identity: %v", got)
	}
}

func testPreviewActorClipResolution(t *testing.T) {
	actor := previewTestActor(t)
	state := DefaultPreviewAnimState()
	if state.Clip != PreviewClipAuto {
		t.Fatalf("default clip state = %q", state.Clip)
	}
	// Durations: idle 2.4, walk 0.9, carry-walk 1.0, chop 1.2; total 5.5.
	// Probe a little inside each clip rather than exactly on the float32
	// duration sum boundaries.
	cases := []struct {
		time float32
		clip animation.ClipID
		secs float32
	}{
		{0, character.ClipIdle, 0},
		{1.2, character.ClipIdle, 1.2},
		{2.41, character.ClipWalk, 0.01},
		{2.85, character.ClipWalk, 0.45},
		{3.31, character.ClipCarryWalk, 0.01},
		{3.55, character.ClipCarryWalk, 0.25},
		{4.31, character.ClipChop, 0.01},
		{4.65, character.ClipChop, 0.35},
		{5.49, character.ClipChop, 1.19},
		{5.51, character.ClipIdle, 0.01},
		{6.9, character.ClipIdle, 1.4},
		{-0.5, character.ClipChop, 0.7},
	}
	for _, tc := range cases {
		clip, secs := previewActorClipAt(actor, tc.time, state)
		if clip != tc.clip || !previewTestApprox(secs, tc.secs, 2e-3) {
			t.Fatalf("auto time %v -> (%q,%v), want (%q,%v)", tc.time, clip, secs, tc.clip, tc.secs)
		}
	}
	// Non-finite auto times resolve deterministically to the start of idle.
	for _, tm := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		clip, secs := previewActorClipAt(actor, tm, state)
		if clip != character.ClipIdle || !previewTestApprox(secs, 0, 1e-6) {
			t.Fatalf("non-finite auto time %v -> (%q,%v), want (idle,0)", tm, clip, secs)
		}
	}

	// Explicit known clip passes animTime through (Pose wraps loops itself).
	clip, secs := previewActorClipAt(actor, 2.0, PreviewAnimState{Clip: "chop"})
	if clip != character.ClipChop || secs != 2.0 {
		t.Fatalf("explicit chop -> (%q,%v), want (chop,2)", clip, secs)
	}
	clip, secs = previewActorClipAt(actor, 1.25, PreviewAnimState{Clip: string(character.ClipWalk)})
	if clip != character.ClipWalk || secs != 1.25 {
		t.Fatalf("explicit walk -> (%q,%v), want (walk,1.25)", clip, secs)
	}
	// Unknown clip falls back to idle (not auto).
	clip, secs = previewActorClipAt(actor, 3.7, PreviewAnimState{Clip: "does-not-exist"})
	if clip != character.ClipIdle || secs != 3.7 {
		t.Fatalf("unknown clip -> (%q,%v), want (idle,3.7)", clip, secs)
	}
	// Empty clip normalizes to auto.
	clip, secs = previewActorClipAt(actor, 0.5, PreviewAnimState{})
	if clip != character.ClipIdle || !previewTestApprox(secs, 0.5, 1e-6) {
		t.Fatalf("empty clip -> (%q,%v), want auto idle at 0.5", clip, secs)
	}
	// Missing model is safe.
	if clip, secs := previewActorClipAt(preview.ActorSpec{}, 1, state); clip != "" || secs != 0 {
		t.Fatalf("nil model clip = (%q,%v)", clip, secs)
	}
}

func testPreviewActorMatricesFiniteDeterministicAndAnimated(t *testing.T) {
	actor := previewTestActor(t)
	actor.Transform = math3d.Mat4Identity()
	state := PreviewAnimState{Clip: string(character.ClipIdle), BuildingMode: PreviewBuildingBuild}
	mats := previewActorMatrices(actor, 0, state)
	if len(mats) != len(actor.Model.Parts) {
		t.Fatalf("matrices count = %d, want %d", len(mats), len(actor.Model.Parts))
	}
	for id, m := range mats {
		if !previewTestMatFinite(m) {
			t.Fatalf("part %q matrix non-finite: %v", id, m)
		}
	}
	// Idle t=0 rest hierarchy: pelvis ~ (0,0.72,0), head ~ (0,1.30,0).
	pelvis := mats[character.PartPelvis].TransformPoint(math3d.Vec3{})
	if !previewTestVecApprox(pelvis, math3d.Vec3{Y: 0.72}, 1e-4) {
		t.Fatalf("pelvis origin = %+v, want y=0.72", pelvis)
	}
	head := mats[character.PartHead].TransformPoint(math3d.Vec3{})
	if !previewTestVecApprox(head, math3d.Vec3{Y: 1.30}, 1e-4) {
		t.Fatalf("head origin = %+v, want y=1.30", head)
	}
	// Deterministic repeat.
	mats2 := previewActorMatrices(actor, 0, state)
	for id, m := range mats {
		if m != mats2[id] {
			t.Fatalf("part %q matrix not deterministic", id)
		}
	}
	// Idle breath at 1.2s changes the pose.
	mats12 := previewActorMatrices(actor, 1.2, state)
	if mats12[character.PartPelvis] == mats[character.PartPelvis] {
		t.Fatalf("idle pose did not change between t=0 and t=1.2")
	}
	// Explicit walk vs carry-walk vs chop produce distinct limb matrices.
	walk := previewActorMatrices(actor, 0.225, PreviewAnimState{Clip: string(character.ClipWalk)})
	carry := previewActorMatrices(actor, 0.225, PreviewAnimState{Clip: string(character.ClipCarryWalk)})
	chop := previewActorMatrices(actor, 0.35, PreviewAnimState{Clip: string(character.ClipChop)})
	if walk[character.PartThighL] == carry[character.PartThighL] || walk[character.PartThighL] == chop[character.PartThighL] {
		t.Fatalf("walk thigh matrix matches carry/chop")
	}
	if carry[character.PartUpperArmR] == chop[character.PartUpperArmR] {
		t.Fatalf("carry and chop upperarm_r matrices match")
	}
	// Actor placement is applied on top of the pose.
	placed := actor
	placed.Transform = math3d.Translate(math3d.Vec3{X: 10, Y: 2, Z: -5})
	placedMats := previewActorMatrices(placed, 0, state)
	got := placedMats[character.PartPelvis].TransformPoint(math3d.Vec3{})
	want := pelvis.Add(math3d.Vec3{X: 10, Y: 2, Z: -5})
	if !previewTestVecApprox(got, want, 1e-4) {
		t.Fatalf("placed pelvis = %+v, want %+v", got, want)
	}
}

func TestPreviewBuildingProgressAndStageState(t *testing.T) {
	cases := []struct {
		mode string
		time float32
		want float32
	}{
		{PreviewBuildingBuild, 0, 0},
		{PreviewBuildingBuild, 3, 0.5},
		{PreviewBuildingBuild, 6, 0},
		{PreviewBuildingBuild, 7.5, 0.25},
		{PreviewBuildingBuild, -1.5, 0.75},
		{PreviewBuildingBuild, float32(math.NaN()), 0},
		{PreviewBuildingBuild, float32(math.Inf(1)), 0},
		{PreviewBuildingDone, 2.5, 1},
		{"unknown-mode", 2.5, 1},
		{"", 2.5, 1},
	}
	for _, tc := range cases {
		got := previewBuildingProgress(tc.mode, tc.time)
		if !previewTestApprox(got, tc.want, 1e-5) {
			t.Fatalf("progress(%q,%v) = %v, want %v", tc.mode, tc.time, got, tc.want)
		}
	}

	hall := previewTestMainHall(t)
	build := PreviewAnimState{BuildingMode: PreviewBuildingBuild}
	// Build loop samples construction stages at p=0.5 (3s) and p=0 (6s/0s).
	st0 := previewBuildingStageState(hall, 0, build)
	if !previewTestApprox(st0.Progress, 0, 1e-6) {
		t.Fatalf("build t=0 progress = %v", st0.Progress)
	}
	stHalf := previewBuildingStageState(hall, 3, build)
	if !previewTestApprox(stHalf.Progress, 0.5, 1e-5) {
		t.Fatalf("build t=3 progress = %v", stHalf.Progress)
	}
	if len(stHalf.Parts) != len(hall.Asset.Timeline.Parts) {
		t.Fatalf("stage state parts = %d, want %d", len(stHalf.Parts), len(hall.Asset.Timeline.Parts))
	}
	// Deterministic repeat.
	stHalf2 := previewBuildingStageState(hall, 3, build)
	for id, ps := range stHalf.Parts {
		ps2 := stHalf2.Parts[id]
		if ps.Visible != ps2.Visible || ps.Alpha != ps2.Alpha || ps.Transform != ps2.Transform {
			t.Fatalf("stage %q not deterministic", id)
		}
	}
	// Empty mode normalizes to build; unknown mode holds done at p=1.
	if got := previewBuildingStageState(hall, 1.5, PreviewAnimState{}); !previewTestApprox(got.Progress, 0.25, 1e-5) {
		t.Fatalf("empty building mode progress = %v, want 0.25", got.Progress)
	}
	done := previewBuildingStageState(hall, 4.5, PreviewAnimState{BuildingMode: PreviewBuildingDone})
	unknown := previewBuildingStageState(hall, 4.5, PreviewAnimState{BuildingMode: "weird"})
	if !previewTestApprox(done.Progress, 1, 1e-6) || !previewTestApprox(unknown.Progress, 1, 1e-6) {
		t.Fatalf("done/unknown progress = %v/%v, want 1", done.Progress, unknown.Progress)
	}
	if done.Parts["blueprint"].Visible || done.Parts["scaffold"].Visible {
		t.Fatalf("ephemeral main hall parts visible at done")
	}
	if !done.Parts["tool_shed"].Visible || !done.Parts["thatch"].Visible {
		t.Fatalf("persistent main hall parts missing at done: %+v", done.Parts["tool_shed"])
	}
	// Early build stage shows blueprint/foundation, not tool shed.
	early := previewBuildingStageState(hall, 0.6, build)
	if !early.Parts["blueprint"].Visible {
		t.Fatalf("blueprint not visible at early build progress %v", early.Progress)
	}
	if early.Parts["tool_shed"].Visible {
		t.Fatalf("tool shed visible too early at progress %v", early.Progress)
	}
}

func testPreviewAttachmentFollowsHandMount(t *testing.T) {
	actor := previewTestActor(t)
	actor.Transform = math3d.Mat4Identity()
	if len(actor.Attachments) != 1 {
		t.Fatalf("actor attachments = %d, want 1", len(actor.Attachments))
	}
	att := actor.Attachments[0]
	if att.ItemID != "item-axe-crude" || att.Mount != character.MountHandRTool {
		t.Fatalf("attachment = %q on %q, want item-axe-crude on hand_r_tool", att.ItemID, att.Mount)
	}
	state := PreviewAnimState{Clip: string(character.ClipChop)}
	times := []float32{0, 0.35, 0.5, 0.65, 1.2}
	var positions []math3d.Vec3
	for _, tm := range times {
		frame := samplePreviewActor(actor, tm, state)
		mount, ok := frame.Mounts[att.Mount]
		if !ok {
			t.Fatalf("missing hand mount at t=%v", tm)
		}
		attMat := previewAttachmentMatrix(mount, att.Local)
		grip := attMat.TransformPoint(math3d.Vec3{})
		// Check the composed pose, not just the Euler angles of the binding.
		haft := attMat.TransformPoint(math3d.Vec3{Y: 1}).Sub(grip)
		edge := attMat.TransformPoint(math3d.Vec3{X: 1}).Sub(grip)
		tangent := (math3d.Vec3{X: 1}).Cross(haft)
		if !previewTestVecApprox(edge, tangent, 1e-5) {
			t.Fatalf("chop t=%v: cutting direction %+v, want swing tangent %+v", tm, edge, tangent)
		}
		if tm == .65 && (haft.Z < .8 || edge.Y > -.8) {
			t.Fatalf("impact needs a forward haft and downward edge, got haft=%+v edge=%+v", haft, edge)
		}
		mountOrigin := mount.TransformPoint(math3d.Vec3{})
		if !previewTestVecApprox(grip, mountOrigin, 1e-5) {
			t.Fatalf("axe grip %+v not aligned to hand mount %+v at t=%v", grip, mountOrigin, tm)
		}
		if !previewTestMatFinite(attMat) {
			t.Fatalf("attachment matrix non-finite at t=%v: %v", tm, attMat)
		}
		positions = append(positions, grip)
	}
	// The swing raises the axe overhead at 0.35s, moves down at 0.5s and returns at 1.2s.
	if positions[1].Y <= positions[0].Y+0.1 {
		t.Fatalf("attached axe did not rise overhead: t0=%+v t0.35=%+v", positions[0], positions[1])
	}
	if previewTestVecApprox(positions[1], positions[2], 1e-4) {
		t.Fatalf("attached axe did not move from overhead to downswing")
	}
	if !previewTestVecApprox(positions[4], positions[0], 1e-5) {
		t.Fatalf("attached axe loop end %+v != start %+v", positions[4], positions[0])
	}
	// The real attachment keeps the grip origin at the mount while rotating
	// the haft locally; changing the local offset is composed on the mount.
	frame := samplePreviewActor(actor, 0.35, state)
	mount := frame.Mounts[att.Mount]
	realAtt := previewAttachmentMatrix(mount, att.Local)
	if got, want := realAtt.TransformPoint(math3d.Vec3{}), mount.TransformPoint(math3d.Vec3{}); !previewTestVecApprox(got, want, 1e-5) {
		t.Fatalf("rotated axe grip origin = %+v, want mount origin %+v", got, want)
	}
	if previewTestVecApprox(realAtt.TransformPoint(math3d.Vec3{Y: 0.4}), mount.TransformPoint(math3d.Vec3{Y: 0.4}), 1e-3) {
		t.Fatalf("axe local rotation did not rotate the handle relative to the hand mount")
	}
	local := animation.Transform{Pos: animation.V(0, 0.5, 0)}
	offset := previewAttachmentMatrix(mount, local)
	want := mount.TransformPoint(math3d.Vec3{Y: 0.5})
	if got := offset.TransformPoint(math3d.Vec3{}); !previewTestVecApprox(got, want, 1e-4) {
		t.Fatalf("local offset origin = %+v, want %+v", got, want)
	}
}

func TestPreviewPartOpacityAndAlphaShader(t *testing.T) {
	// Instance alpha byte drives previewAlphaPipe; custom.W stays 1 so the
	// general shader ignores vertex-alpha material tags and tree wind.
	tf := math3d.Translate(math3d.Vec3{X: 3, Y: 2, Z: 1})
	for _, tc := range []struct {
		opacity   float32
		wantAlpha uint8
		visible   bool
	}{
		{1.0, 255, true},
		{0.5, 128, true},
		{0.25, 64, true},
		{0.0, 0, false},
		{0.003, 0, false},
		{-1, 0, false},
		{1.5, 255, true},
		{float32(math.NaN()), 0, false},
	} {
		data, ok := appendPreviewPartInstance(nil, tf, tc.opacity, core.Color(0xffffffff), math3d.Vec4{W: 1})
		if ok != tc.visible {
			t.Fatalf("opacity %v visible=%v, want %v", tc.opacity, ok, tc.visible)
		}
		if !ok {
			continue
		}
		if len(data) != propInstanceStride {
			t.Fatalf("opacity %v record length = %d, want %d", tc.opacity, len(data), propInstanceStride)
		}
		if got := data[propInstanceColorOffset+3]; got != tc.wantAlpha {
			t.Fatalf("opacity %v alpha byte = %d, want %d", tc.opacity, got, tc.wantAlpha)
		}
		if got := binary.LittleEndian.Uint32(data[propInstanceCustomOffset+12:]); math.Float32frombits(got) != 1 {
			t.Fatalf("opacity %v custom.W = %v, want 1", tc.opacity, math.Float32frombits(got))
		}
	}
	// The preview alpha shader patch must inject pass-through alpha exactly once.
	var renderer Renderer
	base, err := renderer.materialPropsSource(propModeGeneral)
	if err != nil {
		t.Fatalf("materialPropsSource: %v", err)
	}
	src, err := previewAlphaPropsSource(base)
	if err != nil {
		t.Fatalf("previewAlphaPropsSource: %v", err)
	}
	for _, want := range []string{
		"@location(8) alpha: f32,",
		"out.alpha = in.inst_color.a;",
		"return vec4<f32>(linear_to_srgb(lit), in.alpha);",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("patched preview shader missing %q", want)
		}
	}
	if _, err := previewAlphaPropsSource("not a props shader"); err == nil {
		t.Fatalf("previewAlphaPropsSource accepted source without anchors")
	}
}

func TestPreviewAnimStateAndTransform(t *testing.T) {
	t.Run("PreviewAnimStateDefaultsAndNormalization", testPreviewAnimStateDefaultsAndNormalization)
	t.Run("PreviewAnimTimeAdvanceAndPause", testPreviewAnimTimeAdvanceAndPause)
	t.Run("AnimationTransformMat4", testAnimationTransformMat4)
}

func TestPreviewActorAnimation(t *testing.T) {
	t.Run("PreviewActorClipResolution", testPreviewActorClipResolution)
	t.Run("PreviewActorMatricesFiniteDeterministicAndAnimated", testPreviewActorMatricesFiniteDeterministicAndAnimated)
	t.Run("PreviewAttachmentFollowsHandMount", testPreviewAttachmentFollowsHandMount)
}

func TestItemPreviewAutoLoopsTheResolvedClip(t *testing.T) {
	bundle := kit.ValleyBundle()
	scene := preview.AnimatedSceneWithSelection(3, preview.SeasonSpring, preview.CategoryItems,
		"item-hunting-bow-crude", "", bundle)
	if len(scene.Actors) != 1 {
		t.Fatalf("item scene actors = %d, want 1", len(scene.Actors))
	}
	actor := scene.Actors[0]
	state := PreviewAnimState{Clip: PreviewClipAuto}
	// hunt-bow is a once clip. The items preview's one-clip auto list still
	// restarts it after its duration, so a paused/held end frame is not the
	// permanent display.
	dur := actor.Model.Clips[character.ClipHuntBow].Duration
	clip, local := previewActorClipAt(actor, dur+0.2, state)
	if clip != character.ClipHuntBow {
		t.Fatalf("item auto clip = %q, want hunt-bow", clip)
	}
	if !previewTestApprox(local, 0.2, 1e-4) {
		t.Fatalf("item auto local time = %v, want 0.2 after wrap", local)
	}
	// A back-carried use item shows idle (the attachment remains visible).
	back := preview.AnimatedSceneWithSelection(3, preview.SeasonSpring, preview.CategoryItems,
		"item-berries", preview.ItemMountBack, bundle)
	clip, _ = previewActorClipAt(back.Actors[0], 0.5, state)
	if clip != character.ClipIdle {
		t.Fatalf("back-carried berries auto clip = %q, want idle", clip)
	}
}

func TestLivestockPreviewAutoPlaysAllFiveClips(t *testing.T) {
	bundle := kit.ValleyBundle()
	for _, species := range []string{"animal-cow", "animal-beef", "animal-sheep", "animal-pig", "animal-chicken", "animal-rooster"} {
		scene := preview.AnimatedSceneWithSelection(2, preview.SeasonSpring, preview.CategoryLivestock, species, "", bundle)
		if len(scene.Actors) != 1 {
			t.Fatalf("%s livestock scene actors = %d, want 1", species, len(scene.Actors))
		}
		actor := scene.Actors[0]
		if len(actor.Clips) != 5 {
			t.Fatalf("%s livestock clips = %d, want 5", species, len(actor.Clips))
		}
		state := PreviewAnimState{Clip: PreviewClipAuto}
		elapsed := float32(0)
		for _, want := range actor.Clips {
			clip, _ := previewActorClipAt(actor, elapsed+.02, state)
			if clip != want {
				t.Fatalf("%s auto at %v = %q, want %q", species, elapsed+.02, clip, want)
			}
			c := actor.Model.Clips[want]
			mats := previewActorMatrices(actor, elapsed+c.Duration*.5, state)
			if len(mats) == 0 {
				t.Fatalf("%s %s produced no part matrices", species, want)
			}
			for part, m := range mats {
				if !previewTestMatFinite(m) {
					t.Fatalf("%s %s part %q matrix not finite", species, want, part)
				}
			}
			elapsed += c.Duration
		}
		// The whole sequence wraps back to idle.
		if clip, _ := previewActorClipAt(actor, elapsed+.02, state); clip != actor.Clips[0] {
			t.Fatalf("%s livestock auto did not wrap to %q, got %q", species, actor.Clips[0], clip)
		}
		// Explicit selection plays a clip directly (including startle/rest).
		for _, explicit := range []animation.ClipID{"graze", "peck", "startle", "rest"} {
			if _, ok := actor.Model.Clips[explicit]; !ok {
				continue
			}
			got, _ := previewActorClipAt(actor, .1, PreviewAnimState{Clip: string(explicit)})
			if got != explicit {
				t.Fatalf("%s explicit clip %q resolved to %q", species, explicit, got)
			}
		}
	}
}

func TestPreviewGoodsStayLevelOnMovingPalm(t *testing.T) {
	bundle := kit.ValleyBundle()
	for _, id := range []string{"item-mushroom", "item-meal", "item-wine", "item-egg"} {
		scene := preview.AnimatedSceneWithSelection(3, preview.SeasonSpring, preview.CategoryItems, id, preview.ItemMountHand, bundle)
		actor := scene.Actors[0]
		att := actor.Attachments[0]
		for _, at := range []float32{0, .4, .8, 1.2, 1.6} {
			frame := samplePreviewActor(actor, at, PreviewAnimState{Clip: PreviewClipAuto})
			mount := frame.Mounts[att.Mount]
			hand := actor.Model.Pose(frame.Clip, frame.Time).Mounts[att.Mount]
			want := actor.Transform.Mul(animationTransformMat4(hand)).TransformPoint(math3d.Vec3{})
			if !previewTestVecApprox(mount.TransformPoint(math3d.Vec3{}), want, 1e-5) {
				t.Fatalf("%s lost palm at %.2f", id, at)
			}
			mat := previewAttachmentMatrix(mount, att.Local)
			up := mat.TransformPoint(math3d.Vec3{Y: 1}).Sub(mat.TransformPoint(math3d.Vec3{}))
			if !previewTestVecApprox(up, math3d.Vec3{Y: att.Local.Scale.Y}, 1e-5) {
				t.Fatalf("%s tilted at %.2f: %+v", id, at, up)
			}
		}
	}
}
