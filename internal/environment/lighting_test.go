package environment

import (
	"math"
	"testing"
	"time"

	"valleyhaven/internal/mapgen"
)

func lightLuminance(c [3]float32) float32 {
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

func effectiveLight(x DayLighting) float32 {
	sun := [3]float32{x.SunColor[0] * x.SunIntensity, x.SunColor[1] * x.SunIntensity, x.SunColor[2] * x.SunIntensity}
	return lightLuminance(sun) + lightLuminance(x.Ambient)
}

func TestLightingFollowsSunArc(t *testing.T) {
	morning := LightingAt(0.32, mapgen.SeasonEarly)
	noon := LightingAt(0.50, mapgen.SeasonEarly)
	evening := LightingAt(0.68, mapgen.SeasonEarly)
	midnight := LightingAt(0.0, mapgen.SeasonEarly)

	if morning.SunDir[0] <= 0.5 {
		t.Fatalf("morning sun should be in the east (+X): %v", morning.SunDir)
	}
	if evening.SunDir[0] >= -0.5 {
		t.Fatalf("evening sun should be in the west (-X): %v", evening.SunDir)
	}
	if noon.SunDir[1] < 0.8 {
		t.Fatalf("noon sun should be high overhead: %v", noon.SunDir)
	}
	if midnight.SunDir[1] < 0.5 || midnight.SunIntensity >= noon.SunIntensity*0.5 {
		t.Fatalf("midnight should use dim high moonlight: dir=%v intensity=%v", midnight.SunDir, midnight.SunIntensity)
	}
	if !(effectiveLight(noon) > effectiveLight(evening) && effectiveLight(evening) > effectiveLight(midnight)*3) {
		t.Fatalf("time lighting not darker toward night: noon=%.3f evening=%.3f midnight=%.3f",
			effectiveLight(noon), effectiveLight(evening), effectiveLight(midnight))
	}
	if lightLuminance(midnight.Sky) >= lightLuminance(noon.Sky)*0.4 {
		t.Fatalf("night sky not dark: %v vs %v", midnight.Sky, noon.Sky)
	}
	if midnight.ClearColor == noon.ClearColor {
		t.Fatal("clear/background color did not follow time of day")
	}
	if midnight.ShadowOpacity >= noon.ShadowOpacity || midnight.ShadowOpacity <= 0 {
		t.Fatalf("shadow opacity should soften at night, not vanish: noon=%v midnight=%v", noon.ShadowOpacity, midnight.ShadowOpacity)
	}

	// Low sun near the horizon is warmer than noon.
	golden := LightingAt(0.74, mapgen.SeasonEarly)
	if golden.SunIntensity <= 0 {
		t.Fatalf("golden-hour sun has no intensity: %+v", golden)
	}
	if golden.SunColor[0] <= golden.SunColor[2]+0.35 || noon.SunColor[0]-noon.SunColor[2] > golden.SunColor[0]-golden.SunColor[2] {
		t.Fatalf("sunset light not warmer than noon: golden=%v noon=%v", golden.SunColor, noon.SunColor)
	}
	if lightLuminance(golden.Sky) <= lightLuminance(midnight.Sky) {
		t.Fatalf("sunset sky should stay brighter than midnight: %v vs %v", golden.Sky, midnight.Sky)
	}
}

func TestLightingSeasonAndClockHelpers(t *testing.T) {
	cases := map[float32]string{0: "00:00", 0.25: "06:00", 0.5: "12:00", 0.75: "18:00", 0.42: "10:05"}
	for tod, want := range cases {
		if got := FormatClock(tod); got != want {
			t.Fatalf("FormatClock(%v) = %q, want %q", tod, got, want)
		}
	}
	if !IsDayTime(0.5, mapgen.SeasonEarly) || IsDayTime(0.0, mapgen.SeasonEarly) || IsDayTime(0.8, mapgen.SeasonEarly) {
		t.Fatal("IsDayTime misclassified noon/midnight/evening")
	}
	if tod, err := ParseTimeOfDay("06:30"); err != nil || math.Abs(float64(tod)-390.0/1440.0) > 1e-6 {
		t.Fatalf("ParseTimeOfDay(06:30) = %v, %v", tod, err)
	}
	if tod, err := ParseTimeOfDay("0.5"); err != nil || tod != 0.5 {
		t.Fatalf("ParseTimeOfDay(0.5) = %v, %v", tod, err)
	}
	for _, bad := range []string{"", "25:00", "12:99", "1.5", "abc"} {
		if _, err := ParseTimeOfDay(bad); err == nil {
			t.Fatalf("ParseTimeOfDay(%q) should fail", bad)
		}
	}

	winter := LightingAt(0.5, mapgen.SeasonDeepWinter)
	autumn := LightingAt(0.5, mapgen.SeasonEarly)
	if lightLuminance(winter.Ambient) <= lightLuminance(autumn.Ambient)*0.9 {
		t.Fatalf("deep winter noon ambient should stay cool/bright: winter=%v autumn=%v", winter.Ambient, autumn.Ambient)
	}
	if winter.ShadowTint[2] <= winter.ShadowTint[0] {
		t.Fatalf("deep winter shadow should stay blue-tinted: %v", winter.ShadowTint)
	}
}

func TestLightingSeasonsAreDistinct(t *testing.T) {
	seasons := []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	}
	seenSun := map[[3]float32]int{}
	seenSky := map[uint32]int{}
	for _, season := range seasons {
		noon := LightingAt(0.5, season)
		seenSun[noon.SunColor]++
		seenSky[noon.ClearColor]++
		if effectiveLight(noon) < 0.55 {
			t.Fatalf("season %d noon too dark: %.3f", season, effectiveLight(noon))
		}
		sunrise, sunset := DaylightWindow(season)
		morning := LightingAt(float32(sunrise+60)/1440, season)
		evening := LightingAt(float32(sunset-15)/1440, season)
		night := LightingAt(0.0, season)
		if !(effectiveLight(morning) > effectiveLight(night)*1.5 && effectiveLight(evening) > effectiveLight(night)*1.5) {
			t.Fatalf("season %d morning/evening/night not separated: %.3f %.3f %.3f", season,
				effectiveLight(morning), effectiveLight(evening), effectiveLight(night))
		}
		if lightLuminance(night.Sky) >= lightLuminance(noon.Sky)*0.5 {
			t.Fatalf("season %d night sky too bright: %v vs %v", season, night.Sky, noon.Sky)
		}
		if evening.SunColor[0] <= evening.SunColor[2]+0.15 {
			t.Fatalf("season %d evening sun should stay warm: %v", season, evening.SunColor)
		}
	}
	if len(seenSun) != len(seasons) {
		t.Fatalf("season noon sun colours are not distinct: %d unique for %d seasons", len(seenSun), len(seasons))
	}
	if len(seenSky) != len(seasons) {
		t.Fatalf("season noon skies are not distinct: %d unique for %d seasons", len(seenSky), len(seasons))
	}
	summer := LightingAt(0.5, mapgen.SeasonSummer)
	spring := LightingAt(0.5, mapgen.SeasonSpring)
	if lightLuminance(summer.Ambient) <= lightLuminance(spring.Ambient)*0.85 {
		t.Fatalf("summer ambient should stay rich, not dark: summer=%v spring=%v", summer.Ambient, spring.Ambient)
	}
	autumn := LightingAt(0.5, mapgen.SeasonEarly)
	if autumn.SunColor[0]-autumn.SunColor[2] <= spring.SunColor[0]-spring.SunColor[2] {
		t.Fatalf("early autumn sun should read warmer than spring: autumn=%v spring=%v", autumn.SunColor, spring.SunColor)
	}
	lateAutumn := LightingAt(0.5, mapgen.SeasonLate)
	if lightLuminance(lateAutumn.SunColor)*lateAutumn.SunIntensity >= lightLuminance(spring.SunColor)*spring.SunIntensity {
		t.Fatalf("late autumn direct light should be softer than spring: late=%v spring=%v", lateAutumn, spring)
	}
}

