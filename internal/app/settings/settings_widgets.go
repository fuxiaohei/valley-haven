package settings

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/ui"
)

// Settings panel palette sampled from docs/refs/jm-1-settings.png: a dark
// teal glass shell around a muted sage content card with brass/gold accents.
const (
	setPanelDark    = 0x1b3b34
	setPanel        = 0x294c43
	setPanelLight   = 0x3a6558
	setCardTop      = 0xa5b0a4
	setCardBottom   = 0x8a9b90
	setInk          = 0x24453c
	setInkSoft      = 0x35584d
	setLabel        = 0xf5f8ee
	setLabelMuted   = 0xdde8dd
	setSidebarText  = 0xd9e7dc
	setSidebarMuted = 0xaac6b8
	setGold         = 0xf2cf82
	setGoldLight    = 0xf8e2a9
	setGoldDark     = 0xe4b65c
	setChip         = 0xf5efde
	setChipBorder   = 0x869d90
	setTrack        = 0x5d786d
	setTeal         = 0x4fb3a1
	setTealLight    = 0xa8e5cf
)

func setTextStyle(size core.Points, color uint32, weight core.FontWeight) core.Style {
	st := core.Style{Color: core.RGB(color), FontSize: size, FontWeight: weight}
	if color == setLabel || color == setSidebarText || color == setGold || color == setGoldLight {
		st.TextShadowColor = core.RGBA(0x102a24, 0.42)
		st.TextShadowOffset = core.Point{Y: 1}
		st.TextShadowRadius = 2
	}
	return st
}

type settingsIconLabelConfig struct {
	Key    string
	Glyph  ui.Glyph
	Width  core.Points
	Size   core.Points
	Color  uint32
	Bold   bool
	Shrink bool
}

