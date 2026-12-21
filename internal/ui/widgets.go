package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// SmallButton builds a compact button in the warm paper theme. accent uses the
// gold highlight; otherwise the button uses the forest green.
func SmallButton(id string, label func() string, onPress func(), accent bool) core.Node {
	bg := core.RGB(Accent)
	fg := core.RGB(PaperLight)
	if accent {
		bg = core.RGB(Gold)
		fg = core.RGB(DarkText)
	}
	return base.Button{
		TestID:    id,
		OnPress:   func(core.PressEvent) { onPress() },
		LabelFunc: label,
		Style: core.Style{
			Background:     bg,
			CornerRadius:   9,
			Padding:        core.Symmetric(6, 11),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Active:         &core.Style{Opacity: core.Alpha(0.82)},
			Hover:          &core.Style{Opacity: core.Alpha(0.92)},
		},
		Children: []core.Node{core.Text{ContentFunc: label, Style: core.Style{Color: fg, FontSize: 12, FontWeight: core.FontWeightBold}}},
	}
}

// ToggleButtonConfig describes one selectable chip (for example a season).
type ToggleButtonConfig struct {
	ID       string
	Label    func() string
	Icon     Badge
	Selected func() bool
	OnPress  func()
}

// ToggleButton builds a selectable illustrated menu option.
func ToggleButton(cfg ToggleButtonConfig) core.Node {
	return base.Button{
		TestID:    cfg.ID,
		OnPress:   func(core.PressEvent) { cfg.OnPress() },
		LabelFunc: cfg.Label,
		Selected:  cfg.Selected,
		StyleFunc: func() core.Style {
			bg := core.RGB(PaperLight)
			border := core.RGB(PanelBorder)
			if cfg.Selected() {
				bg = core.RGB(PineLight)
				border = core.RGB(Brass)
			}
			return core.Style{
				Direction:      core.Row,
				Gap:            8,
				MinWidth:       core.Pt(158),
				Background:     bg,
				BorderWidth:    1.5,
				BorderColor:    border,
				CornerRadius:   8,
				Padding:        core.Symmetric(6, 8),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			}
		},
		Children: []core.Node{cfg.Icon.Icon(20), core.Text{ContentFunc: cfg.Label, StyleFunc: func() core.Style {
			fg := core.RGB(Brown)
			if cfg.Selected() {
				fg = core.RGB(PaperLight)
			}
			return core.Style{Color: fg, FontSize: 12, FontWeight: core.FontWeightSemibold}
		}}},
	}
}

// SliderConfig describes a labelled numeric slider. Value is read inside
// reactive closures so it may read signals directly; OnChange fires while
// dragging and OnCommit once on release.
type SliderConfig struct {
	ID       string
	Label    func() string
	Min, Max float32
	Value    func() float32
	Format   func(float32) string
	OnChange func(float32)
	OnCommit func()
}

// Slider builds a paper-styled horizontal slider with a label row and a
// draggable knob. It supports mouse drags, touch and trackpad pan gestures.
func Slider(cfg SliderConfig) core.Node {
	var width float32
	dragging := false
	frac := func() float32 {
		v := cfg.Value()
		if cfg.Max == cfg.Min {
			return 0
		}
		t := (v - cfg.Min) / (cfg.Max - cfg.Min)
		if t < 0 {
			return 0
		}
		if t > 1 {
			return 1
		}
		return t
	}
	value := func() float32 { return cfg.Min + (cfg.Max-cfg.Min)*frac() }
	update := func(x core.Points) {
		if width <= 0 {
			return
		}
		t := float32(x) / width
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		if cfg.OnChange != nil {
			cfg.OnChange(cfg.Min + (cfg.Max-cfg.Min)*t)
		}
	}
	commit := func() {
		if !dragging {
			return
		}
		dragging = false
		if cfg.OnCommit != nil {
			cfg.OnCommit()
		}
	}

	return core.View{
		TestID: "slider-" + cfg.ID,
		Style:  core.Style{Gap: 3},
		OnLayout: func(b core.Bounds) {
			width = float32(b.Size.Width)
		},
		Children: []core.Node{
			core.View{Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter}, Children: []core.Node{
				core.Text{ContentFunc: cfg.Label, Style: core.Style{Color: core.RGB(Brown), FontSize: 12, FontWeight: core.FontWeightSemibold}},
				core.Text{TestID: "slider-value-" + cfg.ID, ContentFunc: func() string {
					return cfg.Format(value())
				}, Style: core.Style{Color: core.RGB(BrownDeep), FontSize: 12, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums}},
			}},
			core.View{
				TestID:        "slider-track-" + cfg.ID,
				Style:         core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pt(24)},
				PanActivation: core.PanActivation{ActiveOffsetX: 2, ActiveOffsetY: 2},
				OnPressDown: func(ev core.PressEvent) {
					dragging = true
					update(ev.Position.X)
				},
				OnMouseMove: func(ev core.MouseEvent) {
					if dragging && ev.PressedButton == core.MouseButtonLeft {
						update(ev.Position.X)
					}
				},
				OnPan: func(ev core.PanEvent) {
					switch ev.Phase {
					case core.GestureBegan, core.GestureChanged:
						dragging = true
						update(ev.Position.X)
					case core.GestureEnded, core.GestureCancelled:
						commit()
					}
				},
				OnPressUp: func(core.PressEvent) { commit() },
				Children: []core.Node{
					core.View{
						PointerEvents: core.PointerEventsBoxNone,
						Style:         core.Style{Direction: core.Row, AlignItems: core.AlignCenter, FlexGrow: 1, Height: core.Pt(7), Background: core.RGB(Track), CornerRadius: 5},
						Children: []core.Node{
							core.View{
								PointerEvents: core.PointerEventsBoxNone,
								StyleFunc: func() core.Style {
									return core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, AlignItems: core.AlignCenter, Width: core.Pct(frac() * 100), Height: core.Pt(7), Background: core.RGB(Accent), CornerRadius: 5}
								},
								Children: []core.Node{
									core.View{Style: core.Style{Position: core.Absolute, Right: core.Pt(-8), Top: core.Pt(-4.5), Width: core.Pt(16), Height: core.Pt(16), CornerRadius: 8, Background: core.RGB(PaperLight), BorderWidth: 2, BorderColor: core.RGB(Accent)}},
								},
							},
						},
					},
				},
			},
		},
	}
}
