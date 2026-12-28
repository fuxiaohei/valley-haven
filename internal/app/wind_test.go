package app

import (
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func testWindAndFallingEnvOverridesReachFrameTime(t *testing.T) {
	t.Setenv("VALLEYHAVEN_WIND", "gust")
	t.Setenv("VALLEYHAVEN_FALLING", "off")
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	a.parseWeatherOverrideEnv()
	a.parseWindOverrideEnv()
	if a.windEnvMode != environment.WindModeGust || !a.fallingEnvOff {
		t.Fatalf("wind/falling env parse = %s/%v, want gust/off", a.windEnvMode, a.fallingEnvOff)
	}
	ft := a.renderFrameTime()
	if ft.WindMode != environment.WindModeGust || !ft.FallingOff {
		t.Fatalf("renderFrameTime wind/falling = %s/%v, want gust/off", ft.WindMode, ft.FallingOff)
	}
	if ft.HidePrecip {
		t.Fatal("sandbox frame unexpectedly hides falling")
	}
	// The override is presentation only: current weather/clock remain the
	// ordinary automatic samples and no save field exists for it.
	if got, want := a.currentWeatherState(), environment.WeatherAt(427, a.clock.Microseconds(), mapgen.SeasonSpring); got != want {
		t.Fatalf("wind override changed weather: %+v vs %+v", got, want)
	}
	// Auto/empty clears both flags on the next parse.
	t.Setenv("VALLEYHAVEN_WIND", "auto")
	t.Setenv("VALLEYHAVEN_FALLING", "auto")
	a.parseWindOverrideEnv()
	ft = a.renderFrameTime()
	if ft.WindMode != environment.WindModeAuto || ft.FallingOff {
		t.Fatalf("auto override frame = %s/%v, want auto/on", ft.WindMode, ft.FallingOff)
	}
}

func testInvalidWindAndFallingEnvFallBack(t *testing.T) {
	t.Setenv("VALLEYHAVEN_WIND", "storm")
	t.Setenv("VALLEYHAVEN_FALLING", "sometimes")
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	// Simulate prior valid overrides to prove an invalid value resets to auto
	// instead of leaving stale state.
	a.windEnvMode = environment.WindModeCalm
	a.fallingEnvOff = true
	a.parseWindOverrideEnv()
	if a.windEnvMode != environment.WindModeAuto || a.fallingEnvOff {
		t.Fatalf("invalid env left stale state: %s/%v, want auto/on", a.windEnvMode, a.fallingEnvOff)
	}
	ft := a.renderFrameTime()
	if ft.WindMode != environment.WindModeAuto || ft.FallingOff {
		t.Fatalf("invalid env frame = %s/%v, want auto/on", ft.WindMode, ft.FallingOff)
	}
}

func TestWindAndFallingEnvModes(t *testing.T) {
	t.Run("WindAndFallingEnvOverridesReachFrameTime", testWindAndFallingEnvOverridesReachFrameTime)
	t.Run("InvalidWindAndFallingEnvFallBack", testInvalidWindAndFallingEnvFallBack)
}
