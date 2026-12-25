package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"strings"
)

//go:embed recipes/*.json patches/*.patch
var assets embed.FS

type Recipe struct {
	Version         string            `json:"version"`
	Output          string            `json:"output"`
	BaseRef         string            `json:"base_ref"`
	BasePatch       string            `json:"base_patch"`
	ExpectedWidth   int               `json:"expected_width"`
	ExpectedHeight  int               `json:"expected_height"`
	Scenes          []SceneSpec       `json:"scenes"`
	Presets         []PresetSpec      `json:"presets"`
	Times           []TimeSpec        `json:"times"`
	LayerVariants   []LayerVariant    `json:"layer_variants"`
	LayerScenes     []string          `json:"layer_scenes"`
	SeasonVariants  []SeasonVariant   `json:"season_variants"`
	SeasonScenes    []string          `json:"season_scenes"`
	PerfScenes      []string          `json:"perf_scenes"`
	PerfRounds      int               `json:"perf_rounds"`
	PerfConfigs     []PerfConfig      `json:"perf_configs"`
	Motion          MotionSpec        `json:"motion"`
	ObsCrops        []CropSpec        `json:"observation_crops"`
	LayerCrops      []LayerCropSpec   `json:"layer_crops"`
	Notes           []string          `json:"notes"`
	Untested        []string          `json:"untested"`
	Sections        []string          `json:"sections"`
	ExtraScenes     []ExtraScene      `json:"extra_scenes"`
	DigestAllowDiff bool              `json:"digest_allow_diff"`
	ExtraPerf       []ExtraPerf       `json:"extra_perf"`
	MetricsTest     string            `json:"metrics_test"`
	MetricsEnv      map[string]string `json:"metrics_env"`
	MetricsLog      string            `json:"metrics_log"`
	ExtraSceneTest  string            `json:"extra_scene_test"`
	ExtraSceneEnv   string            `json:"extra_scene_env"`
	ExtraSceneNoHud string            `json:"extra_scene_no_hud_env"`
	ExtraSceneLog   string            `json:"extra_scene_log_prefix"`
}

type ExtraPerf struct {
	Name string `json:"name"`
	Side string `json:"side"`
	Test string `json:"test"`
}

// ExtraScene is an additional fixed screenshot fixture (for newer plans)
// rendered through a named test env key into before/after under its own name.
type ExtraScene struct {
	Key           string `json:"key"`
	Name          string `json:"name"`
	CandidateOnly bool   `json:"candidate_only"`
	NoHud         bool   `json:"no_hud"`
}

type SceneSpec struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Camera      string `json:"camera"`
	Description string `json:"description"`
}

type PresetSpec struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Camera string `json:"camera"`
}

type TimeSpec struct {
	Label string `json:"label"`
	HHMM  string `json:"hhmm"`
}

type LayerVariant struct {
	Label  string `json:"label"`
	Layers string `json:"layers"`
	Dir    string `json:"dir"`
}

type SeasonVariant struct {
	Season int    `json:"season"`
	Label  string `json:"label"`
	Dir    string `json:"dir"`
}

type PerfConfig struct {
	Name   string `json:"name"`
	Side   string `json:"side"`
	Layers string `json:"layers"`
}

type MotionSpec struct {
	Test       string              `json:"test"`
	Frames     int                 `json:"frames"`
	Groups     map[string]int      `json:"groups"`
	GroupFiles map[string][]string `json:"group_files"`
	GroupEnv   string              `json:"group_env"`
	DirEnv     string              `json:"dir_env"`
	Summary    string              `json:"summary"`
	LinePrefix string              `json:"line_prefix"`
	NoHudEnv   string              `json:"no_hud_env"`
}

func (m MotionSpec) groupEnv() string {
	if m.GroupEnv != "" {
		return m.GroupEnv
	}
	return "VALLEYHAVEN_MOTION_GROUP"
}

func (m MotionSpec) dirEnv() string {
	if m.DirEnv != "" {
		return m.DirEnv
	}
	return "VALLEYHAVEN_MOTION_DIR"
}

func (m MotionSpec) summaryPrefix() string {
	if m.Summary != "" {
		return m.Summary
	}
	return "shadow motion:"
}

func (m MotionSpec) linePrefix() string {
	if m.LinePrefix != "" {
		return m.LinePrefix
	}
	return "SHADOW group="
}

func (m MotionSpec) noHudEnv() string {
	if m.NoHudEnv != "" {
		return m.NoHudEnv
	}
	return "VALLEYHAVEN_ART017_NO_HUD"
}

type CropSpec struct {
	Name   string     `json:"name"`
	File   string     `json:"file"`
	Rect   [4]float64 `json:"rect"`
	Suffix string     `json:"suffix"`
}

type LayerCropSpec struct {
	Name  string `json:"name"`
	Scene string `json:"scene"`
	Crop  string `json:"crop"`
}

func loadRecipe(name string) (*Recipe, []byte, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "0.1.6"
	}
	data, err := assets.ReadFile(path.Join("recipes", name+".json"))
	if err != nil {
		return nil, nil, fmt.Errorf("recipe %q not found: %w", name, err)
	}
	var r Recipe
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, nil, fmt.Errorf("recipe %q: %w", name, err)
	}
	if r.BaseRef == "" || r.Output == "" || r.BasePatch == "" {
		return nil, nil, fmt.Errorf("recipe %q: base_ref, output and base_patch are required", name)
	}
	patch, err := assets.ReadFile(r.BasePatch)
	if err != nil {
		return nil, nil, fmt.Errorf("recipe %q: base patch %q: %w", name, r.BasePatch, err)
	}
	if r.ExpectedWidth == 0 {
		r.ExpectedWidth = 2880
	}
	if r.ExpectedHeight == 0 {
		r.ExpectedHeight = 1800
	}
	if r.PerfRounds == 0 {
		r.PerfRounds = 3
	}
	if r.Motion.Frames == 0 {
		r.Motion.Frames = 37
	}
	if r.MetricsLog == "" {
		r.MetricsLog = "art017-metrics.log"
	}
	if r.ExtraSceneTest == "" {
		r.ExtraSceneTest = "TestArt017Scenes"
	}
	if r.ExtraSceneEnv == "" {
		r.ExtraSceneEnv = "VALLEYHAVEN_ART017"
	}
	if r.ExtraSceneNoHud == "" {
		r.ExtraSceneNoHud = "VALLEYHAVEN_ART017_NO_HUD"
	}
	if r.ExtraSceneLog == "" {
		r.ExtraSceneLog = "art017 shot:"
	}
	return &r, patch, nil
}

func (r *Recipe) scene(key string) (SceneSpec, bool) {
	for _, s := range r.Scenes {
		if s.Key == key {
			return s, true
		}
	}
	return SceneSpec{}, false
}

func (r *Recipe) timeSpec(label string) (TimeSpec, bool) {
	for _, t := range r.Times {
		if t.Label == label {
			return t, true
		}
	}
	return TimeSpec{}, false
}

func (r *Recipe) cropSpec(name string) (CropSpec, bool) {
	for _, c := range r.ObsCrops {
		if c.Name == name {
			return c, true
		}
	}
	return CropSpec{}, false
}

func (r *Recipe) allSections() []string {
	if len(r.Sections) > 0 {
		return r.Sections
	}
	return []string{"scenes", "layers", "season", "motion", "perf", "align", "tests", "digest", "compose", "manifest", "tar"}
}

func validSectionName(s string) bool {
	for _, x := range (&Recipe{}).allSections() {
		if x == s {
			return true
		}
	}
	return false
}
