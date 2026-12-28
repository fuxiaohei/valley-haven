package render

import (
	"math"
	"strings"
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func testAtmosphereUniformPackingAndPreviewZero(t *testing.T) {
	in := environment.Atmosphere{CloudOffsetX: 12.5, CloudOffsetZ: -3.25, CloudShadow: 0.30, LowFog: 0.55}
	if got := packSceneAtmosphere(in); !near4(got, [4]float32{12.5, -3.25, 0.30, 0.55}) {
		t.Fatalf("packSceneAtmosphere = %v, want offset/strength/low fog order", got)
	}
	// Values are clamped at the uniform boundary: cloud shadow never exceeds
	// its 0.30 budget and fog stays 0..1.
	if got := packSceneAtmosphere(environment.Atmosphere{CloudShadow: 3, LowFog: -0.4}); !near4(got, [4]float32{0, 0, 1, 0}) {
		t.Fatalf("clamped atmosphere = %v, want [0 0 1 0]", got)
	}
	// Preview keeps the pre-0.2.3 baseline: its atmosphere vec4 is all zero and
	// the aerial-perspective gate is off.
	st := previewSceneState(0.42, mapgen.SeasonSpring)
	if st.atmosphere != ([4]float32{}) {
		t.Fatalf("preview atmosphere = %v, want zero", st.atmosphere)
	}
	if st.aerial != 0 || st.precip != ([4]float32{}) {
		t.Fatalf("preview gate/precip = %v/%v, want off/zero", st.aerial, st.precip)
	}
	if st.light != environment.LightingAt(0.42, mapgen.SeasonSpring) {
		t.Fatal("preview lost its fixed LightingAt sample")
	}
}

func testAtmosphereFrameTimePerSeasonAndFixtureSwitch(t *testing.T) {
	minute := environment.MicrosecondsPerMinute
	ft := FrameTime{
		WorldUS:            375 * minute, // spring 06:15, sunrise+15 peak
		Seed:               427,
		WeatherOverride:    environment.WeatherCloudy,
		HasWeatherOverride: true,
	}
	seasonSide := func(season int) (environment.WeatherState, environment.DayLighting, environment.Atmosphere) {
		w := ft.weatherAt(season)
		base := environment.LightingAt(environment.DayFraction(ft.WorldUS), season)
		return w, base, ft.atmosphereAt(season, w, base)
	}
	sw, sb, spring := seasonSide(mapgen.SeasonSpring)
	ww, wb, winter := seasonSide(mapgen.SeasonDeepWinter)
	// Same cloud position on both crossfade sides.
	if spring.CloudOffsetX != winter.CloudOffsetX || spring.CloudOffsetZ != winter.CloudOffsetZ {
		t.Fatalf("season sides use different cloud offsets: spring=(%v,%v) winter=(%v,%v)",
			spring.CloudOffsetX, spring.CloudOffsetZ, winter.CloudOffsetX, winter.CloudOffsetZ)
	}
	// Each side follows its own sunrise window: 06:15 is spring's fog peak,
	// but deep winter is still before its 06:30 window start.
	if spring.LowFog < 0.99 || winter.LowFog != ww.Fog {
		t.Fatalf("per-season sunrise fog wrong: spring %.3f winter %.3f (want weather fog only %.3f)", spring.LowFog, winter.LowFog, ww.Fog)
	}
	// And its own daylight weight: spring is just after sunrise, deep winter
	// is before it, so the cloud shadow is zero on the winter side.
	if !(spring.CloudShadow > 0) || winter.CloudShadow != 0 {
		t.Fatalf("per-season cloud daylight wrong: spring %.4f winter %.4f", spring.CloudShadow, winter.CloudShadow)
	}
	if sb.DayShadow <= 0 || wb.DayShadow != 0 {
		t.Fatalf("test assumption broken: spring DayShadow %.3f winter %.3f", sb.DayShadow, wb.DayShadow)
	}
	// The renderer builds the shared uniform state per side from the same
	// weather/surface/base inputs and carries a 1 aerial gate in production.
	r := &Renderer{}
	st := r.sceneStateAt(ft, mapgen.SeasonSpring, sw, environment.SurfaceState{}, sb)
	if st.atmosphere != packSceneAtmosphere(spring) || st.aerial != 1 {
		t.Fatalf("production scene state atmosphere/aerial = %v/%v, want %v/1", st.atmosphere, st.aerial, packSceneAtmosphere(spring))
	}
	if st.precip != packSceneSurface(sw, environment.SurfaceState{}) {
		t.Fatal("scene state did not reuse the packed precipitation lane")
	}
	// A zero override reproduces the baseline: no cloud, no fog, no aerial.
	r.SetAtmosphereFixture(&environment.Atmosphere{})
	st = r.sceneStateAt(ft, mapgen.SeasonSpring, sw, environment.SurfaceState{}, sb)
	if st.atmosphere != ([4]float32{}) || st.aerial != 0 {
		t.Fatalf("effects-off fixture = %v/%v, want zero/0", st.atmosphere, st.aerial)
	}
	// A non-zero override replaces the computed values for both sides and
	// keeps the aerial gate on (this is how a shot advances only the cloud).
	override := environment.Atmosphere{CloudOffsetX: spring.CloudOffsetX + 12, CloudOffsetZ: spring.CloudOffsetZ, CloudShadow: spring.CloudShadow, LowFog: spring.LowFog}
	r.SetAtmosphereFixture(&override)
	overrideCopy := override
	override.CloudShadow = 9 // prove the renderer keeps a copy, not the pointer
	for _, season := range []int{mapgen.SeasonSpring, mapgen.SeasonDeepWinter} {
		w, base, _ := seasonSide(season)
		st = r.sceneStateAt(ft, season, w, environment.SurfaceState{}, base)
		if st.atmosphere != packSceneAtmosphere(overrideCopy) || st.aerial != 1 {
			t.Fatalf("override season %d = %v/%v, want forced atmosphere/1", season, st.atmosphere, st.aerial)
		}
	}
	r.SetAtmosphereFixture(nil)
	if r.atmosphereFixture != nil {
		t.Fatal("nil fixture did not restore automatic atmosphere")
	}
}

func testAtmosphereShaderGuards(t *testing.T) {
	for _, need := range []string{
		"fn cloud_shadow_direct(world_pos: vec3<f32>) -> f32",
		"let field = (world_pos.xz + scene.atmosphere.xy) * (1.0 / 45.0);",
		"let strength = clamp(scene.atmosphere.z, 0.0, 0.30);",
		"return 1.0 - strength * cover;",
		"fn low_fog_density(world_pos: vec3<f32>) -> f32",
		"let rise = world_pos.y - scene.misc.y;",
		"let altitude = 1.0 - smoothstep(1.0, 7.0, rise);",
		"let near_cap = mix(0.10, 0.22, smoothstep(0.0, 110.0, d)) * (1.0 + water_boost);",
		"* (1.0 - 0.30 * clamp(fog / 0.48, 0.0, 1.0));",
		"let distance_air = min(fog + aerial * (1.0 - fog), 0.52);",
		"let local_cap = min(low_fog_density(world_pos) * near_cap, 0.34);",
		"let combined = max(distance_air, local_cap);",
		"let final_fog = max(combined, edge_fog);",
		"return mix(lit, sky_fog_color(), final_fog);",
		"fn stylized_light(base: vec3<f32>, normal: vec3<f32>, wrap: f32, hemi_lift: f32, direct: f32) -> vec3<f32>",
		"let sun = scene.sun_color.rgb * ndl * direct;",
		"fn sky_distance_fog_water(lit: vec3<f32>, world_pos: vec3<f32>, boost: f32) -> vec3<f32>",
	} {
		if !strings.Contains(commonWGSL, need) {
			t.Fatalf("common WGSL missing 0.2.3 atmosphere behavior: %s", need)
		}
	}
	// Terrain, props and water each sample the cloud field once per fragment
	// and pass it into their direct-light term instead of multiplying the
	// finished colour a second time.
	if got := strings.Count(strings.TrimPrefix(terrainWGSL, commonWGSL), "cloud_shadow_direct("); got != 1 {
		t.Fatalf("terrain must sample the cloud direct factor exactly once, got %d", got)
	}
	if got := strings.Count(strings.TrimPrefix(propsWGSL, commonWGSL), "cloud_shadow_direct("); got != 1 {
		t.Fatalf("props must sample the cloud direct factor exactly once, got %d", got)
	}
	if got := strings.Count(strings.TrimPrefix(waterWGSL, commonWGSL), "cloud_shadow_direct("); got != 1 {
		t.Fatalf("water must sample the cloud direct factor exactly once, got %d", got)
	}
	for _, need := range []string{
		"stylized_light(base, in.normal, 0.10, 0.0, cloud_direct)",
		"scene.sun_color.rgb * 0.30 * cloud_direct",
	} {
		if !strings.Contains(terrainWGSL, need) {
			t.Fatalf("terrain WGSL missing cloud direct use: %s", need)
		}
	}
	for _, need := range []string{
		"stylized_light(in.color, n, 0.12, 0.03, cloud_direct)",
		"let leafLight = amb * hemi + key * ndl * cloud_direct;",
		"scene.sun_color.rgb * 0.55 * cloud_direct",
		"rim * sunAmt * rimGlow * cloud_direct",
		"stylized_light(snow_col, n, 0.12, 0.03, cloud_direct)",
	} {
		if !strings.Contains(propsWGSL, need) {
			t.Fatalf("props WGSL missing cloud direct use: %s", need)
		}
	}
	for _, need := range []string{
		"let cloud_direct = cloud_shadow_direct(in.world_pos);",
		"fn water_env_light(direct: f32) -> vec3<f32>",
		"let envLight = water_env_light(cloud_direct);",
		"col = sky_distance_fog_water(col, in.world_pos, water_boost);",
	} {
		if !strings.Contains(waterWGSL, need) {
			t.Fatalf("water WGSL missing cloud/water-mist use: %s", need)
		}
	}
	// The low-fog cap is intentionally stronger on open low water only.
	if !strings.Contains(waterWGSL, "let low_lake = 1.0 - smoothstep(0.4, 2.2, lift);") {
		t.Fatal("water WGSL missing the low-elevation water mist gate")
	}
	// Preview and the effects-off fixture gate aerial perspective through
	// day_shadow.y; the shadow-mask WGSL must not subtract that channel.
	if strings.Contains(strings.TrimPrefix(shadowMaskWGSL, commonWGSL), "day_shadow.y") {
		t.Fatal("shadow mask must not read the new aerial-perspective gate")
	}
	// Guard the tiny fog/cloud coupling against accidental double dimming.
	if strings.Contains(commonWGSL, "scene.atmosphere.w * scene.atmosphere.w") {
		t.Fatal("atmosphere fog strength is squared unexpectedly")
	}
}

// The following three helpers mirror the 0.2.3 sky_fog_mix arithmetic so the
// additive aerial-perspective behavior can be checked numerically without a
// GPU. They must stay in sync with the shader constants guarded by
// TestAtmosphereShaderGuards (aerial 0.10, damping 0.30, fog cap 0.48,
// distance-air cap 0.52, full aerial at d>=120 m).
func testFogWeight(d, fogRate float32) float32 {
	fog := float32(1 - math.Exp(-float64(d)*float64(fogRate)*5.5))
	if fog < 0 {
		fog = 0
	}
	if fog > 0.48 {
		fog = 0.48
	}
	return fog
}

func testAerialWeight(d, fog, dayGate float32) float32 {
	t := (d - 5.0) / 115.0
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		t = 1
	}
	ss := t * t * (3 - 2*t)
	return ss * 0.10 * dayGate * (1.0 - 0.30*clamp01F32(fog/0.48))
}

