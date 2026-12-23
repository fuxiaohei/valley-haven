package ui

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// Rich, procedurally drawn artwork for the bottom toolbar and its build
// picker. Each piece is drawn in a 128-point grid and scaled to the requested
// size, so the same clean vector art reads well in the toolbar's 28-point
// icons and in the 90-point build cards without external images.

func artCanvas(size core.Points, draw func(d *core.Drawing)) core.Node {
	return core.Canvas{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size)}, Draw: func(d *core.Drawing, s core.Size) {
		d.Scale(float32(s.Width)/128, float32(s.Height)/128)
		d.SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
		draw(d)
	}}
}

func artPoly(d *core.Drawing, c core.Color, xy ...float32) {
	if len(xy) < 6 {
		return
	}
	d.SetFillColor(c).BeginPath().MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy); i += 2 {
		d.LineTo(xy[i], xy[i+1])
	}
	d.ClosePath().Fill()
}

func artLine(d *core.Drawing, c core.Color, width float32, xy ...float32) {
	if len(xy) < 4 {
		return
	}
	d.SetStrokeColor(c).SetLineWidth(width).BeginPath().MoveTo(xy[0], xy[1])
	for i := 2; i < len(xy); i += 2 {
		d.LineTo(xy[i], xy[i+1])
	}
	d.Stroke()
}

func artEllipse(d *core.Drawing, c core.Color, x, y, rx, ry float32) {
	d.SetFillColor(c).BeginPath().Ellipse(x, y, rx, ry).Fill()
}

// Toolbar artwork -----------------------------------------------------------

// ArtMap draws the folded valley map shown on the primary toolbar button.
func ArtMap(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		// Deep rim and warm cream-gold body.
		artPoly(d, core.RGB(0x28554e),
			8, 28, 45, 16, 83, 28, 120, 16, 120, 96, 83, 106, 45, 94, 8, 106)
		artPoly(d, core.RGB(0xf2d07d),
			12, 30, 46, 21, 82, 30, 116, 21, 116, 93, 82, 102, 46, 91, 12, 102)
		// Folded panels with straight vertical folds.
		artPoly(d, core.RGB(0x6db17c), 17, 34, 43, 27, 43, 88, 17, 97)
		artPoly(d, core.RGB(0xf7eed4), 43, 27, 82, 36, 82, 96, 43, 88)
		artPoly(d, core.RGB(0x5d9e70), 82, 36, 111, 29, 111, 88, 82, 96)
		// Left panel hill.
		artPoly(d, core.RGB(0xa9d78f), 20, 70, 32, 44, 42, 62, 34, 57, 27, 76, 20, 80)
		artPoly(d, core.RGB(0x4c8c65), 26, 84, 34, 62, 43, 78, 43, 88, 28, 92)
		artPoly(d, core.RGB(0xd8e7ba), 29, 50, 32, 44, 37, 54, 33, 51)
		// Right panel hill and meadow.
		artPoly(d, core.RGB(0x8fc582), 84, 70, 94, 45, 100, 58, 106, 50, 111, 64, 111, 87, 84, 94)
		artPoly(d, core.RGB(0x3f7f62), 93, 90, 101, 70, 111, 80, 111, 88, 95, 91)
		// Center trail with a red destination dot.
		artLine(d, core.RGBA(0xc9825a, 0.92), 4.3, 49, 84, 56, 76, 63, 70, 69, 58)
		artEllipse(d, core.RGB(0xe06f52), 72, 48, 7.6, 7.6)
		artEllipse(d, core.RGB(0xfbe9c1), 72, 48, 3.2, 3.2)
		// Fold creases and top highlight.
		artLine(d, core.RGBA(0x2c5e4e, 0.32), 2.2, 43, 28, 43, 88)
		artLine(d, core.RGBA(0x2c5e4e, 0.32), 2.2, 82, 37, 82, 96)
		artLine(d, core.RGBA(0xfff2c4, 0.65), 2.0, 19, 32, 45, 25, 82, 34, 110, 27)
	})
}

// ArtValley draws the green valley / mountain badge used by the random-valley
// toolbar action.
func ArtValley(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		// Soft base mound.
		artPoly(d, core.RGB(0x2f6a52), 8, 100, 22, 88, 46, 94, 64, 86, 86, 94, 112, 84, 120, 100, 108, 110, 26, 110)
		// Right rear peak.
		artPoly(d, core.RGB(0x4f8f68), 84, 36, 118, 101, 54, 101)
		artPoly(d, core.RGB(0x7fbc7c), 84, 36, 84, 72, 58, 101, 54, 101)
		artPoly(d, core.RGB(0xf4edcb), 84, 36, 97, 59, 87, 63, 80, 54, 74, 61, 68, 59)
		// Main left peak.
		artPoly(d, core.RGB(0x4d8f64), 48, 14, 90, 104, 6, 104)
		artPoly(d, core.RGB(0x7dbb78), 48, 14, 48, 68, 22, 104, 6, 104)
		artPoly(d, core.RGB(0xa8d78e), 48, 14, 58, 52, 50, 48, 43, 60, 36, 48, 30, 56)
		artPoly(d, core.RGB(0xf6efcf), 48, 14, 63, 44, 53, 49, 48, 40, 42, 52, 37, 47)
		// Winding pale path down the main slope.
		artPoly(d, core.RGBA(0xf4e5b8, 0.92), 48, 54, 53, 72, 44, 86, 55, 102, 49, 102, 37, 86, 47, 71, 42, 57)
		// Front grass ridge.
		artPoly(d, core.RGB(0x3a7b55), 4, 104, 26, 96, 48, 103, 74, 95, 104, 101, 120, 96, 124, 108, 6, 108)
		artPoly(d, core.RGB(0x6cab64), 14, 102, 32, 96, 46, 100, 62, 95, 78, 100, 62, 104, 42, 103, 26, 106)
	})
}

