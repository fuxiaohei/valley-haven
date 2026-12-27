package environment

import (
	"math"
	"testing"

	"valleyhaven/internal/mapgen"
)

var allSeasons = []int{
	mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
	mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
}

func weatherApprox(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 1e-5
}

func TestWeatherDeterministicSameSeedAndTime(t *testing.T) {
	const seed = uint64(427)
	times := []int64{
		0,
		10*60*MicrosecondsPerMinute + 5*MicrosecondsPerMinute,
		14 * weatherHourUS,
		23*weatherHourUS + 59*MicrosecondsPerMinute,
		MicrosecondsPerDay + 6*weatherHourUS,
		7*MicrosecondsPerDay + 18*weatherHourUS,
	}
	for _, season := range allSeasons {
		for _, us := range times {
			a := WeatherAt(seed, us, season)
			b := WeatherAt(seed, us, season)
			if a != b {
				t.Fatalf("season %d time %d not reproducible: %+v vs %+v", season, us, a, b)
			}
			// Jumping straight to the same absolute world time produces the
			// exact same state as querying it after advancing from zero.
			c := NewClock(DefaultDayLength)
			c.SetMicroseconds(us)
			if got := WeatherAt(seed, c.Microseconds(), season); got != b {
				t.Fatalf("season %d clock restore mismatch at %d: %+v vs %+v", season, us, got, b)
			}
		}
	}
	// Different seeds must produce different timelines.
	a := WeatherAt(427, 10*weatherHourUS, mapgen.SeasonSpring)
	b := WeatherAt(428, 10*weatherHourUS, mapgen.SeasonSpring)
	if a.Kind == b.Kind && weatherApprox(a.Cloud, b.Cloud) && weatherApprox(a.Fog, b.Fog) {
		t.Fatalf("different seeds produced identical weather: %+v", a)
	}
}

func TestWeatherSegmentsCrossMidnightAndRecentHistory(t *testing.T) {
	const seed = uint64(427)
	for _, season := range allSeasons {
		// Just before and after midnight the continuous state must match.
		for day := int64(1); day <= 5; day++ {
			beforeUS := day*MicrosecondsPerDay - 1
			atUS := day * MicrosecondsPerDay
			before := WeatherAt(seed, beforeUS, season)
			at := WeatherAt(seed, atUS, season)
			if !weatherApprox(before.Cloud, at.Cloud) || !weatherApprox(before.Fog, at.Fog) ||
				before.Precip != at.Precip || math.Abs(float64(before.PrecipIntensity-at.PrecipIntensity)) > 0.08 {
				t.Fatalf("season %d midnight %d discontinuity: before=%+v at=%+v", season, day, before, at)
			}
		}
		// A six-game-hour history window crossing midnight is contiguous and
		// clipped exactly to the requested interval.
		to := 3*MicrosecondsPerDay + 2*weatherHourUS
		from := to - 6*weatherHourUS
		segs := WeatherSegments(seed, from, to, season)
		if len(segs) == 0 {
			t.Fatalf("season %d returned no weather history", season)
		}
		if segs[0].StartUS != from || segs[len(segs)-1].EndUS != to {
			t.Fatalf("season %d history bounds = %d..%d, want %d..%d",
				season, segs[0].StartUS, segs[len(segs)-1].EndUS, from, to)
		}
		for i := 1; i < len(segs); i++ {
			if segs[i].StartUS != segs[i-1].EndUS {
				t.Fatalf("season %d history gap at %d: %d -> %d", season, i, segs[i-1].EndUS, segs[i].StartUS)
			}
			if segs[i].Kind == segs[i-1].Kind {
				t.Fatalf("season %d history did not merge adjacent %s segments", season, segs[i].Kind)
			}
		}
	}
	// Day 0 starts at a deterministic steady state without negative dates.
	opening := WeatherAt(seed, 0, mapgen.SeasonSpring)
	if opening.SegmentStartUS != 0 || opening.Progress != 1 {
		t.Fatalf("day 0 opening = %+v, want steady segment from 0", opening)
	}
}

