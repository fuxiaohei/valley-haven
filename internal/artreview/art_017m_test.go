package artreview

import (
	"bytes"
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

// art017StableCapture uses the 0.1.6 two-read stability protocol: two reads
// 1.5 s apart must be byte-identical and differ from the recent accepted
// frames. The wait only verifies the settled compositor frame; it never alters
// the scene state. Every rejected read is logged and counted.
func art017StableCapture(t *testing.T, app *nsgotest.App, a *valleyApp, what string, prev []*image.RGBA, rejects *int) (*image.RGBA, string) {
	t.Helper()
	start := time.Now()
	for tries := 1; ; tries++ {
		time.Sleep(1500 * time.Millisecond)
		img1, mode1 := art017Capture(t, app, a)
		time.Sleep(1500 * time.Millisecond)
		img2, mode2 := art017Capture(t, app, a)
		if !bytes.Equal(img1.Pix, img2.Pix) {
			*rejects++
			log.Printf("art017 capture %s: try %d rejected (composite still in flux) mode=%s/%s", what, tries, mode1, mode2)
		} else {
			fresh := true
			for _, p := range prev {
				if art017WorldRegionEqual(img1, p) {
					fresh = false
					break
				}
			}
			if fresh {
				return img1, mode1
			}
			*rejects++
			log.Printf("art017 capture %s: try %d rejected (world readback stuck on an earlier frame; HUD-only change ignored)", what, tries)
		}
		if time.Since(start) > 60*time.Second {
			t.Fatalf("art017 capture %s never settled on a fresh frame after %d tries (%v)", what, tries, time.Since(start).Round(time.Second))
		}
	}
}

// art017WorldRegionDiff compares the world area outside the HUD bands and
// returns the changed-pixel percentage (channel delta > 2) and mean absolute
// channel difference. It is used by the seasons group to prove the world
// itself changed, not only the HUD season label.
func art017WorldRegionDiff(a, b *image.RGBA) (pct, meanAbs float64) {
	if a == nil || b == nil {
		return 0, 0
	}
	ba, bb := a.Bounds(), b.Bounds()
	if ba.Dx() != bb.Dx() || ba.Dy() != bb.Dy() || ba.Dx() == 0 || ba.Dy() == 0 {
		return 0, 0
	}
	w, h := ba.Dx(), ba.Dy()
	y0 := h * 60 / 900
	y1 := h * 820 / 900
	if y1 <= y0 {
		y0, y1 = 0, h
	}
	var changed, n int
	var sumAbs int64
	for y := y0; y < y1; y++ {
		for x := 0; x < w; x++ {
			i := a.PixOffset(ba.Min.X+x, ba.Min.Y+y)
			j := b.PixOffset(bb.Min.X+x, bb.Min.Y+y)
			dr := int(a.Pix[i]) - int(b.Pix[j])
			dg := int(a.Pix[i+1]) - int(b.Pix[j+1])
			db := int(a.Pix[i+2]) - int(b.Pix[j+2])
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			sumAbs += int64(dr + dg + db)
			if dr > 2 || dg > 2 || db > 2 {
				changed++
			}
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return 100 * float64(changed) / float64(n), float64(sumAbs) / float64(3*n)
}

// art017WorldRegionEqual compares the HUD-excluded world region exactly.
// The stable-readback freshness check must not accept a frame that only
// changed its HUD (for example a season label) while the world stayed stale.
func art017WorldRegionEqual(a, b *image.RGBA) bool {
	if a == nil || b == nil {
		return false
	}
	ba, bb := a.Bounds(), b.Bounds()
	if ba.Dx() != bb.Dx() || ba.Dy() != bb.Dy() || ba.Dx() == 0 || ba.Dy() == 0 {
		return false
	}
	w, h := ba.Dx(), ba.Dy()
	y0 := h * 60 / 900
	y1 := h * 820 / 900
	if y1 <= y0 {
		y0, y1 = 0, h
	}
	for y := y0; y < y1; y++ {
		i := a.PixOffset(ba.Min.X, ba.Min.Y+y)
		j := b.PixOffset(bb.Min.X, bb.Min.Y+y)
		if !bytes.Equal(a.Pix[i:i+w*4], b.Pix[j:j+w*4]) {
			return false
		}
	}
	return true
}

// TestArt017MotionRenders captures the four 0.1.7 motion evidence groups as
// independent processes selected by VALLEYHAVEN_ART017_MOTION_GROUP:
//
//	gate      - session A cottage only -> add road (house-first, same session);
//	            session B road only -> add cottage (road-first, same session)
//	zoom      - continuous zoom across the building LOD enter/exit band
//	seasons   - one farm switched continuously through six seasons with real
//	            crossfade completion and world-region change assertions
//	clearance - stepwise village placement showing no stale yard/path/shadow
//
// Each group writes numbered PNGs under VALLEYHAVEN_ART017_MOTION_DIR/<group>/
// and logs one ART017_MOTION line per frame plus a real reject-count summary
// that artevidence merges into logs/motion-shadow.log.
func TestArt017MotionRenders(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_MOTION_DIR"))
	group := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART017_MOTION_GROUP"))
	if dir == "" || group == "" {
		t.Skip("set VALLEYHAVEN_ART017_MOTION_DIR and VALLEYHAVEN_ART017_MOTION_GROUP")
	}
	outDir := filepath.Join(dir, group)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	artLockEnv(t, filepath.Join(outDir, "art017-motion.png"))

	var files []string
	motionRejects := 0
	var recents []*image.RGBA
	save := func(name string, app *nsgotest.App, a *valleyApp, note string) *image.RGBA {
		art017Settle(app, a)
		img, mode := art017StableCapture(t, app, a, name, recents, &motionRejects)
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
		log.Printf("ART017_MOTION group=%s frame=%d file=%s capture=%s cam=(%.2f,%.2f,%.2f,%.2f,%.2f) layers=%s degrade=%s elapsed=%.4fs rejects=%d note=%s",
			group, len(files), name, mode, a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch,
			a.Render().ShadowLayers(), degrade, a.Elapsed().Seconds(), motionRejects, note)
		return img
	}
	logPlaced := func(prefix string, a *valleyApp, placed []build.Structure) {
		for i := range placed {
			art017LogStructure(fmt.Sprintf("%s step=%d", prefix, i), a.Map(), &placed[i])
		}
	}
	logAll := func(prefix string, a *valleyApp) {
		for i := range a.Map().Structures {
			art017LogStructure(fmt.Sprintf("%s structure=%d", prefix, i), a.Map(), &a.Map().Structures[i])
		}
	}
	setGateCam := func(a *valleyApp) {
		a.Cam().TargetX, a.Cam().TargetZ = 0, 17.25
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 24, -0.62, 0.72
		a.Cam().Clamp()
	}

	switch group {
	case "gate":
		// Session A (same session): cottage only, then add a road. Because the
		// house was built first, the door must not rotate; the seam appears on
		// the new road cell only.
		appA, aA := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if aA.Map() == nil {
			t.Fatal("gate motion map missing")
		}
		artCheckTerrain(t, aA)
		setGateCam(aA)
		placedA := art017PlaceSpecs(t, appA, aA, []artStructureSpec{{kind: build.StructureCottage, cells: art017GateCells}})
		logPlaced("MOTION gate sessionA cottage", aA, placedA)
		save("gate-01-none.png", appA, aA, "sessionA: cottage only, no road")
		placedA = art017PlaceSpecs(t, appA, aA, []artStructureSpec{{kind: build.StructureRoad, cells: art017GateRoad}})
		logPlaced("MOTION gate sessionA add-road", aA, placedA)
		logAll("MOTION gate sessionA after-road", aA)
		save("gate-02-house-first.png", appA, aA, "sessionA same-session: add road after built house; door stays put, default east gate unchanged, road south does not touch gate")

		// Session B (same session): road only, then add the cottage. This is a
		// separate process session because a built cottage never rotates later;
		// the new cottage faces the existing road (door rotates).
		appB, aB := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if aB.Map() == nil {
			t.Fatal("gate motion road-first map missing")
		}
		artCheckTerrain(t, aB)
		setGateCam(aB)
		placedB := art017PlaceSpecs(t, appB, aB, []artStructureSpec{{kind: build.StructureRoad, cells: art017GateRoad}})
		logPlaced("MOTION gate sessionB road", aB, placedB)
		save("gate-03-road-only.png", appB, aB, "sessionB: road only before cottage")
		placedB = art017PlaceSpecs(t, appB, aB, []artStructureSpec{{kind: build.StructureCottage, cells: art017GateCells}})
		logPlaced("MOTION gate sessionB add-cottage", aB, placedB)
		logAll("MOTION gate sessionB after-cottage", aB)
		save("gate-04-road-first.png", appB, aB, "sessionB same-session: add cottage beside existing road; door rotates south toward road and gate seam activates")

	case "zoom":
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("zoom motion map missing")
		}
		artCheckTerrain(t, a)
		art017PlaceSpecs(t, app, a, []artStructureSpec{
			{kind: build.StructureCottage, cells: art017GateCells},
		})
		a.Cam().TargetX, a.Cam().TargetZ = 0, 17.25
		a.Cam().Yaw, a.Cam().Pitch = -0.62, 0.72
		// Continuous in/out across the building LOD band; the renderer logs
		// building lod updates so the frames can be matched to the switch.
		for i, dist := range []float32{72, 56, 44, 36, 30, 36, 44, 56} {
			a.Cam().Dist = dist
			a.Cam().Clamp()
			app.Advance(20 * time.Millisecond)
			save(fmt.Sprintf("zoom-%02d.png", i+1), app, a, fmt.Sprintf("dist=%.0f", dist))
		}

	case "seasons":
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("seasons motion map missing")
		}
		artCheckTerrain(t, a)
		art017PlaceSpecs(t, app, a, art017FixtureSpecs("village"))
		a.Cam().TargetX, a.Cam().TargetZ = 3.75, 18.0
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 28, -0.62, 0.74
		a.Cam().Clamp()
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
		}
		var prevWorld *image.RGBA
		for i, s := range seasons {
			if a.Params().Season != s.value {
				app.Post(func() { a.SwitchSeason(s.value) })
				app.Advance(16 * time.Millisecond)
				// Let the real 750 ms season crossfade complete; this logs a
				// real transition duration instead of cancelling it at 0 s.
				for k := 0; k < 12 && a.Transitioning(); k++ {
					app.Advance(100 * time.Millisecond)
				}
				if a.Transitioning() {
					t.Fatalf("season transition to %s did not finish", s.name)
				}
			}
			if a.Params().Season != s.value || a.Map() == nil || a.Map().Params.Season != s.value {
				t.Fatalf("season switch to %s failed: params=%d map=%v", s.name, a.Params().Season, a.Map() != nil)
			}
			img := save(fmt.Sprintf("season-%02d-%s.png", i+1, s.name), app, a, fmt.Sprintf("season=%d name=%s", s.value, s.name))
			if prevWorld != nil {
				pct, meanAbs := art017WorldRegionDiff(prevWorld, img)
				log.Printf("ART017_SEASON worldDiff prev=%s current=%s changedPct=%.2f%% meanAbs=%.3f", seasons[i-1].name, s.name, pct, meanAbs)
				if pct < 1.0 {
					t.Fatalf("season %s -> %s world region did not change enough: changedPct=%.2f%% meanAbs=%.3f", seasons[i-1].name, s.name, pct, meanAbs)
				}
			}
			prevWorld = img
		}

	case "clearance":
		app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
		if a.Map() == nil {
			t.Fatal("clearance motion map missing")
		}
		artCheckTerrain(t, a)
		a.Cam().TargetX, a.Cam().TargetZ = -5.5, 19.5
		a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = 30, -0.62, 0.72
		a.Cam().Clamp()
		save("clear-01-before.png", app, a, "empty natural village view")
		specs := art017FixtureSpecs("village")
		names := []string{"clear-02-cottage.png", "clear-03-road.png", "clear-04-village.png", "clear-05-final.png"}
		if len(specs) > 4 {
			// Place the first cottage (big yard), then farm, then a cottage,
			// then the remaining structures in the last frame; every frame is
			// an incremental placement with no regeneration.
			steps := [][]int{{0}, {1}, {2}, {3, 4}}
			for si, step := range steps {
				var batch []artStructureSpec
				for _, idx := range step {
					if idx < len(specs) {
						batch = append(batch, specs[idx])
					}
				}
				if len(batch) == 0 {
					continue
				}
				art017PlaceSpecs(t, app, a, batch)
				save(names[si], app, a, fmt.Sprintf("incremental step %d sites=%d", si+1, len(batch)))
			}
		} else {
			for i, sp := range specs {
				if i >= len(names) {
					break
				}
				art017PlaceSpecs(t, app, a, []artStructureSpec{sp})
				save(names[i], app, a, fmt.Sprintf("incremental step %d", i+1))
			}
		}

	default:
		t.Fatalf("unknown motion group %q", group)
	}

	log.Printf("art017 motion: %d rejected reads across %d frames", motionRejects, len(files))
}