// ArtHouse draws the cream and timber house used on the Build toolbar action
// and in its header.
func ArtHouse(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		// Walls with dark timber outline.
		artRound(d, core.RGB(0x7a512b), 24, 56, 80, 54, 6)
		artRound(d, core.RGB(0xfbf0d5), 29, 60, 70, 45, 5)
		// Symmetric gable roof: brown silhouette then cream fill.
		artPoly(d, core.RGB(0x7a512b), 64, 8, 116, 56, 104, 68, 64, 44, 24, 68, 12, 56)
		artPoly(d, core.RGB(0xfff5dc), 64, 19, 103, 56, 95, 61, 64, 41, 33, 61, 25, 56)
		artPoly(d, core.RGB(0xf1e3c1), 33, 61, 64, 41, 64, 54, 38, 64)
		// Roof shingle lines.
		artLine(d, core.RGBA(0xc69a58, 0.65), 2.2, 50, 34, 36, 51)
		artLine(d, core.RGBA(0xc69a58, 0.65), 2.2, 78, 34, 92, 51)
		artLine(d, core.RGBA(0xb48643, 0.55), 2.0, 64, 22, 64, 41)
		artLine(d, core.RGBA(0xfff9e8, 0.85), 2.0, 28, 57, 64, 23, 100, 57)
		// Centered door, two symmetric windows and step.
		artRound(d, core.RGB(0x7e522c), 54, 78, 20, 27, 6)
		artRound(d, core.RGB(0xa76d3a), 58, 82, 12, 23, 5)
		artEllipse(d, core.RGB(0xf6d37d), 67, 95, 1.8, 1.8)
		for _, x := range []float32{35, 81} {
			artRound(d, core.RGB(0x8b5a2f), x, 77, 13, 13, 3)
			artRound(d, core.RGB(0xbfe4d5), x+3, 80, 7, 7, 1.5)
			artLine(d, core.RGB(0x8b5a2f), 1.3, x+6.5, 80, x+6.5, 87)
		}
		artLine(d, core.RGB(0x7a512b), 3.2, 29, 106, 99, 106)
	})
}

func artRound(d *core.Drawing, c core.Color, x, y, w, h, r float32) {
	d.SetFillColor(c).BeginPath().RoundRect(x, y, w, h, r).Fill()
}

// New-game artwork -----------------------------------------------------------

// ValleyCrest draws the gold hexagonal valley crest centered at the top of
// the new-game panel: layered mountains under a small cloud inside a warm
// cream-and-brass badge.
func ValleyCrest(size core.Points) core.Node {
	return core.Canvas{
		Style: core.Style{
			Width:        core.Pt(size),
			Height:       core.Pt(size),
			ShadowColor:  core.RGBA(0x071813, 0.42),
			ShadowOffset: core.Point{Y: 3},
			ShadowRadius: 6,
		},
		Draw: func(d *core.Drawing, s core.Size) {
			d.Scale(float32(s.Width)/128, float32(s.Height)/128)
			d.SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
			// Squat gold hexagon with a rounded rim (near-square, matching
			// the startup reference crest).
			artPoly(d, core.RGB(0xc39341), 64, 8, 122, 36, 122, 92, 64, 120, 6, 92, 6, 36)
			artLine(d, core.RGB(0xe8c271), 4.2, 64, 10, 120, 37, 120, 91, 64, 118, 8, 91, 8, 37, 64, 10)
			// Inner cream and pale-gold layers.
			artPoly(d, core.RGB(0xf2d083), 64, 15, 114, 40, 114, 88, 64, 113, 14, 88, 14, 40)
			artPoly(d, core.RGB(0xfbf0cd), 64, 19, 110, 42, 110, 86, 64, 109, 18, 86, 18, 42)
			artPoly(d, core.RGB(0xf8e6b0), 64, 23, 106, 44, 106, 84, 64, 105, 22, 84, 22, 44)
			// Small cloud above the peaks.
			artEllipse(d, core.RGB(0xfff9e5), 77, 39, 11, 5.2)
			artEllipse(d, core.RGB(0xfff9e5), 67.5, 40.5, 7.0, 4.2)
			artEllipse(d, core.RGB(0xfff9e5), 86.5, 41.0, 6.8, 3.8)
			// Back alpine range with snow caps.
			artPoly(d, core.RGB(0x6da960), 28, 84, 48, 47, 63, 65, 79, 43, 102, 84)
			artPoly(d, core.RGB(0x9fc978), 48, 47, 62, 72, 54, 69, 47, 58, 41, 73, 28, 84)
			artPoly(d, core.RGB(0xf8f0d5), 48, 47, 55, 58, 50, 57, 47, 53, 44, 62, 40, 57)
			artPoly(d, core.RGB(0xf8f0d5), 79, 43, 87, 56, 82, 56, 79, 51, 75, 60, 70, 56)
			artPoly(d, core.RGB(0x4f8d5f), 61, 84, 71, 63, 83, 73, 102, 84)
			// Front rolling meadow fills down to the shield tip, with a pale
			// winding trail through the valley.
			artPoly(d, core.RGB(0x6ca856), 25, 84, 45, 73, 63, 83, 81, 71, 103, 84, 64, 104)
			artPoly(d, core.RGB(0x98c968), 32, 84, 53, 77, 67, 85, 84, 75, 97, 84, 64, 96)
			artLine(d, core.RGB(0xf5e2ac), 3.4, 63, 96, 58, 84, 64, 77, 58, 67)
			// Fine inner rim highlight.
			artLine(d, core.RGB(0xfff5d9), 2.0, 64, 19, 110, 42, 110, 86, 64, 109, 18, 86, 18, 42, 64, 19)
		},
	}
}

