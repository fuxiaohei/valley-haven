package artreview

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/environment"
)

// 0.2.5 ambient-life / night review fixtures.
//
//	VALLEYHAVEN_LIFE_DIR          night comparison (4 frames)
//	VALLEYHAVEN_LIFE_DAY_DIR      day fauna probes (bird crossing + butterfly)
//	VALLEYHAVEN_LIFE_MOTION_DIR   8 FPS motion frames (bird crossing + firefly)
//
// All scenes are seed 427, paused clocks and the deterministic weather/env
// overrides pinned by artLockEnvAt (clear weather; fauna/night automatic).
const (
	lifeNightYaw     = float32(0.9) // east-south-east: three windowed fronts + lake
	lifeNightPitch   = float32(0.78)
	lifeNightDist    = float32(56)
	lifeDayYaw       = float32(-0.62)
	lifeDayDist      = float32(64)
	lifeDayPitch     = float32(0.72)
	lifeAnimStill    = float32(6.0)
	lifeReviewFrameW = artWindowW
	lifeReviewFrameH = artWindowH
)

func lifeReviewEnv(t *testing.T) {
	t.Helper()
	t.Setenv("VALLEYHAVEN_FAUNA", "")
	t.Setenv("VALLEYHAVEN_NIGHT", "")
}

func lifeVillageCamera(a *valleyApp, shiftX, shiftZ int, dist, yaw, pitch float32) {
	scene := artScenes["village"]
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = dist, yaw, pitch
	a.Cam().Clamp()
}

// lifeSetClock moves the paused world clock to hh:mm and lets the frame
// renderer pick the new lighting/weather/ambient-life state.
func lifeSetClock(t *testing.T, app *nsgotest.App, a *valleyApp, hhmm string, animSeconds float32) {
	t.Helper()
	tod, err := environment.ParseTimeOfDay(hhmm)
	if err != nil {
		t.Fatalf("time %q: %v", hhmm, err)
	}
	minute := int(tod * float32(environment.MinutesPerDay))
	us := int64(minute) * environment.MicrosecondsPerMinute
	anim := time.Duration(float64(animSeconds) * float64(time.Second))
	for i := 0; i < 8; i++ {
		a.SetClockMicroseconds(us)
		a.SetElapsed(anim - 10*time.Millisecond)
		a.SetAnimationTime(anim)
		app.Advance(10 * time.Millisecond)
	}
	a.SetClockMicroseconds(us)
	app.Post(func() { a.BumpTimeTick() })
	app.Advance(10 * time.Millisecond)
}

func lifeLogState(label string, a *valleyApp, animSeconds float32) {
	f, b, br := a.Render().LastLifeCounts()
	ws := a.WeatherState()
	life := environment.AmbientLifeAt(a.Map().Params.Seed, a.ClockMicroseconds(), a.Map().Params.Season, ws)
	log.Printf("LIFE_REVIEW label=%s season=%d time=%.4f weather=%s cloud=%.2f firefly=%.3f butterfly=%.3f bird=%.3f dusk=%.3f dawn=%.3f star=%.3f rainWarm=%.3f counts=(%d,%d,%d) anim=%.2fs mapRev=%d",
		label, a.Map().Params.Season, a.TimeOfDay(), ws.Kind.String(), ws.Cloud,
		life.FireflyActivity, life.ButterflyActivity, life.BirdActivity,
		life.WindowDusk, life.WindowDawn, life.Starlight, life.RainWarm, f, b, br, animSeconds, a.MapRev())
}

// lifeSettleAndCapture uses the wind fixture's stable readback with the
// animation/time already set by the caller, saving an unannotated PNG.
func lifeSettleAndCapture(t *testing.T, app *nsgotest.App, a *valleyApp, label, path string, animSeconds float32, rejects *int, recents *[][]byte) {
	t.Helper()
	img := artStableReadback(t, app, label, rejects, (*recents)...)
	*recents = append(*recents, img.Pix)
	if len(*recents) > 3 {
		*recents = (*recents)[len(*recents)-3:]
	}
	if err := artCheckWorldPixels(img); err != nil {
		t.Fatal(err)
	}
	if err := artCheckFrameEdges(img); err != nil {
		t.Fatal(err)
	}
	saveWindFrame(t, path, img)
}

