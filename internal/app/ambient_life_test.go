package app

import (
	"testing"

	"valleyhaven/internal/app/placement"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

func TestAmbientLifeEnvOverridesReachFrameTime(t *testing.T) {
	t.Setenv("VALLEYHAVEN_FAUNA", "birds")
	t.Setenv("VALLEYHAVEN_NIGHT", "off")
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	a.parseAmbientLifeOverrideEnv()
	if a.faunaEnvMode != environment.FaunaModeBirds || a.nightEnvMode != environment.NightModeOff {
		t.Fatalf("fauna/night env parse = %s/%s, want birds/off", a.faunaEnvMode, a.nightEnvMode)
	}
	ft := a.renderFrameTime()
	if ft.FaunaMode != environment.FaunaModeBirds || ft.NightMode != environment.NightModeOff {
		t.Fatalf("renderFrameTime fauna/night = %s/%s, want birds/off", ft.FaunaMode, ft.NightMode)
	}
	if ft.HideLife || ft.HidePrecip {
		t.Fatalf("sandbox frame unexpectedly hides life: HideLife=%v HidePrecip=%v", ft.HideLife, ft.HidePrecip)
	}
	// No save field exists: overrides stay presentation state on the app and
	// never touch the weather timeline or the generated map params.
	if got, want := a.currentWeatherState(), environment.WeatherAt(427, a.clock.Microseconds(), mapgen.SeasonSpring); got != want {
		t.Fatalf("fauna override changed weather: %+v vs %+v", got, want)
	}
	// Auto clears both again on the next parse.
	t.Setenv("VALLEYHAVEN_FAUNA", "auto")
	t.Setenv("VALLEYHAVEN_NIGHT", "auto")
	a.parseAmbientLifeOverrideEnv()
	ft = a.renderFrameTime()
	if ft.FaunaMode != environment.FaunaModeAuto || ft.NightMode != environment.NightModeAuto || ft.HideLife {
		t.Fatalf("auto override frame = %s/%s hide=%v, want auto/auto/false", ft.FaunaMode, ft.NightMode, ft.HideLife)
	}
}

func TestInvalidAmbientLifeEnvFallsBackToAuto(t *testing.T) {
	t.Setenv("VALLEYHAVEN_FAUNA", "dragons")
	t.Setenv("VALLEYHAVEN_NIGHT", "on")
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	a.faunaEnvMode = environment.FaunaModeFireflies
	a.nightEnvMode = environment.NightModeOff
	a.parseAmbientLifeOverrideEnv()
	if a.faunaEnvMode != environment.FaunaModeAuto || a.nightEnvMode != environment.NightModeAuto {
		t.Fatalf("invalid env left stale state: %s/%s, want auto/auto", a.faunaEnvMode, a.nightEnvMode)
	}
	ft := a.renderFrameTime()
	if ft.FaunaMode != environment.FaunaModeAuto || ft.NightMode != environment.NightModeAuto {
		t.Fatalf("invalid env frame = %s/%s, want auto/auto", ft.FaunaMode, ft.NightMode)
	}
}

func TestEachFaunaEnvModeParses(t *testing.T) {
	for raw, want := range map[string]environment.FaunaMode{
		"": environment.FaunaModeAuto, "auto": environment.FaunaModeAuto, "off": environment.FaunaModeOff,
		"birds": environment.FaunaModeBirds, "butterflies": environment.FaunaModeButterflies,
		"fireflies": environment.FaunaModeFireflies,
	} {
		t.Setenv("VALLEYHAVEN_FAUNA", raw)
		t.Setenv("VALLEYHAVEN_NIGHT", "")
		a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
		a.parseAmbientLifeOverrideEnv()
		if a.faunaEnvMode != want || a.nightEnvMode != environment.NightModeAuto {
			t.Fatalf("VALLEYHAVEN_FAUNA=%q -> %s/%s, want %s/auto", raw, a.faunaEnvMode, a.nightEnvMode, want)
		}
	}
}

func TestAmbientLifeHidesOnLoadingAndBuildPreview(t *testing.T) {
	a := weatherTestApp(modeSandbox, 427, mapgen.SeasonSpring)
	a.loadingActive = true
	ft := a.renderFrameTime()
	if !ft.HidePrecip {
		t.Fatal("loading frame did not reuse HidePrecip for ambient life/precip")
	}
	a.loadingActive = false
	// An active build tool fades near-ground fauna but keeps window light and
	// the ordinary weather/clock snapshot intact.
	a.Place = &placement.Controller{Active: true}
	ft = a.renderFrameTime()
	if !ft.HideLife {
		t.Fatal("active build preview did not set HideLife")
	}
	if ft.HidePrecip {
		t.Fatal("build preview should not hide precipitation/window light")
	}
	a.Place.Active = false
	if ft = a.renderFrameTime(); ft.HideLife {
		t.Fatal("closed build tool left HideLife set")
	}
}
