package app

import (
	"log"
	"math"
	"strconv"
	"time"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func (a *valleyApp) isTimePlaying() bool {
	if a.timePlaying != nil {
		return a.timePlaying.GetUntracked()
	}
	return a.timePlayingDefault
}

// isTimePlayingReactive is isTimePlaying for StyleFunc/LabelFunc/Dynamic
// builders, subscribing them to play/pause changes.
func (a *valleyApp) isTimePlayingReactive() bool {
	if a.timePlaying != nil {
		return a.timePlaying.Get()
	}
	return a.timePlayingDefault
}

// advanceTime moves the day/night clock when playback is enabled and bumps
// the HUD tick only when the displayed clock minute changes.
func (a *valleyApp) advanceTime(dt time.Duration) {
	if !a.isTimePlaying() || dt <= 0 {
		return
	}
	a.timeOfDay = float32(math.Mod(float64(a.timeOfDay+float32(dt.Seconds())/environment.DayLengthSeconds), 1))
	minute := int(a.timeOfDay * 24 * 60)
	if minute != a.lastTimeMinute {
		a.lastTimeMinute = minute
		if a.timeTick != nil {
			a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
		}
	}
}

// observeFrameTime accumulates real frame durations and refreshes the displayed
// FPS once per elapsed second.
func (a *valleyApp) observeFrameTime(dt time.Duration) {
	if dt <= 0 {
		return
	}
	if dt > time.Second {
		dt = time.Second
	}
	a.fpsFrames++
	a.fpsElapsed += dt
	if a.fpsElapsed < time.Second {
		return
	}
	fps := int(math.Round(float64(a.fpsFrames) / a.fpsElapsed.Seconds()))
	if fps < 0 {
		fps = 0
	}
	if fps > 9999 {
		fps = 9999
	}
	a.fpsValue = fps
	a.fpsFrames = 0
	a.fpsElapsed = 0
	// Lightweight once-per-second runtime log: last completed frame's FPS and
	// submitted draw calls/triangles. FrameWork only reads three atomics.
	drawCalls, triangles, _ := a.render.FrameWork()
	log.Printf("fps=%d triangles=%d drawcalls=%d", fps, triangles, drawCalls)
	if a.fpsTick != nil {
		a.fpsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) toggleTimePlay() {
	if a.timePlaying != nil {
		a.timePlaying.Update(func(v bool) bool { return !v })
	} else {
		a.timePlayingDefault = !a.timePlayingDefault
	}
	if a.timeTick != nil {
		a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.isTimePlaying() {
		log.Printf("time control clicked: play playing=true time=%s", environment.FormatClock(a.timeOfDay))
	} else {
		log.Printf("time control clicked: pause playing=false time=%s", environment.FormatClock(a.timeOfDay))
	}
	a.touchSave()
}

func seasonName(season int) string {
	switch season {
	case mapgen.SeasonSpring:
		return "spring"
	case mapgen.SeasonSummer:
		return "summer"
	case mapgen.SeasonEarly:
		return "early-autumn"
	case mapgen.SeasonLate:
		return "late-autumn"
	case mapgen.SeasonEarlyWinter:
		return "early-winter"
	case mapgen.SeasonDeepWinter:
		return "deep-winter"
	default:
		return strconv.Itoa(season)
	}
}

func (a *valleyApp) advanceSeasonTransition() {
	if !a.transitioning || a.seasonPending {
		return
	}
	if a.elapsed-a.transitionStart >= seasonTransitionTime {
		a.finishSeasonTransition("")
	}
}

func (a *valleyApp) finishSeasonTransition(suffix string) {
	if !a.transitioning {
		return
	}
	transition := a.elapsed - a.transitionStart
	total := time.Since(a.transitionWall)
	a.transitioning = false
	a.seasonPending = false
	tag := ""
	if suffix != "" {
		tag = " (" + suffix + ")"
	}
	log.Printf("season switch %s -> %s: generate=%s transition=%s total=%s%s",
		seasonName(a.transitionFrom), seasonName(a.transitionTo),
		a.transitionGenTime.Round(time.Millisecond), transition.Round(time.Millisecond), total.Round(time.Millisecond), tag)
}

func (a *valleyApp) seasonFade() float32 {
	if !a.transitioning || a.seasonPending {
		return 1
	}
	t := float32((a.elapsed - a.transitionStart).Seconds() / seasonTransitionTime.Seconds())
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}
