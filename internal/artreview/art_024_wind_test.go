package artreview

import (
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
)

const (
	windReviewBeforeSeconds = float32(5.0)
	windReviewPeakSeconds   = float32(8.5)
	windSpringAnimSeconds   = float32(8.5)
	windLateAnimSeconds     = float32(16.5)
)

func saveWindFrame(t *testing.T, path string, img *image.RGBA) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func windSettleAndCapture(t *testing.T, app *nsgotest.App, a *valleyApp, label, path string, animSeconds float32, rejects *int, recents *[][]byte) *image.RGBA {
	t.Helper()
	anim := time.Duration(float64(animSeconds) * float64(time.Second))
	for i := 0; i < 8; i++ {
		a.SetElapsed(anim - 10*time.Millisecond)
		a.SetAnimationTime(anim)
		app.Advance(10 * time.Millisecond)
	}
	img := artStableReadback(t, app, label, rejects, (*recents)...)
	*recents = append(*recents, img.Pix)
	if len(*recents) > 2 {
		*recents = (*recents)[len(*recents)-2:]
	}
	if err := artCheckWorldPixels(img); err != nil {
		t.Fatal(err)
	}
	if err := artCheckFrameEdges(img); err != nil {
		t.Fatal(err)
	}
	saveWindFrame(t, path, img)
	return img
}

// windReviewApplyOverrides locks the review override after artLockEnvAt has
// cleared host variables. VALLEYHAVEN_WIND_ABLATE is a developer-only
// ablation switch for evidence checks; the normal review run leaves it empty
// and gets the fixed +X, repeatable gust with automatic falling.
func windReviewApplyOverrides(t *testing.T) {
	t.Helper()
	windMode, falling := "gust", "auto"
	switch strings.TrimSpace(os.Getenv("VALLEYHAVEN_WIND_ABLATE")) {
	case "falling-off":
		falling = "off"
	case "calm":
		windMode = "calm"
	case "calm-falling-off":
		windMode, falling = "calm", "off"
	}
	t.Setenv("VALLEYHAVEN_WIND", windMode)
	t.Setenv("VALLEYHAVEN_FALLING", falling)
}

