package environment

import (
	"math"
	"testing"
)

func windAtSpringUS(us int64) WeatherState {
	// A documented, weather-only state keeps the wind tables independent of
	// the automatic weather timeline.
	return WeatherState{Kind: WeatherClear, Cloud: 0.20, Fog: 0.05, PrecipIntensity: 0}
}

func TestWindAtIsDeterministicAndUnit(t *testing.T) {
	weather := weatherForWindTest(0.15)
	noon := atmosphereAtMinuteUS(1, 10*60+5) // day 1: accumulated world time
	for _, tc := range []struct {
		name string
		mode WindMode
		seed uint64
		us   int64
	}{
		{"auto seed 427 morning", WindModeAuto, 427, noon},
		{"auto seed 427 next day", WindModeAuto, 427, noon + MicrosecondsPerDay},
		{"auto seed 9001", WindModeAuto, 9001, noon + 7*MicrosecondsPerHourForWindTest},
		{"auto seed 20261221", WindModeAuto, 20261221, atmosphereAtMinuteUS(3, 16*60+20)},
		{"east", WindModeEast, 427, noon},
		{"gust", WindModeGust, 427, noon},
		{"calm", WindModeCalm, 427, noon},
	} {
		a := WindAtMode(tc.seed, tc.us, weather, tc.mode)
		b := WindAtMode(tc.seed, tc.us, weather, tc.mode)
		if a != b {
			t.Fatalf("%s is not deterministic: %+v vs %+v", tc.name, a, b)
		}
		if math.Abs(float64(a.AxisX*a.AxisX+a.AxisZ*a.AxisZ-1)) > 1e-5 {
			t.Fatalf("%s axis is not unit: (%v,%v)", tc.name, a.AxisX, a.AxisZ)
		}
		if a.Strength < 0 || a.Strength > 1 {
			t.Fatalf("%s strength %v outside 0..1", tc.name, a.Strength)
		}
		if math.Abs(float64(a.LocalTurn)) > float64(WindMaxTurn)+1e-5 {
			t.Fatalf("%s local turn %v exceeds %.4f", tc.name, a.LocalTurn, WindMaxTurn)
		}
		if a.GustSeed < 0 || a.GustSeed >= 1 {
			t.Fatalf("%s gust seed %v outside 0..1", tc.name, a.GustSeed)
		}
	}
	// The same world time and animation second must give the same response on
	// every call (the shader mirrors the CPU envelope from the same state).
	w := WindAt(427, noon, weather)
	got := WindEnvelopeAt(w, 9.25, 12, -8)
	for i := 0; i < 3; i++ {
		if again := WindEnvelopeAt(WindAt(427, noon, weather), 9.25, 12, -8); again != got {
			t.Fatalf("repeat response = %v, want %v", again, got)
		}
	}
}

// weatherForWindTest builds a minimal WeatherState for the pure wind tables.
func weatherForWindTest(precip float32) WeatherState {
	w := WeatherLocked(WeatherClear)
	w.PrecipIntensity = clamp01(precip)
	if precip > 0 {
		w.Precip = PrecipitationRain
	}
	return w
}

const MicrosecondsPerHourForWindTest = int64(60) * MicrosecondsPerMinute

func TestWindModesRespectDirectionAndCalm(t *testing.T) {
	us := atmosphereAtMinuteUS(1, 9*60)
	weather := weatherForWindTest(0.25)
	east := WindAtMode(427, us, weather, WindModeEast)
	if east.AxisX != 1 || east.AxisZ != 0 || east.LocalTurn != 0 {
		t.Fatalf("east wind = (%v,%v) turn %v, want +X with no deflection", east.AxisX, east.AxisZ, east.LocalTurn)
	}
	gust := WindAtMode(427, us, weather, WindModeGust)
	if gust.AxisX != 1 || gust.AxisZ != 0 || gust.LocalTurn != 0 || gust.GustSeed != 0 {
		t.Fatalf("gust wind = (%v,%v) turn %v seed %v, want +X with repeatable zero phase", gust.AxisX, gust.AxisZ, gust.LocalTurn, gust.GustSeed)
	}
	if gust.Strength != east.Strength {
		t.Fatalf("gust strength %v changed base response %v", gust.Strength, east.Strength)
	}
	calm := WindAtMode(427, us, weather, WindModeCalm)
	if calm.Strength != 0 || calm.LocalTurn != 0 {
		t.Fatalf("calm wind strength/turn = %v/%v, want zero", calm.Strength, calm.LocalTurn)
	}
	for _, xz := range [][2]float32{{0, 0}, {12, -40}, {-9, 30}} {
		if got := WindEnvelopeAt(calm, 9.5, xz[0], xz[1]); got != 0 {
			t.Fatalf("calm envelope at %v = %v, want 0", xz, got)
		}
	}
	// East and gust must still be deterministic with a forced +X axis.
	if got := WindEnvelopeAt(gust, 8, 0, 0); got < 0.5 {
		t.Fatalf("gust locked phase at x=0,t=8 envelope = %v, want peak", got)
	}
}

