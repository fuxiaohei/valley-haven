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
	Accent      = 0x8a6443
	Gold        = 0xd5a94b
	GoldLight   = 0xe9cc80
	Track       = 0xe2d2b4
	Green       = 0x7d9b3d
	Blue        = 0x4fa7a0
	DarkText    = 0x4a2f1a
)

// Fill returns an absolutely-positioned style spanning the parent.
func Fill() core.Style {
	return core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
}

// PaperCard returns the base warm-paper panel style: cream background, brown
// border, rounded corners and a soft drop shadow.
func PaperCard() core.Style {
	return core.Style{
		Background:   core.RGBA(Paper, 0.96),
		BorderWidth:  2,
		BorderColor:  core.RGB(PanelBorder),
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
		Style:        style,
		Children:     children,
		OnMouseEnter: func(core.MouseEvent) { onHover(id, true) },
		OnMouseLeave: func(core.MouseEvent) { onHover(id, false) },
	}
}
