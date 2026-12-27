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

// TestWeatherReviewRenders captures the 0.2.1 single comparison set from one
// app start and one generated art-village map: spring 10:05, seed 427, fixed
// camera and animation time, switching clear / cloudy / overcast through the
// sandbox hand picker. Set VALLEYHAVEN_WEATHER_DIR to write weather-*.png.
func TestWeatherReviewRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_WEATHER_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_WEATHER_DIR to render clear/cloudy/overcast comparison frames")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnvAt(t, filepath.Join(dir, "weather-clear.png"), "10:05")
	// Clear the locked-clear env override so the sandbox picker can switch.
	t.Setenv("VALLEYHAVEN_WEATHER", "")
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.Map() == nil {
		t.Fatal("weather scene has no generated map")
	}
	terrain := artCheckTerrain(t, a)
	if mathAbs(float64(a.TimeOfDay()-float32(artTime))) > 0.002 {
		t.Fatalf("weather clock = %v, want ~10:05", a.TimeOfDay())
	}
	if a.TimePlayingDefault() {
		t.Fatal("weather review scene must start paused")
	}
	scene := artScenes["village"]
	_, shiftX, shiftZ := artPlaceVillageShifted(t, app, a)
	a.Cam().TargetX = scene.targetX + float32(shiftX)*build.BuildingModule
	a.Cam().TargetZ = scene.targetZ + float32(shiftZ)*build.BuildingModule
	a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = scene.dist, scene.yaw, scene.pitch
	a.Cam().Clamp()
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
	picks := []struct {
		kind  environment.WeatherKind
		id    string
		label string
	}{
		{environment.WeatherClear, "weather-clear", "weather-clear"},
		{environment.WeatherCloudy, "weather-cloudy", "weather-cloudy"},
		{environment.WeatherOvercast, "weather-overcast", "weather-overcast"},
	}
	for _, pick := range picks {
		app.Press("id:weather-button")
		app.Advance(32 * time.Millisecond)
		app.Press("id:" + pick.id)
		app.Advance(32 * time.Millisecond)
		if kind, manual := a.WeatherSelection(); !manual || kind != pick.kind {
			t.Fatalf("%s selection = %v manual=%v, want %s", pick.label, kind, manual, pick.kind)
		}
		for i := 0; i < 4; i++ {
			a.SetElapsed(artFixedElapsed - 10*time.Millisecond)
			a.SetAnimationTime(artFixedElapsed)
			app.Advance(10 * time.Millisecond)
		}
		img := artStableReadback(t, app, pick.label, &rejects, recents...)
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
		save(pick.label, img)
		state := a.WeatherState()
		base := environment.LightingAt(a.TimeOfDay(), terrain.Season)
		light := environment.ApplyWeather(base, state)
		log.Printf("WEATHER_SHOT label=%s state=%s cloud=%.2f fog=%.2f precip=%.2f sun=%.3f ambient=(%.3f,%.3f,%.3f) sky=(%.3f,%.3f,%.3f) dayShadow=%.3f clear=%06x mapRev=%d",
			pick.label, state.Kind, state.Cloud, state.Fog, state.PrecipIntensity,
			light.SunIntensity, light.Ambient[0], light.Ambient[1], light.Ambient[2],
			light.Sky[0], light.Sky[1], light.Sky[2], light.DayShadow, light.ClearColor, a.MapRev())
	}
	log.Printf("weather review: 3 frames from one map, rejects=%d", rejects)
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
