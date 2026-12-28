package app

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func weatherTestApp(mode gameMode, seed uint64, season int) *valleyApp {
	p := mapgen.Params{Seed: seed, Season: season}.Normalize()
	return &valleyApp{
		mode:    mode,
		params:  p,
		mapData: &mapgen.Map{Params: p},
		clock:   functionalClock(seed),
	}
}

func functionalClock(seed uint64) environment.Clock {
	c := environment.NewClock(environment.DefaultDayLength)
	c.SetMicroseconds(int64(10*60+5) * environment.MicrosecondsPerMinute)
	return c
}

func testWeatherPriorityEnvManualAuto(t *testing.T) {
	t.Setenv("VALLEYHAVEN_WEATHER", "overcast")
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	a.parseWeatherOverrideEnv()
	if !a.weatherEnvSet || a.weatherEnvKind != environment.WeatherOvercast {
		t.Fatalf("env weather parse = set:%v kind:%s", a.weatherEnvSet, a.weatherEnvKind)
	}
	if got := a.currentWeatherState(); got.Kind != environment.WeatherOvercast || got != environment.WeatherLocked(environment.WeatherOvercast) {
		t.Fatalf("env override state = %+v, want overcast", got)
	}
	// Sandbox hand selection is stored but the developer env override wins.
	if !a.setWeather(environment.WeatherClear, false) {
		t.Fatal("sandbox manual selection was rejected")
	}
	if got := a.currentWeatherState(); got.Kind != environment.WeatherOvercast {
		t.Fatalf("env override did not beat manual selection: %+v", got)
	}
	if kind, manual := a.weatherSelection(); !manual || kind != environment.WeatherClear {
		t.Fatalf("manual selection state = %v/%v, want clear manual", kind, manual)
	}
	// Without the dev override the manual selection wins over the timeline.
	a.weatherEnvSet = false
	if got := a.currentWeatherState(); got != environment.WeatherLocked(environment.WeatherClear) {
		t.Fatalf("manual selection state = %+v, want locked clear", got)
	}
	// Auto returns to the deterministic timeline immediately at the current
	// world time, and tracks the clock without saving a weather enum.
	if !a.setWeather(0, true) {
		t.Fatal("auto weather selection was rejected")
	}
	if _, manual := a.weatherSelection(); manual {
		t.Fatal("auto selection left manual weather set")
	}
	us := a.clock.Microseconds()
	season := a.displayedWeatherSeason()
	if got, want := a.currentWeatherState(), environment.WeatherAt(427, us, season); got != want {
		t.Fatalf("auto weather = %+v, want timeline %+v", got, want)
	}
	a.clock.SetMicroseconds(us + 5*time.Hour.Microseconds())
	if got, want := a.currentWeatherState(), environment.WeatherAt(427, us+5*time.Hour.Microseconds(), season); got != want {
		t.Fatalf("auto weather after time jump = %+v, want timeline %+v", got, want)
	}
}

func testWeatherInvalidEnvFallsBackToAuto(t *testing.T) {
	t.Setenv("VALLEYHAVEN_WEATHER", "blizzard")
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	a.parseWeatherOverrideEnv()
	if a.weatherEnvSet {
		t.Fatalf("invalid weather env set override: %s", a.weatherEnvKind)
	}
	if got, want := a.currentWeatherState(), environment.WeatherAt(427, a.clock.Microseconds(), mapgen.SeasonSpring); got != want {
		t.Fatalf("invalid env did not fall back to auto: %+v vs %+v", got, want)
	}
}

func testWeatherManualWinterSnowClearedOutsideWinter(t *testing.T) {
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonEarlyWinter)
	if !a.setWeather(environment.WeatherHeavySnow, false) {
		t.Fatal("winter snow selection rejected")
	}
	if got := a.currentWeatherState(); got.Kind != environment.WeatherHeavySnow || got.PrecipIntensity <= 0 {
		t.Fatalf("winter snow state = %+v", got)
	}
	// Leaving winter clears the snow hand-lock and rejects snow once the
	// spring map is the displayed season.
	a.setParam(func(p *mapgen.Params) { p.Season = mapgen.SeasonSpring })
	if _, manual := a.weatherSelection(); manual {
		t.Fatal("snow hand-lock survived leaving winter")
	}
	a.mapData.Params.Season = mapgen.SeasonSpring
	if a.setWeather(environment.WeatherLightSnow, false) {
		t.Fatal("snow selection accepted in spring")
	}
	if got := a.currentWeatherState(); got.Precip == environment.PrecipitationSnow || got.Kind == environment.WeatherLightSnow || got.Kind == environment.WeatherHeavySnow {
		t.Fatalf("spring auto state produced snow: %+v", got)
	}
}

