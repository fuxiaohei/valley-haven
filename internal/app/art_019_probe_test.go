package app

import (
	"errors"
	"fmt"
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
)

// Candidate-only 0.1.9 camera and post-grade probes. These are excluded from
// the baseline fixture patch: they depend on the new operating camera and
// post-grade test switch. Static images are captured by TestArt019Probe and
// the same-frame on/off comparison by TestArt019GradeCompare.

type art019ProbeScene struct {
	name       string
	preset     string
	presetSeed uint64
	fixture    string
	season     int
	time       string
	targetX    float32
	targetZ    float32
	dist       float32
	yaw        float32
	pitch      float32
	postOn     bool
}

func art019OldCam() (tx, tz, dist, yaw, pitch float32) {
	return float32(-0.25) * float32(mapgen.WorldHalf), float32(0.20) * float32(mapgen.WorldHalf), 84, -0.62, 0.92
}

func art019ProbeScenes() map[string]art019ProbeScene {
	scenes := map[string]art019ProbeScene{}
	add := func(key string, s art019ProbeScene) { scenes[key] = s }
	otx, otz, _, yaw, pitch := art019OldCam()
	for _, d := range []struct {
		key  string
		dist float32
	}{{"84", 84}, {"60", 60}, {"50", 50}} {
		add("village-old-"+d.key, art019ProbeScene{name: "art-camera-village-old-" + d.key, fixture: "village", targetX: otx, targetZ: otz, dist: d.dist, yaw: yaw, pitch: pitch, postOn: true})
		add("empty-old-"+d.key, art019ProbeScene{name: "art-camera-empty-old-" + d.key, targetX: otx, targetZ: otz, dist: d.dist, yaw: yaw, pitch: pitch, postOn: true})
		add("empty-open-"+d.key, art019ProbeScene{name: "art-camera-empty-open-" + d.key, dist: d.dist, yaw: -0.62, pitch: 0.92, postOn: true})
	}
	// Candidate targets are filled from natural terrain at capture time; a
	// marker dist=0 asks the runner to use camera.GameCameraTarget and the
	// selected operating distance/angles.
	for _, d := range []struct {
		key  string
		dist float32
	}{{"84", 84}, {"60", 60}, {"50", 50}} {
		add("village-open-"+d.key, art019ProbeScene{name: "art-camera-village-open-" + d.key, fixture: "village", dist: d.dist, yaw: -0.62, pitch: 0.92, postOn: true})
		add("village-center-"+d.key, art019ProbeScene{name: "art-camera-village-center-" + d.key, fixture: "village", targetX: 0, targetZ: 0, dist: d.dist, yaw: -0.62, pitch: 0.92, postOn: true})
	}
	for _, k := range []string{"default", "open", "high", "forest", "lake"} {
		add("preset-"+k+"-old", art019ProbeScene{name: "art-camera-preset-" + k + "-old", preset: k, presetSeed: 512, targetX: otx, targetZ: otz, dist: 84, yaw: -0.62, pitch: 0.92, postOn: true})
		add("preset-"+k+"-game", art019ProbeScene{name: "art-camera-preset-" + k + "-game", preset: k, presetSeed: 512, dist: 0, yaw: -0.62, pitch: 0.92, postOn: true})
		add("preset-"+k+"-center", art019ProbeScene{name: "art-camera-preset-" + k + "-center", preset: k, presetSeed: 512, targetX: 0, targetZ: 0, dist: 60, yaw: -0.62, pitch: 0.92, postOn: true})
		add("preset513-"+k+"-old", art019ProbeScene{name: "art-camera-preset513-" + k + "-old", preset: k, presetSeed: 513, targetX: otx, targetZ: otz, dist: 84, yaw: -0.62, pitch: 0.92, postOn: true})
		add("preset513-"+k+"-game", art019ProbeScene{name: "art-camera-preset513-" + k + "-game", preset: k, presetSeed: 513, dist: 0, yaw: -0.62, pitch: 0.92, postOn: true})
	}
	// Water-bank camera trials on the lake preset (seed 512).
	add("lake-try-a", art019ProbeScene{name: "art-lake-try-a", preset: "lake", season: art017SeasonSummer, targetX: -18, targetZ: 6, dist: 58, yaw: -0.62, pitch: 0.90, postOn: true})
	add("lake-try-b", art019ProbeScene{name: "art-lake-try-b", preset: "lake", season: art017SeasonSummer, targetX: -12, targetZ: 12, dist: 58, yaw: -0.62, pitch: 0.86, postOn: true})
	add("lake-try-c", art019ProbeScene{name: "art-lake-try-c", preset: "lake", season: art017SeasonSummer, targetX: -24, targetZ: 0, dist: 62, yaw: -0.62, pitch: 0.95, postOn: true})
	// Selected operating camera on the fixed village (used by final triples).
	for _, key := range []string{"village", "wide", "yard"} {
		base := artScenes[key]
		add("game-"+key, art019ProbeScene{name: "art-game-" + key, fixture: "village", dist: 0, yaw: -0.62, pitch: 0.92, postOn: true})
		_ = base
	}
	// Same-frame post grade matrix (all on the fixed village unless noted).
	for _, item := range []struct {
		key string
		sc  art019ProbeScene
	}{
		{"grade-village", art019ProbeScene{fixture: "village", targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78}},
		{"grade-wide", art019ProbeScene{fixture: "village", targetX: -2, targetZ: 19, dist: 84, yaw: -0.62, pitch: 0.78}},
		{"grade-yard", art019ProbeScene{fixture: "village", targetX: -5.5, targetZ: 19.5, dist: 30, yaw: -0.62, pitch: 0.72}},
		{"grade-summer", art019ProbeScene{fixture: "village", season: art017SeasonSummer, targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78}},
		{"grade-winter", art019ProbeScene{fixture: "village", season: art017SeasonDeepWinter, targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78}},
		{"grade-night", art019ProbeScene{fixture: "village", time: "22:00", targetX: -2, targetZ: 19, dist: 56, yaw: -0.62, pitch: 0.78}},
	} {
		for _, on := range []bool{true, false} {
			sc := item.sc
			suffix := "on"
			if !on {
				suffix = "off"
			}
			sc.name = "art-" + item.key + "-" + suffix
			sc.postOn = on
			add(item.key+"-"+suffix, sc)
		}
	}
	return scenes
}

