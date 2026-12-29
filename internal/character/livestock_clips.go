package character

import (
	"math"

	"valleyhaven/internal/animation"
)

// Livestock clip IDs added in 0.3.1 step 9. They share the preview action
// name keys preview.action.<id>.
const (
	ClipGraze   animation.ClipID = "graze"
	ClipPeck    animation.ClipID = "peck"
	ClipStartle animation.ClipID = "startle"
	ClipRest    animation.ClipID = "rest"
)

// Frozen 0.3.1 livestock clip durations (ASSETS §4.4).
const (
	clipLivestockIdleDuration    = float32(2.8)
	clipLivestockWalkDuration    = float32(1.0)
	clipLivestockGrazeDuration   = float32(2.4)
	clipLivestockStartleDuration = float32(0.8)
	clipLivestockRestDuration    = float32(3.2)

	clipChickenIdleDuration    = float32(2.0)
	clipChickenWalkDuration    = float32(0.7)
	clipChickenPeckDuration    = float32(1.6)
	clipChickenStartleDuration = float32(0.6)
	clipChickenRestDuration    = float32(2.6)
)

// Livestock walk root speeds: 0.3.1 cow/sheep/pig/chicken targets.
const (
	cowWalkRootSpeed     = float32(0.75)
	sheepWalkRootSpeed   = float32(0.65)
	pigWalkRootSpeed     = float32(0.60)
	chickenWalkRootSpeed = float32(0.35)
)

// GrazerClipIDs returns the canonical 5-clip order for cattle/sheep/pig (and
// the reserved horse/donkey): idle, walk, graze, startle, rest.
func GrazerClipIDs() []animation.ClipID {
	return []animation.ClipID{ClipIdle, ClipWalk, ClipGraze, ClipStartle, ClipRest}
}

// PoultryClipIDs returns the canonical 5-clip order for chickens: idle, walk,
// peck, startle, rest.
func PoultryClipIDs() []animation.ClipID {
	return []animation.ClipID{ClipIdle, ClipWalk, ClipPeck, ClipStartle, ClipRest}
}

// addAnimalTrack appends a track only when the rig declares the part, so the
// shared quadruped clip code can serve species with different detail parts.
func addAnimalTrack(tracks []animation.Track, m *Model, part animation.PartID, keys ...poseKey) []animation.Track {
	if m == nil || len(keys) == 0 {
		return tracks
	}
	if _, ok := m.Part(part); !ok {
		return tracks
	}
	return append(tracks, makeTrack(m, part, keys...))
}

// livestockMotion carries the species-specific pose amplitudes for the shared
// quadruped clip builders. Speeds are the authoritative walk root speeds.
type livestockMotion struct {
	walkSpeed  float32
	stride     float32
	grazePitch float32
	grazeNeck  float32
	grazeHead  float32
	grazeSnout float32
	restDrop   float32
	foldFront  float32
	foldBack   float32
}

// grazerClips builds the 5 clips for cow, sheep and pig.
func grazerClips(m *Model, motion livestockMotion) map[animation.ClipID]animation.Clip {
	return map[animation.ClipID]animation.Clip{
		ClipIdle:    quadrupedIdleClip(m),
		ClipWalk:    quadrupedWalkClip(m, motion.walkSpeed, motion.stride),
		ClipGraze:   quadrupedGrazeClip(m, motion),
		ClipStartle: quadrupedStartleClip(m),
		ClipRest:    quadrupedRestClip(m, motion),
	}
}

// quadrupedIdleClip: 2.8 s breathing loop with tail swish and ear flicks.
func quadrupedIdleClip(m *Model) animation.Clip {
	d := clipLivestockIdleDuration
	q, h, tq := d*.25, d*.5, d*.75
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, 0, 0, 0),
		posRotKey(h, 0, .012, 0, .008, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, 0, 0, 0),
		rotKey(q, .028, .03, 0),
		rotKey(h, .05, 0, 0),
		rotKey(tq, .018, -.03, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, 0, 0, 0),
		rotKey(q, .02, .07, 0),
		rotKey(h, 0, 0, .02),
		rotKey(tq, -.02, -.07, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(q, 0, 0, .15),
		rotKey(h, .03, 0, 0),
		rotKey(tq, 0, 0, -.15),
		rotKey(d, 0, 0, 0),
	)
	// Independent ear flicks at different moments keep the loop from feeling
	// mechanical.
	tracks = addAnimalTrack(tracks, m, PartEarL,
		rotKey(0, 0, 0, 0),
		rotKey(q, 0, 0, -.16),
		rotKey(h, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartEarR,
		rotKey(0, 0, 0, 0),
		rotKey(h, 0, 0, 0),
		rotKey(tq, 0, 0, .16),
		rotKey(d, 0, 0, 0),
	)
	return animation.Clip{ID: ClipIdle, Duration: d, Loop: true, Tracks: tracks}
}