// PresetArt identifies the small illustrated landscape on a terrain preset
// chip.
type PresetArt int

const (
	PresetValley PresetArt = iota
	PresetOpen
	PresetHigh
	PresetForest
	PresetLake
)

// Icon renders one terrain-preset illustration on a 128-point grid.
func (p PresetArt) Icon(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		switch p {
		case PresetValley:
			artEllipse(d, core.RGB(0xffd978), 96, 25, 11, 11)
			artEllipse(d, core.RGBA(0xffe9a6, 0.7), 96, 25, 18, 18)
			artPoly(d, core.RGB(0x4e8f63), 6, 101, 43, 38, 81, 101)
			artPoly(d, core.RGB(0x78b56f), 43, 38, 59, 71, 49, 63, 42, 74, 33, 59, 24, 67)
			artPoly(d, core.RGB(0xf5edcb), 43, 38, 52, 55, 46, 52, 43, 57, 38, 49, 34, 53)
			artPoly(d, core.RGB(0x5d9d68), 59, 101, 85, 53, 119, 101)
			artPoly(d, core.RGB(0xf5edcb), 85, 53, 94, 68, 88, 66, 85, 71, 80, 62, 76, 67)
			artPoly(d, core.RGB(0xa4cf78), 7, 101, 31, 85, 57, 95, 82, 82, 117, 98, 113, 106, 13, 106)
			artLine(d, core.RGB(0xf5e2ad), 4.0, 63, 103, 57, 91, 65, 82, 56, 73)
		case PresetOpen:
			artRound(d, core.RGB(0xc6e5e1), 6, 14, 116, 78, 15)
			artEllipse(d, core.RGB(0xffe08a), 96, 32, 10, 10)
			artPoly(d, core.RGB(0x86bd6c), 8, 85, 35, 68, 64, 79, 93, 64, 120, 82, 120, 102, 8, 102)
			// Two pines: dark silhouette layers with a lit left face.
			for _, tree := range [][3]float32{{42, 67, 1.0}, {86, 61, 0.86}} {
				cx, top, sc := tree[0], tree[1], tree[2]
				artRound(d, core.RGB(0x8c5a34), cx-3*sc, 78, 6*sc, 18*sc, 2)
				artPoly(d, core.RGB(0x2e7351), cx, top-24*sc, cx-24*sc, top+10*sc, cx+24*sc, top+10*sc)
				artPoly(d, core.RGB(0x2e7351), cx, top-8*sc, cx-29*sc, top+31*sc, cx+29*sc, top+31*sc)
				artPoly(d, core.RGB(0x448961), cx, top-24*sc, cx-12*sc, top-4*sc, cx-3*sc, top+6*sc)
				artPoly(d, core.RGB(0x448961), cx, top-8*sc, cx-15*sc, top+17*sc, cx-3*sc, top+28*sc)
				artLine(d, core.RGB(0x8dc27b), 3.0, cx, top-19*sc, cx-16*sc, top+6*sc)
			}
			artPoly(d, core.RGB(0x9fce79), 10, 96, 38, 87, 66, 97, 96, 87, 120, 96, 116, 104, 14, 104)
		case PresetHigh:
			artPoly(d, core.RGB(0x86a1b2), 8, 103, 35, 55, 65, 103)
			artPoly(d, core.RGB(0xf4efd9), 35, 55, 43, 70, 37, 68, 33, 74, 27, 66, 23, 72)
			artPoly(d, core.RGB(0x5e7e90), 36, 103, 71, 20, 111, 103)
			artPoly(d, core.RGB(0x7c99aa), 71, 20, 71, 103, 36, 103)
			artPoly(d, core.RGB(0xf8f2de), 71, 20, 81, 44, 74, 41, 70, 48, 64, 39, 59, 45)
			artPoly(d, core.RGB(0x6da762), 8, 107, 30, 91, 56, 102, 82, 88, 120, 105, 112, 113, 14, 113)
			artPoly(d, core.RGB(0x9acb78), 17, 106, 36, 98, 56, 107, 84, 97, 108, 108, 96, 111, 26, 111)
		case PresetForest:
			artEllipse(d, core.RGBA(0x234936, 0.26), 64, 107, 42, 9)
			artPoly(d, core.RGB(0x79b760), 18, 104, 37, 94, 64, 100, 88, 93, 112, 102, 103, 111, 27, 111)
			artRound(d, core.RGB(0x7f522f), 57, 66, 14, 42, 5)
			artRound(d, core.RGB(0xa56d3e), 60, 67, 6, 39, 3)
			artEllipse(d, core.RGB(0x32734f), 42, 57, 25, 25)
			artEllipse(d, core.RGB(0x32734f), 86, 57, 25, 25)
			artEllipse(d, core.RGB(0x3d7f53), 64, 37, 29, 29)
			artEllipse(d, core.RGB(0x529457), 58, 42, 23, 21)
			artEllipse(d, core.RGB(0x6eae61), 55, 36, 15, 14)
			artEllipse(d, core.RGB(0x4a8c56), 85, 54, 19, 18)
			artEllipse(d, core.RGB(0x70b064), 83, 50, 11, 10)
			artEllipse(d, core.RGB(0x4a8c56), 42, 58, 18, 17)
			artEllipse(d, core.RGB(0x70b064), 39, 54, 10, 9)
			artEllipse(d, core.RGB(0x32734f), 102, 92, 13, 13)
			artEllipse(d, core.RGB(0x559658), 99, 89, 7, 7)
		case PresetLake:
			artRound(d, core.RGB(0xd4e8e0), 6, 14, 116, 86, 15)
			artEllipse(d, core.RGB(0xffdf86), 96, 34, 10, 10)
			artPoly(d, core.RGB(0x75af69), 8, 67, 29, 44, 53, 61, 77, 39, 98, 58, 120, 46, 120, 73, 8, 73)
			artPoly(d, core.RGB(0x95c777), 8, 68, 31, 56, 55, 68, 79, 51, 101, 64, 120, 56, 120, 73, 8, 73)
			artEllipse(d, core.RGB(0x4fb0d5), 64, 82, 53, 22)
			artEllipse(d, core.RGB(0x77c9e2), 64, 86, 46, 16)
			artLine(d, core.RGBA(0xf2fbfa, 0.85), 4.0, 26, 76, 44, 76)
			artLine(d, core.RGBA(0xf2fbfa, 0.85), 4.0, 59, 88, 84, 88)
			artLine(d, core.RGBA(0xf2fbfa, 0.75), 3.4, 86, 78, 101, 78)
			artLine(d, core.RGB(0x3d8f5e), 3.2, 30, 96, 37, 82)
			artLine(d, core.RGB(0x3d8f5e), 3.2, 37, 96, 45, 85)
			artLine(d, core.RGB(0x3d8f5e), 3.2, 96, 97, 91, 85)
		}
	})
}

