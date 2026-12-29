package character

import (
	"valleyhaven/internal/animation"
)

// Clip IDs for the resident-base 0.3.0 action set. Later versions add more
// actions while keeping these names stable for previews and gameplay.
const (
	ClipIdle      animation.ClipID = "idle"
	ClipWalk      animation.ClipID = "walk"
	ClipCarryWalk animation.ClipID = "carry-walk"
	ClipChop      animation.ClipID = "chop"
	// ClipRun is the fast movement loop for 0.3.1 prey actors (rabbit, deer,
	// boar). It is not part of the resident action matrix.
	ClipRun animation.ClipID = "run"
)

const (
	clipIdleDuration      = float32(2.4)
	clipWalkDuration      = float32(0.9)
	clipCarryWalkDuration = float32(1.0)
	clipChopDuration      = float32(1.2)
	clipWalkRootSpeed     = float32(1.35)
	clipCarryRootSpeed    = float32(0.95)
)

var defaultAutoClipSequence = []animation.ClipDuration{
	{ID: ClipIdle, Duration: clipIdleDuration},
	{ID: ClipWalk, Duration: clipWalkDuration},
	{ID: ClipCarryWalk, Duration: clipCarryWalkDuration},
	{ID: ClipChop, Duration: clipChopDuration},
}

// DefaultAutoClipAt returns the canonical resident auto-play clip and local
// clip time at seconds. It matches the order/durations registered on the
// default resident model and is shared by the preview UI label and renderer.
func DefaultAutoClipAt(seconds float32) (animation.ClipID, float32) {
	return animation.AutoClipAt(defaultAutoClipSequence, seconds)
}

// Clip returns a clip by ID.
func (m *Model) Clip(id animation.ClipID) (animation.Clip, bool) {
	if m == nil {
		return animation.Clip{}, false
	}
	c, ok := m.Clips[id]
	return c, ok
}

func localKey(m *Model, part animation.PartID, posDelta, rot animation.Vec3) animation.Transform {
	p, ok := m.Part(part)
	if !ok {
		return animation.IdentityTransform()
	}
	return animation.OffsetTransform(p.Rest, posDelta, rot)
}

func key(time float32, tr animation.Transform) animation.Keyframe {
	return animation.Keyframe{Time: time, Transform: tr}
}

func buildClips(m *Model) map[animation.ClipID]animation.Clip {
	return map[animation.ClipID]animation.Clip{
		ClipIdle:      idleClip(m),
		ClipWalk:      walkClip(m),
		ClipCarryWalk: carryWalkClip(m),
		ClipChop:      chopClip(m),
	}
}