func testFogComposite(fog, aerial, lowFog, edgeFog float32) float32 {
	distanceAir := fog + aerial*(1.0-fog)
	if distanceAir > 0.52 {
		distanceAir = 0.52
	}
	combined := distanceAir
	if lowFog > combined {
		combined = lowFog
	}
	if edgeFog > combined {
		combined = edgeFog
	}
	return combined
}

// TestAtmosphereAerialAddsToDistanceFog is the pure numeric guard for the r02
// P2-1 fix: at the reviewer's spring example (fogRate 0.00082, d=80 m, low fog
// off) the aerial term used to lose to distance fog under max(); now it must
// add 3..6 percentage points of mix weight, while the day gate (preview /
// effects-off fixture) and the map edge band keep their old behavior.
func TestAtmosphereAerialAddsToDistanceFog(t *testing.T) {
	const fogRate = float32(0.00082) // spring 0.2.3 base FogRate
	d := float32(80)
	fog := testFogWeight(d, fogRate)
	aerial := testAerialWeight(d, fog, 1)
	// The old composite (max of independent weights) would swallow the aerial
	// term entirely, which is exactly what the review measured.
	if aerial >= fog {
		t.Fatalf("aerial %.4f must be smaller than distance fog %.4f to prove the old max() bug", aerial, fog)
	}
	off := testFogComposite(fog, 0, 0, 0)
	on := testFogComposite(fog, aerial, 0, 0)
	gain := on - off
	if gain < 0.03 || gain > 0.06 {
		t.Fatalf("aerial adds %.4f mix weight at d=80 (fog %.4f aerial %.4f), want 3..6 percentage points", gain, fog, aerial)
	}
	// At the far end the increment stays in the 3..6 point band and is capped.
	farFog := testFogWeight(200, fogRate)
	farOn := testFogComposite(farFog, testAerialWeight(200, farFog, 1), 0, 0)
	if farGain := farOn - farFog; farGain < 0.03 || farGain > 0.06 || farOn > 0.52+1e-5 {
		t.Fatalf("far aerial = %.4f (fog %.4f gain %.4f), want 3..6 points and <=0.52", farOn, farFog, farGain)
	}
	// With the day gate off (preview or the effects-off fixture) nothing is
	// added: this is the exact 0.2.2 baseline composite.
	if got := testFogComposite(fog, testAerialWeight(d, fog, 0), 0, 0); got != off {
		t.Fatalf("day gate off composite = %.5f, want %.5f", got, off)
	}
	// The original 14 m edge band still wins over both layers.
	if got := testFogComposite(fog, aerial, fog*0.5, 0.55); got != 0.55 {
		t.Fatalf("edge band lost: %.4f, want 0.55", got)
	}
}

