package app

import (
	"errors"
	"fmt"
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

// 0.1.9 fixed review fixtures. Shared scenes stay compatible with the 0.1.8
// baseline (test-only patch); candidate-only camera/post experiments live in
// art_019_probe_test.go. No fixture reads or writes player saves and every
// preset/season/camera is explicit.

const (
	art019PresetSeed = 512
	art019Time1005   = "10:05"
)

var art019PresetKeys = []string{"default", "open", "high", "forest", "lake"}

type art019Scene struct {
	name       string
	season     int    // 0 = spring baseline
	time       string // "" = 10:05
	timeSuffix string // optional -HHMM filename suffix metadata
	preset     string // "" = seed 427 art terrain
	fixture    string // "" = empty world, "village" = fixed 0.1.4 village
	targetX    float32
	targetZ    float32
	dist       float32
	yaw        float32
	pitch      float32
}

var art019Scenes = func() map[string]art019Scene {
	scenes := make(map[string]art019Scene)
	add := func(key string, s art019Scene) {
		scenes[key] = s
	}
	seasonNames := []string{"spring", "summer", "early-autumn", "late-autumn", "early-winter", "deep-winter"}
	seasons := []int{art017SeasonSpring, art017SeasonSummer, art017SeasonEarlyAutumn, art017SeasonLateAutumn, art017SeasonEarlyWinter, art017SeasonDeepWinter}
	for i, name := range seasonNames {
		add("season-village-"+name, art019Scene{
			name: "art-season-village-" + name, season: seasons[i], fixture: "village",
			targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78,
		})
		add("season-yard-"+name, art019Scene{
			name: "art-season-yard-" + name, season: seasons[i], fixture: "village",
			targetX: -5.5, targetZ: 19.5, dist: 30, yaw: -0.62, pitch: 0.72,
		})
	}
	for _, preset := range art019PresetKeys {
		add("preset-"+preset, art019Scene{
			name: "art-preset-" + preset, preset: preset,
			targetX: -30, targetZ: 24, dist: 84, yaw: -0.62, pitch: 0.92,
		})
	}
	// Water and highland checks use fixed cameras on the lake and high
	// presets; the same camera is shared by all three seasons.
	lakeCam := [5]float32{-18, 6, 58, -0.62, 0.90}
	highCam := [5]float32{-14, 40, 64, -0.62, 0.78}
	for i, name := range seasonNames {
		if i != 1 && i != 4 && i != 5 {
			continue
		}
		add("lake-"+name, art019Scene{
			name: "art-lake-" + name, season: seasons[i], preset: "lake",
			targetX: lakeCam[0], targetZ: lakeCam[1], dist: lakeCam[2], yaw: lakeCam[3], pitch: lakeCam[4],
		})
		add("high-"+name, art019Scene{
			name: "art-high-" + name, season: seasons[i], preset: "high",
			targetX: highCam[0], targetZ: highCam[1], dist: highCam[2], yaw: highCam[3], pitch: highCam[4],
		})
	}
	// Five-time matrix: spring and deep winter at forest and village.
	times := []struct{ label, hhmm string }{
		{"0620", "06:20"}, {"1005", "10:05"}, {"1200", "12:00"}, {"1730", "17:30"}, {"2200", "22:00"},
	}
	for _, season := range []struct {
		key string
		val int
	}{{"spring", art017SeasonSpring}, {"deep-winter", art017SeasonDeepWinter}} {
		if season.val == art017SeasonSpring {
			// Spring times reuse the public art-forest/art-village matrix
			// (TestArtRenders) in the recipe; only deep winter is new here.
			continue
		}
		for _, tm := range times {
			add("time-deep-winter-forest-"+tm.label, art019Scene{
				name: "art-deep-winter-forest-" + tm.label, season: season.val, time: tm.hhmm, timeSuffix: tm.label,
				targetX: -48, targetZ: 22, dist: 44, yaw: -0.62, pitch: 0.86,
			})
			add("time-deep-winter-village-"+tm.label, art019Scene{
				name: "art-deep-winter-village-" + tm.label, season: season.val, time: tm.hhmm, timeSuffix: tm.label, fixture: "village",
				targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78,
			})
		}
	}
	return scenes
}()

func art019LockEnv(t *testing.T, shotPath string, scene art019Scene) {
	t.Helper()
	timeHHMM := scene.time
	if timeHHMM == "" {
		timeHHMM = art019Time1005
	}
	if _, err := environment.ParseTimeOfDay(timeHHMM); err != nil {
		t.Fatalf("art019 time %q: %v", timeHHMM, err)
	}
	for _, k := range artEnvCleared {
		t.Setenv(k, "")
	}
	t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(artSeed))
	t.Setenv("VALLEYHAVEN_SEASON", fmt.Sprint(artSeason))
	t.Setenv("VALLEYHAVEN_TIME", timeHHMM)
	t.Setenv("VALLEYHAVEN_TIME_PLAY", "0")
	t.Setenv("VALLEYHAVEN_SHOT", shotPath)
	season := scene.season
	if season == 0 {
		season = artSeason
	}
	t.Setenv("VALLEYHAVEN_ART_SEASON", fmt.Sprint(season))
	t.Setenv("VALLEYHAVEN_SEASON", fmt.Sprint(season))
	if scene.preset != "" {
		t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(art019PresetSeed))
	}
}