// idle: 2.4 s breathing loop. Subtle pelvis bob, torso/head sway and small
// arm drift; first/last keys match for a seamless loop.
func idleClip(m *Model) animation.Clip {
	t0, t1, t2 := float32(0), float32(1.2), float32(2.4)
	zero := animation.V(0, 0, 0)
	return animation.Clip{
		ID:       ClipIdle,
		Duration: clipIdleDuration,
		Loop:     true,
		Tracks: []animation.Track{
			{Part: PartPelvis, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartPelvis, zero, animation.V(0, 0, 0))),
				key(t1, localKey(m, PartPelvis, animation.V(0, 0.012, 0), animation.V(0.010, 0, 0))),
				key(t2, localKey(m, PartPelvis, zero, animation.V(0, 0, 0))),
			}},
			{Part: PartTorso, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartTorso, zero, animation.V(0, 0, 0))),
				key(t1, localKey(m, PartTorso, zero, animation.V(0.025, 0, 0))),
				key(t2, localKey(m, PartTorso, zero, animation.V(0, 0, 0))),
			}},
			{Part: PartHead, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartHead, zero, animation.V(0, 0, 0))),
				key(t1, localKey(m, PartHead, zero, animation.V(-0.018, 0.035, 0))),
				key(t2, localKey(m, PartHead, zero, animation.V(0, 0, 0))),
			}},
			{Part: PartUpperArmL, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartUpperArmL, zero, animation.V(0, 0, 0))),
				key(t1, localKey(m, PartUpperArmL, zero, animation.V(0.050, 0, 0.020))),
				key(t2, localKey(m, PartUpperArmL, zero, animation.V(0, 0, 0))),
			}},
			{Part: PartLowerArmL, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartLowerArmL, zero, animation.V(-0.06, 0, 0))),
				key(t1, localKey(m, PartLowerArmL, zero, animation.V(-0.12, 0, 0))),
				key(t2, localKey(m, PartLowerArmL, zero, animation.V(-0.06, 0, 0))),
			}},
			{Part: PartUpperArmR, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartUpperArmR, zero, animation.V(0, 0, 0))),
				key(t1, localKey(m, PartUpperArmR, zero, animation.V(0.045, 0, -0.018))),
				key(t2, localKey(m, PartUpperArmR, zero, animation.V(0, 0, 0))),
			}},
			{Part: PartLowerArmR, Keys: []animation.Keyframe{
				key(t0, localKey(m, PartLowerArmR, zero, animation.V(-0.08, 0, 0))),
				key(t1, localKey(m, PartLowerArmR, zero, animation.V(-0.14, 0, 0))),
				key(t2, localKey(m, PartLowerArmR, zero, animation.V(-0.08, 0, 0))),
			}},
		},
	}
}

// walk: 0.9 s two-step in-place loop. Contact at 0/0.45/0.9, passing at
// 0.225/0.675; arms swing opposite to the legs and the hips/torso counter-twist.
func walkClip(m *Model) animation.Clip {
	times := []float32{0, 0.225, 0.45, 0.675, 0.9}
	zero := animation.V(0, 0, 0)
	pelvisY := []float32{0, 0.025, 0, 0.025, 0}
	pelvisYaw := []float32{0.055, 0, -0.055, 0, 0.055}
	torsoYaw := []float32{-0.045, 0, 0.045, 0, -0.045}
	thighL := []float32{-0.42, -0.05, 0.40, 0.05, -0.42}
	shinL := []float32{0.08, 0.10, 0.42, 0.58, 0.08}
	thighR := []float32{0.40, 0.05, -0.42, -0.05, 0.40}
	shinR := []float32{0.42, 0.58, 0.08, 0.10, 0.42}
	armL := []float32{0.30, 0.02, -0.30, -0.02, 0.30}
	armR := []float32{-0.30, -0.02, 0.30, 0.02, -0.30}
	makeLegTrack := func(part animation.PartID, vals []float32) animation.Track {
		ks := make([]animation.Keyframe, len(times))
		for i, t := range times {
			ks[i] = key(t, localKey(m, part, zero, animation.V(vals[i], 0, 0)))
		}
		return animation.Track{Part: part, Keys: ks}
	}
	makeArmTrack := func(part animation.PartID, vals []float32, offset float32) animation.Track {
		ks := make([]animation.Keyframe, len(times))
		for i, t := range times {
			ks[i] = key(t, localKey(m, part, zero, animation.V(vals[i], 0, offset)))
		}
		return animation.Track{Part: part, Keys: ks}
	}
	pelvisKeys := make([]animation.Keyframe, len(times))
	torsoKeys := make([]animation.Keyframe, len(times))
	headKeys := make([]animation.Keyframe, len(times))
	for i, t := range times {
		pelvisKeys[i] = key(t, localKey(m, PartPelvis, animation.V(0, pelvisY[i], 0), animation.V(0, pelvisYaw[i], 0)))
		torsoKeys[i] = key(t, localKey(m, PartTorso, zero, animation.V(0.07, torsoYaw[i], 0)))
		headKeys[i] = key(t, localKey(m, PartHead, zero, animation.V(-0.035, -torsoYaw[i]*0.5, 0)))
	}
	lowerArm := func(part animation.PartID, base float32) animation.Track {
		vals := []float32{base, base - 0.06, base - 0.12, base - 0.06, base}
		ks := make([]animation.Keyframe, len(times))
		for i, t := range times {
			ks[i] = key(t, localKey(m, part, zero, animation.V(vals[i], 0, 0)))
		}
		return animation.Track{Part: part, Keys: ks}
	}
	return animation.Clip{
		ID:        ClipWalk,
		Duration:  clipWalkDuration,
		Loop:      true,
		RootSpeed: clipWalkRootSpeed,
		Tracks: []animation.Track{
			{Part: PartPelvis, Keys: pelvisKeys},
			{Part: PartTorso, Keys: torsoKeys},
			{Part: PartHead, Keys: headKeys},
			makeLegTrack(PartThighL, thighL),
			makeLegTrack(PartShinL, shinL),
			makeLegTrack(PartThighR, thighR),
			makeLegTrack(PartShinR, shinR),
			makeArmTrack(PartUpperArmL, armL, 0.025),
			makeArmTrack(PartUpperArmR, armR, -0.025),
			lowerArm(PartLowerArmL, -0.22),
			lowerArm(PartLowerArmR, -0.22),
		},
	}
}

