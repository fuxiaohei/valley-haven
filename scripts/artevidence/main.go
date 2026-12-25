package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type options struct {
	recipeName     string
	out            string
	sections       string
	workers        int
	cacheDir       string
	noCache        bool
	force          string
	forceOverwrite bool
	cacheMotion    bool
	motionWorkers  int
}

func main() {
	if err := runCLI(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "artevidence: %v\n", err)
		os.Exit(1)
	}
}

func runCLI(args []string, stderr io.Writer) error {
	fs := flag.NewFlagSet("artevidence", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opt options
	fs.StringVar(&opt.recipeName, "recipe", "0.1.6", "recipe name under scripts/artevidence/recipes (without .json)")
	fs.StringVar(&opt.out, "out", "", "output evidence directory (default .shots/art/<recipe.output>/r01)")
	fs.StringVar(&opt.sections, "sections", "all", "comma-separated sections or all")
	fs.IntVar(&opt.workers, "workers", 3, "static screenshot worker count (1-4)")
	fs.StringVar(&opt.cacheDir, "cache-dir", "", "content cache dir (default <out parent>/.cache)")
	fs.BoolVar(&opt.noCache, "no-cache", false, "disable content cache")
	fs.StringVar(&opt.force, "force", "", "comma-separated sections to force-rerun, or all")
	fs.BoolVar(&opt.forceOverwrite, "force-overwrite", false, "allow reusing a non-empty output directory without a prior run-summary.json")
	fs.BoolVar(&opt.cacheMotion, "cache-motion", false, "explicitly cache motion frames (default off)")
	fs.IntVar(&opt.motionWorkers, "motion-workers", 1, "parallel motion group processes (default 1: GUI readback groups must not overlap windows)")
	// Allow the common "-force" (boolean-style) spelling to mean force all
	// sections while keeping "-force scenes,layers" supported.
	var normArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-force" || a == "--force" {
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				normArgs = append(normArgs, "-force=all")
				continue
			}
			normArgs = append(normArgs, a)
			continue
		}
		normArgs = append(normArgs, a)
	}
	if err := fs.Parse(normArgs); err != nil {
		return err
	}
	if opt.workers < 1 || opt.workers > 4 {
		return fmt.Errorf("-workers must be 1..4, got %d", opt.workers)
	}
	if opt.motionWorkers < 1 || opt.motionWorkers > 3 {
		return fmt.Errorf("-motion-workers must be 1..3, got %d", opt.motionWorkers)
	}
	repo, err := gitTopLevel()
	if err != nil {
		return err
	}
	r, patchBytes, err := loadRecipe(opt.recipeName)
	if err != nil {
		return err
	}
	out := opt.out
	if out == "" {
		out = filepath.Join(".shots", "art", r.Output, "r01")
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(repo, out)
	}
	out = filepath.Clean(out)
	if err := guardOutput(repo, out, opt.forceOverwrite); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "logs"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "baseline-fixture.patch"), patchBytes, 0o644); err != nil {
		return err
	}
	_ = writeCandidatePatch(repo, filepath.Join(out, "candidate.patch"))

	secs, err := parseSections(opt.sections, r)
	if err != nil {
		return err
	}
	forceSet, err := parseForce(opt.force, r)
	if err != nil {
		return err
	}
	cacheDir := opt.cacheDir
	if cacheDir == "" {
		cacheDir = filepath.Join(filepath.Dir(out), ".cache")
	} else if !filepath.IsAbs(cacheDir) {
		cacheDir = filepath.Join(repo, cacheDir)
	}
	parent := filepath.Dir(out)
	summary := loadRunSummary(filepath.Join(out, "logs", "run-summary.json"), r.Version, out)
	saveSummary := func() {
		_ = summary.save(filepath.Join(out, "logs", "run-summary.json"))
	}

	platformFP := platformFingerprint()
	candFP, err := candidateFingerprint(repo)
	if err != nil {
		return err
	}
	baseFP, err := baselineFingerprint(repo, r.BaseRef, patchBytes)
	if err != nil {
		return err
	}
	head, _ := gitOut(repo, "rev-parse", "--short", "HEAD")
	baseFull, _ := gitOut(repo, "rev-parse", r.BaseRef)
	info := BuildInfo{
		RepoDir: repo, RepoPath: repo, Head: strings.TrimSpace(head),
		CandidateFP: candFP, BaseRef: r.BaseRef, BaseFull: strings.TrimSpace(baseFull),
		BasePatchHash: sha256Bytes(patchBytes), PatchBytes: patchBytes, PlatformFP: platformFP,
	}

	needBase := false
	for _, s := range secs {
		if s == "scenes" || s == "perf" || s == "digest" {
			needBase = true
		}
	}
	var baseDir string
	if needBase {
		cleanup, err := prepareBaseWorktree(repo, r, filepath.Join(out, "baseline-fixture.patch"), &baseDir)
		if err != nil {
			return fmt.Errorf("prepare baseline worktree: %w", err)
		}
		defer cleanup()
	}

	var cache *Cache
	if !opt.noCache {
		cache = newCache(cacheDir)
	}
	cacheOn := !opt.noCache
	lockPath := filepath.Join(parent, ".artevidence-gpu.lock")
	ctx := context.Background()
	var failed []string
	runStart := time.Now()
	ranCPU := map[string]bool{}
	ranStatic := map[string]bool{}

	for _, secName := range secs {
		if ranCPU[secName] || ranStatic[secName] {
			continue
		}
		force := forceSet[secName]
		secStart := time.Now()
		hitsBefore, missBefore := 0, 0
		if cache != nil {
			hitsBefore, missBefore = cache.Hits, cache.Misses
		}
		secInfo := SectionInfo{Status: "ok", UpdatedAt: time.Now().Format(time.RFC3339)}
		skipExisting := !force
		var secErr error
		// Static screenshot sections (scenes/layers/season) all share the
		// same native-window worker pool. Run every requested one in a single
		// pool instead of putting a barrier between sections so the GPU
		// workers never drain while another static queue is still pending.
		if secName == "scenes" || secName == "layers" || secName == "season" {
			var group []string
			for _, s2 := range secs {
				if (s2 == "scenes" || s2 == "layers" || s2 == "season") && !ranStatic[s2] {
					group = append(group, s2)
				}
			}
			if len(group) > 1 {
				groupStart := time.Now()
				var jobs []Job
				for _, gname := range group {
					var batch []Job
					switch gname {
					case "scenes":
						batch = buildSceneJobs(r, repo, baseDir, out)
					case "layers":
						batch = buildLayerJobs(r, repo, out)
					case "season":
						batch = buildSeasonJobs(r, repo, out)
					}
					for i := range batch {
						batch[i].Force = forceSet[gname]
					}
					jobs = append(jobs, batch...)
				}
				lock, lerr := acquireGPULock(lockPath, false)
				if lerr != nil {
					secErr = lerr
				} else {
					runner := &Runner{
						RepoDir: repo, OutDir: out, Cache: cache, CacheOn: cacheOn,
						PlatformFP: platformFP,
						SideFP:     map[string]string{"base": baseFP, "candidate": candFP},
						Workers:    opt.workers, Force: false,
					}
					results := runner.runJobs(ctx, jobs)
					lock.Release()
					byID := make(map[string]JobResult, len(results))
					for _, res := range results {
						byID[res.ID] = res
					}
					for _, gname := range group {
						ranStatic[gname] = true
						si := SectionInfo{Status: "ok", UpdatedAt: time.Now().Format(time.RFC3339)}
						var failedJobs []string
						var durSum time.Duration
						var jobCount int
						for _, j := range jobs {
							if j.Section != gname {
								continue
							}
							jobCount++
							res := byID[j.ID]
							durSum += res.Duration
							switch res.Status {
							case "cached":
								si.CacheHits++
							case "failed":
								si.CacheMisses++
								failedJobs = append(failedJobs, res.ID+": "+res.Error)
							default:
								si.CacheMisses++
							}
						}
						_ = jobCount
						si.DurationSeconds = durSum.Seconds() / float64(maxInt(opt.workers, 1))
						if len(failedJobs) > 0 {
							si.Status = "failed"
							si.FailedJobs = failedJobs
							si.Error = fmt.Sprintf("%s failed: %d job(s)", gname, len(failedJobs))
							failed = append(failed, gname)
							fmt.Fprintf(os.Stderr, "[section] %s FAILED (%.1fs): %s\n", gname, si.DurationSeconds, si.Error)
						} else {
							cacheNote := ""
							if si.CacheHits > 0 || si.CacheMisses > 0 {
								cacheNote = fmt.Sprintf(" cache hit=%d miss=%d", si.CacheHits, si.CacheMisses)
							}
							fmt.Fprintf(os.Stderr, "[section] %s ok (%.1fs)%s [combined static pool]\n", gname, si.DurationSeconds, cacheNote)
						}
						summary.Sections[gname] = si
					}
					groupElapsed := time.Since(groupStart).Seconds()
					fmt.Fprintf(os.Stderr, "[static-pool] %s total=%.1fs\n", strings.Join(group, "+"), groupElapsed)
					saveSummary()
					continue
				}
				// lock failure handled below with normal secErr path
				ranStatic[secName] = true
			}
		}
		// CPU-only sections (full tests/checks, determinism digest and the
		// compare/crop/metric compose pass) have no shared mutable state with
		// each other and do not use the GPU window readback path. Once their
		// prerequisites (the image/motion sections) are done, run all
		// requested ones concurrently instead of paying their sum serially.
		if secName == "tests" || secName == "digest" || secName == "compose" {
			var group []string
			for _, s2 := range secs {
				if (s2 == "tests" || s2 == "digest" || s2 == "compose") && !ranCPU[s2] {
					group = append(group, s2)
				}
			}
			depsOK := true
			for _, dep := range []string{"scenes", "layers", "season", "motion"} {
				requested := false
				for _, s2 := range secs {
					if s2 == dep {
						requested = true
					}
				}
				if requested {
					st := summary.Sections[dep].Status
					if st != "ok" && st != "skipped" {
						depsOK = false
					}
				}
			}
			if len(group) > 1 && depsOK {
				type cpuResult struct {
					name string
					si   SectionInfo
					err  error
				}
				results := make([]cpuResult, len(group))
				var wg sync.WaitGroup
				for gi, gname := range group {
					wg.Add(1)
					go func(gi int, gname string) {
						defer wg.Done()
						start := time.Now()
						si := SectionInfo{Status: "ok", UpdatedAt: time.Now().Format(time.RFC3339)}
						gforce := forceSet[gname]
						skip := false
						if !gforce {
							switch gname {
							case "tests":
								skip = testsComplete(pathOut(out, "logs", "tests-summary.json"))
							case "digest":
								skip = digestComplete(pathOut(out, "logs", "determinism-digest.log"))
							case "compose":
								skip = composeComplete(r, out)
							}
						}
						var gerr error
						if skip {
							si.Status = "skipped"
						} else {
							switch gname {
							case "tests":
								gerr = runTestsSection(ctx, repo, out, r)
							case "digest":
								gerr = runDigestSection(ctx, repo, baseDir, out, r.BaseRef, r.DigestAllowDiff)
							case "compose":
								gerr = composeAll(ctx, r, repo, out, cacheDir)
							}
							if gerr != nil {
								si.Status = "failed"
								si.Error = gerr.Error()
							}
						}
						si.DurationSeconds = time.Since(start).Seconds()
						results[gi] = cpuResult{name: gname, si: si, err: gerr}
					}(gi, gname)
				}
				wg.Wait()
				for _, res := range results {
					ranCPU[res.name] = true
					if res.si.Status == "skipped" {
						if prev, ok := summary.Sections[res.name]; ok {
							prev.UpdatedAt = res.si.UpdatedAt
							summary.Sections[res.name] = prev
						} else {
							summary.Sections[res.name] = res.si
						}
					} else {
						summary.Sections[res.name] = res.si
					}
					if res.err != nil {
						fmt.Fprintf(os.Stderr, "[section] %s FAILED (%.1fs): %v\n", res.name, res.si.DurationSeconds, res.err)
						failed = append(failed, res.name)
					} else {
						fmt.Fprintf(os.Stderr, "[section] %s %s (%.1fs)\n", res.name, res.si.Status, res.si.DurationSeconds)
					}
				}
				saveSummary()
				continue
			}
		}
		switch secName {
		case "scenes", "layers", "season":
			var jobs []Job
			switch secName {
			case "scenes":
				jobs = buildSceneJobs(r, repo, baseDir, out)
			case "layers":
				jobs = buildLayerJobs(r, repo, out)
			case "season":
				jobs = buildSeasonJobs(r, repo, out)
			}
			lock, lerr := acquireGPULock(lockPath, false)
			if lerr != nil {
				secErr = lerr
				break
			}
			runner := &Runner{
				RepoDir: repo, OutDir: out, Cache: cache, CacheOn: cacheOn,
				PlatformFP: platformFP,
				SideFP:     map[string]string{"base": baseFP, "candidate": candFP},
				Workers:    opt.workers, Force: force,
			}
			results := runner.runJobs(ctx, jobs)
			lock.Release()
			secInfo.CacheHits, secInfo.CacheMisses = diffCounts(cache, hitsBefore, missBefore)
			var failedJobs []string
			for _, res := range results {
				if res.Status == "failed" {
					failedJobs = append(failedJobs, res.ID+": "+res.Error)
				}
			}
			if len(failedJobs) > 0 {
				secInfo.Status = "failed"
				secInfo.FailedJobs = failedJobs
				secErr = fmt.Errorf("%s failed: %d job(s)", secName, len(failedJobs))
			}
		case "motion":
			job := buildMotionJob(r, repo, out)
			if opt.cacheMotion {
				job.Cacheable = true
			}
			if skipExisting && validExistingOutputs(job.Validate, out, job.Outputs, job.LogRel) {
				fmt.Fprintln(os.Stderr, "[skip] motion (existing valid motion frames + log)")
				secInfo.Status = "skipped"
				break
			}
			lock, lerr := acquireGPULock(lockPath, true)
			if lerr != nil {
				secErr = lerr
				break
			}
			var rejects, totalFrames int
			secInfo.CacheHits, secInfo.CacheMisses, rejects, totalFrames, secErr = runMotionSection(ctx, r, repo, out, opt.motionWorkers, cache, cacheOn && opt.cacheMotion, force, platformFP, candFP)
			lock.Release()
			if secErr == nil {
				fmt.Fprintf(os.Stderr, "[motion] groups=%d workers=%d frames=%d rejects=%d\n", len(motionGroupOrderFor(motionFilesFor(r))), opt.motionWorkers, totalFrames, rejects)
			}
			if secErr != nil {
				secInfo.Status = "failed"
			}
		case "perf":
			if skipExisting && perfSummaryComplete(pathOut(out, "logs", "perf-summary.json"), r) {
				fmt.Fprintln(os.Stderr, "[skip] perf (existing complete perf-summary.json)")
				secInfo.Status = "skipped"
				break
			}
			lock, lerr := acquireGPULock(lockPath, true)
			if lerr != nil {
				secErr = lerr
				break
			}
			secErr = runPerfSection(ctx, r, repo, baseDir, out, platformFP, func() {
				summary.Sections["perf"] = SectionInfo{Status: "running", UpdatedAt: time.Now().Format(time.RFC3339)}
				saveSummary()
			})
			lock.Release()
			if secErr != nil {
				secInfo.Status = "failed"
			}
		case "align":
			if skipExisting && alignLogComplete(pathOut(out, "logs", "two-pass-align.log")) {
				fmt.Fprintln(os.Stderr, "[skip] align (existing successful two-pass-align.log)")
				secInfo.Status = "skipped"
				break
			}
			lock, lerr := acquireGPULock(lockPath, false)
			if lerr != nil {
				secErr = lerr
				break
			}
			secErr = runAlignSection(ctx, r, repo, out, opt.workers, platformFP, candFP)
			lock.Release()
			if secErr != nil {
				secInfo.Status = "failed"
			}
		case "tests":
			if skipExisting && testsComplete(pathOut(out, "logs", "tests-summary.json")) {
				fmt.Fprintln(os.Stderr, "[skip] tests (existing successful tests-summary.json)")
				secInfo.Status = "skipped"
				break
			}
			secErr = runTestsSection(ctx, repo, out, r)
			if secErr != nil {
				secInfo.Status = "failed"
			}
		case "digest":
			if skipExisting && digestComplete(pathOut(out, "logs", "determinism-digest.log")) {
				fmt.Fprintln(os.Stderr, "[skip] digest (existing successful determinism-digest.log)")
				secInfo.Status = "skipped"
				break
			}
			secErr = runDigestSection(ctx, repo, baseDir, out, r.BaseRef, r.DigestAllowDiff)
			if secErr != nil {
				secInfo.Status = "failed"
			}
		case "compose":
			if skipExisting && composeComplete(r, out) {
				fmt.Fprintln(os.Stderr, "[skip] compose (existing compare sheets and crops)")
				secInfo.Status = "skipped"
				break
			}
			secErr = composeAll(ctx, r, repo, out, cacheDir)
			if secErr != nil {
				secInfo.Status = "failed"
			}
		case "manifest":
			sumCopy := summary
			if err := writeManifest(r, out, info, sumCopy); err != nil {
				secErr = err
				secInfo.Status = "failed"
				break
			}
		case "tar":
			hasFailed := false
			for name, si := range summary.Sections {
				// Ignore tar's own previous failure so a retry can recover
				// after the earlier failed sections have been rerun.
				if name != "tar" && si.Status == "failed" {
					hasFailed = true
					break
				}
			}
			if len(failed) > 0 || hasFailed {
				secErr = errors.New("tar skipped: previous/current section failure (fixed failure policy)")
				secInfo.Status = "failed"
				break
			}
			if !exists(pathOut(out, "manifest.md")) {
				secErr = errors.New("tar skipped: manifest.md has not been generated")
				secInfo.Status = "failed"
				break
			}
			_, secErr = writeTarSection(out, r.Version)
			if secErr != nil {
				secInfo.Status = "failed"
			}
		}
		secInfo.DurationSeconds = time.Since(secStart).Seconds()
		if secErr != nil {
			secInfo.Error = secErr.Error()
			if secInfo.Status == "ok" {
				secInfo.Status = "failed"
			}
		}
		// Preserve a previously successful non-cache section when skipping.
		if secInfo.Status == "skipped" {
			if prev, ok := summary.Sections[secName]; ok && (prev.Status == "ok" || prev.Status == "failed" || prev.Status == "skipped") {
				// keep previous status/results, but update check time
				prev.UpdatedAt = secInfo.UpdatedAt
				summary.Sections[secName] = prev
			} else {
				summary.Sections[secName] = secInfo
			}
		} else {
			summary.Sections[secName] = secInfo
		}
		saveSummary()
		if secErr != nil {
			fmt.Fprintf(os.Stderr, "[section] %s FAILED (%.1fs): %v\n", secName, secInfo.DurationSeconds, secErr)
			failed = append(failed, secName)
		} else {
			cacheNote := ""
			if secInfo.CacheHits > 0 || secInfo.CacheMisses > 0 {
				cacheNote = fmt.Sprintf(" cache hit=%d miss=%d", secInfo.CacheHits, secInfo.CacheMisses)
			}
			fmt.Fprintf(os.Stderr, "[section] %s %s (%.1fs)%s\n", secName, secInfo.Status, secInfo.DurationSeconds, cacheNote)
		}
		if secName == "manifest" && secErr == nil {
			// Rewrite once so manifest.md's section table shows its own successful run.
			if err := writeManifest(r, out, info, summary); err != nil {
				secInfo.Status = "failed"
				secInfo.Error = err.Error()
				summary.Sections["manifest"] = secInfo
				saveSummary()
				failed = append(failed, "manifest")
			}
		}
	}
	summary.TotalSec = time.Since(runStart).Seconds()
	saveSummary()
	// If tar archived a manifest written before tar's own status was recorded,
	// refresh both so the archived manifest does not show tar as "not run".
	if summary.Sections["manifest"].Status == "ok" && summary.Sections["tar"].Status == "ok" {
		if err := writeManifest(r, out, info, summary); err == nil {
			_, _ = writeTarSection(out, r.Version)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("failed sections: %s", strings.Join(failed, ", "))
	}
	return nil
}