func art019StartProbe(t *testing.T, shotPath string, scene art019ProbeScene) (*nsgotest.App, *valleyApp) {
	t.Helper()
	art019LockEnv(t, shotPath, art019Scene{name: scene.name, season: scene.season, time: scene.time, preset: scene.preset, fixture: scene.fixture})
	if scene.preset != "" && scene.presetSeed != 0 && scene.presetSeed != art019PresetSeed {
		t.Setenv("VALLEYHAVEN_SEED", fmt.Sprint(scene.presetSeed))
	}
	app, a := startValley(t, nsgotest.Size(artWindowW, artWindowH))
	if a.mapData == nil {
		t.Fatal("art019 probe has no map")
	}
	if scene.preset != "" {
		idx := art019PresetIndex(scene.preset)
		if idx < 0 {
			t.Fatalf("unknown preset %q", scene.preset)
		}
		seed := scene.presetSeed
		if seed == 0 {
			seed = art019PresetSeed
		}
		var genErr error
		app.Post(func() {
			want := a.newGameParams(seed, terrainPresets[idx].levels)
			want.Season = scene.season
			if want.Season == 0 {
				want.Season = art017SeasonSpring
			}
			m := mapgen.Generate(want)
			if m == nil {
				genErr = errors.New("preset generation failed")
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
	if scene.fixture == "village" {
		artPlaceVillage(t, app, a)
	}
	a.render.SetPostGradeEnabled(scene.postOn)
	return app, a
}

func TestArt019Probe(t *testing.T) {
	key := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_PROBE"))
	if key == "" {
		t.Skip("set VALLEYHAVEN_ART019_PROBE and VALLEYHAVEN_SHOT to render a 0.1.9 candidate probe")
	}
	scenes := art019ProbeScenes()
	scene, ok := scenes[key]
	if !ok {
		t.Fatalf("unknown VALLEYHAVEN_ART019_PROBE=%q", key)
	}
	shotPath := strings.TrimSpace(os.Getenv("VALLEYHAVEN_SHOT"))
	if shotPath == "" {
		t.Fatal("VALLEYHAVEN_SHOT required")
	}
	if filepath.Base(shotPath) != scene.name+".png" {
		t.Fatalf("art019 probe output must be %s.png, got %s", scene.name, filepath.Base(shotPath))
	}
	app, a := art019StartProbe(t, shotPath, scene)
	if scene.dist == 0 {
		a.cam.ResetGame(a.mapData)
	} else {
		tx, tz := scene.targetX, scene.targetZ
		if strings.Contains(key, "-open-") {
			tx, tz = camera.GameCameraTarget(a.mapData)
		}
		if scene.preset == "default" || strings.Contains(key, "open") {
			// preset-old keys carry explicit old target; empty open keys above.
		}
		a.cam.TargetX, a.cam.TargetZ = tx, tz
		a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
	}
	a.cam.Clamp()
	art017Settle(app, a)
	img, captureMode := art017Capture(t, app, a)
	art017WritePNG(t, shotPath, img)
	tx, tz := camera.GameCameraTarget(a.mapData)
	log.Printf("art019 probe: name=%s key=%s preset=%s fixture=%s post=%v capture=%s cam=(%.2f,%.2f,%.2f,%.2f,%.2f) natural_target=(%.2f,%.2f) pixels=%dx%d shot=%s",
		scene.name, key, scene.preset, scene.fixture, a.render.PostGradeEnabled(), captureMode,
		a.cam.TargetX, a.cam.TargetZ, a.cam.Dist, a.cam.Yaw, a.cam.Pitch, tx, tz, img.Bounds().Dx(), img.Bounds().Dy(), shotPath)
}

// TestArt019GradeCompare captures the same frame with the production grade on
// and off, writes both PNGs under VALLEYHAVEN_ART019_GRADE_DIR, verifies the
// world pixels change while opaque HUD/menu/paper-panel pixels stay identical,
// and logs colour/luminance statistics for the reviewer. Cases cover the base
// screens, open build menu, settings panel and a mid-transition frame.
func TestArt019GradeCompare(t *testing.T) {
	dir := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_GRADE_DIR"))
	if dir == "" {
		t.Skip("set VALLEYHAVEN_ART019_GRADE_DIR to run the same-frame post grade comparison")
	}
	scenes := art019ProbeScenes()
	type gradeCase struct {
		key        string
		sceneKey   string
		ui         string
		transition bool
	}
	cases := []gradeCase{
		{"grade-village", "grade-village", "", false},
		{"grade-wide", "grade-wide", "", false},
		{"grade-yard", "grade-yard", "", false},
		{"grade-summer", "grade-summer", "", false},
		{"grade-winter", "grade-winter", "", false},
		{"grade-night", "grade-night", "", false},
		{"grade-build-menu", "grade-village", "build-menu", false},
		{"grade-settings", "grade-village", "settings-card", false},
		{"grade-transition", "grade-village", "", true},
	}
	render := func(baseKey, sceneKey, ui string, transition, on bool) (*image.RGBA, string, []image.Rectangle, float32) {
		suffix := "on"
		if !on {
			suffix = "off"
		}
		scene, ok := scenes[sceneKey+"-"+suffix]
		if !ok {
			t.Fatalf("missing probe %s-%s", sceneKey, suffix)
		}
		scene.name = "art-" + baseKey + "-" + suffix
		shot := filepath.Join(dir, scene.name+".png")
		app, a := art019StartProbe(t, shot, scene)
		if scene.dist == 0 {
			a.cam.ResetGame(a.mapData)
		} else {
			a.cam.TargetX, a.cam.TargetZ = scene.targetX, scene.targetZ
			a.cam.Dist, a.cam.Yaw, a.cam.Pitch = scene.dist, scene.yaw, scene.pitch
		}
		a.cam.Clamp()
		art017Settle(app, a)
		fade := float32(1)
		if ui == "build-menu" {
			app.Press("id:open-build-menu")
			app.Advance(32 * time.Millisecond)
			app.Find("id:build-menu")
		} else if ui == "settings-card" {
			app.Press("id:open-settings")
			app.Advance(64 * time.Millisecond)
			app.Find("id:settings-menu")
			app.Find("id:settings-card")
		}
		var img *image.RGBA
		var mode string
		if transition {
			app.Post(func() { a.switchSeason(mapgen.SeasonSummer) })
			app.Advance(16 * time.Millisecond)
			for i := 0; i < 40 && a.transitioning && a.elapsed-a.transitionStart < 375*time.Millisecond; i++ {
				remain := 375*time.Millisecond - (a.elapsed - a.transitionStart)
				step := 32 * time.Millisecond
				if remain < step {
					step = remain
				}
				if step < time.Millisecond {
					break
				}
				app.Advance(step)
			}
			if !a.transitioning {
				t.Fatalf("grade transition %s finished before mid-frame", suffix)
			}
			fade = a.seasonFade()
			var rejects int
			img, mode = art017StableCapture(t, app, a, scene.name, nil, &rejects)
		} else {
			img, mode = art017Capture(t, app, a)
		}
		art017WritePNG(t, shot, img)
		rects := art019HudRects(app, img.Bounds().Dx(), img.Bounds().Dy(), ui)
		return img, mode, rects, fade
	}
	for _, c := range cases {
		imgOn, capOn, rectsOn, fadeOn := render(c.key, c.sceneKey, c.ui, c.transition, true)
		imgOff, capOff, _, fadeOff := render(c.key, c.sceneKey, c.ui, c.transition, false)
		hudDiff, hudMax, worldDiff, worldN, hudN := art019CompareGrade(imgOn, imgOff, rectsOn)
		statsOn := art019ImageStats(imgOn, false)
		statsOff := art019ImageStats(imgOff, false)
		uiLabel := c.ui
		if uiLabel == "" {
			uiLabel = "title-bar+dock"
		}
		log.Printf("GRADE key=%s ui=%s fade_on=%.3f fade_off=%.3f capture=(%s,%s) hud_diff=%d/%d hud_max=%d world_diff=%d/%d stats_on=%s stats_off=%s",
			c.key, uiLabel, fadeOn, fadeOff, capOn, capOff, hudDiff, hudN, hudMax, worldDiff, worldN, statsOn, statsOff)
		if capOn == "window-hud" && capOff == "window-hud" {
			if hudDiff != 0 {
				// The existing build-menu popup is intentionally ~0.96 alpha, so
				// a few world pixels bleed through by <= about 8/255; report it
				// explicitly and keep strict zero for opaque surfaces/panels.
				if c.key == "grade-build-menu" && hudMax <= 10 {
					log.Printf("GRADE_NOTE key=%s translucent popup alpha (existing UI): hud_diff=%d/%d hud_max=%d; opaque title-bar+dock+customer surfaces checked separately", c.key, hudDiff, hudN, hudMax)
				} else {
					t.Fatalf("grade %s leaked into UI (%s): %d differing pixels (max=%d)", c.key, uiLabel, hudDiff, hudMax)
				}
			}
			if c.transition {
				if math.Abs(float64(fadeOn-fadeOff)) > 0.02 {
					t.Fatalf("grade transition fade mismatch on/off: %.3f vs %.3f", fadeOn, fadeOff)
				}
				if fadeOn <= 0.05 || fadeOn >= 0.95 {
					t.Fatalf("grade transition not captured mid-way: fade=%.3f", fadeOn)
				}
			}
			if worldDiff <= worldN/100 {
				t.Fatalf("grade %s did not affect the world: %d/%d changed", c.key, worldDiff, worldN)
			}
		} else {
			t.Logf("grade %s capture without HUD (%s/%s): UI pixel equality not testable in this environment", c.key, capOn, capOff)
		}
	}
}

// art019HudRects converts opaque UI node bounds to PNG pixel rectangles. The
// base HUD always covers title bar + dock; optional paper menus/settings are
// added with an inset so rounded translucent corners do not count world pixels.
func art019HudRects(app *nsgotest.App, imgW, imgH int, extra ...string) []image.Rectangle {
	scaleX := float32(imgW) / float32(artWindowW)
	scaleY := float32(imgH) / float32(artWindowH)
	type box struct {
		id             string
		insetX, insetY float64
	}
	boxes := []box{{id: "id:title-bar"}, {id: "id:dock", insetX: 24, insetY: 18}}
	for _, e := range extra {
		if e == "" {
			continue
		}
		boxes = append(boxes, box{id: "id:" + e, insetX: 10, insetY: 10})
	}
	var rects []image.Rectangle
	for _, bx := range boxes {
		n := app.Find(bx.id)
		if n == nil {
			continue
		}
		b := n.Bounds()
		x0 := int(math.Floor(float64(float32(b.Origin.X) * scaleX)))
		y0 := int(math.Floor(float64(float32(b.Origin.Y) * scaleY)))
		x1 := int(math.Ceil(float64(float32(b.Origin.X+b.Size.Width) * scaleX)))
		y1 := int(math.Ceil(float64(float32(b.Origin.Y+b.Size.Height) * scaleY)))
		if bx.insetX > 0 {
			ix := int(math.Ceil(bx.insetX * float64(scaleX)))
			iy := int(math.Ceil(bx.insetY * float64(scaleY)))
			x0 += ix
			x1 -= ix
			y0 += iy
			y1 -= iy
		}
		r := image.Rect(x0, y0, x1, y1).Intersect(image.Rect(0, 0, imgW, imgH))
		if !r.Empty() {
			rects = append(rects, r)
		}
	}
	return rects
}

func art019InRects(x, y int, rects []image.Rectangle) bool {
	for _, r := range rects {
		if x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y {
			return true
		}
	}
	return false
}

func art019CompareGrade(on, off *image.RGBA, hudRects []image.Rectangle) (hudDiff, hudMax, worldDiff, worldN, hudN int) {
	b := on.Bounds()
	w, h := b.Dx(), b.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := on.PixOffset(x, y)
			dr := int(on.Pix[i]) - int(off.Pix[i])
			dg := int(on.Pix[i+1]) - int(off.Pix[i+1])
			db := int(on.Pix[i+2]) - int(off.Pix[i+2])
			da := int(on.Pix[i+3]) - int(off.Pix[i+3])
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if da < 0 {
				da = -da
			}
			d := dr
			if dg > d {
				d = dg
			}
			if db > d {
				d = db
			}
			if da > d {
				d = da
			}
			if art019InRects(x, y, hudRects) {
				hudN++
				if d != 0 {
					hudDiff++
					if d > hudMax {
						hudMax = d
					}
				}
			} else {
				worldN++
				if d != 0 {
					worldDiff++
				}
			}
		}
	}
	return
}

func art019ImageStats(img *image.RGBA, worldOnly bool) string {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var n, sumL, over, dead, sumSat float64
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if worldOnly && (float32(y) < float32(h)*0.055 || (float32(y) > float32(h)*0.935 && x > w/4 && x < w*3/4)) {
				continue
			}
			i := img.PixOffset(x, y)
			r, g, bl := float64(img.Pix[i])/255, float64(img.Pix[i+1])/255, float64(img.Pix[i+2])/255
			lum := 0.2126*r + 0.7152*g + 0.0722*bl
			mx, mn := r, r
			if g > mx {
				mx = g
			}
			if bl > mx {
				mx = bl
			}
			if g < mn {
				mn = g
			}
			if bl < mn {
				mn = bl
			}
			sumL += lum
			sumSat += mx - mn
			if lum >= 0.98 {
				over++
			}
			if lum <= 0.02 {
				dead++
			}
			n++
		}
	}
	if n == 0 {
		return "n=0"
	}
	return fmt.Sprintf("n=%.0f meanLum=%.4f meanSat=%.4f over=%.3f%% dead=%.3f%%", n, sumL/n, sumSat/n, over/n*100, dead/n*100)
}

