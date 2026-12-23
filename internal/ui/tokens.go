// Package ui holds Valleyhaven's reusable interface tokens and widgets. It is
// deliberately free of map/render/app dependencies, so new panels, overlays and
// editor-like controls can be added without growing the app package.
package ui

import "github.com/nsgo-dev/nsgo/core"

// Warm paper palette shared by all interface panels. The colors are sRGB
// 0xRRGGBB values passed to core.RGB / core.RGBA.
const (
	Paper       = 0xf6eedf
	PaperLight  = 0xfbf4e6
	PanelBorder = 0x9a7750
	BrownDeep   = 0x5b3d26
	Brown       = 0x7a5a3a
	BrownMuted  = 0x8c6f50
	Pine        = 0x203d38
	PineLight   = 0x34564b
	Mint        = 0xc1d9bd
	Accent      = 0x47846a
	Gold        = 0xf4c665
	Brass       = 0xc39b54
	Track       = 0xe2d2b4
	DarkText    = 0x4a2f1a

	// FontFamily is the interface font stack: bundled MiSans weights with the
	// platform sans-serif as fallback. Registered in main.go via nsgo.Fonts (and
	// by the app tests for rasterized screenshots).
	FontFamily = "MiSans, sans-serif"
)

// Fill returns an absolutely-positioned style spanning the parent.
func Fill() core.Style {
	return core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
}

// PaperCard returns the base warm-paper panel style: cream background, brown
// border, rounded corners and a soft drop shadow.
func PaperCard() core.Style {
	return core.Style{
		Background:   core.RGB(Paper),
		BorderWidth:  2,
		BorderColor:  core.RGB(Brass),
		CornerRadius: 16,
		Padding:      core.All(14),
		ShadowColor:  core.RGBA(0x4b3524, 0.24),
		ShadowOffset: core.Point{X: 0, Y: 3},
		ShadowRadius: 9,
	}
}

// HoverCard wraps a card and reports mouse enter/leave so the app can tell
// pointer gestures over interface panels from map gestures.
func HoverCard(id string, onHover func(id string, over bool), style core.Style, children ...core.Node) core.View {
	return core.View{
		TestID:       id,
		Style:        style,
		Children:     children,
		OnMouseEnter: func(core.MouseEvent) { onHover(id, true) },
		OnMouseLeave: func(core.MouseEvent) { onHover(id, false) },
	}
}