// RidgeMotif draws the small dew-line mountain flourish tucked at the bottom
// right of the new-game panel.
func RidgeMotif(width, height core.Points) core.Node {
	return core.Canvas{
		Style: core.Style{Width: core.Pt(width), Height: core.Pt(height)},
		Draw: func(d *core.Drawing, s core.Size) {
			d.Scale(float32(s.Width)/128, float32(s.Height)/64)
			d.SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
			artLine(d, core.RGB(0xd3a95b), 2.4, 6, 45, 65, 45)
			artLine(d, core.RGB(0xd3a95b), 2.4, 78, 52, 91, 22, 99, 38, 106, 28, 122, 52)
			artLine(d, core.RGB(0xf0ce84), 2.0, 84, 50, 92, 31, 97, 41)
		},
	}
}

// ArtCompass draws the gold-rimmed compass used on the reset-camera action.
func ArtCompass(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		artEllipse(d, core.RGBA(0x0c1e18, 0.28), 66, 70, 52, 52)
		artEllipse(d, core.RGB(0x254a40), 64, 64, 56, 56)
		artEllipse(d, core.RGB(0xe1b257), 64, 64, 52, 52)
		artEllipse(d, core.RGB(0xf7d995), 64, 64, 46, 46)
		artEllipse(d, core.RGB(0xfff8e8), 64, 64, 38, 38)
		// Tick dots.
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			x, y := float32(64+float64(32)*math.Sin(a)), float32(64-float64(32)*math.Cos(a))
			artEllipse(d, core.RGBA(0xa77836, 0.72), x, y, 2.3, 2.3)
		}
		// Diameter ring highlight.
		artLine(d, core.RGBA(0xb88a45, 0.48), 2.2, 33, 46, 46, 33)
		// Needle: warm red toward north-east, teal toward south-west.
		artPoly(d, core.RGB(0xd9573f), 95, 31, 71, 69, 59, 57)
		artPoly(d, core.RGB(0xf07d58), 95, 31, 73, 64, 66, 57)
		artPoly(d, core.RGB(0x377a70), 33, 97, 57, 59, 69, 71)
		artPoly(d, core.RGB(0x58a495), 33, 97, 55, 64, 62, 71)
		artEllipse(d, core.RGB(0xe7ba5e), 64, 64, 7, 7)
		artEllipse(d, core.RGB(0xfff0c2), 62, 62, 2.4, 2.4)
	})
}