func testWeatherFormalGameReadOnly(t *testing.T) {
	a := weatherTestApp(modeGame, 427, mapgen.SeasonSpring)
	before := a.currentWeatherState()
	for _, kind := range []environment.WeatherKind{environment.WeatherClear, environment.WeatherCloudy, environment.WeatherOvercast} {
		if a.setWeather(kind, false) {
			t.Fatalf("formal game accepted manual weather %s", kind)
		}
	}
	if a.setWeather(0, true) {
		t.Fatal("formal game accepted auto weather callback")
	}
	if got := a.currentWeatherState(); got != before {
		t.Fatalf("formal game weather changed: %+v -> %+v", before, got)
	}
}

func TestWeatherSandboxSwitchPauseAndMapRevision(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_WEATHER", "")
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	t.Setenv("VALLEYHAVEN_SEASON", "4")
	app, a := startValleyWithArgs(t, []string{"--sandbox=427"}, nsgotest.Size(1100, 720))
	if a.isTimePlaying() {
		t.Fatal("sandbox weather test should start paused")
	}
	mapBefore := a.mapData
	revBefore := a.mapRev
	clockBefore := a.clock.Microseconds()
	app.Find("id:weather-button")
	app.Find("id:weather-icon")
	pausedTick := a.timeTick.GetUntracked()

	pick := func(id string) {
		app.Press("id:weather-button")
		app.Advance(32 * time.Millisecond)
		app.Press("id:" + id)
		app.Advance(32 * time.Millisecond)
	}
	pick("weather-cloudy")
	if kind, manual := a.weatherSelection(); !manual || kind != environment.WeatherCloudy {
		t.Fatalf("manual pick = %v/%v, want cloudy manual", kind, manual)
	}
	if got := a.currentWeatherState(); got.Kind != environment.WeatherCloudy || got.Cloud <= 0.5 {
		t.Fatalf("cloudy weather state = %+v", got)
	}
	if a.timeTick.GetUntracked() <= pausedTick {
		t.Fatal("paused manual weather pick did not refresh the HUD tick")
	}
	if a.isTimePlaying() {
		t.Fatal("weather pick changed paused state")
	}
	if a.clock.Microseconds() != clockBefore {
		t.Fatalf("paused weather pick moved world clock: %d -> %d", clockBefore, a.clock.Microseconds())
	}
	if a.mapData != mapBefore || a.mapRev != revBefore {
		t.Fatalf("weather pick changed map: rev %d -> %d", revBefore, a.mapRev)
	}

	pick("weather-overcast")
	if kind, manual := a.weatherSelection(); !manual || kind != environment.WeatherOvercast {
		t.Fatalf("second pick = %v/%v, want overcast manual", kind, manual)
	}
	pick("weather-auto")
	if _, manual := a.weatherSelection(); manual {
		t.Fatal("auto pick did not clear manual weather")
	}
	if got, want := a.currentWeatherState(), environment.WeatherAt(427, a.clock.Microseconds(), a.displayedWeatherSeason()); got != want {
		t.Fatalf("auto pick state = %+v, want timeline %+v", got, want)
	}
	if a.mapData != mapBefore || a.mapRev != revBefore {
		t.Fatalf("auto weather pick changed map: rev %d -> %d", revBefore, a.mapRev)
	}
}

