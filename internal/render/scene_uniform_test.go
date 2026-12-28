package render

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

// TestSceneUniformLayoutContract is the single place that pins the shared
// scene uniform layout: field order, byte size, and the offsets written by
// draw.go. Shader modules keep their own value/preview/season behaviour tests.
func TestSceneUniformLayoutContract(t *testing.T) {
	wantFields := []string{
		"sun_dir", "sun_color", "ambient", "sky", "misc", "fade", "extra",
		"fog_color", "layout", "day_shadow", "surface", "atmosphere", "wind", "night",
	}
	if sceneUniformSize != len(wantFields)*16 {
		t.Fatalf("sceneUniformSize = %d, want %d (%d vec4s)", sceneUniformSize, len(wantFields)*16, len(wantFields))
	}

	structRE := regexp.MustCompile(`(?s)struct SceneUniform\s*\{(.*?)\}`)
	fieldRE := regexp.MustCompile(`(?m)^\s*([a-z_][a-z0-9_]*)\s*:\s*vec4<f32>\s*,`)
	checkBlock := func(name, src string) {
		t.Helper()
		m := structRE.FindStringSubmatch(src)
		if m == nil {
			t.Fatalf("%s WGSL missing struct SceneUniform", name)
		}
		matches := fieldRE.FindAllStringSubmatch(m[1], -1)
		fields := make([]string, len(matches))
		for i, fm := range matches {
			fields[i] = fm[1]
		}
		if len(fields) != len(wantFields) {
			t.Fatalf("%s SceneUniform fields = %v, want %v", name, fields, wantFields)
		}
		for i := range wantFields {
			if fields[i] != wantFields[i] {
				t.Fatalf("%s SceneUniform field %d = %q, want %q (full %v)", name, i, fields[i], wantFields[i], fields)
			}
		}
	}
	checkBlock("common", commonWGSL)
	checkBlock("terrain", terrainWGSL)
	checkBlock("water", waterWGSL)
	checkBlock("props", propsWGSL)
	checkBlock("composite", compositeWGSL)
	checkBlock("post", postWGSL)
	checkBlock("shadowMask", shadowMaskWGSL)
	checkBlock("contact", contactWGSL)
	checkBlock("shadowApply", shadowApplyWGSL)

	// The production writer must fill every field at its vec4 offset, in order.
	drawSrc, err := os.ReadFile("draw.go")
	if err != nil {
		t.Fatal(err)
	}
	putRE := regexp.MustCompile(`put4\((\d+),`)
	matches := putRE.FindAllSubmatch(drawSrc, -1)
	if len(matches) != len(wantFields) {
		t.Fatalf("draw.go put4 calls = %d, want %d (one per SceneUniform field)", len(matches), len(wantFields))
	}
	for i, m := range matches {
		off, err := strconv.Atoi(string(m[1]))
		if err != nil {
			t.Fatalf("draw.go put4 offset %q: %v", m[1], err)
		}
		want := i * 16
		if off != want {
			t.Fatalf("draw.go put4 call %d offset = %d, want %d (field %s)", i, off, want, wantFields[i])
		}
	}
}
