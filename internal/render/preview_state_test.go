package render

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/preview"
	"valleyhaven/internal/theme/kit"
)

func TestPreviewStateSelectionAndSampling(t *testing.T) {
	b := kit.ValleyBundle()
	scene := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryNodes, "resource-mushroom-patch", "", b)
	if len(scene.States) != 1 {
		t.Fatalf("mushroom scene states = %d, want 1", len(scene.States))
	}
	spec := scene.States[0]
	if got := previewStateProgress(spec, "", 0); got != .42 {
		t.Fatalf("empty state progress = %v, want full anchor .42", got)
	}
	if got := previewStateProgress(spec, "depleted", 0); got != .58 {
		t.Fatalf("depleted progress = %v, want .58", got)
	}
	if got := previewStateProgress(spec, "unknown", 0); got != .42 {
		t.Fatalf("unknown state progress = %v, want full .42", got)
	}
	if got := previewStateProgress(spec, "auto", 0); got != 0 {
		t.Fatalf("mushroom auto start = %v, want 0", got)
	}
	mushroom := spec.Asset
	mushroomIdle, _ := mushroom.Anchor("full")
	base := mushroom.Timeline.Sample(mushroomIdle.Progress, .8)
	withIdle := previewStateStageState(spec, mushroomIdle.Progress, .8)
	if base.Parts[animation.PartID("caps-grow")].Transform == withIdle.Parts[animation.PartID("caps-grow")].Transform {
		t.Fatal("render state sampling did not compose the mushroom idle clip")
	}

	stockScene := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryNodes, "stock-grain-sacks", "", b)
	if len(stockScene.States) != 1 {
		t.Fatalf("stockpile scene states = %d, want 1", len(stockScene.States))
	}
	stock := stockScene.States[0]
	for state, want := range map[string]float32{"empty": 0, "half": .5, "full": 1, "unknown": 1} {
		if got := previewStateProgress(stock, state, 0); got != want {
			t.Fatalf("stockpile %q progress = %v, want %v", state, got, want)
		}
	}
	if got := previewStateProgress(stock, "auto", .9); math.Abs(float64(got-.5)) > .01 {
		t.Fatalf("stockpile auto at half add = %v, want ~.5", got)
	}
	for _, state := range []string{"empty", "half", "full", "auto", "unknown"} {
		for _, at := range []float32{0, .4, 1.7, 30, -2} {
			got := previewStateProgress(stock, state, at)
			if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got < 0 || got > 1 {
				t.Fatalf("stockpile %q at %v progress = %v", state, at, got)
			}
			ss := previewStateStageState(stock, got, at)
			for part, ps := range ss.Parts {
				if !ps.Transform.IsFinite() {
					t.Fatalf("stockpile %q/%v part %q non-finite", state, at, part)
				}
			}
		}
	}

	rabbitScene := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryNodes, "resource-game-rabbit", "", b)
	if len(rabbitScene.States) != 1 || rabbitScene.States[0].Actor == nil {
		t.Fatalf("rabbit scene missing embedded actor")
	}
	rabbit := rabbitScene.States[0]
	if got := preview.StateActorAlpha(rabbit.Asset, previewStateProgress(rabbit, "full", 0)); got != 1 {
		t.Fatalf("rabbit full alpha = %v", got)
	}
	if got := preview.StateActorAlpha(rabbit.Asset, previewStateProgress(rabbit, "depleted", 0)); got != 0 {
		t.Fatalf("rabbit depleted alpha = %v", got)
	}
}

