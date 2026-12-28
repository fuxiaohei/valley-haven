package character

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

func approx(a, b, eps float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= eps
}

func requireVecApprox(t *testing.T, name string, got, want animation.Vec3, eps float32) {
	t.Helper()
	if !approx(got.X, want.X, eps) || !approx(got.Y, want.Y, eps) || !approx(got.Z, want.Z, eps) {
		t.Fatalf("%s = %+v, want %+v (eps %v)", name, got, want, eps)
	}
}

func requireTransformApprox(t *testing.T, name string, got, want animation.Transform, eps float32) {
	t.Helper()
	requireVecApprox(t, name+".Pos", got.Pos, want.Pos, eps)
	requireVecApprox(t, name+".Rot", got.Rot, want.Rot, eps)
	requireVecApprox(t, name+".Scale", got.EffectiveScale(), want.EffectiveScale(), eps)
}

func transformFinite(tr animation.Transform) bool {
	return tr.Pos.IsFinite() && tr.Rot.IsFinite() && tr.EffectiveScale().IsFinite()
}

func checkPoseFinite(t *testing.T, name string, p Pose, model *Model) {
	t.Helper()
	if len(p.Parts) != len(model.Parts) {
		t.Fatalf("%s: pose has %d parts, want %d", name, len(p.Parts), len(model.Parts))
	}
	if len(p.Actor) != len(model.Parts) {
		t.Fatalf("%s: actor has %d parts, want %d", name, len(p.Actor), len(model.Parts))
	}
	if len(p.Mounts) != len(model.Mounts) {
		t.Fatalf("%s: pose has %d mounts, want %d", name, len(p.Mounts), len(model.Mounts))
	}
	for part, tr := range p.Parts {
		if !transformFinite(tr) {
			t.Fatalf("%s: local part %q non-finite: %+v", name, part, tr)
		}
	}
	for part, tr := range p.Actor {
		if !transformFinite(tr) {
			t.Fatalf("%s: actor part %q non-finite: %+v", name, part, tr)
		}
	}
	for id, tr := range p.Mounts {
		if !transformFinite(tr) {
			t.Fatalf("%s: mount %q non-finite: %+v", name, id, tr)
		}
	}
	for _, id := range []MountID{MountHandRTool, MountBackCarry} {
		if _, ok := p.Mounts[id]; !ok {
			t.Fatalf("%s: missing mount %q", name, id)
		}
	}
	for _, part := range []animation.PartID{
		PartPelvis, PartTorso, PartHead, PartHair,
		PartUpperArmL, PartLowerArmL, PartUpperArmR, PartLowerArmR,
		PartThighL, PartShinL, PartThighR, PartShinR,
	} {
		if _, ok := p.Parts[part]; !ok {
			t.Fatalf("%s: missing part %q in Pose.Parts", name, part)
		}
		if _, ok := p.Actor[part]; !ok {
			t.Fatalf("%s: missing part %q in Pose.Actor", name, part)
		}
	}
}

func TestDefaultModelStructureAndValidate(t *testing.T) {
	m := DefaultModel()
	if err := m.Validate(); err != nil {
		t.Fatalf("DefaultModel Validate: %v", err)
	}
	if m.ID != "resident-base" {
		t.Fatalf("model ID = %q, want resident-base", m.ID)
	}
	if len(m.Parts) < 10 || len(m.Parts) > 13 {
		t.Fatalf("part count = %d, want 10..13", len(m.Parts))
	}
	if len(m.Parts) != 12 {
		t.Fatalf("default resident parts = %d, want 12", len(m.Parts))
	}
	if len(m.Mounts) != 2 {
		t.Fatalf("mount count = %d, want 2", len(m.Mounts))
	}
	ids := map[animation.PartID]bool{}
	for _, p := range m.Parts {
		ids[p.ID] = true
		if p.Mesh == nil {
			t.Fatalf("part %q has nil mesh", p.ID)
		}
		if len(p.Mesh.Indices)%3 != 0 {
			t.Fatalf("part %q non-triangle index list", p.ID)
		}
	}
	for _, id := range []animation.PartID{
		PartPelvis, PartTorso, PartHead, PartHair,
		PartUpperArmL, PartLowerArmL, PartUpperArmR, PartLowerArmR,
		PartThighL, PartShinL, PartThighR, PartShinR,
	} {
		if !ids[id] {
			t.Fatalf("missing part %q", id)
		}
	}
	if _, ok := m.Part(PartHead); !ok {
		t.Fatalf("Part(PartHead) not found")
	}
	if _, ok := m.Mount(MountHandRTool); !ok {
		t.Fatalf("Mount(MountHandRTool) not found")
	}
	if got := len(ClipIDs()); got != 4 {
		t.Fatalf("ClipIDs count = %d, want 4", got)
	}

	// Total LOD0 triangle budget (600–1000) and deterministic meshes.
	tris := 0
	for _, p := range m.Parts {
		tris += len(p.Mesh.Indices) / 3
	}
	if tris < 600 || tris > 1000 {
		t.Fatalf("resident LOD0 tris = %d, want 600..1000", tris)
	}
	again := DefaultModel()
	for i := range m.Parts {
		v1, i1 := m.Parts[i].Mesh.Pack()
		v2, i2 := again.Parts[i].Mesh.Pack()
		if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
			t.Fatalf("part %q mesh is not deterministic across builds", m.Parts[i].ID)
		}
	}
}

