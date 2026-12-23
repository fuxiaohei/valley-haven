package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestPNG(t *testing.T, path string, w, h int, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestArtCompareBuildsLabeledSheetAndPreservesPixels(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.png")
	b := filepath.Join(dir, "b.png")
	c := filepath.Join(dir, "c.png")
	writeTestPNG(t, a, 4, 2, color.RGBA{200, 40, 20, 255})
	writeTestPNG(t, b, 4, 2, color.RGBA{20, 160, 40, 255})
	writeTestPNG(t, c, 4, 2, color.RGBA{30, 60, 220, 255})
	out := filepath.Join(dir, "compare", "overview.png")
	var stderr bytes.Buffer
	err := run([]string{
		"-out", out, "-width", "80", "-cols", "base,A,A+B",
		"-row", "art-village=" + a + "|" + b + "|" + c,
		"-row", "art-forest=" + c + "|" + a + "|" + b,
	}, &stderr)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(stderr.String(), "2 rows x 3 columns") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	// 3 columns of 80px plus 2 gaps of 12 and two 16px margins.
	if got, want := img.Bounds().Dx(), 16*2+80*3+12*2; got != want {
		t.Fatalf("sheet width = %d, want %d", got, want)
	}
	// First cell of row 1 sits at (16, 16+34+26), scaled 20x from 4x2 to 80x40.
	got := color.RGBAModel.Convert(img.At(16+5, 16+34+26+4)).(color.RGBA)
	if got != (color.RGBA{200, 40, 20, 255}) {
		t.Fatalf("cell pixel = %v, want source flat colour 200,40,20", got)
	}
}

func TestArtCompareRejectsBadInputs(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.png")
	b := filepath.Join(dir, "b.png")
	wide := filepath.Join(dir, "wide.png")
	writeTestPNG(t, a, 4, 2, color.RGBA{10, 20, 30, 255})
	writeTestPNG(t, b, 4, 2, color.RGBA{40, 50, 60, 255})
	writeTestPNG(t, wide, 8, 2, color.RGBA{70, 80, 90, 255})
	bad := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(bad, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"missing out", []string{"-cols", "a", "-row", "r=" + a}, "-out is required"},
		{"missing cols", []string{"-out", filepath.Join(dir, "o.png"), "-row", "r=" + a}, "-cols is required"},
		{"no rows", []string{"-out", filepath.Join(dir, "o.png"), "-cols", "a"}, "at least one -row"},
		{"column mismatch", []string{"-out", filepath.Join(dir, "o.png"), "-cols", "a,b", "-row", "r=" + a}, "1 images for 2 columns"},
		{"size mismatch", []string{"-out", filepath.Join(dir, "o.png"), "-cols", "a,b", "-row", "r=" + a + "|" + wide}, "image 1 is 8x2, want 4x2"},
		{"missing file", []string{"-out", filepath.Join(dir, "o.png"), "-cols", "a", "-row", "r=" + filepath.Join(dir, "nope.png")}, "nope.png"},
		{"not an image", []string{"-out", filepath.Join(dir, "o.png"), "-cols", "a", "-row", "r=" + bad}, "unknown format"},
		{"bad row spec", []string{"-out", filepath.Join(dir, "o.png"), "-cols", "a", "-row", a}, "expected label=path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			err := run(tc.args, &stderr)
			if err == nil {
				t.Fatalf("expected error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}
