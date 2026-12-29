package artreview

import (
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestValleyRenders(t *testing.T) {
	app, a := startValley(t, testSize(t))
	if len(testIconPNG) == 0 {
		t.Fatal("test application icon did not load")
	}
	app.Find("id:valley-gpu")
	if os.Getenv("VALLEYHAVEN_TITLE") != "" {
		app.Find("id:title-screen")
		if os.Getenv("VALLEYHAVEN_PREVIEW") != "" {
			app.Press("id:title-preview")
			app.Advance(160 * time.Millisecond)
			app.Find("id:preview-screen")
			if cat := os.Getenv("VALLEYHAVEN_PREVIEW_CAT"); cat != "" {
				app.Press("id:preview-cat-" + cat)
				app.Advance(180 * time.Millisecond)
				app.Find("id:preview-screen")
			}
			// Direct selection for reproducible 0.3.1 acceptance shots. The
			// bridge setters touch reactive signals, so they are posted to the
			// app goroutine and flushed by the short advances below; unknown
			// values fall back and are reported as failures. The older *_STEPS
			// variables still walk the visible Next buttons.
			var selectionErr string
			if group := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PREVIEW_GROUP")); group != "" {
				app.Press("id:preview-group-" + group)
				app.Advance(16 * time.Millisecond)
			}
			if asset := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PREVIEW_ASSET")); asset != "" {
				app.Post(func() {
					if !a.PreviewSelectAsset(asset) {
						selectionErr = "VALLEYHAVEN_PREVIEW_ASSET: asset " + asset + " is not selectable in category " + a.PreviewCategory()
					}
				})
				app.Advance(16 * time.Millisecond)
			}
			if action := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PREVIEW_ACTION")); action != "" {
				app.Post(func() {
					a.PreviewSelectAction(action)
					if got := a.PreviewAction(); got != action {
						selectionErr = "VALLEYHAVEN_PREVIEW_ACTION: action " + got + ", want " + action
					}
				})
				app.Advance(16 * time.Millisecond)
			}
			// Optional asset/action stepping for the 0.3.1 residents,
			// livestock and items preview categories.
			if v := os.Getenv("VALLEYHAVEN_PREVIEW_ASSET_STEPS"); v != "" {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 0 {
					t.Fatalf("VALLEYHAVEN_PREVIEW_ASSET_STEPS: %q", v)
				}
				for i := 0; i < n; i++ {
					app.Press("id:preview-asset-next")
					app.Advance(16 * time.Millisecond)
				}
			}
			if v := os.Getenv("VALLEYHAVEN_PREVIEW_ACTION_STEPS"); v != "" {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 0 {
					t.Fatalf("VALLEYHAVEN_PREVIEW_ACTION_STEPS: %q", v)
				}
				for i := 0; i < n; i++ {
					app.Press("id:preview-state-next")
					app.Advance(16 * time.Millisecond)
				}
			}
			if state := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PREVIEW_STATE")); state != "" {
				app.Post(func() {
					a.PreviewSelectState(state)
					if got := a.PreviewState(); got != state {
						selectionErr = "VALLEYHAVEN_PREVIEW_STATE: state " + got + ", want " + state
					}
				})
				app.Advance(16 * time.Millisecond)
			}
			if v := os.Getenv("VALLEYHAVEN_PREVIEW_STATE_STEPS"); v != "" {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 0 {
					t.Fatalf("VALLEYHAVEN_PREVIEW_STATE_STEPS: %q", v)
				}
				for i := 0; i < n; i++ {
					app.Press("id:preview-state-next")
					app.Advance(16 * time.Millisecond)
				}
			}
			if mount := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PREVIEW_MOUNT")); mount != "" {
				app.Post(func() {
					a.PreviewSelectMount(mount)
					if got := a.PreviewMount(); got != mount {
						selectionErr = "VALLEYHAVEN_PREVIEW_MOUNT: mount " + got + ", want " + mount
					}
				})
				app.Advance(16 * time.Millisecond)
			}
			if motion := strings.TrimSpace(os.Getenv("VALLEYHAVEN_PREVIEW_MOTION")); motion != "" {
				app.Post(func() {
					a.PreviewSelectMotion(motion)
					if got := a.PreviewMotion(); got != motion {
						selectionErr = "VALLEYHAVEN_PREVIEW_MOTION: motion " + got + ", want " + motion
					}
				})
				app.Advance(16 * time.Millisecond)
			}
			if selectionErr != "" {
				t.Fatal(selectionErr)
			}
			// Optional sample-preview state controls for reproducible captures.
			if clip := os.Getenv("VALLEYHAVEN_PREVIEW_CLIP"); clip != "" {
				app.Press("id:preview-state-" + clip)
				app.Advance(32 * time.Millisecond)
			}
			if bm := os.Getenv("VALLEYHAVEN_PREVIEW_BUILDING"); bm != "" {
				app.Press("id:preview-state-" + bm)
				app.Advance(32 * time.Millisecond)
			}
			if os.Getenv("VALLEYHAVEN_PREVIEW_CLOSEUP") == "1" {
				app.Press("id:preview-focus-resident")
				app.Advance(100 * time.Millisecond)
			}
			if v := os.Getenv("VALLEYHAVEN_PREVIEW_ADVANCE_MS"); v != "" {
				ms, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || ms < 0 {
					t.Fatalf("VALLEYHAVEN_PREVIEW_ADVANCE_MS: %q", v)
				}
				// Keep preview time below the frame hitch clamp when seeking.
				for ms > 0 {
					step := min(ms, 32)
					app.Advance(time.Duration(step) * time.Millisecond)
					ms -= step
				}
			}
			// Freeze at the selected time (after ADVANCE_MS) so transitions
			// and root motion can be captured in a repeatable pose.
			if os.Getenv("VALLEYHAVEN_PREVIEW_PAUSE") == "1" {
				var paused bool
				app.Post(func() {
					a.PreviewSetPaused(true)
					paused = a.PreviewPaused()
				})
				app.Advance(32 * time.Millisecond)
				if !paused {
					t.Fatal("VALLEYHAVEN_PREVIEW_PAUSE: preview did not pause")
				}
			}
		}
		if os.Getenv("VALLEYHAVEN_NEW_GAME") != "" {
			app.Press("id:title-new-game")
			app.Advance(120 * time.Millisecond)
			app.Find("id:new-game-card")
			if os.Getenv("VALLEYHAVEN_LOADING") != "" {
				app.Press("id:new-game-start")
				app.Advance(32 * time.Millisecond)
				app.Find("id:loading-screen")
			}
		}
		app.Advance(120 * time.Millisecond)
	} else {
		app.Find("id:hud-overlay")
		if os.Getenv("VALLEYHAVEN_SETTINGS") != "" {
			app.Press("id:open-settings")
			app.Advance(32 * time.Millisecond)
			app.Find("id:settings-menu")
			if n, _ := strconv.Atoi(os.Getenv("VALLEYHAVEN_SETTINGS_TAB")); n > 0 && n < settingsTabCount() {
				app.Press("id:settings-tab-" + strconv.Itoa(n))
				app.Advance(32 * time.Millisecond)
			}
		}
		if os.Getenv("VALLEYHAVEN_PANEL") == "terrain" {
			app.Press("id:edit-terrain")
			app.Advance(120 * time.Millisecond)
		}
		if os.Getenv("VALLEYHAVEN_BUILD_MENU") != "" {
			if tool := os.Getenv("VALLEYHAVEN_BUILD_TOOL"); tool != "" {
				app.Press("id:open-build-menu")
				app.Advance(16 * time.Millisecond)
				app.Press("id:place-" + tool)
				app.Advance(16 * time.Millisecond)
			}
			app.Press("id:open-build-menu")
			app.Advance(32 * time.Millisecond)
			app.Find("id:build-menu")
		}
		if os.Getenv("VALLEYHAVEN_DEMO_SITES") != "" {
			placeDemoSites(t, app, a)
		}
		if os.Getenv("VALLEYHAVEN_DEMO_ROAD") != "" {
			placeDemoRoad(t, app, a)
		}
		if os.Getenv("VALLEYHAVEN_DEMO_HOVER") != "" {
			placeDemoHover(t, app, a)
		}
		// Optional reproducible camera framing for documentation screenshots:
		// VALLEYHAVEN_CAM="targetX,targetZ,dist,yaw,pitch".
		if v := os.Getenv("VALLEYHAVEN_CAM"); v != "" {
			parts := strings.Split(v, ",")
			if len(parts) != 5 {
				t.Fatalf("VALLEYHAVEN_CAM needs 5 comma-separated values, got %q", v)
			}
			var vals [5]float32
			for i, part := range parts {
				f, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
				if err != nil {
					t.Fatalf("VALLEYHAVEN_CAM[%d]: %v", i, err)
				}
				vals[i] = float32(f)
			}
			a.Cam().TargetX, a.Cam().TargetZ, a.Cam().Dist, a.Cam().Yaw, a.Cam().Pitch = vals[0], vals[1], vals[2], vals[3], vals[4]
			a.Cam().Clamp()
			app.Advance(120 * time.Millisecond)
		}
	}
	app.Advance(32 * time.Millisecond)
	if st := app.Query("id:gpu-status"); st != nil {
		t.Fatalf("gpu status shown: %+v", st)
	}
	img, err := app.GPUReadPixels("id:valley-gpu")
	if err != nil {
		t.Fatalf("GPUReadPixels: %v", err)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w < 200 || h < 120 {
		t.Fatalf("image size = %v", img.Bounds())
	}
	if path := os.Getenv("VALLEYHAVEN_SHOT"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
	first := img.RGBAAt(w/2, h/2)
	distinct := 0
	for y := 0; y < h; y += max(h/24, 1) {
		for x := 0; x < w; x += max(w/32, 1) {
			if img.RGBAAt(x, y) != first {
				distinct++
			}
		}
	}
	if distinct < 24 {
		t.Fatalf("rendered frame looks flat: only %d distinct sampled pixels", distinct)
	}
	if os.Getenv("VALLEYHAVEN_TITLE") == "" {
		coverage, worldDistinct := valleyWorldCoverage(*img)
		if coverage < 0.35 || worldDistinct < 24 {
			t.Fatalf("pure world area looks blank: coverage=%.2f distinct=%d (HUD-only capture?)", coverage, worldDistinct)
		}
	}
}

func valleyWorldCoverage(img image.RGBA) (coverage float64, distinct int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	x0, x1 := b.Min.X+w*5/100, b.Min.X+w*95/100
	y0, y1 := b.Min.Y+h*13/100, b.Min.Y+h*82/100
	if x1 <= x0 || y1 <= y0 {
		return 0, 0
	}
	// Dominant background is the most frequent coarse colour bucket.
	counts := map[[3]byte]int{}
	type sample struct{ r, g, bl byte }
	var samples []sample
	stepX := maxIntArt((x1-x0)/120, 1)
	stepY := maxIntArt((y1-y0)/90, 1)
	for y := y0; y < y1; y += stepY {
		for x := x0; x < x1; x += stepX {
			r, g, bl, _ := img.At(x, y).RGBA()
			s := sample{byte(r >> 8), byte(g >> 8), byte(bl >> 8)}
			samples = append(samples, s)
			counts[[3]byte{s.r, s.g, s.bl}]++
		}
	}
	if len(samples) == 0 {
		return 0, 0
	}
	var bg [3]byte
	best := 0
	for k, n := range counts {
		if n > best {
			best, bg = n, k
		}
	}
	far := 0
	coarse := map[[3]byte]struct{}{}
	for _, s := range samples {
		dr := int(s.r) - int(bg[0])
		dg := int(s.g) - int(bg[1])
		db := int(s.bl) - int(bg[2])
		if dr < 0 {
			dr = -dr
		}
		if dg < 0 {
			dg = -dg
		}
		if db < 0 {
			db = -db
		}
		if dr+dg+db > 24 {
			far++
		}
		coarse[[3]byte{s.r >> 4, s.g >> 4, s.bl >> 4}] = struct{}{}
	}
	return float64(far) / float64(len(samples)), len(coarse)
}

func testSize(t *testing.T) nsgotest.Option {
	if os.Getenv("VALLEYHAVEN_SHOT") != "" {
		return nsgotest.Size(1280, 720)
	}
	return nsgotest.Size(320, 200)
}
