package ui

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// Badge draws the small enamel illustrations on the dark HUD. All artwork
// shares a 32-point grid and scales with the window's pixel density.
type Badge int

const (
	Valley Badge = iota
	Pines
	Lake
	Peaks
	Wheat
	LeafSpring
	LeafSummer
	LeafEarly
	LeafLate
	Atlas
	Die
	Compass
	Eye
	Gear
	Down
	Close
	LeafEarlyWinter
	LeafWinter
	Sun
	Moon
	Pause
	Play
	Cottage
	Farm
	Road
	WeatherFair
	WeatherCloudy
	WeatherOvercast
	WeatherLightRain
	WeatherHeavyRain
	WeatherLightSnow
	WeatherHeavySnow
	WeatherFog
)

func (b Badge) Icon(size core.Points) core.Node {
	return core.Canvas{Style: core.Style{Width: core.Pt(size), Height: core.Pt(size)}, Draw: func(d *core.Drawing, s core.Size) {
		d.Scale(float32(s.Width)/32, float32(s.Height)/32)
		poly := func(c uint32, xy ...float32) {
			d.SetFillColor(core.RGB(c)).BeginPath().MoveTo(xy[0], xy[1])
			for i := 2; i < len(xy); i += 2 {
				d.LineTo(xy[i], xy[i+1])
			}
			d.ClosePath().Fill()
		}
		dot := func(c uint32, x, y, r float32) { d.SetFillColor(core.RGB(c)).BeginPath().Ellipse(x, y, r, r).Fill() }
		cloud := func(c uint32, x, y, s float32) {
			dot(c, x-6*s, y+1.2*s, 3.2*s)
			dot(c, x, y-1.0*s, 4.4*s)
			dot(c, x+6*s, y+1.2*s, 3.4*s)
			d.SetFillColor(core.RGB(c)).BeginPath().RoundRect(x-8.5*s, y+0.4*s, 17*s, 5.4*s, 2.5*s).Fill()
		}
		raindrop := func(c uint32, x, y, h float32) {
			d.SetFillColor(core.RGB(c)).BeginPath().RoundRect(x-1.1, y, 2.2, h, 1.1).Fill()
		}
		snow := func(c uint32, x, y, r float32) {
			d.SetFillColor(core.RGB(c))
			d.FillRect(x-r, y-0.8, 2*r, 1.6)
			d.FillRect(x-0.8, y-r, 1.6, 2*r)
		}
		const cream, sun, ink = 0xfff4cc, 0xffc35a, 0x25453e
		switch b {
		case Valley, Peaks:
			if b == Valley {
				dot(sun, 22, 10, 7)
			}
			poly(0x71aaaa, 1, 24, 12, 4, 17, 13, 21, 9, 31, 24)
			poly(0x467777, 12, 4, 20, 19, 21, 9, 31, 24, 16, 25)
			poly(cream, 6, 15, 12, 4, 17, 13, 13, 11, 11, 14, 10, 12)
			poly(0xe5f1e4, 17, 14, 21, 9, 25, 15, 21, 13, 20, 15)
			if b == Valley {
				poly(0x9fca61, 0, 19, 9, 20, 21, 25, 16, 30, 5, 26)
				poly(0x58a37a, 5, 26, 16, 21, 31, 17, 28, 25, 16, 30)
				poly(cream, 12, 20, 21, 22, 14, 26, 21, 29, 15, 30, 10, 26, 18, 22)
			} else {
				poly(0x95bf80, 1, 24, 9, 21, 17, 24, 26, 21, 31, 24, 24, 27, 8, 27)
			}
		case Pines:
			d.SetFillColor(core.RGB(0xe4af73)).FillRect(10, 23, 4, 7).FillRect(22, 22, 3, 6)
			poly(0x56ad8e, 23, 5, 30, 17, 27, 17, 32, 25, 15, 25, 20, 17, 17, 17)
			poly(0xaada76, 12, 1, 21, 15, 17, 14, 24, 25, 0, 25, 7, 14, 3, 15)
			poly(0x71b664, 12, 1, 21, 15, 17, 14, 24, 25, 12, 25)
		case Lake:
			d.SetFillColor(core.RGB(0x62d3e5)).BeginPath().MoveTo(16, 1).QuadTo(27, 14, 27, 19).QuadTo(27, 30, 16, 30).QuadTo(5, 30, 5, 19).QuadTo(5, 14, 16, 1).Fill()
			d.SetFillColor(core.RGB(0x389dcd)).BeginPath().MoveTo(21, 8).QuadTo(37, 31, 13, 29).QuadTo(27, 24, 21, 8).Fill()
			dot(0xdbfffa, 11, 18, 2.6)
		case Wheat:
			d.Translate(16, 16).Rotate(0.57).Translate(-16, -16)
			d.SetFillColor(core.RGB(0xe2ac57)).FillRect(15, 6, 2, 27)
			poly(cream, 16, -1, 19, 4, 16, 10, 13, 4)
			for y := float32(6); y < 21; y += 6 {
				poly(sun, 8, y, 14, y+3, 16, y+8, 10, y+6)
				poly(0xffdf83, 24, y, 18, y+3, 16, y+8, 22, y+6)
			}
		case LeafSpring, LeafSummer, LeafEarly, LeafLate, LeafEarlyWinter, LeafWinter:
			var c uint32
			switch b {
			case LeafSpring:
				c = 0x9fe27a
			case LeafSummer:
				c = 0x9fd967
			case LeafEarly:
				c = 0xffbf4b
			case LeafEarlyWinter:
				c = 0xa9bec4
			case LeafWinter:
				c = 0x8fb6d1
			default:
				c = 0xff7952
			}
			d.SetFillColor(core.RGB(c)).BeginPath().MoveTo(28, 3).QuadTo(30, 29, 8, 25).QuadTo(0, 6, 28, 3).Fill()
			switch b {
			case LeafSpring:
				poly(0xffc6dc, 16, 9, 20, 13, 16, 18, 12, 13)
				dot(0xfff4cc, 16, 13, 2.4)
			case LeafEarlyWinter:
				// Frost on the upper edge and a faint tawny vein.
				poly(0xf2f6f7, 9, 7, 22, 8, 26, 14, 15, 12)
				poly(0xe6c48f, 2, 28, 23, 9, 5, 30)
				dot(0xf7fbfc, 20, 20, 2.0)
			case LeafWinter:
				// Snow-laden icy leaf with a soft snow flake.
				poly(0xf7fbfd, 8, 7, 22, 6, 27, 13, 15, 13)
				poly(0x6f97b5, 2, 28, 23, 9, 5, 30)
				dot(0xffffff, 20, 19, 2.2)
				dot(0xffffff, 13, 14, 1.5)
			default:
				poly(0xffe8a8, 2, 28, 23, 9, 5, 30)
			}
		case Atlas:
			poly(0x604c31, 1, 6, 11, 2, 21, 6, 31, 2, 31, 26, 21, 30, 11, 26, 1, 30)
			poly(cream, 3, 8, 11, 5, 21, 9, 29, 6, 29, 24, 21, 27, 11, 23, 3, 27)
			poly(0x83b479, 3, 15, 11, 9, 21, 18, 29, 12, 29, 24, 21, 27, 11, 23, 3, 27)
			poly(0x448b87, 3, 23, 11, 16, 21, 20, 29, 15, 29, 18, 21, 24, 11, 19, 3, 26)
			poly(0xef7542, 17, 12, 23, 10, 21, 17)
		case Die:
			poly(cream, 2, 8, 16, 1, 30, 8, 30, 23, 16, 31, 2, 23)
			poly(0xd79d63, 16, 15, 30, 8, 30, 23, 16, 31)
			poly(0xffda8b, 2, 8, 16, 15, 16, 31, 2, 23)
			dot(0xba623e, 16, 8, 2.6)
			for _, p := range [][2]float32{{6, 15}, {12, 23}, {20, 17}, {26, 14}, {20, 24}, {26, 21}} {
				dot(ink, p[0], p[1], 1.6)
			}
		case Compass:
			dot(sun, 16, 16, 15)
			dot(cream, 16, 16, 12)
			dot(0x437575, 16, 16, 10)
			poly(0xff8357, 10, 14, 23, 5, 21, 19)
			poly(cream, 10, 14, 21, 19, 9, 27)
			dot(ink, 16, 16, 2)
		case Eye:
			d.SetFillColor(core.RGB(cream)).BeginPath().MoveTo(0, 16).QuadTo(16, -5, 32, 16).QuadTo(16, 37, 0, 16).Fill()
			dot(0x5cadab, 16, 16, 8)
			dot(ink, 16, 16, 4.6)
			dot(cream, 18, 13, 2)
		case Gear:
			d.Translate(16, 16).SetFillColor(core.RGB(cream))
			for range 8 {
				d.BeginPath().RoundRect(-2.8, -15, 5.6, 8, 1).Fill().Rotate(math.Pi / 4)
			}
			dot(cream, 0, 0, 11.8)
			dot(ink, 0, 0, 5.6)
		case Down:
			poly(cream, 0, 11, 4, 7, 16, 19, 28, 7, 32, 11, 16, 27)
		case Close:
			d.Translate(16, 16).Rotate(math.Pi/4).SetFillColor(core.RGB(Brown)).FillRect(-2, -14, 4, 28).FillRect(-14, -2, 28, 4)
		case Sun:
			dot(0xffc35a, 16, 16, 6.8)
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				dot(0xffe08a, 16+float32(math.Cos(a))*12.3, 16+float32(math.Sin(a))*12.3, 2.3)
			}
			dot(0xfff4cc, 16, 16, 4.2)
		case Moon:
			dot(0xe8f1fb, 16, 16, 11)
			dot(0xb7cde4, 12, 12, 3.0)
			dot(0xb7cde4, 20.5, 18.5, 2.4)
			dot(0xb7cde4, 13.5, 21, 1.8)
		case Pause:
			d.SetFillColor(core.RGB(cream))
			d.BeginPath().RoundRect(8, 6, 5.5, 20, 1.5).Fill()
			d.BeginPath().RoundRect(18.5, 6, 5.5, 20, 1.5).Fill()
		case Play:
			poly(cream, 9, 5, 27, 16, 9, 27)
		case Cottage:
			// A little thatched cottage: straw roof, cream plaster and timber.
			poly(0x7c5a37, 4, 27, 4, 15, 16, 7, 28, 15, 28, 27)
			poly(0xf1e6cf, 6, 27, 6, 15, 16, 9, 26, 15, 26, 27)
			poly(0xd9b25f, 1, 15, 15, 3, 16, 5, 31, 15, 28, 17, 16, 8, 4, 17)
			poly(0xe7c574, 6, 13, 16, 6, 16, 8, 26, 15, 16, 11)
			poly(0xb98c47, 1, 15, 16, 8, 31, 15, 28, 17, 16, 11)
			poly(0x6a4529, 13, 27, 13, 20, 16, 16, 19, 20, 19, 27)
			poly(0x6b472d, 7, 18, 11, 18, 11, 22, 7, 22)
			poly(0x3f5152, 8, 19, 10, 19, 10, 21, 8, 21)
			poly(0x6b472d, 21, 18, 25, 18, 25, 22, 21, 22)
			poly(0x3f5152, 22, 19, 24, 19, 24, 21, 22, 21)
		case Road:
			// A winding pale dirt trail with ragged grassy edges and dust specks.
			poly(0x6f9f48, 3, 17, 7, 25, 13, 28, 20, 26, 28, 12, 30, 5)
			poly(0x87613a, 7, 2, 15, 2, 19, 11, 26, 18, 28, 29, 15, 30, 10, 21, 4, 13)
			poly(0xdcb574, 9, 4, 13, 4, 16, 11, 23, 19, 25, 27, 17, 27, 12, 20, 6, 12)
			poly(0xf1d295, 10, 5, 12, 5, 14, 12, 20, 20, 22, 24, 19, 24, 14, 20, 8, 12)
			poly(0xc59555, 17, 13, 20, 18, 18, 18)
			dot(0x7a5634, 16, 25, 1.2)
			dot(0xf4dfad, 10, 8, 1.0)
			poly(0x89b554, 4, 18, 7, 25, 4, 26)
		case Farm:
			// Golden wheat plot ringed by a post-and-rail fence.
			poly(0xd9b25f, 4, 16, 16, 10, 29, 15, 29, 26, 16, 29, 4, 25)
			poly(0xf0cc72, 8, 17, 16, 13, 25, 17, 25, 22, 16, 25, 7, 22)
			poly(0xb98c47, 11, 16, 12, 15, 13, 22, 12, 23)
			poly(0xe7c574, 18, 14, 19, 13, 20, 21, 19, 22)
			for _, x := range []float32{2, 8, 15, 23, 30} {
				d.SetFillColor(core.RGB(0x7c5a37)).FillRect(x-1, 11, 2, 19)
			}
			poly(0x8a6238, 1, 15, 31, 13, 31, 16, 1, 18)
			poly(0x9c7446, 2, 22, 30, 20, 30, 23, 2, 25)
		case WeatherFair:
			dot(sun, 10, 10, 5.2)
			dot(cream, 10, 10, 2.5)
			cloud(0xfff4e4, 19, 16, 0.92)
		case WeatherCloudy:
			dot(sun, 9, 10, 4.4)
			cloud(0xf1eee2, 17, 18, 1.08)
		case WeatherOvercast:
			cloud(0xaebbc2, 12, 13, 0.95)
			cloud(0xdbe3e6, 19, 19, 1.05)
		case WeatherLightRain:
			cloud(0xd9e2e5, 16, 12, 1.15)
			raindrop(0x7fd4ef, 10, 20, 5.5)
			raindrop(0x7fd4ef, 21, 20, 5.5)
		case WeatherHeavyRain:
			cloud(0xb8c5ca, 16, 11, 1.2)
			raindrop(0x7fd4ef, 8, 19, 6.5)
			raindrop(0x9de2fa, 13, 21, 6.5)
			raindrop(0x7fd4ef, 18, 19, 6.5)
			raindrop(0x9de2fa, 23, 21, 6.5)
		case WeatherLightSnow:
			cloud(0xe1e8ea, 16, 12, 1.15)
			snow(0xffffff, 11, 22, 3)
			snow(0xffffff, 21, 22, 3)
		case WeatherHeavySnow:
			cloud(0xcfdade, 16, 11, 1.2)
			snow(0xffffff, 8, 20, 2.8)
			snow(0xffffff, 13, 24, 2.8)
			snow(0xffffff, 19, 20, 2.8)
			snow(0xffffff, 24, 24, 2.8)
		case WeatherFog:
			cloud(0xcbd7d8, 16, 10, 0.95)
			d.SetFillColor(core.RGB(0xe8efec))
			d.BeginPath().RoundRect(5, 17, 22, 2.8, 1.4).Fill()
			d.BeginPath().RoundRect(8, 22, 18, 2.8, 1.4).Fill()
			d.BeginPath().RoundRect(5, 27, 13, 2.4, 1.2).Fill()
		}
	}}
}