func finite3(v [3]float32) bool {
	for _, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return false
		}
	}
	return true
}

func norm3(v [3]float32) float32 {
	return float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
}

func testDaylightWindowPerSeason(t *testing.T) {
	cases := []struct {
		season       int
		sunriseMin   int
		sunsetMin    int
		daylightMins int
	}{
		{mapgen.SeasonSpring, 6 * 60, 18 * 60, 12 * 60},
		{mapgen.SeasonSummer, 5 * 60, 19 * 60, 14 * 60},
		{mapgen.SeasonEarly, 6 * 60, 18 * 60, 12 * 60},
		{mapgen.SeasonLate, 6*60 + 30, 17*60 + 30, 11 * 60},
		{mapgen.SeasonEarlyWinter, 7 * 60, 17 * 60, 10 * 60},
		{mapgen.SeasonDeepWinter, 7*60 + 30, 16*60 + 30, 9 * 60},
		{999, 6 * 60, 18 * 60, 12 * 60},
	}
	for _, tc := range cases {
		sunrise, sunset := DaylightWindow(tc.season)
		if sunrise != tc.sunriseMin || sunset != tc.sunsetMin {
			t.Fatalf("DaylightWindow(%d) = %d/%d, want %d/%d", tc.season, sunrise, sunset, tc.sunriseMin, tc.sunsetMin)
		}
		if sunset-sunrise != tc.daylightMins {
			t.Fatalf("season %d daylight = %d min, want %d", tc.season, sunset-sunrise, tc.daylightMins)
		}
	}
}

