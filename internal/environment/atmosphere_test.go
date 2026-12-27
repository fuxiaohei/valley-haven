package environment

import (
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
)

func atmosphereAtMinuteUS(day int64, minute int) int64 {
	return day*MicrosecondsPerDay + int64(minute)*MicrosecondsPerMinute
}

func atmosphereAt(t *testing.T, seed uint64, worldUS int64, season int, weather WeatherState) Atmosphere {
	t.Helper()
	tod := DayFraction(worldUS)
	return AtmosphereAt(seed, worldUS, season, weather, LightingAt(tod, season))
}

func atmosphereCloudShadowAt(t *testing.T, cloud float32, worldUS int64) float32 {
	t.Helper()
	w := WeatherLocked(WeatherClear)
	w.Cloud = cloud
	return atmosphereAt(t, 427, worldUS, mapgen.SeasonSpring, w).CloudShadow
}

func TestAtmosphereMorningFogFollowsEachSeasonSunrise(t *testing.T) {
	clear := WeatherLocked(WeatherClear)
	seasons := []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	}
	// Explicit window endpoints in game minutes: one hour before sunrise,
	// the +15 minute peak and the two-hour-after-sunrise fade end.
	want := map[int][3]int{
		mapgen.SeasonSpring:      {300, 375, 480}, // 05:00, 06:15, 08:00
		mapgen.SeasonSummer:      {240, 315, 420},
		mapgen.SeasonEarly:       {300, 375, 480},
		mapgen.SeasonLate:        {330, 405, 510},
		mapgen.SeasonEarlyWinter: {360, 435, 540},
		mapgen.SeasonDeepWinter:  {390, 465, 570}, // 06:30, 07:45, 09:30
	}
	for _, season := range seasons {
		sunrise, _ := DaylightWindow(season)
		start, peak, end := sunrise-60, sunrise+15, sunrise+120
		if got := want[season]; got != [3]int{start, peak, end} {
			t.Fatalf("season %d fog window = %v, want explicit %v", season, [3]int{start, peak, end}, got)
		}
		for _, tc := range []struct {
			name   string
			minute int
			lo, hi float32
		}{
			{"start", start, 0, 0},
			{"before-peak", start + 30, 0.05, 0.95},
			{"peak", peak, 1, 1},
			{"after-peak", peak + 30, 0.05, 0.95},
			{"end", end, 0, 0},
			{"midday", sunrise + 300, 0, 0},
		} {
			atm := atmosphereAt(t, 427, atmosphereAtMinuteUS(0, tc.minute), season, clear)
			if atm.LowFog < tc.lo-1e-4 || atm.LowFog > tc.hi+1e-4 {
				t.Fatalf("season %d %s LowFog = %.4f, want %.2f..%.2f", season, tc.name, atm.LowFog, tc.lo, tc.hi)
			}
		}
		// The ramp is continuous and monotonic on the morning side.
		a := atmosphereAt(t, 427, atmosphereAtMinuteUS(0, start+20), season, clear).LowFog
		b := atmosphereAt(t, 427, atmosphereAtMinuteUS(0, start+40), season, clear).LowFog
		if !(a > 0 && b > a && b < 1) {
			t.Fatalf("season %d morning ramp not monotonic: %.4f -> %.4f", season, a, b)
		}
	}
}