func settingsIconLabel(cfg settingsIconLabelConfig) core.Node {
	glyphColor := uint32(setInkSoft)
	if cfg.Color == setLabel || cfg.Color == setSidebarText || cfg.Color == ui.PaperLight || cfg.Color == setGold {
		glyphColor = setInkSoft
	}
	st := row(9)
	if cfg.Width > 0 {
		st.Width = core.Pt(cfg.Width)
		st.FlexShrink = core.NoShrink
	}
	if cfg.Shrink {
		st.FlexShrink = core.Shrink(1)
		st.MinWidth = core.Pt(0)
	}
	size := cfg.Size
	if size <= 0 {
		size = 13
	}
	weight := core.FontWeightMedium
	if cfg.Bold {
		weight = core.FontWeightBold
	}
	children := []core.Node{}
	if cfg.Glyph >= 0 {
		icon := ui.GlyphSpeaker
		if cfg.Glyph != 0 {
			icon = cfg.Glyph
		}
		children = append(children, core.View{
			PointerEvents: core.PointerEventsNone,
			Style:         core.Style{Width: core.Pt(20), Height: core.Pt(20), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children:      []core.Node{icon.Icon(19, glyphColor)},
		})
	}
	children = append(children, core.Text{
		Content: cfg.Key,
		Style:   setTextStyle(size, cfg.Color, weight),
	})
	return core.View{Style: st, Children: children}
}

func settingsLabelNode(text string, width core.Points, glyph ui.Glyph) core.Node {
	return settingsIconLabel(settingsIconLabelConfig{Key: text, Glyph: glyph, Width: width, Size: 14, Color: setLabel})
}

func settingsHint(text string) core.Node {
	return core.Text{
		Content: text,
		Style:   core.Style{Color: core.RGBA(setInk, 0.86), FontSize: 11, LineHeight: 16},
	}
}

func settingsDivider() core.Node {
	return core.View{Style: core.Style{Height: core.Pt(1), Background: core.RGBA(0x27483e, 0.18)}}
}

func settingsSectionTitle(text string) core.Node {
	return core.Text{
		Content: text,
		Style:   core.Style{Color: core.RGB(setInk), FontSize: 12, FontWeight: core.FontWeightBold, LetterSpacing: 0.3, Margin: core.Edges{Top: 4}},
	}
}

func settingsRow(left, right core.Node) core.Node {
	return core.View{Style: row(10), Children: []core.Node{left, right}}
}

// settingsSliderConfig describes one dark-panel slider row with an icon label,
// mint/gold track and cream value chip.
type settingsSliderConfig struct {
	ID         string
	Label      string
	Glyph      ui.Glyph
	LabelWidth core.Points
	Min, Max   float64
	Value      float64
	Format     func(float64) string
	Center     bool
	OnCommit   func(float64)
}

func settingsSlider(cx *core.Scope, cfg settingsSliderConfig) core.Node {
	if cfg.LabelWidth <= 0 {
		cfg.LabelWidth = 156
	}
	if cfg.Format == nil {
		cfg.Format = func(v float64) string { return fmt.Sprintf("%.0f%%", v*100) }
	}
	valueSig := core.NewSignal(cx, cfg.Value)
	clamp := func(v float64) float64 {
		if v < cfg.Min {
			v = cfg.Min
		}
		if v > cfg.Max {
			v = cfg.Max
		}
		return v
	}
	frac := func() float32 {
		if cfg.Max == cfg.Min {
			return 0
		}
		return float32((valueSig.Get() - cfg.Min) / (cfg.Max - cfg.Min))
	}
	clamp01 := func(v float32) float32 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	var width float32
	dragging := false
	setFromX := func(x core.Points) {
		if width <= 0 {
			return
		}
		t := clamp01(float32(x) / width)
		valueSig.Set(cfg.Min + (cfg.Max-cfg.Min)*float64(t))
	}
	commit := func() {
		if !dragging {
			return
		}
		dragging = false
		if cfg.OnCommit != nil {
			cfg.OnCommit(clamp(valueSig.GetUntracked()))
		}
	}

	knob := core.View{
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Width:        core.Pt(18),
			Height:       core.Pt(18),
			CornerRadius: 9,
			Background:   core.RGB(setGold),
			BorderWidth:  2,
			BorderColor:  core.RGB(0xfff1c9),
			ShadowColor:  core.RGBA(0x102b24, 0.4),
			ShadowOffset: core.Point{Y: 2},
			ShadowRadius: 4,
		},
	}
	trackChildren := []core.Node{
		core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Top: core.Pt(7), Height: core.Pt(8), Background: core.RGBA(setTrack, 0.72), CornerRadius: 4}},
	}
	if cfg.Center && cfg.Min < 0 && cfg.Max > 0 {
		trackChildren = append(trackChildren,
			core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(7), Width: core.Pct(50), Height: core.Pt(8), Direction: core.Row, JustifyContent: core.JustifyEnd}, Children: []core.Node{
				core.View{PointerEvents: core.PointerEventsNone, StyleFunc: func() core.Style {
					v := valueSig.Get()
					w := float32(0)
					if v < 0 {
						w = float32(-v)
					}
					return core.Style{Width: core.Pct(w * 100), Height: core.Pt(8), CornerRadius: 4, Gradients: []core.Gradient{core.LinearGradient(90, core.RGB(setTealLight), core.RGB(setTeal))}}
				}},
			}},
			core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{Position: core.Absolute, Left: core.Pct(50), Top: core.Pt(7), Width: core.Pct(50), Height: core.Pt(8), Direction: core.Row, JustifyContent: core.JustifyStart}, Children: []core.Node{
				core.View{PointerEvents: core.PointerEventsNone, StyleFunc: func() core.Style {
					v := valueSig.Get()
					w := float32(0)
					if v > 0 {
						w = float32(v)
					}
					return core.Style{Width: core.Pct(w * 100), Height: core.Pt(8), CornerRadius: 4, Gradients: []core.Gradient{core.LinearGradient(90, core.RGB(setTeal), core.RGB(setTealLight))}}
				}},
			}},
		)
	} else {
		trackChildren = append(trackChildren, core.View{
			PointerEvents: core.PointerEventsNone,
			StyleFunc: func() core.Style {
				return core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(7), Width: core.Pct(clamp01(frac()) * 100), Height: core.Pt(8), CornerRadius: 4, Gradients: []core.Gradient{core.LinearGradient(90, core.RGB(setTeal), core.RGB(setTealLight))}}
			},
		})
	}
	trackChildren = append(trackChildren, core.View{
		PointerEvents: core.PointerEventsNone,
		StyleFunc: func() core.Style {
			return core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pct(clamp01(frac()) * 100), Height: core.Pt(22), Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd}
		},
		Children: []core.Node{knob},
	})

	track := core.View{
		TestID:        "settings-slider-track-" + cfg.ID,
		Style:         core.Style{FlexGrow: 1, Height: core.Pt(22)},
		PanActivation: core.PanActivation{ActiveOffsetX: 2, ActiveOffsetY: 2},
		OnLayout:      func(b core.Bounds) { width = float32(b.Size.Width) },
		OnPressDown: func(ev core.PressEvent) {
			dragging = true
			setFromX(ev.Position.X)
		},
		OnMouseMove: func(ev core.MouseEvent) {
			if dragging && ev.PressedButton == core.MouseButtonLeft {
				setFromX(ev.Position.X)
			}
		},
		OnPan: func(ev core.PanEvent) {
			switch ev.Phase {
			case core.GestureBegan, core.GestureChanged:
				dragging = true
				setFromX(ev.Position.X)
			case core.GestureEnded, core.GestureCancelled:
				commit()
			}
		},
		OnPressUp: func(core.PressEvent) { commit() },
		Children:  trackChildren,
	}

	chip := core.View{
		Style: core.Style{
			Width:          core.Pt(58),
			Height:         core.Pt(28),
			Background:     core.RGB(setChip),
			BorderWidth:    1,
			BorderColor:    core.RGBA(setChipBorder, 0.75),
			CornerRadius:   7,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{core.Text{
			TestID: "settings-slider-value-" + cfg.ID,
			ContentFunc: func() string {
				return cfg.Format(valueSig.Get())
			},
			Style: core.Style{Color: core.RGB(setInk), FontSize: 12, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
		}},
	}

	return core.View{
		TestID: "settings-row-" + cfg.ID,
		Style:  row(10),
		Children: []core.Node{
			settingsLabelNode(cfg.Label, cfg.LabelWidth, cfg.Glyph),
			track,
			chip,
		},
	}
}

// settingsToggleRow renders a full-width clickable row with a gold/green pill
// switch and its state label, matching the reference panel's switches.
func (g *Controller) settingsToggleRow(id, label string, glyph ui.Glyph, checked bool, labelWidth core.Points, onToggle func(bool)) core.Node {
	if labelWidth <= 0 {
		labelWidth = 156
	}
	pillBg := core.RGB(0xc59f59)
	justify := core.JustifyStart
	state := g.host.T("settings.audio.off")
	if checked {
		pillBg = core.RGB(0x3f806e)
		justify = core.JustifyEnd
		state = g.host.T("settings.audio.on")
	}
	pill := core.View{
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Width:          core.Pt(42),
			Height:         core.Pt(24),
			CornerRadius:   12,
			Padding:        core.Symmetric(2, 2),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: justify,
			Background:     pillBg,
			BorderWidth:    1,
			BorderColor:    core.RGBA(0x1d3a32, 0.28),
		},
		Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(19), Height: core.Pt(19), CornerRadius: 10, Background: core.RGB(0xfff8e8), ShadowColor: core.RGBA(0x122b24, 0.35), ShadowOffset: core.Point{Y: 1}, ShadowRadius: 2}}},
	}
	right := core.View{
		Style: row(8),
		Children: []core.Node{
			pill,
			core.Text{Content: state, Style: core.Style{Color: core.RGBA(setInk, 0.82), FontSize: 11, Width: core.Pt(34)}},
		},
	}
	return base.Button{
		TestID:    id,
		LabelFunc: func() string { return label },
		OnPress:   func(core.PressEvent) { onToggle(!checked) },
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          10,
			Height:       core.Pt(36),
			Padding:      core.Symmetric(0, 2),
			CornerRadius: 8,
		},
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{
			settingsLabelNode(label, labelWidth, glyph),
			core.View{Style: core.Style{FlexGrow: 1}},
			right,
		},
	}
}