func TestDefaultModelProportions(t *testing.T) {
	m := DefaultModel()
	// Sum unrotated rest offsets and mesh extents to approximate the rest
	// silhouette. Idle/rest rotations are zero at the root, so Y extents match.
	restY := func(id animation.PartID) float32 {
		y := float32(0)
		for cur := id; cur != ""; {
			p, ok := m.Part(cur)
			if !ok {
				break
			}
			y += p.Rest.Pos.Y
			cur = p.Parent
		}
		return y
	}
	minY, maxY := float32(math.Inf(1)), float32(math.Inf(-1))
	for _, p := range m.Parts {
		base := restY(p.ID)
		for _, v := range p.Mesh.Vertices {
			y := base + v.Pos.Y
			minY = min(minY, y)
			maxY = max(maxY, y)
		}
	}
	if !approx(minY, 0, 0.03) {
		t.Fatalf("resident feet min Y = %v, want ~0", minY)
	}
	if maxY < 1.60 || maxY > 1.78 {
		t.Fatalf("resident height = %v, want ~1.7 m (1.60..1.78)", maxY)
	}
}

func TestClipsValidLoopAndSeam(t *testing.T) {
	m := DefaultModel()
	want := map[animation.ClipID]struct {
		duration float32
		loop     bool
	}{
		ClipIdle:      {2.4, true},
		ClipWalk:      {0.9, true},
		ClipCarryWalk: {1.0, true},
		ClipChop:      {1.2, true},
	}
	for id, exp := range want {
		c, ok := m.Clip(id)
		if !ok {
			t.Fatalf("missing clip %q", id)
		}
		if c.ID != id {
			t.Fatalf("clip key %q has ID %q", id, c.ID)
		}
		if err := c.Validate(); err != nil {
			t.Fatalf("clip %q Validate: %v", id, err)
		}
		if !approx(c.Duration, exp.duration, 1e-6) || c.Loop != exp.loop {
			t.Fatalf("clip %q = duration %v loop %v, want %v/%v", id, c.Duration, c.Loop, exp.duration, exp.loop)
		}
		if len(c.Tracks) == 0 {
			t.Fatalf("clip %q has no tracks", id)
		}
		for _, tr := range c.Tracks {
			if len(tr.Keys) < 2 {
				t.Fatalf("clip %q track %q has <2 keys", id, tr.Part)
			}
			first, last := tr.Keys[0], tr.Keys[len(tr.Keys)-1]
			if !approx(first.Time, 0, 1e-6) || !approx(last.Time, c.Duration, 1e-6) {
				t.Fatalf("clip %q track %q keys span %v..%v, want 0..%v", id, tr.Part, first.Time, last.Time, c.Duration)
			}
			requireTransformApprox(t, "loopSeam", first.Transform, last.Transform, 1e-5)
		}
	}
}

