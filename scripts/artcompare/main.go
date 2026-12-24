// Command artcompare builds side-by-side review sheets from same-framing PNGs.
//
// It only scales whole images proportionally and places labels outside the
// frames: no colour grading, cropping, sharpening or other retouching.
//
// Usage:
//
//	go run ./scripts/artcompare -out compare/overview.png \
//	  -cols "base,before,after" \
//	  -row "art-village=base/art-village.png|before/art-village.png|after/art-village.png" \
//	  -row "art-forest=base/art-forest.png|before/art-forest.png|after/art-forest.png"
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type rowFlag []string

func (r *rowFlag) String() string { return strings.Join(*r, ";") }

func (r *rowFlag) Set(v string) error {
	if strings.TrimSpace(v) == "" {
		return errors.New("empty -row")
	}
	*r = append(*r, v)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "artcompare: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stderr io.Writer) error {
	fs := flag.NewFlagSet("artcompare", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "output PNG path")
	cols := fs.String("cols", "", "comma-separated column labels")
	width := fs.Int("width", 480, "scaled width of each frame in pixels")
	var rows rowFlag
	fs.Var(&rows, "row", "row as label=path1|path2|... (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("-out is required")
	}
	if *width < 80 {
		return fmt.Errorf("-width %d is too small", *width)
	}
	colNames := splitTrim(*cols)
	if len(colNames) == 0 {
		return errors.New("-cols is required")
	}
	if len(rows) == 0 {
		return errors.New("at least one -row is required")
	}

	type row struct {
		label  string
		images []image.Image
	}
	parsed := make([]row, 0, len(rows))
	for _, spec := range rows {
		label, rest, ok := strings.Cut(spec, "=")
		if !ok || strings.TrimSpace(label) == "" {
			return fmt.Errorf("row %q: expected label=path1|path2", spec)
		}
		paths := splitPaths(rest)
		if len(paths) != len(colNames) {
			return fmt.Errorf("row %q: %d images for %d columns", label, len(paths), len(colNames))
		}
		var imgs []image.Image
		for _, p := range paths {
			img, err := loadImage(p)
			if err != nil {
				return fmt.Errorf("row %q: %w", label, err)
			}
			imgs = append(imgs, img)
		}
		for i := 1; i < len(imgs); i++ {
			if imgs[i].Bounds().Dx() != imgs[0].Bounds().Dx() || imgs[i].Bounds().Dy() != imgs[0].Bounds().Dy() {
				return fmt.Errorf("row %q: image %d is %dx%d, want %dx%d", label, i, imgs[i].Bounds().Dx(), imgs[i].Bounds().Dy(), imgs[0].Bounds().Dx(), imgs[0].Bounds().Dy())
			}
		}
		parsed = append(parsed, row{label: strings.TrimSpace(label), images: imgs})
	}

	const (
		margin   = 16
		colHeadH = 34
		rowHeadH = 26
		gap      = 12
	)
	// Scale factors are derived from each row's source size so aspect ratio is
	// preserved exactly; rows may contain different aspect ratios.
	cellW := *width
	rowHeights := make([]int, len(parsed))
	rowImgW := make([]int, len(parsed))
	for i, r := range parsed {
		b := r.images[0].Bounds()
		w := cellW
		h := int(float64(b.Dy())*float64(w)/float64(b.Dx()) + 0.5)
		if h < 1 {
			h = 1
		}
		rowImgW[i], rowHeights[i] = w, h
	}
	sheetW := margin*2 + len(colNames)*cellW + (len(colNames)-1)*gap
	sheetH := margin + colHeadH + len(parsed)*(rowHeadH+gap) + 0
	for _, h := range rowHeights {
		sheetH += h + 14
	}
	sheetH += margin - 14
	dst := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	bg := color.RGBA{20, 26, 24, 255}
	draw.Draw(dst, dst.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)

	textCol := color.RGBA{236, 232, 218, 255}
	muted := color.RGBA{168, 178, 168, 255}
	x0 := margin
	for ci, name := range colNames {
		x := x0 + ci*(cellW+gap)
		drawText(dst, x+4, margin+8, strings.ToUpper(name), 2, textCol)
		if ci > 0 {
			drawLine(dst, x-gap/2, margin+4, x-gap/2, sheetH-margin, muted)
		}
	}
	y := margin + colHeadH
	for ri, r := range parsed {
		drawText(dst, margin+4, y+5, strings.ToUpper(r.label), 2, textCol)
		y += rowHeadH
		for ci, img := range r.images {
			x := x0 + ci*(cellW+gap)
			scaleNearest(dst, image.Rect(x, y, x+rowImgW[ri], y+rowHeights[ri]), img)
		}
		y += rowHeights[ri] + gap + 4
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, dst); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "artcompare: wrote %s (%dx%d, %d rows x %d columns)\n", *out, sheetW, sheetH, len(parsed), len(colNames))
	return nil
}