func gitTopLevel() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not inside a git repository: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func guardOutput(repo, out string, forceOverwrite bool) error {
	protected := []string{
		filepath.Join(repo, ".shots", "art", "0.1.6", "r01"),
		filepath.Join(repo, ".shots", "art", "0.1.6", "review-r01"),
	}
	for _, p := range protected {
		p = filepath.Clean(p)
		if out == p || strings.HasPrefix(out, p+string(filepath.Separator)) {
			return fmt.Errorf("refusing to write protected evidence path %s", out)
		}
	}
	if out == filepath.Join(repo, ".shots", "art", "0.1.6", "r01.tar.gz") {
		return fmt.Errorf("refusing to overwrite protected archive")
	}
	if info, err := os.Stat(out); err == nil && info.IsDir() {
		entries, _ := os.ReadDir(out)
		if len(entries) > 0 && !forceOverwrite {
			if _, err := os.Stat(filepath.Join(out, "logs", "run-summary.json")); err != nil {
				return fmt.Errorf("output directory %s is non-empty and has no run-summary.json; pass -force-overwrite to reuse it", out)
			}
		}
	}
	return nil
}

func parseSections(spec string, r *Recipe) ([]string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" || spec == "all" {
		return r.allSections(), nil
	}
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(spec, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if !validSectionName(p) {
			return nil, fmt.Errorf("unknown section %q (want %s or all)", p, strings.Join(r.allSections(), ","))
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("-sections is empty")
	}
	return out, nil
}