func TestModelValidateRejectsInvalidData(t *testing.T) {
	if err := (*Model)(nil).Validate(); err == nil {
		t.Fatalf("nil model Validate accepted")
	}
	cases := []struct {
		name string
		mut  func(*Model)
	}{
		{"empty ID", func(m *Model) { m.ID = "" }},
		{"no parts", func(m *Model) { m.Parts = nil }},
		{"duplicate part", func(m *Model) { m.Parts[1].ID = m.Parts[0].ID }},
		{"empty part ID", func(m *Model) { m.Parts[0].ID = "" }},
		{"unknown parent", func(m *Model) { m.Parts[1].Parent = "missing" }},
		{"parent cycle", func(m *Model) { m.Parts[0].Parent = PartTorso }},
		{"nil mesh", func(m *Model) { m.Parts[0].Mesh = nil }},
		{"empty mesh", func(m *Model) { m.Parts[0].Mesh = &mesh.PropMesh{} }},
		{"bad mesh index", func(m *Model) { m.Parts[0].Mesh.Indices[0] = 99999 }},
		{"non-finite rest", func(m *Model) { m.Parts[0].Rest.Pos.Y = float32(math.NaN()) }},
		{"duplicate mount", func(m *Model) { m.Mounts[1].ID = m.Mounts[0].ID }},
		{"empty mount ID", func(m *Model) { m.Mounts[0].ID = "" }},
		{"unknown mount parent", func(m *Model) { m.Mounts[0].Parent = "missing" }},
		{"non-finite mount", func(m *Model) { m.Mounts[0].Rest.Rot.X = float32(math.Inf(1)) }},
		{"no clips", func(m *Model) { m.Clips = nil }},
		{"clip ID mismatch", func(m *Model) {
			c := m.Clips[ClipIdle]
			c.ID = "other"
			m.Clips[ClipIdle] = c
		}},
		{"invalid clip", func(m *Model) {
			c := m.Clips[ClipIdle]
			c.Duration = 0
			m.Clips[ClipIdle] = c
		}},
		{"clip unknown part", func(m *Model) {
			c := m.Clips[ClipIdle]
			c.Tracks[0].Part = "missing"
			m.Clips[ClipIdle] = c
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := DefaultModel()
			tc.mut(m)
			if err := m.Validate(); err == nil {
				t.Fatalf("Validate accepted invalid model (%s)", tc.name)
			}
		})
	}
}

func TestPoseSamplingAllClipsFiniteDeterministicAndIndependent(t *testing.T) {
	m := DefaultModel()
	for _, clip := range ClipIDs() {
		c, _ := m.Clip(clip)
		for _, seconds := range []float32{0, 0.07, 0.25, 0.35, 0.5, 0.65, 0.75, 1.0, c.Duration * 0.33, c.Duration * 0.9, c.Duration + 0.1, -0.3} {
			p := m.Pose(clip, seconds)
			if p.Clip != clip {
				t.Fatalf("Pose(%q,%v).Clip = %q", clip, seconds, p.Clip)
			}
			if p.Time < 0 || p.Time > c.Duration+1e-5 {
				t.Fatalf("Pose(%q,%v).Time = %v outside [0,%v]", clip, seconds, p.Time, c.Duration)
			}
			checkPoseFinite(t, string(clip), p, m)
		}
		// Deterministic f64-exact sampling and independent maps.
		a := m.Pose(clip, 0.37)
		b := m.Pose(clip, 0.37)
		for _, part := range m.Parts {
			requireTransformApprox(t, "repeat-local", a.Parts[part.ID], b.Parts[part.ID], 0)
			requireTransformApprox(t, "repeat-actor", a.Actor[part.ID], b.Actor[part.ID], 0)
		}
		requireTransformApprox(t, "repeat-mount", a.Mounts[MountHandRTool], b.Mounts[MountHandRTool], 0)
		a.Parts[PartHead] = animation.Transform{Pos: animation.V(999, 0, 0)}
		a.Mounts[MountHandRTool] = animation.Transform{Pos: animation.V(999, 0, 0)}
		c2 := m.Pose(clip, 0.37)
		requireTransformApprox(t, "fresh-local", c2.Parts[PartHead], b.Parts[PartHead], 0)
		requireTransformApprox(t, "fresh-mount", c2.Mounts[MountHandRTool], b.Mounts[MountHandRTool], 0)
	}
}

