package environment

import (
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
)

func ambientUS(minute float32) int64 {
	return int64(minute * float32(MicrosecondsPerMinute))
}

func ambientUSDay(day int64, minute float32) int64 {
	return day*MicrosecondsPerDay + ambientUS(minute)
}

func nearF32(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-4 }

func TestAmbientLifeDuskDawnWindowsFollowSeasonSunriseSunset(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	for _, season := range allSeasons {
		sunrise, sunset := DaylightWindow(season)
		checks := []struct {
			name     string
			minute   float32
			wantDusk float32
			wantDawn float32
		}{
			{"midnight", 0, 1, 0},
			{"late-night", 23*60 + 59, 1, 0},
			{"sunrise-31", float32(sunrise) - 31, 1, 0},
			{"sunrise-29", float32(sunrise) - 29, 1, 1.0 / 60.0},
			{"sunrise", float32(sunrise), 1, 0.5},
			{"sunrise+45", float32(sunrise) + 45, 0, 1},
			{"noon", float32(sunrise+sunset) / 2, 0, 1},
			{"sunset-31", float32(sunset) - 31, 0, 1},
			{"sunset-29", float32(sunset) - 29, 1.0 / 60.0, 0},
			{"sunset", float32(sunset), 0.5, 0},
			{"sunset+30", float32(sunset) + 30, 1, 0},
			{"sunset+31", float32(sunset) + 31, 1, 0},
		}
		for _, c := range checks {
			life := AmbientLifeAt(427, ambientUS(c.minute), season, clear)
			if !nearF32(life.WindowDusk, c.wantDusk) || !nearF32(life.WindowDawn, c.wantDawn) {
				t.Fatalf("season %d %s (%.0f min): dusk/dawn = %.3f/%.3f, want %.3f/%.3f",
					season, c.name, c.minute, life.WindowDusk, life.WindowDawn, c.wantDusk, c.wantDawn)
			}
		}
		// Noon must be fully "day": both window lamps off regardless of weather.
		life := AmbientLifeAt(427, ambientUS(float32(sunrise+sunset)/2), season, WeatherLocked(WeatherHeavyRain))
		if life.WindowDusk != 0 || life.WindowDawn != 1 || life.RainWarm != 0 {
			t.Fatalf("season %d daytime heavy-rain window light = dusk %.2f dawn %.2f rain %.2f, want off",
				season, life.WindowDusk, life.WindowDawn, life.RainWarm)
		}
	}
}

func TestAmbientLifeMidnightIsContinuousAndDoesNotReplayDusk(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	// Walk through midnight in 30-second game steps; no field may jump.
	prev := AmbientLifeAt(427, ambientUSDay(0, 23*60+58), mapgen.SeasonSummer, clear)
	for step := 1; step <= 8; step++ {
		us := ambientUSDay(0, 23*60+58) + int64(step)*(MicrosecondsPerMinute/2)
		cur := AmbientLifeAt(427, us, mapgen.SeasonSummer, clear)
		if !nearF32(cur.WindowDusk, 1) || cur.WindowDawn != 0 {
			t.Fatalf("step %d around midnight: dusk/dawn = %.3f/%.3f, want 1/0 (no dusk replay)",
				step, cur.WindowDusk, cur.WindowDawn)
		}
		deltas := []float32{
			cur.WindowDusk - prev.WindowDusk, cur.WindowDawn - prev.WindowDawn,
			cur.RainWarm - prev.RainWarm, cur.Starlight - prev.Starlight,
			cur.BirdActivity - prev.BirdActivity, cur.ButterflyActivity - prev.ButterflyActivity,
			cur.FireflyActivity - prev.FireflyActivity,
		}
		for i, d := range deltas {
			if d > 0.35 || d < -0.35 {
				t.Fatalf("step %d: field %d jumped %.3f across midnight", step, i, d)
			}
		}
		prev = cur
	}
	// Fireflies stay present through the whole summer night (they fade at dusk
	// and dawn only), not only during the first evening.
	for _, minute := range []float32{22 * 60, 23*60 + 59, 0, 60, 3 * 60} {
		if got := AmbientLifeAt(427, ambientUS(minute), mapgen.SeasonSummer, clear).FireflyActivity; got < 0.99 {
			t.Fatalf("summer clear night at %.0f min: firefly activity %.3f, want 1", minute, got)
		}
	}
}

