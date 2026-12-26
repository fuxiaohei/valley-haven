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

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/render/camera"
)

// TestArt019MotionRenders captures the 0.1.9 dynamic evidence groups. Each
// group runs in its own process and writes numbered frames plus one
// ART019_MOTION log line per frame and a real rejected-read count:
//
//	day     - continuous full day from 06:20 to 22:00 on the fixed village
//	seasons - sandbox spring->summer->early autumn->late autumn->early winter
//	          ->deep winter->spring with the real 750ms crossfade each time
//	resize  - running window resize sequence (post/transition targets rebuilt)
//
// Frames use the same two-read stability protocol as 0.1.6/0.1.7/0.1.8; every
// rejected read is logged with its reason.
func TestArt019MotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_MOTION_DIR"))
	group := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_MOTION_GROUP"))
	if dir == "" || group == "" {
		t.Skip("set VALLEYHAVEN_ART019_MOTION_DIR and VALLEYHAVEN_ART019_MOTION_GROUP")
	}
	outDir := filepath.Join(dir, group)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, filepath.Join(outDir, "art019-motion.png"))

	var files []string
	rejects := 0
	var recents []*image.RGBA
	save := func(name string, app *nsgotest.App, a *valleyApp, note string) *image.RGBA {
		art017Settle(app, a)
		img, mode := art017StableCapture(t, app, a, name, recents, &rejects)
		recents = append(recents, img)
		if len(recents) > 2 {
			recents = recents[len(recents)-2:]
		}
		art017WritePNG(t, filepath.Join(outDir, name), img)
		files = append(files, name)
		degrade := a.Render().DegradeReason()
		if degrade == "" {
			degrade = "none"
		}
		sunAz, sunEl := artSunAzEl(a.TimeOfDay())
		log.Printf("ART019_MOTION group=%s frame=%d file=%s capture=%s time=%.4f sun=(az=%.1f,el=%.1f) cam=(%.2f,%.2f,%.2f,%.2f,%.2f) post=%v degrade=%s elapsed=%.4fs rejects=%d note=%s",
			group, len(files), name, mode, a.TimeOfDay(), sunAz, sunEl,
			a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch,
			a.Render().PostGradeEnabled(), degrade, a.Elapsed().Seconds(), rejects, note)
		return img
	}
	setVillageCam := func(a *valleyApp) {
		a.Cam().TargetX, a.Cam().TargetZ = -2, 19
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 56, -0.62, 0.78
		a.Cam().Clamp()
	}
	logResources := func(tag string, a *valleyApp) render.RenderResourceStats {
		s := a.Render().ResourceStats()
		log.Printf("RESOURCE019 group=%s tag=%s post_created=%d post_closed=%d transition_created=%d transition_closed=%d previous_closed=%d degrade=%s",
			group, tag, s.PostTargetCreated, s.PostTargetClosed, s.TransitionTargetCreated, s.TransitionTargetClosed, s.PreviousMapClosed, degradeText(a.Render().DegradeReason()))
		return s
	}

	switch group {
	case "day":
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("day motion map missing")
		}
		artCheckTerrain(t, a)
		artPlaceVillage(t, app, a)
		setVillageCam(a)
		// 13 equal steps across the daylight arc 06:20..22:00, anchored on the
		// five fixed review times (0620/1005/1200/1730/2200).
		type tm struct{ label, hhmm string }
		times := []tm{
			{"0620", "06:20"}, {"0700", "07:00"}, {"0800", "08:00"}, {"0900", "09:00"}, {"1005", "10:05"},
			{"1100", "11:00"}, {"1200", "12:00"}, {"1400", "14:00"}, {"1600", "16:00"}, {"1730", "17:30"},
			{"1900", "19:00"}, {"2030", "20:30"}, {"2200", "22:00"},
		}
		for i, item := range times {
			tod, err := environment.ParseTimeOfDay(item.hhmm)
			if err != nil {
				t.Fatal(err)
			}
			a.SetTimeOfDay(tod)
			app.Post(func() {
				a.BumpTimeTick()
			})
			save(fmt.Sprintf("day-%02d-%s.png", i+1, item.label), app, a, "full-day frame "+item.hhmm)
		}

	case "seasons":
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("seasons motion map missing")
		}
		artCheckTerrain(t, a)
		artPlaceVillage(t, app, a)
		setVillageCam(a)
		seasons := []struct {
			value int
			name  string
		}{
			{mapgen.SeasonSpring, "spring"},
			{mapgen.SeasonSummer, "summer"},
			{mapgen.SeasonEarly, "early-autumn"},
			{mapgen.SeasonLate, "late-autumn"},
			{mapgen.SeasonEarlyWinter, "early-winter"},
			{mapgen.SeasonDeepWinter, "deep-winter"},
			{mapgen.SeasonSpring, "spring-return"},
		}
		logResources("season-start", a)
		var prev *image.RGBA
		for i, s := range seasons {
			start := time.Now()
			if i > 0 {
				app.Post(func() { a.SwitchSeason(s.value) })
				app.Advance(16 * time.Millisecond)
				for k := 0; k < 20 && a.Transitioning(); k++ {
					app.Advance(100 * time.Millisecond)
				}
				if a.Transitioning() {
					t.Fatalf("season transition to %s did not finish", s.name)
				}
				if a.Params().Season != s.value || a.Map() == nil || a.Map().Params.Season != s.value {
					t.Fatalf("season switch to %s failed: params=%d", s.name, a.Params().Season)
				}
			}
			dur := time.Since(start)
			img := save(fmt.Sprintf("season-%02d-%s.png", i+1, s.name), app, a, fmt.Sprintf("season=%d transition=%.0fms", s.value, float64(dur.Microseconds())/1000))
			if prev != nil {
				pct, meanAbs := art017WorldRegionDiff(prev, img)
				log.Printf("ART019_SEASON prev=%s current=%s transition_ms=%.1f changedPct=%.2f%% meanAbs=%.3f",
					seasons[i-1].name, s.name, float64(dur.Microseconds())/1000, pct, meanAbs)
				if pct < 1.0 {
					t.Fatalf("season %s -> %s world did not change enough: %.2f%%", seasons[i-1].name, s.name, pct)
				}
			}
			prev = img
		}
		st := logResources("season-end", a)
		if st.TransitionTargetCreated < 1 || st.PreviousMapClosed < int64(len(seasons)-1) {
			t.Fatalf("season transition resource release incomplete: %+v", st)
		}

	case "resize":
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("resize motion map missing")
		}
		artCheckTerrain(t, a)
		artPlaceVillage(t, app, a)
		setVillageCam(a)
		// Create transition targets and close a previous map before the size
		// sequence so resize proves both offscreen target sets get released.
		switchSeasonWait := func(to int) {
			app.Post(func() { a.SwitchSeason(to) })
			app.Advance(16 * time.Millisecond)
			for k := 0; k < 30 && a.Transitioning(); k++ {
				app.Advance(50 * time.Millisecond)
			}
			if a.Transitioning() {
				t.Fatalf("resize fixture season switch to %d did not finish", to)
			}
		}
		switchSeasonWait(mapgen.SeasonSummer)
		switchSeasonWait(mapgen.SeasonSpring)
		beforeSizes := logResources("resize-start", a)
		if beforeSizes.TransitionTargetCreated < 1 || beforeSizes.PostTargetCreated < 1 {
			t.Fatalf("resize fixture targets not created: %+v", beforeSizes)
		}
		transitionClosedAtStart := beforeSizes.TransitionTargetClosed
		sizes := []struct {
			name string
			w, h int
		}{
			{"1440x900", 1440, 900},
			{"1280x720", 1280, 720},
			{"1000x700", 1000, 700},
			{"1280x720-return", 1280, 720},
			{"1440x900-return", 1440, 900},
		}
		for i, s := range sizes {
			beforeResize := a.Render().ResourceStats()
			if i > 0 {
				app.Resize(core.Points(s.w), core.Points(s.h))
				app.Advance(120 * time.Millisecond)
			}
			save(fmt.Sprintf("resize-%02d-%dx%d.png", i+1, s.w, s.h), app, a, fmt.Sprintf("window %dx%d", s.w, s.h))
			afterResize := logResources(fmt.Sprintf("resize-%dx%d", s.w, s.h), a)
			if i > 0 {
				if afterResize.PostTargetClosed <= beforeResize.PostTargetClosed || afterResize.PostTargetCreated <= beforeResize.PostTargetCreated {
					t.Fatalf("resize %dx%d did not close/recreate post target: before=%+v after=%+v", s.w, s.h, beforeResize, afterResize)
				}
			}
		}
		afterSizes := a.Render().ResourceStats()
		if afterSizes.TransitionTargetClosed <= transitionClosedAtStart {
			t.Fatalf("resize did not close old transition targets: start=%+v end=%+v", beforeSizes, afterSizes)
		}
		// Re-create transition targets after resize to prove the rebuilt renderer
		// stays healthy, then release the old map again.
		switchSeasonWait(mapgen.SeasonSummer)
		switchSeasonWait(mapgen.SeasonSpring)
		finalRes := logResources("resize-end", a)
		if finalRes.TransitionTargetCreated <= afterSizes.TransitionTargetCreated || finalRes.PreviousMapClosed <= afterSizes.PreviousMapClosed {
			t.Fatalf("post-resize transition/release did not continue: %+v -> %+v", afterSizes, finalRes)
		}

	case "practice":
		// Formal game route through real UI input (fixed seed 427):
		// title New Game -> operating camera -> real pan to each site ->
		// road/cottage/farm -> pan/zoom -> F reset -> pause -> title/continue
		// -> 1280x720 and narrow formal windows with the build menu open.
		artLockEnv(t, filepath.Join(outDir, "art019-practice-motion.png"))
		app, a := startValleyWithArgs(t, nil, nsgotest.Size(artWindowW, artWindowH))
		if !app.Exists("id:title-screen") {
			t.Fatal("practice: title screen missing")
		}
		art017Settle(app, a)
		save("practice-01-title.png", app, a, "title before New Game")
		practiceTypeSeed(t, app, "427")
		save("practice-02-setup.png", app, a, "new game setup, seed 427")
		app.Press("id:new-game-start")
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			if !app.Exists("id:loading-screen") && !app.Exists("id:title-screen") && a.IsGameMode() {
				break
			}
			app.Advance(16 * time.Millisecond)
			time.Sleep(2 * time.Millisecond)
		}
		if !a.IsGameMode() || app.Exists("id:title-screen") {
			t.Fatalf("practice new game failed: mode=%v title_exists=%v", a.ModeString(), app.Exists("id:title-screen"))
		}
		if a.Params().Seed != 427 {
			t.Fatalf("practice new game seed = %d, want 427", a.Params().Seed)
		}
		tx, tz := camera.GameCameraTarget(a.Map())
		log.Printf("PRACTICE019 new_game cam=(%.2f,%.2f,%.2f,%.2f,%.2f) target=(%.2f,%.2f) seed=%d mode=%s",
			a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch, tx, tz, a.Params().Seed, a.ModeString())
		save("practice-03-new-game.png", app, a, "formal new game, operating camera")
		bSite, fSite, ok := findValidSites(a, false)
		if !ok {
			t.Fatal("practice: no buildable sites")
		}
		used := map[build.GridCell]bool{}
		for _, c := range bSite.Cells {
			used[c] = true
		}
		for _, c := range fSite.Cells {
			used[c] = true
		}
		roadCell := build.GridCell{}
		foundRoad := false
		base := bSite.Cells[0]
		for r := 1; r <= 8 && !foundRoad; r++ {
			for dz := -r; dz <= r && !foundRoad; dz++ {
				for dx := -r; dx <= r && !foundRoad; dx++ {
					c := build.GridCell{X: base.X + dx, Z: base.Z + dz}
					if used[c] {
						continue
					}
					site, ok := build.NewStructureSite(build.StructureRoad, []build.GridCell{c})
					if ok && a.Map().CanPlaceStructure(site) {
						roadCell, foundRoad = c, true
					}
				}
			}
		}
		if !foundRoad {
			t.Fatal("practice: no free road cell")
		}
		if !practicePanToCell(t, app, a, roadCell) {
			t.Fatal("practice: real pan could not bring road cell into view")
		}
		save("practice-04-pan-road.png", app, a, "real mouse pan to road site")
		camBefore := art019CamState(a)
		if !practicePaintCells(t, app, a, "place-road", []build.GridCell{roadCell}, build.StructureRoad) {
			t.Fatal("practice: road paint failed")
		}
		camAfter := art019CamState(a)
		if camAfter != camBefore {
			t.Fatalf("practice: road placement moved camera %v -> %v", camBefore, camAfter)
		}
		save("practice-05-road.png", app, a, "road placed through toolbar + mouse; camera unchanged")
		bSite, fSite, ok = findValidSites(a, false)
		if !ok {
			t.Fatal("practice: no buildable sites after road")
		}
		if !practicePanToCell(t, app, a, bSite.Cells[0]) {
			t.Fatal("practice: real pan could not bring cottage site into view")
		}
		save("practice-06-pan-cottage.png", app, a, "real mouse pan to cottage site")
		camBefore = art019CamState(a)
		if !practicePaintCells(t, app, a, "place-building", bSite.Cells, build.StructureCottage) {
			t.Fatal("practice: cottage paint failed")
		}
		if art019CamState(a) != camBefore {
			t.Fatalf("practice: cottage placement moved camera")
		}
		save("practice-07-cottage.png", app, a, "cottage placed; camera unchanged")
		if !practicePanToCell(t, app, a, fSite.Cells[0]) {
			t.Fatal("practice: real pan could not bring farm site into view")
		}
		save("practice-08-pan-farm.png", app, a, "real mouse pan to farm site")
		camBefore = art019CamState(a)
		if !practicePaintCells(t, app, a, "place-farm", fSite.Cells, build.StructureFarm) {
			t.Fatal("practice: farm paint failed")
		}
		if art019CamState(a) != camBefore {
			t.Fatalf("practice: farm placement moved camera")
		}
		save("practice-09-farm.png", app, a, "farm placed; camera unchanged")
		practicePanZoomInput(app)
		save("practice-10-pan-zoom.png", app, a, "real mouse drag pan + wheel zoom before reset")
		keyStep(app, "f")
		app.Advance(32 * time.Millisecond)
		tx2, tz2 := camera.GameCameraTarget(a.Map())
		if a.Cam().TargetX != tx2 || a.Cam().TargetZ != tz2 || a.Cam().Dist != camera.GameCameraDistance {
			t.Fatalf("practice reset camera = (%.2f,%.2f,%.0f), want operating (%.2f,%.2f,%.0f)",
				a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, tx2, tz2, camera.GameCameraDistance)
		}
		save("practice-11-reset.png", app, a, "F reset to operating camera")
		app.Press("id:toggle-time-play")
		app.Advance(32 * time.Millisecond)
		save("practice-12-paused.png", app, a, "paused via HUD time button")
		app.Press("id:toggle-time-play")
		app.Advance(32 * time.Millisecond)
		app.Post(func() { a.ReturnToTitle() })
		app.Advance(32 * time.Millisecond)
		save("practice-13-title-return.png", app, a, "returned to title (autosaved)")
		app.Press("id:title-continue")
		app.Advance(64 * time.Millisecond)
		if app.Exists("id:title-screen") || !a.IsGameMode() {
			t.Fatalf("practice continue failed: title_exists=%v mode=%v", app.Exists("id:title-screen"), a.ModeString())
		}
		if len(structuresOf(a.Map(), build.StructureCottage)) != 1 ||
			len(structuresOf(a.Map(), build.StructureFarm)) != 1 ||
			len(structuresOf(a.Map(), build.StructureRoad)) < 1 {
			t.Fatal("practice continue did not restore structures")
		}
		save("practice-14-continued.png", app, a, "continued save with restored structures/camera")
		// Formal mode at the required 1280x720 and narrow window sizes.
		app.Resize(1280, 720)
		app.Advance(120 * time.Millisecond)
		app.Press("id:open-build-menu")
		app.Advance(32 * time.Millisecond)
		save("practice-15-formal-1280x720-menu.png", app, a, "formal mode 1280x720 with build menu open")
		app.Resize(1000, 700)
		app.Advance(120 * time.Millisecond)
		save("practice-16-formal-1000x700-menu.png", app, a, "formal mode narrow 1000x700 with build menu open")

	default:
		t.Fatalf("unknown motion group %q", group)
	}
	log.Printf("art019 motion: %d rejected reads across %d frames", rejects, len(files))
}

func degradeText(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