func parseForce(spec string, r *Recipe) (map[string]bool, error) {
	out := map[string]bool{}
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return out, nil
	}
	if spec == "all" {
		for _, s := range r.allSections() {
			out[s] = true
		}
		return out, nil
	}
	for _, part := range strings.Split(spec, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if !validSectionName(p) {
			return nil, fmt.Errorf("unknown -force section %q", p)
		}
		out[p] = true
	}
	return out, nil
}

func prepareBaseWorktree(repo string, r *Recipe, patchPath string, baseDir *string) (func(), error) {
	dir, err := os.MkdirTemp("", "vh-artevidence-base-")
	if err != nil {
		return nil, err
	}
	// git worktree add wants a non-existing or empty dir.
	_ = os.Remove(dir)
	cmd := exec.Command("git", "-C", repo, "worktree", "add", "--detach", dir, r.BaseRef)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("worktree add: %v: %s", err, strings.TrimSpace(string(out)))
	}
	*baseDir = dir
	cmd = exec.Command("git", "-C", dir, "apply", patchPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		cleanup := func() { removeWorktree(repo, dir) }
		cleanup()
		return nil, fmt.Errorf("git apply %s: %v: %s", patchPath, err, strings.TrimSpace(string(out)))
	}
	cleanup := func() { removeWorktree(repo, dir) }
	return cleanup, nil
}