func testAtmosphereAerialShaderCompositeGuard(t *testing.T) {
	// Keep the CPU check above tied to the actual WGSL: the additive formula
	// must be present and the old swallowed-by-max expression must be gone.
	for _, need := range []string{
		"let aerial = smoothstep(5.0, 120.0, d) * 0.10 * scene.day_shadow.y",
		"* (1.0 - 0.30 * clamp(fog / 0.48, 0.0, 1.0));",
		"let distance_air = min(fog + aerial * (1.0 - fog), 0.52);",
		"let combined = max(distance_air, local_cap);",
		"let final_fog = max(combined, edge_fog);",
	} {
		if !strings.Contains(commonWGSL, need) {
			t.Fatalf("sky_fog_mix is missing the r02 additive aerial formula: %s", need)
		}
	}
	if strings.Contains(commonWGSL, "let air = min(max(local, aerial), 0.34);") ||
		strings.Contains(commonWGSL, "max(max(fog, air), edge_fog)") {
		t.Fatal("sky_fog_mix still contains the old max()-swallowed aerial composite")
	}
}

func TestAtmosphereUniformAndFrameTime(t *testing.T) {
	t.Run("AtmosphereUniformPackingAndPreviewZero", testAtmosphereUniformPackingAndPreviewZero)
	t.Run("AtmosphereFrameTimePerSeasonAndFixtureSwitch", testAtmosphereFrameTimePerSeasonAndFixtureSwitch)
}

func TestAtmosphereShaderContract(t *testing.T) {
	t.Run("AtmosphereShaderGuards", testAtmosphereShaderGuards)
	t.Run("AtmosphereAerialShaderCompositeGuard", testAtmosphereAerialShaderCompositeGuard)
}
