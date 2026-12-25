package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

func toRGBA(img image.Image) *image.RGBA {
	if r, ok := img.(*image.RGBA); ok {
		return r
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}

func loadPNG(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return toRGBA(img), nil
}

func encodePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func cropRect(w, h int, rect [4]float64) image.Rectangle {
	x0 := int(math.Round(float64(w) * rect[0] / 100))
	y0 := int(math.Round(float64(h) * rect[1] / 100))
	x1 := int(math.Round(float64(w) * rect[2] / 100))
	y1 := int(math.Round(float64(h) * rect[3] / 100))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > w {
		x1 = w
	}
	if y1 > h {
		y1 = h
	}
	if x1 <= x0 || y1 <= y0 {
		return image.Rect(0, 0, 0, 0)
	}
	return image.Rect(x0, y0, x1, y1)
}

func cropAndSave(src, dst string, rect [4]float64) error {
	img, err := loadPNG(src)
	if err != nil {
		return err
	}
	b := img.Bounds()
	r := cropRect(b.Dx(), b.Dy(), rect)
	if r.Empty() {
		return fmt.Errorf("crop %s rect %v is empty for %dx%d", src, rect, b.Dx(), b.Dy())
	}
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return encodePNG(dst, out)
}

type DiffMetrics struct {
	Frames      int
	TotalPixels int
	MeanAbs     float64
	MaxDiff     int
	Changed     int
	NonzeroPct  float64
	Darker      int
	Brighter    int
	MeanLum     float64
}

func pixelDiffMetrics(pathA, pathB string) (DiffMetrics, error) {
	a, err := loadPNG(pathA)
	if err != nil {
		return DiffMetrics{}, err
	}
	b, err := loadPNG(pathB)
	if err != nil {
		return DiffMetrics{}, err
	}
	if a.Bounds().Dx() != b.Bounds().Dx() || a.Bounds().Dy() != b.Bounds().Dy() {
		return DiffMetrics{}, fmt.Errorf("size mismatch %v vs %v (%s / %s)", a.Bounds().Size(), b.Bounds().Size(), pathA, pathB)
	}
	w, h := a.Bounds().Dx(), a.Bounds().Dy()
	var sumAbs int64
	var maxDiff int
	var changed, darker, brighter int
	var lumDeltaOnChanged, changedLumCount float64
	pixA, pixB := a.Pix, b.Pix
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*a.Stride + x*4
			dr := int(pixA[i]) - int(pixB[i])
			dg := int(pixA[i+1]) - int(pixB[i+1])
			db := int(pixA[i+2]) - int(pixB[i+2])
			ar, ag, ab := absInt(dr), absInt(dg), absInt(db)
			sumAbs += int64(ar + ag + ab)
			if ar > maxDiff {
				maxDiff = ar
			}
			if ag > maxDiff {
				maxDiff = ag
			}
			if ab > maxDiff {
				maxDiff = ab
			}
			if dr != 0 || dg != 0 || db != 0 {
				changed++
				changedLumCount++
				// luminance delta: positive means A (before) is darker than B? keep
				// sign as B-A so darker means image B is darker than A.
				la := 0.299*float64(pixA[i]) + 0.587*float64(pixA[i+1]) + 0.114*float64(pixA[i+2])
				lb := 0.299*float64(pixB[i]) + 0.587*float64(pixB[i+1]) + 0.114*float64(pixB[i+2])
				dl := lb - la
				if dl < -2 {
					darker++
				} else if dl > 2 {
					brighter++
				}
				lumDeltaOnChanged += dl
			}
		}
	}
	n := w * h
	m := DiffMetrics{
		Frames:      1,
		TotalPixels: n,
		MeanAbs:     float64(sumAbs) / float64(3*n),
		MaxDiff:     maxDiff,
		Changed:     changed,
		NonzeroPct:  100 * float64(changed) / float64(n),
		Darker:      darker,
		Brighter:    brighter,
	}
	if changedLumCount > 0 {
		m.MeanLum = lumDeltaOnChanged / changedLumCount
	}
	return m, nil
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func requireFiles(paths ...string) error {
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("compose input missing: %s", p)
		}
	}
	return nil
}

func pathOut(outDir string, elems ...string) string {
	return filepath.Join(append([]string{outDir}, elems...)...)
}