func TestPoseLoopSeamsAndUnknownClipFallback(t *testing.T) {
	m := DefaultModel()
	// Looping clips sample identically at 0 and full duration.
	for _, clip := range []animation.ClipID{ClipIdle, ClipWalk, ClipCarryWalk, ClipChop} {
		c, _ := m.Clip(clip)
		p0 := m.Pose(clip, 0)
		pDur := m.Pose(clip, c.Duration)
		for _, part := range m.Parts {
			requireTransformApprox(t, "seam-local", pDur.Parts[part.ID], p0.Parts[part.ID], 1e-5)
		}
		requireTransformApprox(t, "seam-mount", pDur.Mounts[MountHandRTool], p0.Mounts[MountHandRTool], 1e-5)
	}
	// Wrap across cycles and negative time matches the wrapped local frame.
	pWalk := m.Pose(ClipWalk, 0.225)
	pWalkWrapped := m.Pose(ClipWalk, 0.9+0.225)
	pWalkNeg := m.Pose(ClipWalk, -0.675)
	for _, part := range m.Parts {
		requireTransformApprox(t, "wrap-local", pWalkWrapped.Parts[part.ID], pWalk.Parts[part.ID], 1e-5)
		requireTransformApprox(t, "neg-local", pWalkNeg.Parts[part.ID], pWalk.Parts[part.ID], 1e-5)
	}
	if pWalkWrapped.Time < 0 || pWalkWrapped.Time > 0.9 {
		t.Fatalf("wrapped pose time = %v", pWalkWrapped.Time)
	}

	// Unknown clip falls back to idle (finite, same values).
	pMissing := m.Pose("does-not-exist", 0.42)
	if pMissing.Clip != ClipIdle {
		t.Fatalf("unknown clip resolved to %q, want idle", pMissing.Clip)
	}
	pIdle := m.Pose(ClipIdle, 0.42)
	for _, part := range m.Parts {
		requireTransformApprox(t, "fallback-local", pMissing.Parts[part.ID], pIdle.Parts[part.ID], 1e-6)
		requireTransformApprox(t, "fallback-actor", pMissing.Actor[part.ID], pIdle.Actor[part.ID], 1e-6)
	}
}

func TestPoseClipsDifferAndMotionChangesOverTime(t *testing.T) {
	m := DefaultModel()
	// Same sampled time, different clips must produce distinct poses.
	base := m.Pose(ClipIdle, 0.3)
	for _, clip := range []animation.ClipID{ClipWalk, ClipCarryWalk, ClipChop} {
		other := m.Pose(clip, 0.3)
		different := false
		for _, part := range m.Parts {
			a, b := base.Parts[part.ID], other.Parts[part.ID]
			if !approx(a.Pos.X, b.Pos.X, 1e-4) || !approx(a.Pos.Y, b.Pos.Y, 1e-4) || !approx(a.Pos.Z, b.Pos.Z, 1e-4) ||
				!approx(a.Rot.X, b.Rot.X, 1e-4) || !approx(a.Rot.Y, b.Rot.Y, 1e-4) || !approx(a.Rot.Z, b.Rot.Z, 1e-4) {
				different = true
				break
			}
		}
		if !different {
			t.Fatalf("clip %q has the same pose as idle at t=0.3", clip)
		}
		// Changing time moves the sampled pose.
		otherLater := m.Pose(clip, 0.65)
		moved := false
		for _, part := range m.Parts {
			a, b := other.Parts[part.ID], otherLater.Parts[part.ID]
			if !approx(a.Pos.X, b.Pos.X, 1e-4) || !approx(a.Pos.Y, b.Pos.Y, 1e-4) || !approx(a.Pos.Z, b.Pos.Z, 1e-4) ||
				!approx(a.Rot.X, b.Rot.X, 1e-4) || !approx(a.Rot.Y, b.Rot.Y, 1e-4) || !approx(a.Rot.Z, b.Rot.Z, 1e-4) {
				moved = true
				break
			}
		}
		if !moved {
			t.Fatalf("clip %q did not change between t=0.3 and t=0.65", clip)
		}
	}
	// Idle breathing differs between its two key poses.
	i0, i12 := m.Pose(ClipIdle, 0), m.Pose(ClipIdle, 1.2)
	requireTransformApprox(t, "idle-pelvis", i0.Parts[PartPelvis], animation.NewTransform(animation.V(0, 0.72, 0), animation.V(0, 0, 0), animation.V(1, 1, 1)), 1e-5)
	if approx(i0.Parts[PartPelvis].Pos.Y, i12.Parts[PartPelvis].Pos.Y, 1e-4) {
		t.Fatalf("idle pelvis did not bob")
	}
	if approx(i0.Parts[PartTorso].Rot.X, i12.Parts[PartTorso].Rot.X, 1e-4) {
		t.Fatalf("idle torso did not breathe")
	}
}