func removeWorktree(repo, dir string) {
	_ = exec.Command("git", "-C", repo, "worktree", "remove", "--force", dir).Run()
	_ = exec.Command("git", "-C", repo, "worktree", "prune").Run()
}

func diffCounts(c *Cache, hitsBefore, missBefore int) (int, int) {
	if c == nil {
		return 0, 0
	}
	return c.Hits - hitsBefore, c.Misses - missBefore
}

func validExistingOutputs(spec ValidateSpec, outDir string, outputs []string, logRel string) bool {
	for _, rel := range outputs {
		if !exists(filepath.Join(outDir, filepath.FromSlash(rel))) {
			return false
		}
	}
	if logRel != "" && !exists(filepath.Join(outDir, filepath.FromSlash(logRel))) {
		return false
	}
	return validateJobOutputs(spec, outDir, outputs, logRel) == nil
}

func perfSummaryComplete(path string, r *Recipe) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var s PerfSummary
	if json.Unmarshal(data, &s) != nil {
		return false
	}
	if len(s.Configs) != len(r.PerfConfigs)*len(r.PerfScenes) {
		return false
	}
	for _, cfg := range s.Configs {
		if len(cfg.Rows) != r.PerfRounds {
			return false
		}
		for _, row := range cfg.Rows {
			if row.ParseError != "" {
				return false
			}
		}
	}
	return true
}

