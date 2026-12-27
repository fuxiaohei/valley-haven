package artreview

import (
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
	"valleyhaven/internal/mapgen"
)

// TestPrecipReviewCheck runs the 0.2.2 live playthrough on the fixed
// art-village scene: light rain -> heavy rain while playing, paused camera
// turn, hand-select clear and advance the clock until dry, then early-winter
// snow accumulation/residual and a rainy night look. Set
// VALLEYHAVEN_PRECIP_CHECK=1 to run. Frames are written only when
// VALLEYHAVEN_PRECIP_CHECK_DIR is also set (for manual inspection).
func TestPrecipReviewCheck(t *testing.T) {
	if os.Getenv("VALLEYHAVEN_PRECIP_CHECK") == "" {
		t.Skip("set VALLEYHAVEN_PRECIP_CHECK=1 to run the precipitation review check")
	}
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PRECIP_CHECK_DIR"))
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	LockEnv(t, filepath.Join(t.TempDir(), "precip-check.png"))
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("precip check scene has no generated map")
	}
	artCheckTerrain(t, a)
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	settle := func() {
		for i := 0; i < 3; i++ {
			a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
			a.SetAnimationTime(artFixedElapsed)
			app.Advance(10 * time.Millisecond)
		}
	}
	app.Advance(120 * time.Millisecond)
	post := func(fn func()) {
		app.Post(fn)
		app.Advance(16 * time.Millisecond)
	}
	setClock := func(us int64) {
		a.SetClockMicroseconds(us)
		post(func() { a.BumpTimeTick() })
	}
	setWeather := func(kind environment.WeatherKind, auto bool) {
		ok := false
		post(func() { ok = a.SetWeather(kind, auto) })
		if !ok {
			t.Fatalf("weather selection rejected: kind=%s auto=%v", kind, auto)
		}
	}
	work := func() (int64, int64, int64) { return a.Render().FrameWork() }
	day0 := func(h, m int64) int64 {
		return (h*60 + m) * environment.MicrosecondsPerMinute
	}
	setClock(day0(10, 5))
	setWeather(environment.WeatherClear, false)
	settle()
	clearCalls, clearTris, clearInst := work()
	if clearInst == 0 {
		t.Fatal("clear baseline rendered no instances")
	}

	// Light rain: particles appear immediately even while paused.
	setWeather(environment.WeatherLightRain, false)
	settle()
	lightCalls, _, lightInst := work()
	if lightCalls != clearCalls+1 {
		t.Fatalf("light rain draw calls = %d, want clear+1=%d", lightCalls, clearCalls+1)
	}
	if lightInst <= clearInst {
		t.Fatalf("light rain added no visible instances: clear=%d light=%d", clearInst, lightInst)
	}
	// Play ~10 real seconds (40 game minutes) of light rain, then switch to
	// heavy rain for another 10 seconds; wetness and particle count both rise.
	post(func() {
		if !a.IsTimePlaying() {
			a.ToggleTimePlay()
		}
	})
	app.Advance(10 * time.Second)
	lightWet := a.SurfaceState().Wetness
	if lightWet <= 0.02 {
		t.Fatalf("light rain did not wet the ground: %.3f", lightWet)
	}
	setWeather(environment.WeatherHeavyRain, false)
	app.Advance(10 * time.Second)
	heavyWet := a.SurfaceState().Wetness
	heavyState := a.WeatherState()
	settle()
	heavyCalls, heavyTris, heavyInst := work()
	if heavyWet <= lightWet+0.03 {
		t.Fatalf("heavy rain did not increase wetness: light=%.3f heavy=%.3f", lightWet, heavyWet)
	}
	if heavyState.Precip != environment.PrecipitationRain || heavyState.PrecipIntensity < 0.8 {
		t.Fatalf("heavy rain state = %+v", heavyState)
	}
	if heavyCalls == 0 {
		t.Fatal("heavy rain submitted no draw calls")
	}
	if heavyInst <= lightInst {
		t.Fatalf("heavy rain did not use more particles than light: light=%d heavy=%d", lightInst, heavyInst)
	}
	if heavyTris <= clearTris {
		t.Fatalf("heavy rain added no triangles: clear=%d heavy=%d", clearTris, heavyTris)
	}

	// Pause, turn the camera and confirm the world clock, weather, surface and
	// particle draw stay stable (no per-turn random re-draw pop).
	post(func() {
		if a.IsTimePlaying() {
			a.ToggleTimePlay()
		}
	})
	pauseUS := a.ClockMicroseconds()
	pauseSurface := a.SurfaceState()
	a.Cam().Yaw += 0.35
	a.Cam().Clamp()
	settle()
	turnCalls, _, turnInst := work()
	pauseDelta := a.ClockMicroseconds() - pauseUS
	if pauseDelta != 0 || a.SurfaceState() != pauseSurface {
		t.Fatalf("paused camera turn advanced state: clock %d->%d surface %+v->%+v",
			pauseUS, a.ClockMicroseconds(), pauseSurface, a.SurfaceState())
	}
	// Hand-select clear at the same camera: the single particle batch stops,
	// wetness freezes at the switch snapshot, then dries fully after two game
	// hours.
	setWeather(environment.WeatherClear, false)
	settle()
	clearCalls2, _, _ := work()
	wetAfterStop := a.SurfaceState().Wetness
	if clearCalls2 != turnCalls-1 {
		t.Fatalf("clear after rain draw calls = %d, want rain-1=%d", clearCalls2, turnCalls-1)
	}
	if wetAfterStop < heavyWet-0.08 || wetAfterStop > heavyWet+0.08 {
		t.Fatalf("wetness jumped when rain stopped: before=%.3f after=%.3f", heavyWet, wetAfterStop)
	}
	setClock(a.ClockMicroseconds() + 2*60*environment.MicrosecondsPerMinute + 5*environment.MicrosecondsPerMinute)
	settle()
	dryWet := a.SurfaceState().Wetness
	if dryWet > 0.005 {
		t.Fatalf("ground did not dry after two clear game hours: %.3f", dryWet)
	}

	// Rainy night inspection frame (only written when a check dir is set).
	setClock(day0(22, 0))
	setWeather(environment.WeatherHeavyRain, false)
	settle()
	var nightTris, nightInst int64
	if dir != "" {
		img := artStableReadback(t, app, "precip-check-night", new(int))
		if err := artCheckWorldPixels(img); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, "check-rain-night.png"))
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
	_, nightTris, nightInst = work()
	if nightInst <= 0 || nightTris <= 0 {
		t.Fatalf("night rain rendered no particles: tris=%d inst=%d", nightTris, nightInst)
	}

	// Early winter: six game hours of snow leave a full fresh cover; clearing
	// stops flakes while the residual snow stays at the switch snapshot.
	setWeather(0, true)
	post(func() { a.SwitchSeason(mapgen.SeasonEarlyWinter) })
	for k := 0; k < 20 && a.Transitioning(); k++ {
		app.Advance(100 * time.Millisecond)
	}
	if a.Transitioning() || a.Map() == nil || a.Map().Params.Season != mapgen.SeasonEarlyWinter {
		t.Fatalf("early-winter switch failed for precip check")
	}
	setClock(day0(4, 5))
	setWeather(environment.WeatherHeavySnow, false)
	setClock(day0(10, 5))
	freshSnow := a.SurfaceState().FreshSnow
	snowState := a.WeatherState()
	settle()
	snowCalls, snowTris, snowInst := work()
	if snowState.Precip != environment.PrecipitationSnow || snowState.PrecipIntensity < 0.85 {
		t.Fatalf("heavy snow state = %+v", snowState)
	}
	if freshSnow < 0.89 {
		t.Fatalf("six snow hours left only %.3f fresh cover", freshSnow)
	}
	if snowTris <= nightTris/2 || snowInst == 0 || snowCalls == 0 {
		t.Fatalf("snow frame missing particles: calls=%d tris=%d inst=%d", snowCalls, snowTris, snowInst)
	}
	setWeather(environment.WeatherClear, false)
	settle()
	residual := a.SurfaceState().FreshSnow
	if residual < 0.89 {
		t.Fatalf("residual snow vanished the instant snow stopped: %.3f", residual)
	}
	setClock(a.ClockMicroseconds() + 2*60*environment.MicrosecondsPerMinute)
	settle()
	afterMelt := a.SurfaceState().FreshSnow
	if afterMelt <= 0 || afterMelt >= residual-0.05 {
		t.Fatalf("fresh snow did not melt gradually over game time: %.3f -> %.3f", residual, afterMelt)
	}
	log.Printf("PRECIP_CHECK clearCalls=%d lightCalls=%d heavyCalls=%d turnCalls=%d clearCalls2=%d heavyTris=%d lightInst=%d heavyInst=%d turnInst=%d nightTris=%d nightInst=%d snowCalls=%d snowTris=%d snowInst=%d lightWet=%.3f heavyWet=%.3f wetAfterStop=%.3f dryWet=%.4f freshSnow=%.3f residual=%.3f afterMelt=%.3f pauseClockDelta=%d mapRev=%d",
		clearCalls, lightCalls, heavyCalls, turnCalls, clearCalls2, heavyTris, lightInst, heavyInst, turnInst, nightTris, nightInst,
		snowCalls, snowTris, snowInst, lightWet, heavyWet, wetAfterStop, dryWet,
		freshSnow, residual, afterMelt, pauseDelta, a.MapRev())
}
