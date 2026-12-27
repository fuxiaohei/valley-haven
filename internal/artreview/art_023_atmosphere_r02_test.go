package artreview

import (
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
)

// TestAtmosphereReworkRenders is the compact r02 re-review evidence after the
// two P2 fixes (aerial perspective must add to distance fog; cloud shadow
// stronger and a little smaller). It emits four frames only:
//
//	top    spring 10:05 cloudy, art-village camera: cloud pass A / +15 s only
//	bottom spring 12:00 clear, overview camera showing the outer ridges:
//	       aerial increment off (zero fixture) / on (automatic)
//
// The approved morning-fog evidence from r01 is intentionally not re-shot.
// Set VALLEYHAVEN_ATMOSPHERE_R02_DIR to write atmosphere-r02-*.png.
func TestAtmosphereReworkRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ATMOSPHERE_R02_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_ATMOSPHERE_R02_DIR to render the r02 cloud/aerial re-review frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "")
	artLockEnvAt(t, filepath.Join(dir, "atmosphere-r02-cloudy-a.png"), "10:05")
	// Sandbox hand selection drives the weather so one start can go cloudy ->
	// clear without an env override surviving at app start.
	t.Setenv("VALLEYHAVEN_WEATHER", "")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("atmosphere r02 scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if mathAbs(float64(a.TimeOfDay()-float32(artTime))) > 0.002 {
		t.Fatalf("atmosphere r02 clock = %v, want ~10:05", a.TimeOfDay())
	}
	if a.TimePlayingDefault() {
		t.Fatal("atmosphere r02 scene must start paused")
	}
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
	settle := func() {
		for i := 0; i < 4; i++ {
			a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
			a.SetAnimationTime(artFixedElapsed)
			app.Advance(10 * time.Millisecond)
		}
	}
	for i := 0; i < 20; i++ {
		a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
		a.SetAnimationTime(artFixedElapsed)
		app.Advance(10 * time.Millisecond)
	}
	artCheckFraming(t, a, scene)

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
	rejects := 0
	var recents [][]byte
	capture := func(label string) {
		settle()
		img := artStableReadback(t, app, label, &rejects, recents...)
		recents = append(recents, img.Pix)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		if err := artCheckWorldPixels(img); err != nil {
			t.Fatal(err)
		}
		if err := artCheckFrameEdges(img); err != nil {
			t.Fatal(err)
		}
		save(label, img)
	}
	minuteUS := environment.MicrosecondsPerMinute
	day0 := func(h, m int64) int64 { return (h*60 + m) * minuteUS }
	setClock := func(us int64) {
		a.SetClockMicroseconds(us)
		app.Post(func() { a.BumpTimeTick() })
		app.Advance(16 * time.Millisecond)
	}
	setWeather := func(kind environment.WeatherKind, auto bool) {
		ok := false
		app.Post(func() { ok = a.SetWeather(kind, auto) })
		app.Advance(16 * time.Millisecond)
		if !ok {
			t.Fatalf("weather selection rejected: kind=%s auto=%v", kind, auto)
		}
	}
	atmosphereSample := func() environment.Atmosphere {
		w := a.WeatherState()
		base := environment.LightingAt(a.TimeOfDay(), terrain.Season)
		return environment.AtmosphereAt(terrain.Seed, a.ClockMicroseconds(), terrain.Season, w, base)
	}
	logSample := func(label string, atm environment.Atmosphere, source string) {
		w := a.WeatherState()
		base := environment.LightingAt(a.TimeOfDay(), terrain.Season)
		log.Printf("ATMOSPHERE_R02 label=%s time=%.4f sample=%s weather=%s cloud=%.2f weatherFog=%.2f precip=%.2f sun=%.3f dayShadow=%.3f cloudOffset=(%.2f,%.2f) cloudShadow=%.3f lowFog=%.3f animationTime=%v mapRev=%d",
			label, a.TimeOfDay(), source, w.Kind, w.Cloud, w.Fog, w.PrecipIntensity,
			base.SunIntensity, base.DayShadow, atm.CloudOffsetX, atm.CloudOffsetZ, atm.CloudShadow, atm.LowFog,
			a.AnimationTime(), a.MapRev())
	}

	mapRevStart := a.MapRev()
	// Top row: identical framing/time to the r01 cloudy pair. Only the cloud
	// offset is forced on the second frame; sun/weather/animation stay locked.
	setWeather(environment.WeatherCloudy, false)
	settle()
	atmCloudy := atmosphereSample()
	if atmCloudy.CloudShadow < 0.27 {
		t.Fatalf("cloudy 10:05 cloud shadow = %.3f, want the r02 peak ~0.28", atmCloudy.CloudShadow)
	}
	capture("atmosphere-r02-cloudy-a")
	logSample("atmosphere-r02-cloudy-a", atmCloudy, "auto atmosphere, steady cloudy")
	advancedUS := a.ClockMicroseconds() + 60*minuteUS
	atmAdvanced := environment.AtmosphereAt(terrain.Seed, advancedUS, terrain.Season, a.WeatherState(),
		environment.LightingAt(a.TimeOfDay(), terrain.Season))
	if atmAdvanced.CloudShadow != atmCloudy.CloudShadow || atmAdvanced.LowFog != atmCloudy.LowFog {
		t.Fatalf("cloud advance changed non-offset strengths: %+v -> %+v", atmCloudy, atmAdvanced)
	}
	a.Render().SetAtmosphereFixture(&atmAdvanced)
	capture("atmosphere-r02-cloudy-b")
	logSample("atmosphere-r02-cloudy-b", atmAdvanced, "cloud offset +15s only (fixture), sun/weather/animation locked")
	a.Render().SetAtmosphereFixture(nil)

	// Bottom row: spring noon, clear, panoramic camera facing the north outer ridges;
	// the sunrise fog is zero, so only the extra aerial perspective differs.
	setWeather(environment.WeatherClear, false)
	setClock(day0(12, 0))
	a.Cam().TargetX, a.Cam().TargetZ = 0, 100
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 330, float32(math.Pi), 0.62
	a.Cam().Clamp()
	settle()
	atmNoon := atmosphereSample()
	if atmNoon.LowFog != 0 || atmNoon.CloudShadow != 0 {
		t.Fatalf("spring noon clear atmosphere = %+v, want no fog or cloud shadow", atmNoon)
	}
	if mathAbs(float64(a.TimeOfDay()-0.5)) > 0.002 {
		t.Fatalf("r02 overview clock = %v, want 12:00", a.TimeOfDay())
	}
	a.Render().SetAtmosphereFixture(&environment.Atmosphere{})
	capture("atmosphere-r02-ridge-off")
	logSample("atmosphere-r02-ridge-off", environment.Atmosphere{}, "zero fixture: aerial increment off")
	a.Render().SetAtmosphereFixture(nil)
	capture("atmosphere-r02-ridge-on")
	logSample("atmosphere-r02-ridge-on", atmosphereSample(), "automatic noon: aerial increment on")
	if a.MapRev() != mapRevStart {
		t.Fatalf("r02 review rebuilt the map: rev %d -> %d", mapRevStart, a.MapRev())
	}
	log.Printf("atmosphere r02 review: 4 frames from one map (no season switch), shift=(%d,%d), rejects=%d, mapRev=%d",
		shiftX, shiftZ, rejects, a.MapRev())
}