// quadrupedWalkClip: 1.0 s diagonal-pair gait. Front-left/back-right share a
// phase; front-right/back-left are half a cycle behind. Lower legs fold during
// the forward swing. RootSpeed is the species walk speed from ASSETS §4.4.
func quadrupedWalkClip(m *Model, speed, stride float32) animation.Clip {
	d := clipLivestockWalkDuration
	var tracks []animation.Track
	var body, neck, head, tail, earL, earR []poseKey
	// Eight segments (quarter-phase samples) are enough for smooth bob and
	// roll while keeping the clip compact.
	for i := 0; i <= 8; i++ {
		t := d * float32(i) / 8
		c := float64(i) / 8
		bob := .018 * (0.5 - 0.5*math.Cos(4*math.Pi*c))
		roll := .022 * math.Sin(2*math.Pi*c)
		body = append(body, posRotKey(t, 0, float32(bob), 0, .012, 0, float32(roll)))
		neck = append(neck, rotKey(t, .03*float32(math.Sin(4*math.Pi*c)), 0, 0))
		head = append(head, rotKey(t,
			.018+.032*float32(math.Sin(4*math.Pi*c+math.Pi)),
			.02*float32(math.Sin(2*math.Pi*c)), 0))
		tail = append(tail, rotKey(t,
			.035*float32(math.Sin(4*math.Pi*c)), 0,
			.12*float32(math.Sin(2*math.Pi*c))))
		earL = append(earL, rotKey(t, 0, 0, -.04*float32(math.Sin(4*math.Pi*c))))
		earR = append(earR, rotKey(t, 0, 0, .04*float32(math.Sin(4*math.Pi*c))))
	}
	tracks = addAnimalTrack(tracks, m, PartBody, body...)
	tracks = addAnimalTrack(tracks, m, PartNeck, neck...)
	tracks = addAnimalTrack(tracks, m, PartHead, head...)
	tracks = addAnimalTrack(tracks, m, PartTail, tail...)
	tracks = addAnimalTrack(tracks, m, PartEarL, earL...)
	tracks = addAnimalTrack(tracks, m, PartEarR, earR...)

	legs := []struct {
		upper, lower animation.PartID
		phase        float32
	}{
		{PartLegFLUpper, PartLegFLLower, 0},
		{PartLegBRUpper, PartLegBRLower, 0},
		{PartLegFRUpper, PartLegFRLower, .5},
		{PartLegBLUpper, PartLegBLLower, .5},
	}
	for _, leg := range legs {
		upper, lower := walkLegKeys(d, leg.phase, stride)
		tracks = addAnimalTrack(tracks, m, leg.upper, upper...)
		tracks = addAnimalTrack(tracks, m, leg.lower, lower...)
	}
	return animation.Clip{ID: ClipWalk, Duration: d, Loop: true, RootSpeed: speed, Tracks: tracks}
}

// walkLegKeys returns upper/lower keyframes for one leg with the given cycle
// phase (0 or 0.5). The upper leg swings as a cosine; the lower leg folds
// while it travels forward, peaking at three-quarter phase.
func walkLegKeys(d, phase, stride float32) ([]poseKey, []poseKey) {
	upper := make([]poseKey, 0, 5)
	lower := make([]poseKey, 0, 5)
	for i := 0; i <= 4; i++ {
		t := d * float32(i) / 4
		u := phase + float32(i)/4
		upper = append(upper, rotKey(t, -stride*float32(math.Cos(2*math.Pi*float64(u))), 0, 0))
		bend := float32(.06) + .52*max(0, -float32(math.Cos(2*math.Pi*(float64(u)-.25))))
		lower = append(lower, rotKey(t, bend, 0, 0))
	}
	return upper, lower
}

