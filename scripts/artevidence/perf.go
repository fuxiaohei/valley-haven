package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type PerfRow struct {
	File            string    `json:"file"`
	Round           int       `json:"round"`
	Layers          string    `json:"layers"`
	Samples         int       `json:"samples"`
	P50             float64   `json:"p50_ms"`
	P95             float64   `json:"p95_ms"`
	Mean            float64   `json:"mean_ms"`
	Max             float64   `json:"max_ms"`
	GenMedian       float64   `json:"gen_median_ms"`
	MapUpdateUpload []float64 `json:"map_update_upload_ms"`
	InitialUpload   float64   `json:"initial_upload_ms"`
	ExitCode        int       `json:"exit_code,omitempty"`
	Attempt         int       `json:"attempt,omitempty"`
	ParseError      string    `json:"parse_error,omitempty"`
}

type PerfConfigSummary struct {
	Rows           []PerfRow      `json:"rows"`
	MedianOfRounds map[string]any `json:"median_of_rounds"`
}

type PerfSummary struct {
	Environment string                        `json:"environment"`
	Method      string                        `json:"method"`
	Configs     map[string]PerfConfigSummary  `json:"configs"`
	AllVsBase   map[string]map[string]float64 `json:"all_vs_base"`
	Budget      map[string]any                `json:"budget"`
}

var perfLineRe = regexp.MustCompile(`PERF scene=(\S+) round=(\S+) layers=(\S+) samples=(\d+) mean=([0-9.]+)ms p50=([0-9.]+)ms p95=([0-9.]+)ms max=([0-9.]+)ms gen_median=([0-9.]+)ms`)
var uploadRe = regexp.MustCompile(`upload=([0-9.]+)ms`)
var mapRenderedRe = regexp.MustCompile(`map rendered:.*upload=([0-9.]+)ms`)
var mapUpdatedRe = regexp.MustCompile(`map updated:.*upload=([0-9.]+)ms`)

type parsedPerf struct {
	Scene, Round, Layers        string
	Samples                     int
	Mean, P50, P95, Max, GenMed float64
}

func parsePerfLog(log string) (parsedPerf, bool) {
	line := ""
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, "PERF scene=") {
			line = l
		}
	}
	if line == "" {
		return parsedPerf{}, false
	}
	m := perfLineRe.FindStringSubmatch(line)
	if m == nil {
		return parsedPerf{}, false
	}
	atoi := func(s string) int { v, _ := strconv.Atoi(s); return v }
	atof := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	return parsedPerf{
		Scene: m[1], Round: m[2], Layers: m[3],
		Samples: atoi(m[4]), Mean: atof(m[5]), P50: atof(m[6]), P95: atof(m[7]), Max: atof(m[8]), GenMed: atof(m[9]),
	}, true
}

func parseUploads(log string) (initial float64, updates []float64) {
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, "map rendered:") {
			if m := mapRenderedRe.FindStringSubmatch(l); len(m) == 2 {
				v, _ := strconv.ParseFloat(m[1], 64)
				initial = v
			}
		}
		if strings.Contains(l, "map updated:") {
			if m := mapUpdatedRe.FindStringSubmatch(l); len(m) == 2 {
				v, _ := strconv.ParseFloat(m[1], 64)
				updates = append(updates, v)
			}
		}
	}
	return initial, updates
}

func medianFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	s := append([]float64(nil), vals...)
	sort.Float64s(s)
	return s[len(s)/2]
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func runPerfSection(ctx context.Context, r *Recipe, repoDir, baseDir, outDir string, platformFP string, saveSummary func()) error {
	if err := os.MkdirAll(pathOut(outDir, "logs"), 0o755); err != nil {
		return err
	}
	summary := PerfSummary{
		Environment: platformFP,
		Method:      "TestPerfRoute, independent process per round, 3s warmup + 6s fixed route, no slow-round dropping, 120Hz vsync quantization; base = clean worktree " + r.BaseRef + " + perf harness patch",
		Configs:     map[string]PerfConfigSummary{},
		AllVsBase:   map[string]map[string]float64{},
		Budget:      map[string]any{},
	}
	var failed []string
	for _, cfg := range r.PerfConfigs {
		wd := repoDir
		if cfg.Side == "base" {
			wd = baseDir
		}
		for _, scene := range r.PerfScenes {
			key := cfg.Name + "-" + scene
			cs := PerfConfigSummary{Rows: []PerfRow{}}
			for round := 1; round <= r.PerfRounds; round++ {
				env := map[string]string{
					"VALLEYHAVEN_PERF_SCENE": scene,
					"VALLEYHAVEN_PERF_ROUND": fmt.Sprint(round),
				}
				if cfg.Layers != "" {
					env["VALLEYHAVEN_SHADOW_LAYERS"] = cfg.Layers
				}
				var ok bool
				var finalRow PerfRow
				var lastLogName string
				for attempt := 1; attempt <= 3; attempt++ {
					logName := fmt.Sprintf("perf-%s-%s-r%d-a%d.log", cfg.Name, scene, round, attempt)
					logPath := pathOut(outDir, "logs", logName)
					exit, durDur, runErr := runCommandWithTimeout(ctx, wd, nsgoTestCommand("TestPerfRoute", "3m"), env, logPath, 4*time.Minute)
					_ = durDur
					lastLogName = logName
					logBytes, _ := os.ReadFile(logPath)
					log := string(logBytes)
					parsed, hasPerf := parsePerfLog(log)
					if runErr != nil || exit != 0 {
						if !hasPerf && attempt < 3 {
							continue
						}
						if !hasPerf {
							row := PerfRow{File: logName, Round: round, Attempt: attempt, ExitCode: exit, ParseError: fmt.Sprintf("no PERF line: %v", runErr)}
							cs.Rows = append(cs.Rows, row)
							failed = append(failed, fmt.Sprintf("%s round %d attempt %d: no PERF line", key, round, attempt))
							ok = true
							break
						}
					}
					if !hasPerf {
						if attempt < 3 {
							continue
						}
						row := PerfRow{File: logName, Round: round, Attempt: attempt, ExitCode: exit, ParseError: "no PERF line after retries"}
						cs.Rows = append(cs.Rows, row)
						failed = append(failed, fmt.Sprintf("%s round %d: no PERF line after retries", key, round))
						ok = true
						break
					}
					initial, updates := parseUploads(log)
					layers := parsed.Layers
					if cfg.Layers == "" {
						layers = parsed.Layers
					}
					finalRow = PerfRow{
						File: logName, Round: round, Layers: layers, Samples: parsed.Samples,
						P50: parsed.P50, P95: parsed.P95, Mean: parsed.Mean, Max: parsed.Max,
						GenMedian: parsed.GenMed, MapUpdateUpload: updates, InitialUpload: initial,
						ExitCode: exit, Attempt: attempt,
					}
					if exit != 0 {
						failed = append(failed, fmt.Sprintf("%s round %d exit=%d after PERF line", key, round, exit))
					}
					ok = true
					break
				}
				if !ok {
					finalRow = PerfRow{File: lastLogName, Round: round, ParseError: "perf job did not complete"}
					failed = append(failed, fmt.Sprintf("%s round %d did not complete", key, round))
				}
				cs.Rows = append(cs.Rows, finalRow)
			}
			// medians across rounds (every round retained, none filtered)
			var p50s, p95s, means, gens, samples []float64
			for _, row := range cs.Rows {
				if row.ParseError == "" {
					p50s = append(p50s, row.P50)
					p95s = append(p95s, row.P95)
					means = append(means, row.Mean)
					gens = append(gens, row.GenMedian)
					samples = append(samples, float64(row.Samples))
				}
			}
			cs.MedianOfRounds = map[string]any{
				"samples":       int(medianFloat(samples)),
				"p50_ms":        medianFloat(p50s),
				"p95_ms":        medianFloat(p95s),
				"mean_ms":       medianFloat(means),
				"gen_median_ms": medianFloat(gens),
			}
			summary.Configs[key] = cs
			// write partial summary progressively so failures still leave diagnostics
			if err := writePerfSummary(outDir, &summary); err != nil {
				return err
			}
			if saveSummary != nil {
				saveSummary()
			}
		}
	}
	// Compute all vs base for each scene.
	passed := true
	for _, scene := range r.PerfScenes {
		baseKey := "base-" + scene
		base, ok := summary.Configs[baseKey]
		if !ok {
			continue
		}
		baseMed := mapFloat(base.MedianOfRounds)
		for _, cfg := range r.PerfConfigs {
			if cfg.Name == "base" {
				continue
			}
			key := cfg.Name + "-" + scene
			cur, ok := summary.Configs[key]
			if !ok {
				continue
			}
			curMed := mapFloat(cur.MedianOfRounds)
			delta := func(field string) float64 {
				if baseMed[field] == 0 {
					return 0
				}
				return round2((curMed[field] - baseMed[field]) / baseMed[field] * 100)
			}
			if summary.AllVsBase[key] == nil {
				summary.AllVsBase[key] = map[string]float64{}
			}
			summary.AllVsBase[key]["p50_delta_pct"] = delta("p50_ms")
			summary.AllVsBase[key]["p95_delta_pct"] = delta("p95_ms")
			summary.AllVsBase[key]["mean_delta_pct"] = delta("mean_ms")
			if cfg.Name == "all" || cfg.Name == "candidate" {
				if delta("p50_ms") > 10 || delta("p95_ms") > 15 {
					passed = false
				}
			}
		}
	}
	summary.Budget = map[string]any{
		"p50_limit_pct": 10,
		"p95_limit_pct": 15,
		"passed":        passed && len(failed) == 0,
		"conclusion":    fmt.Sprintf("all vs base budget p50<=+10%%, p95<=+15%%: passed=%v (failed rounds=%d)", passed && len(failed) == 0, len(failed)),
	}
	if err := writePerfSummary(outDir, &summary); err != nil {
		return err
	}
	if len(failed) > 0 {
		return fmt.Errorf("perf failed: %s", strings.Join(failed, "; "))
	}
	if err := runExtraPerf(ctx, r, repoDir, baseDir, outDir, platformFP); err != nil {
		return err
	}
	return nil
}

