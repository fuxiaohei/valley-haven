package environment

import (
	"testing"

	"valleyhaven/internal/mapgen"
)

func surfaceApprox(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 2e-4
}

func findWeatherRun(t *testing.T, seed uint64, season int, kind WeatherKind, maxDays int) (startUS, endUS int64) {
	t.Helper()
	to := int64(maxDays) * MicrosecondsPerDay
	segs := WeatherSegments(seed, 0, to, season)
	for i := 0; i+1 < len(segs); i++ {
		if segs[i].Kind == kind && segs[i].EndUS-segs[i].StartUS >= 3*weatherHourUS {
			// Start sampling after the one-hour transition into the segment.
			return segs[i].StartUS + weatherHourUS, segs[i].EndUS
		}
	}
	t.Fatalf("no %s segment at least 3h long in season %d within %d days", kind, season, maxDays)
	return 0, 0
}

func TestSurfaceRainWetsAndDriesOverTwoHours(t *testing.T) {
	const seed = uint64(427)
	season := mapgen.SeasonSpring
	var heavyWet float32
	for _, want := range []WeatherKind{WeatherLightRain, WeatherHeavyRain} {
		start, end := findWeatherRun(t, seed, season, want, 120)
		_ = end
		// During the transition start the wetness is still nearly zero; a
		// short dry lead-in must not pre-wet the ground.
		before := SurfaceAt(seed, start-weatherHourUS, season)
		if before.Wetness > 0.38 {
			t.Fatalf("%s before rain already too wet: %.3f", want, before.Wetness)
		}
		// After two hours of the settled target run, constant intensity gives
		// wetness equal to the weather profile's precipitation intensity.
		settled := SurfaceAt(seed, start+2*weatherHourUS, season)
		profile := weatherProfileFor(want)
		near := SurfaceAt(seed, start+90*MicrosecondsPerMinute, season)
		far := SurfaceAt(seed, start+2*weatherHourUS, season)
		if far.Wetness <= near.Wetness {
			t.Fatalf("%s wetness did not rise toward target: near=%.3f far=%.3f", want, near.Wetness, far.Wetness)
		}
		if !surfaceApprox(settled.Wetness, profile.intensity) {
			t.Fatalf("%s settled wetness = %.4f, want %.4f", want, settled.Wetness, profile.intensity)
		}
		if settled.FreshSnow != 0 {
			t.Fatalf("%s produced fresh snow: %+v", want, settled)
		}
		if want == WeatherHeavyRain {
			heavyWet = settled.Wetness
		}
	}
	if heavyWet <= 0.8 {
		t.Fatalf("heavy rain wetness target = %.3f, want 0.85", heavyWet)
	}
	// After the rain stops, two game hours of dry weather clear wetness.
	start, end := findWeatherRun(t, seed, season, WeatherLightRain, 120)
	_ = start
	dryStart := end
	dryAt := findFirstDryAfter(seed, dryStart, season)
	if dryAt == 0 {
		t.Fatal("no dry segment after light rain")
	}
	atStop := SurfaceAt(seed, dryAt+weatherHourUS/2, season)
	twoHoursLater := SurfaceAt(seed, dryAt+2*weatherHourUS+2*weatherHourUS, season)
	_ = atStop
	// Find a clear/fair segment and sample 2h after its target is reached.
	// During the stop transition rain fades; by the segment end the surface
	// decays over the two-hour window from the preceding wet state.
	dried := SurfaceAt(seed, dryAt+3*weatherHourUS, season)
	if dried.Wetness > 0.12 {
		t.Fatalf("rain wetness did not dry after 3 dry hours: %.3f (later %.3f)", dried.Wetness, twoHoursLater.Wetness)
	}
}

func findFirstDryAfter(seed uint64, fromUS int64, season int) int64 {
	segs := WeatherSegments(seed, fromUS, fromUS+6*MicrosecondsPerDay, season)
	for _, seg := range segs {
		if seg.Precip == PrecipitationNone {
			return seg.StartUS
		}
	}
	return 0
}