// TestWindReviewRenders produces the four 0.2.4 review frames and their log
// lines. The top pair shares one early-autumn village map, camera, world time,
// weather and lighting; only animation seconds advance from before the gust to
// its peak at the camera target. The bottom pair are separate spring blossom
// and deep-autumn forest-edge close-ups. Set VALLEYHAVEN_WIND_DIR to render.
func TestWindReviewRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_WIND_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_WIND_DIR to render the 0.2.4 wind/falling review frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	logReview := func(label string, a *valleyApp, animSeconds float32) {
		terrain := a.Map().Params
		w := environment.WindAtMode(terrain.Seed, a.ClockMicroseconds(), a.WeatherState(), environment.WindModeGust)
		targetX, targetZ := a.Cam().TargetX, a.Cam().TargetZ
		gust := environment.WindGustAt(w, animSeconds, targetX, targetZ)
		env := environment.WindEnvelopeAt(w, animSeconds, targetX, targetZ)
		log.Printf("WIND_REVIEW label=%s season=%d anim=%.2fs wind=gust axis=(%.2f,%.2f) turn=%.3f strength=%.3f gustSeed=%.3f gustAtTarget=%.3f envAtTarget=%.3f falling=%d mapRev=%d weather=%s cloud=%.2f time=%.4f target=(%.1f,%.1f) dist=%.0f yaw=%.2f pitch=%.2f",
			label, terrain.Season, animSeconds, w.AxisX, w.AxisZ, w.LocalTurn, w.Strength, w.GustSeed,
			gust, env, a.Render().LastFallingCount(), a.MapRev(), a.WeatherState().Kind.String(),
			a.WeatherState().Cloud, a.TimeOfDay(), targetX, targetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)
	}

	// Top row: early autumn village with farm, broadleaf trees and the lake.
	t.Run("top", func(t *testing.T) {
		t.Setenv("VALLEYHAVEN_ART_SEASON", "2")
		artLockEnvAt(t, filepath.Join(dir, "wind-top-before.png"), "10:05")
		windReviewApplyOverrides(t)
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("wind top scene has no generated map")
		}
		terrain := artCheckTerrain(t, a)
		_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
		scene := artScenes["village"]
		a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
		a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
		a.Cam().Clamp()
		// Mirror the established art fixtures: let the camera/LOD change
		// commit before checking framing, then capture at each fixed animation
		// second with the world clock and weather held.
		for i := 0; i < 8; i++ {
			a.SetElapsed(time.Duration(float64(windReviewBeforeSeconds)*float64(time.Second)) - 10*time.Millisecond)
			a.SetAnimationTime(time.Duration(float64(windReviewBeforeSeconds) * float64(time.Second)))
			app.Advance(10 * time.Millisecond)
		}
		log.Printf("WIND_TOP_CAMERA view=%.0fx%.0f target=(%.2f,%.2f) dist=%.1f yaw=%.2f pitch=%.2f shift=(%d,%d)",
			a.ViewW(), a.ViewH(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, shiftX, shiftZ)
		artCheckFraming(t, a, scene)
		rejects := 0
		var recents [][]byte
		rev := a.MapRev()
		windSettleAndCapture(t, app, a, "wind-top-before", filepath.Join(dir, "wind-top-before.png"), windReviewBeforeSeconds, &rejects, &recents)
		logReview("wind-top-before", a, windReviewBeforeSeconds)
		windSettleAndCapture(t, app, a, "wind-top-peak", filepath.Join(dir, "wind-top-peak.png"), windReviewPeakSeconds, &rejects, &recents)
		logReview("wind-top-peak", a, windReviewPeakSeconds)
		if a.MapRev() != rev {
			t.Fatalf("wind top row rebuilt the map: rev %d -> %d", rev, a.MapRev())
		}
		log.Printf("WIND_REVIEW_TOP seed=%d shift=(%d,%d) sameMapRev=%d rejects=%d beforeAnim=%.1fs peakAnim=%.1fs",
			terrain.Seed, shiftX, shiftZ, a.MapRev(), rejects, windReviewBeforeSeconds, windReviewPeakSeconds)
	})

	// Bottom-left: spring blossom close-up, petals from the pale blossom tree.
	t.Run("spring", func(t *testing.T) {
		t.Setenv("VALLEYHAVEN_ART_SEASON", "4")
		artLockEnvAt(t, filepath.Join(dir, "wind-spring-petals.png"), "10:05")
		windReviewApplyOverrides(t)
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("wind spring scene has no generated map")
		}
		artCheckTerrain(t, a)
		artPlaceVillageShifted(t, app, a)
		a.Cam().TargetX, a.Cam().TargetZ = 2.5, 34.0
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 30, -0.62, 0.72
		a.Cam().Clamp()
		rejects := 0
		var recents [][]byte
		windSettleAndCapture(t, app, a, "wind-spring-petals", filepath.Join(dir, "wind-spring-petals.png"), windSpringAnimSeconds, &rejects, &recents)
		logReview("wind-spring-petals", a, windSpringAnimSeconds)
		log.Printf("WIND_REVIEW_SPRING rejects=%d", rejects)
	})

	// Bottom-right: deep-autumn forest edge; orange/gold broadleaf leaves only.
	t.Run("late", func(t *testing.T) {
		t.Setenv("VALLEYHAVEN_ART_SEASON", "3")
		artLockEnvAt(t, filepath.Join(dir, "wind-late-leaves.png"), "10:05")
		windReviewApplyOverrides(t)
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("wind late-autumn scene has no generated map")
		}
		artCheckTerrain(t, a)
		a.Cam().TargetX, a.Cam().TargetZ = -46.5, 18.5
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 34, -0.62, 0.84
		a.Cam().Clamp()
		rejects := 0
		var recents [][]byte
		windSettleAndCapture(t, app, a, "wind-late-leaves", filepath.Join(dir, "wind-late-leaves.png"), windLateAnimSeconds, &rejects, &recents)
		logReview("wind-late-leaves", a, windLateAnimSeconds)
		log.Printf("WIND_REVIEW_LATE rejects=%d", rejects)
	})
}
