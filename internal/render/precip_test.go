package render

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/environment"
)

func testPrecipSurfaceUniformPacking(t *testing.T) {
	rain := environment.WeatherLocked(environment.WeatherLightRain)
	s := environment.SurfaceState{Wetness: 0.42, FreshSnow: 0}
	if got := packSceneSurface(rain, s); !near4(got, [4]float32{0.38, 0, 0.42, 0}) {
		t.Fatalf("rain surface = %v, want [0.38 0 0.42 0]", got)
	}
	snow := environment.WeatherLocked(environment.WeatherHeavySnow)
	s = environment.SurfaceState{Wetness: 0, FreshSnow: 0.77}
	if got := packSceneSurface(snow, s); !near4(got, [4]float32{0, 0.90, 0, 0.77}) {
		t.Fatalf("snow surface = %v, want [0 0.90 0 0.77]", got)
	}
	clear := environment.WeatherLocked(environment.WeatherOvercast)
	// Wetness alone never becomes current precipitation.
	if got := packSceneSurface(clear, environment.SurfaceState{Wetness: 1, FreshSnow: 0.5}); !near4(got, [4]float32{0, 0, 1, 0.5}) {
		t.Fatalf("overcast surface = %v, want [0 0 1 0.5]", got)
	}
}

func near4(a, b [4]float32) bool {
	for i := range a {
		if math.Abs(float64(a[i]-b[i])) > 1e-4 {
			return false
		}
	}
	return true
}

func precipTestCam(x, y, z float32) *scene3d.Camera {
	cam := scene3d.NewPerspectiveCamera(math3d.Vec3{X: x, Y: y, Z: z}, 0.56, 1440.0/900.0, 0.5, 900)
	cam.LookAt(math3d.Vec3{X: 0, Y: 1.5, Z: 0}, math3d.Vec3{Y: 1})
	return cam
}

func testPrecipZeroIntensitySkipsAndBudgetCaps(t *testing.T) {
	cam := precipTestCam(0, 35, 55)
	// Wetness/snow cover alone produce no falling particles.
	if _, n := buildPrecipInstances(nil, cam, 427, 12, [4]float32{0, 0, 1, 1}, 1440, 900); n != 0 {
		t.Fatalf("zero precipitation built %d particles", n)
	}
	light := [4]float32{0.38, 0, 0.30, 0}
	heavy := [4]float32{0.85, 0, 0.70, 0}
	lb, ln := buildPrecipInstances(nil, cam, 427, 12, light, 1440, 900)
	hb, hn := buildPrecipInstances(nil, cam, 427, 12, heavy, 1440, 900)
	if ln == 0 || hn == 0 {
		t.Fatalf("rain built no instances: light=%d heavy=%d", ln, hn)
	}
	if hn <= ln {
		t.Fatalf("heavy rain did not use more particles: light=%d heavy=%d", ln, hn)
	}
	if hn > precipMaxInstances {
		t.Fatalf("heavy rain exceeded hard cap: %d > %d", hn, precipMaxInstances)
	}
	if len(hb) != hn*precipInstanceStride || len(lb) != ln*precipInstanceStride {
		t.Fatalf("instance byte length mismatch: light=%d/%d heavy=%d/%d", len(lb), ln, len(hb), hn)
	}
	// Small windows reduce the particle budget.
	_, small := buildPrecipInstances(nil, cam, 427, 12, heavy, 480, 270)
	if small >= hn {
		t.Fatalf("small viewport did not reduce particle budget: small=%d full=%d", small, hn)
	}
	// Snow shares the same caps and reads the snow lane only.
	snowHeavy := [4]float32{0, 0.90, 0, 0.80}
	_, sn := buildPrecipInstances(nil, cam, 427, 12, snowHeavy, 1440, 900)
	if sn == 0 || sn > precipMaxInstances {
		t.Fatalf("heavy snow count = %d, want 1..%d", sn, precipMaxInstances)
	}
	// Repeated calls are byte-identical (no per-frame random re-seeding) and a
	// different animation phase moves the same deterministic field.
	hb2, hn2 := buildPrecipInstances(nil, cam, 427, 12, heavy, 1440, 900)
	if hn2 != hn || !bytes.Equal(hb, hb2) {
		t.Fatalf("precip field is not deterministic: count %d vs %d", hn, hn2)
	}
	hb3, hn3 := buildPrecipInstances(nil, cam, 427, 12.25, heavy, 1440, 900)
	if hn3 != hn || bytes.Equal(hb, hb3) {
		t.Fatalf("animation phase did not move particles: count %d vs %d", hn, hn3)
	}
	// Reusing a scratch buffer must not grow or change the result.
	scratch := make([]byte, 0, len(hb)+precipInstanceStride*7)
	reused, rn := buildPrecipInstances(scratch, cam, 427, 12, heavy, 1440, 900)
	if rn != hn || !bytes.Equal(reused, hb) {
		t.Fatalf("reused scratch changed precip output: count %d vs %d", rn, hn)
	}
}