func alignLogComplete(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "SUMMARY:") && !strings.Contains(s, "FAILURES:")
}

func testsComplete(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var s TestSummary
	return json.Unmarshal(b, &s) == nil && !s.Failed
}

func digestComplete(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "five-group-equal: true") && strings.Contains(s, "zero diff")
}

func composeComplete(r *Recipe, outDir string) bool {
	need := []string{
		"compare/overview.png", "compare/overview-25.png",
		"logs/pixel-metrics.log",
	}
	if len(r.Times) > 1 && len(r.Scenes) > 0 {
		need = append(need, "compare/shadow-time.png")
	}
	if len(r.LayerVariants) > 0 && len(r.LayerScenes) > 0 {
		need = append(need, "compare/shadow-layers.png")
		if len(r.LayerCrops) > 0 {
			need = append(need, "compare/shadow-layers-crops.png")
		}
	}
	if len(r.SeasonVariants) > 0 && len(r.SeasonScenes) > 0 {
		need = append(need, "compare/season-spot.png")
	}
	for _, rel := range need {
		if !exists(pathOut(outDir, filepath.FromSlash(rel))) {
			return false
		}
	}
	motionDir := pathOut(outDir, "motion-shadow")
	for _, group := range motionGroupOrderFor(motionFilesFor(r)) {
		if !exists(filepath.Join(motionDir, group+"-contact-sheet.png")) {
			return false
		}
	}
	for _, c := range r.ObsCrops {
		for _, side := range []string{"before", "after"} {
			if !exists(pathOut(outDir, "compare", "crops", c.Name+"-"+side+".png")) {
				return false
			}
		}
	}
	for _, lc := range r.LayerCrops {
		for _, label := range append([]string{"before"}, layerLabels(r)...) {
			if !exists(pathOut(outDir, "compare", "crops", lc.Name+"-"+label+".png")) {
				return false
			}
		}
	}
	return true
}

