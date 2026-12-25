package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

type TestSummary struct {
	FullTestsExit int            `json:"full_tests_exit"`
	ChecksExit    map[string]int `json:"checks_exit"`
	MetricsExit   int            `json:"metrics_exit,omitempty"`
	Failed        bool           `json:"failed"`
}

var nsgoSummaryRe = regexp.MustCompile(`(\d+)\s+passed,\s+(\d+)\s+failed,\s+(\d+)\s+skipped`)

func parseGoTestStats(log string) (passed, failed, skipped int) {
	// NSGo's own test target prints checkmarked results plus a trailing
	// "N passed, M failed, K skipped" summary instead of go test's ok/FAIL
	// package lines. Prefer that authoritative summary when present.
	if ms := nsgoSummaryRe.FindAllStringSubmatch(log, -1); len(ms) > 0 {
		m := ms[len(ms)-1]
		fmt.Sscanf(m[1], "%d", &passed)
		fmt.Sscanf(m[2], "%d", &failed)
		fmt.Sscanf(m[3], "%d", &skipped)
		return
	}
	for _, line := range strings.Split(log, "\n") {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, "ok ") {
			passed++
		} else if strings.HasPrefix(l, "FAIL ") {
			failed++
		}
	}
	// Also count explicit "--- PASS/FAIL/SKIP:" markers from -v output.
	for _, line := range strings.Split(log, "\n") {
		if strings.Contains(line, "--- PASS:") {
			passed++
		} else if strings.Contains(line, "--- FAIL:") {
			failed++
		} else if strings.Contains(line, "--- SKIP:") {
			skipped++
		}
	}
	return
}

var checksHeaderRe = regexp.MustCompile(`^== (.*) ==$`)

func runTestsSection(ctx context.Context, repo, outDir string, r *Recipe) error {
	logsDir := pathOut(outDir, "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		return err
	}
	sum := TestSummary{ChecksExit: map[string]int{}}
	fullLog := pathOut(outDir, "logs", "full-tests.log")
	exit, err := runSimpleCommand(ctx, repo, fullLog, false, map[string]string{}, 45*time.Minute, []string{"go", "tool", "nsgo", "test", "./..."})
	sum.FullTestsExit = exit
	if err != nil {
		sum.Failed = true
	}
	if exit != 0 {
		sum.Failed = true
	}
	if r != nil && strings.TrimSpace(r.MetricsTest) != "" {
		env := map[string]string{"VALLEYHAVEN_ART017_METRICS": "1"}
		for k, v := range r.MetricsEnv {
			env[k] = v
		}
		metricsLog := r.MetricsLog
		if metricsLog == "" {
			metricsLog = "art017-metrics.log"
		}
		mexit, merr := runSimpleCommand(ctx, repo, pathOut(outDir, "logs", metricsLog), false, env, 20*time.Minute, []string{
			"go", "tool", "nsgo", "test", "-target", "macos", "-v", "-timeout", "10m", "-run", "^" + r.MetricsTest + "$", "./internal/app",
		})
		sum.MetricsExit = mexit
		if merr != nil || mexit != 0 {
			sum.Failed = true
		}
	}
	checksLog := pathOut(outDir, "logs", "checks.log")
	_ = os.Remove(checksLog)
	checks := [][]string{
		{"go", "tool", "nsgo", "check"},
		{"go", "tool", "game", "check"},
		{"go", "tool", "game", "project", "check"},
		{"go", "test", "./scripts/artcompare"},
		{"go", "test", "./scripts/artevidence"},
		{"git", "diff", "--check"},
	}
	for _, cmd := range checks {
		key := strings.Join(cmd, " ")
		ex, cerr := runSimpleCommand(ctx, repo, checksLog, true, map[string]string{}, 10*time.Minute, cmd)
		sum.ChecksExit[key] = ex
		if cerr != nil || ex != 0 {
			sum.Failed = true
		}
	}
	b, _ := json.MarshalIndent(sum, "", "  ")
	b = append(b, '\n')
	_ = os.WriteFile(pathOut(outDir, "logs", "tests-summary.json"), b, 0o644)
	if sum.Failed {
		return fmt.Errorf("tests/checks failed: full=%d checks=%v (see logs/full-tests.log, logs/checks.log)", sum.FullTestsExit, sum.ChecksExit)
	}
	return nil
}