type settingsOption struct {
	Value string
	Label string
}

func settingsChoiceRow(id, label string, glyph ui.Glyph, labelWidth core.Points, options []settingsOption, selected string, onSelect func(string)) core.Node {
	if labelWidth <= 0 {
		labelWidth = 156
	}
	chips := make([]core.Node, 0, len(options))
	for _, opt := range options {
		value := opt.Value
		active := value == selected
		st := core.Style{
			Height:         core.Pt(28),
			Padding:        core.Symmetric(0, 10),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGBA(0xf5efde, 0.86),
			BorderWidth:    1,
			BorderColor:    core.RGBA(setChipBorder, 0.7),
			CornerRadius:   7,
			Hover:          &core.Style{Background: core.RGB(0xfff8e9)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		}
		fg := uint32(setInk)
		if active {
			st.Background = core.RGB(0x315a4f)
			st.BorderColor = core.RGB(setGold)
			st.Gradients = []core.Gradient{core.LinearGradient(160, core.RGBA(0x3a695b, 1), core.RGBA(0x274b42, 1))}
			st.Hover = &core.Style{Background: core.RGB(0x3e6e60)}
			fg = setGoldLight
		}
		optLabel := opt.Label
		chips = append(chips, base.Button{
			TestID:    id + "-" + opt.Value,
			LabelFunc: func() string { return optLabel },
			OnPress:   func(core.PressEvent) { onSelect(value) },
			Style:     st,
			Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Children: []core.Node{core.Text{
				Content: optLabel,
				Style:   core.Style{Color: core.RGB(fg), FontSize: 11, FontWeight: core.FontWeightMedium},
			}},
		})
	}
	return core.View{
		TestID: "settings-row-" + id,
		Style:  row(10),
		Children: []core.Node{
			settingsLabelNode(label, labelWidth, glyph),
			core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, Wrap: core.Wrap, Gap: 6, JustifyContent: core.JustifyEnd, AlignItems: core.AlignCenter}, Children: chips},
		},
	}
}

