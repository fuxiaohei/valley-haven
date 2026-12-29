package preview

import (
	"math"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/theme/kit"
)

func TestStateProgressExplicitAndFallback(t *testing.T) {
	b := kit.ValleyBundle()
	tree, _ := b.Nodes.Find("resource-tree-broadleaf")
	for state, want := range map[string]float32{
		"grow": .20, "full": .42, "depleted": .58, "regrow": .86,
	} {
		if got := StateProgress(tree, state, 0); got != want {
			t.Fatalf("tree %q progress = %v, want %v", state, got, want)
		}
	}
	for _, state := range []string{"", "unknown-state"} {
		if got := StateProgress(tree, state, 123); got != .42 {
			t.Fatalf("tree %q fallback = %v, want full .42", state, got)
		}
	}
	rabbit, _ := b.Nodes.Find("resource-game-rabbit")
	for state, want := range map[string]float32{"full": .42, "depleted": .58, "regrow": .86} {
		if got := StateProgress(rabbit, state, 0); got != want {
			t.Fatalf("rabbit %q progress = %v, want %v", state, got, want)
		}
	}
	if got := StateProgress(rabbit, "bogus", 0); got != .42 {
		t.Fatalf("rabbit unknown progress = %v, want full .42", got)
	}
	for _, id := range []string{"stock-log-pile", "stock-tool-rack", "stock-barrel"} {
		sp, _ := b.Stockpiles.Find(id)
		for state, want := range map[string]float32{"empty": 0, "half": .5, "full": 1} {
			if got := StateProgress(sp, state, 0); got != want {
				t.Fatalf("%s %q progress = %v, want %v", id, state, got, want)
			}
		}
		if got := StateProgress(sp, "bogus", 0); got != 1 {
			t.Fatalf("%s unknown progress = %v, want full 1", id, got)
		}
		add, _ := sp.Duration("add")
		remove, _ := sp.Duration("remove")
		if got := StateProgress(sp, "add", add*.5); got < .499 || got > .501 {
			t.Fatalf("%s add midpoint = %v, want .5", id, got)
		}
		if got := StateProgress(sp, "remove", remove*.5); got < .499 || got > .501 {
			t.Fatalf("%s remove midpoint = %v, want .5", id, got)
		}
	}
	// Non-finite and negative times remain finite/in range for every state.
	for _, state := range []string{"full", "depleted", "auto", "add", "remove", "bogus"} {
		for _, at := range []float32{0, .25, 1.2, 15.0, -3.5, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
			got := StateProgress(tree, state, at)
			if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got < 0 || got > 1 {
				t.Fatalf("tree %q at %v progress = %v", state, at, got)
			}
		}
	}
}

func TestStateAutoProgress(t *testing.T) {
	b := kit.ValleyBundle()
	sp, _ := b.Stockpiles.Find("stock-log-pile")
	add, _ := sp.Duration("add")
	remove, _ := sp.Duration("remove")
	for _, tc := range []struct {
		at   float32
		want float32
	}{
		{0, 0},
		{add * .5, .5},
		{add * .999, 1},
		{add, 1},
		{add + remove*.5, .5},
		{add + remove*.999, 0},
	} {
		if got := StateProgress(sp, StateAuto, tc.at); !stateApprox(got, tc.want, .01) {
			t.Fatalf("stockpile auto at %v = %v, want ~%v", tc.at, got, tc.want)
		}
	}
	tree, _ := b.Nodes.Find("resource-tree-broadleaf")
	grow, _ := tree.Duration("grow")
	depleted, _ := tree.Duration("depleted")
	regrow, _ := tree.Duration("regrow")
	// Resource tree auto: grow (0→.42) → full hold 1.2 → harvest (.4) →
	// depleted hold .35 → regrow (→1) → full hold 1.2.
	if got := StateProgress(tree, StateAuto, grow*.5); !stateApprox(got, .21, .01) {
		t.Fatalf("tree auto mid-grow = %v, want ~.21", got)
	}
	if got := StateProgress(tree, StateAuto, grow); !stateApprox(got, .42, .01) {
		t.Fatalf("tree auto end-grow = %v, want .42", got)
	}
	tHarvestEnd := grow + previewStateHold + depleted
	if got := StateProgress(tree, StateAuto, tHarvestEnd); !stateApprox(got, .58, .01) {
		t.Fatalf("tree auto end-harvest = %v, want .58", got)
	}
	tRegrowEnd := tHarvestEnd + previewDepletedHold + regrow
	if got := StateProgress(tree, StateAuto, tRegrowEnd+previewStateHold*.5); !stateApprox(got, 1, .01) {
		t.Fatalf("tree auto end-regrow = %v, want 1", got)
	}
	// Prey auto has no grow phase: full hold → harvest → depleted hold → regrow.
	rabbit, _ := b.Nodes.Find("resource-game-rabbit")
	rateDepleted, _ := rabbit.Duration("depleted")
	rateRegrow, _ := rabbit.Duration("regrow")
	if got := StateProgress(rabbit, StateAuto, previewStateHold*.5); !stateApprox(got, .42, .01) {
		t.Fatalf("rabbit auto full hold = %v, want .42", got)
	}
	if got := StateProgress(rabbit, StateAuto, previewStateHold+rateDepleted); !stateApprox(got, .58, .01) {
		t.Fatalf("rabbit auto end-harvest = %v, want .58", got)
	}
	if got := StateProgress(rabbit, StateAuto, previewStateHold+rateDepleted+previewDepletedHold+rateRegrow); !stateApprox(got, 1, .01) {
		t.Fatalf("rabbit auto end-regrow = %v, want 1", got)
	}
}

