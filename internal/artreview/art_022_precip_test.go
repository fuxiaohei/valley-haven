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
	"valleyhaven/internal/mapgen"
)

// TestPrecipReviewRenders captures the 0.2.2 single four-panel evidence set
// from the 0.2.1 art-village camera and village fixture at fixed 10:05
// lighting. Spring is generated once for heavy rain and the still-wet clear
// aftermath; early winter is generated once (via one season switch on the
// same running scene) for heavy snow and the residual-snow clear aftermath.
// Set VALLEYHAVEN_PRECIP_DIR to write precip-*.png.
func TestPrecipReviewRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PRECIP_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_PRECIP_DIR to render the spring/winter precipitation comparison frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", "")
	artLockEnvAt(t, filepath.Join(dir, "precip-spring-rain.png"), "10:05")
	// Clear the locked-clear env override so sandbox hand selection exercises
	// the real weather/surface snapshot path.
	t.Setenv("VALLEYHAVEN_WEATHER", "")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("precip scene has no generated map")
	}
	_ = artCheckTerrain(t, a)
	if mathAbs(float64(a.TimeOfDay()-float32(artTime))) > 0.002 {
		t.Fatalf("precip clock = %v, want ~10:05", a.TimeOfDay())
	}
	if a.TimePlayingDefault() {
		t.Fatal("precip review scene must start paused")
	}
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	setVillageCam := func() {
		a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
		a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
		a.Cam().Clamp()
	}
	setVillageCam()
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
	logSample := func(label string, season int, source string) {
		w := a.WeatherState()
		s := a.SurfaceState()
		m := a.ManualSurface()
		light := environment.ApplyWeather(environment.LightingAt(a.TimeOfDay(), season), w)
		log.Printf("PRECIP_SHOT label=%s season=%d sample=%s weather=%s precipKind=%d rain=%.2f snow=%.2f wet=%.3f freshSnow=%.3f manualOrigin=%d originWet=%.3f originSnow=%.3f sun=%.3f cloud=%.2f sky=(%.3f,%.3f,%.3f) mapRev=%d",
			label, season, source, w.Kind, w.Precip, func() float32 {
				if w.Precip == environment.PrecipitationRain {
					return w.PrecipIntensity
				}
				return 0
			}(), func() float32 {
				if w.Precip == environment.PrecipitationSnow {
					return w.PrecipIntensity
				}
				return 0
			}(), s.Wetness, s.FreshSnow, m.StartUS, m.Wetness, m.FreshSnow,
			light.SunIntensity, w.Cloud, light.Sky[0], light.Sky[1], light.Sky[2], a.MapRev())
	}

	// Spring heavy rain: hand-select at 08:05 so two game hours elapse by the
	// fixed 10:05 camera frame (wetness reaches the 0.85 profile target).
	setClock(day0(8, 5))
	setWeather(environment.WeatherHeavyRain, false)
	setClock(day0(10, 5))
	capture("precip-spring-rain")
	logSample("precip-spring-rain", mapgen.SeasonSpring, "manual:08:05->10:05 heavy-rain")
	// Stop the rain at 10:05: particles vanish immediately while wetness stays
	// at the switch snapshot and the lighting returns to clear.
	setWeather(environment.WeatherClear, false)
	capture("precip-spring-wet")
	logSample("precip-spring-wet", mapgen.SeasonSpring, "manual:clear-at-10:05 snapshot-wet")
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_PRECIP_SPRING_ONLY")) != "" {
		log.Printf("precip review: 2 spring rework frames from one map (winter evidence retained), shift=(%d,%d), rejects=%d", shiftX, shiftZ, rejects)
		return
	}
	// Back to automatic, then one season switch builds the early-winter map
	// once for both snow frames.
	setWeather(0, true)
	app.Post(func() { a.SwitchSeason(mapgen.SeasonEarlyWinter) })
	app.Advance(16 * time.Millisecond)
	for k := 0; k < 20 && a.Transitioning(); k++ {
		app.Advance(100 * time.Millisecond)
	}
	if a.Transitioning() || a.Map() == nil || a.Map().Params.Season != mapgen.SeasonEarlyWinter {
		t.Fatalf("early-winter switch failed: transitioning=%v season=%d", a.Transitioning(), a.Map().Params.Season)
	}
	setVillageCam()
	// Heavy snow: hand-select at 04:05 and advance six game hours to the fixed
	// 10:05 frame so fresh snow reaches the 0.90 profile target.
	setClock(day0(4, 5))
	setWeather(environment.WeatherHeavySnow, false)
	setClock(day0(10, 5))
	capture("precip-winter-snow")
	logSample("precip-winter-snow", mapgen.SeasonEarlyWinter, "manual:04:05->10:05 heavy-snow")
	// Snow stops at 10:05: fresh snow remains on roofs/ground at the switch
	// snapshot with no falling particles and clear lighting.
	setWeather(environment.WeatherClear, false)
	capture("precip-winter-residual")
	logSample("precip-winter-residual", mapgen.SeasonEarlyWinter, "manual:clear-at-10:05 snapshot-snow")
	log.Printf("precip review: 4 frames from spring+winter maps (one build each), shift=(%d,%d), rejects=%d", shiftX, shiftZ, rejects)
}