func testSolarAndLightingBoundariesPerSeason(t *testing.T) {
	seasons := []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	}
	for _, season := range seasons {
		sunrise, sunset := DaylightWindow(season)
		noonMin := (sunrise + sunset) / 2
		noonTod := float32(noonMin) / 1440
		srTod := float32(sunrise) / 1440
		ssTod := float32(sunset) / 1440

		// Half-open daylight windows, both by integer minute and by fraction.
		for _, tc := range []struct {
			minute int
			want   bool
		}{
			{sunrise - 1, false}, {sunrise, true},
			{sunset - 1, true}, {sunset, false},
		} {
			if got := IsDayTimeMinute(tc.minute, season); got != tc.want {
				t.Fatalf("season %d IsDayTimeMinute(%d) = %v, want %v", season, tc.minute, got, tc.want)
			}
		}
		if IsDayTime(srTod, season) != true || IsDayTime(ssTod, season) != false {
			t.Fatalf("season %d half-open IsDayTime sunrise=%v sunset=%v", season, IsDayTime(srTod, season), IsDayTime(ssTod, season))
		}

		// One minute before/after sunrise and sunset flips elevation signs and
		// keeps day flags correct.
		for _, tc := range []struct {
			minute   int
			wantDay  bool
			wantElev int // sign: -1 below horizon, +1 above
		}{
			{sunrise - 1, false, -1}, {sunrise + 1, true, 1},
			{sunset - 1, true, 1}, {sunset + 1, false, -1},
		} {
			solar := SolarAt(float32(tc.minute)/1440, season)
			if solar.IsDay != tc.wantDay {
				t.Fatalf("season %d SolarAt(min %d).IsDay = %v, want %v", season, tc.minute, solar.IsDay, tc.wantDay)
			}
			if tc.wantElev > 0 && solar.Elevation <= 0 || tc.wantElev < 0 && solar.Elevation >= 0 {
				t.Fatalf("season %d SolarAt(min %d).Elevation = %v, want sign %d", season, tc.minute, solar.Elevation, tc.wantElev)
			}
			light := LightingAt(float32(tc.minute)/1440, season)
			if !finite3(light.SunDir) || !finite3(light.Ambient) || !finite3(light.Sky) ||
				math.IsNaN(float64(light.SunIntensity)) || math.IsInf(float64(light.SunIntensity), 0) {
				t.Fatalf("season %d LightingAt(min %d) non-finite: %+v", season, tc.minute, light)
			}
			if norm3(light.SunDir) < 0.99 || norm3(light.SunDir) > 1.01 {
				t.Fatalf("season %d LightingAt(min %d).SunDir not normalized: %v", season, tc.minute, light.SunDir)
			}
		}

		// Noon is the highest point; both solar direction and direct light peak.
		noonSolar := SolarAt(noonTod, season)
		if !noonSolar.IsDay || noonSolar.Elevation < 0.99 || noonSolar.SunDir[1] < 0.8 {
			t.Fatalf("season %d noon solar = %+v, want high overhead", season, noonSolar)
		}
		noonLight := LightingAt(noonTod, season)
		for _, offset := range []float32{-1.0 / 1440, 1.0 / 1440} {
			near := SolarAt(noonTod+offset, season)
			if near.Elevation >= noonSolar.Elevation {
				t.Fatalf("season %d noon elevation %v not above offset %v", season, noonSolar.Elevation, near.Elevation)
			}
			nearLight := LightingAt(noonTod+offset, season)
			if nearLight.SunIntensity > noonLight.SunIntensity+1e-6 {
				t.Fatalf("season %d noon intensity %v below offset %v", season, noonLight.SunIntensity, nearLight.SunIntensity)
			}
		}

		// Midnight and both sides stay on the same continuous night arc.
		beforeMid := SolarAt((1440-1.0)/1440, season)
		mid := SolarAt(0, season)
		afterMid := SolarAt(1.0/1440, season)
		if beforeMid.IsDay || mid.IsDay || afterMid.IsDay {
			t.Fatalf("season %d midnight arc marked daytime", season)
		}
		if !(beforeMid.Angle < mid.Angle && mid.Angle < afterMid.Angle) {
			t.Fatalf("season %d midnight arc angles not increasing: %.4f %.4f %.4f",
				season, beforeMid.Angle, mid.Angle, afterMid.Angle)
		}
		if math.Abs(float64(mid.Angle-1.5*math.Pi)) > 1e-4 {
			t.Fatalf("season %d midnight angle = %v, want 1.5PI", season, mid.Angle)
		}
		if mid.Elevation > -0.99 || beforeMid.Elevation <= mid.Elevation || afterMid.Elevation <= mid.Elevation {
			t.Fatalf("season %d midnight elevation = %v (near midnight %v/%v)", season, mid.Elevation, beforeMid.Elevation, afterMid.Elevation)
		}

		// Small steps across sunrise, sunset and midnight must be continuous in
		// ambient/sky/effective brightness; at the sun/moon handoff direct
		// light and directional shadow weight are already gone even though the
		// primary direction itself is allowed to switch.
		eps := float32(0.0005)
		checkContinuity := func(boundary float32, before, at, after DayLighting) {
			check := func(name string, a, b DayLighting) {
				if math.Abs(float64(effectiveLight(a)-effectiveLight(b))) > 0.03 {
					t.Fatalf("season %d %s effective light jumped at %v: %.4f -> %.4f",
						season, name, boundary, effectiveLight(a), effectiveLight(b))
				}
				for i := 0; i < 3; i++ {
					if math.Abs(float64(a.Ambient[i]-b.Ambient[i])) > 0.03 {
						t.Fatalf("season %d %s ambient jumped at %v: %v -> %v", season, name, boundary, a.Ambient, b.Ambient)
					}
					if math.Abs(float64(a.Sky[i]-b.Sky[i])) > 0.08 {
						t.Fatalf("season %d %s sky jumped at %v: %v -> %v", season, name, boundary, a.Sky, b.Sky)
					}
				}
			}
			check("before", before, at)
			check("after", at, after)
		}
		for _, boundary := range []float32{srTod, ssTod} {
			before := LightingAt(boundary-eps, season)
			at := LightingAt(boundary, season)
			after := LightingAt(boundary+eps, season)
			checkContinuity(boundary, before, at, after)
			if at.SunIntensity > 1e-4 {
				t.Fatalf("season %d direct light at handoff %v = %v, want faded to zero", season, boundary, at.SunIntensity)
			}
			if at.ShadowOpacity > 0.31 {
				t.Fatalf("season %d directional shadow weight at handoff %v = %v, want gone", season, boundary, at.ShadowOpacity)
			}
		}
		// Midnight wraps to the same night arc with no color/brightness jump;
		// moonlight still lights the scene here.
		midBefore := LightingAt(-eps, season)
		midAt := LightingAt(0, season)
		midAfter := LightingAt(eps, season)
		checkContinuity(1440, midBefore, midAt, midAfter)
	}
}

