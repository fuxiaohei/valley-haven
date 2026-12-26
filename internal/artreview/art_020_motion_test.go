package artreview

import (
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestTimeMotionRenders captures the 0.2.0 fixed-camera sunset motion evidence:
// thirteen frames from 16:30 through 19:00 in 15-minute clock steps, crossing
// spring sunset at 18:00. Set VALLEYHAVEN_TIME_MOTION_DIR to write the frames.
func TestTimeMotionRenders(t *testing.T) {
	dir := os.Getenv("VALLEYHAVEN_TIME_MOTION_DIR")
	if dir == "" {
		t.Skip("set VALLEYHAVEN_TIME_MOTION_DIR to render sunset motion frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, filepath.Join(dir, "motion.png"))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("time motion scene has no generated map")
	}
	artCheckTerrain(t, a)
	scene := artScenes["forest"]
	a.Cam().TargetX, a.Cam().TargetZ = scene.targetX, scene.targetZ
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	rejects := 0
	var recents [][]byte
	save := func(label string, img *image.RGBA) {
		f, err := os.Create(filepath.Join(dir, label+".png"))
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
	for i := 0; i < 11; i++ {
		minute := 16*60 + 30 + i*15
		a.SetTimeOfDay(float32(minute) / 1440)
		app.Post(func() { a.BumpTimeTick() })
		for j := 0; j < 20; j++ {
			a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
			a.SetAnimationTime(artFixedElapsed)
			app.Advance(10 * time.Millisecond)
		}
		label := fmtTimeLabel(minute)
		img := artStableReadback(t, app, label, &rejects, recents...)
		recents = append(recents, img.Pix)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		save("clock-"+label+".png", img)
		sunAz, sunEl := artSunAzEl(a.TimeOfDay())
		log.Printf("TIME_MOTION frame=%s time=%.4f sun=(az=%.1f,el=%.1f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f)",
			label, a.TimeOfDay(), sunAz, sunEl, a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)
	}
	log.Printf("time motion: %d frames, %d rejected reads", 11, rejects)
}

func fmtTimeLabel(minute int) string {
	h := minute / 60
	m := minute % 60
	return string([]byte{byte('0' + h/10), byte('0' + h%10), byte('0' + m/10), byte('0' + m%10)})
}

// TestTimeRimMotionRenders captures near-canopy frames around both the sunrise
// and sunset sun/moon handoffs for review P2-3. Set VALLEYHAVEN_TIME_RIM_DIR
// to write the frames.
func TestTimeRimMotionRenders(t *testing.T) {
	dir := os.Getenv("VALLEYHAVEN_TIME_RIM_DIR")
	if dir == "" {
		t.Skip("set VALLEYHAVEN_TIME_RIM_DIR to render near-canopy handoff frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, filepath.Join(dir, "rim.png"))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("rim motion scene has no generated map")
	}
	artCheckTerrain(t, a)
	scene := artScenes["forest"]
	a.Cam().TargetX, a.Cam().TargetZ = scene.targetX, scene.targetZ
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 26, scene.yaw, 0.78
	a.Cam().Clamp()
	rejects := 0
	var recents [][]byte
	times := []int{
		5*60 + 54, 5*60 + 57, 6 * 60, 6*60 + 3, 6*60 + 6,
		17*60 + 54, 17*60 + 57, 18 * 60, 18*60 + 3, 18*60 + 6,
	}
	for _, minute := range times {
		a.SetTimeOfDay(float32(minute) / 1440)
		app.Post(func() { a.BumpTimeTick() })
		for j := 0; j < 20; j++ {
			a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
			a.SetAnimationTime(artFixedElapsed)
			app.Advance(10 * time.Millisecond)
		}
		label := fmtTimeLabel(minute)
		img := artStableReadback(t, app, label, &rejects, recents...)
		recents = append(recents, img.Pix)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		f, err := os.Create(filepath.Join(dir, "rim-"+label+".png"))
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
		sunAz, sunEl := artSunAzEl(a.TimeOfDay())
		log.Printf("RIM_MOTION frame=%s time=%.4f sun=(az=%.1f,el=%.1f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f)",
			label, a.TimeOfDay(), sunAz, sunEl, a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)
	}
	log.Printf("rim motion: %d frames, %d rejected reads", len(times), rejects)
}