func splitTrim(s string) []string {
	return splitOn(s, ",")
}

func splitPaths(s string) []string {
	return splitOn(s, "|")
}

func splitOn(s, sep string) []string {
	var out []string
	for _, part := range strings.Split(s, sep) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, format, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if format != "png" && format != "jpeg" {
		return nil, fmt.Errorf("%s: unsupported format %q", path, format)
	}
	return img, nil
}

func init() {
	// Register decoders referenced above without importing them for side effects
	// in other files.
	_ = jpeg.Decode
	_ = png.Decode
}

// scaleNearest resamples img into dst rectangle with nearest neighbour so
// thumbnail pixels stay faithful to the source palette.
func scaleNearest(dst *image.RGBA, rect image.Rectangle, img image.Image) {
	sb := img.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dw, dh := rect.Dx(), rect.Dy()
	for y := 0; y < dh; y++ {
		sy := sb.Min.Y + y*sh/dh
		for x := 0; x < dw; x++ {
			sx := sb.Min.X + x*sw/dw
			dst.Set(x+rect.Min.X, y+rect.Min.Y, img.At(sx, sy))
		}
	}
}

func drawLine(dst *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	if x0 == x1 {
		for y := minInt(y0, y1); y <= maxInt(y0, y1); y++ {
			dst.Set(x0, y, c)
		}
		return
	}
	for x := minInt(x0, x1); x <= maxInt(x0, x1); x++ {
		dst.Set(x, y0, c)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// drawText draws uppercase ASCII labels with a compact 5x7 bitmap font scaled
// by px, keeping the review tool free of font files or extra dependencies.
func drawText(dst *image.RGBA, x, y int, s string, px int, c color.Color) {
	cx := x
	for _, r := range s {
		glyph, ok := font5x7[r]
		if !ok {
			if r == ' ' {
				cx += 4 * px
				continue
			}
			glyph = font5x7['?']
		}
		for gy, bits := range glyph {
			for gx := 0; gx < 5; gx++ {
				if bits&(1<<uint(4-gx)) == 0 {
					continue
				}
				for dy := 0; dy < px; dy++ {
					for dx := 0; dx < px; dx++ {
						p := image.Pt(cx+gx*px+dx, y+gy*px+dy)
						if p.In(dst.Bounds()) {
							dst.Set(p.X, p.Y, c)
						}
					}
				}
			}
		}
		cx += 6 * px
	}
}

var font5x7 = map[rune][7]uint8{
	' ': {0, 0, 0, 0, 0, 0, 0},
	'?': {0x0E, 0x11, 0x01, 0x06, 0x04, 0x00, 0x04},
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x06, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x1E},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F},
	'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'J': {0x07, 0x02, 0x02, 0x02, 0x02, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D},
	'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1B, 0x11},
	'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00},
	'%': {0x18, 0x19, 0x02, 0x04, 0x08, 0x13, 0x03},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	'_': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x1F},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x06, 0x06},
	':': {0x00, 0x06, 0x06, 0x00, 0x06, 0x06, 0x00},
	'/': {0x01, 0x01, 0x02, 0x04, 0x08, 0x10, 0x10},
	'=': {0x00, 0x00, 0x1F, 0x00, 0x1F, 0x00, 0x00},
	'(': {0x02, 0x04, 0x08, 0x08, 0x08, 0x04, 0x02},
	')': {0x08, 0x04, 0x02, 0x02, 0x02, 0x04, 0x08},
	'#': {0x0A, 0x0A, 0x1F, 0x0A, 0x1F, 0x0A, 0x0A},
}