func mapFloat(m map[string]any) map[string]float64 {
	out := map[string]float64{}
	for k, v := range m {
		switch x := v.(type) {
		case float64:
			out[k] = x
		case int:
			out[k] = float64(x)
		}
	}
	return out
}

type ExtraPerfSummary struct {
	Environment string                        `json:"environment"`
	Method      string                        `json:"method"`
	Metrics     map[string]map[string]any     `json:"metrics"`
	VsBase      map[string]map[string]float64 `json:"vs_base"`
	Budget      map[string]any                `json:"budget"`
}

var perf017Re = regexp.MustCompile(`PERF017\s+(.*)$`)
var kvRe = regexp.MustCompile(`([a-z0-9_]+)=([^\s]+)`)

func parsePerf017(log string) (map[string]string, bool) {
	line := ""
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, "PERF017 ") {
			line = l
		}
	}
	if line == "" {
		return nil, false
	}
	m := perf017Re.FindStringSubmatch(line)
	if m == nil {
		return nil, false
	}
	out := map[string]string{}
	for _, kv := range kvRe.FindAllStringSubmatch(m[1], -1) {
		out[kv[1]] = kv[2]
	}
	return out, true
}

func runExtraPerf(ctx context.Context, r *Recipe, repoDir, baseDir, outDir, platformFP string) error {
	if len(r.ExtraPerf) == 0 {
		return nil
	}
	sum := ExtraPerfSummary{
		Environment: platformFP,
		Method:      "TestArt017Perf, independent process per round, 3 rounds; median/P95 of 5 Generate runs and 3 placement runs; no slow round dropped",
		Metrics:     map[string]map[string]any{},
		VsBase:      map[string]map[string]float64{},
		Budget:      map[string]any{},
	}
	raw := map[string][]map[string]string{}
	for _, cfg := range r.ExtraPerf {
		wd := repoDir
		if cfg.Side == "base" {
			wd = baseDir
		}
		var rows []map[string]string
		for round := 1; round <= r.PerfRounds; round++ {
			env := map[string]string{
				"VALLEYHAVEN_ART017_PERF":       "1",
				"VALLEYHAVEN_ART017_PERF_ROUND": fmt.Sprint(round),
			}
			var parsed map[string]string
			var lastErr error
			for attempt := 1; attempt <= 3 && parsed == nil; attempt++ {
				logName := fmt.Sprintf("perf-extra-%s-r%d-a%d.log", cfg.Name, round, attempt)
				logPath := pathOut(outDir, "logs", logName)
				exit, _, runErr := runCommandWithTimeout(ctx, wd, nsgoTestCommand(cfg.Test, "3m"), env, logPath, 4*time.Minute)
				b, _ := os.ReadFile(logPath)
				if p, ok := parsePerf017(string(b)); ok {
					parsed = p
					if exit != 0 || runErr != nil {
						lastErr = fmt.Errorf("%s round %d exit=%d err=%v", cfg.Name, round, exit, runErr)
					}
					break
				}
				lastErr = fmt.Errorf("%s round %d no PERF017 line (exit=%d err=%v)", cfg.Name, round, exit, runErr)
			}
			if parsed == nil {
				return lastErr
			}
			if lastErr != nil {
				return lastErr
			}
			rows = append(rows, parsed)
		}
		raw[cfg.Name] = rows
	}
	metrics := []string{
		"generate_median_ms", "generate_p95_ms",
		"place_cottage_median_ms", "place_cottage_p95_ms",
		"place_farm_median_ms", "place_farm_p95_ms",
		"place_road_median_ms", "place_road_p95_ms",
		"place_road_single_median_ms", "place_road_single_p95_ms",
	}
	for name, rows := range raw {
		entry := map[string]any{"rounds": len(rows)}
		for _, key := range metrics {
			var vals []float64
			for _, row := range rows {
				if v, err := strconv.ParseFloat(row[key], 64); err == nil {
					vals = append(vals, v)
				}
			}
			if len(vals) > 0 {
				sort.Float64s(vals)
				entry[key] = round2(vals[len(vals)/2])
			}
		}
		for _, key := range []string{"place_cottage_tiles", "place_farm_tiles", "place_road_tiles", "place_road_single_tiles"} {
			if len(rows) > 0 {
				if v, err := strconv.Atoi(rows[len(rows)-1][key]); err == nil {
					entry[key] = v
				}
			}
		}
		sum.Metrics[name] = entry
	}
	if base, ok := sum.Metrics["base"]; ok {
		if cand, ok2 := sum.Metrics["candidate"]; ok2 {
			sum.VsBase["candidate"] = map[string]float64{}
			for _, key := range metrics {
				bf, okb := base[key].(float64)
				cf, okc := cand[key].(float64)
				if okb && okc && bf != 0 {
					sum.VsBase["candidate"][key+"_delta_pct"] = round2((cf - bf) / bf * 100)
				}
			}
			passed := true
			check := func(key string, limit float64) float64 {
				d := sum.VsBase["candidate"][key]
				if d > limit {
					passed = false
				}
				return d
			}
			conclusion := "pass"
			if !passed {
				conclusion = "fail: exceed budget"
			}
			cg := check("generate_median_ms_delta_pct", 10)
			cc := check("place_cottage_median_ms_delta_pct", 15)
			cf := check("place_farm_median_ms_delta_pct", 15)
			cr := check("place_road_median_ms_delta_pct", 15)
			if !passed {
				conclusion = "fail: exceed budget"
			}
			sum.Budget = map[string]any{
				"generate_median_delta_pct": cg,
				"place_cottage_delta_pct":   cc,
				"place_farm_delta_pct":      cf,
				"place_road_delta_pct":      cr,
				"budget_generate_pct":       10,
				"budget_placement_pct":      15,
				"conclusion":                conclusion,
			}
		}
	}
	b, _ := json.MarshalIndent(sum, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(pathOut(outDir, "logs", "perf-extra-summary.json"), b, 0o644); err != nil {
		return err
	}
	if s, ok := sum.Budget["conclusion"].(string); ok && strings.HasPrefix(s, "fail") {
		return fmt.Errorf("extra perf budget failed: %s", s)
	}
	return nil
}

func writePerfSummary(outDir string, s *PerfSummary) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	path := pathOut(outDir, "logs", "perf-summary.json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// legacy helper kept for parser tests / future extra fields
func parsePerfLineForTest(line string) (parsedPerf, bool) {
	return parsePerfLog(line)
}

var _ = filepath.Separator
var _ = uploadRe