func TestSolarDirectionCardinalAtKeyTimes(t *testing.T) {
	for _, season := range []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	} {
		sunrise, sunset := DaylightWindow(season)
		sr := SolarAt(float32(sunrise)/1440, season)
		ss := SolarAt(float32(sunset)/1440, season)
		noon := SolarAt(float32((sunrise+sunset)/2)/1440, season)
		mid := SolarAt(0, season)
		if sr.SunDir[0] < 0.9 {
			t.Fatalf("season %d sunrise dir = %v, want east +X", season, sr.SunDir)
		}
		if ss.SunDir[0] > -0.9 {
			t.Fatalf("season %d sunset dir = %v, want west -X", season, ss.SunDir)
		}
		if noon.SunDir[2] >= -0.5 {
			t.Fatalf("season %d noon dir = %v, want north -Z tilt", season, noon.SunDir)
		}
		if mid.MoonDir[1] < 0.8 {
			t.Fatalf("season %d midnight moon dir = %v, want high overhead", season, mid.MoonDir)
		}
	}
}

func testSolarFullDaySweepPerSeason(t *testing.T) {
	seasons := []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	}
	for _, season := range seasons {
		sunrise, sunset := DaylightWindow(season)
		for minute := 0; minute < MinutesPerDay; minute++ {
			tod := float32(minute) / 1440
			solar := SolarAt(tod, season)
			if math.IsNaN(float64(solar.Angle)) || math.IsInf(float64(solar.Angle), 0) ||
				math.IsNaN(float64(solar.Elevation)) || math.IsInf(float64(solar.Elevation), 0) {
				t.Fatalf("season %d minute %d non-finite solar angle/elevation: %+v", season, minute, solar)
			}
			if solar.Angle < 0 || solar.Angle > 2*math.Pi+1e-4 {
				t.Fatalf("season %d minute %d angle out of range: %v", season, minute, solar.Angle)
			}
			if !finite3(solar.SunDir) || !finite3(solar.MoonDir) ||
				norm3(solar.SunDir) < 0.99 || norm3(solar.SunDir) > 1.01 ||
				norm3(solar.MoonDir) < 0.99 || norm3(solar.MoonDir) > 1.01 {
				t.Fatalf("season %d minute %d direction not normalized/finite: sun=%v moon=%v",
					season, minute, solar.SunDir, solar.MoonDir)
			}
			wantDay := minute >= sunrise && minute < sunset
			if solar.IsDay != wantDay || IsDayTimeMinute(minute, season) != wantDay ||
				IsDayTime(tod, season) != wantDay {
				t.Fatalf("season %d minute %d day flag mismatch: solar=%v minute=%v tod=%v want=%v",
					season, minute, solar.IsDay, IsDayTimeMinute(minute, season), IsDayTime(tod, season), wantDay)
			}
			light := LightingAt(tod, season)
			if !finite3(light.SunDir) || !finite3(light.SunColor) || !finite3(light.Ambient) ||
				!finite3(light.Sky) || !finite3(light.ShadowTint) ||
				math.IsNaN(float64(light.SunIntensity)) || math.IsInf(float64(light.SunIntensity), 0) ||
				math.IsNaN(float64(light.ShadowOpacity)) || math.IsInf(float64(light.ShadowOpacity), 0) ||
				math.IsNaN(float64(light.FogRate)) || math.IsInf(float64(light.FogRate), 0) {
				t.Fatalf("season %d minute %d non-finite lighting: %+v", season, minute, light)
			}
			if norm3(light.SunDir) < 0.99 || norm3(light.SunDir) > 1.01 {
				t.Fatalf("season %d minute %d lighting dir not normalized: %v", season, minute, light.SunDir)
			}
			if light.SunIntensity < 0 || light.ShadowOpacity < 0 || light.FogRate < 0 {
				t.Fatalf("season %d minute %d negative lighting coefficient: %+v", season, minute, light)
			}
		}
	}
}