// carry-walk: 1.0 s in-place loaded walk. Shorter steps, forward lean and both
// arms held in front/up as a carrying pose; the back carry mount follows torso.
func carryWalkClip(m *Model) animation.Clip {
	times := []float32{0, 0.25, 0.5, 0.75, 1.0}
	zero := animation.V(0, 0, 0)
	pelvisY := []float32{0, 0.018, 0, 0.018, 0}
	pelvisYaw := []float32{0.035, 0, -0.035, 0, 0.035}
	torsoYaw := []float32{-0.025, 0, 0.025, 0, -0.025}
	thighL := []float32{-0.27, -0.03, 0.26, 0.03, -0.27}
	shinL := []float32{0.07, 0.09, 0.34, 0.46, 0.07}
	thighR := []float32{0.26, 0.03, -0.27, -0.03, 0.26}
	shinR := []float32{0.34, 0.46, 0.07, 0.09, 0.34}
	legVals := func(part animation.PartID, vals []float32) animation.Track {
		ks := make([]animation.Keyframe, len(times))
		for i, t := range times {
			ks[i] = key(t, localKey(m, part, zero, animation.V(vals[i], 0, 0)))
		}
		return animation.Track{Part: part, Keys: ks}
	}
	armVals := func(part animation.PartID, x, z float32, bounce float32) animation.Track {
		ks := make([]animation.Keyframe, len(times))
		for i, t := range times {
			xAt := x
			if i == 1 || i == 3 {
				xAt += bounce
			}
			ks[i] = key(t, localKey(m, part, zero, animation.V(xAt, 0, z)))
		}
		return animation.Track{Part: part, Keys: ks}
	}
	pelvisKeys := make([]animation.Keyframe, len(times))
	torsoKeys := make([]animation.Keyframe, len(times))
	headKeys := make([]animation.Keyframe, len(times))
	for i, t := range times {
		pelvisKeys[i] = key(t, localKey(m, PartPelvis, animation.V(0, pelvisY[i], 0), animation.V(0.04, pelvisYaw[i], 0)))
		torsoKeys[i] = key(t, localKey(m, PartTorso, zero, animation.V(0.13, torsoYaw[i], 0)))
		headKeys[i] = key(t, localKey(m, PartHead, zero, animation.V(-0.06, -torsoYaw[i]*0.5, 0)))
	}
	return animation.Clip{
		ID:        ClipCarryWalk,
		Duration:  clipCarryWalkDuration,
		Loop:      true,
		RootSpeed: clipCarryRootSpeed,
		Tracks: []animation.Track{
			{Part: PartPelvis, Keys: pelvisKeys},
			{Part: PartTorso, Keys: torsoKeys},
			{Part: PartHead, Keys: headKeys},
			legVals(PartThighL, thighL),
			legVals(PartShinL, shinL),
			legVals(PartThighR, thighR),
			legVals(PartShinR, shinR),
			// Both arms brought forward and slightly inward to frame a carried load.
			armVals(PartUpperArmL, -0.60, 0.16, 0.025),
			armVals(PartUpperArmR, -0.60, -0.16, 0.025),
			armVals(PartLowerArmL, -0.95, 0.04, 0.03),
			armVals(PartLowerArmR, -0.95, -0.04, 0.03),
		},
	}
}