func TestWeatherWinterOnlySnowAndSeasonPools(t *testing.T) {
	const seed = uint64(901)
	for _, season := range allSeasons {
		snow, rain := 0, 0
		for day := int64(0); day < 12; day++ {
			for h := 0; h < 24; h += 2 {
				w := WeatherAt(seed, day*MicrosecondsPerDay+int64(h)*weatherHourUS, season)
				isSnow := w.Precip == PrecipitationSnow || w.Kind == WeatherLightSnow || w.Kind == WeatherHeavySnow
				if isSnow {
					snow++
					if !IsWinterSeason(season) {
						t.Fatalf("season %d day %d hour %d produced snow outside winter: %+v", season, day, h, w)
					}
				}
				if w.Precip == PrecipitationRain || w.Kind == WeatherLightRain || w.Kind == WeatherHeavyRain {
					rain++
					if IsWinterSeason(season) {
						t.Fatalf("winter season %d produced rain instead of snow: %+v", season, w)
					}
				}
			}
		}
		if IsWinterSeason(season) && snow == 0 {
			t.Fatalf("winter season %d never produced snow", season)
		}
		if !IsWinterSeason(season) && rain == 0 {
			t.Fatalf("season %d never produced rain", season)
		}
	}
	for _, k := range []WeatherKind{WeatherLightSnow, WeatherHeavySnow} {
		if WeatherKindAllowed(k, mapgen.SeasonSpring) || WeatherKindAllowed(k, mapgen.SeasonSummer) {
			t.Fatalf("snow kind %s allowed outside winter", k)
		}
		if !WeatherKindAllowed(k, mapgen.SeasonEarlyWinter) || !WeatherKindAllowed(k, mapgen.SeasonDeepWinter) {
			t.Fatalf("snow kind %s rejected in winter", k)
		}
	}
}

func TestWeatherTransitionContinuousAndRainPhasing(t *testing.T) {
	const seed = uint64(427)
	season := mapgen.SeasonSpring
	// Every transition boundary is continuous in the continuous lighting
	// inputs; stepping microsecond-by-microsecond never jumps.
	for day := int64(0); day < 3; day++ {
		for a := 0; a < weatherAnchorCount; a++ {
			start := weatherAnchorStart(seed, day, a)
			prev := WeatherAt(seed, start-1, season)
			at := WeatherAt(seed, start, season)
			if !weatherApprox(prev.Cloud, at.Cloud) || !weatherApprox(prev.Fog, at.Fog) ||
				prev.Precip != at.Precip || math.Abs(float64(prev.PrecipIntensity-at.PrecipIntensity)) > 0.03 {
				t.Fatalf("day %d anchor %d boundary jump: prev=%+v at=%+v", day, a, prev, at)
			}
			// Walk through the one-hour transition in small steps.
			last := at
			for step := int64(1); step <= 24; step++ {
				cur := WeatherAt(seed, start+step*weatherHourUS/24, season)
				if math.Abs(float64(cur.Cloud-last.Cloud)) > 0.15 ||
					math.Abs(float64(cur.Fog-last.Fog)) > 0.10 ||
					math.Abs(float64(cur.PrecipIntensity-last.PrecipIntensity)) > 0.15 ||
					cur.Precip != last.Precip && last.PrecipIntensity > 0.25 && cur.PrecipIntensity > 0.25 {
					t.Fatalf("day %d anchor %d transition jump at step %d: %+v -> %+v", day, a, step, last, cur)
				}
				last = cur
			}
			// After one game hour the segment has reached its target profile.
			settled := WeatherAt(seed, start+weatherTransitionUS, season)
			seg := weatherRawAt(seed, start, season)
			target := weatherProfileFor(seg.kind)
			if settled.Kind != seg.kind || !weatherApprox(settled.Cloud, target.cloud) ||
				!weatherApprox(settled.Fog, target.fog) || settled.Precip != target.precip ||
				!weatherApprox(settled.PrecipIntensity, target.intensity) {
				t.Fatalf("day %d anchor %d after 1h = %+v, want %+v", day, a, settled, target)
			}
		}
	}

	// Find a clear/fair -> rain transition and a rain -> clear/fair stop and
	// verify cloud leads into rain, while rain clears before the cloud does.
	findTransitions := func(season int) (rainStart, rainStop int64, okStart, okStop bool) {
		for day := int64(0); day < 40 && !(okStart && okStop); day++ {
			for a := 0; a < weatherAnchorCount; a++ {
				start := weatherAnchorStart(seed, day, a)
				raw := weatherRawAt(seed, start, season)
				prev, has := weatherPrevRaw(seed, raw, season)
				if !has {
					continue
				}
				pp := weatherProfileFor(prev.kind)
				np := weatherProfileFor(raw.kind)
				if pp.precip == PrecipitationNone && np.precip != PrecipitationNone && !okStart {
					rainStart, okStart = start, true
				}
				if pp.precip != PrecipitationNone && np.precip == PrecipitationNone && !okStop {
					rainStop, okStop = start, true
				}
			}
		}
		return
	}
	rainStart, rainStop, okStart, okStop := findTransitions(season)
	if !okStart || !okStop {
		t.Fatal("could not find rain start and rain stop transitions")
	}
	early := WeatherAt(seed, rainStart+weatherHourUS/4, season)
	late := WeatherAt(seed, rainStart+3*weatherHourUS/4, season)
	if early.Cloud <= 0.10 || early.PrecipIntensity > 0.02 {
		t.Fatalf("rain start did not raise cloud before rain: early=%+v", early)
	}
	if late.PrecipIntensity <= early.PrecipIntensity {
		t.Fatalf("rain amount did not rise in the second half: early=%+v late=%+v", early, late)
	}
	stopEarly := WeatherAt(seed, rainStop+weatherHourUS/4, season)
	stopLate := WeatherAt(seed, rainStop+3*weatherHourUS/4, season)
	from := WeatherAt(seed, rainStop-1, season)
	if stopEarly.PrecipIntensity >= from.PrecipIntensity*0.6 {
		t.Fatalf("rain did not drop early after stop anchor: before=%+v early=%+v", from, stopEarly)
	}
	if stopLate.Cloud >= stopEarly.Cloud-0.02 {
		t.Fatalf("cloud did not keep dispersing in the second half: early=%+v late=%+v", stopEarly, stopLate)
	}
}

