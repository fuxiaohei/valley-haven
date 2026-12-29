package character

import (
	"math"
	"reflect"
	"testing"

	"valleyhaven/internal/animation"
)

type preyExpectation struct {
	budget                 int
	minParts, maxParts     int
	heightLo, heightHi     float32
	shoulderLo, shoulderHi float32
	lengthLo, lengthHi     float32
	idle, startle, run     float32
	runSpeed               float32
}

var preyExpectations = map[string]preyExpectation{
	"resource-game-rabbit": {
		budget: 280, minParts: 9, maxParts: 12,
		heightLo: .35, heightHi: .55, shoulderLo: .20, shoulderHi: .31,
		lengthLo: .40, lengthHi: .55,
		idle: clipRabbitIdleDuration, startle: clipRabbitStartleDuration, run: clipRabbitRunDuration,
		runSpeed: rabbitRunRootSpeed,
	},
	"resource-game-deer": {
		budget: 750, minParts: 10, maxParts: 14,
		heightLo: 1.30, heightHi: 1.75, shoulderLo: .90, shoulderHi: 1.12,
		lengthLo: 1.45, lengthHi: 1.80,
		idle: clipDeerIdleDuration, startle: clipDeerStartleDuration, run: clipDeerRunDuration,
		runSpeed: deerRunRootSpeed,
	},
	"resource-game-boar": {
		budget: 650, minParts: 10, maxParts: 14,
		heightLo: .68, heightHi: .88, shoulderLo: .62, shoulderHi: .86,
		lengthLo: 1.15, lengthHi: 1.45,
		idle: clipBoarIdleDuration, startle: clipBoarStartleDuration, run: clipBoarRunDuration,
		runSpeed: boarRunRootSpeed,
	},
}

func partTopY(m *Model, id animation.PartID) float32 {
	p, ok := m.Part(id)
	if !ok || p.Mesh == nil {
		return 0
	}
	base := livestockPartRestPos(m, id)
	top := float32(math.Inf(-1))
	for _, v := range p.Mesh.Vertices {
		top = max(top, base.Y+v.Pos.Y)
	}
	return top
}

func TestPreyCatalogBudgetsProportionsAndFacing(t *testing.T) {
	models := Prey()
	if len(models) != 3 {
		t.Fatalf("Prey count = %d, want 3", len(models))
	}
	wantOrder := []string{"resource-game-rabbit", "resource-game-deer", "resource-game-boar"}
	overall := make(map[string]float32, len(models))
	lengths := make(map[string]float32, len(models))
	for i, m := range models {
		if m.ID != wantOrder[i] {
			t.Fatalf("Prey[%d] = %q, want %q", i, m.ID, wantOrder[i])
		}
		exp := preyExpectations[m.ID]
		if err := m.Validate(); err != nil {
			t.Fatalf("%s Validate: %v", m.ID, err)
		}
		if m.PreviewGroup != "game" {
			t.Fatalf("%s preview group = %q, want game", m.ID, m.PreviewGroup)
		}
		if m.NameKey != "preview.asset."+m.ID {
			t.Fatalf("%s name key = %q", m.ID, m.NameKey)
		}
		if len(m.Mounts) != 0 {
			t.Fatalf("%s has %d mounts, prey actors carry none", m.ID, len(m.Mounts))
		}
		if len(m.Parts) < exp.minParts || len(m.Parts) > exp.maxParts {
			t.Fatalf("%s parts = %d, want %d..%d", m.ID, len(m.Parts), exp.minParts, exp.maxParts)
		}
		tris := 0
		for _, p := range m.Parts {
			if p.Rest.Rot != (animation.Vec3{}) {
				t.Fatalf("%s part %q has non-zero rest rotation; prey bounds assume zero rest rotation", m.ID, p.ID)
			}
			tris += len(p.Mesh.Indices) / 3
		}
		if tris > exp.budget {
			t.Fatalf("%s tris = %d, budget %d", m.ID, tris, exp.budget)
		}
		lo, hi := livestockRestBounds(m, "")
		loNoTail, hiNoTail := livestockRestBounds(m, PartTail)
		if lo.Y < -.05 || lo.Y > .03 {
			t.Fatalf("%s feet min Y = %v, want near ground", m.ID, lo.Y)
		}
		if hi.Y < exp.heightLo || hi.Y > exp.heightHi {
			t.Fatalf("%s height = %v, want %v..%v", m.ID, hi.Y, exp.heightLo, exp.heightHi)
		}
		shoulder := partTopY(m, PartBody)
		if shoulder < exp.shoulderLo || shoulder > exp.shoulderHi {
			t.Fatalf("%s shoulder/body top = %v, want %v..%v", m.ID, shoulder, exp.shoulderLo, exp.shoulderHi)
		}
		length := hiNoTail.Z - loNoTail.Z
		if length < exp.lengthLo || length > exp.lengthHi {
			t.Fatalf("%s length = %v, want %v..%v", m.ID, length, exp.lengthLo, exp.lengthHi)
		}
		t.Logf("%s %d tris, height %.2f, shoulder %.2f, length %.2f", m.ID, tris, hi.Y, shoulder, length)
		overall[m.ID], lengths[m.ID] = hi.Y, length
		// Facing: the head sits in front of the body pivot (+Z). Deer route
		// the head through the neck, so compare composed rest positions.
		body, _ := m.Part(PartBody)
		headPos := livestockPartRestPos(m, PartHead)
		head, _ := m.Part(PartHead)
		if head.Parent == "" || headPos.Z <= body.Rest.Pos.Z {
			t.Fatalf("%s head rest %v is not in front of body pivot %v", m.ID, headPos, body.Rest.Pos)
		}
	}
	// Silhouette hierarchy at the same scale: rabbit < boar < deer, in both
	// height and length, and relative to the 1.7 m residents.
	if !(overall["resource-game-rabbit"] < overall["resource-game-boar"] &&
		overall["resource-game-boar"] < overall["resource-game-deer"]) {
		t.Fatalf("height hierarchy wrong: %v", overall)
	}
	if !(lengths["resource-game-rabbit"] < lengths["resource-game-boar"] &&
		lengths["resource-game-boar"] < lengths["resource-game-deer"]) {
		t.Fatalf("length hierarchy wrong: %v", lengths)
	}
	if overall["resource-game-rabbit"] >= .6 || overall["resource-game-deer"] <= 1.2 || overall["resource-game-boar"] >= 1.0 {
		t.Fatalf("prey scale relative to 1.7 m resident wrong: %v", overall)
	}
}