func art019PresetIndex(key string) int {
	for i, p := range terrainPresets {
		if strings.TrimPrefix(p.id, "new-game-preset-") == key {
			return i
		}
	}
	return -1
}

// TestArt019Scenes renders the shared 0.1.9 baseline/after scenes:
// six seasons for village and yard, five presets, water/highland and the
// deep-winter five-time matrix.
func TestArt019Scenes(t *testing.T) {
	key := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019"))
	if key == "" {
		t.Skip("set VALLEYHAVEN_ART019 and VALLEYHAVEN_SHOT to render a 0.1.9 fixture frame")
	}
	scene, ok := art019Scenes[key]
	if !ok {
		t.Fatalf("unknown VALLEYHAVEN_ART019=%q", key)
	}
	shotPath := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		t.Fatal("VALLEYHAVEN_SHOT is required for TestArt019Scenes")
	}
	if filepath.Base(shotPath) != scene.name+".png" {
		t.Fatalf("art019 shot output must be %s.png, got %s", scene.name, filepath.Base(shotPath))
	}
	art019LockEnv(t, shotPath, scene)

	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("art019 scene has no generated map")
	}
	if a.timePlayingDefault {
		t.Fatal("art019 scenes must start paused")
	}
	if scene.preset != "" {
		idx := art019PresetIndex(scene.preset)
		if idx < 0 {
			t.Fatalf("unknown preset %q", scene.preset)
		}
		var want mapgen.Params
		var genErr error
		app.Post(func() {
			want = a.newGameParams(art019PresetSeed, terrainPresets[idx].levels)
			want.Season = scene.season
			if want.Season == 0 {
				want.Season = art017SeasonSpring
			}
			m := mapgen.Generate(want)
			if m == nil {
				genErr = errors.New("preset map generation failed")
				return
			}
			a.params = want
			a.mapData = m
			a.mapDuration = m.Stats.Duration
			a.mapRev++
			if a.mapTick != nil {
				a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
			}
		})
		app.Advance(240 * time.Millisecond)
		if genErr != nil {
			t.Fatal(genErr)
		}
	} else {
		artCheckTerrain(t, a)
	}

	var placed []build.Structure
	if scene.fixture == "village" {
		placed = artPlaceVillage(t, app, a)
		for i := range placed {
			art017LogStructure(fmt.Sprintf("SHOT %s step=%d", scene.name, i), a.mapData, &placed[i])
		}
	}
	a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
	a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	a.cam.Clamp()
	art017Settle(app, a)
	img, captureMode := art017Capture(t, app, a)
	art017WritePNG(t, shotPath, img)
	terrain := a.mapData.Params
	sunAz, sunEl := artSunAzEl(a.timeOfDay)
	layers := a.render.ShadowLayers()
	degrade := a.render.DegradeReason()
	if degrade == "" {
		degrade = "none"
	}
	var names []string
	for _, st := range placed {
		names = append(names, fmt.Sprintf("%s:cells=%d:pos=(%.2f,%.2f)", st.Kind, len(st.Cells), st.Pos.X, st.Pos.Z))
	}
	log.Printf("art019 shot: name=%s key=%s preset=%s fixture=%s capture=%s seed=%d season=%d time=%.4f playing=%v sun=(az=%.1f,el=%.1f) layers=%s degrade=%s terrain=(size=%.3f height=%.3f water=%.3f relief=%.3f forest=%.3f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f) elapsed=%.4fs window=%dx%d pixels=%dx%d sites=[%s] shot=%s",
		scene.name, key, scene.preset, scene.fixture, captureMode, terrain.Seed, terrain.Season, a.timeOfDay, a.timePlayingDefault, sunAz, sunEl, layers, degrade,
		terrain.ValleySize, terrain.MountainHeight, terrain.WaterLevel, terrain.ValleyRelief, terrain.ForestDensity,
		a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, a.elapsed.Seconds(), artWindowW, artWindowH, img.Bounds().Dx(), img.Bounds().Dy(),
		strings.Join(names, ";"), shotPath)
}