func TestAtmosphereCloudShadowCurveAndNightZero(t *testing.T) {
	noon := atmosphereAtMinuteUS(0, 10*60+5)
	base := LightingAt(DayFraction(noon), mapgen.SeasonSpring)
	if base.DayShadow < 0.5 {
		t.Fatalf("spring 10:05 clear-sky DayShadow = %.3f, want daylight", base.DayShadow)
	}
	for _, tc := range []struct {
		cloud float32
		lo    float32
		hi    float32
	}{
		{0.00, 0, 0},
		{0.08, 0, 0},
		{0.28, 0.02, 0.14},
		{0.58, 0.29, 0.31}, // WeatherCloudy peak, 30% direct reduction (r02 26..30%)
		{0.65, 0.29, 0.31},
		{0.78, 0.02, 0.20},
		{0.90, 0, 0}, // WeatherOvercast: fully diffuse, no moving sun patch
		{1.00, 0, 0},
	} {
		got := atmosphereCloudShadowAt(t, tc.cloud, noon)
		if got < tc.lo-1e-4 || got > tc.hi+1e-4 {
			t.Fatalf("cloud %.2f shadow = %.4f, want %.3f..%.3f", tc.cloud, got, tc.lo, tc.hi)
		}
		if got > 0.30+1e-4 {
			t.Fatalf("cloud %.2f shadow %.4f exceeds the 0.30 peak budget", tc.cloud, got)
		}
	}
	// The real locked weather profiles follow the same curve.
	for _, tc := range []struct {
		kind WeatherKind
		want float32 // 0 = no shadow, 1 = peak cloud shadow
	}{
		{WeatherClear, 0}, {WeatherFair, -1}, {WeatherCloudy, 1},
		{WeatherOvercast, 0}, {WeatherLightRain, -1}, {WeatherHeavyRain, 0},
		{WeatherLightSnow, -1}, {WeatherHeavySnow, 0}, {WeatherFog, -1},
	} {
		got := atmosphereAt(t, 427, noon, mapgen.SeasonSpring, WeatherLocked(tc.kind)).CloudShadow
		switch {
		case tc.want == 0 && got > 1e-4:
			t.Fatalf("%s CloudShadow = %.4f, want 0", tc.kind, got)
		case tc.want == 1 && got < 0.15:
			t.Fatalf("%s CloudShadow = %.4f, want peak 0.29..0.31", tc.kind, got)
		case tc.kind == WeatherFair && got <= 0:
			t.Fatalf("%s CloudShadow = %.4f, want a sparse positive shadow", tc.kind, got)
		case tc.kind == WeatherLightRain && (got <= 0 || got > 0.05):
			t.Fatalf("%s CloudShadow = %.4f, want damped small positive", tc.kind, got)
		}
	}
	// Active precipitation damps the cloud patch even at peak cloud.
	peak := WeatherLocked(WeatherCloudy)
	damped := peak
	damped.Precip = PrecipitationRain
	damped.PrecipIntensity = 0.5
	if got, dry := atmosphereAt(t, 427, noon, mapgen.SeasonSpring, damped).CloudShadow,
		atmosphereAt(t, 427, noon, mapgen.SeasonSpring, peak).CloudShadow; got >= dry*0.7 || got <= 0 {
		t.Fatalf("precipitation did not damp cloud shadow: wet=%.4f dry=%.4f", got, dry)
	}
	// Night has zero daylight weight, so even cloudy skies have no cloud patch.
	night := atmosphereAtMinuteUS(0, 30)
	if got := atmosphereAt(t, 427, night, mapgen.SeasonSpring, WeatherLocked(WeatherCloudy)).CloudShadow; got != 0 {
		t.Fatalf("night CloudShadow = %.4f, want 0", got)
	}
}

func TestAtmosphereLowFogLimitsAndWeatherMerge(t *testing.T) {
	peak := atmosphereAtMinuteUS(0, 6*60+15)
	clear := WeatherLocked(WeatherClear)
	if got := atmosphereAt(t, 427, peak, mapgen.SeasonSpring, clear).LowFog; math.Abs(float64(got-1)) > 1e-4 {
		t.Fatalf("clear sunrise peak LowFog = %.4f, want 1", got)
	}
	// Weather fog survives after the morning fog has gone.
	noon := atmosphereAtMinuteUS(0, 12*60)
	if got := atmosphereAt(t, 427, noon, mapgen.SeasonSpring, WeatherLocked(WeatherFog)).LowFog; math.Abs(float64(got-0.86)) > 1e-4 {
		t.Fatalf("noon weather fog LowFog = %.4f, want 0.86", got)
	}
	// Rain/snow damp the extra sunrise fog but keep weather fog as its floor.
	rain := WeatherLocked(WeatherLightRain)
	got := atmosphereAt(t, 427, peak, mapgen.SeasonSpring, rain).LowFog
	if got >= 1 || got <= rain.Fog {
		t.Fatalf("light-rain sunrise LowFog = %.4f, want damped above weather fog %.2f and below 1", got, rain.Fog)
	}
	for _, kind := range []WeatherKind{WeatherClear, WeatherFair, WeatherCloudy, WeatherOvercast, WeatherLightRain, WeatherHeavyRain, WeatherLightSnow, WeatherHeavySnow, WeatherFog} {
		for _, day := range []int64{0, 1} {
			for _, minute := range []int{0, 300, 375, 465, 600, 720, 1200} {
				atm := atmosphereAt(t, 427, atmosphereAtMinuteUS(day, minute), mapgen.SeasonDeepWinter, WeatherLocked(kind))
				if atm.LowFog < 0 || atm.LowFog > 1 {
					t.Fatalf("%s day %d minute %d LowFog = %.4f, want 0..1", kind, day, minute, atm.LowFog)
				}
				if atm.CloudShadow < 0 || atm.CloudShadow > 0.30+1e-4 {
					t.Fatalf("%s day %d minute %d CloudShadow = %.4f, want 0..0.30", kind, day, minute, atm.CloudShadow)
				}
			}
		}
	}
}

