package character

import (
	"math"

	"valleyhaven/internal/animation"
)

// Frozen 0.3.1 prey clip durations and run root speeds (ASSETS §4.7).
const (
	clipRabbitIdleDuration    = float32(2.2)
	clipRabbitStartleDuration = float32(.6)
	clipRabbitRunDuration     = float32(.6)
	clipDeerIdleDuration      = float32(2.4)
	clipDeerStartleDuration   = float32(.7)
	clipDeerRunDuration       = float32(.65)
	clipBoarIdleDuration      = float32(2.3)
	clipBoarStartleDuration   = float32(.6)
	clipBoarRunDuration       = float32(.6)

	rabbitRunRootSpeed = float32(3.20)
	deerRunRootSpeed   = float32(2.80)
	boarRunRootSpeed   = float32(2.40)
)

// preyMotion carries the per-species tuning for the shared idle, startle and
// run clip builders. Durations and run speeds are the frozen ASSETS values.
type preyMotion struct {
	idleDuration    float32
	startleDuration float32
	runDuration     float32
	runSpeed        float32
	idleBreath      float32
	earFlick        float32
	startleCrouch   float32
	startleLeap     float32
	runBounce       float32
	runStride       float32
	hop             bool
}

// preyClips builds the canonical idle → startle → run table for one prey rig.
// Idle and run loop with matching first/last keys; startle is a once clip that
// returns every part to the neutral idle pose at its duration.
func preyClips(m *Model, motion preyMotion) map[animation.ClipID]animation.Clip {
	return map[animation.ClipID]animation.Clip{
		ClipIdle:    preyIdleClip(m, motion),
		ClipStartle: preyStartleClip(m, motion),
		ClipRun:     preyRunClip(m, motion),
	}
}

// preyIdleClip is a breathing loop with independent ear flicks and a tail
// motion. It intentionally uses zero base offsets so startle can settle into
// the exact same pose.
func preyIdleClip(m *Model, mo preyMotion) animation.Clip {
	d := mo.idleDuration
	q, h, tq := d*.25, d*.5, d*.75
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, 0, 0, 0),
		posRotKey(h, 0, mo.idleBreath, 0, .012, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, 0, 0, 0),
		rotKey(q, .020, .020, 0),
		rotKey(h, .030, 0, 0),
		rotKey(tq, .012, -.020, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, 0, 0, 0),
		rotKey(q, .020, .050, 0),
		rotKey(h, 0, 0, .014),
		rotKey(tq, -.014, -.040, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(q, 0, 0, .15),
		rotKey(h, .035, 0, 0),
		rotKey(tq, 0, 0, -.15),
		rotKey(d, 0, 0, 0),
	)
	for _, ear := range []struct {
		part animation.PartID
		side float32
		at   float32
	}{
		{PartEarL, -1, q},
		{PartEarR, 1, tq},
	} {
		flick := ear.at + d*.10
		tracks = addAnimalTrack(tracks, m, ear.part,
			rotKey(0, 0, 0, 0),
			rotKey(ear.at, 0, 0, ear.side*mo.earFlick),
			rotKey(flick, 0, 0, 0),
			rotKey(d, 0, 0, 0),
		)
	}
	return animation.Clip{ID: ClipIdle, Duration: d, Loop: true, Tracks: tracks}
}

