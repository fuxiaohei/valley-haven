package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type BuildInfo struct {
	RepoDir       string
	RepoPath      string
	Head          string
	CandidateFP   string
	BaseRef       string
	BaseFull      string
	BasePatchHash string
	PatchBytes    []byte
	PlatformFP    string
}

func countFiles(dir, pattern string) int {
	matches, _ := filepath.Glob(filepath.Join(dir, pattern))
	n := 0
	for _, m := range matches {
		if info, err := os.Stat(m); err == nil && !info.IsDir() {
			n++
		}
	}
	return n
}

func walkCount(dir string, pred func(string) bool) int {
	n := 0
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if pred(p) {
			n++
		}
		return nil
	})
	return n
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeManifest(r *Recipe, outDir string, info BuildInfo, summary *RunSummary) error {
	var b strings.Builder
	now := time.Now().Format("2006-01-02 15:04:05")
	fmt.Fprintf(&b, "# Valleyhaven %s 美术执行证据包（自动采集草稿）\n\n", r.Version)
	fmt.Fprintf(&b, "- 版本 / 配方：%s（配方 output=%s）\n", r.Version, r.Output)
	fmt.Fprintf(&b, "- 生成时间：%s\n", now)
	fmt.Fprintf(&b, "- 平台：%s\n", strings.ReplaceAll(info.PlatformFP, "\n", " / "))
	fmt.Fprintf(&b, "- 仓库：`%s`\n", info.RepoPath)
	fmt.Fprintf(&b, "- 输出目录：`%s`\n", outDir)
	hasLegacyMotion := false
	if r.Version == "0.1.5" || r.Version == "0.1.6" {
		for _, g := range []string{"clear", "orbit", "clock"} {
			if len(motionFilesFor(r)[g]) > 0 {
				hasLegacyMotion = true
			}
		}
	}
	if hasLegacyMotion {
		fmt.Fprintf(&b, "- 打包说明：`%s.tar.gz` 默认排除 `motion-shadow/{clear,orbit,clock}/*.png` 大体积全帧（视频、contact sheet 与逐帧日志仍保留），其余证据自包含。\n\n", filepath.Base(outDir))
	} else {
		fmt.Fprintf(&b, "- 打包说明：`%s.tar.gz` 包含本轮全部运动帧、contact sheet、视频、日志与对比图。\n\n", filepath.Base(outDir))
	}

	b.WriteString("## 代码标识与基线\n\n")
	fmt.Fprintf(&b, "- 候选：`HEAD=%s`；候选工作树指纹（HEAD + `git diff HEAD -- internal go.mod go.sum` + internal 下未跟踪文件内容）`%s`\n", info.Head, info.CandidateFP)
	fmt.Fprintf(&b, "- 基线：`%s` (`%s`) + 夹具补丁 `%s`（sha256 `%s`，仅测试夹具，不改渲染）\n", r.BaseRef, info.BaseFull, filepath.Base(r.BasePatch), info.BasePatchHash)
	if exists(pathOut(outDir, "candidate.patch")) {
		h, _ := sha256File(pathOut(outDir, "candidate.patch"))
		fmt.Fprintf(&b, "- 候选补丁：`candidate.patch`（`git diff HEAD -- internal`，sha256 `%s`）\n", h)
	} else {
		b.WriteString("- 候选补丁：未生成（候选工作树改动仍以实际仓库状态为准）\n")
	}
	b.WriteString("\n## 固定拍摄条件\n\n")
	b.WriteString("- 基准场景：seed 427、春（season=4）、10:05、暂停、HUD 开、动画相位锁定 `elapsed=11.9900s`。\n")
	b.WriteString("- 机位五元组 `(targetX, targetZ, dist, yaw, pitch)`：\n")
	for _, s := range r.Scenes {
		fmt.Fprintf(&b, "  - `%s` %s — %s\n", s.Name, s.Camera, s.Description)
	}
	for _, p := range r.Presets {
		fmt.Fprintf(&b, "  - `preset-%s` %s（seed 512 真实地形预设）\n", p.Key, p.Camera)
	}
	var times []string
	for _, t := range r.Times {
		times = append(times, t.HHMM)
	}
	fmt.Fprintf(&b, "- 五时刻矩阵：%s；1005 用标准名，其余 `art-<scene>-HHMM.png`。\n", strings.Join(times, " / "))
	if len(r.LayerVariants) > 0 {
		var layers []string
		for _, lv := range r.LayerVariants {
			layers = append(layers, fmt.Sprintf("`%s`（%s）", lv.Dir, lv.Layers))
		}
		fmt.Fprintf(&b, "- 图层消融：%s × 场景 %s。\n", strings.Join(layers, " / "), strings.Join(r.LayerScenes, "/"))
	}
	if len(r.SeasonVariants) > 0 {
		var seasons []string
		for _, sv := range r.SeasonVariants {
			seasons = append(seasons, fmt.Sprintf("season=%d(%s)", sv.Season, sv.Dir))
		}
		fmt.Fprintf(&b, "- 季节抽查：%s × %s。\n", strings.Join(seasons, " / "), strings.Join(r.SeasonScenes, "/"))
	}
	if len(r.ExtraScenes) > 0 {
		var names []string
		for _, ex := range r.ExtraScenes {
			tag := ex.Name
			if ex.CandidateOnly {
				tag += "(candidate-only)"
			}
			if ex.NoHud {
				tag += "(no-hud)"
			}
			names = append(names, tag)
		}
		fmt.Fprintf(&b, "- 额外固定场景：%s。\n", strings.Join(names, "、"))
	}
	fmt.Fprintf(&b, "- 运动：`%s`，%d 帧，分组 %v。\n", r.Motion.Test, r.Motion.Frames, r.Motion.Groups)
	fmt.Fprintf(&b, "- 性能：%d 配置 × %d 场景 × %d 轮独立进程串行（%d 轮）。\n\n", len(r.PerfConfigs), len(r.PerfScenes), r.PerfRounds, len(r.PerfConfigs)*len(r.PerfScenes)*r.PerfRounds)

	b.WriteString("## 证据清单（按实际文件检测）\n\n")
	beforeN := countFiles(pathOut(outDir, "before"), "*.png")
	afterN := countFiles(pathOut(outDir, "after"), "*.png")
	layerN := walkCount(pathOut(outDir, "stages", "layers"), func(p string) bool { return strings.HasSuffix(p, ".png") })
	seasonN := walkCount(pathOut(outDir, "stages", "l3", "season"), func(p string) bool { return strings.HasSuffix(p, ".png") })
	motionN := walkCount(pathOut(outDir, "motion-shadow"), func(p string) bool {
		return strings.HasSuffix(p, ".png") && !strings.Contains(p, "contact-sheet")
	})
	compareN := countFiles(pathOut(outDir, "compare"), "*.png")
	extraBefore, extraAfter := 0, 0
	for _, ex := range r.ExtraScenes {
		if ex.CandidateOnly {
			extraAfter++
		} else {
			extraBefore++
			extraAfter++
		}
	}
	wantBefore := len(r.Scenes)*len(r.Times) + len(r.Presets) + extraBefore
	wantAfter := len(r.Scenes)*len(r.Times) + len(r.Presets) + extraAfter
	fmt.Fprintf(&b, "- `before/`: %d 张；`after/`: %d 张（期望 %d / %d）%s\n", beforeN, afterN, wantBefore, wantAfter, missingMark(beforeN == wantBefore && afterN == wantAfter))
	fmt.Fprintf(&b, "- `stages/layers/`: %d 张（期望 %d）%s\n", layerN, len(r.LayerVariants)*len(r.LayerScenes), missingMark(layerN == len(r.LayerVariants)*len(r.LayerScenes)))
	fmt.Fprintf(&b, "- `stages/l3/season/`: %d 张（期望 %d）%s\n", seasonN, len(r.SeasonVariants)*len(r.SeasonScenes), missingMark(seasonN == len(r.SeasonVariants)*len(r.SeasonScenes)))
	var motionPresent []string
	for _, group := range motionGroupOrderFor(motionFilesFor(r)) {
		motionPresent = append(motionPresent, "motion-shadow/"+group+"-contact-sheet.png", "motion-shadow/"+group+".mp4")
	}
	fmt.Fprintf(&b, "- 运动帧：`motion-shadow/` %d 帧（期望 %d）%s；contact sheet/mp4：%s\n", motionN, r.Motion.Frames, missingMark(motionN == r.Motion.Frames), listPresent(outDir, motionPresent))
	cropN := countFiles(pathOut(outDir, "compare", "crops"), "*.png")
	sheets := []string{"compare/overview.png", "compare/overview-25.png", "compare/shadow-time.png"}
	if len(r.LayerVariants) > 0 {
		sheets = append(sheets, "compare/shadow-layers.png", "compare/shadow-layers-crops.png")
	}
	if len(r.SeasonVariants) > 0 {
		sheets = append(sheets, "compare/season-spot.png")
	}
	for _, ex := range r.ExtraScenes {
		if ex.Key == "farm-spring" {
			sheets = append(sheets, "compare/farm-seasons.png", "compare/farm-spring.png")
		}
		if ex.Key == "gate-road-first" {
			sheets = append(sheets, "compare/gate.png")
			if r.Version == "0.1.7" {
				sheets = append(sheets, "compare/road-seam.png")
			}
		}
		if ex.Key == "gate-none" && r.Version == "0.1.8" {
			sheets = append(sheets, "compare/gate-lod.png")
		}
		if ex.Key == "yard-narrow" && r.Version == "0.1.8" {
			sheets = append(sheets, "compare/adjacent.png")
		}
		if ex.Key == "winter-early-yard" && r.Version == "0.1.8" {
			sheets = append(sheets, "compare/snow.png")
		}
		if ex.Key == "lod-near-village" && r.Version == "0.1.8" {
			sheets = append(sheets, "compare/lod.png")
		}
		if ex.Key == "backlit-village" && r.Version == "0.1.8" {
			sheets = append(sheets, "compare/backlit.png")
		}
		if ex.Key == "yard-narrow" {
			sheets = append(sheets, "compare/yard-fallback.png", "compare/tiles.png")
		}
		if ex.Key == "no-hud-yard" {
			sheets = append(sheets, "compare/no-hud.png")
		}
	}
	if r.Version == "0.1.7" {
		sheets = append(sheets, "compare/yard-proposal.png", "compare/yard-proposal-crops.png")
	}
	if r.Version == "0.1.8" {
		sheets = append(sheets, "compare/facade.png", "compare/facade-crops.png", "compare/roof-fence.png",
			"compare/lod.png", "compare/gate-lod.png", "compare/snow.png", "compare/adjacent.png", "compare/backlit.png")
	}
	fmt.Fprintf(&b, "- 拼图：`compare/` %d 张 PNG；局部 crop：%d 张%s\n", compareN, cropN, presentPaths(outDir, sheets))
	logNames := []string{"full-tests.log", "checks.log", "determinism-digest.log", "two-pass-align.log", "motion-shadow.log", "pixel-metrics.log", "perf-summary.json", "perf-extra-summary.json", "run-summary.json"}
	if r.MetricsTest != "" {
		ml := r.MetricsLog
		if ml == "" {
			ml = "art017-metrics.log"
		}
		logNames = append(logNames, ml)
	}
	for _, name := range logNames {
		state := "存在"
		if !exists(pathOut(outDir, "logs", name)) {
			state = "未生成"
		}
		fmt.Fprintf(&b, "- `logs/%s`: %s\n", name, state)
	}
	b.WriteString("\n")

	b.WriteString("## 逐节结果（来自 logs/run-summary.json）\n\n")
	b.WriteString("| 节 | 状态 | 耗时(s) | 缓存命中 | 缓存未命中 | 失败任务 / 说明 |\n| --- | --- | ---: | ---: | ---: | --- |\n")
	for _, name := range r.allSections() {
		sec, ok := summary.Sections[name]
		if !ok {
			fmt.Fprintf(&b, "| %s | 未运行 | — | — | — | 本次/历次运行未记录 |\n", name)
			continue
		}
		note := sec.Error
		if len(sec.FailedJobs) > 0 {
			note = strings.TrimSpace(note + " " + strings.Join(sec.FailedJobs, ", "))
		}
		if note == "" {
			note = "—"
		}
		fmt.Fprintf(&b, "| %s | %s | %.1f | %d | %d | %s |\n", name, sec.Status, sec.DurationSeconds, sec.CacheHits, sec.CacheMisses, note)
	}
	b.WriteString("\n")

	writePerfManifest(&b, outDir)
	writePerfExtraManifest(&b, outDir, r.Version)
	writeAlignManifest(&b, outDir)
	writeDigestManifest(&b, outDir)
	writeTestsManifest(&b, outDir)

	b.WriteString("## 实际观察与自评（待人工/美术填写，工具不代写）\n\n")
	b.WriteString("- 工具只生成证据与客观指标；视觉结论、自评和待决定项需评审/执行者根据同机位图填写。\n")
	for _, n := range r.Notes {
		fmt.Fprintf(&b, "- 配方备注：%s\n", n)
	}
	b.WriteString("\n## 未测项 / 限制\n\n")
	for _, u := range r.Untested {
		fmt.Fprintf(&b, "- %s\n", u)
	}
	if len(r.Untested) == 0 {
		b.WriteString("- 未在配方中列出的额外未测项：无自动声明。\n")
	}
	b.WriteString("- 自动 manifest 不伪造人工观察、目检结论或缺失节的结果；缺失项标为「未运行/未生成」。\n\n")

	b.WriteString("## 复现命令\n\n```bash\n")
	fmt.Fprintf(&b, "go run ./scripts/artevidence -recipe %s -out %s -workers 3 -sections all\n", r.Version, relOut(info.RepoPath, outDir))
	fmt.Fprintf(&b, "# 仅重跑受影响节（示例）：\n")
	fmt.Fprintf(&b, "go run ./scripts/artevidence -recipe %s -out %s -sections scenes,compose,manifest -force scenes\n", r.Version, relOut(info.RepoPath, outDir))
	b.WriteString("# 单张候选截图（底层夹具命令）：\n")
	fmt.Fprintf(&b, "VALLEYHAVEN_ART=yard VALLEYHAVEN_SHOT=%s/after/art-yard.png \\\n  go tool nsgo test -target macos -v -timeout 10m -run '^TestArtRenders$' ./internal/app\n", relOut(info.RepoPath, outDir))
	b.WriteString("```\n")

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(pathOut(outDir, "manifest.md"), []byte(b.String()), 0o644)
}

