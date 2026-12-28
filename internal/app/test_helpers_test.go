package app

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
)

func applySdanTuningForTest(t *testing.T, a *valleyApp) {
	t.Helper()
	tune := render.DefaultSdanTuning()
	switch strings.ToUpper(strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_LIGHT"))) {
	case "", "B":
	case "A":
		tune.AmbientScale, tune.SunScale = 1.32, 0.873
	case "C":
		tune.AmbientScale, tune.SunScale = 0.79, 1.115
	default:
		t.Fatalf("VALLEYHAVEN_SDAN_LIGHT must be A, B or C, got %q", os.Getenv("VALLEYHAVEN_SDAN_LIGHT"))
	}
	parse := func(env string, dst *float32) {
		v := strings.TrimSpace(os.Getenv(env))
		if v == "" {
			return
		}
		f, err := strconv.ParseFloat(v, 32)
		if err != nil {
			t.Fatalf("%s: %v", env, err)
		}
		*dst = float32(f)
	}
	parse("VALLEYHAVEN_SDAN_AMBIENT", &tune.AmbientScale)
	parse("VALLEYHAVEN_SDAN_SUN", &tune.SunScale)
	parse("VALLEYHAVEN_SDAN_SHADE", &tune.ShadeStrength)
	a.render.SetSdanTuning(tune)
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_POST")) == "0" {
		a.render.SetPostGradeEnabled(false)
	}
}

const (
	artSeed   = 427
	artSeason = mapgen.SeasonSpring
)

var artEnvCleared = []string{
	"VALLEYHAVEN_TITLE", "VALLEYHAVEN_NEW_GAME", "VALLEYHAVEN_LOADING", "VALLEYHAVEN_SETTINGS",
	"VALLEYHAVEN_SETTINGS_TAB", "VALLEYHAVEN_PANEL", "VALLEYHAVEN_BUILD_MENU", "VALLEYHAVEN_BUILD_TOOL",
	"VALLEYHAVEN_DEMO_SITES", "VALLEYHAVEN_DEMO_ROAD", "VALLEYHAVEN_DEMO_HOVER", "VALLEYHAVEN_CAM",
	"VALLEYHAVEN_RELIEF", "VALLEYHAVEN_LOADING_PREVIEW", "VALLEYHAVEN_WEATHER",
	"VALLEYHAVEN_WIND", "VALLEYHAVEN_FALLING", "VALLEYHAVEN_FAUNA", "VALLEYHAVEN_NIGHT",
	"VALLEYHAVEN_THEME", "VALLEYHAVEN_THEME_DEV",
}

func artLockEnv(t *testing.T, shotPath string) {
	t.Helper()
	artLockEnvAt(t, shotPath, "10:05")
}

func artLockEnvAt(t *testing.T, shotPath, timeHHMM string) {
	t.Helper()
	if _, err := environment.ParseTimeOfDay(timeHHMM); err != nil {
		t.Fatalf("art time %q: %v", timeHHMM, err)
	}
	if _, err := render.ParseShadowLayers(os.Getenv("VALLEYHAVEN_SHADOW_LAYERS")); err != nil {
		t.Fatalf("VALLEYHAVEN_SHADOW_LAYERS: %v", err)
	}
	season := fmt.Sprint(artSeason)
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART_SEASON")); v != "" {
		switch v {
		case "1", "2", "3", "4", "5", "6":
			season = v
		default:
			t.Fatalf("VALLEYHAVEN_ART_SEASON must be 1..6, got %q", v)
		}
	}
	for _, k := range artEnvCleared {
		t.Setenv(k, "")
	}
	t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(artSeed))
	t.Setenv("VALLEYHAVEN_SEASON", season)
	t.Setenv("VALLEYHAVEN_TIME", timeHHMM)
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	t.Setenv("VALLEYHAVEN_SHOT", shotPath)
	t.Setenv("VALLEYHAVEN_WEATHER", "clear")
}