// preyStartleClip is a short crouch-and-spring that snaps the head, neck,
// ears and tail up, braces the legs and settles to neutral at the last frame.
func preyStartleClip(m *Model, mo preyMotion) animation.Clip {
	d := mo.startleDuration
	a, b, c, e := d*.18, d*.36, d*.62, d*.82
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody,
		rotKey(0, 0, 0, 0),
		posRotKey(a, 0, -mo.startleCrouch, 0, .070, 0, 0),
		posRotKey(b, 0, mo.startleLeap, 0, -.120, 0, 0),
		posRotKey(c, 0, mo.startleLeap*.25, 0, -.040, 0, 0),
		posRotKey(e, 0, .006, 0, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartNeck,
		rotKey(0, 0, 0, 0),
		rotKey(a, .080, 0, 0),
		rotKey(b, -.300, 0, 0),
		rotKey(c, -.090, 0, 0),
		rotKey(e, -.010, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartHead,
		rotKey(0, 0, 0, 0),
		rotKey(a, .080, 0, 0),
		rotKey(b, -.260, 0, 0),
		rotKey(c, -.070, 0, 0),
		rotKey(e, .010, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartTail,
		rotKey(0, 0, 0, 0),
		rotKey(a, -.080, 0, 0),
		rotKey(b, .500, 0, .120),
		rotKey(c, .200, 0, -.060),
		rotKey(e, .020, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartEarL,
		rotKey(0, 0, 0, 0),
		rotKey(a, .180, 0, mo.earFlick),
		rotKey(b, -.120, 0, -mo.earFlick*.50),
		rotKey(c, .020, 0, 0),
		rotKey(e, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	tracks = addAnimalTrack(tracks, m, PartEarR,
		rotKey(0, 0, 0, 0),
		rotKey(a, .180, 0, -mo.earFlick),
		rotKey(b, -.120, 0, mo.earFlick*.50),
		rotKey(c, .020, 0, 0),
		rotKey(e, 0, 0, 0),
		rotKey(d, 0, 0, 0),
	)
	for _, leg := range []struct {
		part animation.PartID
		sign float32
	}{
		{PartLegFL, -.16}, {PartLegFR, -.16},
		{PartLegBL, .22}, {PartLegBR, .22},
	} {
		sign := leg.sign
		tracks = addAnimalTrack(tracks, m, leg.part,
			rotKey(0, 0, 0, 0),
			rotKey(a, sign*.50, 0, 0),
			rotKey(b, -sign*.80, 0, 0),
			rotKey(c, sign*.25, 0, 0),
			rotKey(e, 0, 0, 0),
			rotKey(d, 0, 0, 0),
		)
	}
	return animation.Clip{ID: ClipStartle, Duration: d, Loop: false, Tracks: tracks}
}

// preyRunClip is the looping movement clip. Rabbits bounce twice per loop with
// opposite front/hind leg reach (a bounding hop); deer and boar use a single
// canter stride. The root displacement speed is recorded on the clip and the
// actor itself stays at the origin so preview translation remains optional.
func preyRunClip(m *Model, mo preyMotion) animation.Clip {
	d := mo.runDuration
	const steps = 8
	var body, neck, head, tail, earL, earR []poseKey
	legs := map[animation.PartID][]poseKey{}
	for _, part := range []animation.PartID{PartLegFL, PartLegFR, PartLegBL, PartLegBR} {
		legs[part] = make([]poseKey, 0, steps+1)
	}
	for i := 0; i <= steps; i++ {
		t := d * float32(i) / steps
		c := float64(i) / steps
		bounce, pitch := 0.0, 0.0
		front, back := 0.0, 0.0
		if mo.hop {
			bounce = .5 - .5*math.Cos(4*math.Pi*c)
			pitch = .070 * math.Sin(4*math.Pi*c)
			front = -float64(mo.runStride) * math.Sin(4*math.Pi*c)
			back = float64(mo.runStride) * math.Sin(4*math.Pi*c)
		} else {
			bounce = .5 - .5*math.Cos(2*math.Pi*c)
			pitch = .035 * math.Sin(2*math.Pi*c)
			front = -float64(mo.runStride) * math.Sin(2*math.Pi*c)
			back = float64(mo.runStride) * math.Sin(2*math.Pi*c)
		}
		body = append(body, posRotKey(t, 0, mo.runBounce*float32(bounce), 0, float32(pitch), 0, 0))
		neck = append(neck, rotKey(t, .030*float32(math.Sin(2*math.Pi*c)), 0, 0))
		head = append(head, rotKey(t, .040*float32(math.Sin(4*math.Pi*c+math.Pi)), 0, 0))
		tail = append(tail, rotKey(t, .10+.08*float32(math.Sin(2*math.Pi*c)), 0, 0))
		earL = append(earL, rotKey(t, .12+.05*float32(math.Sin(4*math.Pi*c)), 0, -.05*float32(math.Sin(2*math.Pi*c))))
		earR = append(earR, rotKey(t, .12+.05*float32(math.Sin(4*math.Pi*c)), 0, .05*float32(math.Sin(2*math.Pi*c))))
		for _, part := range []animation.PartID{PartLegFL, PartLegFR} {
			legs[part] = append(legs[part], rotKey(t, float32(front), 0, 0))
		}
		for _, part := range []animation.PartID{PartLegBL, PartLegBR} {
			legs[part] = append(legs[part], rotKey(t, float32(back), 0, 0))
		}
	}
	var tracks []animation.Track
	tracks = addAnimalTrack(tracks, m, PartBody, body...)
	tracks = addAnimalTrack(tracks, m, PartNeck, neck...)
	tracks = addAnimalTrack(tracks, m, PartHead, head...)
	tracks = addAnimalTrack(tracks, m, PartTail, tail...)
	tracks = addAnimalTrack(tracks, m, PartEarL, earL...)
	tracks = addAnimalTrack(tracks, m, PartEarR, earR...)
	for _, part := range []animation.PartID{PartLegFL, PartLegFR, PartLegBL, PartLegBR} {
		tracks = addAnimalTrack(tracks, m, part, legs[part]...)
	}
	return animation.Clip{ID: ClipRun, Duration: d, Loop: true, RootSpeed: mo.runSpeed, Tracks: tracks}
}