func layerLabels(r *Recipe) []string {
	var labels []string
	for _, lv := range r.LayerVariants {
		labels = append(labels, lv.Label)
	}
	return labels
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// writeCandidatePatch writes a rebuildable patch of the candidate working tree
// limited to internal/, including untracked files, without touching the index.
func writeCandidatePatch(repo, outPath string) error {
	diff, err := gitOut(repo, "diff", "HEAD", "--", "internal")
	if err != nil {
		return err
	}
	untracked, _ := gitOut(repo, "ls-files", "--others", "--exclude-standard", "--", "internal")
	paths := strings.Split(strings.TrimSpace(untracked), "\n")
	sort.Strings(paths)
	var b strings.Builder
	b.WriteString(diff)
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(p)))
		if err != nil || len(data) > 2*1024*1024 {
			continue
		}
		// Skip binary blobs; fall back to a short note.
		if !isTextBytes(data) {
			fmt.Fprintf(&b, "# untracked binary file omitted: %s\n", p)
			continue
		}
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		fmt.Fprintf(&b, "diff --git a/%s b/%s\nnew file mode 100644\n--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n", p, p, p, len(lines))
		for _, l := range lines {
			fmt.Fprintf(&b, "+%s\n", l)
		}
	}
	return os.WriteFile(outPath, []byte(b.String()), 0o644)
}

func isTextBytes(b []byte) bool {
	for _, c := range b {
		if c == 0 {
			return false
		}
	}
	return true
}