func TestAtmosphereCloudOffsetMidnightJumpAndSeedDeterminism(t *testing.T) {
	const seed = uint64(427)
	a := atmosphereAtMinuteUS(0, 23*60+59)
	b := atmosphereAtMinuteUS(1, 0)
	ax, az := CloudOffsetAt(seed, a)
	bx, bz := CloudOffsetAt(seed, b)
	// Two game minutes (half a real second) across midnight: tiny continuous
	// movement, no reset to the seed phase.
	step := math.Hypot(float64(bx-ax), float64(bz-az))
	if step <= 0 || step > 0.5+1e-3 {
		t.Fatalf("offset jump across midnight = %.4f m, want continuous <= 0.5 m", step)
	}
	// Direct evaluation is stateless: jumping far away and back reproduces the
	// same position.
	far := a + 13*MicrosecondsPerDay + 7*int64(MicrosecondsPerMinute)
	_, _ = CloudOffsetAt(seed, far)
	ax2, az2 := CloudOffsetAt(seed, a)
	if ax2 != ax || az2 != az {
		t.Fatalf("offset changed after a time jump: (%v,%v) -> (%v,%v)", ax, az, ax2, az2)
	}
	// One real second of travel stays in the documented 0.6..1.0 m range for
	// several seeds.
	for s := uint64(1); s < 12; s++ {
		x0, z0 := CloudOffsetAt(s, dayStartUS(2))
		x1, z1 := CloudOffsetAt(s, dayStartUS(2)+atmosphereUSPerRealSecond)
		d := math.Hypot(float64(x1-x0), float64(z1-z0))
		if d < 0.6-1e-3 || d > 1.0+1e-3 {
			t.Fatalf("seed %d cloud speed = %.4f m/s, want 0.6..1.0", s, d)
		}
	}
	// Different seeds use different directions/phases.
	otherX, otherZ := CloudOffsetAt(seed+1, a)
	if math.Abs(float64(otherX-ax)) < 0.5 && math.Abs(float64(otherZ-az)) < 0.5 {
		t.Fatalf("seed did not choose a distinct cloud direction/phase: (%v,%v)", otherX, otherZ)
	}
	// A season switch shares the same cloud position; only strengths change.
	cloudOnly := WeatherState{Cloud: 0.58}
	spring := atmosphereAt(t, seed, atmosphereAtMinuteUS(0, 6*60+15), mapgen.SeasonSpring, cloudOnly)
	winter := atmosphereAt(t, seed, atmosphereAtMinuteUS(0, 6*60+15), mapgen.SeasonDeepWinter, cloudOnly)
	if spring.CloudOffsetX != winter.CloudOffsetX || spring.CloudOffsetZ != winter.CloudOffsetZ {
		t.Fatalf("season sides disagree on cloud position: spring=(%v,%v) winter=(%v,%v)",
			spring.CloudOffsetX, spring.CloudOffsetZ, winter.CloudOffsetX, winter.CloudOffsetZ)
	}
	// Deep winter 06:15 is before its sunrise fog window, spring 06:15 is the
	// peak: each side evaluates its own daylight window.
	if spring.LowFog < 0.99 || winter.LowFog != 0 {
		t.Fatalf("season times disagree: spring LowFog=%.3f winter LowFog=%.3f", spring.LowFog, winter.LowFog)
	}
}

func dayStartUS(day int64) int64 { return day * MicrosecondsPerDay }