func TestPreviewActorMotionSampling(t *testing.T) {
	b := kit.ValleyBundle()
	scene := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryLivestock, "animal-cow", "", b)
	if len(scene.Actors) != 1 {
		t.Fatalf("cow scene actors = %d, want 1", len(scene.Actors))
	}
	actor := scene.Actors[0]
	walk, ok := actor.Model.Clips[animation.ClipID("walk")]
	if !ok {
		t.Fatal("cow model missing walk clip")
	}
	place := PreviewAnimState{Clip: "walk", Motion: PreviewMotionInPlace}
	move := PreviewAnimState{Clip: "walk", Motion: PreviewMotionMove}
	at := float32(.42)
	inPlace := samplePreviewActor(actor, at, place)
	moving := samplePreviewActor(actor, at, move)
	part := animation.PartID("body")
	if _, ok := inPlace.Parts[part]; !ok {
		t.Fatalf("cow frame missing part %q", part)
	}
	if inPlace.Parts[part].ApproxEqual(moving.Parts[part], 1e-6) {
		t.Fatal("move mode did not move the cow actor")
	}
	pos, yaw, active := preview.PreviewRootMotion(walk, at, preview.MotionMove)
	if !active {
		t.Fatal("walk clip with root speed was not active in move mode")
	}
	expected := math3d.Translate(pos).Mul(math3d.RotateY(yaw)).Mul(inPlace.Parts[part])
	if !moving.Parts[part].ApproxEqual(expected, 1e-5) {
		t.Fatalf("moved cow part matrix does not match root-motion transform")
	}
	if !previewTestMatFinite(moving.Parts[part]) {
		t.Fatal("moved cow part matrix is non-finite")
	}
	// Non-moving clips and the default motion mode ignore root translation.
	for _, state := range []PreviewAnimState{
		{Clip: "idle", Motion: PreviewMotionMove},
		{Clip: "walk"},
		{Clip: "walk", Motion: PreviewMotionInPlace},
	} {
		a := samplePreviewActor(actor, at, state)
		base := samplePreviewActor(actor, at, PreviewAnimState{Clip: state.Clip})
		if !a.Parts[part].ApproxEqual(base.Parts[part], 1e-6) {
			t.Fatalf("state %+v unexpectedly moved the actor", state)
		}
	}
	// A moving state actor (prey) uses the same root-motion sampling path.
	nodeScene := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryNodes, "resource-game-rabbit", "", b)
	if len(nodeScene.States) != 1 || nodeScene.States[0].Actor == nil {
		t.Fatal("rabbit node scene missing actor")
	}
	rabbitActor := *nodeScene.States[0].Actor
	run, ok := rabbitActor.Model.Clips[animation.ClipID("run")]
	if !ok {
		t.Fatal("rabbit actor missing run clip")
	}
	rabbitMove := samplePreviewActor(rabbitActor, at, PreviewAnimState{Clip: "run", Motion: PreviewMotionMove})
	rabbitPlace := samplePreviewActor(rabbitActor, at, PreviewAnimState{Clip: "run", Motion: PreviewMotionInPlace})
	if rabbitMove.Parts[animation.PartID("body")].ApproxEqual(rabbitPlace.Parts[animation.PartID("body")], 1e-6) {
		t.Fatal("rabbit run did not move in move mode")
	}
	if !rabbitMove.Parts[animation.PartID("body")].ApproxEqual(
		math3d.Translate(mustPreviewRootMotion(run, at)).Mul(math3d.RotateY(mustPreviewRootMotionYaw(run, at))).Mul(rabbitPlace.Parts[animation.PartID("body")]), 1e-5) {
		t.Fatal("rabbit moved matrix does not match root-motion transform")
	}
}

func mustPreviewRootMotion(clip animation.Clip, at float32) math3d.Vec3 {
	pos, _, _ := preview.PreviewRootMotion(clip, at, preview.MotionMove)
	return pos
}

func mustPreviewRootMotionYaw(clip animation.Clip, at float32) float32 {
	_, yaw, _ := preview.PreviewRootMotion(clip, at, preview.MotionMove)
	return yaw
}

func TestPreviewStatePauseFreezesProgress(t *testing.T) {
	b := kit.ValleyBundle()
	scene := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryNodes, "stock-log-pile", "", b)
	if len(scene.States) != 1 {
		t.Fatalf("log pile scene states = %d, want 1", len(scene.States))
	}
	spec := scene.States[0]
	animTime, last, initialized := advancePreviewAnimTime(0, 0, 2.0, false, false)
	animTime, last, initialized = advancePreviewAnimTime(animTime, last, 2.9, false, initialized)
	before := previewStateProgress(spec, PreviewStateAuto, animTime)
	paused, _, _ := advancePreviewAnimTime(animTime, last, 8.0, true, initialized)
	if paused != animTime {
		t.Fatalf("paused preview time = %v, want %v", paused, animTime)
	}
	if got := previewStateProgress(spec, PreviewStateAuto, paused); got != before {
		t.Fatalf("paused state progress changed: %v -> %v", before, got)
	}
}

func TestMovingResidentPlantedToe(t *testing.T) {
	a := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryResidents, "", "", kit.ValleyBundle()).Actors[0]
	for _, id := range []string{"walk", "carry-walk"} {
		toe := func(phase float32) math3d.Vec3 {
			f := samplePreviewActor(a, phase*a.Model.Clips[animation.ClipID(id)].Duration, PreviewAnimState{Clip: id, Motion: PreviewMotionMove})
			return f.Parts[character.PartShinL].TransformPoint(math3d.Vec3{Y: -.37, Z: .215})
		}
		mid := toe(.25)
		for _, phase := range []float32{.14, .19, .31, .36} {
			if p := toe(phase); p.Sub(mid).Dot(p.Sub(mid)) > .000001 || math.Abs(float64(p.Y)) > .001 {
				t.Fatalf("%s phase %.2f toe %v, midstance %v", id, phase, p, mid)
			}
		}
	}
}

func TestHoeBladeGroundContact(t *testing.T) {
	for _, id := range []string{"item-hoe-crude", "item-hoe-upgraded"} {
		a := preview.AnimatedSceneWithSelection(1, preview.SeasonSpring, preview.CategoryItems, id, "", kit.ValleyBundle()).Actors[0]
		att := a.Attachments[0]
		if att.ItemID != id {
			t.Fatalf("expected %s got %s", id, att.ItemID)
		}
		for _, sec := range []float32{.62, .8, .95} {
			f := samplePreviewActor(a, sec, PreviewAnimState{Clip: "farm-hoe"})
			tf := previewAttachmentMatrix(f.Mounts[att.Mount], att.Local)
			y := float32(10)
			for _, v := range att.Mesh.Vertices {
				y = min(y, tf.TransformPoint(v.Pos).Y)
			}
			if y < -.045 || y > .003 {
				t.Errorf("%s at %.2f blade height %.4f", id, sec, y)
			}
		}
	}
}