// chop: 1.2 s looping axe swing. 0.0 ready, 0.35 axe overhead, 0.5 downswing,
// 0.65 hit/impact hold, 1.2 recover to the start. The right hand/tool mount
// follows lowerarm_r so the axe moves with the arm chain.
func chopClip(m *Model) animation.Clip {
	times := []float32{0, 0.35, 0.5, 0.65, 1.2}
	zero := animation.V(0, 0, 0)
	torsoX := []float32{0.10, -0.12, 0.28, 0.32, 0.10}
	headX := []float32{0.0, -0.08, 0.12, 0.16, 0.0}
	upperR := []float32{-0.55, -2.55, -0.95, -0.65, -0.55}
	lowerR := []float32{-0.95, -0.35, -0.15, -0.25, -0.95}
	upperL := []float32{-0.35, -0.45, -0.30, -0.25, -0.35}
	lowerL := []float32{-0.55, -0.75, -0.45, -0.40, -0.55}
	thighL := []float32{-0.10, -0.12, -0.16, -0.16, -0.10}
	shinL := []float32{0.12, 0.14, 0.18, 0.18, 0.12}
	thighR := []float32{0.10, 0.12, 0.16, 0.16, 0.10}
	shinR := []float32{0.10, 0.12, 0.16, 0.16, 0.10}
	mk := func(part animation.PartID, vals []float32, axis int) animation.Track {
		ks := make([]animation.Keyframe, len(times))
		for i, t := range times {
			rot := animation.V(0, 0, 0)
			switch axis {
			case 0:
				rot.X = vals[i]
			case 1:
				rot.Y = vals[i]
			case 2:
				rot.Z = vals[i]
			}
			ks[i] = key(t, localKey(m, part, zero, rot))
		}
		return animation.Track{Part: part, Keys: ks}
	}
	pelvisKeys := make([]animation.Keyframe, len(times))
	torsoKeys := make([]animation.Keyframe, len(times))
	headKeys := make([]animation.Keyframe, len(times))
	pelvisX := []float32{0.04, -0.04, 0.08, 0.10, 0.04}
	for i, t := range times {
		pelvisKeys[i] = key(t, localKey(m, PartPelvis, zero, animation.V(pelvisX[i], 0, 0)))
		torsoKeys[i] = key(t, localKey(m, PartTorso, zero, animation.V(torsoX[i], 0, 0)))
		headKeys[i] = key(t, localKey(m, PartHead, zero, animation.V(headX[i], 0, 0)))
	}
	return animation.Clip{
		ID:       ClipChop,
		Duration: clipChopDuration,
		Loop:     true,
		Tracks: []animation.Track{
			{Part: PartPelvis, Keys: pelvisKeys},
			{Part: PartTorso, Keys: torsoKeys},
			{Part: PartHead, Keys: headKeys},
			mk(PartThighL, thighL, 0),
			mk(PartShinL, shinL, 0),
			mk(PartThighR, thighR, 0),
			mk(PartShinR, shinR, 0),
			mk(PartUpperArmR, upperR, 0),
			mk(PartLowerArmR, lowerR, 0),
			mk(PartUpperArmL, upperL, 0),
			mk(PartLowerArmL, lowerL, 0),
		},
	}
}