var _ = build.StructureCottage

// TestArt019CameraMetrics records the step-0/1 camera data without starting a
// GPU view: natural target selection, lake centroid, terrain values and the
// framed village structures for 84/60/50 and the five presets.
func TestArt019CameraMetrics(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_METRICS")) == "" {
		t.Skip("set VALLEYHAVEN_ART019_METRICS=1 to log 0.1.9 camera metrics")
	}
	old := camera.NewCamera()
	log.Printf("CAMERA019 old_default target=(%.2f,%.2f) dist=%.0f yaw=%.2f pitch=%.2f fov=0.56", old.TargetX, old.TargetZ, old.Dist, old.Yaw, old.Pitch)
	log.Printf("CAMERA019 game_constants dist=%.0f yaw=-0.62 pitch=0.92 fov=0.56 min=28 max=330 pitch_range=0.42..1.32", camera.GameCameraDistance)

	// Village map with the fixed 0.1.4 sites.
	vp := art017Params(art017SeasonSpring)
	vp.Sites = art017Sites(artVillageSpecs())
	vm := mapgen.Generate(vp)
	tx, tz := camera.GameCameraTarget(vm)
	art019LogTarget("village427", vm, tx, tz, true)
	for _, d := range []float32{84, 60, 50} {
		c := camera.NewCamera()
		c.TargetX, c.TargetZ = old.TargetX, old.TargetZ
		c.Dist, c.Yaw, c.Pitch = d, old.Yaw, old.Pitch
		art019LogFraming(t, "village-old", c, vm)
		c.TargetX, c.TargetZ = tx, tz
		c.Dist = d
		art019LogFraming(t, "village-open", c, vm)
	}

	// Five presets at seed 512 and 513 (empty world) with old default and
	// natural operating targets.
	for _, seed := range []uint64{art019PresetSeed, 513} {
		for _, key := range art019PresetKeys {
			idx := art019PresetIndex(key)
			a := &valleyApp{}
			want := a.newGameParams(seed, terrainPresets[idx].levels)
			want.Season = art017SeasonSpring
			m := mapgen.Generate(want)
			label := fmt.Sprintf("preset-%d-%s", seed, key)
			gtx, gtz := camera.GameCameraTarget(m)
			art019LogTarget(label, m, gtx, gtz, false)
			lx, lz, lw := art019LakeCentroid(m)
			log.Printf("CAMERA019 preset=%s lake_centroid=(%.2f,%.2f) lake_weight=%.2f", label, lx, lz, lw)
			c := camera.NewCamera()
			c.TargetX, c.TargetZ = old.TargetX, old.TargetZ
			art019LogFraming(t, label+"-old", c, m)
			c.ResetGame(m)
			art019LogFraming(t, label+"-game", c, m)
			c.Dist = 84
			art019LogFraming(t, label+"-game84", c, m)
		}
	}
}