func missingMark(ok bool) string {
	if ok {
		return ""
	}
	return "（未生成/数量不符）"
}

func listPresent(outDir string, rels []string) string {
	var parts []string
	for _, rel := range rels {
		if exists(pathOut(outDir, filepath.FromSlash(rel))) {
			parts = append(parts, "`"+filepath.Base(rel)+"`")
		}
	}
	if len(parts) == 0 {
		return "未生成"
	}
	return strings.Join(parts, "、")
}

func presentPaths(outDir string, rels []string) string {
	var missing []string
	var present []string
	for _, rel := range rels {
		if exists(pathOut(outDir, filepath.FromSlash(rel))) {
			present = append(present, filepath.Base(rel))
		} else {
			missing = append(missing, filepath.Base(rel))
		}
	}
	if len(missing) == 0 {
		return "（齐全）"
	}
	return "；未生成：" + strings.Join(missing, "、") + "（已有：" + strings.Join(present, "、") + "）"
}

func relOut(repo, out string) string {
	if rel, err := filepath.Rel(repo, out); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return out
}

func writePerfManifest(b *strings.Builder, outDir string) {
	b.WriteString("## 性能（来自 logs/perf-summary.json）\n\n")
	p := pathOut(outDir, "logs", "perf-summary.json")
	if !exists(p) {
		b.WriteString("- 未运行/未生成。\n\n")
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(b, "- 读取失败：%v\n\n", err)
		return
	}
	var s PerfSummary
	if err := json.Unmarshal(data, &s); err != nil {
		fmt.Fprintf(b, "- 解析失败：%v\n\n", err)
		return
	}
	fmt.Fprintf(b, "- 环境 / 口径：%s；%s\n", s.Environment, s.Method)
	fmt.Fprintf(b, "- 预算结论：%v\n\n", s.Budget["conclusion"])
	b.WriteString("| 配置/场景 | 轮数 | 样本中位 | p50 ms | p95 ms | mean ms | gen_median ms | 相对基线 p50/p95/mean % |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |\n")
	keys := make([]string, 0, len(s.Configs))
	for k := range s.Configs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		cs := s.Configs[k]
		med := mapFloat(cs.MedianOfRounds)
		delta := "—"
		if d, ok := s.AllVsBase[k]; ok {
			delta = fmt.Sprintf("%+.2f / %+.2f / %+.2f", d["p50_delta_pct"], d["p95_delta_pct"], d["mean_delta_pct"])
		}
		fmt.Fprintf(b, "| %s | %d | %.0f | %.3f | %.3f | %.3f | %.2f | %s |\n",
			k, len(cs.Rows), med["samples"], med["p50_ms"], med["p95_ms"], med["mean_ms"], med["gen_median_ms"], delta)
	}
	// include per-round detail file list (no dropped rounds)
	var files []string
	for _, k := range keys {
		for _, row := range s.Configs[k].Rows {
			if row.Error() != "" {
				files = append(files, row.File+" ("+row.Error()+")")
			} else {
				files = append(files, fmt.Sprintf("%s: p50=%.3f p95=%.3f mean=%.3f samples=%d", row.File, row.P50, row.P95, row.Mean, row.Samples))
			}
		}
	}
	if len(files) > 0 {
		b.WriteString("\n逐轮明细（全部保留，未筛慢轮）：\n\n")
		for _, f := range files {
			fmt.Fprintf(b, "- %s\n", f)
		}
	}
	b.WriteString("\n")
}