func TestWindLocalTurnSlowlyBoundedAndContinuousAcrossMidnight(t *testing.T) {
	weather := windAtSpringUS(0)
	dayStart := int64(MicrosecondsPerDay)
	for _, tc := range []struct {
		name string
		us   int64
	}{
		{"just before midnight", dayStart - 1},
		{"midnight", dayStart},
		{"just after midnight", dayStart + 1},
		{"day 3 afternoon", atmosphereAtMinuteUS(3, 15*60)},
	} {
		w := WindAt(427, tc.us, weather)
		if math.Abs(float64(w.LocalTurn)) > float64(WindMaxTurn)+1e-5 {
			t.Fatalf("%s turn %v exceeds bound", tc.name, w.LocalTurn)
		}
	}
	before := WindAt(427, dayStart-1, weather)
	after := WindAt(427, dayStart+1, weather)
	if d := math.Abs(float64(after.LocalTurn - before.LocalTurn)); d > 1e-4 {
		t.Fatalf("local turn jumps across midnight by %.6f rad", d)
	}
	if before.AxisX != after.AxisX || before.AxisZ != after.AxisZ {
		t.Fatalf("main axis changed at midnight: (%v,%v) -> (%v,%v)", before.AxisX, before.AxisZ, after.AxisX, after.AxisZ)
	}
	// Track one deflection cycle: it must turn both ways while remaining
	// bounded, not wind around the circle.
	minTurn, maxTurn := float32(0), float32(0)
	for step := int64(0); step <= 100; step++ {
		w := WindAt(427, dayStart+step*int64(MicrosecondsPerMinute)*15, weather)
		if w.LocalTurn < minTurn {
			minTurn = w.LocalTurn
		}
		if w.LocalTurn > maxTurn {
			maxTurn = w.LocalTurn
		}
	}
	if minTurn > -0.05 || maxTurn < 0.05 {
		t.Fatalf("local turn range [%v,%v] did not cover a bounded swing", minTurn, maxTurn)
	}
}

func TestWindStrengthRisesWithContinuousPrecipitation(t *testing.T) {
	us := atmosphereAtMinuteUS(1, 11*60)
	clear := WindAt(427, us, weatherForWindTest(0))
	light := WindAt(427, us, weatherForWindTest(0.38))
	heavy := WindAt(427, us, weatherForWindTest(0.90))
	if !(clear.Strength > 0 && clear.Strength < light.Strength && light.Strength < heavy.Strength) {
		t.Fatalf("precip wind strength not smoothly increasing: clear=%.3f light=%.3f heavy=%.3f", clear.Strength, light.Strength, heavy.Strength)
	}
	if heavy.Strength > 1 {
		t.Fatalf("heavy rain wind strength = %v > 1", heavy.Strength)
	}
}

