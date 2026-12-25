package main

import (
	"archive/tar"
	"compress/gzip"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecipeLoad0126(t *testing.T) {
	r, patch, err := loadRecipe("0.1.6")
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "0.1.6" || r.Output != "0.1.6-2" || r.BaseRef != "5cfd250" {
		t.Fatalf("unexpected recipe identity: %+v", r)
	}
	if len(r.Scenes) != 5 || len(r.Presets) != 2 || len(r.Times) != 5 {
		t.Fatalf("unexpected scene/preset/time counts: %d/%d/%d", len(r.Scenes), len(r.Presets), len(r.Times))
	}
	if len(patch) == 0 || !strings.Contains(string(patch), "perf_frame.go") {
		t.Fatalf("embedded baseline patch missing perf fixture: %d bytes", len(patch))
	}
}

func TestJobGenerationCountsAndPaths(t *testing.T) {
	r, _, err := loadRecipe("0.1.6")
	if err != nil {
		t.Fatal(err)
	}
	out := "/tmp/out"
	scenes := buildSceneJobs(r, "/cand", "/base", out)
	if len(scenes) != 54 {
		t.Fatalf("scene jobs = %d, want 54", len(scenes))
	}
	seenAfter1005 := false
	seenBefore1730 := false
	for _, j := range scenes {
		if len(j.Outputs) != 1 || j.LogRel == "" {
			t.Fatalf("job %s missing outputs/log", j.ID)
		}
		for _, o := range j.Outputs {
			if j.Side == "base" && !strings.HasPrefix(o, "before/") {
				t.Fatalf("base output %s not under before/", o)
			}
			if j.Side == "candidate" && !strings.HasPrefix(o, "after/") {
				t.Fatalf("candidate output %s not under after/", o)
			}
			if j.Side == "candidate" && o == "after/art-yard.png" {
				seenAfter1005 = true
			}
			if j.Side == "base" && o == "before/art-bank-1730.png" {
				seenBefore1730 = true
			}
		}
		if j.Side == "base" && j.TestName == "TestArtRenders" && j.Env["VALLEYHAVEN_ART_TIME"] == "" {
			t.Fatalf("base art job %s missing VALLEYHAVEN_ART_TIME", j.ID)
		}
	}
	if !seenAfter1005 || !seenBefore1730 {
		t.Fatalf("expected standard 1005 and suffixed 1730 outputs missing")
	}
	layers := buildLayerJobs(r, "/cand", out)
	if len(layers) != 12 {
		t.Fatalf("layer jobs = %d, want 12", len(layers))
	}
	for _, j := range layers {
		if !strings.HasPrefix(j.Outputs[0], "stages/layers/") {
			t.Fatalf("unexpected layer output %s", j.Outputs[0])
		}
	}
	season := buildSeasonJobs(r, "/cand", out)
	if len(season) != 4 {
		t.Fatalf("season jobs = %d, want 4", len(season))
	}
	align := alignmentJobs(r, "/cand", "/tmp/tmp-pass")
	if len(align) != 27 {
		t.Fatalf("align jobs = %d, want 27", len(align))
	}
	for _, j := range align {
		if j.Cacheable || j.Section != "align" {
			t.Fatalf("align job %s must be non-cacheable align", j.ID)
		}
	}
	groups := buildMotionGroupJobs(r, "/cand", out, false)
	if len(groups) != 3 || groups[0].ID != "motion-shadow-clear" || groups[2].ID != "motion-shadow-clock" {
		t.Fatalf("motion group jobs = %+v", groups)
	}
	if len(groups[0].Outputs) != 3 || len(groups[1].Outputs) != 13 || len(groups[2].Outputs) != 21 {
		t.Fatalf("motion group output counts = %d/%d/%d, want 3/13/21", len(groups[0].Outputs), len(groups[1].Outputs), len(groups[2].Outputs))
	}
	if groups[1].Env["VALLEYHAVEN_MOTION_GROUP"] != "orbit" {
		t.Fatalf("motion group env = %v", groups[1].Env)
	}
	motion := buildMotionJob(r, "/cand", out)
	if len(motion.Outputs) != 37 {
		t.Fatalf("motion outputs = %d, want 37", len(motion.Outputs))
	}
	if motion.Outputs[0] != "motion-shadow/clear/01-before.png" ||
		motion.Outputs[3] != "motion-shadow/orbit/orbit-00.png" ||
		motion.Outputs[len(motion.Outputs)-1] != "motion-shadow/clock/clock-20-1800.png" {
		t.Fatalf("unexpected motion frame ordering: %v / %v", motion.Outputs[:4], motion.Outputs[len(motion.Outputs)-1])
	}
}

func TestFilteredEnvDropsHostValleyhaven(t *testing.T) {
	t.Setenv("VALLEYHAVEN_ART", "hostile")
	t.Setenv("VALLEYHAVEN_SHADOW_LAYERS", "hostile-layers")
	t.Setenv("VALLEYHAVEN_ART_SEASON", "3")
	env := filteredEnv(map[string]string{"VALLEYHAVEN_ART": "yard", "VALLEYHAVEN_SEED": "427"})
	var found []string
	for _, kv := range env {
		if strings.HasPrefix(kv, "VALLEYHAVEN_") {
			found = append(found, kv)
		}
	}
	if len(found) != 2 {
		t.Fatalf("filtered env left host overrides or lost overrides: %v", found)
	}
	joined := strings.Join(found, ",")
	if !strings.Contains(joined, "VALLEYHAVEN_ART=yard") || !strings.Contains(joined, "VALLEYHAVEN_SEED=427") {
		t.Fatalf("overrides not injected: %v", found)
	}
	if strings.Contains(joined, "hostile") {
		t.Fatalf("host override leaked: %v", found)
	}
}

func TestCacheKeyStablePathIndependentAndContentSensitive(t *testing.T) {
	r, _, _ := loadRecipe("0.1.6")
	j1 := buildSceneJobs(r, "/cand", "/base", "/tmp/out-a")[0]
	j2 := j1
	j2.Env = cloneEnv(j1.Env)
	j2.Env["VALLEYHAVEN_SHOT"] = strings.Replace(j1.Env["VALLEYHAVEN_SHOT"], "/tmp/out-a", "/tmp/out-b", 1)
	j2.Workdir = "/other-worktree"
	k1 := jobCacheKey(j1, "plat", "side")
	k2 := jobCacheKey(j2, "plat", "side")
	if k1 != k2 {
		t.Fatalf("cache key changed with output dir/workdir: %s != %s", k1, k2)
	}
	j3 := j1
	j3.Env = cloneEnv(j1.Env)
	j3.Env["VALLEYHAVEN_SHADOW_LAYERS"] = "contact"
	if jobCacheKey(j3, "plat", "side") == k1 {
		t.Fatalf("cache key did not change with layers env")
	}
	if jobCacheKey(j1, "plat", "other-side") == k1 {
		t.Fatalf("cache key did not change with side fingerprint")
	}
	if jobCacheKey(j1, "other-platform", "side") == k1 {
		t.Fatalf("cache key did not change with platform fingerprint")
	}
}

func makeTestPNG(path string, w, h int, edgeBlack bool) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{uint8((x * 7) % 255), uint8((y * 11) % 255), uint8((x + y) % 255), 255}
			if edgeBlack && (x < 8 || y < 8 || x >= w-8 || y >= h-8) {
				c = color.RGBA{0, 0, 0, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return encodePNG(path, img)
}

func TestCheckPNGValidation(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.png")
	if err := makeTestPNG(good, 1200, 700, false); err != nil {
		t.Fatal(err)
	}
	if err := checkPNG(good, 1200, 700); err != nil {
		t.Fatalf("valid png rejected: %v", err)
	}
	if err := checkPNG(good, 1280, 720); err == nil || !strings.Contains(err.Error(), "size") {
		t.Fatalf("wrong size error = %v", err)
	}
	bad := filepath.Join(dir, "bad.png")
	if err := makeTestPNG(bad, 1200, 700, true); err != nil {
		t.Fatal(err)
	}
	if err := checkPNG(bad, 1200, 700); err == nil || !strings.Contains(err.Error(), "black") {
		t.Fatalf("black border not rejected: %v", err)
	}
	// A flat image must fail the world-variety guard.
	flat := filepath.Join(dir, "flat.png")
	img := image.NewRGBA(image.Rect(0, 0, 1200, 700))
	for i := range img.Pix {
		img.Pix[i] = 120
	}
	if err := encodePNG(flat, img); err != nil {
		t.Fatal(err)
	}
	if err := checkPNG(flat, 1200, 700); err == nil || !strings.Contains(err.Error(), "blank") {
		t.Fatalf("flat image not rejected: %v", err)
	}
}

func TestCropRectAndCropSave(t *testing.T) {
	r := cropRect(2880, 1800, [4]float64{28, 38, 52, 72})
	if r.Min.X != 806 || r.Min.Y != 684 || r.Max.X != 1498 || r.Max.Y != 1296 {
		t.Fatalf("crop rect = %v", r)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	if err := makeTestPNG(src, 1200, 700, false); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "crop.png")
	if err := cropAndSave(src, dst, [4]float64{25, 25, 75, 75}); err != nil {
		t.Fatal(err)
	}
	img, err := loadPNG(dst)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 600 || img.Bounds().Dy() != 350 {
		t.Fatalf("crop size = %v, want 600x350", img.Bounds().Size())
	}
}

func TestTarExclusionRules(t *testing.T) {
	cases := map[string]bool{
		"motion-shadow/orbit/orbit-00.png":      true,
		"motion-shadow/clock/clock-00-0800.png": true,
		"motion-shadow/clear/01-before.png":     true,
		"motion-shadow/orbit-contact-sheet.png": false,
		"motion-shadow/orbit.mp4":               false,
		"compare/overview.png":                  false,
		"logs/motion-shadow.log":                false,
		"after/art-yard.png":                    false,
	}
	for rel, want := range cases {
		if got := shouldExcludeTarForVersion(rel, "0.1.6"); got != want {
			t.Errorf("shouldExcludeTar(%q)=%v want %v", rel, got, want)
		}
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "r01")
	for _, rel := range []string{"manifest.md", "logs/motion-shadow.log", "motion-shadow/orbit/orbit-00.png", "motion-shadow/orbit-contact-sheet.png"} {
		p := filepath.Join(out, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("x"), 0o644)
	}
	tarPath, err := writeTarSection(out, "0.1.6")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	names := map[string]bool{}
	for {
		hdr, err := tr.Next()
		if err != nil {
			break
		}
		names[hdr.Name] = true
	}
	if names["r01/motion-shadow/orbit/orbit-00.png"] {
		t.Fatalf("motion full frame was not excluded: %v", names)
	}
	if !names["r01/manifest.md"] || !names["r01/motion-shadow/orbit-contact-sheet.png"] || !names["r01/logs/tar-exclusions.log"] {
		t.Fatalf("tar missing expected entries: %v", names)
	}
}

func TestGuardOutputProtectionAndResume(t *testing.T) {
	repo := t.TempDir()
	protected := filepath.Join(repo, ".shots", "art", "0.1.6", "r01")
	if err := guardOutput(repo, protected, true); err == nil || !strings.Contains(err.Error(), "protected") {
		t.Fatalf("protected path not rejected: %v", err)
	}
	review := filepath.Join(repo, ".shots", "art", "0.1.6", "review-r01")
	if err := guardOutput(repo, review, true); err == nil {
		t.Fatalf("review path not rejected")
	}
	other := filepath.Join(repo, ".shots", "art", "0.1.6-2", "r01")
	_ = os.MkdirAll(other, 0o755)
	_ = os.WriteFile(filepath.Join(other, "stray.txt"), []byte("x"), 0o644)
	if err := guardOutput(repo, other, false); err == nil {
		t.Fatalf("non-empty dir without run-summary must require -force-overwrite")
	}
	if err := guardOutput(repo, other, true); err != nil {
		t.Fatalf("force-overwrite rejected: %v", err)
	}
	_ = os.MkdirAll(filepath.Join(other, "logs"), 0o755)
	_ = os.WriteFile(filepath.Join(other, "logs", "run-summary.json"), []byte("{}"), 0o644)
	if err := guardOutput(repo, other, false); err != nil {
		t.Fatalf("resume dir with run-summary rejected: %v", err)
	}
}

func TestParsersForManifest(t *testing.T) {
	line := `2026/12/24 21:44:34 PERF scene=forest round=1 layers=all samples=720 mean=8.403ms p50=8.336ms p95=11.799ms max=21.316ms gen_median=148.49ms`
	p, ok := parsePerfLineForTest(line)
	if !ok || p.Scene != "forest" || p.Layers != "all" || p.Samples != 720 || p.P50 != 8.336 || p.P95 != 11.799 {
		t.Fatalf("parsePerfLog = %+v ok=%v", p, ok)
	}
	artLog := `2026/12/24 21:25:14 art shot: name=art-yard seed=427 season=4 time=0.4201 playing=false sun=(az=136.6,el=49.0) layers=contact,shade,dir degrade=none cam=(-5.50,19.50,30.00,-0.62,0.72) elapsed=11.9900s`
	st := parseArtLogState(artLog)
	if st["seed"] != "427" || st["season"] != "4" || st["cam"] != "-5.50,19.50,30.00,-0.62,0.72" || st["elapsed"] != "11.9900s" || st["layers"] != "contact,shade,dir" {
		t.Fatalf("parseArtLogState = %v", st)
	}
	pass, fail, skip := parseGoTestStats("ok  \tvalleyhaven/internal/build\t0.1s\n--- PASS: TestA\n--- FAIL: TestB\n--- SKIP: TestC\n")
	if pass != 2 || fail != 1 || skip != 1 {
		t.Fatalf("parseGoTestStats = %d/%d/%d", pass, fail, skip)
	}
	// NSGo target summary lines must not leave the manifest stats at 0/0/0.
	pass, fail, skip = parseGoTestStats("  ✓ TestA (0s)\n  - TestB (0s)\n  131 passed, 0 failed, 7 skipped\n")
	if pass != 131 || fail != 0 || skip != 7 {
		t.Fatalf("parseGoTestStats(nsgo summary) = %d/%d/%d", pass, fail, skip)
	}
}

func TestManifestMarksMissingSections(t *testing.T) {
	r, _, _ := loadRecipe("0.1.6")
	out := t.TempDir()
	summary := &RunSummary{Recipe: r.Version, Out: out, Sections: map[string]SectionInfo{}}
	info := BuildInfo{RepoPath: "/tmp/repo", Head: "abc", CandidateFP: "fp", BaseRef: r.BaseRef, BaseFull: "base", BasePatchHash: "hash", PlatformFP: "macOS"}
	if err := writeManifest(r, out, info, summary); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "manifest.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "未运行") || !strings.Contains(s, "未生成") {
		t.Fatalf("manifest did not mark missing sections/artifacts:\n%s", s)
	}
	if strings.Contains(s, "| scenes | ok |") {
		t.Fatalf("manifest fabricated a scene result")
	}
}

func TestParseSectionsAndForce(t *testing.T) {
	r, _, _ := loadRecipe("0.1.6")
	if got, err := parseSections("all", r); err != nil || len(got) != len(r.allSections()) {
		t.Fatalf("all sections = %v err=%v", got, err)
	}
	if got, err := parseSections("scenes,scenes,compose", r); err != nil || len(got) != 2 {
		t.Fatalf("dedup sections = %v err=%v", got, err)
	}
	if _, err := parseSections("bogus", r); err == nil {
		t.Fatalf("bogus section accepted")
	}
	f, err := parseForce("all", r)
	if err != nil || !f["scenes"] || !f["tar"] {
		t.Fatalf("force all = %v err=%v", f, err)
	}
	f, err = parseForce("layers,manifest", r)
	if err != nil || !f["layers"] || f["scenes"] {
		t.Fatalf("force list = %v err=%v", f, err)
	}
	if _, err := parseForce("nope", r); err == nil {
		t.Fatalf("unknown force section accepted")
	}
}

func TestRecipeLoad017AndExtraJobs(t *testing.T) {
	r, patch, err := loadRecipe("0.1.7")
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "0.1.7" || r.BaseRef != "22d7d18" {
		t.Fatalf("unexpected 0.1.7 recipe identity: %+v", r)
	}
	if len(r.ExtraScenes) != 21 || len(patch) == 0 || !strings.Contains(string(patch), "art_017_test.go") {
		t.Fatalf("0.1.7 recipe extra scenes/patch missing: scenes=%d patch=%d", len(r.ExtraScenes), len(patch))
	}
	out := "/tmp/out"
	scenes := buildSceneJobs(r, "/cand", "/base", out)
	if len(scenes) != 94 {
		t.Fatalf("0.1.7 scene jobs = %d, want 94", len(scenes))
	}
	before, after := 0, 0
	for _, j := range scenes {
		if _, ok := j.Env["VALLEYHAVEN_ART017"]; ok {
			if j.TestName != "TestArt017Scenes" {
				t.Fatalf("extra scene %s has test %s", j.ID, j.TestName)
			}
		}
		if strings.HasPrefix(j.Outputs[0], "before/") {
			before++
		}
		if strings.HasPrefix(j.Outputs[0], "after/") {
			after++
		}
	}
	if before != 46 || after != 48 {
		t.Fatalf("0.1.7 before/after = %d/%d, want 46/48", before, after)
	}
	align := alignmentJobs(r, "/cand", "/tmp/tmp-pass")
	if len(align) != 46 {
		t.Fatalf("0.1.7 align jobs = %d, want 46", len(align))
	}
	groups := buildMotionGroupJobs(r, "/cand", out, false)
	if len(groups) != 4 {
		t.Fatalf("0.1.7 motion groups = %d, want 4", len(groups))
	}
}

func TestCheckPNGAcceptsBackingScaleHalfSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "half.png")
	if err := makeTestPNG(path, 1440, 900, false); err != nil {
		t.Fatal(err)
	}
	if err := checkPNG(path, 2880, 1800); err != nil {
		t.Fatalf("1x backing-scale PNG rejected for 2x recipe dimensions: %v", err)
	}
	if err := checkPNG(path, 2800, 1800); err == nil {
		t.Fatal("unrelated size accepted as half-scale match")
	}
}