// TestAmbientLifeNightRenders writes the 0.2.5 night comparison: the same
// summer village at sunset-45min, sunset, sunset+75min and the same night
// instant with VALLEYHAVEN_NIGHT=off. Set VALLEYHAVEN_LIFE_DIR to render.
//
// The camera keeps the village scene's target/dist/pitch (1, 25, 56 m, 0.78)
// but looks from yaw 0.9: the fronts (windows + doors) of three yards face the
// camera and the main lake stays in the upper right. The -0.62 art yaw only
// exposes one windowed facade at night.
func TestAmbientLifeNightRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_DIR to render the 0.2.5 night comparison frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	lifeReviewEnv(t)

	rejects := 0
	var recents [][]byte
	animSeconds := lifeAnimStill

	artLockEnvAt(t, filepath.Join(dir, "night-dusk.png"), "19:00")
	app, a := startValley(t, nsgotest.Size(lifeReviewFrameW, lifeReviewFrameH))
	if a.Map() == nil {
		t.Fatal("night review scene has no generated map")
	}
	artCheckTerrain(t, a)
	placed, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	for i := range placed {
		st := &placed[i]
		if st.Kind == build.StructureCottage {
			log.Printf("LIFE_HUT cottage=%d seed=%d lampStep=%d", i, st.Seed, buildmesh.YardLampStep(st))
		}
	}
	lifeVillageCamera(a, shiftX, shiftZ, lifeNightDist, lifeNightYaw, lifeNightPitch)
	log.Printf("LIFE_NIGHT_CAMERA view=%.0fx%.0f target=(%.2f,%.2f) dist=%.1f yaw=%.2f pitch=%.2f shift=(%d,%d)",
		a.ViewW(), a.ViewH(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, shiftX, shiftZ)

	for _, frame := range []struct {
		label string
		time  string
	}{
		{"night-dusk", "18:15"},
		{"night-sunset", "19:00"},
		{"night-night", "20:15"},
	} {
		lifeSetClock(t, app, a, frame.time, animSeconds)
		lifeSettleAndCapture(t, app, a, frame.label, filepath.Join(dir, frame.label+".png"), animSeconds, &rejects, &recents)
		lifeLogState(frame.label, a, animSeconds)
	}

	// Same night instant with the new window light/starlight switched off. A
	// separate deterministic app keeps the map, village, camera and clock
	// identical; it is the same-frame comparison for the night effects.
	artLockEnvAt(t, filepath.Join(dir, "night-off.png"), "20:15")
	t.Setenv("VALLEYHAVEN_NIGHT", "off")
	offApp, offA := startValley(t, nsgotest.Size(lifeReviewFrameW, lifeReviewFrameH))
	if offA.Map() == nil {
		t.Fatal("night-off review scene has no generated map")
	}
	artCheckTerrain(t, offA)
	_, offShiftX, offShiftZ := artPlaceVillageShifted(t, offApp, offA)
	lifeVillageCamera(offA, offShiftX, offShiftZ, lifeNightDist, lifeNightYaw, lifeNightPitch)
	if offShiftX != shiftX || offShiftZ != shiftZ {
		t.Fatalf("night-off village shift (%d,%d) != main (%d,%d)", offShiftX, offShiftZ, shiftX, shiftZ)
	}
	lifeSetClock(t, offApp, offA, "20:15", animSeconds)
	lifeSettleAndCapture(t, offApp, offA, "night-off", filepath.Join(dir, "night-off.png"), animSeconds, &rejects, &recents)
	lifeLogState("night-off", offA, animSeconds)
	log.Printf("LIFE_NIGHT_DONE rejects=%d dusk=18:15 sunset=19:00 night=20:15 season=summer weather=clear anim=%.1fs", rejects, animSeconds)
}