func TestWeatherClearLeavesLightingUnchangedAndCloudsChangeCharacter(t *testing.T) {
	for _, season := range allSeasons {
		tod := float32(10*60+5) / 1440
		base := LightingAt(tod, season)
		if got := ApplyWeather(base, WeatherLocked(WeatherClear)); got != base {
			t.Fatalf("season %d clear weather changed 0.2.0 lighting: %+v vs %+v", season, got, base)
		}
		if got := ApplyWeather(base, WeatherState{}); got != base {
			t.Fatalf("season %d zero weather state changed lighting", season)
		}
		cloudy := ApplyWeather(base, WeatherLocked(WeatherCloudy))
		overcast := ApplyWeather(base, WeatherLocked(WeatherOvercast))
		if !(base.SunIntensity > cloudy.SunIntensity && cloudy.SunIntensity > overcast.SunIntensity) {
			t.Fatalf("season %d direct light did not fall with cloud: base=%v cloudy=%v overcast=%v",
				season, base.SunIntensity, cloudy.SunIntensity, overcast.SunIntensity)
		}
		if !(cloudy.Ambient[0]+cloudy.Ambient[1]+cloudy.Ambient[2] > base.Ambient[0]+base.Ambient[1]+base.Ambient[2]) {
			t.Fatalf("season %d overcast ambient did not lift diffuse fill: base=%v cloudy=%v", season, base.Ambient, cloudy.Ambient)
		}
		if !(base.DayShadow > cloudy.DayShadow && cloudy.DayShadow > overcast.DayShadow) {
			t.Fatalf("season %d directional shadow did not soften: base=%v cloudy=%v overcast=%v",
				season, base.DayShadow, cloudy.DayShadow, overcast.DayShadow)
		}
		if base.ShadowOpacity != overcast.ShadowOpacity {
			t.Fatalf("season %d weather changed contact shadow opacity: base=%v overcast=%v", season, base.ShadowOpacity, overcast.ShadowOpacity)
		}
		if overcast.Sky == base.Sky || overcast.Sky[2] <= overcast.Sky[0] {
			t.Fatalf("season %d overcast sky not cool-shifted: base=%v overcast=%v", season, base.Sky, overcast.Sky)
		}
		if overcast.FogRate <= base.FogRate {
			t.Fatalf("season %d overcast fog rate did not rise: base=%v overcast=%v", season, base.FogRate, overcast.FogRate)
		}
		// Warm vegetation/season key is retained rather than grayscale: the
		// warm red/blue relationship of the direct and ambient light survives.
		if base.SunColor[0] > base.SunColor[2] && overcast.SunColor[0] <= overcast.SunColor[2] {
			t.Fatalf("season %d overcast flattened warm direct key to grey: base=%v overcast=%v", season, base.SunColor, overcast.SunColor)
		}
		// Night receives limited extra dimming and no ambient darkening.
		night := LightingAt(0, season)
		nightOvercast := ApplyWeather(night, WeatherLocked(WeatherOvercast))
		if nightOvercast.SunIntensity < night.SunIntensity*0.5 {
			t.Fatalf("season %d overcast dimmed moonlight too far: base=%v weather=%v", season, night.SunIntensity, nightOvercast.SunIntensity)
		}
		nBase := lum3(night.Ambient)
		nWeather := lum3(nightOvercast.Ambient)
		if nWeather < nBase {
			t.Fatalf("season %d overcast darkened night ambient: %.4f -> %.4f", season, nBase, nWeather)
		}
	}
	// Rain before (cloud rising without precipitation) still dims and cools
	// the valley without flattening the daytime character.
	base := LightingAt(0.42, mapgen.SeasonSpring)
	rainBefore := ApplyWeather(base, WeatherState{Kind: WeatherLightRain, Cloud: 0.78, PrecipIntensity: 0, Fog: 0.10, Progress: 0.4})
	if !(rainBefore.SunIntensity < base.SunIntensity && rainBefore.SunIntensity > 0) {
		t.Fatalf("rain-before did not dim direct light: %v -> %v", base.SunIntensity, rainBefore.SunIntensity)
	}
	if lum3(rainBefore.Sky) >= lum3(base.Sky) {
		t.Fatalf("rain-before sky did not dim: base=%v weather=%v", base.Sky, rainBefore.Sky)
	}
}