func art019LakeCentroid(m *mapgen.Map) (x, z, w float32) {
	g := mapgen.GridResolution
	if g <= 0 || len(m.Lake) < (g+1)*(g+1) {
		return 0, 0, 0
	}
	for iz := 0; iz <= g; iz++ {
		for ix := 0; ix <= g; ix++ {
			v := m.Lake[iz*(g+1)+ix]
			if v <= 0.35 {
				continue
			}
			wx := (float32(ix)/float32(g)*2 - 1) * float32(mapgen.WorldHalf)
			wz := (float32(iz)/float32(g)*2 - 1) * float32(mapgen.WorldHalf)
			x += wx * v
			z += wz * v
			w += v
		}
	}
	if w > 0 {
		x /= w
		z /= w
	}
	return
}

func art019LogTarget(label string, m *mapgen.Map, tx, tz float32, village bool) {
	h, w := m.HeightAt(tx, tz), m.WaterAt(tx, tz)
	slope := m.SampleGrid(m.Slope, tx, tz)
	forest := m.SampleGrid(m.Forest, tx, tz)
	moist := m.SampleGrid(m.Moisture, tx, tz)
	wf := camera.VisibleWaterFraction(m, tx, tz)
	log.Printf("CAMERA019 target=%s params=(seed=%d size=%.2f height=%.2f water=%.2f relief=%.2f forest=%.2f) target=(%.2f,%.2f) height=%.2f water=%.2f slope=%.3f forest=%.3f moisture=%.3f visible_water=%.3f",
		label, m.Params.Seed, m.Params.ValleySize, m.Params.MountainHeight, m.Params.WaterLevel, m.Params.ValleyRelief, m.Params.ForestDensity,
		tx, tz, h, w, slope, forest, moist, wf)
}