func TestWeatherTransitionPlaybackPauseAutoAndMapStable(t *testing.T) {
	disableRender(t)
	t.Setenv("VALLEYHAVEN_WEATHER", "")
	t.Setenv("VALLEYHAVEN_TIME", "10:05")
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "1")
	t.Setenv("VALLEYHAVEN_SEASON", "4")
	app, a := startValleyWithArgs(t, []string{"--sandbox=427"}, nsgotest.Size(1100, 720))
	if !a.isTimePlaying() {
		t.Fatal("sandbox transition check should start playing")
	}
	if a.mapData == nil || a.mapData.Params.Seed != 427 || a.mapData.Params.Season != mapgen.SeasonSpring {
		t.Fatalf("unexpected scene map: seed=%d season=%d", a.params.Seed, a.params.Season)
	}
	mapBefore := a.mapData
	revBefore := a.mapRev
	season := mapgen.SeasonSpring
	// Locate the seed's first dry -> cloudy/overcast transition in spring.
	var startUS int64
	var fromKind, toKind environment.WeatherKind
	segs := environment.WeatherSegments(427, 0, 2*environment.MicrosecondsPerDay, season)
	for i := 1; i < len(segs); i++ {
		prev, next := segs[i-1].Kind, segs[i].Kind
		dry := prev == environment.WeatherClear || prev == environment.WeatherFair
		cloudy := next == environment.WeatherCloudy || next == environment.WeatherOvercast
		if dry && cloudy {
			startUS, fromKind, toKind = segs[i].StartUS, prev, next
			break
		}
	}
	if startUS == 0 {
		t.Fatal("no dry -> cloudy transition found for seed 427 spring")
	}
	// Start 1 game minute before the anchor so the full 15 s (one game hour)
	// transition plays naturally at 1x.
	a.clock.SetMicroseconds(startUS - environment.MicrosecondsPerMinute)
	a.refreshTimeTick()
	app.Advance(16 * time.Millisecond)
	if _, manual := a.weatherSelection(); manual {
		t.Fatal("transition check should be on automatic weather")
	}
	if got := a.currentWeatherState().IconKind(); got != fromKind && !(fromKind == environment.WeatherFair && got == environment.WeatherClear) {
		t.Fatalf("pre-transition icon = %s, want dry %s-ish", got, fromKind)
	}
	lightAt := func(us int64) (environment.WeatherState, environment.DayLighting) {
		w := environment.WeatherAt(427, us, season)
		return w, environment.ApplyWeather(environment.LightingAt(environment.DayFraction(us), season), w)
	}
	var maxCloud, maxFog, maxSun, maxAmb, maxSky, maxShadow float32
	prevW, prevL := lightAt(a.clock.Microseconds())
	paused := false
	pauseChecked := false
	iconAfterResume := environment.WeatherClear
	var playTime time.Duration
	step := 16 * time.Millisecond
	for i := 0; i < 1400 && playTime < 16*time.Second; i++ {
		app.Advance(step)
		if a.isTimePlaying() {
			playTime += step
		}
		usAfter := a.clock.Microseconds()
		wAfter, lAfter := lightAt(usAfter)
		maxCloud = maxF32(maxCloud, absF32Weather(wAfter.Cloud-prevW.Cloud))
		maxFog = maxF32(maxFog, absF32Weather(wAfter.Fog-prevW.Fog))
		maxSun = maxF32(maxSun, absF32Weather(lAfter.SunIntensity-prevL.SunIntensity))
		for c := 0; c < 3; c++ {
			maxAmb = maxF32(maxAmb, absF32Weather(lAfter.Ambient[c]-prevL.Ambient[c]))
			maxSky = maxF32(maxSky, absF32Weather(lAfter.Sky[c]-prevL.Sky[c]))
		}
		maxShadow = maxF32(maxShadow, absF32Weather(lAfter.DayShadow-prevL.DayShadow))
		prevW, prevL = wAfter, lAfter

		// Pause in the middle of the transition; world time, weather values
		// and icon must freeze, then resume consistently.
		if !paused && !pauseChecked && usAfter >= startUS+30*environment.MicrosecondsPerMinute {
			app.Press("id:toggle-time-play")
			app.Advance(16 * time.Millisecond)
			if a.isTimePlaying() {
				t.Fatal("pause toggle did not pause during weather transition")
			}
			paused = true
			pauseUS := a.clock.Microseconds()
			pauseState := a.currentWeatherState()
			pauseIcon := pauseState.IconKind()
			tickBefore := a.timeTick.GetUntracked()
			app.Advance(1500 * time.Millisecond)
			if a.clock.Microseconds() != pauseUS || a.currentWeatherState() != pauseState ||
				a.currentWeatherState().IconKind() != pauseIcon {
				t.Fatalf("paused weather transition did not freeze: us %d->%d state %+v->%+v",
					pauseUS, a.clock.Microseconds(), pauseState, a.currentWeatherState())
			}
			if a.timeTick.GetUntracked() != tickBefore {
				t.Fatal("paused weather transition advanced HUD tick")
			}
			app.Press("id:toggle-time-play")
			app.Advance(16 * time.Millisecond)
			if !a.isTimePlaying() {
				t.Fatal("resume toggle did not resume after pausing transition")
			}
			paused = false
			pauseChecked = true
			iconAfterResume = a.currentWeatherState().IconKind()
			if iconAfterResume != environment.WeatherAt(427, a.clock.Microseconds(), season).IconKind() {
				t.Fatalf("icon after resume = %s, want auto state", iconAfterResume)
			}
		}
		if pauseChecked && !paused && usAfter >= startUS+environment.MicrosecondsPerMinute*60+20*environment.MicrosecondsPerMinute {
			break
		}
	}
	if !pauseChecked {
		t.Fatal("transition loop never reached mid-transition pause point")
	}
	finalUS := a.clock.Microseconds()
	if finalUS < startUS+weatherHourUS() {
		t.Fatalf("transition playback ended early: %d < %d+1h", finalUS, startUS)
	}
	endState := a.currentWeatherState()
	if endState.Kind != toKind || endState.Progress < 1 {
		t.Fatalf("end state = %+v, want settled %s", endState, toKind)
	}
	if endState.IconKind() != toKind {
		t.Fatalf("end icon = %s, want %s", endState.IconKind(), toKind)
	}
	if a.mapData != mapBefore || a.mapRev != revBefore {
		t.Fatalf("weather transition changed map: rev %d->%d", revBefore, a.mapRev)
	}
	if got := a.currentWeatherState().IconKind(); got != endState.IconKind() {
		t.Fatalf("HUD weather snapshot icon = %s, renderer/auto state icon = %s", got, endState.IconKind())
	}
	// Continuity bounds per 16 ms frame (roughly 1/15 of the transition).
	if maxCloud > 0.10 || maxFog > 0.06 || maxSun > 0.055 || maxAmb > 0.02 || maxSky > 0.03 || maxShadow > 0.06 {
		t.Fatalf("weather lighting jumped per frame: cloud=%.3f fog=%.3f sun=%.3f amb=%.3f sky=%.3f shadow=%.3f",
			maxCloud, maxFog, maxSun, maxAmb, maxSky, maxShadow)
	}
	t.Logf("weather transition check: %s -> %s start=%d final=%d play=%s maxDelta cloud=%.3f fog=%.3f sun=%.4f amb=%.4f sky=%.4f shadow=%.4f resumeIcon=%s endIcon=%s mapRev=%d",
		fromKind, toKind, startUS, finalUS, playTime.Round(time.Millisecond),
		maxCloud, maxFog, maxSun, maxAmb, maxSky, maxShadow, iconAfterResume, endState.IconKind(), a.mapRev)
}

