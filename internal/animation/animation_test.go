package animation

import (
	"math"
	"testing"
)

func approx(a, b, eps float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func requireApprox(t *testing.T, name string, got, want, eps float32) {
	t.Helper()
	if !approx(got, want, eps) {
		t.Fatalf("%s = %v, want %v (eps %v)", name, got, want, eps)
	}
}

func requireVecApprox(t *testing.T, name string, got, want Vec3, eps float32) {
	t.Helper()
	requireApprox(t, name+".X", got.X, want.X, eps)
	requireApprox(t, name+".Y", got.Y, want.Y, eps)
	requireApprox(t, name+".Z", got.Z, want.Z, eps)
}

func requireTransformApprox(t *testing.T, name string, got, want Transform, eps float32) {
	t.Helper()
	requireVecApprox(t, name+".Pos", got.Pos, want.Pos, eps)
	requireVecApprox(t, name+".Rot", got.Rot, want.Rot, eps)
	requireVecApprox(t, name+".Scale", got.EffectiveScale(), want.EffectiveScale(), eps)
}

func TestVec3Helpers(t *testing.T) {
	a := V(1, 2, 3)
	b := V(4, 6, 3)
	requireVecApprox(t, "Add", a.Add(b), V(5, 8, 6), 1e-6)
	requireVecApprox(t, "Sub", b.Sub(a), V(3, 4, 0), 1e-6)
	requireVecApprox(t, "Scale", a.Scale(2), V(2, 4, 6), 1e-6)
	requireVecApprox(t, "Mul", a.Mul(b), V(4, 12, 9), 1e-6)
	requireVecApprox(t, "Lerp", a.Lerp(b, 0.5), V(2.5, 4, 3), 1e-6)
	requireVecApprox(t, "LerpClamp", a.Lerp(b, 2), b, 1e-6)
	requireApprox(t, "Length", V(3, 4, 0).Length(), 5, 1e-6)
	requireVecApprox(t, "Normalize", V(0, 5, 0).Normalize(), V(0, 1, 0), 1e-6)
	if got := V(0, 0, 0).Normalize(); !got.IsZero() {
		t.Fatalf("zero normalize = %+v, want zero", got)
	}
	if !V(1, 2, 3).IsFinite() || V(1, 2, 3).IsZero() {
		t.Fatalf("finite/zero helpers unexpectedly failed")
	}
	if V(float32(math.NaN()), 0, 0).IsFinite() || V(0, float32(math.Inf(1)), 0).IsFinite() {
		t.Fatalf("non-finite vector reported finite")
	}
}

func TestTransformInterpolationAndDefaultScale(t *testing.T) {
	a := Transform{Pos: V(0, 0, 0), Rot: V(0, 0, 0), Scale: V(1, 1, 1)}
	b := Transform{Pos: V(10, 20, 30), Rot: V(1, 2, 3), Scale: V(3, 5, 7)}
	got := InterpolateTransform(a, b, 0.25)
	requireVecApprox(t, "Pos", got.Pos, V(2.5, 5, 7.5), 1e-6)
	requireVecApprox(t, "Rot", got.Rot, V(0.25, 0.5, 0.75), 1e-6)
	requireVecApprox(t, "Scale", got.Scale, V(1.5, 2, 2.5), 1e-6)

	// A zero scale means identity scale, so zero-value transforms are safe.
	z := Transform{Pos: V(1, 2, 3)}
	requireVecApprox(t, "ZeroScale", z.EffectiveScale(), V(1, 1, 1), 1e-6)
	requireTransformApprox(t, "InterpZeroScale", InterpolateTransform(Transform{}, Transform{Pos: V(2, 0, 0)}, 0.5), Transform{Pos: V(1, 0, 0), Scale: V(1, 1, 1)}, 1e-6)
	requireTransformApprox(t, "ClampLow", InterpolateTransform(a, b, -1), normalizeTransform(a), 1e-6)
	requireTransformApprox(t, "ClampHigh", InterpolateTransform(a, b, 2), normalizeTransform(b), 1e-6)
	if !IdentityTransform().IsFinite() {
		t.Fatalf("identity transform not finite")
	}
	bad := Transform{Pos: V(float32(math.NaN()), 0, 0)}
	if bad.IsFinite() {
		t.Fatalf("NaN transform reported finite")
	}
}

func validClip() Clip {
	return Clip{
		ID:       "test-clip",
		Duration: 2,
		Loop:     true,
		Tracks: []Track{{
			Part: "root",
			Keys: []Keyframe{
				{Time: 0, Transform: NewTransform(V(0, 0, 0), V(0, 0, 0), V(1, 1, 1))},
				{Time: 1, Transform: NewTransform(V(10, 0, 0), V(0, 1, 0), V(2, 2, 2))},
				{Time: 2, Transform: NewTransform(V(0, 0, 0), V(0, 2, 0), V(1, 1, 1))},
			},
		}},
	}
}

func TestClipValidate(t *testing.T) {
	if err := validClip().Validate(); err != nil {
		t.Fatalf("valid clip rejected: %v", err)
	}
	cases := []struct {
		name string
		mut  func(*Clip)
	}{
		{"empty ID", func(c *Clip) { c.ID = "" }},
		{"zero duration", func(c *Clip) { c.Duration = 0 }},
		{"negative duration", func(c *Clip) { c.Duration = -1 }},
		{"NaN duration", func(c *Clip) { c.Duration = float32(math.NaN()) }},
		{"Inf duration", func(c *Clip) { c.Duration = float32(math.Inf(1)) }},
		{"negative root speed", func(c *Clip) { c.RootSpeed = -0.1 }},
		{"NaN root speed", func(c *Clip) { c.RootSpeed = float32(math.NaN()) }},
		{"Inf root speed", func(c *Clip) { c.RootSpeed = float32(math.Inf(1)) }},
		{"no tracks", func(c *Clip) { c.Tracks = nil }},
		{"empty part", func(c *Clip) { c.Tracks[0].Part = "" }},
		{"duplicate part", func(c *Clip) { c.Tracks = append(c.Tracks, c.Tracks[0]) }},
		{"no keys", func(c *Clip) { c.Tracks[0].Keys = nil }},
		{"key negative", func(c *Clip) { c.Tracks[0].Keys[0].Time = -0.1 }},
		{"key past duration", func(c *Clip) { c.Tracks[0].Keys[2].Time = 2.1 }},
		{"key NaN", func(c *Clip) { c.Tracks[0].Keys[1].Time = float32(math.NaN()) }},
		{"key equal time", func(c *Clip) { c.Tracks[0].Keys[1].Time = 0 }},
		{"key unsorted", func(c *Clip) { c.Tracks[0].Keys[1].Time = 1.5; c.Tracks[0].Keys[2].Time = 1 }},
		{"transform NaN", func(c *Clip) { c.Tracks[0].Keys[0].Transform.Pos.X = float32(math.NaN()) }},
		{"transform Inf", func(c *Clip) { c.Tracks[0].Keys[1].Transform.Rot.Y = float32(math.Inf(1)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validClip()
			tc.mut(&c)
			if err := c.Validate(); err == nil {
				t.Fatalf("Validate accepted invalid clip: %+v", c)
			}
		})
	}
}

func TestClipRootSpeedMetadata(t *testing.T) {
	c := validClip()
	if c.RootSpeed != 0 {
		t.Fatalf("zero-value root speed = %v, want 0 (in place)", c.RootSpeed)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("zero root speed rejected: %v", err)
	}
	c.RootSpeed = 1.35
	if err := c.Validate(); err != nil {
		t.Fatalf("positive root speed rejected: %v", err)
	}
	for _, bad := range []float32{-0.01, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		c := validClip()
		c.RootSpeed = bad
		if err := c.Validate(); err == nil {
			t.Fatalf("root speed %v accepted", bad)
		}
	}
}

func TestComposeTransformAndOffset(t *testing.T) {
	base := NewTransform(V(10, 0, 0), V(0, 0, math.Pi/2), V(2, 2, 2))
	extra := NewTransform(V(1, 0, 0), V(0, 0, 0), V(1, 1, 1))
	got := ComposeTransform(base, extra)
	// Local offset (1,0,0) scaled by 2 then rotated 90° around Z is (0,2,0).
	requireVecApprox(t, "compose.pos", got.Pos, V(10, 2, 0), 1e-4)
	requireVecApprox(t, "compose.rot", got.Rot, V(0, 0, math.Pi/2), 1e-4)
	requireVecApprox(t, "compose.scale", got.Scale, V(2, 2, 2), 1e-5)

	// An identity offset leaves the base pose intact and returns explicit scale.
	baseZeroScale := Transform{Pos: V(1, 2, 3)}
	got = ComposeTransform(baseZeroScale, Transform{})
	requireVecApprox(t, "identity.pos", got.Pos, V(1, 2, 3), 0)
	requireVecApprox(t, "identity.rot", got.Rot, V(0, 0, 0), 0)
	requireVecApprox(t, "identity.scale", got.EffectiveScale(), V(1, 1, 1), 0)

	// Rotations compose: two 45° Z rotations make 90°.
	eighth := NewTransform(V(0, 0, 0), V(0, 0, math.Pi/4), V(1, 1, 1))
	got = ComposeTransform(eighth, eighth)
	requireVecApprox(t, "rot.compose", got.Rot, V(0, 0, math.Pi/2), 1e-4)

	// OffsetTransform adds local deltas to a rest pose.
	rest := NewTransform(V(0, 0.72, 0), V(0, 0, 0), V(1, 1, 1))
	off := OffsetTransform(rest, V(0, 0.02, 0), V(0.1, 0, 0))
	requireVecApprox(t, "offset.pos", off.Pos, V(0, 0.74, 0), 1e-6)
	requireVecApprox(t, "offset.rot", off.Rot, V(0.1, 0, 0), 1e-6)
	requireVecApprox(t, "offset.scale", off.Scale, V(1, 1, 1), 0)

	a, b := ComposeTransform(base, extra), ComposeTransform(base, extra)
	requireTransformApprox(t, "compose.deterministic", a, b, 0)
}

func TestLoopPhaseWaveAndOffset(t *testing.T) {
	for _, tc := range []struct {
		seconds, period, want float32
	}{
		{0, 2, 0},
		{0.5, 2, 0.25},
		{2.5, 2, 0.25},
		{-0.5, 2, 0.75},
		{1, 0, 0},
		{1, -1, 0},
		{float32(math.NaN()), 2, 0},
		{1, float32(math.Inf(1)), 0},
	} {
		requireApprox(t, "phase", LoopPhase(tc.seconds, tc.period), tc.want, 1e-6)
	}
	for _, tc := range []struct {
		seconds, period, phase, want float32
	}{
		{0, 2, 0, 0},
		{0.5, 2, 0, 0.5},
		{1, 2, 0, 1},
		{2, 2, 0, 0},
		{0, 2, 0.5, 1},
		{1, 2, 0.25, 0.5},
	} {
		got := LoopWave(tc.seconds, tc.period, tc.phase)
		requireApprox(t, "wave", got, tc.want, 1e-5)
		if got < 0 || got > 1 {
			t.Fatalf("LoopWave(%v,%v,%v) = %v outside [0,1]", tc.seconds, tc.period, tc.phase, got)
		}
	}
	requireApprox(t, "wave.badPeriod", LoopWave(1, 0, 0), 0, 0)
	requireApprox(t, "wave.nanPhase", LoopWave(1, 2, float32(math.NaN())), 1, 1e-5)

	posAmp, rotAmp := V(0, 0.1, 0), V(0, 0, 0.2)
	requireTransformApprox(t, "loop.badAmp",
		LoopOffset(1, 2, 0, V(float32(math.NaN()), 0, 0), rotAmp),
		IdentityTransform(), 0)
	requireVecApprox(t, "loop.t0.pos", LoopOffset(0, 2, 0, posAmp, rotAmp).Pos, V(0, 0, 0), 1e-6)
	peak := LoopOffset(1, 2, 0, posAmp, rotAmp)
	requireVecApprox(t, "loop.peak.pos", peak.Pos, posAmp, 1e-5)
	requireVecApprox(t, "loop.peak.rot", peak.Rot, rotAmp, 1e-5)
	requireVecApprox(t, "loop.t2.pos", LoopOffset(2, 2, 0, posAmp, rotAmp).Pos, V(0, 0, 0), 1e-5)
	requireVecApprox(t, "loop.neg.pos", LoopOffset(-1, 2, 0, posAmp, rotAmp).Pos, posAmp, 1e-5)

	// A looping node idle offset composes with a stage transform deterministically.
	stage := NewTransform(V(1, 0.5, -2), V(0, 0, 0), V(1, 1, 1))
	a := ComposeTransform(stage, LoopOffset(0.75, 2, 0, posAmp, rotAmp))
	b := ComposeTransform(stage, LoopOffset(0.75, 2, 0, posAmp, rotAmp))
	requireTransformApprox(t, "loop.compose.deterministic", a, b, 0)
	if !a.IsFinite() {
		t.Fatalf("composed loop offset is not finite: %+v", a)
	}
}

func TestClipLoopSampling(t *testing.T) {
	c := validClip()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		seconds float32
		local   float32
	}{
		{0, 0},
		{0.5, 0.5},
		{1, 1},
		{2, 0},
		{3, 1},
		{-1, 1},
		{-0.25, 1.75},
		{4.5, 0.5},
	} {
		local, finished := c.ResolveTime(tc.seconds)
		requireApprox(t, "ResolveTime", local, tc.local, 1e-5)
		if finished {
			t.Fatalf("loop clip ResolveTime(%v) finished=true", tc.seconds)
		}
	}

	// Loop seam: t=Duration wraps to t=0.
	p0 := c.Sample(0)
	p2 := c.Sample(2)
	requireTransformApprox(t, "seam", p2["root"], p0["root"], 1e-6)
	// Negative time and wrapped time sample the same local frame.
	requireTransformApprox(t, "negative", c.Sample(-1)["root"], c.Sample(1)["root"], 1e-6)
	requireTransformApprox(t, "beyond", c.Sample(3)["root"], c.Sample(1)["root"], 1e-6)
	requireTransformApprox(t, "mid", c.Sample(0.5)["root"], Transform{Pos: V(5, 0, 0), Rot: V(0, 0.5, 0), Scale: V(1.5, 1.5, 1.5)}, 1e-5)
}

func TestClipOnceClampAndFinish(t *testing.T) {
	c := Clip{
		ID:       "once",
		Duration: 1,
		Loop:     false,
		Tracks: []Track{{
			Part: "root",
			Keys: []Keyframe{
				{Time: 0, Transform: NewTransform(V(0, 0, 0), V(0, 0, 0), V(1, 1, 1))},
				{Time: 1, Transform: NewTransform(V(10, 0, 0), V(0, 0, 0), V(1, 1, 1))},
			},
		}},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		seconds  float32
		local    float32
		finished bool
	}{
		{-1, 0, false},
		{0, 0, false},
		{0.5, 0.5, false},
		{1, 1, true},
		{2, 1, true},
		{float32(math.Inf(1)), 1, true},
		{float32(math.Inf(-1)), 0, false},
		{float32(math.NaN()), 0, false},
	} {
		local, finished := c.ResolveTime(tc.seconds)
		requireApprox(t, "ResolveTime", local, tc.local, 1e-6)
		if finished != tc.finished {
			t.Fatalf("ResolveTime(%v) finished = %v, want %v", tc.seconds, finished, tc.finished)
		}
	}
	requireTransformApprox(t, "clampEnd", c.Sample(2)["root"], Transform{Pos: V(10, 0, 0), Scale: V(1, 1, 1)}, 1e-6)
	requireTransformApprox(t, "clampStart", c.Sample(-1)["root"], Transform{Pos: V(0, 0, 0), Scale: V(1, 1, 1)}, 1e-6)
	requireTransformApprox(t, "mid", c.Sample(0.25)["root"], Transform{Pos: V(2.5, 0, 0), Scale: V(1, 1, 1)}, 1e-6)
}

func TestClipSingleKeyHoldsAndMissingPart(t *testing.T) {
	c := Clip{
		ID:       "single-key",
		Duration: 1.5,
		Loop:     false,
		Tracks: []Track{
			{Part: "body", Keys: []Keyframe{{Time: 0.4, Transform: Transform{Pos: V(1, 2, 3)}}}},
			{Part: "empty-scale", Keys: []Keyframe{
				{Time: 0, Transform: Transform{Pos: V(0, 0, 0), Scale: V(0, 0, 0)}},
				{Time: 1, Transform: Transform{Pos: V(2, 0, 0), Scale: V(0, 0, 0)}},
			}},
		},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	// Keys starting after local time 0 hold their first pose.
	requireTransformApprox(t, "beforeFirst", c.Sample(0)["body"], Transform{Pos: V(1, 2, 3), Scale: V(1, 1, 1)}, 1e-6)
	requireTransformApprox(t, "afterOnly", c.Sample(1.4)["body"], Transform{Pos: V(1, 2, 3), Scale: V(1, 1, 1)}, 1e-6)
	requireVecApprox(t, "zeroScaleHoldsIdentity", c.Sample(0.5)["empty-scale"].EffectiveScale(), V(1, 1, 1), 1e-6)
	requireVecApprox(t, "zeroScaleMid", c.Sample(0.5)["empty-scale"].Pos, V(1, 0, 0), 1e-6)

	pose := c.Sample(0.5)
	if got := pose.For("missing"); got != IdentityTransform() {
		t.Fatalf("Pose.For(missing) = %+v, want identity", got)
	}
	if got := pose.For("body"); got.Pos != (Vec3{X: 1, Y: 2, Z: 3}) {
		t.Fatalf("Pose.For(body) = %+v", got)
	}
}

func TestClipDeterminismPauseAndIndependentPose(t *testing.T) {
	c := validClip()
	a := c.Sample(0.73)
	b := c.Sample(0.73)
	requireTransformApprox(t, "deterministic", a["root"], b["root"], 0)

	// Mutating one returned pose must not leak into later samples.
	a["root"] = Transform{Pos: V(999, 0, 0)}
	again := c.Sample(0.73)
	requireTransformApprox(t, "fresh", again["root"], b["root"], 0)

	// A paused clip samples the same time repeatedly.
	paused := c.Sample(1.2)
	for i := 0; i < 4; i++ {
		requireTransformApprox(t, "paused", c.Sample(1.2)["root"], paused["root"], 0)
	}
}

func TestClipInvalidSampleIsEmpty(t *testing.T) {
	for _, c := range []Clip{
		{ID: "zero", Duration: 0, Tracks: []Track{{Part: "p", Keys: []Keyframe{{Time: 0}}}}},
		{ID: "neg", Duration: -1, Tracks: []Track{{Part: "p", Keys: []Keyframe{{Time: 0}}}}},
		{ID: "empty", Duration: 1},
	} {
		pose := c.Sample(0.5)
		if len(pose) != 0 {
			t.Fatalf("invalid clip %q returned non-empty pose %+v", c.ID, pose)
		}
	}
}

func TestClipNonFiniteTimes(t *testing.T) {
	c := validClip()
	for _, seconds := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		local, finished := c.ResolveTime(seconds)
		if !approx(local, 0, 0) || finished {
			t.Fatalf("loop ResolveTime(%v) = (%v,%v), want (0,false)", seconds, local, finished)
		}
		pose := c.Sample(seconds)
		requireTransformApprox(t, "nonfiniteSample", pose["root"], c.Sample(0)["root"], 0)
	}
}

func validTimeline() StageTimeline {
	return StageTimeline{
		Parts: []StagePart{
			{
				Part:  "base",
				Stage: "blueprint",
				Start: 0, End: 0.5,
				From: NewTransform(V(0, 0, 0), V(0, 0, 0), V(1, 1, 1)),
				To:   NewTransform(V(0, 2, 0), V(0, 0, 0), V(1, 1, 1)),
			},
			{
				Part:  "roof",
				Stage: "done",
				Start: 0.5, End: 1.0,
				From:    NewTransform(V(0, 2, 0), V(0, 0, 0), V(1, 1, 1)),
				To:      NewTransform(V(0, 3, 0), V(0, 0, 0), V(1, 1, 1)),
				FadeIn:  0.1,
				FadeOut: 0.1,
			},
			{
				Part:  "sail",
				Stage: "done",
				Start: 0.5, End: 1.0,
				From: NewTransform(V(0, 0, 0), V(0, 0, 0), V(1, 1, 1)),
				To:   NewTransform(V(0, 0, 0), V(0, 0, 0), V(1, 1, 1)),
			},
		},
		Moving: []MovingPart{{
			Part:           "sail",
			Stage:          "done",
			Start:          0.6,
			End:            1.0,
			Axis:           V(0, 2, 0),
			TurnsPerSecond: 0.5,
			Phase:          0.25,
		}},
	}
}

func TestStageTimelineValidate(t *testing.T) {
	if err := validTimeline().Validate(); err != nil {
		t.Fatalf("valid timeline rejected: %v", err)
	}
	cases := []struct {
		name string
		mut  func(*StageTimeline)
	}{
		{"no parts", func(t *StageTimeline) { t.Parts = nil; t.Moving = nil }},
		{"empty part ID", func(t *StageTimeline) { t.Parts[0].Part = "" }},
		{"empty stage", func(t *StageTimeline) { t.Parts[0].Stage = "" }},
		{"duplicate part", func(t *StageTimeline) { t.Parts[1].Part = t.Parts[0].Part }},
		{"negative start", func(t *StageTimeline) { t.Parts[0].Start = -0.1 }},
		{"start equals end", func(t *StageTimeline) { t.Parts[0].Start = 0.5 }},
		{"start past end", func(t *StageTimeline) { t.Parts[0].Start = 0.8 }},
		{"end past one", func(t *StageTimeline) { t.Parts[0].End = 1.2 }},
		{"NaN start", func(t *StageTimeline) { t.Parts[0].Start = float32(math.NaN()) }},
		{"negative fadeIn", func(t *StageTimeline) { t.Parts[1].FadeIn = -0.1 }},
		{"negative fadeOut", func(t *StageTimeline) { t.Parts[1].FadeOut = -0.1 }},
		{"NaN fade", func(t *StageTimeline) { t.Parts[1].FadeIn = float32(math.NaN()) }},
		{"nonfinite from", func(t *StageTimeline) { t.Parts[0].From.Pos.Y = float32(math.NaN()) }},
		{"nonfinite to", func(t *StageTimeline) { t.Parts[0].To.Rot.X = float32(math.Inf(1)) }},
		{"moving empty ID", func(t *StageTimeline) { t.Moving[0].Part = "" }},
		{"moving empty stage", func(t *StageTimeline) { t.Moving[0].Stage = "" }},
		{"moving undeclared part", func(t *StageTimeline) { t.Moving[0].Part = "missing" }},
		{"duplicate moving", func(t *StageTimeline) { t.Moving = append(t.Moving, t.Moving[0]) }},
		{"moving bad window", func(t *StageTimeline) { t.Moving[0].Start = 0.9; t.Moving[0].End = 0.8 }},
		{"moving zero axis", func(t *StageTimeline) { t.Moving[0].Axis = Vec3{} }},
		{"moving NaN axis", func(t *StageTimeline) { t.Moving[0].Axis.Y = float32(math.NaN()) }},
		{"moving Inf axis", func(t *StageTimeline) { t.Moving[0].Axis.X = float32(math.Inf(1)) }},
		{"moving NaN turns", func(t *StageTimeline) { t.Moving[0].TurnsPerSecond = float32(math.NaN()) }},
		{"moving Inf phase", func(t *StageTimeline) { t.Moving[0].Phase = float32(math.Inf(1)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tl := validTimeline()
			tc.mut(&tl)
			if err := tl.Validate(); err == nil {
				t.Fatalf("Validate accepted invalid timeline: %+v", tl)
			}
		})
	}
}

func TestStageTimelineSampleParts(t *testing.T) {
	tl := validTimeline()
	if err := tl.Validate(); err != nil {
		t.Fatal(err)
	}

	at := func(progress float32) StageState { return tl.Sample(progress, 0) }

	s0 := at(0)
	requireApprox(t, "s0.Progress", s0.Progress, 0, 0)
	base0 := s0.Parts["base"]
	if !base0.Visible || base0.Alpha != 1 || base0.Stage != "blueprint" {
		t.Fatalf("base@0 = %+v", base0)
	}
	requireVecApprox(t, "base0.Pos", base0.Transform.Pos, V(0, 0, 0), 1e-6)
	requireVecApprox(t, "base0.Scale", base0.Transform.EffectiveScale(), V(1, 1, 1), 1e-6)
	roof0 := s0.Parts["roof"]
	if roof0.Visible || roof0.Alpha != 0 {
		t.Fatalf("roof@0 = %+v, want hidden", roof0)
	}
	requireVecApprox(t, "roof0.Pos", roof0.Transform.Pos, V(0, 2, 0), 1e-6)
	if len(s0.Moving) != 1 || s0.Moving["sail"].Visible {
		t.Fatalf("sail moving@0 = %+v, want declared hidden", s0.Moving)
	}

	s25 := at(0.25)
	base25 := s25.Parts["base"]
	if !base25.Visible || base25.Alpha != 1 {
		t.Fatalf("base@0.25 = %+v", base25)
	}
	requireVecApprox(t, "base25.Pos", base25.Transform.Pos, V(0, 1, 0), 1e-6)

	// At the fade-in start the roof is not yet visible; just after it, alpha ramps.
	roof50 := at(0.5).Parts["roof"]
	if roof50.Visible || roof50.Alpha != 0 {
		t.Fatalf("roof@0.5 = %+v, want alpha 0 start of fade-in", roof50)
	}
	roof55 := at(0.55).Parts["roof"]
	if !roof55.Visible || !approx(roof55.Alpha, 0.5, 1e-5) {
		t.Fatalf("roof@0.55 = %+v, want visible alpha 0.5", roof55)
	}
	requireVecApprox(t, "roof55.Pos", roof55.Transform.Pos, V(0, 2.1, 0), 1e-6)

	s75 := tl.Sample(0.75, 1.0)
	roof75 := s75.Parts["roof"]
	if !roof75.Visible || roof75.Alpha != 1 {
		t.Fatalf("roof@0.75 = %+v, want fully visible", roof75)
	}
	requireVecApprox(t, "roof75.Pos", roof75.Transform.Pos, V(0, 2.5, 0), 1e-6)
	base75 := s75.Parts["base"]
	if base75.Visible || base75.Alpha != 0 {
		t.Fatalf("base@0.75 = %+v, want hidden", base75)
	}
	requireVecApprox(t, "base75.Pos", base75.Transform.Pos, V(0, 2, 0), 1e-6)

	sail := s75.Moving["sail"]
	if !sail.Visible {
		t.Fatalf("sail@0.75 not visible: %+v", sail)
	}
	requireVecApprox(t, "sail.axis", sail.Axis, V(0, 1, 0), 1e-6)
	requireApprox(t, "sail.angle", sail.Angle, 0.25+0.5*2*math.Pi, 1e-4)

	// Fade-out at the end hides the roof exactly at progress 1; sail stays visible through End.
	roof95 := at(0.95).Parts["roof"]
	if !roof95.Visible || !approx(roof95.Alpha, 0.5, 1e-5) {
		t.Fatalf("roof@0.95 = %+v, want alpha 0.5", roof95)
	}
	end := tl.Sample(1.0, 2.0)
	if end.Parts["roof"].Visible || end.Parts["roof"].Alpha != 0 {
		t.Fatalf("roof@1 = %+v, want hidden at fade-out end", end.Parts["roof"])
	}
	if !end.Moving["sail"].Visible {
		t.Fatalf("sail@1 should stay visible at inclusive End")
	}
	if end.Moving["sail"].Angle <= sail.Angle {
		t.Fatalf("sail angle did not advance: %v -> %v", sail.Angle, end.Moving["sail"].Angle)
	}
}

func TestStageTimelineClampNonFiniteAndDeterminism(t *testing.T) {
	tl := validTimeline()
	if err := tl.Validate(); err != nil {
		t.Fatal(err)
	}
	low := tl.Sample(-1, float32(math.NaN()))
	if low.Progress != 0 {
		t.Fatalf("negative progress = %v, want 0", low.Progress)
	}
	if low.Moving["sail"].Visible || low.Moving["sail"].Angle != 0 {
		t.Fatalf("low moving state = %+v, want hidden zero", low.Moving["sail"])
	}
	high := tl.Sample(2, 0)
	if high.Progress != 1 {
		t.Fatalf("high progress = %v, want 1", high.Progress)
	}
	nan := tl.Sample(float32(math.NaN()), 0)
	if nan.Progress != 0 {
		t.Fatalf("NaN progress = %v, want 0", nan.Progress)
	}
	requireVecApprox(t, "nanBase", nan.Parts["base"].Transform.Pos, V(0, 0, 0), 1e-6)

	// Non-finite elapsed seconds fall back to 0 angle; screen-space determinism holds.
	inf := tl.Sample(0.75, float32(math.Inf(1)))
	if !inf.Moving["sail"].Visible || inf.Moving["sail"].Angle != 0 {
		t.Fatalf("Inf seconds moving = %+v, want angle 0 fallback", inf.Moving["sail"])
	}
	a := tl.Sample(0.75, 1.25)
	b := tl.Sample(0.75, 1.25)
	requireVecApprox(t, "deterministic pos", a.Parts["roof"].Transform.Pos, b.Parts["roof"].Transform.Pos, 0)
	requireApprox(t, "deterministic angle", a.Moving["sail"].Angle, b.Moving["sail"].Angle, 0)

	// Returned maps are fresh; mutating one sample must not affect later samples.
	a.Parts["base"] = PartState{Part: "base", Alpha: 99}
	a.Moving["sail"] = MovingState{Part: "sail", Angle: 99}
	c := tl.Sample(0.75, 1.25)
	if c.Parts["base"].Alpha == 99 || c.Moving["sail"].Angle == 99 {
		t.Fatalf("timeline sample maps leaked state: %+v", c)
	}
}

func TestStageTimelineFadeClampWithinShortWindow(t *testing.T) {
	tl := StageTimeline{Parts: []StagePart{{
		Part: "p", Stage: "frame", Start: 0, End: 0.2,
		From: Transform{}, To: Transform{Pos: V(0, 1, 0)},
		FadeIn: 0.5, FadeOut: 0.5,
	}}}
	if err := tl.Validate(); err != nil {
		t.Fatalf("valid short window rejected: %v", err)
	}
	mid := tl.Sample(0.1, 0).Parts["p"]
	if !mid.Visible || mid.Alpha <= 0 || mid.Alpha > 1 {
		t.Fatalf("mid short window state = %+v, want alpha in (0,1]", mid)
	}
	for _, p := range []float32{-0.1, 0, 0.05, 0.1, 0.15, 0.2, 0.3} {
		s := tl.Sample(p, 0).Parts["p"]
		if s.Alpha < 0 || s.Alpha > 1 || !isFinite32(s.Alpha) {
			t.Fatalf("progress %v alpha = %v, want finite in [0,1]", p, s.Alpha)
		}
	}
}