func TestChopMovesHandToolMount(t *testing.T) {
	m := DefaultModel()
	times := []float32{0, 0.35, 0.5, 0.65, 1.2}
	positions := make([]animation.Vec3, len(times))
	for i, tm := range times {
		p := m.Pose(ClipChop, tm)
		mt, ok := p.MountTransform(MountHandRTool)
		if !ok {
			t.Fatalf("missing hand tool mount at t=%v", tm)
		}
		positions[i] = mt.Pos
	}
	// At 0.35 (overhead) the hand is clearly higher than at ready (0).
	if positions[1].Y <= positions[0].Y+0.1 {
		t.Fatalf("chop overhead hand Y = %v, ready = %v; want raise", positions[1].Y, positions[0].Y)
	}
	// Downswing changes position again and loop returns to ready.
	if approx(positions[1].X, positions[2].X, 1e-4) && approx(positions[1].Y, positions[2].Y, 1e-4) && approx(positions[1].Z, positions[2].Z, 1e-4) {
		t.Fatalf("chop mount did not move between 0.35 and 0.5")
	}
	requireVecApprox(t, "chop-loop-mount", positions[4], positions[0], 1e-5)
	// Mounts follow the right arm chain: moving the arm changes the mount.
	if positions[0].Y < 0.5 || positions[0].Y > 1.6 {
		t.Fatalf("chop ready hand mount Y = %v, want plausible arm height", positions[0].Y)
	}
	// Distinct action poses around the swing.
	seen := 0
	for i := 1; i < len(positions); i++ {
		if !approx(positions[i].X, positions[0].X, 1e-3) || !approx(positions[i].Y, positions[0].Y, 1e-3) || !approx(positions[i].Z, positions[0].Z, 1e-3) {
			seen++
		}
	}
	if seen < 2 {
		t.Fatalf("chop only produced %d distinct hand positions, want >=2 distinct swing poses", seen)
	}
}

func TestCarryWalkMovesBackCarryMount(t *testing.T) {
	m := DefaultModel()
	p0 := m.Pose(ClipCarryWalk, 0)
	p25 := m.Pose(ClipCarryWalk, 0.25)
	m0, _ := p0.MountTransform(MountBackCarry)
	m25, _ := p25.MountTransform(MountBackCarry)
	if approx(m0.Pos.X, m25.Pos.X, 1e-4) && approx(m0.Pos.Y, m25.Pos.Y, 1e-4) && approx(m0.Pos.Z, m25.Pos.Z, 1e-4) {
		t.Fatalf("back carry mount did not move during carry-walk")
	}
	// Hands should be carried in front (+Z) and lifted vs the idle pose.
	hand0, _ := p0.MountTransform(MountHandRTool)
	idle := m.Pose(ClipIdle, 0)
	handIdle, _ := idle.MountTransform(MountHandRTool)
	if hand0.Pos.Z <= handIdle.Pos.Z+0.05 {
		t.Fatalf("carry-walk hand Z = %v, idle = %v; want hands forward", hand0.Pos.Z, handIdle.Pos.Z)
	}
	if hand0.Pos.Y <= handIdle.Pos.Y+0.05 {
		t.Fatalf("carry-walk hand Y = %v, idle = %v; want hands lifted", hand0.Pos.Y, handIdle.Pos.Y)
	}
}

func TestPoseActorHierarchyPositions(t *testing.T) {
	m := DefaultModel()
	// At idle t=0 all rest offsets are unrotated except lower arms; pelvis,
	// torso, head, hair and total height follow the rest chain.
	p := m.Pose(ClipIdle, 0)
	requireVecApprox(t, "pelvis actor", p.Actor[PartPelvis].Pos, animation.V(0, 0.72, 0), 1e-5)
	requireVecApprox(t, "torso actor", p.Actor[PartTorso].Pos, animation.V(0, 0.84, 0), 1e-5)
	requireVecApprox(t, "head actor", p.Actor[PartHead].Pos, animation.V(0, 1.30, 0), 1e-5)
	requireVecApprox(t, "hair actor", p.Actor[PartHair].Pos, animation.V(0, 1.30, 0), 1e-5)
	// Left upper arm hangs straight at t=0 idle: local rest position offset from torso.
	requireVecApprox(t, "upperarm_l actor", p.Actor[PartUpperArmL].Pos, animation.V(-0.255, 1.19, 0), 1e-5)
	// Child shin of straight thigh hangs below thigh and pelvis.
	requireVecApprox(t, "shin_l actor", p.Actor[PartShinL].Pos, animation.V(-0.119, 0.37, 0), 1e-5)
	// Actor transforms are finite and include non-zero rotation when the clip rotates a part.
	chop := m.Pose(ClipChop, 0.35)
	if approx(chop.Actor[PartUpperArmR].Rot.X, 0, 1e-4) {
		t.Fatalf("chop upperarm_r actor rotation X = 0, want swing rotation")
	}
	if !transformFinite(chop.Actor[PartUpperArmR]) {
		t.Fatalf("chop upperarm_r actor transform not finite")
	}
}