// settingsPasswordless field helper: option labels are plain strings from the
// caller; this helper only formats a percentage chip.
func pctText(v float64) string {
	return fmt.Sprintf("%d%%", int(v*100+0.5))
}

func signedPctText(v float64) string {
	p := int(v*100 + 0.5)
	switch {
	case p < 0:
		return fmt.Sprintf("%d%%", p)
	case p > 0:
		return fmt.Sprintf("+%d%%", p)
	default:
		return "0%"
	}
}

func settingsBindingTokens(bindings []string) []string {
	out := make([]string, 0, len(bindings))
	for _, token := range bindings {
		label := strings.TrimSpace(gameui.FormatBindingLabel(token))
		if label != "" {
			out = append(out, label)
		}
	}
	return out
}

func (g *Controller) settingsFooterButton(id, key string, glyph ui.Glyph, onPress func()) core.Node {
	return base.Button{
		TestID:    id,
		LabelFunc: func() string { return g.host.T(key) },
		OnPress:   func(core.PressEvent) { onPress() },
		Style: core.Style{
			FlexGrow:       1,
			Height:         core.Pt(44),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            9,
			Background:     core.RGBA(0xf3eedf, 0.94),
			Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0xfbf6e8, 0.96), core.RGBA(0xdfe5d7, 0.96))},
			BorderWidth:    1.5,
			BorderColor:    core.RGBA(0xd3b77e, 0.95),
			CornerRadius:   10,
			ShadowColor:    core.RGBA(0x152f29, 0.24),
			ShadowOffset:   core.Point{Y: 2},
			ShadowRadius:   5,
			Hover:          &core.Style{Background: core.RGB(0xfff9ec), BorderColor: core.RGB(0xf0d394)},
			Active:         &core.Style{Opacity: core.Alpha(0.82)},
		},
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{
			glyph.Icon(19, setInk),
			core.Text{ContentFunc: func() string { return g.host.T(key) }, Style: core.Style{Color: core.RGB(setInk), FontSize: 14, FontWeight: core.FontWeightMedium}},
		},
	}
}