func TestAmbientLifeFirefliesSummerNightAndWeather(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	for _, season := range allSeasons {
		got := AmbientLifeAt(427, ambientUS(23*60+30), season, clear).FireflyActivity
		want := float32(0)
		if season == mapgen.SeasonSummer {
			want = 1
		}
		if !nearF32(got, want) {
			t.Fatalf("season %d midnight firefly = %.3f, want %.3f", season, got, want)
		}
	}
	// Daytime summer has none.
	if got := AmbientLifeAt(427, ambientUS(12*60), mapgen.SeasonSummer, clear).FireflyActivity; got != 0 {
		t.Fatalf("summer noon firefly = %.3f, want 0", got)
	}
	// Dusk ramp 15..60 minutes after sunset, dawn fade 90..30 minutes before
	// sunrise (summer: sunset 19:00, sunrise 05:00).
	sunset := float32(19 * 60)
	sunrise := float32(5 * 60)
	for _, tc := range []struct {
		minute float32
		want   float32
	}{
		{sunset + 15, 0},
		{sunset + 37.5, 0.5},
		{sunset + 60, 1},
		{sunrise - 90, 1},
		{sunrise - 60, 0.5},
		{sunrise - 30, 0},
	} {
		if got := AmbientLifeAt(427, ambientUS(tc.minute), mapgen.SeasonSummer, clear).FireflyActivity; !nearF32(got, tc.want) {
			t.Fatalf("firefly at minute %.0f = %.3f, want %.3f", tc.minute, got, tc.want)
		}
	}
	night := ambientUS(23 * 60)
	lightRain := WeatherState{Kind: WeatherLightRain, Precip: PrecipitationRain, Cloud: 0.7, Fog: 0.2, PrecipIntensity: 0.35}
	heavyRain := WeatherLocked(WeatherHeavyRain)
	denseFog := WeatherLocked(WeatherFog)
	light := AmbientLifeAt(427, night, mapgen.SeasonSummer, lightRain).FireflyActivity
	if light <= 0 || light >= 1 {
		t.Fatalf("light rain summer night firefly = %.3f, want reduced but present", light)
	}
	if got := AmbientLifeAt(427, night, mapgen.SeasonSummer, heavyRain).FireflyActivity; got > 0.01 {
		t.Fatalf("heavy rain summer night firefly = %.3f, want hidden", got)
	}
	if got := AmbientLifeAt(427, night, mapgen.SeasonSummer, denseFog).FireflyActivity; got > 0.01 {
		t.Fatalf("dense fog summer night firefly = %.3f, want hidden", got)
	}
}