// quadrupedGrazeClip: 2.4 s loop. The body tips forward, the neck extends and
// the head/muzzle nibbles twice while the tail swishes. Species amplitudes
// come from livestockMotion; pig has no neck and works through the head/snout.
func quadrupedGrazeClip(m *Model, motion livestockMotion) animation.Clip {
	d := clipLivestockGrazeDuration
	q, h, tq := d*.25, d*.5, d*.75
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, motion.grazePitch, 0, 0),
		rotKey(q, motion.grazePitch+.012, 0, .018),
		rotKey(h, motion.grazePitch, 0, 0),
		rotKey(tq, motion.grazePitch+.012, 0, -.018),
		rotKey(d, motion.grazePitch, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, motion.grazeNeck, 0, 0),
		rotKey(q, motion.grazeNeck+.07, 0, .035),
		rotKey(h, motion.grazeNeck+.02, 0, 0),
		rotKey(tq, motion.grazeNeck+.075, 0, -.035),
		rotKey(d, motion.grazeNeck, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, motion.grazeHead, 0, 0),
		rotKey(q, motion.grazeHead+.06, .08, 0),
		rotKey(h, motion.grazeHead+.015, 0, 0),
		rotKey(tq, motion.grazeHead+.065, -.08, 0),
		rotKey(d, motion.grazeHead, 0, 0),
	)
	snoutPitch := motion.grazeSnout
	if snoutPitch == 0 {
		snoutPitch = .08
	}
	for _, part := range []animation.PartID{PartMuzzle, PartSnout} {
		tracks = addAnimalTrack(tracks, m, part,
			rotKey(0, snoutPitch, 0, 0),
			rotKey(q, snoutPitch+.07, .03, 0),
			rotKey(h, snoutPitch, 0, 0),
			rotKey(tq, snoutPitch+.06, -.03, 0),
			rotKey(d, snoutPitch, 0, 0),
		)
	}
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(q, 0, 0, .18),
		rotKey(h, .04, 0, 0),
		rotKey(tq, 0, 0, -.18),
		rotKey(d, 0, 0, 0),
	)
	// Ears relax outward while the head is down.
	tracks = addAnimalTrack(tracks, m, PartEarL,
		rotKey(0, 0, 0, .10), rotKey(h, 0, 0, .15), rotKey(d, 0, 0, .10))
	tracks = addAnimalTrack(tracks, m, PartEarR,
		rotKey(0, 0, 0, -.10), rotKey(h, 0, 0, -.15), rotKey(d, 0, 0, -.10))
	return animation.Clip{ID: ClipGraze, Duration: d, Loop: true, Tracks: tracks}
}