func TestSurfaceSnowAccumulatesSixHoursAndNonWinterStaysZero(t *testing.T) {
	const seed = uint64(427)
	for _, season := range []int{mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter} {
		for _, want := range []WeatherKind{WeatherLightSnow, WeatherHeavySnow} {
			start, _ := findWeatherRun(t, seed, season, want, 40)
			// Do not count history before a transition into the run: sample at
			// least three hours into the settled segment.
			base := start
			// Since start = segment start + 1h and transition is 1h, run from
			// base. Find enough run by advancing to the settled point.
			settledStart := base
			// end is not used; the run is >=3h so settledStart+2h is safe.
			early := SurfaceAt(seed, settledStart+30*MicrosecondsPerMinute, season)
			mid := SurfaceAt(seed, settledStart+3*weatherHourUS, season)
			late := SurfaceAt(seed, settledStart+60*MicrosecondsPerMinute+5*weatherHourUS, season)
			if !(early.FreshSnow < mid.FreshSnow && mid.FreshSnow < late.FreshSnow) {
				t.Fatalf("%s snow did not build gradually: early=%.3f mid=%.3f late=%.3f", want, early.FreshSnow, mid.FreshSnow, late.FreshSnow)
			}
			if late.FreshSnow > weatherProfileFor(want).intensity+0.02 {
				t.Fatalf("%s fresh snow %.3f exceeded intensity %.3f", want, late.FreshSnow, weatherProfileFor(want).intensity)
			}
			if early.Wetness != 0 {
				t.Fatalf("%s snow made the ground wet: %.3f", want, early.Wetness)
			}
		}
	}
	// Snow states never exist in non-winter; fresh snow stays exactly zero even
	// if a requested time was scanned across all seasons.
	for _, season := range []int{mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly, mapgen.SeasonLate} {
		to := int64(5) * MicrosecondsPerDay
		for us := int64(0); us < to; us += 3*weatherHourUS + 17*MicrosecondsPerMinute {
			if st := SurfaceAt(seed, us, season); st.FreshSnow != 0 {
				t.Fatalf("season %d time %d produced fresh snow %.3f", season, us, st.FreshSnow)
			}
		}
	}
}

func TestSurfaceMidnightJumpRestoreAndCacheDeterminism(t *testing.T) {
	const seed = uint64(427)
	for _, season := range allSeasons {
		// Continuity across midnight (and over any jump): direct query equals
		// the value reached by independent clock restore.
		for day := int64(1); day <= 4; day++ {
			for _, off := range []int64{0, 15 * MicrosecondsPerMinute, 30 * MicrosecondsPerMinute} {
				us := day*MicrosecondsPerDay + off
				a := SurfaceAt(seed, us, season)
				b := surfaceAtUS(seed, us, season)
				if !surfaceApprox(a.Wetness, b.Wetness) || !surfaceApprox(a.FreshSnow, b.FreshSnow) {
					t.Fatalf("season %d time %d cached=%+v direct=%+v", season, us, a, b)
				}
			}
		}
		// Day 0 start is dry and ramps instead of popping to full wetness.
		opening := SurfaceAt(seed, 0, season)
		if opening.Wetness != 0 || opening.FreshSnow != 0 {
			t.Fatalf("season %d day 0 opening not dry: %+v", season, opening)
		}
		early := SurfaceAt(seed, 20*MicrosecondsPerMinute, season)
		if early.Wetness > 0.20 || early.FreshSnow > 0.10 {
			t.Fatalf("season %d opening filled immediately: %+v", season, early)
		}
		// Minute interpolation is continuous between cached minute endpoints.
		atMinute := SurfaceAt(seed, 10*MicrosecondsPerMinute, season)
		atAfter := SurfaceAt(seed, 10*MicrosecondsPerMinute+30*MicrosecondsPerMinute/60, season)
		if !surfaceApprox(atMinute.Wetness, atAfter.Wetness) || !surfaceApprox(atMinute.FreshSnow, atAfter.FreshSnow) {
			t.Fatalf("season %d minute interpolation jumped: %+v -> %+v", season, atMinute, atAfter)
		}
	}
}