func TestAmbientLifeButterfliesSpringSummerDaylightOnly(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	for _, season := range allSeasons {
		sunrise, sunset := DaylightWindow(season)
		noon := ambientUS(float32(sunrise+sunset) / 2)
		got := AmbientLifeAt(427, noon, season, clear).ButterflyActivity
		want := float32(0)
		if season == mapgen.SeasonSpring || season == mapgen.SeasonSummer {
			want = 1
		}
		if !nearF32(got, want) {
			t.Fatalf("season %d clear noon butterfly = %.3f, want %.3f", season, got, want)
		}
	}
	noon := ambientUS(12 * 60)
	heavyCloud := WeatherState{Kind: WeatherOvercast, Cloud: 0.8, Fog: 0.05}
	fog := WeatherLocked(WeatherFog)
	rain := WeatherLocked(WeatherHeavyRain)
	if got := AmbientLifeAt(427, noon, mapgen.SeasonSpring, heavyCloud).ButterflyActivity; got > 0.01 {
		t.Fatalf("overcast spring noon butterfly = %.3f, want folded away", got)
	}
	if got := AmbientLifeAt(427, noon, mapgen.SeasonSpring, fog).ButterflyActivity; got > 0.01 {
		t.Fatalf("fog spring noon butterfly = %.3f, want folded away", got)
	}
	if got := AmbientLifeAt(427, noon, mapgen.SeasonSpring, rain).ButterflyActivity; got > 0.01 {
		t.Fatalf("rain spring noon butterfly = %.3f, want folded away", got)
	}
	// Window edges: sunrise+90, sunset-90.
	springSunrise, springSunset := DaylightWindow(mapgen.SeasonSpring)
	if got := AmbientLifeAt(427, ambientUS(float32(springSunrise+90)), mapgen.SeasonSpring, clear).ButterflyActivity; got > 1e-3 {
		t.Fatalf("butterfly at sunrise+90 = %.3f, want 0", got)
	}
	if got := AmbientLifeAt(427, ambientUS(float32(springSunset-90)), mapgen.SeasonSpring, clear).ButterflyActivity; got > 1e-3 {
		t.Fatalf("butterfly at sunset-90 = %.3f, want 0", got)
	}
}

func TestAmbientLifeBirdsDaylightAndWeather(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	for _, season := range allSeasons {
		sunrise, sunset := DaylightWindow(season)
		noon := ambientUS(float32(sunrise+sunset) / 2)
		got := AmbientLifeAt(427, noon, season, clear).BirdActivity
		day := got > 0.4
		if season == mapgen.SeasonEarlyWinter || season == mapgen.SeasonDeepWinter {
			day = got > 0.1
		}
		if !day {
			t.Fatalf("season %d clear noon bird activity = %.3f, want active", season, got)
		}
		if got > 1.0001 {
			t.Fatalf("season %d bird activity %.3f > 1", season, got)
		}
		// Birds are gone before the window edges: sunrise+30 and sunset-20.
		if got := AmbientLifeAt(427, ambientUS(float32(sunrise+30)), season, clear).BirdActivity; got > 1e-3 {
			t.Fatalf("season %d at sunrise+30 bird activity %.3f, want 0", season, got)
		}
		if got := AmbientLifeAt(427, ambientUS(float32(sunset-20)), season, clear).BirdActivity; got > 1e-3 {
			t.Fatalf("season %d at sunset-20 bird activity %.3f, want 0", season, got)
		}
	}
	springNoon := ambientUS(12 * 60)
	if got := AmbientLifeAt(427, springNoon, mapgen.SeasonSpring, WeatherLocked(WeatherHeavyRain)).BirdActivity; got > 0.12 {
		t.Fatalf("heavy rain bird activity = %.3f, want suppressed", got)
	}
	if got := AmbientLifeAt(427, springNoon, mapgen.SeasonSpring, WeatherLocked(WeatherFog)).BirdActivity; got > 0.15 {
		t.Fatalf("fog bird activity = %.3f, want suppressed", got)
	}
	if got := AmbientLifeAt(427, ambientUS(23*60), mapgen.SeasonSpring, clear).BirdActivity; got != 0 {
		t.Fatalf("night bird activity = %.3f, want 0", got)
	}
	summer := AmbientLifeAt(427, springNoon, mapgen.SeasonSummer, clear).BirdActivity
	winter := AmbientLifeAt(427, springNoon, mapgen.SeasonDeepWinter, clear).BirdActivity
	if winter >= summer {
		t.Fatalf("winter bird activity %.3f should be rarer than summer %.3f", winter, summer)
	}
}

