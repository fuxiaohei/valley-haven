package artreview

import (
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
	"valleyhaven/internal/mapgen"
)

// TestArt018MotionRenders captures the four 0.1.8 motion groups:
//
//	zoom      - single cottage and village continuous zoom across 95/72 px LOD
//	orbit     - backlit cottage orbit with distance crossing the LOD band
//	winter    - early/deep winter yard, village, backlit and adjacent yards
//	clearance - empty -> cottage -> farm -> village incremental placement
//
// Each group writes numbered PNGs under VALLEYHAVEN_ART018_MOTION_DIR/<group>/
// and logs one ART018_MOTION line per frame plus a real reject-count summary.
func TestArt018MotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_MOTION_DIR"))
	group := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_MOTION_GROUP"))
	if dir == "" || group == "" {
		t.Skip("set VALLEYHAVEN_ART018_MOTION_DIR and VALLEYHAVEN_ART018_MOTION_GROUP")
	}
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART018_NO_HUD")) == "1" {
		t.Setenv("VALLEYHAVEN_ART017_NO_HUD", "1")
	}
	outDir := filepath.Join(dir, group)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, filepath.Join(outDir, "art018-motion.png"))

	var files []string
	rejects := 0
	var prevWorld *image.RGBA
	saveFrame := func(name string, app *nsgotest.App, a *valleyApp, note string) *image.RGBA {
		art017Settle(app, a)
		img, mode := art017StableCapture(t, app, a, name, nil, &rejects)
		prevWorld = img
		art017WritePNG(t, filepath.Join(outDir, name), img)
		files = append(files, name)
		degrade := a.Render().DegradeReason()
		if degrade == "" {
			degrade = "none"
		}
		log.Printf("ART018_MOTION group=%s frame=%d file=%s capture=%s cam=(%.2f,%.2f,%.2f,%.2f,%.2f) near_yards=%d style=(%s) layers=%s degrade=%s elapsed=%.4fs rejects=%d note=%s",
			group, len(files), name, mode, a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch,
			a.Render().BuildingLODNearCount(), art018StyleLabel(a.Render().YardStyle()), a.Render().ShadowLayers(), degrade,
			a.Elapsed().Seconds(), rejects, note)
		return img
	}
	_ = prevWorld
	start := func(season int) (*nsgotest.App, *valleyApp) {
		if season != 0 {
			t.Setenv("VALLEYHAVEN_ART_SEASON", fmt.Sprint(season))
			t.Setenv("VALLEYHAVEN_SEASON", fmt.Sprint(season))
		}
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("art018 motion map missing")
		}
		artCheckTerrain(t, a)
		return app, a
	}
	setCam := func(a *valleyApp, tx, tz, d, yaw, pitch float32) {
		a.Cam().TargetX, a.Cam().TargetZ = tx, tz
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = d, yaw, pitch
		a.Cam().Clamp()
	}
	place := func(app *nsgotest.App, a *valleyApp, specs []artStructureSpec) {
		placed := art017PlaceSpecs(t, app, a, specs)
		for i := range placed {
			art017LogStructure(fmt.Sprintf("MOTION018 %s step=%d", group, i), a.Map(), &placed[i])
		}
	}
	logLOD := func(a *valleyApp) int { return a.Render().BuildingLODNearCount() }

	switch group {
	case "zoom":
		// Single cottage: 8 distances crossing the enter/exit band.
		app, a := start(0)
		place(app, a, []artStructureSpec{{kind: build.StructureCottage, cells: art017GateCells}})
		setCam(a, 0, 16.5, 72, -0.62, 0.72)
		for i, dist := range []float32{72, 58, 48, 42, 36, 30, 40, 54, 66} {
			a.Cam().Dist = dist
			a.Cam().Clamp()
			before := logLOD(a)
			t0 := time.Now()
			app.Advance(20 * time.Millisecond)
			ms := float64(time.Since(t0).Microseconds()) / 1000
			after := logLOD(a)
			log.Printf("LOD018 group=zoom frame=%d dist=%.0f near_before=%d near_after=%d lod_switch=%v advance_ms=%.3f", i+1, dist, before, after, before != after, ms)
			saveFrame(fmt.Sprintf("zoom-%02d.png", i+1), app, a, fmt.Sprintf("single cottage dist=%.0f", dist))
		}
		// Multi-hut village: 4 distances showing whole-yard switching.
		appV, aV := start(0)
		place(appV, aV, art017FixtureSpecs("village"))
		setCam(aV, -2.0, 19.0, 70, -0.62, 0.78)
		for i, dist := range []float32{70, 48, 34, 28} {
			aV.Cam().Dist = dist
			aV.Cam().Clamp()
			before := logLOD(aV)
			t0 := time.Now()
			appV.Advance(20 * time.Millisecond)
			ms := float64(time.Since(t0).Microseconds()) / 1000
			after := logLOD(aV)
			log.Printf("LOD018 group=zoom village frame=%d dist=%.0f near_before=%d near_after=%d lod_switch=%v advance_ms=%.3f", i+1, dist, before, after, before != after, ms)
			saveFrame(fmt.Sprintf("zoom-multi-%02d.png", i+1), appV, aV, fmt.Sprintf("village dist=%.0f", dist))
		}

	case "orbit":
		app, a := start(0)
		place(app, a, []artStructureSpec{{kind: build.StructureCottage, cells: art017GateCells}})
		// Orbit around the rear/shade side of the isolated cottage while
		// breathing across the 95/72 px LOD band.
		setCam(a, 0, 16.5, 18, 0.2, 0.58)
		yaws := []float32{0.2, 0.65, 1.1, 1.55, 1.1, 0.65, 0.2}
		dists := []float32{18, 22, 28, 36, 44, 52, 34}
		for i := range yaws {
			a.Cam().Yaw = yaws[i]
			a.Cam().Dist = dists[i]
			a.Cam().Clamp()
			before := logLOD(a)
			t0 := time.Now()
			app.Advance(20 * time.Millisecond)
			ms := float64(time.Since(t0).Microseconds()) / 1000
			after := logLOD(a)
			log.Printf("LOD018 group=orbit frame=%d dist=%.0f near_before=%d near_after=%d lod_switch=%v advance_ms=%.3f", i+1, dists[i], before, after, before != after, ms)
			saveFrame(fmt.Sprintf("orbit-%02d.png", i+1), app, a, fmt.Sprintf("backlit orbit yaw=%.2f dist=%.0f", yaws[i], dists[i]))
		}

	case "winter":
		app, a := start(0)
		place(app, a, art017FixtureSpecs("village"))
		setCam(a, -5.5, 19.5, 30, -0.62, 0.72)
		switchTo := func(season int, name string) {
			app.Post(func() { a.SwitchSeason(season) })
			app.Advance(16 * time.Millisecond)
			t0 := time.Now()
			for k := 0; k < 15 && a.Transitioning(); k++ {
				app.Advance(100 * time.Millisecond)
			}
			if a.Transitioning() {
				t.Fatalf("season transition to %s did not finish", name)
			}
			log.Printf("MOTION018 winter transition season=%s took_ms=%.1f map_season=%d", name, float64(time.Since(t0).Milliseconds()), a.Map().Params.Season)
		}
		switchTo(mapgen.SeasonEarlyWinter, "early-winter")
		early := saveFrame("winter-01-early-yard.png", app, a, "early winter yard")
		switchTo(mapgen.SeasonDeepWinter, "deep-winter")
		deep := saveFrame("winter-02-deep-yard.png", app, a, "deep winter yard")
		if pct, mean := art017WorldRegionDiff(early, deep); pct < 1 {
			t.Fatalf("early->deep winter world change too small: pct=%.2f%% mean=%.3f", pct, mean)
		} else {
			log.Printf("ART018_SEASON worldDiff early->deep pct=%.2f%% meanAbs=%.3f", pct, mean)
		}
		setCam(a, -2.0, 19.0, 56, -0.62, 0.78)
		saveFrame("winter-03-deep-village.png", app, a, "deep winter village")
		setCam(a, -0.4, 16.7, 14, 0.75, 0.58)
		saveFrame("winter-04-deep-backlit.png", app, a, "deep winter backlit single cottage")
		// Adjacent yards in deep winter: separate app because fixture changes.
		appA, aA := start(mapgen.SeasonDeepWinter)
		place(appA, aA, art018FixtureSpecs("adjacent"))
		setCam(aA, -9.0, 13.5, 26, -0.62, 0.72)
		saveFrame("winter-05-deep-adjacent.png", appA, aA, "deep winter adjacent yards")
		appS, aS := start(mapgen.SeasonDeepWinter)
		place(appS, aS, art018FixtureSpecs("slope"))
		setCam(aS, -4.5, 34.5, 24, -0.62, 0.72)
		saveFrame("winter-06-deep-slope.png", appS, aS, "deep winter slope yard")

	case "clearance":
		app, a := start(0)
		setCam(a, -5.5, 19.5, 30, -0.62, 0.72)
		saveFrame("clear-01-before.png", app, a, "empty natural village view")
		specs := art017FixtureSpecs("village")
		steps := [][]int{{0}, {1}, {2}, {3, 4}}
		names := []string{"clear-02-cottage.png", "clear-03-farm.png", "clear-04-village.png", "clear-05-final.png"}
		for si, step := range steps {
			var batch []artStructureSpec
			for _, idx := range step {
				if idx < len(specs) {
					batch = append(batch, specs[idx])
				}
			}
			if len(batch) > 0 {
				place(app, a, batch)
			}
			saveFrame(names[si], app, a, fmt.Sprintf("incremental step %d sites=%d", si+1, len(batch)))
		}
	default:
		t.Fatalf("unknown motion group %q", group)
	}
	log.Printf("art018 motion: %d rejected reads across %d frames", rejects, len(files))
}