// ArtEye draws the visible/HUD eye action icon.
func ArtEye(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		// Almond outline.
		path := func() {
			d.BeginPath().MoveTo(10, 64).
				CubicTo(36, 20, 92, 20, 118, 64).
				CubicTo(92, 108, 36, 108, 10, 64).
				ClosePath()
		}
		d.SetFillColor(core.RGB(0x254a41))
		path()
		d.Fill()
		// Inner cream sclera.
		d.SetFillColor(core.RGB(0xfff7e2))
		d.BeginPath().MoveTo(19, 64).
			CubicTo(41, 31, 87, 31, 109, 64).
			CubicTo(87, 97, 41, 97, 19, 64).
			ClosePath().Fill()
		// Iris and pupil.
		artEllipse(d, core.RGB(0x28574f), 64, 64, 27, 27)
		artEllipse(d, core.RGB(0x68b8ae), 64, 64, 22, 22)
		artEllipse(d, core.RGB(0x376f66), 64, 64, 14, 14)
		artEllipse(d, core.RGB(0xfff6dd), 55, 53, 7, 7)
		artEllipse(d, core.RGBA(0xfff6dd, 0.7), 73, 75, 3.2, 3.2)
		// Eyelid highlight.
		artLine(d, core.RGBA(0xfff9ec, 0.8), 3, 36, 41, 64, 31, 88, 40)
	})
}

// Build picker artwork ------------------------------------------------------