// quadrupedStartleClip: 0.8 s once clip. It ducks, snaps the head and tail up,
// then settles back to the exact neutral pose at Duration.
func quadrupedStartleClip(m *Model) animation.Clip {
	d := clipLivestockStartleDuration
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, 0, 0, 0),
		posRotKey(.10, 0, -.014, 0, .04, 0, 0),
		posRotKey(.22, 0, .022, 0, -.12, 0, 0),
		posRotKey(.42, 0, .012, 0, -.05, 0, 0),
		posRotKey(.60, 0, .003, 0, -.012, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, 0, 0, 0),
		rotKey(.10, .09, 0, 0),
		rotKey(.22, -.38, 0, 0),
		rotKey(.42, -.13, 0, 0),
		rotKey(.60, -.025, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, 0, 0, 0),
		rotKey(.10, .06, 0, 0),
		rotKey(.22, -.26, 0, 0),
		rotKey(.42, -.08, 0, 0),
		rotKey(.60, -.015, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(.10, -.05, 0, 0),
		rotKey(.22, .70, 0, .10),
		rotKey(.42, .30, 0, -.06),
		rotKey(.60, .06, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	// Ears snap alert (left/right raise in opposite Z directions).
	tracks = addAnimalTrack(tracks, m, PartEarL,
		rotKey(0, 0, 0, 0),
		rotKey(.10, 0, 0, .06),
		rotKey(.22, 0, 0, -.30),
		rotKey(.42, 0, 0, -.14),
		rotKey(.60, 0, 0, -.02),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartEarR,
		rotKey(0, 0, 0, 0),
		rotKey(.10, 0, 0, -.06),
		rotKey(.22, 0, 0, .30),
		rotKey(.42, 0, 0, .14),
		rotKey(.60, 0, 0, .02),
		rotKey(d, 0, 0, 0),
	)
	// A short brace: front legs take a step back, hind legs load down.
	for _, leg := range []struct {
		part animation.PartID
		sign float32
	}{
		{PartLegFLUpper, 1}, {PartLegFRUpper, 1},
		{PartLegBLUpper, -1}, {PartLegBRUpper, -1},
	} {
		sign := leg.sign
		tracks = addAnimalTrack(tracks, m, leg.part,
			rotKey(0, 0, 0, 0),
			rotKey(.10, sign*.06, 0, 0),
			rotKey(.22, sign*.14, 0, 0),
			rotKey(.42, sign*.06, 0, 0),
			rotKey(.60, sign*.012, 0, 0),
			rotKey(d, 0, 0, 0),
		)
	}
	return animation.Clip{ID: ClipStartle, Duration: d, Loop: false, Tracks: tracks}
}

// quadrupedRestClip: 3.2 s lying loop. The body lowers by the species rest
// drop while the legs fold under it (front forward, hind back). Breathing
// moves the body and head slightly; the folded hooves stay near the ground.
func quadrupedRestClip(m *Model, motion livestockMotion) animation.Clip {
	d := clipLivestockRestDuration
	h := d * .5
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		posRotKey(0, 0, -motion.restDrop, 0, .02, 0, 0),
		posRotKey(h, 0, -motion.restDrop+.012, 0, .028, 0, 0),
		posRotKey(d, 0, -motion.restDrop, 0, .02, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, .07, 0, 0),
		rotKey(h, .11, .02, 0),
		rotKey(d, .07, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, .12, .12, 0),
		rotKey(h, .16, .12, 0),
		rotKey(d, .12, .12, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, .05, 0, .10),
		rotKey(h, .08, 0, .20),
		rotKey(d, .05, 0, .10),
	)
	tracks = addAnimalTrack(tracks, m, PartEarL,
		rotKey(0, 0, 0, .18), rotKey(h, 0, 0, .22), rotKey(d, 0, 0, .18))
	tracks = addAnimalTrack(tracks, m, PartEarR,
		rotKey(0, 0, 0, -.18), rotKey(h, 0, 0, -.22), rotKey(d, 0, 0, -.18))

	// Fold the upper legs; the lower legs counter-rotate so the shins lie
	// nearly horizontal under the body instead of poking through the ground.
	for _, leg := range []struct {
		upper, lower animation.PartID
		upperAngle   float32
		lowerAngle   float32
	}{
		{PartLegFLUpper, PartLegFLLower, motion.foldFront, -motion.foldFront + 1.10},
		{PartLegFRUpper, PartLegFRLower, motion.foldFront, -motion.foldFront + 1.10},
		{PartLegBLUpper, PartLegBLLower, motion.foldBack, -motion.foldBack - 1.10},
		{PartLegBRUpper, PartLegBRLower, motion.foldBack, -motion.foldBack - 1.10},
	} {
		tracks = addAnimalTrack(tracks, m, leg.upper,
			rotKey(0, leg.upperAngle, 0, 0), rotKey(d, leg.upperAngle, 0, 0))
		tracks = addAnimalTrack(tracks, m, leg.lower,
			rotKey(0, leg.lowerAngle, 0, 0), rotKey(d, leg.lowerAngle, 0, 0))
	}
	return animation.Clip{ID: ClipRest, Duration: d, Loop: true, Tracks: tracks}
}

// ---------------------------------------------------------------------------
// Chicken clips.

func chickenClips(m *Model) map[animation.ClipID]animation.Clip {
	return map[animation.ClipID]animation.Clip{
		ClipIdle:    chickenIdleClip(m),
		ClipWalk:    chickenWalkClip(m, chickenWalkRootSpeed),
		ClipPeck:    chickenPeckClip(m),
		ClipStartle: chickenStartleClip(m),
		ClipRest:    chickenRestClip(m),
	}
}

