package main

import (
	"bufio"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// checkPNG decodes the full PNG, checks dimensions, a non-empty world and the
// same edge-band black-capture guard as artCheckFrameEdges (8px band, <=1%).
func checkPNG(path string, wantW, wantH int) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open png: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return fmt.Errorf("decode png: %w", err)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if wantW > 0 && (w != wantW || h != wantH) {
		// Recipes are authored against the 2x review machine (2880x1800 for a
		// 1440x900 logical window). 1x displays (1440x900) keep the exact same
		// framing at half the pixel count; accept that backing-scale equivalent
		// so evidence can be collected on either machine without mixing caches
		// (platform fingerprint still includes the display).
		halfOK := wantW%2 == 0 && wantH%2 == 0 && w == wantW/2 && h == wantH/2
		if !halfOK {
			return fmt.Errorf("png size %dx%d, want %dx%d (or %dx%d on 1x display)", w, h, wantW, wantH, wantW/2, wantH/2)
		}
	}
	if w < 1200 || h < 700 {
		return fmt.Errorf("png too small: %dx%d", w, h)
	}
	rgba, ok := img.(*image.RGBA)
	if !ok {
		rgba = image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				rgba.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
			}
		}
	}
	const band = 8
	bad := 0
	isBlack := func(x, y int) bool {
		i := rgba.PixOffset(x, y)
		return rgba.Pix[i] == 0 && rgba.Pix[i+1] == 0 && rgba.Pix[i+2] == 0
	}
	for y := 0; y < h; y++ {
		for x := 0; x < band && x < w; x++ {
			if isBlack(x, y) {
				bad++
			}
		}
		for x := w - band; x < w; x++ {
			if x >= 0 && isBlack(x, y) {
				bad++
			}
		}
	}
	for x := 0; x < w; x++ {
		for y := 0; y < band && y < h; y++ {
			if isBlack(x, y) {
				bad++
			}
		}
		for y := h - band; y < h; y++ {
			if y >= 0 && isBlack(x, y) {
				bad++
			}
		}
	}
	border := 2 * band * (w + h)
	if bad*100 > border {
		return fmt.Errorf("black capture border: %d/%d edge pixels pure black (>1%%)", bad, border)
	}
	// World-pixel variety check (same sampling rule as artCheckWorldPixels).
	seen := make(map[[3]byte]int)
	samples := 0
	stepY := h / 120
	if stepY < 1 {
		stepY = 1
	}
	stepX := w / 160
	if stepX < 1 {
		stepX = 1
	}
	for y := h * 14 / 100; y < h*86/100; y += stepY {
		for x := w * 6 / 100; x < w*94/100; x += stepX {
			i := rgba.PixOffset(x, y)
			seen[[3]byte{rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2]}]++
			samples++
		}
	}
	if samples < 400 || len(seen) < 80 {
		return fmt.Errorf("world layer looks blank: samples=%d distinct=%d", samples, len(seen))
	}
	return nil
}

