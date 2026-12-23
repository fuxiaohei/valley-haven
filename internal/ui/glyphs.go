package ui

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// Glyph is a small monochrome line icon used by the dark settings panel. All
// glyphs share the same 32-point grid as Badge and accept a caller color so the
// same icon works on the pine sidebar, sage content card and cream buttons.
type Glyph int

const (
	GlyphSpeaker Glyph = iota
	GlyphMusic
	GlyphWave
	GlyphMonitor
	GlyphMouse
	GlyphChat
	GlyphHeart
	GlyphFolder
	GlyphHeadphones
	GlyphBalance
	GlyphCaptions
	GlyphApply
	GlyphSave
	GlyphBack
	GlyphReset
	GlyphGlobe
	GlyphExpand
	GlyphSpark
	GlyphClock
	GlyphGrid
	GlyphInfo
	GlyphClose
	GlyphArrowRight
	GlyphReturn
)

func (g Glyph) Icon(size core.Points, color uint32) core.Node {
	return core.Canvas{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size)}, Draw: func(d *core.Drawing, s core.Size) {
		d.Scale(float32(s.Width)/32, float32(s.Height)/32)
		d.SetStrokeColor(core.RGB(color)).SetFillColor(core.RGB(color)).SetLineWidth(2.6).SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
		stroke := func(xy ...float32) {
			if len(xy) < 4 {
				return
			}
			d.BeginPath().MoveTo(xy[0], xy[1])
			for i := 2; i < len(xy); i += 2 {
				d.LineTo(xy[i], xy[i+1])
			}
			d.Stroke()
		}
		fill := func(xy ...float32) {
			if len(xy) < 6 {
				return
			}
			d.BeginPath().MoveTo(xy[0], xy[1])
			for i := 2; i < len(xy); i += 2 {
				d.LineTo(xy[i], xy[i+1])
			}
			d.ClosePath().Fill()
		}
		rect := func(x, y, w, h, r float32, filled bool) {
			d.BeginPath().RoundRect(x, y, w, h, r)
			if filled {
				d.Fill()
			} else {
				d.Stroke()
			}
		}
		circle := func(x, y, r float32, filled bool) {
			d.BeginPath().Arc(x, y, r, 0, 2*math.Pi, false)
			if filled {
				d.Fill()
			} else {
				d.Stroke()
			}
		}
		arc := func(x, y, r, a0, a1 float32) {
			d.BeginPath().Arc(x, y, r, a0, a1, false).Stroke()
		}

		switch g {
		case GlyphSpeaker:
			fill(5, 12, 11, 12, 17, 7, 17, 25, 11, 20, 5, 20)
			arc(17, 16, 6, -0.85, 0.85)
			arc(17, 16, 10.5, -0.7, 0.7)
		case GlyphMusic:
			stroke(13, 23, 13, 8, 26, 5, 26, 20)
			stroke(13, 12, 26, 9)
			circle(9.5, 23.5, 3.6, true)
			circle(22.5, 20.5, 3.6, true)
		case GlyphWave:
			stroke(5, 17, 5, 15)
			stroke(9, 22, 9, 10)
			stroke(13, 26, 13, 6)
			stroke(17, 21, 17, 11)
			stroke(21, 24, 21, 8)
			stroke(25, 19, 25, 13)
			stroke(29, 17, 29, 15)
		case GlyphMonitor:
			rect(4, 6, 24, 16, 3, false)
			stroke(16, 22, 16, 26)
			stroke(10, 26, 22, 26)
		case GlyphMouse:
			d.BeginPath().RoundRect(9, 4, 14, 24, 7).Stroke()
			stroke(16, 4, 16, 13)
			stroke(9, 13, 23, 13)
		case GlyphChat:
			d.BeginPath().RoundRect(4, 6, 24, 17, 5).Stroke()
			fill(10, 22, 9, 28, 16, 22)
			circle(10, 14.5, 1.6, true)
			circle(16, 14.5, 1.6, true)
			circle(22, 14.5, 1.6, true)
		case GlyphHeart:
			d.BeginPath().MoveTo(16, 27).
				CubicTo(4, 19, 4, 10, 9.5, 7.5).
				CubicTo(12.5, 6, 15, 8, 16, 10).
				CubicTo(17, 8, 19.5, 6, 22.5, 7.5).
				CubicTo(28, 10, 28, 19, 16, 27).
				ClosePath().Stroke()
		case GlyphFolder:
			stroke(4, 10, 4, 25, 28, 25, 28, 12, 15, 12, 12, 8, 4, 8, 4, 10)
		case GlyphHeadphones:
			arc(16, 17, 10.5, math.Pi, 2*math.Pi)
			rect(4.5, 17, 5, 9, 2, true)
			rect(22.5, 17, 5, 9, 2, true)
		case GlyphBalance:
			circle(16, 16, 4.2, true)
			arc(16, 16, 11, 3.75, 5.65)
			arc(16, 16, 11, -0.65, 1.25)
			fill(3, 9, 10, 9, 6.5, 14)
			fill(29, 9, 22, 9, 25.5, 14)
		case GlyphCaptions:
			rect(4, 8, 24, 17, 4, false)
			stroke(10, 15, 15, 15)
			stroke(18, 15, 23, 15)
			stroke(10, 20, 22, 20)
		case GlyphApply:
			arc(16, 16, 10, -2.3, 1.0)
			fill(24, 3.5, 27.5, 12.5, 18, 10)
		case GlyphSave:
			rect(5, 5, 22, 22, 4, false)
			rect(10, 5, 12, 8, 1, true)
			rect(10, 18, 12, 9, 1.5, false)
			stroke(13, 21, 19, 21)
		case GlyphBack:
			stroke(27, 16, 12, 16)
			stroke(12, 16, 18, 10)
			stroke(12, 16, 18, 22)
		case GlyphReset:
			arc(16, 16, 10, 1.1, 4.2)
			fill(4, 6, 13, 5, 8.5, 13)
		case GlyphGlobe:
			circle(16, 16, 11.5, false)
			d.BeginPath().Ellipse(16, 16, 5, 11.5).Stroke()
			stroke(4.5, 16, 27.5, 16)
			stroke(7, 9, 25, 9)
			stroke(7, 23, 25, 23)
		case GlyphExpand:
			stroke(6, 12, 6, 6, 12, 6)
			stroke(20, 6, 26, 6, 26, 12)
			stroke(26, 20, 26, 26, 20, 26)
			stroke(12, 26, 6, 26, 6, 20)
		case GlyphSpark:
			fill(16, 3, 19.5, 12.5, 29, 16, 19.5, 19.5, 16, 29, 12.5, 19.5, 3, 16, 12.5, 12.5)
		case GlyphClock:
			circle(16, 16, 11.5, false)
			stroke(16, 9, 16, 16, 22, 19)
		case GlyphGrid:
			rect(5, 5, 9, 9, 2, false)
			rect(18, 5, 9, 9, 2, false)
			rect(5, 18, 9, 9, 2, false)
			rect(18, 18, 9, 9, 2, false)
		case GlyphInfo:
			circle(16, 16, 11.5, false)
			circle(16, 10, 1.8, true)
			stroke(16, 15, 16, 23)
		case GlyphClose:
			stroke(8, 8, 24, 24)
			stroke(24, 8, 8, 24)
		case GlyphArrowRight:
			stroke(6, 16, 26, 16)
			stroke(18, 8, 26, 16)
			stroke(18, 24, 26, 16)
		case GlyphReturn:
			d.BeginPath().MoveTo(27, 23).
				CubicTo(25, 13, 15, 10, 6, 15).
				Stroke()
			stroke(6, 15, 13, 8)
			stroke(6, 15, 13, 21)
		}
	}}
}
