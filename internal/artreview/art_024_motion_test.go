package artreview

import (
	"bytes"
	"fmt"
	"image"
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

// TestWindMotionRenders captures the 0.2.4 low-resolution wind motion evidence:
// 41 continuous frames of the top-row early-autumn village scene from 5.0 s to
// 10.0 s at 8 FPS (0.125 s steps, 5.0 s window), crossing the gust wavefront,
// its crown-sway peak at the camera target and the recovery after it. The
// fixed camera, clock and weather match the top row of TestWindReviewRenders.
// Set VALLEYHAVEN_WIND_MOTION_DIR to write frames.
func TestWindMotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_WIND_MOTION_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_WIND_MOTION_DIR to render the 0.2.4 wind motion frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "2")
	artLockEnvAt(t, filepath.Join(dir, "wind-motion.png"), "10:05")
	windReviewApplyOverrides(t)
	app, a := startValley(t, nsgotest.Size(720, 450))
	if a.Map() == nil {
		t.Fatal("wind motion scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	scene := artScenes["village"]
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	log.Printf("WIND_MOTION_CAMERA view=%.0fx%.0f target=(%.2f,%.2f) dist=%.1f yaw=%.2f pitch=%.2f shift=(%d,%d)",
		a.ViewW(), a.ViewH(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, shiftX, shiftZ)

	rejects := 0
	var recents [][]byte
	start, step, count := float32(5.0), float32(0.125), 41
	frames := 0
	for frame := 0; frame < count; frame++ {
		anim := start + float32(frame)*step
		label := fmt.Sprintf("wind-motion-%04d", int(anim*1000+0.5))
		for i := 0; i < 8; i++ {
			a.SetElapsed(time.Duration(float64(anim)*float64(time.Second)) - 10*time.Millisecond)
			a.SetAnimationTime(time.Duration(float64(anim) * float64(time.Second)))
			app.Advance(10 * time.Millisecond)
		}
		img, misses := windMotionReadback(t, app, label, recents)
		rejects += misses
		recents = append(recents, img.Pix)
		if len(recents) > 3 {
			recents = recents[len(recents)-3:]
		}
		saveWindFrame(t, filepath.Join(dir, label+".png"), img)
		w := environment.WindAtMode(terrain.Seed, a.ClockMicroseconds(), a.WeatherState(), environment.WindModeGust)
		tx, tz := a.Cam().TargetX, a.Cam().TargetZ
		log.Printf("WIND_MOTION frame=%d anim=%.2fs falling=%d gustAtTarget=%.3f envAtTarget=%.3f",
			frames, anim, a.Render().LastFallingCount(),
			environment.WindGustAt(w, float32(anim), tx, tz),
			environment.WindEnvelopeAt(w, float32(anim), tx, tz))
		frames++
	}
	log.Printf("WIND_MOTION_DONE frames=%d fps=8 window=%.2fs rejects=%d seed=%d shift=(%d,%d) view=%.0fx%.0f", frames, float32(count-1)*step, rejects, terrain.Seed, shiftX, shiftZ, a.ViewW(), a.ViewH())
}

// windMotionReadback is the 8 FPS motion capture helper. artStableReadback waits
// 1.5 s twice per frame (fine for four stills, too slow for 41 frames); here the
// same two-read stability test uses a shorter wait. A frame is accepted only
// when both reads agree and differ from the last three accepted frames, so a
// stuck compositor frame is retried. On sustained failure it falls back to the
// full 1.5 s stable read.
func windMotionReadback(t *testing.T, app *nsgotest.App, label string, prev [][]byte) (*image.RGBA, int) {
	t.Helper()
	misses := 0
	for try := 1; try <= 10; try++ {
		time.Sleep(600 * time.Millisecond)
		a := artCaptureOnce(t, app)
		time.Sleep(600 * time.Millisecond)
		b := artCaptureOnce(t, app)
		if !bytes.Equal(a.Pix, b.Pix) {
			misses++
			continue
		}
		fresh := true
		for _, p := range prev {
			if bytes.Equal(a.Pix, p) {
				fresh = false
				break
			}
		}
		if fresh {
			return a, misses
		}
		misses++
	}
	log.Printf("motion capture %s: fast readback did not settle, falling back to artStableReadback", label)
	return artStableReadback(t, app, label, nil, prev...), misses
}