func weatherHourUS() int64 { return environment.MicrosecondsPerMinute * 60 }

func absF32Weather(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func TestWeatherSurfaceManualSnapshotAndAutoReset(t *testing.T) {
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	startUS := int64(11 * 60 * environment.MicrosecondsPerMinute)
	a.clock.SetMicroseconds(startUS)
	base := environment.SurfaceAt(427, startUS, mapgen.SeasonSpring)
	a.weatherManualSet = false
	if got := a.currentSurfaceState(); got != base {
		t.Fatalf("auto surface = %+v, want %+v", got, base)
	}
	if !a.setWeather(environment.WeatherLightRain, false) {
		t.Fatal("light rain selection rejected")
	}
	snap := a.manualSurfaceSnapshot()
	if snap.Kind != environment.WeatherLightRain || snap.StartUS != startUS || snap.Wetness != base.Wetness || snap.FreshSnow != base.FreshSnow {
		t.Fatalf("manual snapshot = %+v, want origin %d wet %.3f", snap, startUS, base.Wetness)
	}
	// Pausing does not accumulate; the surface stays at the origin value.
	if got := a.currentSurfaceState(); got.Wetness != base.Wetness {
		t.Fatalf("surface moved while paused: %+v -> %.3f", base, got.Wetness)
	}
	// One game hour later the wetness is halfway from the recorded origin to
	// the selected light-rain target (0.38).
	a.clock.SetMicroseconds(startUS + weatherHourUS())
	half := a.currentSurfaceState()
	wantHalf := base.Wetness + (0.38-base.Wetness)*0.5
	if got := half.Wetness; got < wantHalf-1e-4 || got > wantHalf+1e-4 {
		t.Fatalf("manual wetness after 1h = %.4f, want %.4f", got, wantHalf)
	}
	// Switching to clear freezes the current wetness at the switch instant and
	// dries it over two game hours; particles stop because precip is zero.
	a.setWeather(environment.WeatherClear, false)
	if w := a.currentWeatherState(); w.Precip != environment.PrecipitationNone || w.PrecipIntensity != 0 {
		t.Fatalf("clear weather still has precipitation: %+v", w)
	}
	if got := a.currentSurfaceState().Wetness; got < half.Wetness-1e-4 || got > half.Wetness+1e-4 {
		t.Fatalf("switching to clear jumped wetness: %.4f -> %.4f", half.Wetness, got)
	}
	a.clock.SetMicroseconds(startUS + weatherHourUS() + 2*weatherHourUS())
	if got := a.currentSurfaceState().Wetness; got > 1e-4 {
		t.Fatalf("wetness after 2h clear = %.4f, want 0", got)
	}
	// Scrubbing earlier than the hand-selection origin resets the origin to the
	// automatic historical surface at that earlier time.
	a.setWeather(environment.WeatherHeavyRain, false)
	origin := a.clock.Microseconds()
	earlier := origin - 3*weatherHourUS()
	a.clock.SetMicroseconds(earlier)
	_ = a.currentSurfaceState()
	if got := a.manualSurfaceSnapshot(); got.StartUS != earlier {
		t.Fatalf("rewind did not reset origin: %d, want %d", got.StartUS, earlier)
	}
	wantOrigin := environment.SurfaceAt(427, earlier, mapgen.SeasonSpring)
	if got := a.manualSurfaceSnapshot(); got.Wetness != wantOrigin.Wetness || got.FreshSnow != wantOrigin.FreshSnow {
		t.Fatalf("rewind origin surface = %.3f/%.3f, want auto %.3f/%.3f",
			got.Wetness, got.FreshSnow, wantOrigin.Wetness, wantOrigin.FreshSnow)
	}
	// Returning to automatic clears the hand record and rebuilds history now.
	if !a.setWeather(0, true) {
		t.Fatal("auto selection rejected")
	}
	if _, manual := a.weatherSelection(); manual {
		t.Fatal("auto left manual weather set")
	}
	if got, want := a.currentSurfaceState(), environment.SurfaceAt(427, earlier, mapgen.SeasonSpring); got != want {
		t.Fatalf("auto surface after reset = %+v, want %+v", got, want)
	}
	// A valid hand selection carried across a season change recalculates its
	// surface origin from the new season's automatic history (no old-season
	// snow window leaks into spring).
	b := weatherTestApp(modeSandbox, 427, mapgen.SeasonDeepWinter)
	winterAt := int64(12 * 60 * environment.MicrosecondsPerMinute)
	b.clock.SetMicroseconds(winterAt)
	if !b.setWeather(environment.WeatherClear, false) {
		t.Fatal("winter clear selection rejected")
	}
	b.weatherManualStart = environment.SurfaceState{Wetness: 0.5, FreshSnow: 0.8}
	b.params.Season = mapgen.SeasonSpring
	b.mapData.Params.Season = mapgen.SeasonSpring
	b.syncWeatherManualSeason(mapgen.SeasonDeepWinter)
	if got := b.manualSurfaceSnapshot(); got.StartUS != winterAt || got.FreshSnow != 0 {
		t.Fatalf("season change kept historical snow window: %+v", got)
	}
	b.clock.SetMicroseconds(winterAt + weatherHourUS())
	if got := b.currentSurfaceState(); got.FreshSnow != 0 {
		t.Fatalf("spring manual clear retained fresh snow: %+v", got)
	}
	// Developer env override uses a fixed steady surface and beats manual.
	a.weatherEnvSet = true
	a.weatherEnvKind = environment.WeatherHeavyRain
	a.weatherEnvSeasonWarned = false
	a.setWeather(environment.WeatherClear, false)
	if got := a.currentSurfaceState(); got.Wetness != 0.85 || got.FreshSnow != 0 {
		t.Fatalf("env heavy-rain steady surface = %+v, want wetness 0.85", got)
	}
}

func TestWeatherOverrideAndManualRules(t *testing.T) {
	t.Run("WeatherPriorityEnvManualAuto", testWeatherPriorityEnvManualAuto)
	t.Run("WeatherInvalidEnvFallsBackToAuto", testWeatherInvalidEnvFallsBackToAuto)
	t.Run("WeatherManualWinterSnowClearedOutsideWinter", testWeatherManualWinterSnowClearedOutsideWinter)
	t.Run("WeatherFormalGameReadOnly", testWeatherFormalGameReadOnly)
}
