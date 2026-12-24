package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ValidateSpec struct {
	Kind          string
	Width         int
	Height        int
	ExpectScene   string
	ExpectPreset  string
	ExpectLayers  string
	ExpectSeason  string
	ExpectDegrade bool
	ExpectElapsed bool
	RequireLayers bool
	MotionDir     string
	MotionFrames  int
	MotionGroups  map[string]int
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
	var out []string
	if n := groups["clear"]; n > 0 {
		names := []string{"01-before.png", "02-cottage.png", "03-village.png"}
		for i := 0; i < n && i < len(names); i++ {
			out = append(out, filepathJoin("motion-shadow", "clear", names[i]))
		}
	}
	for i := 0; i < groups["orbit"]; i++ {
		out = append(out, filepathJoin("motion-shadow", "orbit", fmt.Sprintf("orbit-%02d.png", i)))
	}
	for i := 0; i < groups["clock"]; i++ {
		out = append(out, filepathJoin("motion-shadow", "clock", fmt.Sprintf("clock-%02d-%02d%02d.png", i, 8+i/2, (i%2)*30)))
	}
	return out
}

func buildMotionJob(r *Recipe, candDir, outDir string) Job {
	groups := r.Motion.Groups
	if len(groups) == 0 {
		groups = map[string]int{"clear": 3, "orbit": 13, "clock": 21}
	}
	outputs := motionExpectedFiles(groups)
	// Validate every motion frame plus the log through the outputs list.
	return Job{
		ID:       "motion-shadow",
		Section:  "motion",
		Side:     "candidate",
		Workdir:  candDir,
		TestName: r.Motion.Test,
		Env: map[string]string{
			"VALLEYHAVEN_MOTION_DIR": filepathJoin(outDir, "motion-shadow"),
		},
		Outputs:     outputs,
		LogRel:      "logs/motion-shadow.log",
		Cacheable:   false,
		Timeout:     22 * time.Minute,
		TestTimeout: "20m",
		Retries:     1,
		Exclusive:   true,
		Validate: ValidateSpec{
			Kind:  "motion",
			Width: r.ExpectedWidth, Height: r.ExpectedHeight,
			MotionDir:     filepathJoin(outDir, "motion-shadow"),
			MotionFrames:  r.Motion.Frames,
			MotionGroups:  groups,
			ExpectDegrade: true,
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
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].ID < jobs[j].ID })
	return jobs
}
