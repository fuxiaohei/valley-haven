package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

var motionSummaryRe = regexp.MustCompile(`shadow motion:\s+(\d+) rejected reads across (\d+) frames`)

func motionGroupOrder(groups map[string]int) []string {
	order := []string{}
	for _, g := range []string{"clear", "orbit", "clock"} {
		if groups[g] > 0 {
			order = append(order, g)
		}
	}
	var extra []string
	for g := range groups {
		if g != "clear" && g != "orbit" && g != "clock" && groups[g] > 0 {
			extra = append(extra, g)
		}
	}
	sort.Strings(extra)
	return append(order, extra...)
}

func motionGroupOutputs(group string, n int) []string {
	switch group {
	case "clear":
		names := []string{"01-before.png", "02-cottage.png", "03-village.png"}
		out := make([]string, 0, minInt(n, len(names)))
		for i := 0; i < n && i < len(names); i++ {
			out = append(out, filepathJoin("motion-shadow", "clear", names[i]))
		}
		return out
	case "orbit":
		out := make([]string, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, filepathJoin("motion-shadow", "orbit", fmt.Sprintf("orbit-%02d.png", i)))
		}
		return out
	case "clock":
		out := make([]string, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, filepathJoin("motion-shadow", "clock", fmt.Sprintf("clock-%02d-%02d%02d.png", i, 8+i/2, (i%2)*30)))
		}
		return out
	default:
		return nil
	}
}

// buildMotionGroupJobs splits the historical single-session motion fixture by
// independent group so the runner can execute clear/orbit/clock in parallel
// processes. Each group re-places the same deterministic village state before
// capturing, so frames stay comparable with the single-session layout.
func buildMotionGroupJobs(r *Recipe, candDir, outDir string, cacheable bool) []Job {
	groups := r.Motion.Groups
	if len(groups) == 0 {
		groups = map[string]int{"clear": 3, "orbit": 13, "clock": 21}
	}
	var jobs []Job
	for _, group := range motionGroupOrder(groups) {
		n := groups[group]
		outputs := motionGroupOutputs(group, n)
		if len(outputs) == 0 {
			continue
		}
		jobs = append(jobs, Job{
			ID:       "motion-shadow-" + group,
			Section:  "motion",
			Side:     "candidate",
			Workdir:  candDir,
			TestName: r.Motion.Test,
			Env: map[string]string{
				"VALLEYHAVEN_MOTION_DIR":   filepathJoin(outDir, "motion-shadow"),
				"VALLEYHAVEN_MOTION_GROUP": group,
			},
			Outputs:     outputs,
			LogRel:      filepathJoin("logs", "motion-group-"+group+".log"),
			Cacheable:   cacheable,
			Timeout:     22 * time.Minute,
			TestTimeout: "20m",
			Retries:     1,
			Validate: ValidateSpec{
				Kind:          "motion",
				Width:         r.ExpectedWidth,
				Height:        r.ExpectedHeight,
				MotionDir:     filepathJoin(outDir, "motion-shadow"),
				MotionFrames:  n,
				MotionGroups:  map[string]int{group: n},
				ExpectDegrade: true,
			},
		})
	}
	return jobs
}

func combineMotionLogs(r *Recipe, outDir string) (totalRejects, totalFrames int, err error) {
	groups := r.Motion.Groups
	if len(groups) == 0 {
		groups = map[string]int{"clear": 3, "orbit": 13, "clock": 21}
	}
	var b strings.Builder
	for _, group := range motionGroupOrder(groups) {
		logPath := pathOut(outDir, "logs", "motion-group-"+group+".log")
		data, rerr := os.ReadFile(logPath)
		if rerr != nil {
			return 0, 0, fmt.Errorf("read group motion log %s: %w", logPath, rerr)
		}
		b.WriteString(string(data))
		if !strings.HasSuffix(string(data), "\n") {
			b.WriteByte('\n')
		}
		for _, m := range motionSummaryRe.FindAllStringSubmatch(string(data), -1) {
			var rej, fr int
			fmt.Sscanf(m[1], "%d", &rej)
			fmt.Sscanf(m[2], "%d", &fr)
			totalRejects += rej
			totalFrames += fr
		}
	}
	fmt.Fprintf(&b, "shadow motion: %d rejected reads across %d frames\n", totalRejects, totalFrames)
	if err := os.WriteFile(pathOut(outDir, "logs", "motion-shadow.log"), []byte(b.String()), 0o644); err != nil {
		return 0, 0, err
	}
	if totalFrames != r.Motion.Frames {
		return totalRejects, totalFrames, fmt.Errorf("motion groups reported %d frames, want %d", totalFrames, r.Motion.Frames)
	}
	fullJob := buildMotionJob(r, outDir, outDir)
	if verr := validateJobOutputs(fullJob.Validate, outDir, fullJob.Outputs, fullJob.LogRel); verr != nil {
		return totalRejects, totalFrames, fmt.Errorf("combined motion validation: %w", verr)
	}
	return totalRejects, totalFrames, nil
}

func runMotionSection(ctx context.Context, r *Recipe, repoDir, outDir string, workers int, cache *Cache, cacheOn bool, force bool, platformFP, candFP string) (hits, misses int, totalRejects, totalFrames int, err error) {
	groups := buildMotionGroupJobs(r, repoDir, outDir, cacheOn)
	if len(groups) == 0 {
		return 0, 0, 0, 0, fmt.Errorf("motion recipe has no groups")
	}
	// Remove stale group logs/outputs before the run so a failed group cannot
	// silently reuse an earlier successful log.
	for _, j := range groups {
		_ = os.Remove(pathOut(outDir, j.LogRel))
		for _, rel := range j.Outputs {
			_ = os.Remove(pathOut(outDir, rel))
		}
	}
	hitsBefore, missBefore := 0, 0
	if cache != nil {
		hitsBefore, missBefore = cache.Hits, cache.Misses
	}
	runner := &Runner{
		RepoDir: repoDir, OutDir: outDir, Cache: cache, CacheOn: cacheOn && cache != nil,
		PlatformFP: platformFP,
		SideFP:     map[string]string{"candidate": candFP},
		Workers:    workers, Force: force,
	}
	results := runner.runJobs(ctx, groups)
	hits, misses = diffCounts(cache, hitsBefore, missBefore)
	var failed []string
	for _, res := range results {
		if res.Status == "failed" {
			failed = append(failed, res.ID+": "+res.Error)
		}
	}
	if len(failed) > 0 {
		return hits, misses, 0, 0, fmt.Errorf("motion group failed: %s", strings.Join(failed, "; "))
	}
	totalRejects, totalFrames, err = combineMotionLogs(r, outDir)
	return hits, misses, totalRejects, totalFrames, err
}
