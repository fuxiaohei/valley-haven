package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ValidateSpec struct {
	Kind             string
	Width            int
	Height           int
	ExpectScene      string
	ExpectPreset     string
	ExpectLayers     string
	ExpectSeason     string
	ExpectDegrade    bool
	ExpectElapsed    bool
	RequireLayers    bool
	MotionDir        string
	MotionFrames     int
	MotionGroups     map[string]int
	MotionSummary    string
	MotionLinePrefix string
	LogNeedle        string
}

type Job struct {
	ID          string
	Section     string
	Side        string
	Workdir     string
	TestName    string
	Command     []string
	Env         map[string]string
	Outputs     []string // relative to out dir
	LogRel      string   // relative to out dir
	Cacheable   bool
	Timeout     time.Duration
	TestTimeout string
	Retries     int
	Validate    ValidateSpec
	Exclusive   bool
	Force       bool
}

func sceneTimeFileName(sceneName, timeLabel string) string {
	if timeLabel == "1005" {
		return sceneName + ".png"
	}
	return sceneName + "-" + timeLabel + ".png"
}

func nsgoTestCommand(testName, timeout string) []string {
	return []string{"go", "tool", "nsgo", "test", "-target", "macos", "-v", "-timeout", timeout, "-run", "^" + testName + "$", "./internal/app"}
}