// CottageArtwork draws a neat front-facing thatched cottage on a grassy base.
func CottageArtwork(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		// Ground shadow, grass island and symmetric yard details.
		artEllipse(d, core.RGBA(0x10241d, 0.24), 64, 112, 50, 8)
		artEllipse(d, core.RGB(0x4f8243), 64, 105, 47, 12)
		artEllipse(d, core.RGB(0x7db357), 64, 102, 44, 10)
		artPoly(d, core.RGB(0x679d4a), 20, 102, 31, 97, 45, 104, 64, 99, 83, 104, 97, 97, 108, 102, 102, 110, 26, 110)
		for _, p := range [][4]float32{{22, 102, 1.7, 0xfff2b6}, {106, 102, 1.7, 0xfff2b6}, {37, 108, 1.5, 0xffd7df}, {91, 108, 1.5, 0xffd7df}, {64, 111, 1.4, 0xfff2b6}} {
			artEllipse(d, core.RGB(uint32(p[3])), p[0], p[1], p[2], p[2])
		}
		// Front-facing stone foundation.
		artRound(d, core.RGB(0x999382), 24, 96, 80, 10, 3)
		artRound(d, core.RGB(0xc9c1ab), 26, 96, 76, 8, 3)
		for _, x := range []float32{28, 41, 54, 67, 80, 91} {
			artRound(d, core.RGB(0xded7c2), x, 97, 10, 5, 2)
		}
		// Symmetric plaster wall.
		artPoly(d, core.RGB(0xe4d1aa), 27, 70, 33, 70, 33, 100, 27, 100)
		artPoly(d, core.RGB(0xe4d1aa), 95, 70, 101, 70, 101, 100, 95, 100)
		artRound(d, core.RGB(0xf3e5c5), 30, 66, 68, 37, 2)
		// Timber framing: corner posts, mid rail and sill.
		artPoly(d, core.RGB(0x724c2a), 27, 68, 33, 68, 33, 101, 27, 101)
		artPoly(d, core.RGB(0x724c2a), 95, 68, 101, 68, 101, 101, 95, 101)
		artPoly(d, core.RGB(0x6b4627), 30, 86, 98, 86, 98, 90, 30, 90)
		artPoly(d, core.RGB(0x7b522d), 27, 99, 101, 99, 101, 102, 27, 102)
		// Center door.
		artRound(d, core.RGB(0x5a3920), 54, 79, 20, 24, 7)
		artRound(d, core.RGB(0x80532e), 57, 82, 14, 21, 5)
		artLine(d, core.RGBA(0x4c3019, 0.7), 1.5, 61, 84, 61, 101)
		artEllipse(d, core.RGB(0xf4d47d), 68, 95, 1.7, 1.7)
		// Symmetric windows.
		window := func(x float32) {
			artRound(d, core.RGB(0x6b4627), x, 77, 15, 15, 2)
			artRound(d, core.RGB(0x95c9bf), x+2.2, 79.2, 10.6, 10.6, 1.5)
			artLine(d, core.RGB(0xf0e3c4), 1.5, x+7.5, 79.2, x+7.5, 89.8)
			artLine(d, core.RGB(0xf0e3c4), 1.5, x+2.2, 84.5, x+12.8, 84.5)
		}
		window(35)
		window(78)
		// Roof underside shadow.
		artPoly(d, core.RGB(0x855c2c), 10, 78, 118, 78, 116, 86, 98, 89, 30, 89, 12, 86)
		// Symmetric thatched roof: ridge (42,36)-(86,36), eaves (10,80)-(118,80).
		roofPt := func(u, t float32) (float32, float32) {
			lx, ly := 42+(10-42)*t, 36+(80-36)*t
			rx, ry := 86+(118-86)*t, 36+(80-36)*t
			return lx + (rx-lx)*u, ly + (ry-ly)*u
		}
		artPoly(d, core.RGB(0xb8843a),
			42, 36, 86, 36, 118, 80, 116, 86, 98, 88, 30, 88, 12, 86, 10, 80)
		layer := func(t0, t1 float32, color core.Color, teeth int, toothDepth float32) {
			pts := make([]float32, 0, (teeth*2+4)*2)
			x0, y0 := roofPt(0, t0)
			x1, y1 := roofPt(1, t0)
			pts = append(pts, x0, y0, x1, y1)
			for i := teeth; i >= 0; i-- {
				u := float32(i) / float32(teeth)
				t := t1
				if i%2 == 1 {
					t += toothDepth
				}
				x, y := roofPt(u, t)
				pts = append(pts, x, y)
			}
			artPoly(d, color, pts...)
		}
		layer(0.00, 0.46, core.RGB(0xd8a84e), 10, 0.05)
		layer(0.28, 0.72, core.RGB(0xe8bd64), 10, 0.05)
		layer(0.54, 0.97, core.RGB(0xf4d181), 10, 0.045)
		for _, u := range []float32{0.13, 0.29, 0.71, 0.87} {
			x0, y0 := roofPt(u, 0.14+u*0.08)
			x1, y1 := roofPt(u, 0.86-u*0.08)
			artLine(d, core.RGBA(0xaa7734, 0.36), 2.0, x0, y0, x1, y1)
		}
		layer(0.78, 0.92, core.RGBA(0xfbe2a2, 0.55), 10, 0.03)
		// Symmetric fluffy ridge cap and tied knots.
		artPoly(d, core.RGB(0xa77335),
			40, 38, 46, 31, 54, 33, 64, 29, 74, 33, 82, 31, 88, 38,
			84, 43, 74, 40, 64, 43, 54, 40, 44, 43)
		artPoly(d, core.RGB(0xe4b761),
			43, 37, 48, 32, 55, 35, 64, 31, 73, 35, 80, 32, 85, 37,
			81, 40, 73, 37, 64, 40, 55, 37, 47, 40)
		for _, x := range []float32{51, 64, 77} {
			artEllipse(d, core.RGB(0xb78139), x, 36.5, 3.1, 3.7)
			artLine(d, core.RGBA(0xf7dfa0, 0.75), 1.3, x-2.1, 35.5, x+2.1, 37.5)
		}
		// Neat eave tufts under the roof edge.
		for i := 0; i <= 8; i++ {
			x := 14 + float32(i)*12.5
			artPoly(d, core.RGB(0xd7a84f), x-3.5, 80, x+3.5, 80, x, 87.5)
		}
		// Symmetric foreground grass and stones.
		artPoly(d, core.RGB(0x4f8a42), 18, 105, 21, 96, 24, 105)
		artPoly(d, core.RGB(0x6aa64f), 22, 106, 26, 98, 28, 107)
		artPoly(d, core.RGB(0x4f8a42), 106, 105, 103, 96, 100, 105)
		artPoly(d, core.RGB(0x6aa64f), 102, 106, 98, 98, 96, 107)
		artEllipse(d, core.RGB(0xbdb6a3), 86, 105, 4, 2.4)
		artEllipse(d, core.RGB(0xe0d9c7), 85, 104, 2, 1.2)
		artEllipse(d, core.RGB(0xbdb6a3), 41, 105, 3.4, 2.0)
	})
}