func TestPrecipPausedCameraMoveKeepsWorldCellsStable(t *testing.T) {
	camA := precipTestCam(0, 35, 55)
	camB := precipTestCam(1.5, 35, 55)
	heavy := [4]float32{0.85, 0, 0, 0}
	a, na := buildPrecipInstances(nil, camA, 427, 12, heavy, 1440, 900)
	b, nb := buildPrecipInstances(nil, camB, 427, 12, heavy, 1440, 900)
	if na == 0 || nb == 0 {
		t.Fatal("camera move fixture built no particles")
	}
	// Count overlapping instance bytes (world position + params) between the
	// two camera positions; the shared grid must reuse most of the field.
	seen := make(map[[precipInstanceStride]byte]struct{}, na)
	for i := 0; i+precipInstanceStride <= len(a); i += precipInstanceStride {
		var key [precipInstanceStride]byte
		copy(key[:], a[i:i+precipInstanceStride])
		seen[key] = struct{}{}
	}
	shared := 0
	for i := 0; i+precipInstanceStride <= len(b); i += precipInstanceStride {
		var key [precipInstanceStride]byte
		copy(key[:], b[i:i+precipInstanceStride])
		if _, ok := seen[key]; ok {
			shared++
		}
	}
	if shared*3 < min(na, nb) {
		t.Fatalf("camera move rebuilt too much of the field: shared=%d of %d/%d", shared, na, nb)
	}
}

func testPrecipFrameTimeSurfaceValidatesEachSeason(t *testing.T) {
	ft := FrameTime{
		WorldUS:            int64(60) * environment.MicrosecondsPerMinute,
		Seed:               427,
		WeatherOverride:    environment.WeatherHeavySnow,
		HasWeatherOverride: true,
		HasManualSurface:   true,
		ManualSurface: environment.ManualSurface{
			Kind: environment.WeatherHeavySnow, StartUS: 0, FreshSnow: 0.50,
		},
	}
	// Winter side keeps the manual snow gradient (0.50 -> 0.90 over 6h).
	winterW := ft.weatherAt(5)
	winterS := ft.surfaceAt(5)
	if winterW.Kind != environment.WeatherHeavySnow || winterW.Precip != environment.PrecipitationSnow {
		t.Fatalf("winter side weather = %+v, want heavy snow", winterW)
	}
	want := float32(0.50) + (0.90-0.50)/6.0
	if math.Abs(float64(winterS.FreshSnow-want)) > 1e-4 {
		t.Fatalf("winter side manual fresh snow = %.4f, want %.4f", winterS.FreshSnow, want)
	}
	// A spring side of the same crossfade must ignore the disallowed snow
	// override and evaluate autumnal/spring automatic surface (fresh snow 0).
	springW := ft.weatherAt(4)
	springS := ft.surfaceAt(4)
	if springW.Kind == environment.WeatherHeavySnow || springW.Precip == environment.PrecipitationSnow {
		t.Fatalf("spring side leaked snow override: %+v", springW)
	}
	if springS.FreshSnow != 0 {
		t.Fatalf("spring side leaked fresh snow: %+v", springS)
	}
	// Developer override without a manual snapshot uses the fixed steady surface.
	env := FrameTime{
		WorldUS: int64(60) * environment.MicrosecondsPerMinute, Seed: 427,
		WeatherOverride: environment.WeatherHeavyRain, HasWeatherOverride: true,
	}
	if got := env.surfaceAt(4); math.Abs(float64(got.Wetness-0.85)) > 1e-4 {
		t.Fatalf("env heavy-rain steady surface = %+v, want 0.85", got)
	}
}

func testPrecipWaterRippleAndWetMaterialShaderGuards(t *testing.T) {
	if strings.Contains(waterWGSL, "fwidth(d)") {
		t.Fatal("rain ripple still uses discontinuous distance-to-center derivative")
	}
	for _, need := range []string{
		"let pixel = clamp(max(fwidth(wp.x), fwidth(wp.y)), 0.0, 0.25);",
		"let edge_w = clamp(pixel * 1.25, 0.008, 0.022);",
		"let max_radius = 0.20 + 0.25 * rnd2.x;",
		"let cyc = cycle - floor(cycle / 2048.0) * 2048.0;",
	} {
		if !strings.Contains(waterWGSL, need) {
			t.Fatalf("water ripple shader missing guarded behavior: %s", need)
		}
	}
	for _, need := range []string{
		"let dirt_mask = hard_surface * smoothstep(0.10, 0.34, base.r - base.b);",
		"let dirt_wet = clamp(wet * dirt_mask * (0.55 + 0.45 * wet_patch) * 1.15, 0.0, 1.0);",
		"base = mix(base, base * vec3<f32>(0.64, 0.58, 0.50), dirt_wet);",
		"let roof_wet = wet * mix(0.55, 1.18, roof_patch);",
		"let rock_reflect = scene.sky.rgb * 0.45 + scene.ambient.rgb * 0.55;",
	} {
		if !strings.Contains(terrainWGSL+propsWGSL, need) {
			t.Fatalf("wet material shader missing behavior: %s", need)
		}
	}
}

func TestPrecipUniformAndBudget(t *testing.T) {
	t.Run("PrecipSurfaceUniformPacking", testPrecipSurfaceUniformPacking)
	t.Run("PrecipZeroIntensitySkipsAndBudgetCaps", testPrecipZeroIntensitySkipsAndBudgetCaps)
	t.Run("PrecipFrameTimeSurfaceValidatesEachSeason", testPrecipFrameTimeSurfaceValidatesEachSeason)
}

func TestPrecipShaderGuards(t *testing.T) {
	t.Run("PrecipWaterRippleAndWetMaterialShaderGuards", testPrecipWaterRippleAndWetMaterialShaderGuards)
}