// TestAmbientLifeDayRenders writes the 0.2.5 day fauna originals: a summer
// morning flock crossing the village and a spring flower-bank butterfly
// close-up. Set VALLEYHAVEN_LIFE_DAY_DIR to render.
//
// The day-0 09:38 slot schedules the forest corridor event (route 1) whose
// midpoint passes ~0.8 m from the village camera target, at ~14 m altitude.
// The camera uses dist 64 / pitch 0.72 so the flock sits in the top third.
func TestAmbientLifeDayRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_DAY_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_DAY_DIR to render the 0.2.5 day fauna frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rejects := 0
	var recents [][]byte
	anim := lifeAnimStill

	t.Run("birds", func(t *testing.T) {
		t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
		lifeReviewEnv(t)
		artLockEnvAt(t, filepath.Join(dir, "fauna-bird.png"), "09:48")
		app, a := startValley(t, nsgotest.Size(lifeReviewFrameW, lifeReviewFrameH))
		if a.Map() == nil {
			t.Fatal("bird review scene has no generated map")
		}
		artCheckTerrain(t, a)
		_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
		lifeVillageCamera(a, shiftX, shiftZ, lifeDayDist, lifeDayYaw, lifeDayPitch)
		log.Printf("LIFE_DAY_CAMERA view=%.0fx%.0f target=(%.2f,%.2f) dist=%.1f yaw=%.2f pitch=%.2f shift=(%d,%d)",
			a.ViewW(), a.ViewH(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, shiftX, shiftZ)
		for _, frame := range []struct {
			label string
			time  string
		}{{"bird-0944", "09:44"}, {"fauna-bird", "09:48"}, {"bird-0952", "09:52"}} {
			lifeSetClock(t, app, a, frame.time, anim)
			lifeSettleAndCapture(t, app, a, frame.label, filepath.Join(dir, frame.label+".png"), anim, &rejects, &recents)
			lifeLogState(frame.label, a, anim)
		}
	})

	t.Run("butterflies", func(t *testing.T) {
		t.Setenv("VALLEYHAVEN_ART_SEASON", "4")
		lifeReviewEnv(t)
		artLockEnvAt(t, filepath.Join(dir, "fauna-butterfly.png"), "10:20")
		app, a := startValley(t, nsgotest.Size(lifeReviewFrameW, lifeReviewFrameH))
		if a.Map() == nil {
			t.Fatal("butterfly review scene has no generated map")
		}
		artCheckTerrain(t, a)
		artPlaceVillageShifted(t, app, a)
		// Open lakeshore flower drift (spring 5 m cell (5,-4), 38 flowers) with
		// a blossom tree at the right edge; two strong butterflies are in view
		// at anim ~6.0 s.
		a.Cam().TargetX, a.Cam().TargetZ = 25.8, -21.0
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 26, -0.62, 0.70
		a.Cam().Clamp()
		lifeSetClock(t, app, a, "10:20", anim)
		lifeSettleAndCapture(t, app, a, "fauna-butterfly", filepath.Join(dir, "fauna-butterfly.png"), anim, &rejects, &recents)
		lifeLogState("fauna-butterfly", a, anim)
		log.Printf("LIFE_DAY_DONE rejects=%d", rejects)
	})
}