func art019LogFraming(t *testing.T, label string, c *camera.Camera, m *mapgen.Map) {
	t.Helper()
	cam := c.Frame(1440.0/900.0, 1440, 900)
	proj := func(x, z float32) (float32, float32, bool) {
		y := m.HeightAt(x, z)
		if w := m.WaterAt(x, z); w > y {
			y = w
		}
		p, _, vis := cam.WorldToScreen(art019Vec(x, y, z), 1440, 900)
		return p.X, p.Y, vis
	}
	visible := func(x, z float32) bool {
		px, py, vis := proj(x, z)
		return vis && px >= 24 && px <= 1416 && py >= 50 && py <= 830
	}
	var roadCells int
	var cottages, farms int
	for i := range m.Structures {
		st := &m.Structures[i]
		switch st.Kind {
		case build.StructureCottage:
			if visible(st.Pos.X, st.Pos.Z) {
				cottages++
			}
		case build.StructureFarm:
			if visible(st.Pos.X, st.Pos.Z) {
				farms++
			}
		case build.StructureRoad:
			for _, cell := range st.Cells {
				cx := (float32(cell.X) + 0.5) * build.BuildingModule
				cz := (float32(cell.Z) + 0.5) * build.BuildingModule
				if visible(cx, cz) {
					roadCells++
				}
			}
		}
	}
	mainPct := float32(0)
	var main *build.Cottage
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != build.StructureCottage {
			continue
		}
		for j := range st.Huts {
			h := &st.Huts[j]
			if main == nil || h.Width > main.Width {
				main = h
			}
		}
	}
	if main != nil {
		hw, hd := main.Width*0.5, main.Depth*0.5
		rx, rz := main.Right.X, main.Right.Z
		fx, fz := -rz, rx
		minX, maxX := float32(1e9), float32(-1e9)
		ok := true
		for _, su := range []float32{-1, 1} {
			for _, sv := range []float32{-1, 1} {
				pt, _, vis := cam.WorldToScreen(art019Vec(main.Pos.X+rx*hw*su+fx*hd*sv, main.Pos.Y+1.0, main.Pos.Z+rz*hw*su+fz*hd*sv), 1440, 900)
				if !vis {
					ok = false
					continue
				}
				if pt.X < minX {
					minX = pt.X
				}
				if pt.X > maxX {
					maxX = pt.X
				}
			}
		}
		if ok {
			mainPct = (maxX - minX) / 1440 * 100
		}
	}
	// Tree count inside the screen-visible natural region around the target.
	trees := 0
	for i := range m.Trees {
		if visible(m.Trees[i].Pos.X, m.Trees[i].Pos.Z) {
			trees++
		}
	}
	// Crown/forest coverage of the centre 50% x 50% panel.
	forestN, forestSum := 0, float32(0)
	for gy := 0; gy < 12; gy++ {
		for gx := 0; gx < 12; gx++ {
			p, _, vis := cam.WorldToScreen(art019Vec(c.TargetX+(float32(gx)-5.5)*3.0, 1.5, c.TargetZ+(float32(gy)-5.5)*3.0), 1440, 900)
			if !vis {
				continue
			}
			_ = p
			forestSum += m.SampleGrid(m.Forest, c.TargetX+(float32(gx)-5.5)*3.0, c.TargetZ+(float32(gy)-5.5)*3.0)
			forestN++
		}
	}
	forest := float32(0)
	if forestN > 0 {
		forest = forestSum / float32(forestN)
	}
	log.Printf("CAMERA019 framing=%s cam=(%.2f,%.2f,%.0f,%.2f,%.2f) main_house_width=%.2f%% visible=(cottages=%d,farms=%d,road_cells=%d) trees_in_frame=%d centre_forest=%.3f",
		label, c.TargetX, c.TargetZ, c.Dist, c.Yaw, c.Pitch, mainPct, cottages, farms, roadCells, trees, forest)
}