// chickenIdleClip: 2.0 s loop with a small body breath, head turns and tail
// ticks.
func chickenIdleClip(m *Model) animation.Clip {
	d := clipChickenIdleDuration
	q, h, tq := d*.25, d*.5, d*.75
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, 0, 0, 0),
		posRotKey(h, 0, .006, 0, .008, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, 0, 0, 0),
		rotKey(q, .02, .04, 0),
		rotKey(h, .035, 0, 0),
		rotKey(tq, .015, -.04, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, 0, 0, 0),
		rotKey(q, .02, .12, .03),
		rotKey(h, 0, 0, 0),
		rotKey(tq, -.015, -.12, -.03),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartWingL,
		rotKey(0, 0, 0, 0), rotKey(h, 0, 0, .05), rotKey(d, 0, 0, 0))
	tracks = addAnimalTrack(tracks, m, PartWingR,
		rotKey(0, 0, 0, 0), rotKey(h, 0, 0, -.05), rotKey(d, 0, 0, 0))
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(q, 0, 0, .10),
		rotKey(h, .04, 0, 0),
		rotKey(tq, 0, 0, -.10),
		rotKey(d, 0, 0, 0),
	)
	return animation.Clip{ID: ClipIdle, Duration: d, Loop: true, Tracks: tracks}
}

// chickenWalkClip: 0.7 s two-step waddle with the characteristic head pump,
// slight wing balance and a root speed of 0.35 m/s.
func chickenWalkClip(m *Model, speed float32) animation.Clip {
	d := clipChickenWalkDuration
	var tracks []animation.Track
	var body, neck, head, tail, wingL, wingR, legL, legR []poseKey
	for i := 0; i <= 8; i++ {
		t := d * float32(i) / 8
		c := float64(i) / 8
		bob := .012 * (0.5 - 0.5*math.Cos(4*math.Pi*c))
		roll := .035 * math.Sin(2*math.Pi*c)
		body = append(body, posRotKey(t, 0, float32(bob), 0, .07, 0, float32(roll)))
		neck = append(neck, rotKey(t, .10+.12*float32(math.Sin(4*math.Pi*c)), 0, 0))
		head = append(head, rotKey(t, -.14*float32(math.Sin(4*math.Pi*c)), 0, 0))
		tail = append(tail, rotKey(t, .10*float32(math.Sin(4*math.Pi*c)), 0, .06*float32(math.Sin(2*math.Pi*c))))
		wingL = append(wingL, rotKey(t, 0, 0, .10+.05*float32(math.Sin(4*math.Pi*c))))
		wingR = append(wingR, rotKey(t, 0, 0, -.10-.05*float32(math.Sin(4*math.Pi*c))))
	}
	tracks = addAnimalTrack(tracks, m, PartBody, body...)
	tracks = addAnimalTrack(tracks, m, PartNeck, neck...)
	tracks = addAnimalTrack(tracks, m, PartHead, head...)
	tracks = addAnimalTrack(tracks, m, PartTail, tail...)
	tracks = addAnimalTrack(tracks, m, PartWingL, wingL...)
	tracks = addAnimalTrack(tracks, m, PartWingR, wingR...)
	const stride = float32(.48)
	for i := 0; i <= 4; i++ {
		t := d * float32(i) / 4
		u := float64(i) / 4
		left := -stride * float32(math.Cos(2*math.Pi*u))
		right := -stride * float32(math.Cos(2*math.Pi*(u+.5)))
		legL = append(legL, rotKey(t, left, 0, 0))
		legR = append(legR, rotKey(t, right, 0, 0))
	}
	tracks = addAnimalTrack(tracks, m, PartLegL, legL...)
	tracks = addAnimalTrack(tracks, m, PartLegR, legR...)
	return animation.Clip{ID: ClipWalk, Duration: d, Loop: true, RootSpeed: speed, Tracks: tracks}
}