// FarmArtwork draws a neat isometric diamond of golden wheat rows.
func FarmArtwork(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		artEllipse(d, core.RGBA(0x10241d, 0.22), 64, 102, 52, 10)
		// Symmetric isometric diamond: top (64,36), right (112,62), bottom (64,88), left (16,62).
		tx, ty := float32(64), float32(36)
		ax, ay := float32(48), float32(26)
		bx, by := float32(-48), float32(26)
		// Slab thickness.
		artPoly(d, core.RGB(0x765532), 16, 62, 64, 88, 64, 96, 16, 70)
		artPoly(d, core.RGB(0x5c4024), 64, 88, 112, 62, 112, 70, 64, 96)
		diamond := func(insetX, insetY, drop float32, c core.Color) {
			artPoly(d, c,
				tx, ty+drop+insetY,
				tx+ax-insetX, ty+ay+drop,
				tx, ty+ay+by+drop+insetY,
				tx+bx+insetX, ty+by+drop)
		}
		diamond(0, 0, 0, core.RGB(0x5f8e42))
		diamond(4, 3, 0, core.RGB(0x80b355))
		diamond(7, 4, 1, core.RGB(0x8f6a3f))
		diamond(10, 5, 2, core.RGB(0x7a5833))
		// Even soil grid lines in both isometric directions.
		for _, s := range []float32{0.25, 0.5, 0.75} {
			x0, y0 := tx+bx*s+5, ty+by*s+4
			x1, y1 := tx+ax+bx*s-5, ty+ay+by*s+4
			artLine(d, core.RGBA(0x4e3520, 0.28), 2.0, x0, y0, x1, y1)
			x2, y2 := tx+ax*s+5, ty+ay*s+4
			x3, y3 := tx+bx+ax*s-5, ty+by+ay*s+4
			artLine(d, core.RGBA(0x4e3520, 0.22), 2.0, x2, y2, x3, y3)
		}
		// Wheat clumps on a 4x4 isometric lattice (back to front).
		type clumpPos struct{ x, y, scale float32 }
		var clumps []clumpPos
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				u := 0.14 + float32(i)*0.24
				v := 0.14 + float32(j)*0.24
				x := 64 + u*48 + v*(-48)
				y := 38 + u*26 + v*26
				scale := 0.76 + (u+v)*0.10
				clumps = append(clumps, clumpPos{x, y, scale})
			}
		}
		// Simple insertion sort by y so front rows cover back rows.
		for i := 1; i < len(clumps); i++ {
			for j := i; j > 0 && clumps[j].y < clumps[j-1].y; j-- {
				clumps[j], clumps[j-1] = clumps[j-1], clumps[j]
			}
		}
		drawClump := func(x, y, scale float32, tone int) {
			artEllipse(d, core.RGBA(0x2c1d10, 0.24), x, y, 4.6*scale, 2.0*scale)
			leafDark := core.RGB(0x4f7f34)
			leafMid := core.RGB(0x6f9f3f)
			leafLight := core.RGB(0x9bc657)
			head := core.RGB(0xe8c158)
			headLight := core.RGB(0xf7dc83)
			if tone%2 == 1 {
				leafMid, leafLight = core.RGB(0x68983c), core.RGB(0x8fbc51)
				head, headLight = core.RGB(0xe2b94e), core.RGB(0xf4d879)
			}
			for _, leaf := range [][3]float32{{-7.5, -10, 0.9}, {-4, -18, 1.0}, {0, -22, 1.1}, {4, -18, 1.0}, {7.5, -10, 0.9}} {
				dx, dy := leaf[0]*scale, leaf[1]*scale*0.8
				artPoly(d, leafDark, x-1.7*scale, y, x+1.7*scale, y, x+dx, y+dy)
				artPoly(d, leafMid, x-1.0*scale, y-1*scale, x+1.0*scale, y-1*scale, x+dx*0.85, y+dy*0.92)
				hx, hy := x+dx, y+dy
				artEllipse(d, head, hx, hy-1.6*scale, 3.0*scale, 4.8*scale)
				artEllipse(d, headLight, hx-0.7*scale, hy-2.5*scale, 1.3*scale, 2.3*scale)
				artLine(d, core.RGBA(0xa27b34, 0.72), 1.0*scale, hx-0.8*scale, hy, hx+0.8*scale, hy+4*scale)
			}
			artLine(d, leafLight, 1.6*scale, x, y, x, y-18*scale)
			artEllipse(d, headLight, x, y-20*scale, 2.9*scale, 4.7*scale)
			artEllipse(d, core.RGBA(0xc7973d, 0.62), x+0.4*scale, y-19*scale, 1.1*scale, 2.7*scale)
		}
		for i, c := range clumps {
			drawClump(c.x, c.y, c.scale, i)
		}
		// Neat grass rim accents at the four corners and mid-edges.
		for _, p := range [][3]float32{{16, 62, 0.9}, {112, 62, 0.9}, {64, 38, 0.75}, {64, 88, 0.95}, {38, 49, 0.7}, {90, 49, 0.7}, {38, 76, 0.7}, {90, 76, 0.7}} {
			artPoly(d, core.RGB(0x6e9e46), p[0]-3*p[2], p[1]+5, p[0], p[1]-4*p[2], p[0]+1, p[1]+5)
			artPoly(d, core.RGB(0xa0cc65), p[0], p[1]+5, p[0]+3*p[2], p[1]-4*p[2], p[0]+4, p[1]+4)
		}
	})
}

// Title-screen artwork ------------------------------------------------------