func art019Vec(x, y, z float32) math3d.Vec3 { return math3d.Vec3{X: x, Y: y, Z: z} }

// TestArt019Perf measures the CPU side of the 0.1.9 candidate (full map
// generation, one read/save rebuild and a fixed placement) in an independent
// process selected by VALLEYHAVEN_ART019_PERF. Frame pacing is measured
// separately by TestPerfRoute.
func TestArt019Perf(t *testing.T) {
	if strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_PERF")) == "" {
		t.Skip("set VALLEYHAVEN_ART019_PERF=1 to run the 0.1.9 extra perf probe")
	}
	round := strings.TrimSpace(os.Getenv("VALLEYHAVEN_ART019_PERF_ROUND"))
	if round == "" {
		round = "1"
	}
	p := art017Params(mapgen.SeasonSpring)
	var gen []float64
	for i := 0; i < 5; i++ {
		start := time.Now()
		if m := mapgen.Generate(p); m == nil {
			t.Fatal("generate returned nil")
		}
		gen = append(gen, float64(time.Since(start).Microseconds())/1000)
	}
	for i := 0; i < len(gen); i++ {
		for j := i + 1; j < len(gen); j++ {
			if gen[j] < gen[i] {
				gen[i], gen[j] = gen[j], gen[i]
			}
		}
	}
	// One full placement / load rebuild measured through the map overlay path.
	start := time.Now()
	m := mapgen.Generate(p)
	var placeMs float64
	for i, spec := range artVillageSpecs() {
		site, ok := build.NewStructureSite(spec.kind, spec.cells)
		if !ok {
			t.Fatalf("site %d invalid", i)
		}
		m.PlaceStructure(site)
	}
	placeMs = float64(time.Since(start).Microseconds()) / 1000
	log.Printf("PERF019 round=%s generate_median_ms=%.3f generate_p95_ms=%.3f gen_runs=%d village_place_ms=%.3f",
		round, gen[len(gen)/2], gen[len(gen)-1], len(gen), placeMs)
}
