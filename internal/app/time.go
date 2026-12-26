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

// minuteOfTimeOfDay rounds a 0..1 time-of-day fraction to the nearest integer
// clock minute, so parsing HH:MM cannot drift from float32 round-trips.
func minuteOfTimeOfDay(tod float32) int {
	m := int(math.Round(float64(tod) * float64(environment.MinutesPerDay)))
	m %= environment.MinutesPerDay
	if m < 0 {
		m += environment.MinutesPerDay
	}
	return m
}

// activeClockSession reports whether the current map is an active session
// whose world clock may advance (not the title backdrop or loading wait).
func (a *valleyApp) activeClockSession() bool {
	return a.mapData != nil && !a.loadingActive && !a.onTitleScreen()
}

// refreshTimeTick re-renders clock-dependent HUD state after loads, jumps or
// season changes even while playback is paused.
func (a *valleyApp) refreshTimeTick() {
	a.lastTimeMinute = a.clock.MinuteOfDay()
	if a.timeTick != nil {
		a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// advanceTime advances world time only for an active, playing session and
// bumps the HUD tick once per displayed integer minute. Animation time follows
// real playback time so pausing freezes water/wind; camera input still works.
func (a *valleyApp) advanceTime(dt time.Duration) {
	if dt <= 0 || !a.isTimePlaying() {
		return
	}
	a.animationTime += dt
	if !a.activeClockSession() || a.timeScrubbing {
		return
	}
	day := a.clock.DayIndex()
	a.clock.Advance(dt)
	if a.clock.DayIndex() != day && !a.saveDirty {
		// Natural midnight rollover marks one debounced autosave without
		// resetting a pending debounce from an earlier change.
		a.touchSave()
	}
	if minute := a.clock.MinuteOfDay(); minute != a.lastTimeMinute {
		a.lastTimeMinute = minute
		if a.timeTick != nil {
			a.timeTick.Update(func(n uint64) uint64 { return n + 1 })
		}
	}
}

// timeScrubAllowed reports whether sandbox time scrubbing is permitted.
// Regular games keep the time bar read-only even if a callback is invoked.
func (a *valleyApp) timeScrubAllowed() bool {
	return a.mode == modeSandbox && !a.loadingActive && !a.onTitleScreen()
}

func (a *valleyApp) beginTimeScrub() {
	if !a.timeScrubAllowed() {
		return
	}
	if !a.timeScrubbing {
		a.timeScrubbing = true
		a.timeScrubDirty = false
	}
}

func (a *valleyApp) endTimeScrub() {
	if !a.timeScrubbing && !a.timeScrubDirty {
		return
	}
	a.timeScrubbing = false
	if a.timeScrubDirty {
		a.timeScrubDirty = false
		a.touchSave()
	}
	a.refreshTimeTick()
}

// setTimeMinute jumps the sandbox clock to an integer minute of the current
// day (0..1439), preserving the day index. Calls during a drag are batched
// into one autosave on EndTimeScrub; a direct call marks save once.
func (a *valleyApp) setTimeMinute(minute int) {
	if !a.timeScrubAllowed() {
		return
	}
	if minute < 0 {
		minute = 0
	} else if minute >= environment.MinutesPerDay {
		minute = environment.MinutesPerDay - 1
	}
	targetUS := a.clock.DayIndex()*environment.MicrosecondsPerDay + int64(minute)*environment.MicrosecondsPerMinute
	if targetUS == a.clock.Microseconds() {
		return
	}
	a.clock.SetMinute(minute)
	a.refreshTimeTick()
	if a.timeScrubbing {
		a.timeScrubDirty = true
	} else {
		a.touchSave()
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
		log.Printf("time control clicked: play playing=true time=%s", a.clock.ClockString())
	} else {
		log.Printf("time control clicked: pause playing=false time=%s", a.clock.ClockString())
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