// TitleFlourish draws one side of the ornamental gold rule flanking the
// title subtitle: a small pair of leaves, a dashed line and a diamond near
// the text. flip mirrors it for the right side.
func TitleFlourish(width core.Points, flip bool) core.Node {
	return core.Canvas{
		Style: core.Style{Width: core.Pt(width), Height: core.Pt(width * 26 / 210)},
		Draw: func(d *core.Drawing, s core.Size) {
			d.Scale(float32(s.Width)/210, float32(s.Height)/26)
			if flip {
				d.Translate(210, 0).Scale(-1, 1)
			}
			d.SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
			gold := core.RGB(0xd6ad5d)
			// Leaf pair at the outer end.
			artPoly(d, core.RGB(0xe4bd6b), 4, 9, 17, 11, 7, 16)
			artPoly(d, core.RGB(0xc99a4a), 12, 17, 23, 16, 15, 22)
			artLine(d, core.RGB(0xf0d086), 1.4, 7, 11, 14, 12)
			// Dashed gold rule.
			for x := float32(34); x < 180; x += 14 {
				artLine(d, gold, 1.9, x, 14, x+8, 14)
			}
			// Tiny dot and diamond toward the subtitle.
			artEllipse(d, gold, 188, 14, 2.5, 2.5)
			artPoly(d, gold, 200, 9, 205, 14, 200, 19, 195, 14)
			// A faint second dotted accent near the leaf.
			artEllipse(d, core.RGBA(0xd6ad5d, 0.8), 27, 21, 1.6, 1.6)
			artEllipse(d, core.RGBA(0xd6ad5d, 0.8), 25, 7, 1.4, 1.4)
		},
	}
}

// RoadArtwork draws a neat isometric grassy slab with a pale dirt road.
func RoadArtwork(size core.Points) core.Node {
	return artCanvas(size, func(d *core.Drawing) {
		artEllipse(d, core.RGBA(0x10241d, 0.22), 64, 101, 52, 10)
		// Same symmetric diamond slab as the farm tile.
		tx, ty := float32(64), float32(36)
		ax, ay := float32(48), float32(26)
		bx, by := float32(-48), float32(26)
		// Slab thickness.
		artPoly(d, core.RGB(0x694a2a), 16, 62, 64, 88, 64, 96, 16, 70)
		artPoly(d, core.RGB(0x7f5b34), 64, 88, 112, 62, 112, 70, 64, 96)
		artPoly(d, core.RGB(0x50361e), 20, 70, 60, 93, 60, 96, 20, 73)
		// Grass top.
		artPoly(d, core.RGB(0x6fa24a), tx, ty, tx+ax, ty+ay, tx+ax+bx, ty+ay+by, tx+bx, ty+by)
		artPoly(d, core.RGB(0x8fbd5c), 34, 52, 64, 36, 104, 52, 94, 56, 64, 43, 42, 56)
		artPoly(d, core.RGB(0x5c8f44), 34, 81, 64, 88, 94, 81, 88, 74, 64, 81, 40, 74)
		// Neat horizontal dirt road band clipped to the diamond. Left/right
		// edges lean inward toward the bottom for perspective.
		artPoly(d, core.RGB(0xb68f5b), 32, 49, 96, 49, 89, 75, 39, 75)
		artPoly(d, core.RGB(0xf0d9a5), 34, 51, 94, 51, 87, 73, 41, 73)
		artPoly(d, core.RGB(0xf8e7bf), 46, 53, 82, 53, 77, 71, 51, 71)
		// Soft parallel wheel ruts following the road perspective.
		artLine(d, core.RGBA(0xb18b55, 0.85), 2.6, 47, 52, 50, 72)
		artLine(d, core.RGBA(0xb18b55, 0.85), 2.6, 83, 52, 78, 72)
		artLine(d, core.RGBA(0xb18b55, 0.45), 1.8, 64, 52, 64, 72)
		// Small stones and sand flecks, symmetric and tidy.
		for _, p := range [][3]float32{{58, 57, 1.1}, {70, 60, 1.0}, {54, 68, 1.0}, {74, 67, 1.1}, {64, 64, 0.9}} {
			artEllipse(d, core.RGBA(0x8d6b3f, 0.6), p[0], p[1], 2.0*p[2], 1.2*p[2])
		}
		// Grass tufts along the top and bottom edges of the road.
		tufts := [][3]float32{
			{40, 54, 0.9}, {52, 48, 0.85}, {64, 45, 0.9}, {76, 48, 0.85}, {88, 54, 0.9},
			{40, 79, 0.95}, {52, 82, 0.9}, {64, 84, 0.95}, {76, 82, 0.9}, {88, 79, 0.95},
		}
		for i, p := range tufts {
			if i%2 == 0 {
				artPoly(d, core.RGB(0x4e823b), p[0]-3.5*p[2], p[1]+2, p[0], p[1]-5*p[2], p[0]+1.5, p[1]+2)
			}
			artPoly(d, core.RGB(0x8bbb59), p[0], p[1]+2, p[0]+3*p[2], p[1]-5*p[2], p[0]+4.5*p[2], p[1]+1)
			artPoly(d, core.RGB(0xb6db79), p[0]+1.5, p[1]+1, p[0]+4*p[2], p[1]-3.5*p[2], p[0]+5*p[2], p[1]+2)
		}
	})
}