func TestAmbientLifeStarlightAndRainWarm(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	if got := AmbientLifeAt(427, ambientUS(12*60), mapgen.SeasonSpring, clear).Starlight; got != 0 {
		t.Fatalf("noon starlight = %.3f, want 0", got)
	}
	night := ambientUS(23 * 60)
	clearStar := AmbientLifeAt(427, night, mapgen.SeasonSummer, clear).Starlight
	if clearStar < 0.95 {
		t.Fatalf("clear midnight starlight = %.3f, want ~1", clearStar)
	}
	if got := AmbientLifeAt(427, night, mapgen.SeasonSummer, WeatherLocked(WeatherOvercast)).Starlight; got >= clearStar*0.6 {
		t.Fatalf("overcast midnight starlight = %.3f, want lower than clear %.3f", got, clearStar)
	}
	if got := AmbientLifeAt(427, night, mapgen.SeasonSummer, WeatherLocked(WeatherHeavyRain)).Starlight; got > 0.05 {
		t.Fatalf("rainy midnight starlight = %.3f, want near 0", got)
	}
	if got := AmbientLifeAt(427, night, mapgen.SeasonSummer, clear).RainWarm; got != 0 {
		t.Fatalf("clear night rainWarm = %.3f, want 0", got)
	}
	rainNight := WeatherLocked(WeatherHeavyRain)
	if got := AmbientLifeAt(427, night, mapgen.SeasonSummer, rainNight).RainWarm; got < 0.3 {
		t.Fatalf("rainy night rainWarm = %.3f, want > 0.3", got)
	}
	if got := AmbientLifeAt(427, ambientUS(12*60), mapgen.SeasonSummer, rainNight).RainWarm; got != 0 {
		t.Fatalf("daytime rain rainWarm = %.3f, want 0", got)
	}
}

func TestAmbientLifeDeterministic(t *testing.T) {
	w := WeatherState{Kind: WeatherCloudy, Cloud: 0.55, Fog: 0.12, PrecipIntensity: 0.1, Precip: PrecipitationRain}
	for _, season := range allSeasons {
		for _, minute := range []float32{0, 5 * 60, 10 * 60, 18 * 60, 23 * 60} {
			a := AmbientLifeAt(427, ambientUS(minute), season, w)
			b := AmbientLifeAt(427, ambientUS(minute), season, w)
			if a != b {
				t.Fatalf("season %d minute %.0f: non-deterministic %+v vs %+v", season, minute, a, b)
			}
		}
	}
}

func TestParseFaunaAndNightModes(t *testing.T) {
	for raw, want := range map[string]FaunaMode{
		"": FaunaModeAuto, "auto": FaunaModeAuto, "off": FaunaModeOff, "birds": FaunaModeBirds,
		"butterflies": FaunaModeButterflies, "fireflies": FaunaModeFireflies,
		" BIRDS ": FaunaModeBirds,
	} {
		got, err := ParseFaunaMode(raw)
		if err != nil || got != want {
			t.Fatalf("ParseFaunaMode(%q) = %v, %v; want %v", raw, got, err, want)
		}
	}
	if _, err := ParseFaunaMode("dragons"); err == nil {
		t.Fatal("ParseFaunaMode accepted an unknown class")
	}
	if FaunaModeOff.Allows(FaunaBirds) || FaunaModeOff.Allows(FaunaFireflies) {
		t.Fatal("FaunaModeOff allows fauna")
	}
	if !FaunaModeBirds.Allows(FaunaBirds) || FaunaModeBirds.Allows(FaunaButterflies) || FaunaModeBirds.Allows(FaunaFireflies) {
		t.Fatal("FaunaModeBirds does not filter to birds only")
	}
	if !FaunaModeAuto.Allows(FaunaBirds) || !FaunaModeAuto.Allows(FaunaButterflies) || !FaunaModeAuto.Allows(FaunaFireflies) {
		t.Fatal("FaunaModeAuto must allow every class")
	}
	for raw, want := range map[string]NightMode{"": NightModeAuto, "auto": NightModeAuto, "off": NightModeOff, " OFF ": NightModeOff} {
		got, err := ParseNightMode(raw)
		if err != nil || got != want {
			t.Fatalf("ParseNightMode(%q) = %v, %v; want %v", raw, got, err, want)
		}
	}
	if _, err := ParseNightMode("on"); err == nil {
		t.Fatal("ParseNightMode accepted an unknown value")
	}
}
