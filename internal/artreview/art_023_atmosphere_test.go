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

// TestAtmosphereReviewRenders captures the 0.2.3 single four-panel evidence
// set from one app start and one generated art-village map:
//
//	top row    spring 10:05 cloudy, same camera; the right frame only advances
//	           the cloud-shadow offset by 15 real seconds (one game hour), the
//	           sun/weather/animation are locked;
//	bottom row spring 06:15 clear, slightly wider camera showing the lake bank
//	           and ridge together; the left frame has all 0.2.3 air effects
//	           switched off (a zero atmosphere fixture reproduces the 0.2.2
//	           baseline), the right frame is the normal automatic state.
//
// Set VALLEYHAVEN_ATMOSPHERE_DIR to write atmosphere-*.png.
func TestAtmosphereReviewRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ATMOSPHERE_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_ATMOSPHERE_DIR to render the cloud/mist comparison frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "")
	artLockEnvAt(t, filepath.Join(dir, "atmosphere-cloudy-a.png"), "10:05")
	// Let the sandbox hand selection drive weather so the same map can go
	// cloudy -> clear without an env override surviving at app start.
	t.Setenv("VALLEYHAVEN_WEATHER", "")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("atmosphere scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if mathAbs(float64(a.TimeOfDay()-float32(artTime))) > 0.002 {
		t.Fatalf("atmosphere clock = %v, want ~10:05", a.TimeOfDay())
	}
	if a.TimePlayingDefault() {
		t.Fatal("atmosphere review scene must start paused")
	}
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	villageCam := func() {
		a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
		a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
		a.Cam().Clamp()
	}
	wide := artScenes["wide"]
	wideCam := func() {
		a.Cam().TargetX = wide.targetX + float32(shiftX)*build.BuildingModule
		a.Cam().TargetZ = wide.targetZ + float32(shiftZ)*build.BuildingModule
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = wide.dist, wide.yaw, wide.pitch
		a.Cam().Clamp()
	}
	villageCam()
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
		log.Printf("ATMOSPHERE_SHOT label=%s season=%d time=%.4f sample=%s weather=%s cloud=%.2f weatherFog=%.2f precip=%.2f sun=%.3f dayShadow=%.3f cloudOffset=(%.2f,%.2f) cloudShadow=%.3f lowFog=%.3f animationTime=%v mapRev=%d",
			label, terrain.Season, a.TimeOfDay(), source, w.Kind, w.Cloud, w.Fog, w.PrecipIntensity,
			base.SunIntensity, base.DayShadow, atm.CloudOffsetX, atm.CloudOffsetZ, atm.CloudShadow, atm.LowFog,
			a.AnimationTime(), a.MapRev())
	}

	mapRevStart := a.MapRev()
	// Top row: fixed spring 10:05 cloudy on the village camera. The weather is
	// a steady sandbox hand lock, so the sun and all animation stay fixed.
	setWeather(environment.WeatherCloudy, false)
	settle()
	atmCloudy := atmosphereSample()
	if atmCloudy.CloudShadow < 0.19 {
		t.Fatalf("cloudy 10:05 cloud shadow = %.3f, want the peak ~0.20", atmCloudy.CloudShadow)
	}
	capture("atmosphere-cloudy-a")
	logSample("atmosphere-cloudy-a", atmCloudy, "auto atmosphere, steady cloudy")
	// Only the cloud-shadow offset advances: sample the same weather and
	// clear-sky daylight another 15 real seconds (one game hour) along the
	// world-time advection, keep its strengths, then force that atmosphere
	// through the renderer fixture. Sun/time-of-day and animation time do not
	// change.
	advancedUS := a.ClockMicroseconds() + 60*minuteUS
	atmAdvanced := environment.AtmosphereAt(terrain.Seed, advancedUS, terrain.Season, a.WeatherState(), environment.LightingAt(a.TimeOfDay(), terrain.Season))
	if atmAdvanced.CloudShadow != atmCloudy.CloudShadow || atmAdvanced.LowFog != atmCloudy.LowFog {
		t.Fatalf("cloud advance changed non-offset strengths: %+v -> %+v", atmCloudy, atmAdvanced)
	}
	if atmAdvanced.CloudOffsetX == atmCloudy.CloudOffsetX && atmAdvanced.CloudOffsetZ == atmCloudy.CloudOffsetZ {
		t.Fatal("cloud offset did not advance")
	}
	cloudAdvance := atmAdvanced
	a.Render().SetAtmosphereFixture(&cloudAdvance)
	capture("atmosphere-cloudy-b")
	logSample("atmosphere-cloudy-b", atmAdvanced, "cloud offset +15s only (fixture), sun/weather/animation locked")
	a.Render().SetAtmosphereFixture(nil)
	// Reset the clock to 06:15 for the lower row; same map, no season switch.
	setWeather(environment.WeatherClear, false)
	setClock(day0(6, 15))
	wideCam()
	settle()
	atmMist := atmosphereSample()
	if atmMist.LowFog < 0.99 || atmMist.CloudShadow != 0 {
		t.Fatalf("spring 06:15 clear atmosphere = %+v, want fog peak with no cloud shadow", atmMist)
	}
	// Left frame: a zero atmosphere fixture disables cloud shadow, low fog and
	// the extra aerial perspective: the 0.2.2 baseline at the same camera.
	a.Render().SetAtmosphereFixture(&environment.Atmosphere{})
	capture("atmosphere-mist-off")
	logSample("atmosphere-mist-off", environment.Atmosphere{}, "zero fixture: pre-0.2.3 baseline (fog/aerial off)")
	// Right frame: normal automatic 0.2.3 state.
	a.Render().SetAtmosphereFixture(nil)
	capture("atmosphere-mist-on")
	logSample("atmosphere-mist-on", atmMist, "automatic spring 06:15 clear (fog peak + aerial)")
	if a.MapRev() != mapRevStart {
		t.Fatalf("review frame sequence rebuilt the map: rev %d -> %d", mapRevStart, a.MapRev())
	}
	log.Printf("atmosphere review: 4 frames from one map (no season switch), shift=(%d,%d), rejects=%d, mapRev=%d",
		shiftX, shiftZ, rejects, a.MapRev())
}