func writePerfExtraManifest(b *strings.Builder, outDir, version string) {
	fmt.Fprintf(b, "## %s 性能（全量生成与落子增量，来自 logs/perf-extra-summary.json）\n\n", version)
	p := pathOut(outDir, "logs", "perf-extra-summary.json")
	if !exists(p) {
		b.WriteString("- 未运行/未生成。\n\n")
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(b, "- 读取失败：%v\n\n", err)
		return
	}
	var s ExtraPerfSummary
	if err := json.Unmarshal(data, &s); err != nil {
		fmt.Fprintf(b, "- 解析失败：%v\n\n", err)
		return
	}
	fmt.Fprintf(b, "- 口径：%s\n", s.Method)
	fmt.Fprintf(b, "- 预算结论：%v\n\n", s.Budget["conclusion"])
	b.WriteString("| 配置 | 轮数 | generate 中位/P95 ms | cottage 中位/P95 ms (tiles) | farm 中位/P95 ms (tiles) | road 中位/P95 ms (tiles) | road-single 中位/P95 ms (tiles) |\n| --- | ---: | --- | --- | --- | --- | --- |\n")
	for _, name := range []string{"base", "candidate"} {
		m := s.Metrics[name]
		if m == nil {
			continue
		}
		fmt.Fprintf(b, "| %s | %v | %.2f / %.2f | %.2f / %.2f (%v) | %.2f / %.2f (%v) | %.2f / %.2f (%v) | %.2f / %.2f (%v) |\n",
			name, m["rounds"],
			m["generate_median_ms"], m["generate_p95_ms"],
			m["place_cottage_median_ms"], m["place_cottage_p95_ms"], m["place_cottage_tiles"],
			m["place_farm_median_ms"], m["place_farm_p95_ms"], m["place_farm_tiles"],
			m["place_road_median_ms"], m["place_road_p95_ms"], m["place_road_tiles"],
			m["place_road_single_median_ms"], m["place_road_single_p95_ms"], m["place_road_single_tiles"])
	}
	if d, ok := s.VsBase["candidate"]; ok {
		fmt.Fprintf(b, "\n- 相对基线：generate 中位 %+.2f%%；cottage %+.2f%%；farm %+.2f%%；road %+.2f%%；road-single %+.2f%%\n",
			d["generate_median_ms_delta_pct"], d["place_cottage_median_ms_delta_pct"], d["place_farm_median_ms_delta_pct"], d["place_road_median_ms_delta_pct"], d["place_road_single_median_ms_delta_pct"])
	}
	b.WriteString("\n")
}