func stateApprox(a, b, eps float32) bool {
	return math.Abs(float64(a-b)) <= float64(eps)
}

func TestSampleStatePartsIdleOverlay(t *testing.T) {
	b := kit.ValleyBundle()
	mushroom, _ := b.Nodes.Find("resource-mushroom-patch")
	full, _ := mushroom.Anchor("full")
	base := mushroom.Timeline.Sample(full.Progress, .8)
	withIdle := SampleStateParts(mushroom, full.Progress, .8)
	part := animation.PartID("caps-grow")
	if _, ok := base.Parts[part]; !ok {
		t.Fatalf("mushroom sample missing %q", part)
	}
	if reflect.DeepEqual(base.Parts[part].Transform, withIdle.Parts[part].Transform) {
		t.Fatalf("mushroom idle breathing did not move caps at 0.8 s")
	}
	for id, ps := range withIdle.Parts {
		if !ps.Transform.IsFinite() {
			t.Fatalf("mushroom part %q non-finite: %+v", id, ps.Transform)
		}
		if ps.Visible != base.Parts[id].Visible || ps.Alpha != base.Parts[id].Alpha {
			t.Fatalf("idle overlay changed visibility/alpha of %q", id)
		}
	}
	if again := SampleStateParts(mushroom, full.Progress, .8); !reflect.DeepEqual(again, withIdle) {
		t.Fatalf("SampleStateParts is not deterministic")
	}
	tree, _ := b.Nodes.Find("resource-tree-broadleaf")
	tfull, _ := tree.Anchor("full")
	if got := SampleStateParts(tree, tfull.Progress, .8); !reflect.DeepEqual(got, tree.Timeline.Sample(tfull.Progress, .8)) {
		t.Fatalf("tree without idle should sample the raw timeline")
	}
}

func TestStateActorAlpha(t *testing.T) {
	b := kit.ValleyBundle()
	rabbit, _ := b.Nodes.Find("resource-game-rabbit")
	for state, wantRange := range map[string][2]float32{
		"full": {1, 1}, "depleted": {0, 0}, "regrow": {.99, 1},
	} {
		an, _ := rabbit.Anchor(state)
		got := StateActorAlpha(rabbit, an.Progress)
		if got < wantRange[0] || got > wantRange[1] {
			t.Fatalf("rabbit %s actor alpha = %v, want %v..%v", state, got, wantRange[0], wantRange[1])
		}
	}
	full, _ := rabbit.Anchor("full")
	depleted, _ := rabbit.Anchor("depleted")
	if mid := StateActorAlpha(rabbit, (full.Progress+depleted.Progress)/2); mid <= 0 || mid >= 1 {
		t.Fatalf("rabbit fade midpoint alpha = %v", mid)
	}
	tree, _ := b.Nodes.Find("resource-tree-broadleaf")
	if got := StateActorAlpha(tree, .5); got != 0 {
		t.Fatalf("actorless tree alpha = %v, want 0", got)
	}
}

