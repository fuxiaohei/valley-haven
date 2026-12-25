package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func parseArtLogState(log string) map[string]string {
	out := map[string]string{}
	var line string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, "art shot:") || strings.Contains(l, "art preset shot:") || strings.Contains(l, "art017 shot:") || strings.Contains(l, "art018 shot:") || strings.Contains(l, "art019 shot:") {
			line = l
			break
		}
	}
	if line == "" {
		return out
	}
	for _, key := range []string{"seed", "season", "time", "layers", "elapsed", "degrade"} {
		re := regexp.MustCompile(`(?:^|\s)` + key + `=([^\s]+)`)
		if m := re.FindStringSubmatch(line); len(m) == 2 {
			out[key] = m[1]
		}
	}
	// cam=(a,b,c,d,e) includes spaces? log cam values are comma-joined no spaces.
	if m := regexp.MustCompile(`cam=\(([^)]*)\)`).FindStringSubmatch(line); len(m) == 2 {
		out["cam"] = m[1]
	}
	return out
}

func runAlignSection(ctx context.Context, r *Recipe, repoDir, outDir string, workers int, platformFP, candFP string) error {
	tmpOut, err := os.MkdirTemp(filepath.Dir(outDir), ".align-pass-b-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpOut)
	jobs := alignmentJobs(r, repoDir, tmpOut)
	runner := &Runner{
		RepoDir:    repoDir,
		OutDir:     tmpOut,
		Cache:      nil,
		CacheOn:    false,
		PlatformFP: platformFP,
		SideFP:     map[string]string{"candidate": candFP},
		Workers:    workers,
	}
	results := runner.runJobs(ctx, jobs)
	// Preserve individual attempt logs under out/logs/align/.
	alignLogDir := pathOut(outDir, "logs", "align")
	_ = os.MkdirAll(alignLogDir, 0o755)
	_ = filepath.Walk(pathOut(tmpOut, "logs"), func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(pathOut(tmpOut, "logs"), p)
		_ = copyFile(p, filepath.Join(alignLogDir, rel))
		return nil
	})

	var b strings.Builder
	fmt.Fprintf(&b, "two-pass alignment: pass A = after/ (final candidate), pass B = %s/ (independent rerun)\n", tmpOut)
	fmt.Fprintf(&b, "frames: %d  platform: %s\n", len(jobs), platformFP)
	identical := 0
	minor := 0
	warnings := 0
	maxMean, maxPct := 0.0, 0.0
	var failures []string
	for _, res := range results {
		if res.Status == "failed" {
			errLine := fmt.Sprintf("align job %s failed: %s (log: logs/align/%s)\n", res.ID, res.Error, filepath.Base(res.LogRel))
			b.WriteString(errLine)
			failures = append(failures, errLine)
		}
	}
	// Compare in stable recipe order.
	for _, s := range r.Scenes {
		for _, t := range r.Times {
			name := sceneTimeFileName(s.Name, t.Label)
			if err := compareAlignPair(r, outDir, tmpOut, "logs/align/align-"+s.Key+"-"+t.Label+".log", s.Name, name, name, &b, &identical, &minor, &warnings, &maxMean, &maxPct, &failures); err != nil {
				failures = append(failures, err.Error())
			}
		}
	}
	for _, p := range r.Presets {
		name := "preset-" + p.Key + ".png"
		if err := compareAlignPair(r, outDir, tmpOut, "logs/align/align-preset-"+p.Key+".log", "", name, name, &b, &identical, &minor, &warnings, &maxMean, &maxPct, &failures); err != nil {
			failures = append(failures, err.Error())
		}
	}
	for _, ex := range r.ExtraScenes {
		if ex.CandidateOnly {
			continue
		}
		name := ex.Name + ".png"
		if err := compareAlignPair(r, outDir, tmpOut, "logs/align/align-extra-"+ex.Key+".log", ex.Name, name, name, &b, &identical, &minor, &warnings, &maxMean, &maxPct, &failures); err != nil {
			failures = append(failures, err.Error())
		}
	}
	fmt.Fprintf(&b, "SUMMARY: %d frames compared, %d byte/pixel identical, %d with minor pixel differences (max mean_abs=%.4f, max pct=%.3f%%), %d threshold warnings\n",
		len(jobs), identical, minor, maxMean, maxPct, warnings)
	if len(failures) > 0 {
		fmt.Fprintf(&b, "FAILURES: %d\n", len(failures))
	}
	logPath := pathOut(outDir, "logs", "two-pass-align.log")
	if err := os.WriteFile(logPath, []byte(b.String()), 0o644); err != nil {
		return err
	}
	if len(failures) > 0 {
		return fmt.Errorf("align failed: %d job/state/log failure(s), see logs/two-pass-align.log", len(failures))
	}
	return nil
}