func TestPreyClipTablesDurationsLoopsAndRootSpeeds(t *testing.T) {
	for _, m := range Prey() {
		exp := preyExpectations[m.ID]
		wantOrder := []animation.ClipID{ClipIdle, ClipStartle, ClipRun}
		if !reflect.DeepEqual(m.ClipOrder, wantOrder) {
			t.Fatalf("%s clip order = %v, want %v", m.ID, m.ClipOrder, wantOrder)
		}
		if len(m.Clips) != 3 {
			t.Fatalf("%s clips = %d, want 3", m.ID, len(m.Clips))
		}
		want := map[animation.ClipID]struct {
			dur   float32
			loop  bool
			speed float32
		}{
			ClipIdle:    {exp.idle, true, 0},
			ClipStartle: {exp.startle, false, 0},
			ClipRun:     {exp.run, true, exp.runSpeed},
		}
		for cid, w := range want {
			c, ok := m.Clips[cid]
			if !ok {
				t.Fatalf("%s missing clip %q", m.ID, cid)
			}
			if err := c.Validate(); err != nil {
				t.Fatalf("%s clip %q Validate: %v", m.ID, cid, err)
			}
			if c.Duration != w.dur || c.Loop != w.loop || c.RootSpeed != w.speed {
				t.Fatalf("%s clip %q = dur %v loop %v speed %v, want %v/%v/%v", m.ID, cid, c.Duration, c.Loop, c.RootSpeed, w.dur, w.loop, w.speed)
			}
		}
	}
}

func TestPreyClipsFiniteSeamsAndStartleSettles(t *testing.T) {
	for _, m := range Prey() {
		for _, cid := range m.ClipOrder {
			c := m.Clips[cid]
			for _, at := range []float32{0, c.Duration * .25, c.Duration * .5, c.Duration * .75, c.Duration} {
				pose := m.Pose(cid, at)
				for part, tr := range pose.Parts {
					if !tr.IsFinite() {
						t.Fatalf("%s %s part %q transform non-finite at %v: %+v", m.ID, cid, part, at, tr)
					}
				}
				for part, tr := range pose.Actor {
					if !tr.IsFinite() {
						t.Fatalf("%s %s actor part %q transform non-finite at %v: %+v", m.ID, cid, part, at, tr)
					}
				}
				again := m.Pose(cid, at)
				if !reflect.DeepEqual(pose, again) {
					t.Fatalf("%s %s sampling not deterministic at %v", m.ID, cid, at)
				}
			}
			if c.Loop {
				start, end := m.Pose(cid, 0), m.Pose(cid, c.Duration)
				for part, tr := range start.Parts {
					requireTransformApprox(t, m.ID+" "+string(cid)+" seam "+string(part), end.Parts[part], tr, 1e-5)
				}
			}
		}
		startle := m.Clips[ClipStartle]
		end, neutral := m.Pose(ClipStartle, startle.Duration), m.Pose(ClipIdle, 0)
		for part, tr := range neutral.Parts {
			requireTransformApprox(t, m.ID+" startle settle "+string(part), end.Parts[part], tr, 1e-5)
		}
		peak := m.Pose(ClipStartle, startle.Duration*.36)
		if reflect.DeepEqual(peak.Parts, neutral.Parts) {
			t.Fatalf("%s startle never leaves the neutral pose", m.ID)
		}
		run := m.Pose(ClipRun, m.Clips[ClipRun].Duration*.125)
		if reflect.DeepEqual(run.Parts, m.Pose(ClipIdle, 0).Parts) {
			t.Fatalf("%s run is identical to idle at its first sample", m.ID)
		}
	}
}

func TestPreyDeterministic(t *testing.T) {
	first, second := Prey(), Prey()
	if len(first) != len(second) {
		t.Fatalf("Prey length differs: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if !reflect.DeepEqual(first[i], second[i]) {
			t.Fatalf("Prey[%d] %s is not deterministic", i, first[i].ID)
		}
	}
}
