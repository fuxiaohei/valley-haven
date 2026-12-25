package app

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/render"
)

// 0.1.9-2 light-review style fixtures. No player UI or save field is added;
// the tuning environment variables below are read only inside app tests.

func applySdanTuningForTest(t *testing.T, a *valleyApp) {
	t.Helper()
	tune := render.DefaultSdanTuning()
	switch strings.ToUpper(strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_LIGHT"))) {
	case "", "B":
		// Production: balanced B (noted values are baked into environment).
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

type sdan0192Scene struct {
	name        string
	targetX     float32
	targetZ     float32
	dist        float32
	yaw         float32
	pitch       float32
	withVillage bool
}

var sdan0192Scenes = map[string]sdan0192Scene{
	// Forest edge + sunlit clearing found on seed 427 (low tree count inside
	// 12m, dense ring at 28m) for the "dark forest wall around a bright glade"
	// comparison.
	"sdan-glade": {name: "sdan-glade", targetX: -53, targetZ: 19, dist: 34, yaw: -0.62, pitch: 0.80},
	// Lower lake-bank angle: shallow/deep water, wet dark shoreline and far fog.
	"sdan-lake": {name: "sdan-lake", targetX: -4, targetZ: -14, dist: 54, yaw: -0.62, pitch: 0.58},
	// Operating middle distance with cottage, lane and farm in one frame.
	"sdan-cottage-road": {name: "sdan-cottage-road", targetX: -2, targetZ: 19, dist: 48, yaw: -0.62, pitch: 0.74, withVillage: true},
	// Same framing as the public art-village camera (dist 56, pitch 0.78) for
	// the stage-5 pitch candidate comparison.
	"sdan-village": {name: "sdan-village", targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78, withVillage: true},
	// Near-edge low pitch check for the fog/edge softening.
	"sdan-edge": {name: "sdan-edge", targetX: -100, targetZ: -40, dist: 52, yaw: -0.62, pitch: 0.58},
}

// TestSdanCompareRenders captures the 0.1.9-2 style comparison cameras.
// VALLEYHAVEN_SDAN_SCENE selects the scene; VALLEYHAVEN_SHOT is the PNG path.
// Seed (427), spring, 10:05, paused state and fixed sites/framing are locked.
func TestSdanCompareRenders(t *testing.T) {
	key := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_SCENE"))
	if key == "" {
		t.Skip("set VALLEYHAVEN_SDAN_SCENE (sdan-glade|sdan-lake|sdan-cottage-road|sdan-edge) and VALLEYHAVEN_SHOT")
	}
	scene, ok := sdan0192Scenes[key]
	if !ok {
		t.Fatalf("unknown VALLEYHAVEN_SDAN_SCENE=%q", key)
	}
	shotPath := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		t.Fatal("VALLEYHAVEN_SHOT is required for TestSdanCompareRenders")
	}
	artLockEnv(t, shotPath)
	t.Setenv("VALLEYHAVEN_ART_SEASON", fmt.Sprint(artSeason))

	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("sdan scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if math.Abs(float64(a.timeOfDay-artTime)) > 0.002 {
		t.Fatalf("sdan clock = %v, want 10:05 (%v)", a.timeOfDay, artTime)
	}
	if a.timePlayingDefault {
		t.Fatal("sdan scenes must start paused")
	}
	if scene.withVillage {
		artPlaceVillage(t, app, a)
	}
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	if v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SDAN_PITCH")); v != "" {
		f, err := strconv.ParseFloat(v, 32)
		if err != nil {
			t.Fatalf("VALLEYHAVEN_SDAN_PITCH: %v", err)
		}
		a.cam.Pitch = float32(f)
	}
	a.cam.Clamp()
	art017Settle(app, a)

	px, py, vis := artScreen(a, scene.targetX, scene.targetZ)
	if !vis || px < a.viewW*0.15 || px > a.viewW*0.85 || py < a.viewH*0.15 || py > a.viewH*0.85 {
		t.Fatalf("%s target out of central 70%% frame at (%.0f,%.0f) visible=%v", scene.name, px, py, vis)
	}
	if scene.withVillage {
		artCheckFraming(t, a, artScene{name: scene.name})
	}
	img, captureMode := art017Capture(t, app, a)
	art017WritePNG(t, shotPath, img)
	sunAz, sunEl := artSunAzEl(a.timeOfDay)
	layers := a.render.ShadowLayers()
	degrade := a.render.DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	tune := a.render.SdanTuning()
	log.Printf("sdan0192 shot: name=%s capture=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f) tuning=(amb=%.3f sun=%.3f shade=%.3f) elapsed=%.4fs window=%dx%d pixels=%dx%d shot=%s",
		scene.name, captureMode, terrain.Seed, terrain.Season, a.timeOfDay, a.timePlayingDefault, sunAz, sunEl, layers, degrade,
		terrain.ValleySize, terrain.MountainHeight, terrain.WaterLevel, terrain.ValleyRelief, terrain.ForestDensity,
		a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch,
		tune.AmbientScale, tune.SunScale, tune.ShadeStrength,
		a.elapsed.Seconds(), artWindowW, artWindowH, img.Bounds().Dx(), img.Bounds().Dy(), shotPath)
}