func logContainsLineWith(log string, needles ...string) bool {
	for _, line := range strings.Split(log, "\n") {
		ok := true
		for _, n := range needles {
			if !strings.Contains(line, n) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func findArtLogLine(log, kind string) string {
	for _, line := range strings.Split(log, "\n") {
		if strings.Contains(line, kind) {
			return line
		}
	}
	return ""
}

var degradeRe = regexp.MustCompile(`degrade=([^\s]+)`)

func degradeIsNoneInLine(line string) bool {
	m := degradeRe.FindStringSubmatch(line)
	return len(m) == 2 && m[1] == "none"
}

func validateJobOutputs(spec ValidateSpec, outDir string, outputs []string, logRel string) error {
	logBytes, err := os.ReadFile(filepath.Join(outDir, logRel))
	if err != nil {
		return fmt.Errorf("read log: %w", err)
	}
	log := string(logBytes)
	if strings.Contains(log, "--- FAIL") || strings.Contains(log, "FAIL\t") {
		return fmt.Errorf("log reports test failure")
	}
	switch spec.Kind {
	case "art", "preset":
		var needle, keyNeedle string
		if spec.Kind == "art" {
			needle = "art shot: name=" + spec.ExpectScene
			keyNeedle = "art shot:"
		} else {
			needle = "art preset shot: preset=" + spec.ExpectPreset
			keyNeedle = "art preset shot:"
		}
		line := ""
		for _, l := range strings.Split(log, "\n") {
			if strings.Contains(l, needle) || (spec.Kind == "preset" && strings.Contains(l, keyNeedle) && strings.Contains(l, "preset="+spec.ExpectPreset)) {
				line = l
				break
			}
		}
		if line == "" {
			return fmt.Errorf("log missing %q", needle)
		}
		// The preset fixture locks the same animation phase internally but its
		// historical log line does not print elapsed=; only the art-* fixture
		// reports it. Do not reject preset evidence for a missing field the
		// fixture never emitted.
		if spec.Kind != "preset" && spec.ExpectElapsed && !strings.Contains(line, "elapsed=11.9900s") {
			return fmt.Errorf("log missing elapsed=11.9900s: %s", line)
		}
		if spec.RequireLayers {
			if !strings.Contains(line, "layers="+spec.ExpectLayers) {
				return fmt.Errorf("log layers mismatch, want layers=%s: %s", spec.ExpectLayers, line)
			}
		} else if spec.ExpectLayers != "" && strings.Contains(line, "layers=") && !strings.Contains(line, "layers="+spec.ExpectLayers) {
			return fmt.Errorf("log layers mismatch, want layers=%s: %s", spec.ExpectLayers, line)
		}
		if spec.ExpectSeason != "" && !strings.Contains(line, "season="+spec.ExpectSeason) {
			return fmt.Errorf("log season mismatch, want season=%s: %s", spec.ExpectSeason, line)
		}
		if spec.ExpectDegrade && !degradeIsNoneInLine(line) {
			return fmt.Errorf("log degrade is not none: %s", line)
		}
	case "art017", "extra_scene":
		needle := spec.LogNeedle + " name=" + spec.ExpectScene
		if spec.Kind == "art017" || spec.LogNeedle == "" {
			needle = "art017 shot: name=" + spec.ExpectScene
		}
		line := ""
		for _, l := range strings.Split(log, "\n") {
			if strings.Contains(l, needle) {
				line = l
				break
			}
		}
		if line == "" {
			return fmt.Errorf("log missing %q", needle)
		}
		if spec.ExpectLayers != "" && !strings.Contains(line, "layers="+spec.ExpectLayers) {
			return fmt.Errorf("log layers mismatch, want layers=%s: %s", spec.ExpectLayers, line)
		}
		if spec.ExpectDegrade && !degradeIsNoneInLine(line) {
			return fmt.Errorf("log degrade is not none: %s", line)
		}
	case "motion":
		summary := spec.MotionSummary
		if summary == "" {
			summary = "shadow motion:"
		}
		if !strings.Contains(log, summary) || !strings.Contains(log, "across "+fmt.Sprint(spec.MotionFrames)+" frames") {
			return fmt.Errorf("motion log missing rejected-reads summary %q across %d frames", summary, spec.MotionFrames)
		}
		if !logContainsLineWith(log, summary) {
			return fmt.Errorf("motion log summary line missing")
		}
		linePrefix := spec.MotionLinePrefix
		if linePrefix == "" {
			linePrefix = "SHADOW group="
		}
		shadowLines := 0
		for _, l := range strings.Split(log, "\n") {
			if !strings.Contains(l, linePrefix) {
				continue
			}
			shadowLines++
			if !degradeIsNoneInLine(l) {
				return fmt.Errorf("motion line with degrade != none: %s", l)
			}
		}
		if shadowLines < spec.MotionFrames {
			return fmt.Errorf("motion log has %d motion lines, want %d", shadowLines, spec.MotionFrames)
		}
	}
	for _, rel := range outputs {
		path := filepath.Join(outDir, rel)
		if strings.HasSuffix(rel, ".png") {
			if err := checkPNG(path, spec.Width, spec.Height); err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
		} else if info, err := os.Stat(path); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		} else if info.Size() == 0 {
			return fmt.Errorf("%s: empty output", rel)
		}
	}
	return nil
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}
