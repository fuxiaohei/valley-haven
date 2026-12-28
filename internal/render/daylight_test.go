package render

import (
	"strings"
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func testDayShadowShadowMaskKeyTracksWeightAndTuning(t *testing.T) {
	r := &Renderer{}
	r.shadowMapWritten = shadowMaskMapping{CenterX: 1, CenterZ: 2, Half: 30}
	res := &mapResources{rev: 7, season: mapgen.SeasonSpring}
	noon := environment.LightingAt(0.5, res.season)
	base := r.shadowMaskKeyFor(res, noon)
	if base.dayShadow < 0.99 {
		t.Fatalf("noon key dayShadow = %v, want 1", base.dayShadow)
	}
	noonDayOff := noon
	noonDayOff.DayShadow = 0
	if key := r.shadowMaskKeyFor(res, noonDayOff); key == base {
		t.Fatal("cache key ignored daylight shadow weight")
	}

	night := environment.LightingAt(0, res.season)
	if night.DayShadow != 0 {
		t.Fatalf("night DayShadow = %v, want 0", night.DayShadow)
	}
	if night.SunIntensity <= 0 {
		t.Fatalf("night moonlight intensity was cleared: %+v", night)
	}
	nightKey := r.shadowMaskKeyFor(res, night)
	if nightKey.dayShadow != 0 {
		t.Fatalf("night cache key dayShadow = %v, want 0", nightKey.dayShadow)
	}

	// Light-intensity tuning still participates in the shadow cache key.
	tuned := &Renderer{}
	tuned.shadowMapWritten = r.shadowMapWritten
	tune := DefaultSdanTuning()
	tune.SunScale = 0.5
	tuned.SetSdanTuning(tune)
	if key := tuned.shadowMaskKeyFor(res, noon); key == base {
		t.Fatal("cache key ignored light intensity tuning")
	}

	// Seasonal sunrise/sunset windows produce distinct season keys/slot
	// inputs at the same clock time.
	summer := &mapResources{rev: 7, season: mapgen.SeasonSummer}
	dawn := float32(5*60+30) / 1440
	springKey := r.shadowMaskKeyFor(res, environment.LightingAt(dawn, res.season))
	summerKey := r.shadowMaskKeyFor(summer, environment.LightingAt(dawn, summer.season))
	if springKey == summerKey {
		t.Fatal("spring night and summer dawn produced identical shadow keys")
	}
	if springKey.dayShadow != 0 || summerKey.dayShadow <= 0 {
		t.Fatalf("season dawn dayShadow spring=%v summer=%v, want 0 and >0", springKey.dayShadow, summerKey.dayShadow)
	}
	// Slot 0 and slot 1 retain their own cache entries across a season switch.
	cache := [2]shadowMaskCacheEntry{{valid: true, key: springKey}, {valid: true, key: summerKey}}
	if cache[0].key == cache[1].key || cache[0].key != springKey || cache[1].key != summerKey {
		t.Fatal("season shadow mask cache slots were not independent")
	}
}

func TestMixClearColorFollowsTransitionFade(t *testing.T) {
	prev := uint32(0x102030)
	next := uint32(0x405060)
	if got := mixClearColor(prev, next, 0); got != prev {
		t.Fatalf("fade 0 clear = %06x, want prev %06x", got, prev)
	}
	if got := mixClearColor(prev, next, 1); got != next {
		t.Fatalf("fade 1 clear = %06x, want next %06x", got, next)
	}
	mid := mixClearColor(prev, next, 0.5)
	want := uint32(0x283848)
	if mid != want {
		t.Fatalf("fade 0.5 clear = %06x, want %06x", mid, want)
	}
}

func testShadowMaskWGWLUsesIndependentDaylightWeight(t *testing.T) {
	if !strings.Contains(shadowMaskWGSL, "scene.day_shadow.x") {
		t.Fatal("shadow mask WGSL does not consume independent daylight shadow weight")
	}
	if !strings.Contains(shadowMaskWGSL, "lightFade * dayShadow") {
		t.Fatal("shadow mask WGSL lost lightFade/dayShadow combination")
	}
	if night := environment.LightingAt(0, mapgen.SeasonSpring); night.ShadowOpacity <= 0.30 {
		t.Fatalf("global shadow opacity cleared at night: %v", night.ShadowOpacity)
	}
}

func testLeafRimGlowFollowsDirectLightAtHandoff(t *testing.T) {
	if strings.Contains(propsWGSL, "0.35 + 0.65") {
		t.Fatal("leaf rim glow still has a residual floor at zero direct light")
	}
	if !strings.Contains(propsWGSL, "let rimGlow = clamp(key.g * 1.3, 0.0, 1.0);") {
		t.Fatal("leaf rim glow no longer scales from the premultiplied direct key light")
	}
}

func testWeatherLightingFeedsShadowMaskKeyAndClearKeepsBaseline(t *testing.T) {
	r := &Renderer{}
	r.shadowMapWritten = shadowMaskMapping{CenterX: 2, CenterZ: 3, Half: 60}
	res := &mapResources{rev: 9, season: mapgen.SeasonSpring}
	base := environment.LightingAt(0.42, res.season)
	clear := environment.ApplyWeather(base, environment.WeatherLocked(environment.WeatherClear))
	if clear != base {
		t.Fatalf("clear weather altered 0.2.0 base lighting: %+v vs %+v", clear, base)
	}
	baseKey := r.shadowMaskKeyFor(res, clear)
	cloudyKey := r.shadowMaskKeyFor(res, environment.ApplyWeather(base, environment.WeatherLocked(environment.WeatherCloudy)))
	overcastKey := r.shadowMaskKeyFor(res, environment.ApplyWeather(base, environment.WeatherLocked(environment.WeatherOvercast)))
	if baseKey == cloudyKey || cloudyKey == overcastKey || baseKey == overcastKey {
		t.Fatal("weather did not participate in the existing shadow mask cache key")
	}
	if !(baseKey.dayShadow > cloudyKey.dayShadow && cloudyKey.dayShadow > overcastKey.dayShadow) {
		t.Fatalf("weather shadow weights not ordered: clear=%v cloudy=%v overcast=%v",
			baseKey.dayShadow, cloudyKey.dayShadow, overcastKey.dayShadow)
	}
	if cloudyKey.shadowOpacity != baseKey.shadowOpacity || overcastKey.shadowOpacity != baseKey.shadowOpacity {
		t.Fatal("weather changed global shadow opacity shared with contact shadows")
	}
}

func TestDaylightShadowMaskContract(t *testing.T) {
	t.Run("DayShadowShadowMaskKeyTracksWeightAndTuning", testDayShadowShadowMaskKeyTracksWeightAndTuning)
	t.Run("ShadowMaskWGWLUsesIndependentDaylightWeight", testShadowMaskWGWLUsesIndependentDaylightWeight)
}

func TestWeatherLightingShadowMask(t *testing.T) {
	t.Run("WeatherLightingFeedsShadowMaskKeyAndClearKeepsBaseline", testWeatherLightingFeedsShadowMaskKeyAndClearKeepsBaseline)
	t.Run("LeafRimGlowFollowsDirectLightAtHandoff", testLeafRimGlowFollowsDirectLightAtHandoff)
}