// chickenPeckClip: 1.6 s loop of three quick pecks, a lift and an alert head
// raise before returning to the grazing stance.
func chickenPeckClip(m *Model) animation.Clip {
	d := clipChickenPeckDuration
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		posRotKey(0, 0, -.010, 0, .14, 0, 0),
		posRotKey(.20, 0, -.012, 0, .16, 0, 0),
		posRotKey(.32, 0, -.015, 0, .19, 0, 0),
		posRotKey(.46, 0, -.008, 0, .12, 0, 0),
		posRotKey(.58, 0, -.014, 0, .18, 0, 0),
		posRotKey(.72, 0, -.006, 0, .11, 0, 0),
		posRotKey(.84, 0, -.014, 0, .18, 0, 0),
		posRotKey(1.02, 0, -.005, 0, .10, 0, 0),
		posRotKey(1.26, 0, .006, 0, -.02, 0, 0),
		posRotKey(1.44, 0, .006, 0, -.02, 0, 0),
		posRotKey(d, 0, -.010, 0, .14, 0, 0),
	)
	// Reach forward (+Z) before folding the neck. At contact the combined
	// pitch is body + neck + head + beak ≈ π/2, mapping +Z to −Y. The
	// downward offset puts the tip at ground level for both neck lengths.
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, .45, 0, 0),
		rotKey(.20, .55, 0, 0),
		posRotKey(.32, 0, -.032, .061, 1.56, .06, 0),
		rotKey(.46, .35, 0, 0),
		posRotKey(.58, 0, -.032, .061, 1.56, -.06, 0),
		rotKey(.72, .30, 0, 0),
		posRotKey(.84, 0, -.032, .061, 1.56, .06, 0),
		rotKey(1.02, .25, 0, 0),
		rotKey(1.26, -.25, 0, 0),
		rotKey(1.44, -.22, 0, 0),
		rotKey(d, .45, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, .20, 0, 0),
		rotKey(.20, .28, 0, 0),
		rotKey(.32, -.26, -.05, 0),
		rotKey(.46, .10, 0, 0),
		rotKey(.58, -.26, .05, 0),
		rotKey(.72, .05, 0, 0),
		rotKey(.84, -.26, -.05, 0),
		rotKey(1.02, 0, 0, 0),
		rotKey(1.26, -.22, .10, 0),
		rotKey(1.44, -.20, .08, 0),
		rotKey(d, .20, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartBeak,
		rotKey(0, 0, 0, 0),
		rotKey(.30, .16, 0, 0),
		rotKey(.36, 0, 0, 0),
		rotKey(.56, .16, 0, 0),
		rotKey(.62, 0, 0, 0),
		rotKey(.82, .16, 0, 0),
		rotKey(.88, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartWingL,
		rotKey(0, 0, 0, .10),
		rotKey(.32, 0, 0, .18),
		rotKey(1.02, 0, 0, .12),
		rotKey(1.26, 0, 0, -.35),
		rotKey(1.44, 0, 0, -.30),
		rotKey(d, 0, 0, .10),
	)
	tracks = addAnimalTrack(tracks, m, PartWingR,
		rotKey(0, 0, 0, -.10),
		rotKey(.32, 0, 0, -.18),
		rotKey(1.02, 0, 0, -.12),
		rotKey(1.26, 0, 0, .35),
		rotKey(1.44, 0, 0, .30),
		rotKey(d, 0, 0, -.10),
	)
	// Tail and wattle follow the rhythm with lighter amplitudes.
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, -.04, 0, 0),
		rotKey(.32, .10, 0, 0),
		rotKey(.46, -.02, 0, 0),
		rotKey(.58, .10, 0, 0),
		rotKey(.72, -.02, 0, 0),
		rotKey(.84, .10, 0, 0),
		rotKey(1.02, -.04, 0, 0),
		rotKey(1.26, -.24, 0, 0),
		rotKey(1.44, -.20, 0, 0),
		rotKey(d, -.04, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartWattle,
		rotKey(0, .05, 0, 0),
		rotKey(.32, .22, 0, 0),
		rotKey(.46, -.08, 0, 0),
		rotKey(.58, .22, 0, 0),
		rotKey(.72, -.08, 0, 0),
		rotKey(.84, .22, 0, 0),
		rotKey(1.02, -.04, 0, 0),
		rotKey(1.26, -.18, 0, 0),
		rotKey(1.44, -.14, 0, 0),
		rotKey(d, .05, 0, 0),
	)
	return animation.Clip{ID: ClipPeck, Duration: d, Loop: true, Tracks: tracks}
}