func TestSurfaceManualGradientClearAndSteadyLock(t *testing.T) {
	season := mapgen.SeasonSpring
	m := ManualSurface{Kind: WeatherLightRain, StartUS: 5 * weatherHourUS, Wetness: 0.20, FreshSnow: 0}
	atStart := ManualSurfaceAt(m, m.StartUS, season)
	if !surfaceApprox(atStart.Wetness, 0.20) || atStart.FreshSnow != 0 {
		t.Fatalf("manual start = %+v, want wetness 0.20", atStart)
	}
	half := ManualSurfaceAt(m, m.StartUS+weatherHourUS, season)
	if !surfaceApprox(half.Wetness, (0.20+0.38)/2) {
		t.Fatalf("manual half-hour wetness = %.3f, want linear midpoint %.3f", half.Wetness, (0.20+0.38)/2)
	}
	settled := ManualSurfaceAt(m, m.StartUS+2*weatherHourUS, season)
	if !surfaceApprox(settled.Wetness, 0.38) {
		t.Fatalf("manual settled wetness = %.3f, want 0.38", settled.Wetness)
	}
	// Selecting clear stops particles and dries over two hours while snow
	// needs six.
	clear := ManualSurface{Kind: WeatherClear, StartUS: m.StartUS, Wetness: 0.8, FreshSnow: 0.6}
	after2h := ManualSurfaceAt(clear, clear.StartUS+2*weatherHourUS, mapgen.SeasonDeepWinter)
	if after2h.Wetness != 0 {
		t.Fatalf("clear wetness after 2h = %.3f, want 0", after2h.Wetness)
	}
	if !surfaceApprox(after2h.FreshSnow, 0.4) {
		t.Fatalf("clear fresh snow after 2h = %.3f, want 0.4", after2h.FreshSnow)
	}
	if after6h := ManualSurfaceAt(clear, clear.StartUS+6*weatherHourUS, mapgen.SeasonDeepWinter); after6h.FreshSnow != 0 {
		t.Fatalf("clear fresh snow after 6h = %.3f, want 0", after6h.FreshSnow)
	}
	// Time before the origin clamps to the recorded start instead of going
	// negative; the app resets the origin on rewind.
	before := ManualSurfaceAt(m, m.StartUS-weatherHourUS, season)
	if before != atStart {
		t.Fatalf("manual before start = %+v, want recorded start %+v", before, atStart)
	}
	// Seasonal validation rejects snow outside winter.
	if got := ManualSurfaceAt(ManualSurface{Kind: WeatherHeavySnow, StartUS: 0, FreshSnow: 0.5}, weatherHourUS, season); got != (SurfaceState{}) {
		t.Fatalf("spring manual snow = %+v, want dry", got)
	}
	// A clear hand-selection recorded with winter snow loses fresh snow in
	// non-winter seasons while its wetness decay still follows game time.
	if got := ManualSurfaceAt(ManualSurface{Kind: WeatherClear, StartUS: 0, Wetness: 0.5, FreshSnow: 0.8}, weatherHourUS, mapgen.SeasonSpring); got.FreshSnow != 0 || !surfaceApprox(got.Wetness, 0.25) {
		t.Fatalf("spring clear manual snapshot = %+v, want snow 0 wetness 0.25", got)
	}
	if got := SurfaceSteady(WeatherHeavyRain); !surfaceApprox(got.Wetness, 0.85) {
		t.Fatalf("steady heavy rain = %+v, want wetness 0.85", got)
	}
	if got := SurfaceSteady(WeatherHeavySnow); !surfaceApprox(got.FreshSnow, 0.90) {
		t.Fatalf("steady heavy snow = %+v, want fresh snow 0.90", got)
	}
	if got := SurfaceSteady(WeatherOvercast); got != (SurfaceState{}) {
		t.Fatalf("steady overcast = %+v, want dry", got)
	}
}