func TestWindGustFrontTravelsDownAxis(t *testing.T) {
	w := Wind{AxisX: 1, AxisZ: 0, Strength: 0.7, GustSeed: 0}
	peakTime := func(x float32) (float32, float32) {
		bestT, bestV := float32(0), float32(-1)
		for t := float32(0); t <= 20; t += 0.01 {
			v := WindEnvelopeAt(w, t, x, 0)
			if v > bestV {
				bestT, bestV = t, v
			}
		}
		return bestT, bestV
	}
	t0, v0 := peakTime(0)
	t40, v40 := peakTime(40)
	if math.Abs(float64(t0-8.0)) > 0.08 {
		t.Fatalf("origin gust peak at %.2f s, want ~8 s for locked phase", t0)
	}
	wantDelay := float64(40 / WindGustSpeed)
	if math.Abs(float64(t40-t0)-wantDelay) > 0.25 {
		t.Fatalf("gust peak delay over 40 m = %.2f s, want ~%.2f s", t40-t0, wantDelay)
	}
	if v40 < 0.45 || v0 < 0.45 {
		t.Fatalf("gust peaks too weak: origin %.3f, far %.3f", v0, v40)
	}
	// A point off-axis at the same along-axis coordinate sees the front at
	// the same time: propagation uses the fixed main-axis dot product.
	if off := WindGustAt(w, 8, 0, 37); math.Abs(float64(off-1)) > 1e-4 {
		t.Fatalf("off-axis preamble gust = %.4f, want peak at the same along coordinate", off)
	}
	// Measure the noticeable (half-peak) window around the origin.
	half := 0.5 * v0
	start, end := float32(-1), float32(-1)
	for t := float32(0); t <= 16; t += 0.005 {
		v := WindEnvelopeAt(w, t, 0, 0)
		if v >= half && start < 0 {
			start = t
		}
		if v >= half {
			end = t
		}
	}
	if dur := end - start; dur < 1.8 || dur > 4.2 {
		t.Fatalf("gust noticeable duration = %.2f s, want about 2..4 s", dur)
	}
	// The next front at the same point repeats one period later.
	if next := WindGustAt(w, 8+WindGustPeriodSeconds, 0, 0); math.Abs(float64(next-1)) > 1e-4 {
		t.Fatalf("next gust peak = %.4f, want 1", next)
	}
}

func TestWindAndCloudDirectionAgree(t *testing.T) {
	us := atmosphereAtMinuteUS(2, 10*60+5)
	weather := weatherForWindTest(0.10)
	for _, tc := range []struct {
		name string
		mode WindMode
	}{
		{"auto", WindModeAuto},
		{"east", WindModeEast},
		{"gust", WindModeGust},
	} {
		w := WindAtMode(427, us, weather, tc.mode)
		x0, z0 := CloudOffsetAtMode(427, us, tc.mode)
		x1, z1 := CloudOffsetAtMode(427, us+int64(MicrosecondsPerMinute), tc.mode)
		dx, dz := x1-x0, z1-z0
		// The cloud texture is sampled at world_pos.xz + offset, so the
		// visible pattern velocity is -(delta offset). It must agree with the
		// wind main axis for every mode, including the +X overrides.
		along := -(dx*w.AxisX + dz*w.AxisZ)
		if along <= 0.10 {
			t.Fatalf("%s: visible cloud velocity along wind = %.3f m/min, want positive", tc.name, along)
		}
		if tc.mode == WindModeAuto {
			if got := math.Hypot(float64(dx), float64(dz)); got < 0.12 || got > 0.30 {
				t.Fatalf("auto cloud offset delta = %.3f m per game minute, want 0.6..1.0 m/s", got)
			}
		}
		if tc.mode == WindModeEast || tc.mode == WindModeGust {
			if dx >= 0 {
				t.Fatalf("%s: cloud offset delta X = %.4f, want negative so the shadow travels +X", tc.name, dx)
			}
			if math.Abs(float64(dz)) > 1e-4 {
				t.Fatalf("%s: cloud offset delta Z = %.4f, want zero", tc.name, dz)
			}
		}
	}
	// Auto CloudOffsetAt and the mode form are the same for ordinary playback.
	x0, z0 := CloudOffsetAt(427, us)
	x1, z1 := CloudOffsetAtMode(427, us, WindModeAuto)
	if x0 != x1 || z0 != z1 {
		t.Fatalf("auto CloudOffsetAt drifted from mode form: (%v,%v) vs (%v,%v)", x0, z0, x1, z1)
	}
}

func TestParseWindModeAndFallback(t *testing.T) {
	for raw, want := range map[string]WindMode{
		"":       WindModeAuto,
		"auto":   WindModeAuto,
		" CALM ": WindModeCalm,
		"east":   WindModeEast,
		"gust":   WindModeGust,
	} {
		got, err := ParseWindMode(raw)
		if err != nil || got != want {
			t.Fatalf("ParseWindMode(%q) = %v, %v; want %v", raw, got, err, want)
		}
	}
	if _, err := ParseWindMode("storm"); err == nil {
		t.Fatal("ParseWindMode accepted an unknown mode")
	}
	for mode, want := range map[WindMode]string{
		WindModeAuto: "auto", WindModeCalm: "calm", WindModeEast: "east", WindModeGust: "gust",
	} {
		if got := mode.String(); got != want {
			t.Fatalf("WindMode(%d).String() = %q, want %q", mode, got, want)
		}
	}
}