func (r PerfRow) Error() string {
	if r.ParseError != "" {
		return r.ParseError
	}
	if r.ExitCode != 0 {
		return fmt.Sprintf("exit=%d", r.ExitCode)
	}
	return ""
}

func writeAlignManifest(b *strings.Builder, outDir string) {
	b.WriteString("## 两遍对齐（来自 logs/two-pass-align.log）\n\n")
	p := pathOut(outDir, "logs", "two-pass-align.log")
	if !exists(p) {
		b.WriteString("- 未运行/未生成。\n\n")
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(b, "- 读取失败：%v\n\n", err)
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "SUMMARY:") || strings.HasPrefix(strings.TrimSpace(line), "frames:") || strings.HasPrefix(strings.TrimSpace(line), "FAILURES:") || strings.Contains(line, "WARN ") {
			fmt.Fprintf(b, "- %s\n", strings.TrimSpace(line))
		}
	}
	b.WriteString("\n")
}

func writeDigestManifest(b *strings.Builder, outDir string) {
	b.WriteString("## 确定性摘要（来自 logs/determinism-digest.log）\n\n")
	p := pathOut(outDir, "logs", "determinism-digest.log")
	if !exists(p) {
		b.WriteString("- 未运行/未生成。\n\n")
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(b, "- 读取失败：%v\n\n", err)
		return
	}
	b.WriteString("```text\n")
	b.WriteString(strings.TrimRight(string(data), "\n"))
	b.WriteString("\n```\n\n")
}

func writeTestsManifest(b *strings.Builder, outDir string) {
	b.WriteString("## 测试与检查（来自 logs/tests-summary.json / full-tests.log / checks.log）\n\n")
	p := pathOut(outDir, "logs", "tests-summary.json")
	if !exists(p) {
		b.WriteString("- 未运行/未生成。\n\n")
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(b, "- 读取失败：%v\n\n", err)
		return
	}
	var s TestSummary
	if err := json.Unmarshal(data, &s); err != nil {
		fmt.Fprintf(b, "- 解析失败：%v\n\n", err)
		return
	}
	fmt.Fprintf(b, "- 全量测试 `go tool nsgo test ./...`：exit=%d\n", s.FullTestsExit)
	if log, err := os.ReadFile(pathOut(outDir, "logs", "full-tests.log")); err == nil {
		pass, fail, skip := parseGoTestStats(string(log))
		fmt.Fprintf(b, "  - 日志标记统计：PASS/ok=%d FAIL=%d SKIP=%d\n", pass, fail, skip)
	}
	keys := make([]string, 0, len(s.ChecksExit))
	for k := range s.ChecksExit {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "- `%s`：exit=%d\n", k, s.ChecksExit[k])
	}
	b.WriteString("\n")
}