func TestWeatherIconPriorityAndParsing(t *testing.T) {
	cases := []struct {
		name string
		w    WeatherState
		want WeatherKind
	}{
		{"clear", WeatherLocked(WeatherClear), WeatherClear},
		{"fair", WeatherLocked(WeatherFair), WeatherFair},
		{"cloudy", WeatherLocked(WeatherCloudy), WeatherCloudy},
		{"overcast", WeatherLocked(WeatherOvercast), WeatherOvercast},
		{"light rain", WeatherLocked(WeatherLightRain), WeatherLightRain},
		{"heavy rain", WeatherLocked(WeatherHeavyRain), WeatherHeavyRain},
		{"light snow", WeatherLocked(WeatherLightSnow), WeatherLightSnow},
		{"heavy snow", WeatherLocked(WeatherHeavySnow), WeatherHeavySnow},
		{"fog", WeatherLocked(WeatherFog), WeatherFog},
		{"precip beats fog and cloud", WeatherState{Cloud: 1, Fog: 0.9, Precip: PrecipitationRain, PrecipIntensity: 0.2}, WeatherLightRain},
		{"obvious fog beats cloud", WeatherState{Cloud: 1, Fog: 0.5}, WeatherFog},
		{"cloud when fog weak", WeatherState{Cloud: 0.8, Fog: 0.2}, WeatherOvercast},
	}
	for _, tc := range cases {
		if got := tc.w.IconKind(); got != tc.want {
			t.Fatalf("%s: IconKind = %s, want %s", tc.name, got, tc.want)
		}
	}
	for _, k := range []WeatherKind{WeatherClear, WeatherFair, WeatherCloudy, WeatherOvercast, WeatherLightRain, WeatherHeavyRain, WeatherLightSnow, WeatherHeavySnow, WeatherFog} {
		got, err := ParseWeatherKind(k.String())
		if err != nil || got != k {
			t.Fatalf("ParseWeatherKind(%q) = %v, %v", k.String(), got, err)
		}
	}
	if _, err := ParseWeatherKind("blizzard"); err == nil {
		t.Fatal("invalid weather name accepted")
	}
}