func compareAlignPair(r *Recipe, outDir, tmpOut, alignLogRel, expectScene, afterName, passBName string, b *strings.Builder, identical, minor, warnings *int, maxMean, maxPct *float64, failures *[]string) error {
	afterPath := pathOut(outDir, "after", afterName)
	// temp logs are copied to out/logs/align/; read from there
	passBPath := pathOut(tmpOut, "pass-b", passBName)
	if _, err := os.Stat(passBPath); err != nil {
		*failures = append(*failures, fmt.Sprintf("%s: pass B output missing", afterName))
		return fmt.Errorf("%s: pass B missing", afterName)
	}
	m, err := pixelDiffMetrics(afterPath, passBPath)
	if err != nil {
		*failures = append(*failures, fmt.Sprintf("%s: %v", afterName, err))
		return fmt.Errorf("%s: %v", afterName, err)
	}
	if m.Changed == 0 {
		*identical++
		fmt.Fprintf(b, "%s: IDENTICAL\n", afterName)
	} else {
		*minor++
		fmt.Fprintf(b, "%s: DIFF mean_abs=%.4f max=%d nonzero=%.3f%%\n", afterName, m.MeanAbs, m.MaxDiff, m.NonzeroPct)
	}
	if m.MeanAbs > *maxMean {
		*maxMean = m.MeanAbs
	}
	if m.NonzeroPct > *maxPct {
		*maxPct = m.NonzeroPct
	}
	if m.MeanAbs > 0.5 || m.NonzeroPct > 10 {
		*warnings++
		fmt.Fprintf(b, "  WARN %s exceeds noise threshold (mean_abs>0.5 or nonzero>10%%)\n", afterName)
	}
	// Compare state/camera/phase logs between pass A and independent pass B.
	afterLogName := "after-" + strings.TrimSuffix(afterName, ".png") + ".log"
	if expectScene == "" {
		// preset logs are named after-preset-forest.log
		afterLogName = "after-" + strings.TrimSuffix(afterName, ".png") + ".log"
	}
	afterLog, errA := os.ReadFile(pathOut(outDir, "logs", afterLogName))
	passBLog, errB := os.ReadFile(pathOut(outDir, alignLogRel))
	if errA != nil || errB != nil {
		msg := fmt.Sprintf("%s: state log missing (A:%v B:%v)", afterName, errA, errB)
		*failures = append(*failures, msg)
		return fmt.Errorf("%s", msg)
	}
	stateA := parseArtLogState(string(afterLog))
	stateB := parseArtLogState(string(passBLog))
	stateKeys := []string{"seed", "season", "time", "cam", "elapsed"}
	if expectScene == "" {
		// The preset fixture logs its seed/season/time (and candidate
		// layers/degrade) but has never printed cam= or elapsed=; keep the
		// comparison to the fields it actually emits instead of failing valid
		// preset evidence.
		stateKeys = []string{"seed", "season", "time"}
	}
	for _, key := range stateKeys {
		if stateA[key] == "" || stateB[key] == "" {
			msg := fmt.Sprintf("%s: state field %s missing (A=%q B=%q)", afterName, key, stateA[key], stateB[key])
			*failures = append(*failures, msg)
			fmt.Fprintf(b, "  FAIL %s\n", msg)
		} else if stateA[key] != stateB[key] {
			msg := fmt.Sprintf("%s: state %s mismatch A=%q B=%q", afterName, key, stateA[key], stateB[key])
			*failures = append(*failures, msg)
			fmt.Fprintf(b, "  FAIL %s\n", msg)
		}
	}
	return nil
}

var _ = time.Second
