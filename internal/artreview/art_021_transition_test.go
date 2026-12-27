package artreview

import (
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
)

// TestWeatherTransitionReviewCheck runs the 0.2.1 transition review on the
// fixed art-village scene: auto weather, clock positioned to the seed's first
// dry -> cloudy/overcast segment start, then ~16 real seconds of normal 1x
// playback (one game hour = 15 s transition) with a paused span mid-way.
// Set VALLEYHAVEN_WEATHER_CHECK=1 to run. No frames are written unless the
// check fails.
func TestWeatherTransitionReviewCheck(t *testing.T) {
	if os.Getenv("VALLEYHAVEN_WEATHER_CHECK") == "" {
		t.Skip("set VALLEYHAVEN_WEATHER_CHECK=1 to run the weather transition review")
	}
	LockEnv(t, filepath.Join(t.TempDir(), "weather-transition.png"))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("weather transition scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if a.TimePlayingDefault() {
		t.Fatal("weather transition fixture should start paused")
	}
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	app.Advance(120 * time.Millisecond)
	revBefore := a.MapRev()

	season := terrain.Season
	segs := environment.WeatherSegments(terrain.Seed, 0, 2*environment.MicrosecondsPerDay, season)
	var startUS int64
	var from, to environment.WeatherKind
	for i := 1; i < len(segs); i++ {
		prev, next := segs[i-1].Kind, segs[i].Kind
		if (prev == environment.WeatherClear || prev == environment.WeatherFair) &&
			(next == environment.WeatherCloudy || next == environment.WeatherOvercast) {
			startUS, from, to = segs[i].StartUS, prev, next
			break
		}
	}
	if startUS == 0 {
		t.Fatal("no dry -> cloudy transition found for the fixed scene")
	}
	// Start one game minute before the anchor and return to automatic weather.
	a.SetClockMicroseconds(startUS - environment.MicrosecondsPerMinute)
	app.Post(func() {
		if !a.IsTimePlaying() {
			a.ToggleTimePlay()
		}
	})
	app.Advance(16 * time.Millisecond)
	playing := true
	if _, manual := a.WeatherSelection(); manual {
		t.Fatal("transition review should be on automatic weather")
	}

	lightAt := func(us int64) (environment.WeatherState, environment.DayLighting) {
		w := environment.WeatherAt(terrain.Seed, us, season)
		return w, environment.ApplyWeather(environment.LightingAt(environment.DayFraction(us), season), w)
	}
	var maxCloud, maxFog, maxSun, maxAmb, maxSky, maxShadow float32
	prevW, prevL := lightAt(a.ClockMicroseconds())
	abs := func(v float32) float32 {
		if v < 0 {
			return -v
		}
		return v
	}
	paused := false
	pauseChecked := false
	iconResume := environment.WeatherClear
	var playTime time.Duration
	step := 16 * time.Millisecond
	for i := 0; i < 1400 && playTime < 16*time.Second; i++ {
		app.Advance(step)
		if playing {
			playTime += step
		}
		us := a.ClockMicroseconds()
		w, l := lightAt(us)
		maxCloud = maxF32(maxCloud, abs(w.Cloud-prevW.Cloud))
		maxFog = maxF32(maxFog, abs(w.Fog-prevW.Fog))
		maxSun = maxF32(maxSun, abs(l.SunIntensity-prevL.SunIntensity))
		maxShadow = maxF32(maxShadow, abs(l.DayShadow-prevL.DayShadow))
		for c := 0; c < 3; c++ {
			maxAmb = maxF32(maxAmb, abs(l.Ambient[c]-prevL.Ambient[c]))
			maxSky = maxF32(maxSky, abs(l.Sky[c]-prevL.Sky[c]))
		}
		prevW, prevL = w, l

		if !paused && !pauseChecked && us >= startUS+30*environment.MicrosecondsPerMinute {
			app.Post(func() { a.ToggleTimePlay() })
			app.Advance(16 * time.Millisecond)
			playing = false
			paused = true
			pauseUS := a.ClockMicroseconds()
			pauseState := a.WeatherState()
			pauseIcon := pauseState.IconKind()
			for j := 0; j < 60; j++ {
				app.Advance(16 * time.Millisecond)
			}
			if a.ClockMicroseconds() != pauseUS || a.WeatherState() != pauseState || a.WeatherState().IconKind() != pauseIcon {
				t.Fatalf("paused transition did not freeze: us %d->%d state %+v->%+v",
					pauseUS, a.ClockMicroseconds(), pauseState, a.WeatherState())
			}
			app.Post(func() { a.ToggleTimePlay() })
			app.Advance(16 * time.Millisecond)
			playing = true
			paused = false
			pauseChecked = true
			iconResume = a.WeatherState().IconKind()
			sample := environment.WeatherAt(terrain.Seed, a.ClockMicroseconds(), season)
			if iconResume != sample.IconKind() {
				t.Fatalf("icon after resume = %s, want auto icon %s", iconResume, sample.IconKind())
			}
		}
		if pauseChecked && !paused && us >= startUS+weatherReviewHourUS()+20*environment.MicrosecondsPerMinute {
			break
		}
	}
	if !pauseChecked {
		t.Fatal("never reached mid-transition pause point")
	}
	endUS := a.ClockMicroseconds()
	if endUS < startUS+weatherReviewHourUS() {
		t.Fatalf("playback ended before transition completion: %d < %d+1h", endUS, startUS)
	}
	endState := a.WeatherState()
	if endState.Kind != to || endState.Progress < 1 {
		t.Fatalf("end state = %+v, want settled %s", endState, to)
	}
	if endState.IconKind() != to {
		t.Fatalf("end icon = %s, want %s", endState.IconKind(), to)
	}
	if a.MapRev() != revBefore {
		t.Fatalf("weather transition changed map revision: %d -> %d", revBefore, a.MapRev())
	}
	if maxCloud > 0.10 || maxFog > 0.06 || maxSun > 0.07 || maxAmb > 0.025 || maxSky > 0.035 || maxShadow > 0.07 {
		t.Fatalf("weather lighting jumped per frame: cloud=%.3f fog=%.3f sun=%.3f amb=%.3f sky=%.3f shadow=%.3f",
			maxCloud, maxFog, maxSun, maxAmb, maxSky, maxShadow)
	}
	log.Printf("WEATHER_TRANSITION_CHECK seed=%d season=%d transition=%s->%s start=%d play=%s endIcon=%s resumeIcon=%s maxDelta cloud=%.3f fog=%.3f sun=%.4f amb=%.4f sky=%.4f shadow=%.4f mapRev=%d unchanged=true",
		terrain.Seed, season, from, to, startUS, playTime.Round(time.Millisecond), endState.IconKind(), iconResume,
		maxCloud, maxFog, maxSun, maxAmb, maxSky, maxShadow, a.MapRev())
}

func weatherReviewHourUS() int64 { return 60 * environment.MicrosecondsPerMinute }

func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