// parallelDo runs fn(i) for i in [0,n) with at most workers goroutines,
// returning the first error in deterministic index order.
func parallelDo(n, workers int, fn func(i int) error) error {
	if n <= 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > n {
		workers = n
	}
	ch := make(chan int, n)
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range ch {
				errs[i] = fn(i)
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func callArtCompare(ctx context.Context, bin, out string, width int, cols []string, rows []string) error {
	args := []string{"-out", out, "-width", fmt.Sprint(width), "-cols", strings.Join(cols, ",")}
	for _, r := range rows {
		args = append(args, "-row", r)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("artcompare %s: %v: %s", filepath.Base(out), err, strings.TrimSpace(buf.String()))
	}
	return nil
}

func buildArtCompare(ctx context.Context, repo, cacheDir string) (string, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	bin := filepath.Join(cacheDir, "artcompare")
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, "./scripts/artcompare")
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("build artcompare: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return bin, nil
}

func generateCrops(r *Recipe, outDir string) error {
	cropDir := pathOut(outDir, "compare", "crops")
	if err := os.MkdirAll(cropDir, 0o755); err != nil {
		return err
	}
	type cropTask struct {
		src, dst string
		rect     [4]float64
		name     string
	}
	var tasks []cropTask
	for _, c := range r.ObsCrops {
		for _, side := range []string{"before", "after"} {
			src := pathOut(outDir, side, c.File)
			dst := filepath.Join(cropDir, c.Name+"-"+side+".png")
			tasks = append(tasks, cropTask{src: src, dst: dst, rect: c.Rect, name: c.Name})
		}
	}
	for _, lc := range r.LayerCrops {
		cs, ok := r.cropSpec(lc.Crop)
		if !ok {
			return fmt.Errorf("layer crop %s references unknown crop %s", lc.Name, lc.Crop)
		}
		scene, ok := r.scene(lc.Scene)
		if !ok {
			return fmt.Errorf("layer crop %s references unknown scene %s", lc.Name, lc.Scene)
		}
		srcs := []struct{ label, path string }{
			{"before", pathOut(outDir, "before", scene.Name+".png")},
		}
		for _, lv := range r.LayerVariants {
			srcs = append(srcs, struct{ label, path string }{lv.Label, pathOut(outDir, "stages", "layers", lv.Dir, scene.Name+".png")})
		}
		for _, s := range srcs {
			dst := filepath.Join(cropDir, lc.Name+"-"+s.label+".png")
			tasks = append(tasks, cropTask{src: s.path, dst: dst, rect: cs.Rect, name: lc.Name})
		}
	}
	if r.Version == "0.1.8" {
		for _, style := range []string{"a", "b", "c"} {
			for _, item := range []struct {
				scene string
				rect  [4]float64
			}{
				{"yard", [4]float64{15, 37, 34, 66}},
				{"village", [4]float64{10, 30, 42, 68}},
			} {
				src := pathOut(outDir, "after", fmt.Sprintf("art-facade-%s-%s.png", style, item.scene))
				if !hasFile(src) {
					continue
				}
				dst := filepath.Join(cropDir, fmt.Sprintf("facade-%s-%s.png", style, item.scene))
				tasks = append(tasks, cropTask{src: src, dst: dst, rect: item.rect, name: "facade-" + style + "-" + item.scene})
			}
		}
	}
	return parallelDo(len(tasks), 4, func(i int) error {
		t := tasks[i]
		if err := cropAndSave(t.src, t.dst, t.rect); err != nil {
			return fmt.Errorf("crop %s: %w", t.name, err)
		}
		return nil
	})
}

func generateCompareSheets(ctx context.Context, r *Recipe, outDir, bin string) error {
	compareDir := pathOut(outDir, "compare")
	if err := os.MkdirAll(compareDir, 0o755); err != nil {
		return err
	}
	type sheetTask struct {
		out   string
		width int
		cols  []string
		rows  []string
	}
	var tasks []sheetTask
	baseLabel := "before-" + r.Version
	if r.Version == "0.1.6" {
		baseLabel = "before-0.1.5"
	} else if r.Version == "0.1.7" {
		baseLabel = "before-0.1.6"
	} else if r.Version == "0.1.8" {
		baseLabel = "before-0.1.7"
	}
	// overview: all five scenes + two presets, before vs after at 10:05.
	var rows []string
	for _, s := range r.Scenes {
		rows = append(rows, fmt.Sprintf("%s=%s|%s", s.Name,
			pathOut(outDir, "before", s.Name+".png"), pathOut(outDir, "after", s.Name+".png")))
	}
	for _, p := range r.Presets {
		rows = append(rows, fmt.Sprintf("preset-%s=%s|%s", p.Key,
			pathOut(outDir, "before", "preset-"+p.Key+".png"), pathOut(outDir, "after", "preset-"+p.Key+".png")))
	}
	tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "overview.png"), width: 480, cols: []string{baseLabel, "after-candidate"}, rows: rows})

	// overview-25: five scenes x five times candidate matrix.
	timeCols := make([]string, 0, len(r.Times))
	for _, t := range r.Times {
		timeCols = append(timeCols, t.Label)
	}
	var timeRows []string
	for _, s := range r.Scenes {
		var paths []string
		for _, t := range r.Times {
			paths = append(paths, pathOut(outDir, "after", sceneTimeFileName(s.Name, t.Label)))
		}
		timeRows = append(timeRows, s.Name+"="+strings.Join(paths, "|"))
	}
	tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "overview-25.png"), width: 240, cols: timeCols, rows: timeRows})

	// shadow-time: public scenes across five times, before vs after.
	if len(r.Scenes) > 0 && len(r.Times) > 1 {
		var stRows []string
		for _, s := range r.Scenes {
			for _, t := range r.Times {
				name := sceneTimeFileName(s.Name, t.Label)
				stRows = append(stRows, fmt.Sprintf("%s %s=%s|%s", s.Key, t.Label,
					pathOut(outDir, "before", name), pathOut(outDir, "after", name)))
			}
		}
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "shadow-time.png"), width: 440, cols: []string{"before", "after"}, rows: stRows})
	}

	// Layer ablation sheets only exist when the recipe defines the 0.1.6
	// shadow-layer matrix; newer versions without that matrix skip them.
	if len(r.LayerVariants) > 0 && len(r.LayerScenes) > 0 {
		layerCols := []string{"before"}
		for _, lv := range r.LayerVariants {
			layerCols = append(layerCols, lv.Label)
		}
		var slRows []string
		for _, sceneKey := range r.LayerScenes {
			scene, _ := r.scene(sceneKey)
			paths := []string{pathOut(outDir, "before", scene.Name+".png")}
			for _, lv := range r.LayerVariants {
				paths = append(paths, pathOut(outDir, "stages", "layers", lv.Dir, scene.Name+".png"))
			}
			slRows = append(slRows, sceneKey+"="+strings.Join(paths, "|"))
		}
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "shadow-layers.png"), width: 420, cols: layerCols, rows: slRows})
		if len(r.LayerCrops) > 0 {
			layerCropLabels := []string{"before"}
			for _, lv := range r.LayerVariants {
				layerCropLabels = append(layerCropLabels, lv.Label)
			}
			var lcRows []string
			for _, lc := range r.LayerCrops {
				paths := []string{pathOut(outDir, "compare", "crops", lc.Name+"-before.png")}
				for _, lv := range r.LayerVariants {
					paths = append(paths, pathOut(outDir, "compare", "crops", lc.Name+"-"+lv.Label+".png"))
				}
				lcRows = append(lcRows, lc.Name+"="+strings.Join(paths, "|"))
			}
			tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "shadow-layers-crops.png"), width: 420, cols: layerCropLabels, rows: lcRows})
		}
	}

	if hasFile(pathOut(outDir, "before", "art-bank-1730.png")) && hasFile(pathOut(outDir, "after", "art-bank-1730.png")) {
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "bank-1730.png"), width: 640, cols: []string{"before", "after"},
			rows: []string{"art-bank-1730=" + pathOut(outDir, "before", "art-bank-1730.png") + "|" + pathOut(outDir, "after", "art-bank-1730.png")}})
	}
	if hasFile(pathOut(outDir, "motion-shadow", "clear", "01-before.png")) {
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "shade-clearing.png"), width: 560, cols: []string{"01-before", "02-cottage", "03-village"},
			rows: []string{"clear=" + strings.Join([]string{
				pathOut(outDir, "motion-shadow", "clear", "01-before.png"),
				pathOut(outDir, "motion-shadow", "clear", "02-cottage.png"),
				pathOut(outDir, "motion-shadow", "clear", "03-village.png"),
			}, "|")}})
	}
	if len(r.SeasonVariants) > 0 && len(r.SeasonScenes) > 0 {
		var seasonCols []string
		for _, sv := range r.SeasonVariants {
			seasonCols = append(seasonCols, sv.Label)
		}
		var seasonRows []string
		for _, sceneKey := range r.SeasonScenes {
			scene, _ := r.scene(sceneKey)
			var paths []string
			for _, sv := range r.SeasonVariants {
				paths = append(paths, pathOut(outDir, "stages", "l3", "season", sv.Dir, scene.Name+".png"))
			}
			seasonRows = append(seasonRows, sceneKey+"="+strings.Join(paths, "|"))
		}
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "season-spot.png"), width: 480, cols: seasonCols, rows: seasonRows})
	}
	if hasFile(pathOut(outDir, "motion-shadow", "orbit", "orbit-00.png")) {
		orbitCols := make([]string, 0, 13)
		orbitPaths := make([]string, 0, 13)
		for i := 0; i < 13; i++ {
			orbitCols = append(orbitCols, fmt.Sprintf("%02d", i))
			orbitPaths = append(orbitPaths, pathOut(outDir, "motion-shadow", "orbit", fmt.Sprintf("orbit-%02d.png", i)))
		}
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "shadow-orbit.png"), width: 220, cols: orbitCols,
			rows: []string{"orbit=" + strings.Join(orbitPaths, "|")}})
	}

	// 0.1.7-specific review sheets (generated when the recipe provides the
	// corresponding extra fixtures).
	for _, ex := range r.ExtraScenes {
		if ex.CandidateOnly {
			continue
		}
	}
	if hasFile(pathOut(outDir, "after", "art-farm-spring.png")) {
		seasons := []string{"spring", "summer", "early-autumn", "late-autumn", "early-winter", "deep-winter"}
		cols := []string{"before", "after"}
		var farmRows []string
		for _, s := range seasons {
			name := "art-farm-" + s + ".png"
			if hasFile(pathOut(outDir, "before", name)) && hasFile(pathOut(outDir, "after", name)) {
				farmRows = append(farmRows, s+"="+pathOut(outDir, "before", name)+"|"+pathOut(outDir, "after", name))
			}
		}
		if len(farmRows) > 0 {
			tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "farm-seasons.png"), width: 260, cols: cols, rows: farmRows})
		}
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "farm-spring.png"), width: 520, cols: cols,
			rows: []string{"farm-spring=" + pathOut(outDir, "before", "art-farm-spring.png") + "|" + pathOut(outDir, "after", "art-farm-spring.png")}})
	}
	if hasFile(pathOut(outDir, "after", "art-gate-road-first.png")) {
		cols := []string{"before", "after"}
		var rows []string
		for _, item := range []struct{ file, label string }{
			{"none", "none"},
			{"road-first", "road-first (rotates door)"},
			{"house-first", "house-first (no rotation)"},
		} {
			name := "art-gate-" + item.file + ".png"
			if hasFile(pathOut(outDir, "before", name)) && hasFile(pathOut(outDir, "after", name)) {
				rows = append(rows, item.label+"="+pathOut(outDir, "before", name)+"|"+pathOut(outDir, "after", name))
			}
		}
		if len(rows) > 0 {
			tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "gate.png"), width: 480, cols: cols, rows: rows})
		}
	}
	if hasFile(pathOut(outDir, "after", "art-road-seam-none.png")) && hasFile(pathOut(outDir, "after", "art-road-seam-fence.png")) && hasFile(pathOut(outDir, "after", "art-road-seam-gate.png")) {
		cols := []string{"not-touching", "fence-only", "gate-seam(existing cells)"}
		row := "after=" + strings.Join([]string{
			pathOut(outDir, "after", "art-road-seam-none.png"),
			pathOut(outDir, "after", "art-road-seam-fence.png"),
			pathOut(outDir, "after", "art-road-seam-gate.png"),
		}, "|")
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "road-seam.png"), width: 440, cols: cols, rows: []string{row}})
	}
	if hasFile(pathOut(outDir, "after", "art-yard-narrow.png")) {
		cols := []string{"before", "after"}
		var rows []string
		for _, k := range []string{"narrow", "concave", "multi", "cross-tile"} {
			name := "art-yard-" + k + ".png"
			if hasFile(pathOut(outDir, "before", name)) && hasFile(pathOut(outDir, "after", name)) {
				rows = append(rows, k+"="+pathOut(outDir, "before", name)+"|"+pathOut(outDir, "after", name))
			}
		}
		if len(rows) > 0 {
			tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "yard-fallback.png"), width: 420, cols: cols, rows: rows})
		}
		if hasFile(pathOut(outDir, "after", "art-yard-cross-tile.png")) {
			tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "tiles.png"), width: 520, cols: cols,
				rows: []string{"cross-tile=" + pathOut(outDir, "before", "art-yard-cross-tile.png") + "|" + pathOut(outDir, "after", "art-yard-cross-tile.png")}})
		}
	}
	if hasFile(pathOut(outDir, "after", "art-no-hud-yard.png")) {
		cols := []string{"hud", "no-hud"}
		rows := []string{
			"yard=" + pathOut(outDir, "after", "art-yard.png") + "|" + pathOut(outDir, "after", "art-no-hud-yard.png"),
		}
		if hasFile(pathOut(outDir, "after", "art-no-hud-village.png")) {
			rows = append(rows, "village="+pathOut(outDir, "after", "art-village.png")+"|"+pathOut(outDir, "after", "art-no-hud-village.png"))
		}
		tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "no-hud.png"), width: 520, cols: cols, rows: rows})
	}
	if r.Version == "0.1.8" {
		after := func(name string) string { return pathOut(outDir, "after", name) }
		before := func(name string) string { return pathOut(outDir, "before", name) }
		if hasFile(after("art-facade-a-village.png")) {
			tasks = append(tasks, sheetTask{
				out: pathOut(outDir, "compare", "facade.png"), width: 480,
				cols: []string{"A original", "B pale wood", "C plaster+timber"},
				rows: []string{
					"mid(village)=" + after("art-facade-a-village.png") + "|" + after("art-facade-b-village.png") + "|" + after("art-facade-c-village.png"),
					"near(yard)=" + after("art-facade-a-yard.png") + "|" + after("art-facade-b-yard.png") + "|" + after("art-facade-c-yard.png"),
				},
			})
			tasks = append(tasks, sheetTask{
				out: pathOut(outDir, "compare", "facade-crops.png"), width: 480,
				cols: []string{"A original", "B pale wood", "C plaster+timber"},
				rows: []string{
					"near-crop(village)=" + pathOut(outDir, "compare", "crops", "facade-a-village.png") + "|" + pathOut(outDir, "compare", "crops", "facade-b-village.png") + "|" + pathOut(outDir, "compare", "crops", "facade-c-village.png"),
					"yard-crop=" + pathOut(outDir, "compare", "crops", "facade-a-yard.png") + "|" + pathOut(outDir, "compare", "crops", "facade-b-yard.png") + "|" + pathOut(outDir, "compare", "crops", "facade-c-yard.png"),
				},
			})
		}
		if hasFile(after("art-roof-village.png")) {
			tasks = append(tasks, sheetTask{
				out: pathOut(outDir, "compare", "roof-fence.png"), width: 480,
				cols: []string{"old roof+fence", "roof only", "roof+light fence"},
				rows: []string{
					"mid(village)=" + after("art-facade-c-village.png") + "|" + after("art-roof-village.png") + "|" + after("art-fence-village.png"),
					"near(yard)=" + after("art-facade-c-yard.png") + "|" + after("art-roof-yard.png") + "|" + after("art-fence-yard.png"),
				},
			})
		}
		if hasFile(after("art-lod-near-village.png")) && hasFile(before("art-lod-near-village.png")) {
			tasks = append(tasks, sheetTask{
				out: pathOut(outDir, "compare", "lod.png"), width: 480,
				cols: []string{"before-0.1.7", "after-candidate"},
				rows: []string{
					"near(dist36)=" + before("art-lod-near-village.png") + "|" + after("art-lod-near-village.png"),
					"far(dist72)=" + before("art-lod-far-village.png") + "|" + after("art-lod-far-village.png"),
				},
			})
		}
		if hasFile(after("art-gate-road-first.png")) && hasFile(before("art-gate-road-first.png")) {
			tasks = append(tasks, sheetTask{
				out: pathOut(outDir, "compare", "gate-lod.png"), width: 440,
				cols: []string{"before-0.1.7", "after-candidate"},
				rows: []string{
					"none=" + before("art-gate-none.png") + "|" + after("art-gate-none.png"),
					"road-first(rotates)=" + before("art-gate-road-first.png") + "|" + after("art-gate-road-first.png"),
					"house-first(no-rotate)=" + before("art-gate-house-first.png") + "|" + after("art-gate-house-first.png"),
				},
			})
		}
		if hasFile(after("art-winter-early-yard.png")) && hasFile(before("art-winter-early-yard.png")) {
			var rows []string
			for _, item := range []struct{ file, label string }{
				{"art-winter-early-yard.png", "early-yard"},
				{"art-winter-deep-yard.png", "deep-yard"},
				{"art-winter-deep-village.png", "deep-village"},
				{"art-winter-deep-backlit.png", "deep-backlit"},
				{"art-winter-deep-adjacent.png", "deep-adjacent"},
				{"art-winter-deep-slope.png", "deep-slope"},
			} {
				if hasFile(before(item.file)) && hasFile(after(item.file)) {
					rows = append(rows, item.label+"="+before(item.file)+"|"+after(item.file))
				}
			}
			if len(rows) > 0 {
				tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "snow.png"), width: 440, cols: []string{"before-0.1.7", "after-candidate"}, rows: rows})
			}
		}
		if hasFile(after("art-adjacent-yards.png")) && hasFile(before("art-adjacent-yards.png")) {
			var rows []string
			for _, item := range []struct{ file, label string }{
				{"art-yard-narrow.png", "narrow"},
				{"art-yard-concave.png", "concave"},
				{"art-yard-multi.png", "multi"},
				{"art-yard-cross-tile.png", "cross-tile"},
				{"art-yard-slope.png", "slope"},
				{"art-adjacent-yards.png", "adjacent"},
			} {
				if hasFile(before(item.file)) && hasFile(after(item.file)) {
					rows = append(rows, item.label+"="+before(item.file)+"|"+after(item.file))
				}
			}
			if len(rows) > 0 {
				tasks = append(tasks, sheetTask{out: pathOut(outDir, "compare", "adjacent.png"), width: 440, cols: []string{"before-0.1.7", "after-candidate"}, rows: rows})
			}
		}
		if hasFile(after("art-backlit-village.png")) && hasFile(before("art-backlit-village.png")) {
			tasks = append(tasks, sheetTask{
				out: pathOut(outDir, "compare", "backlit.png"), width: 520,
				cols: []string{"before-0.1.7", "after-candidate"},
				rows: []string{"backlit-shade=" + before("art-backlit-village.png") + "|" + after("art-backlit-village.png")},
			})
		}
	}
	return parallelDo(len(tasks), 3, func(i int) error {
		t := tasks[i]
		return callArtCompare(ctx, bin, t.out, t.width, t.cols, t.rows)
	})
}