// TestAmbientLifeBirdMotionRenders captures the 0.2.5 continuous motion
// evidence at 8 FPS: 48 frames (6.0 s) of the day-0 forest-corridor flock
// crossing the village while the world clock advances 0.5 game minute per
// 0.125 s real frame (the whole event covers 09:38:08..10:11:04). Set
// VALLEYHAVEN_LIFE_BIRD_MOTION_DIR to write frames.
func TestAmbientLifeBirdMotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_BIRD_MOTION_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_BIRD_MOTION_DIR to render the 0.2.5 bird motion frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	lifeReviewEnv(t)
	artLockEnvAt(t, filepath.Join(dir, "life-motion-bird.png"), "09:39")
	app, a := startValley(t, nsgotest.Size(720, 450))
	if a.Map() == nil {
		t.Fatal("life bird motion scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	// A wider route-covering frame (dist 100, pitch 0.74, target (10,12)) keeps
	// the whole forest corridor in view so the flock stays on screen for ~5.6 s
	// of the 6.0 s segment; the closer 64 m day still shows bigger silhouettes.
	a.Cam().TargetX, a.Cam().TargetZ = 10, 12
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 100, -0.62, 0.74
	a.Cam().Clamp()
	log.Printf("LIFE_MOTION_CAMERA part=bird view=%.0fx%.0f target=(%.2f,%.2f) dist=%.1f yaw=%.2f pitch=%.2f shift=(%d,%d)",
		a.ViewW(), a.ViewH(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, shiftX, shiftZ)

	rejects := 0
	var recents [][]byte
	const birdFrames = 48
	baseUS := int64(580) * environment.MicrosecondsPerMinute // 09:40:00
	stepUS := environment.MicrosecondsPerMinute / 2          // 0.5 game min = 0.125 s at 1x
	for frame := 0; frame < birdFrames; frame++ {
		anim := float32(6.0 + float64(frame)*0.125)
		label := fmt.Sprintf("life-bird-%04d", frame)
		for i := 0; i < 6; i++ {
			a.SetClockMicroseconds(baseUS + int64(frame)*stepUS)
			a.SetElapsed(time.Duration(float64(anim)*float64(time.Second)) - 10*time.Millisecond)
			a.SetAnimationTime(time.Duration(float64(anim) * float64(time.Second)))
			app.Advance(10 * time.Millisecond)
		}
		a.SetClockMicroseconds(baseUS + int64(frame)*stepUS)
		app.Post(func() { a.BumpTimeTick() })
		img, misses := windMotionReadback(t, app, label, recents)
		rejects += misses
		recents = append(recents, img.Pix)
		if len(recents) > 3 {
			recents = recents[len(recents)-3:]
		}
		saveWindFrame(t, filepath.Join(dir, label+".png"), img)
		f, b, br := a.Render().LastLifeCounts()
		life := environment.AmbientLifeAt(terrain.Seed, a.ClockMicroseconds(), terrain.Season, a.WeatherState())
		log.Printf("LIFE_MOTION part=bird frame=%d clock=%s anim=%.3fs counts=(%d,%d,%d) bird=%.2f firefly=%.2f",
			frame, environment.FormatMinute(a.ClockMinute()), anim, f, b, br, life.BirdActivity, life.FireflyActivity)
	}
	log.Printf("LIFE_MOTION_DONE part=bird frames=%d fps=8 window=6.0s rejects=%d seed=%d shift=(%d,%d) view=%.0fx%.0f",
		birdFrames, rejects, terrain.Seed, shiftX, shiftZ, a.ViewW(), a.ViewH())
}

// TestAmbientLifeFireflyMotionRenders captures the 3.0 s summer-night firefly
// close-up appended after the bird crossing. Set
// VALLEYHAVEN_LIFE_FIREFLY_MOTION_DIR to write frames.
func TestAmbientLifeFireflyMotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LIFE_FIREFLY_MOTION_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_LIFE_FIREFLY_MOTION_DIR to render the 0.2.5 firefly motion frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "1")
	lifeReviewEnv(t)
	artLockEnvAt(t, filepath.Join(dir, "life-motion-firefly.png"), "22:00")
	app, a := startValley(t, nsgotest.Size(720, 450))
	if a.Map() == nil {
		t.Fatal("life firefly motion scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	artPlaceVillageShifted(t, app, a)
	lifeSetClock(t, app, a, "22:00", 6.0)
	// Same framing as the night comparison so the 3 s segment continues the
	// approved night still: two of the five fireflies read clearly against the
	// meadow/forest edge (a closer camera puts them under the canopy).
	a.Cam().TargetX, a.Cam().TargetZ = 1.0, 25.0
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 56, 0.9, 0.78
	a.Cam().Clamp()
	for i := 0; i < 6; i++ {
		a.SetClockMicroseconds(int64(22*60) * environment.MicrosecondsPerMinute)
		a.SetElapsed(time.Duration(float64(6.0)*float64(time.Second)) - 10*time.Millisecond)
		a.SetAnimationTime(time.Duration(float64(6.0) * float64(time.Second)))
		app.Advance(10 * time.Millisecond)
	}
	log.Printf("LIFE_MOTION_CAMERA part=firefly view=%.0fx%.0f target=(%.2f,%.2f) dist=%.1f yaw=%.2f pitch=%.2f",
		a.ViewW(), a.ViewH(), a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch)

	rejects := 0
	var recents [][]byte
	const fireflyFrames = 24
	baseUS := int64(22*60) * environment.MicrosecondsPerMinute
	for frame := 0; frame < fireflyFrames; frame++ {
		anim := float32(6.0 + float64(frame)*0.125)
		label := fmt.Sprintf("life-firefly-%04d", frame)
		for i := 0; i < 6; i++ {
			a.SetClockMicroseconds(baseUS)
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
		f, b, br := a.Render().LastLifeCounts()
		life := environment.AmbientLifeAt(terrain.Seed, a.ClockMicroseconds(), terrain.Season, a.WeatherState())
		log.Printf("LIFE_MOTION part=firefly frame=%d clock=%s anim=%.3fs counts=(%d,%d,%d) bird=%.2f firefly=%.2f",
			frame, environment.FormatMinute(a.ClockMinute()), anim, f, b, br, life.BirdActivity, life.FireflyActivity)
	}
	log.Printf("LIFE_MOTION_DONE part=firefly frames=%d fps=8 window=3.0s rejects=%d seed=%d view=%.0fx%.0f",
		fireflyFrames, rejects, terrain.Seed, a.ViewW(), a.ViewH())
}