func TestLightingPhaseCharacterPerSeason(t *testing.T) {
	for _, season := range []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	} {
		sunrise, sunset := DaylightWindow(season)
		dawn := LightingAt(float32(sunrise+15)/1440, season)
		morning := LightingAt(float32(sunrise+(sunset-sunrise)/12)/1440, season)
		noon := LightingAt(float32((sunrise+sunset)/2)/1440, season)
		dusk := LightingAt(float32(sunset-15)/1440, season)
		night := LightingAt(0, season)

		// Dawn reads cool pink and dusk reads orange: both lift red over blue,
		// but dusk is the more orange (lower green/red ratio) of the two.
		if dawn.Sky[0] <= dawn.Sky[2] || dusk.Sky[0] <= dusk.Sky[2] {
			t.Fatalf("season %d dawn/dusk sky not warm: dawn=%v dusk=%v", season, dawn.Sky, dusk.Sky)
		}
		if dusk.Sky[1]/dusk.Sky[0] >= dawn.Sky[1]/dawn.Sky[0] {
			t.Fatalf("season %d dusk sky not more orange than dawn: dawn=%v dusk=%v", season, dawn.Sky, dusk.Sky)
		}
		// Morning and pre-sunset direct light both read warm gold/amber.
		if morning.SunIntensity <= 0 || morning.SunColor[0] <= morning.SunColor[2]+0.15 {
			t.Fatalf("season %d morning direct light not warm: %+v", season, morning)
		}
		if dusk.SunIntensity <= 0 || dusk.SunColor[0] <= dusk.SunColor[2]+0.15 {
			t.Fatalf("season %d dusk direct light not warm: %+v", season, dusk)
		}
		// Noon is the brightest direct state; night is blue-grey moonlight.
		if noon.SunIntensity <= morning.SunIntensity || noon.SunIntensity <= dusk.SunIntensity {
			t.Fatalf("season %d noon intensity %.3f not above morning %.3f / dusk %.3f",
				season, noon.SunIntensity, morning.SunIntensity, dusk.SunIntensity)
		}
		if night.SunIntensity <= 0 || night.SunColor[2] <= night.SunColor[0] {
			t.Fatalf("season %d night moonlight not blue: %+v", season, night)
		}
		if night.Ambient[2] <= night.Ambient[0] || night.Sky[2] <= night.Sky[0] {
			t.Fatalf("season %d night ambient/sky not blue-grey: ambient=%v sky=%v", season, night.Ambient, night.Sky)
		}
		if effectiveLight(night)*2 >= effectiveLight(noon) {
			t.Fatalf("season %d night not clearly darker than noon: night=%.3f noon=%.3f",
				season, effectiveLight(night), effectiveLight(noon))
		}
	}
}