// chickenStartleClip: 0.6 s once clip: crouch, wing-flapping jump, settle to
// the neutral pose.
func chickenStartleClip(m *Model) animation.Clip {
	d := clipChickenStartleDuration
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, 0, 0, 0),
		posRotKey(.08, 0, -.018, 0, .06, 0, 0),
		posRotKey(.18, 0, .030, 0, -.12, 0, 0),
		posRotKey(.34, 0, .024, 0, -.08, 0, 0),
		posRotKey(.48, 0, .005, 0, -.02, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, 0, 0, 0),
		rotKey(.08, .12, 0, 0),
		rotKey(.18, -.35, 0, 0),
		rotKey(.34, -.28, 0, 0),
		rotKey(.48, -.06, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, 0, 0, 0),
		rotKey(.08, .10, 0, 0),
		rotKey(.18, -.22, 0, 0),
		rotKey(.34, -.18, 0, 0),
		rotKey(.48, -.03, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartWingL,
		rotKey(0, 0, 0, 0),
		rotKey(.08, 0, 0, .08),
		rotKey(.18, 0, 0, -1.20),
		rotKey(.34, 0, 0, -1.02),
		rotKey(.48, 0, 0, -.24),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartWingR,
		rotKey(0, 0, 0, 0),
		rotKey(.08, 0, 0, -.08),
		rotKey(.18, 0, 0, 1.20),
		rotKey(.34, 0, 0, 1.02),
		rotKey(.48, 0, 0, .24),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(.08, .08, 0, 0),
		rotKey(.18, -.38, 0, .08),
		rotKey(.34, -.28, 0, -.06),
		rotKey(.48, -.06, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartBeak,
		rotKey(0, 0, 0, 0),
		rotKey(.18, -.12, 0, 0),
		rotKey(.34, .04, 0, 0),
		rotKey(.48, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartWattle,
		rotKey(0, 0, 0, 0),
		rotKey(.08, -.08, 0, 0),
		rotKey(.20, .28, 0, 0),
		rotKey(.36, -.14, 0, 0),
		rotKey(.50, .05, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartComb,
		rotKey(0, 0, 0, 0),
		rotKey(.18, -.16, 0, 0),
		rotKey(.34, .06, 0, 0),
		rotKey(.48, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	return animation.Clip{ID: ClipStartle, Duration: d, Loop: false, Tracks: tracks}
}

// chickenRestClip: 2.6 s squatting loop. The body lowers, legs tuck back and
// the head rests against the breast with slow breathing.
func chickenRestClip(m *Model) animation.Clip {
	d := clipChickenRestDuration
	h := d * .5
	const drop = float32(.075)
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		posRotKey(0, 0, -drop, 0, .04, 0, 0),
		posRotKey(h, 0, -drop+.009, 0, .05, 0, 0),
		posRotKey(d, 0, -drop, 0, .04, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, .12, 0, 0), rotKey(h, .17, 0, 0), rotKey(d, .12, 0, 0))
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, .16, .12, 0), rotKey(h, .21, .12, 0), rotKey(d, .16, .12, 0))
	tracks = addAnimalTrack(tracks, m, PartWingL,
		rotKey(0, 0, 0, .10), rotKey(h, 0, 0, .12), rotKey(d, 0, 0, .10))
	tracks = addAnimalTrack(tracks, m, PartWingR,
		rotKey(0, 0, 0, -.10), rotKey(h, 0, 0, -.12), rotKey(d, 0, 0, -.10))
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, .08, 0, 0), rotKey(h, .10, 0, 0), rotKey(d, .08, 0, 0))
	for _, leg := range []animation.PartID{PartLegL, PartLegR} {
		tracks = addAnimalTrack(tracks, m, leg,
			rotKey(0, 1.30, 0, 0), rotKey(d, 1.30, 0, 0))
	}
	return animation.Clip{ID: ClipRest, Duration: d, Loop: true, Tracks: tracks}
}