func TestPreviewRootMotionClosedPath(t *testing.T) {
	clip := animation.Clip{ID: "walk", Duration: 1, Loop: true, RootSpeed: 1}
	period := clip.Duration * PreviewRootMotionLaps
	radius := clip.RootSpeed * clip.Duration * PreviewRootMotionLaps / (2 * math.Pi)
	pos0, yaw0, active := PreviewRootMotion(clip, 0, MotionMove)
	if !active || !previewVecNear(pos0, math3d.Vec3{X: radius}, 1e-5) || math.Abs(float64(yaw0)) > 1e-5 {
		t.Fatalf("motion at 0 = pos %+v yaw %v active %v", pos0, yaw0, active)
	}
	posPeriod, yawPeriod, activePeriod := PreviewRootMotion(clip, period, MotionMove)
	if !activePeriod || !previewVecNear(posPeriod, pos0, 1e-4) || math.Abs(float64(previewAngleDiff(yawPeriod, yaw0))) > 1e-4 {
		t.Fatalf("motion did not close after one period: %+v/%v vs %+v/%v", posPeriod, yawPeriod, pos0, yaw0)
	}
	// Crossing the clip loop boundary (Duration) stays continuous because the
	// path phase uses the global elapsed time and completes two laps per cycle.
	a, ay, aa := PreviewRootMotion(clip, clip.Duration-.001, MotionMove)
	b, by, ba := PreviewRootMotion(clip, clip.Duration+.001, MotionMove)
	if !aa || !ba || !previewVecNear(a, b, .01) || math.Abs(float64(previewAngleDiff(ay, by))) > .02 {
		t.Fatalf("clip loop seam jump: %+v/%v vs %+v/%v", a, ay, b, by)
	}
	// Linear speed matches RootSpeed: small-time chord / dt ≈ speed.
	dt := float32(.001)
	p1, _, _ := PreviewRootMotion(clip, .25, MotionMove)
	p2, _, _ := PreviewRootMotion(clip, .25+dt, MotionMove)
	speed := math.Hypot(float64(p2.X-p1.X), float64(p2.Z-p1.Z)) / float64(dt)
	if math.Abs(speed-float64(clip.RootSpeed)) > .01 {
		t.Fatalf("motion speed = %v, want %v", speed, clip.RootSpeed)
	}
	// Negative times wrap continuously and NaN never produces NaN.
	neg, _, _ := PreviewRootMotion(clip, -.25, MotionMove)
	wrapped, _, _ := PreviewRootMotion(clip, period-.25, MotionMove)
	if !previewVecNear(neg, wrapped, 1e-4) {
		t.Fatalf("negative time motion = %+v, want %+v", neg, wrapped)
	}
	for _, at := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		pos, yaw, active := PreviewRootMotion(clip, at, MotionMove)
		if !active || math.IsNaN(float64(pos.X)) || math.IsNaN(float64(yaw)) {
			t.Fatalf("motion at %v = %+v/%v active %v", at, pos, yaw, active)
		}
	}
	// Non-moving, non-looping and zero-root-speed clips stay in place.
	for _, inactive := range []struct {
		clip   animation.Clip
		motion string
	}{
		{clip, MotionInPlace},
		{clip, ""},
		{animation.Clip{ID: "walk", Duration: 1, Loop: true, RootSpeed: 0}, MotionMove},
		{animation.Clip{ID: "startle", Duration: 1, Loop: false, RootSpeed: 1}, MotionMove},
		{animation.Clip{ID: "bad", Duration: 0, Loop: true, RootSpeed: 1}, MotionMove},
	} {
		pos, yaw, active := PreviewRootMotion(inactive.clip, 1, inactive.motion)
		if active || pos != (math3d.Vec3{}) || yaw != 0 {
			t.Fatalf("inactive motion %s/%v = %+v/%v active=%v", inactive.clip.ID, inactive.motion, pos, yaw, active)
		}
	}
}

// previewAngleDiff returns the shortest signed angular difference a-b in
// radians so ±π branch cuts do not read as jumps.
func previewAngleDiff(a, b float32) float32 {
	d := a - b
	for d > float32(math.Pi) {
		d -= float32(2 * math.Pi)
	}
	for d < -float32(math.Pi) {
		d += float32(2 * math.Pi)
	}
	return d
}

func previewVecNear(a math3d.Vec3, b math3d.Vec3, eps float32) bool {
	return math.Abs(float64(a.X-b.X)) <= float64(eps) &&
		math.Abs(float64(a.Y-b.Y)) <= float64(eps) &&
		math.Abs(float64(a.Z-b.Z)) <= float64(eps)
}