func TestDayShadowWeightFadesBeforeSunsetAndIsZeroAtNight(t *testing.T) {
	for _, season := range []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	} {
		sunrise, sunset := DaylightWindow(season)
		noon := LightingAt(float32((sunrise+sunset)/2)/1440, season)
		midnight := LightingAt(0, season)
		sunriseExact := LightingAt(float32(sunrise)/1440, season)
		sunsetExact := LightingAt(float32(sunset)/1440, season)
		sunriseBefore := LightingAt(float32(sunrise-1)/1440, season)
		sunriseAfter := LightingAt(float32(sunrise+1)/1440, season)
		sunsetBefore := LightingAt(float32(sunset-1)/1440, season)
		sunsetAfter := LightingAt(float32(sunset+1)/1440, season)
		if noon.DayShadow < 0.99 {
			t.Fatalf("season %d noon DayShadow = %v, want 1", season, noon.DayShadow)
		}
		if midnight.DayShadow != 0 {
			t.Fatalf("season %d midnight DayShadow = %v, want 0", season, midnight.DayShadow)
		}
		if midnight.SunIntensity <= 0 {
			t.Fatalf("season %d midnight moonlight removed: %+v", season, midnight)
		}
		if sunriseExact.DayShadow != 0 || sunsetExact.DayShadow != 0 {
			t.Fatalf("season %d boundary DayShadow = sunrise %v sunset %v, want 0",
				season, sunriseExact.DayShadow, sunsetExact.DayShadow)
		}
		if sunriseBefore.DayShadow != 0 || sunriseAfter.DayShadow <= 0 {
			t.Fatalf("season %d sunrise DayShadow = before %v after %v", season, sunriseBefore.DayShadow, sunriseAfter.DayShadow)
		}
		if sunsetBefore.DayShadow <= 0 || sunsetAfter.DayShadow != 0 {
			t.Fatalf("season %d sunset DayShadow = before %v after %v", season, sunsetBefore.DayShadow, sunsetAfter.DayShadow)
		}
	}
}