func hasFile(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func makeContactSheet(paths []string, out string, cols, thumbW int) error {
	if len(paths) == 0 {
		return fmt.Errorf("contact sheet %s has no frames", out)
	}
	if cols < 1 {
		cols = 1
	}
	images := make([]*image.RGBA, 0, len(paths))
	for _, p := range paths {
		img, err := loadPNG(p)
		if err != nil {
			return err
		}
		images = append(images, img)
	}
	b0 := images[0].Bounds()
	thumbH := int(math.Round(float64(b0.Dy()) * float64(thumbW) / float64(b0.Dx())))
	if thumbH < 1 {
		thumbH = 1
	}
	const gap = 8
	rows := (len(images) + cols - 1) / cols
	sheetW := cols*thumbW + (cols-1)*gap
	sheetH := rows*thumbH + (rows-1)*gap
	dst := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	bg := color.RGBA{20, 26, 24, 255}
	draw.Draw(dst, dst.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	for idx, img := range images {
		col := idx % cols
		row := idx / cols
		dx := col * (thumbW + gap)
		dy := row * (thumbH + gap)
		scaleNearestRGBA(dst, image.Rect(dx, dy, dx+thumbW, dy+thumbH), img)
	}
	return encodePNG(out, dst)
}

func scaleNearestRGBA(dst *image.RGBA, rect image.Rectangle, img *image.RGBA) {
	sb := img.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := rect.Dx(), rect.Dy()
	if sw == 0 || sh == 0 {
		return
	}
	for y := 0; y < dh; y++ {
		sy := sb.Min.Y + y*sh/dh
		for x := 0; x < dw; x++ {
			sx := sb.Min.X + x*sw/dw
			i := img.PixOffset(sx, sy)
			dst.SetRGBA(rect.Min.X+x, rect.Min.Y+y, color.RGBA{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]})
		}
	}
}

func generateMotionSheetsAndVideo(ctx context.Context, r *Recipe, outDir string, warnings *[]string) error {
	motionDir := pathOut(outDir, "motion-shadow")
	files := motionFilesFor(r)
	order := motionGroupOrderFor(files)
	if len(order) == 0 {
		return nil
	}
	groupPaths := map[string][]string{}
	for _, group := range order {
		var paths []string
		for _, name := range files[group] {
			paths = append(paths, filepath.Join(motionDir, group, name))
		}
		if len(paths) == 0 {
			continue
		}
		groupPaths[group] = paths
		if err := makeContactSheet(paths, filepath.Join(motionDir, group+"-contact-sheet.png"), 4, 420); err != nil {
			return err
		}
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		*warnings = append(*warnings, "ffmpeg not found; motion mp4 files were not generated (contact sheets and frames remain).")
		return nil
	}
	encodeMP4 := func(name string, frames []string, outPath string) error {
		if len(frames) < 2 {
			return nil
		}
		listPath := filepath.Join(motionDir, name+"-frames.txt")
		var b strings.Builder
		for _, p := range frames {
			abs, _ := filepath.Abs(p)
			fmt.Fprintf(&b, "file '%s'\nduration 0.166667\n", strings.ReplaceAll(abs, "'", "'\\''"))
		}
		if len(frames) > 0 {
			abs, _ := filepath.Abs(frames[len(frames)-1])
			fmt.Fprintf(&b, "file '%s'\n", strings.ReplaceAll(abs, "'", "'\\''"))
		}
		if err := os.WriteFile(listPath, []byte(b.String()), 0o644); err != nil {
			return err
		}
		defer os.Remove(listPath)
		args := []string{"-y", "-loglevel", "error", "-f", "concat", "-safe", "0", "-i", listPath,
			"-vf", "scale=1440:-2", "-pix_fmt", "yuv420p", outPath}
		cmd := exec.CommandContext(ctx, ffmpeg, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			*warnings = append(*warnings, fmt.Sprintf("ffmpeg %s failed: %v: %s", name, err, strings.TrimSpace(string(out))))
		}
		return nil
	}
	for _, group := range order {
		paths := groupPaths[group]
		if len(paths) == 0 {
			continue
		}
		if err := encodeMP4(group, paths, filepath.Join(motionDir, group+".mp4")); err != nil {
			return err
		}
	}
	return nil
}

func writePixelMetrics(r *Recipe, outDir string) error {
	logPath := pathOut(outDir, "logs", "pixel-metrics.log")
	type metricTask struct {
		header string
		label  string
		a, c   string
	}
	var tasks []metricTask
	firstLayer := true
	for _, sceneKey := range r.LayerScenes {
		scene, _ := r.scene(sceneKey)
		stagePaths := map[string]string{}
		for _, lv := range r.LayerVariants {
			stagePaths[lv.Label] = pathOut(outDir, "stages", "layers", lv.Dir, scene.Name+".png")
		}
		hdr := ""
		if firstLayer {
			hdr = "--- candidate layer ablation (same code/phase) ---"
			firstLayer = false
		}
		tasks = append(tasks,
			metricTask{header: hdr, label: fmt.Sprintf("%s only-contact -> contact+shade", sceneKey), a: stagePaths["contact"], c: stagePaths["contact-shade"]},
			metricTask{label: fmt.Sprintf("%s contact+shade -> all (+dir)", sceneKey), a: stagePaths["contact-shade"], c: stagePaths["all"]},
			metricTask{label: fmt.Sprintf("%s before(0.1.5) -> all(candidate)", sceneKey), a: pathOut(outDir, "before", scene.Name+".png"), c: stagePaths["all"]},
		)
	}
	firstTime := true
	for _, s := range r.Scenes {
		for _, t := range r.Times {
			name := sceneTimeFileName(s.Name, t.Label)
			hdr := ""
			if firstTime {
				hdr = "--- five-time matrix before->after (all layers) ---"
				firstTime = false
			}
			tasks = append(tasks, metricTask{header: hdr, label: fmt.Sprintf("%s %s", s.Key, t.Label), a: pathOut(outDir, "before", name), c: pathOut(outDir, "after", name)})
		}
	}
	firstExtra := true
	for _, ex := range r.ExtraScenes {
		if ex.CandidateOnly {
			continue
		}
		hdr := ""
		if firstExtra {
			hdr = "--- " + r.Version + " extra scenes before->after ---"
			firstExtra = false
		}
		name := ex.Name + ".png"
		if hasFile(pathOut(outDir, "before", name)) && hasFile(pathOut(outDir, "after", name)) {
			tasks = append(tasks, metricTask{header: hdr, label: ex.Name, a: pathOut(outDir, "before", name), c: pathOut(outDir, "after", name)})
		}
	}
	firstPreset := true
	for _, p := range r.Presets {
		name := "preset-" + p.Key + ".png"
		hdr := ""
		if firstPreset {
			hdr = "--- presets before->after ---"
			firstPreset = false
		}
		tasks = append(tasks, metricTask{header: hdr, label: "preset-" + p.Key, a: pathOut(outDir, "before", name), c: pathOut(outDir, "after", name)})
	}
	lines := make([]string, len(tasks))
	err := parallelDo(len(tasks), 4, func(i int) error {
		t := tasks[i]
		var lb strings.Builder
		writeMetricPair(&lb, t.label, t.a, t.c)
		lines[i] = lb.String()
		return nil
	})
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("Pixel metrics (physical PNG, RGB 0..255; mean_abs = mean absolute channel delta / 255)\n")
	b.WriteString("NOTE: before/after and all stage shots share the same settled animation phase (elapsed=11.9900s) when the fixture reports it.\n")
	for i, t := range tasks {
		if t.header != "" {
			b.WriteString(t.header)
			b.WriteByte('\n')
		}
		b.WriteString(lines[i])
	}
	return os.WriteFile(logPath, []byte(b.String()), 0o644)
}

func writeMetricPair(b *strings.Builder, label, a, c string) {
	m, err := pixelDiffMetrics(a, c)
	if err != nil {
		fmt.Fprintf(b, "%s: ERROR %v\n", label, err)
		return
	}
	fmt.Fprintf(b, "%s: mean_abs=%.3f/255 changed_px=%d (%.2f%%) darker(>2)=%d brighter(>2)=%d mean_lum_delta_on_changed=%.2f\n",
		label, m.MeanAbs, m.Changed, m.NonzeroPct, m.Darker, m.Brighter, m.MeanLum)
}

// validateComposeInputs checks every file referenced by composed sheets/crops
// exists before generating outputs, so compose fails with a clear path list.
func validateComposeInputs(r *Recipe, outDir string) error {
	var need []string
	for _, s := range r.Scenes {
		for _, t := range r.Times {
			name := sceneTimeFileName(s.Name, t.Label)
			need = append(need, pathOut(outDir, "before", name), pathOut(outDir, "after", name))
		}
	}
	for _, p := range r.Presets {
		name := "preset-" + p.Key + ".png"
		need = append(need, pathOut(outDir, "before", name), pathOut(outDir, "after", name))
	}
	for _, lv := range r.LayerVariants {
		for _, sceneKey := range r.LayerScenes {
			scene, _ := r.scene(sceneKey)
			need = append(need, pathOut(outDir, "stages", "layers", lv.Dir, scene.Name+".png"))
		}
	}
	for _, sv := range r.SeasonVariants {
		for _, sceneKey := range r.SeasonScenes {
			scene, _ := r.scene(sceneKey)
			need = append(need, pathOut(outDir, "stages", "l3", "season", sv.Dir, scene.Name+".png"))
		}
	}
	for _, lc := range r.LayerCrops {
		scene, _ := r.scene(lc.Scene)
		need = append(need, pathOut(outDir, "before", scene.Name+".png"))
		for _, lv := range r.LayerVariants {
			need = append(need, pathOut(outDir, "stages", "layers", lv.Dir, scene.Name+".png"))
		}
	}
	for _, ex := range r.ExtraScenes {
		name := ex.Name + ".png"
		if !ex.CandidateOnly {
			need = append(need, pathOut(outDir, "before", name))
		}
		need = append(need, pathOut(outDir, "after", name))
	}
	motionDir := pathOut(outDir, "motion-shadow")
	for _, group := range motionGroupOrderFor(motionFilesFor(r)) {
		for _, name := range motionFilesFor(r)[group] {
			need = append(need, filepath.Join(motionDir, group, name))
		}
	}
	sort.Strings(need)
	return requireFiles(need...)
}

func composeAll(ctx context.Context, r *Recipe, repoDir, outDir, cacheDir string) error {
	if err := validateComposeInputs(r, outDir); err != nil {
		return err
	}
	bin, err := buildArtCompare(ctx, repoDir, cacheDir)
	if err != nil {
		return err
	}
	if err := generateCrops(r, outDir); err != nil {
		return err
	}
	if err := generateCompareSheets(ctx, r, outDir, bin); err != nil {
		return err
	}
	var warnings []string
	if err := generateMotionSheetsAndVideo(ctx, r, outDir, &warnings); err != nil {
		return err
	}
	if err := writePixelMetrics(r, outDir); err != nil {
		return err
	}
	warnPath := pathOut(outDir, "logs", "compose-warnings.log")
	if len(warnings) > 0 {
		_ = os.WriteFile(warnPath, []byte(strings.Join(warnings, "\n")+"\n"), 0o644)
		for _, w := range warnings {
			fmt.Fprintf(os.Stderr, "[warn] %s\n", w)
		}
	} else {
		_ = os.Remove(warnPath)
	}
	return nil
}