func cloneEnv(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func baseStaticJob(r *Recipe, id, side, workdir, sceneKey, timeLabel string, outDir string, layers string, season int, presetKey string) Job {
	w, h := r.ExpectedWidth, r.ExpectedHeight
	if presetKey != "" {
		shotName := "preset-" + presetKey + ".png"
		shotRel := filepathJoin("after", shotName)
		if side == "base" {
			shotRel = filepathJoin("before", shotName)
		}
		env := map[string]string{
			"VALLEYHAVEN_ART_PRESET": presetKey,
			"VALLEYHAVEN_SHOT":       filepathJoin(outDir, shotRel),
		}
		if side == "base" {
			env["VALLEYHAVEN_ART_TIME"] = "10:05"
		}
		prefix := "after"
		if side == "base" {
			prefix = "before"
		}
		name := "preset-" + presetKey
		return Job{
			ID:          fmt.Sprintf("%s-%s", prefix, name),
			Section:     "scenes",
			Side:        side,
			Workdir:     workdir,
			TestName:    "TestArtPresetRenders",
			Env:         env,
			Outputs:     []string{shotRel},
			LogRel:      filepathJoin("logs", prefix+"-"+name+".log"),
			Cacheable:   true,
			Timeout:     12 * time.Minute,
			TestTimeout: "10m",
			Retries:     3,
			Validate: ValidateSpec{
				Kind:  "preset",
				Width: w, Height: h,
				ExpectPreset:  presetKey,
				ExpectLayers:  "contact,shade,dir",
				ExpectDegrade: side != "base",
				ExpectElapsed: true,
				RequireLayers: side != "base",
			},
		}
	}
	_, _ = sceneKey, season
	scene, ok := r.scene(sceneKey)
	if !ok {
		panic("unknown scene " + sceneKey)
	}
	ts, ok := r.timeSpec(timeLabel)
	if !ok {
		panic("unknown time " + timeLabel)
	}
	prefix := "after"
	dir := "after"
	if side == "base" {
		prefix = "before"
		dir = "before"
	}
	shotName := sceneTimeFileName(scene.Name, timeLabel)
	shotRel := filepathJoin(dir, shotName)
	env := map[string]string{
		"VALLEYHAVEN_ART":  sceneKey,
		"VALLEYHAVEN_SHOT": filepathJoin(outDir, shotRel),
	}
	if side == "base" {
		env["VALLEYHAVEN_ART_TIME"] = ts.HHMM
	}
	if layers != "" {
		env["VALLEYHAVEN_SHADOW_LAYERS"] = layers
	}
	if season > 0 {
		env["VALLEYHAVEN_ART_SEASON"] = fmt.Sprint(season)
	}
	logName := prefix + "-" + strings.TrimSuffix(shotName, "-"+timeLabel+".png")
	if timeLabel == "1005" {
		logName = prefix + "-" + scene.Name
	} else {
		logName = prefix + "-" + scene.Name + "-" + timeLabel
	}
	return Job{
		ID:          fmt.Sprintf("%s-%s-%s", prefix, sceneKey, timeLabel),
		Section:     "scenes",
		Side:        side,
		Workdir:     workdir,
		TestName:    "TestArtRenders",
		Env:         env,
		Outputs:     []string{shotRel},
		LogRel:      filepathJoin("logs", logName+".log"),
		Cacheable:   true,
		Timeout:     12 * time.Minute,
		TestTimeout: "10m",
		Retries:     3,
		Validate: ValidateSpec{
			Kind:  "art",
			Width: w, Height: h,
			ExpectScene:   scene.Name,
			ExpectLayers:  firstNonEmpty(layers, "contact,shade,dir"),
			ExpectSeason:  seasonString(season),
			ExpectDegrade: side != "base",
			ExpectElapsed: true,
			RequireLayers: side != "base",
		},
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func seasonString(season int) string {
	if season <= 0 {
		return ""
	}
	return fmt.Sprint(season)
}

func filepathJoin(elem ...string) string {
	return strings.Join(cleanPathElems(elem), "/")
}

func cleanPathElems(elem []string) []string {
	out := make([]string, 0, len(elem))
	for _, e := range elem {
		e = strings.TrimPrefix(strings.ReplaceAll(e, "\\", "/"), "./")
		e = strings.TrimSuffix(e, "/")
		if e != "" {
			out = append(out, e)
		}
	}
	return out
}

// buildExtraSceneJobs renders the newer fixed fixture scenes through
// TestArt017Scenes for before (baseline + fixture patch) and after (candidate).
func buildExtraSceneJobs(r *Recipe, candDir, baseDir, outDir string) []Job {
	if len(r.ExtraScenes) == 0 {
		return nil
	}
	var jobs []Job
	for _, side := range []string{"base", "candidate"} {
		wd := candDir
		prefix := "after"
		if side == "base" {
			wd = baseDir
			prefix = "before"
		}
		for _, ex := range r.ExtraScenes {
			if side == "base" && ex.CandidateOnly {
				continue
			}
			shotRel := filepathJoin(prefix, ex.Name+".png")
			env := map[string]string{
				r.ExtraSceneEnv:    ex.Key,
				"VALLEYHAVEN_SHOT": filepathJoin(outDir, shotRel),
			}
			if ex.NoHud {
				env[r.ExtraSceneNoHud] = "1"
			}
			jobs = append(jobs, Job{
				ID:          fmt.Sprintf("%s-extra-%s", prefix, ex.Key),
				Section:     "scenes",
				Side:        side,
				Workdir:     wd,
				TestName:    r.ExtraSceneTest,
				Env:         env,
				Outputs:     []string{shotRel},
				LogRel:      filepathJoin("logs", prefix+"-"+ex.Name+".log"),
				Cacheable:   true,
				Timeout:     12 * time.Minute,
				TestTimeout: "10m",
				Retries:     3,
				Validate: ValidateSpec{
					Kind:          "extra_scene",
					Width:         r.ExpectedWidth,
					Height:        r.ExpectedHeight,
					ExpectScene:   ex.Name,
					ExpectLayers:  "contact,shade,dir",
					ExpectDegrade: true,
					LogNeedle:     r.ExtraSceneLog,
				},
			})
		}
	}
	return jobs
}

// buildSceneJobs returns before (base worktree) and after (candidate) static
// shots: five scenes x five times plus the two terrain presets.
func buildSceneJobs(r *Recipe, candDir, baseDir, outDir string) []Job {
	var jobs []Job
	for _, side := range []string{"base", "candidate"} {
		wd := candDir
		if side == "base" {
			wd = baseDir
		}
		for _, s := range r.Scenes {
			for _, t := range r.Times {
				jobs = append(jobs, baseStaticJob(r, "", side, wd, s.Key, t.Label, outDir, "", 0, ""))
			}
		}
		for _, p := range r.Presets {
			jobs = append(jobs, baseStaticJob(r, "", side, wd, "", "1005", outDir, "", 0, p.Key))
		}
	}
	jobs = append(jobs, buildExtraSceneJobs(r, candDir, baseDir, outDir)...)
	for i := range jobs {
		jobs[i].Section = "scenes"
	}
	return jobs
}

func buildLayerJobs(r *Recipe, candDir, outDir string) []Job {
	var jobs []Job
	for _, v := range r.LayerVariants {
		for _, sceneKey := range r.LayerScenes {
			scene, ok := r.scene(sceneKey)
			if !ok {
				panic("unknown layer scene " + sceneKey)
			}
			shotRel := filepathJoin("stages", "layers", v.Dir, scene.Name+".png")
			env := map[string]string{
				"VALLEYHAVEN_ART":           sceneKey,
				"VALLEYHAVEN_SHOT":          filepathJoin(outDir, shotRel),
				"VALLEYHAVEN_SHADOW_LAYERS": v.Layers,
			}
			logName := "layer-" + v.Dir + "-" + sceneKey + ".log"
			jobs = append(jobs, Job{
				ID:          "layer-" + v.Dir + "-" + sceneKey,
				Section:     "layers",
				Side:        "candidate",
				Workdir:     candDir,
				TestName:    "TestArtRenders",
				Env:         env,
				Outputs:     []string{shotRel},
				LogRel:      filepathJoin("logs", logName),
				Cacheable:   true,
				Timeout:     12 * time.Minute,
				TestTimeout: "10m",
				Retries:     3,
				Validate: ValidateSpec{
					Kind:  "art",
					Width: r.ExpectedWidth, Height: r.ExpectedHeight,
					ExpectScene:   scene.Name,
					ExpectLayers:  v.Layers,
					ExpectDegrade: true,
					ExpectElapsed: true,
					RequireLayers: true,
				},
			})
		}
	}
	return jobs
}

func buildSeasonJobs(r *Recipe, candDir, outDir string) []Job {
	var jobs []Job
	for _, sv := range r.SeasonVariants {
		for _, sceneKey := range r.SeasonScenes {
			scene, ok := r.scene(sceneKey)
			if !ok {
				panic("unknown season scene " + sceneKey)
			}
			shotRel := filepathJoin("stages", "l3", "season", sv.Dir, scene.Name+".png")
			env := map[string]string{
				"VALLEYHAVEN_ART":           sceneKey,
				"VALLEYHAVEN_SHOT":          filepathJoin(outDir, shotRel),
				"VALLEYHAVEN_ART_SEASON":    fmt.Sprint(sv.Season),
				"VALLEYHAVEN_SHADOW_LAYERS": "contact,shade,dir",
			}
			jobs = append(jobs, Job{
				ID:          fmt.Sprintf("season-%s-%s", sv.Dir, sceneKey),
				Section:     "season",
				Side:        "candidate",
				Workdir:     candDir,
				TestName:    "TestArtRenders",
				Env:         env,
				Outputs:     []string{shotRel},
				LogRel:      filepathJoin("logs", fmt.Sprintf("season-%s-%s.log", sceneKey, sv.Dir)),
				Cacheable:   true,
				Timeout:     12 * time.Minute,
				TestTimeout: "10m",
				Retries:     3,
				Validate: ValidateSpec{
					Kind:  "art",
					Width: r.ExpectedWidth, Height: r.ExpectedHeight,
					ExpectScene:   scene.Name,
					ExpectLayers:  "contact,shade,dir",
					ExpectSeason:  fmt.Sprint(sv.Season),
					ExpectDegrade: true,
					ExpectElapsed: true,
					RequireLayers: true,
				},
			})
		}
	}
	return jobs
}

func motionExpectedFiles(groups map[string]int) []string {
	return motionExpectedFilesFor(legacyMotionFiles(groups))
}

func motionExpectedFilesFor(files map[string][]string) []string {
	var out []string
	for _, group := range motionGroupOrderFor(files) {
		out = append(out, motionGroupOutputsFor(files, group)...)
	}
	return out
}

func buildMotionJob(r *Recipe, candDir, outDir string) Job {
	files := motionFilesFor(r)
	groups := map[string]int{}
	for g, fs := range files {
		groups[g] = len(fs)
	}
	outputs := motionExpectedFilesFor(files)
	// Validate every motion frame plus the log through the outputs list.
	return Job{
		ID:       "motion-shadow",
		Section:  "motion",
		Side:     "candidate",
		Workdir:  candDir,
		TestName: r.Motion.Test,
		Env: map[string]string{
			r.Motion.dirEnv():   filepathJoin(outDir, "motion-shadow"),
			r.Motion.noHudEnv(): "1",
		},
		Outputs:     outputs,
		LogRel:      "logs/motion-shadow.log",
		Cacheable:   false,
		Timeout:     22 * time.Minute,
		TestTimeout: "20m",
		Retries:     1,
		Exclusive:   true,
		Validate: ValidateSpec{
			Kind:             "motion",
			Width:            r.ExpectedWidth,
			Height:           r.ExpectedHeight,
			MotionDir:        filepathJoin(outDir, "motion-shadow"),
			MotionFrames:     r.Motion.Frames,
			MotionGroups:     groups,
			ExpectDegrade:    true,
			MotionSummary:    r.Motion.summaryPrefix(),
			MotionLinePrefix: r.Motion.linePrefix(),
		},
	}
}

func alignmentJobs(r *Recipe, candDir, tmpOut string) []Job {
	var jobs []Job
	for _, s := range r.Scenes {
		for _, t := range r.Times {
			shotRel := filepathJoin("pass-b", filepath.Base(sceneTimeFileName(s.Name, t.Label)))
			env := map[string]string{
				"VALLEYHAVEN_ART":  s.Key,
				"VALLEYHAVEN_SHOT": filepathJoin(tmpOut, shotRel),
			}
			jobs = append(jobs, Job{
				ID:          "align-" + s.Key + "-" + t.Label,
				Section:     "align",
				Side:        "candidate",
				Workdir:     candDir,
				TestName:    "TestArtRenders",
				Env:         env,
				Outputs:     []string{shotRel},
				LogRel:      filepathJoin("logs", fmt.Sprintf("align-%s-%s.log", s.Key, t.Label)),
				Cacheable:   false,
				Timeout:     12 * time.Minute,
				TestTimeout: "10m",
				Retries:     2,
				Validate: ValidateSpec{
					Kind:  "art",
					Width: r.ExpectedWidth, Height: r.ExpectedHeight,
					ExpectScene:   s.Name,
					ExpectLayers:  "contact,shade,dir",
					ExpectDegrade: true,
					ExpectElapsed: true,
					RequireLayers: true,
				},
			})
		}
	}
	for _, p := range r.Presets {
		shotRel := filepathJoin("pass-b", "preset-"+p.Key+".png")
		env := map[string]string{
			"VALLEYHAVEN_ART_PRESET": p.Key,
			"VALLEYHAVEN_SHOT":       filepathJoin(tmpOut, shotRel),
		}
		jobs = append(jobs, Job{
			ID:          "align-preset-" + p.Key,
			Section:     "align",
			Side:        "candidate",
			Workdir:     candDir,
			TestName:    "TestArtPresetRenders",
			Env:         env,
			Outputs:     []string{shotRel},
			LogRel:      filepathJoin("logs", fmt.Sprintf("align-preset-%s.log", p.Key)),
			Cacheable:   false,
			Timeout:     12 * time.Minute,
			TestTimeout: "10m",
			Retries:     2,
			Validate: ValidateSpec{
				Kind:  "preset",
				Width: r.ExpectedWidth, Height: r.ExpectedHeight,
				ExpectPreset:  p.Key,
				ExpectLayers:  "contact,shade,dir",
				ExpectDegrade: true,
				ExpectElapsed: true,
				RequireLayers: true,
			},
		})
	}
	for _, ex := range r.ExtraScenes {
		if ex.CandidateOnly {
			continue
		}
		shotRel := filepathJoin("pass-b", ex.Name+".png")
		env := map[string]string{
			r.ExtraSceneEnv:    ex.Key,
			"VALLEYHAVEN_SHOT": filepathJoin(tmpOut, shotRel),
		}
		if ex.NoHud {
			env[r.ExtraSceneNoHud] = "1"
		}
		jobs = append(jobs, Job{
			ID:          "align-extra-" + ex.Key,
			Section:     "align",
			Side:        "candidate",
			Workdir:     candDir,
			TestName:    r.ExtraSceneTest,
			Env:         env,
			Outputs:     []string{shotRel},
			LogRel:      filepathJoin("logs", fmt.Sprintf("align-extra-%s.log", ex.Key)),
			Cacheable:   false,
			Timeout:     12 * time.Minute,
			TestTimeout: "10m",
			Retries:     2,
			Validate: ValidateSpec{
				Kind:          "extra_scene",
				Width:         r.ExpectedWidth,
				Height:        r.ExpectedHeight,
				ExpectScene:   ex.Name,
				ExpectLayers:  "contact,shade,dir",
				ExpectDegrade: true,
				LogNeedle:     r.ExtraSceneLog,
			},
		})
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].ID < jobs[j].ID })
	return jobs
}