func testClockToSolarDaylightBoundariesAllSeasons(t *testing.T) {
	seasons := []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	}
	for _, season := range seasons {
		sunrise, sunset := DaylightWindow(season)
		for _, minute := range []int{sunrise - 1, sunrise, sunrise + 1, sunset - 1, sunset, sunset + 1} {
			want := minute >= sunrise && minute < sunset
			c := NewClock(DefaultDayLength)
			c.SetMinute(minute)
			solar := SolarAt(c.Fraction(), season)
			if solar.IsDay != want {
				t.Fatalf("season %d minute %d: SolarAt(Clock.Fraction()) IsDay=%v, want %v (fraction=%v)",
					season, minute, solar.IsDay, want, c.Fraction())
			}
			if got := IsDayTimeMinute(minute, season); got != want {
				t.Fatalf("season %d minute %d IsDayTimeMinute=%v, want %v", season, minute, got, want)
			}
			if minute == sunrise && solar.Angle > 1e-4 {
				t.Fatalf("season %d sunrise angle = %v, want 0", season, solar.Angle)
			}
			if minute == sunset {
				if math.Abs(float64(solar.Angle-math.Pi)) > 1e-4 {
					t.Fatalf("season %d sunset angle = %v, want PI", season, solar.Angle)
				}
			}
		}
		// Deep-autumn 06:30 / 17:30 were the P2-2 mismatch cases.
		if season == mapgen.SeasonLate {
			c := NewClock(DefaultDayLength)
			c.SetMinute(6*60 + 30)
			if !SolarAt(c.Fraction(), season).IsDay {
				t.Fatal("deep autumn 06:30 renders as night while HUD says day")
			}
			c.SetMinute(17*60 + 30)
			if SolarAt(c.Fraction(), season).IsDay {
				t.Fatal("deep autumn 17:30 renders as day while HUD says night")
			}
		}
	}
}

func TestDayLengthSingleSource(t *testing.T) {
	if math.Abs(DayLengthSeconds-360.0) > 1e-6 {
		t.Fatalf("DayLengthSeconds = %v, want 360", DayLengthSeconds)
	}
	if time.Duration(DayLengthSeconds*float64(time.Second)) != DefaultDayLength {
		t.Fatalf("DayLengthSeconds %v does not match DefaultDayLength %v", DayLengthSeconds, DefaultDayLength)
	}
}

func TestMorningGoldAndAfternoonWarmDistinctFromNoon(t *testing.T) {
	warmth := func(c [3]float32) float32 { return c[0] - c[2] }
	for _, season := range []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	} {
		morning := LightingAt(float32(10*60+5)/1440, season)
		noon := LightingAt(0.5, season)
		afternoon := LightingAt(float32(16*60)/1440, season)
		if warmth(morning.SunColor) <= warmth(noon.SunColor)+0.04 {
			t.Fatalf("season %d morning direct light not distinctly warmer than noon: morning=%v noon=%v",
				season, morning.SunColor, noon.SunColor)
		}
		if warmth(afternoon.SunColor) <= warmth(noon.SunColor)+0.02 {
			t.Fatalf("season %d afternoon direct light not warming toward sunset: afternoon=%v noon=%v",
				season, afternoon.SunColor, noon.SunColor)
		}
		// Ambient shifts warm in the morning relative to the neutral noon tone.
		morningRatio := morning.Ambient[0] / morning.Ambient[2]
		noonRatio := noon.Ambient[0] / noon.Ambient[2]
		if morningRatio <= noonRatio+0.03 {
			t.Fatalf("season %d morning ambient not warmer than noon: ratio %.3f vs %.3f",
				season, morningRatio, noonRatio)
		}
		sunrise, _ := DaylightWindow(season)
		dawn := LightingAt(float32(sunrise+15)/1440, season)
		if !(dawn.Sky[0] > dawn.Sky[2] && dawn.Sky[2] > dawn.Sky[1]) {
			t.Fatalf("season %d dawn sky not cool pink (R>B>G): %v", season, dawn.Sky)
		}
	}
}

func TestNightAmbientLiftedForReadability(t *testing.T) {
	for _, season := range []int{
		mapgen.SeasonSpring, mapgen.SeasonSummer, mapgen.SeasonEarly,
		mapgen.SeasonLate, mapgen.SeasonEarlyWinter, mapgen.SeasonDeepWinter,
	} {
		base := lightingBase(season)
		night := LightingAt(0, season)
		want := lightLuminance(scale3([3]float32{0.30, 0.42, 0.78}, base.nightIntensity*1.07))
		got := lightLuminance(night.Ambient)
		if math.Abs(float64(got-want)) > 1e-5 {
			t.Fatalf("season %d night ambient luminance = %.4f, want %.4f", season, got, want)
		}
	}
}

func TestLightingSeasonalBoundaries(t *testing.T) {
	t.Run("DaylightWindowPerSeason", testDaylightWindowPerSeason)
	t.Run("SolarAndLightingBoundariesPerSeason", testSolarAndLightingBoundariesPerSeason)
	t.Run("SolarFullDaySweepPerSeason", testSolarFullDaySweepPerSeason)
	t.Run("ClockToSolarDaylightBoundariesAllSeasons", testClockToSolarDaylightBoundariesAllSeasons)
}