func TestRecipeLoad018AndExtraJobs(t *testing.T) {
	r, patch, err := loadRecipe("0.1.8")
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "0.1.8" || r.BaseRef != "a01561b" {
		t.Fatalf("unexpected 0.1.8 recipe identity: %+v", r)
	}
	if len(r.ExtraScenes) != 30 || len(patch) == 0 || !strings.Contains(string(patch), "art_018_test.go") {
		t.Fatalf("0.1.8 recipe extra scenes/patch missing: scenes=%d patch=%d", len(r.ExtraScenes), len(patch))
	}
	if r.MetricsTest != "TestArt018Metrics" || r.MetricsLog != "art018-metrics.log" || r.ExtraSceneTest != "TestArt018Scenes" || r.ExtraSceneEnv != "VALLEYHAVEN_ART018" {
		t.Fatalf("0.1.8 recipe fixture hooks wrong: %+v", r)
	}
	out := "/tmp/out"
	scenes := buildSceneJobs(r, "/cand", "/base", out)
	if len(scenes) != 102 {
		t.Fatalf("0.1.8 scene jobs = %d, want 102", len(scenes))
	}
	before, after, extraBase, extraAfter := 0, 0, 0, 0
	for _, j := range scenes {
		if ex, ok := j.Env["VALLEYHAVEN_ART018"]; ok {
			if j.TestName != "TestArt018Scenes" {
				t.Fatalf("extra scene %s has test %s", j.ID, j.TestName)
			}
			if j.Side == "base" {
				extraBase++
			} else {
				extraAfter++
			}
			_ = ex
		}
		if strings.HasPrefix(j.Outputs[0], "before/") {
			before++
		}
		if strings.HasPrefix(j.Outputs[0], "after/") {
			after++
		}
	}
	if before != 45 || after != 57 || extraBase != 18 || extraAfter != 30 {
		t.Fatalf("0.1.8 before/after extras = %d/%d (%d/%d), want 45/57 (18/30)", before, after, extraBase, extraAfter)
	}
	align := alignmentJobs(r, "/cand", "/tmp/tmp-pass")
	if len(align) != 45 {
		t.Fatalf("0.1.8 align jobs = %d, want 45", len(align))
	}
	groups := buildMotionGroupJobs(r, "/cand", out, false)
	if len(groups) != 4 {
		t.Fatalf("0.1.8 motion groups = %d, want 4", len(groups))
	}
}
