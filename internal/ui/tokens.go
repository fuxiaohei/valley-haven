// Package ui holds Valleyhaven's reusable interface tokens and widgets. It is
// deliberately free of map/render/app dependencies, so new panels, overlays and
// editor-like controls can be added without growing the app package.
package ui

import (
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/theme"
)

// Warm paper palette shared by all interface panels. The colors are sRGB
// 0xRRGGBB values passed to core.RGB / core.RGBA.
// The colour tokens are package variables because the active theme can change
// them through ApplySkin. They are read only on the UI/main graph; no
// background worker touches them. The initial values are the valley palette.
var (
	Paper       uint32 = 0xf6eedf
	PaperLight  uint32 = 0xfbf4e6
	PanelBorder uint32 = 0x9a7750
	BrownDeep   uint32 = 0x5b3d26
	Brown       uint32 = 0x7a5a3a
	BrownMuted  uint32 = 0x8c6f50
	Pine        uint32 = 0x203d38
	PineLight   uint32 = 0x34564b
	Mint        uint32 = 0xc1d9bd
	Accent      uint32 = 0x47846a
	Gold        uint32 = 0xf4c665
	Brass       uint32 = 0xc39b54
	Track       uint32 = 0xe2d2b4
	DarkText    uint32 = 0x4a2f1a
)

// Named page palettes. They live beside the base tokens so ApplySkin is the
// single place that accepts a theme UI snapshot.
var (
	SettingPanelDark    uint32 = 0x1b3b34
	SettingPanel        uint32 = 0x294c43
	SettingPanelLight   uint32 = 0x3a6558
	SettingCardTop      uint32 = 0xa5b0a4
	SettingCardBottom   uint32 = 0x8a9b90
	SettingInk          uint32 = 0x24453c
	SettingInkSoft      uint32 = 0x35584d
	SettingLabel        uint32 = 0xf5f8ee
	SettingLabelMuted   uint32 = 0xdde8dd
	SettingSidebarText  uint32 = 0xd9e7dc
	SettingSidebarMuted uint32 = 0xaac6b8
	SettingGold         uint32 = 0xf2cf82
	SettingGoldLight    uint32 = 0xf8e2a9
	SettingGoldDark     uint32 = 0xe4b65c
	SettingChip         uint32 = 0xf5efde
	SettingChipBorder   uint32 = 0x869d90
	SettingTrack        uint32 = 0x5d786d
	SettingTeal         uint32 = 0x4fb3a1
	SettingTealLight    uint32 = 0xa8e5cf

	NGTitle        uint32 = 0xf4c866
	NGSubtitle     uint32 = 0xc5dbce
	NGInner        uint32 = 0xd9d3c5
	NGCream        uint32 = 0xf5eee2
	NGCreamLight   uint32 = 0xfbf4e8
	NGChipBorder   uint32 = 0xc8b39a
	NGDivider      uint32 = 0x304f43
	NGInk          uint32 = 0x24493f
	NGInkSoft      uint32 = 0x356050
	NGSelectedText uint32 = 0xf8e5af
	SeedBorder     uint32 = 0xc59b4d
)

// platform sans-serif as fallback. Registered in main.go via nsgo.Fonts (and
// by the app tests for rasterized screenshots).
const FontFamily = "MiSans, sans-serif"

// ApplySkin writes a theme UI snapshot into the shared semantic tokens. The app
// calls it on the UI graph before the views rebuild after a theme commit.
func ApplySkin(skin theme.UISkin) {
	Paper, PaperLight = skin.Paper, skin.PaperLight
	PanelBorder, BrownDeep, Brown, BrownMuted = skin.PanelBorder, skin.BrownDeep, skin.Brown, skin.BrownMuted
	Pine, PineLight, Mint, Accent = skin.Pine, skin.PineLight, skin.Mint, skin.Accent
	Gold, Brass, Track, DarkText = skin.Gold, skin.Brass, skin.Track, skin.DarkText
	SettingPanelDark, SettingPanel, SettingPanelLight = skin.SettingPanelDark, skin.SettingPanel, skin.SettingPanelLight
	SettingCardTop, SettingCardBottom = skin.SettingCardTop, skin.SettingCardBottom
	SettingInk, SettingInkSoft = skin.SettingInk, skin.SettingInkSoft
	SettingLabel, SettingLabelMuted = skin.SettingLabel, skin.SettingLabelMuted
	SettingSidebarText, SettingSidebarMuted = skin.SettingSidebarText, skin.SettingSidebarMuted
	SettingGold, SettingGoldLight, SettingGoldDark = skin.SettingGold, skin.SettingGoldLight, skin.SettingGoldDark
	SettingChip, SettingChipBorder, SettingTrack = skin.SettingChip, skin.SettingChipBorder, skin.SettingTrack
	SettingTeal, SettingTealLight = skin.SettingTeal, skin.SettingTealLight
	NGTitle, NGSubtitle, NGInner = skin.NGTitle, skin.NGSubtitle, skin.NGInner
	NGCream, NGCreamLight, NGChipBorder = skin.NGCream, skin.NGCreamLight, skin.NGChipBorder
	NGDivider, NGInk, NGInkSoft = skin.NGDivider, skin.NGInk, skin.NGInkSoft
	NGSelectedText, SeedBorder = skin.NGSelectedText, skin.SeedBorder
}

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
