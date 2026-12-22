package environment

import (
	"math"
	"testing"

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
	if !IsDayTime(0.5) || IsDayTime(0.0) || IsDayTime(0.8) {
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
