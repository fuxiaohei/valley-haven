package app

import (
	"fmt"
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

func (a *valleyApp) heading(key string) core.Node {
	st := row(10)
	st.JustifyContent = core.JustifySpaceBetween
	return core.View{Style: st, Children: []core.Node{
		a.labelMedium(key, ui.Pine, 17),
		base.Button{TestID: "close-panel", LabelFunc: func() string { return a.t("button.close") }, OnPress: func(core.PressEvent) { a.showPanel(panelNone) }, Style: core.Style{Padding: core.All(4), CornerRadius: 7, Hover: &core.Style{Background: core.RGB(ui.Track)}}, Children: []core.Node{ui.Close.Icon(18)}},
	}}
}

func (a *valleyApp) popover(key string, content ...core.Node) core.Node {
	st := ui.PaperCard()
	insets := desktop.TitleBar(a.cx)
	st.Position, st.Top, st.Right = core.Absolute, core.Pt(max(TitleBarHeight, insets.Top)+10), core.Pt(insets.Right+12)
	st.Gap = 9
	return ui.HoverCard("tool-panel", a.onHover, st, append([]core.Node{a.heading(key)}, content...)...)
}

func (a *valleyApp) helpPanel() core.Node {
	return a.popover("panel.help", a.label("hint.pan", ui.Brown, 13), a.label("hint.orbit", ui.Brown, 13), a.label("hint.zoom", ui.Brown, 13), a.label("hint.placeRoad", ui.Brown, 13))
}

var seasons = [...]struct {
	id, key string
	value   int
	icon    ui.Badge
}{
	{"season-spring", "season.spring", mapgen.SeasonSpring, ui.LeafSpring},
	{"season-summer", "season.summer", mapgen.SeasonSummer, ui.LeafSummer},
	{"season-early", "season.early", mapgen.SeasonEarly, ui.LeafEarly},
	{"season-late", "season.late", mapgen.SeasonLate, ui.LeafLate},
	{"season-early-winter", "season.earlyWinter", mapgen.SeasonEarlyWinter, ui.LeafEarlyWinter},
	{"season-deep-winter", "season.deepWinter", mapgen.SeasonDeepWinter, ui.LeafWinter},
}

func (a *valleyApp) seasonPanel() core.Node {
	var choices []core.Node
	for _, s := range seasons {
		choices = append(choices, ui.ToggleButton(ui.ToggleButtonConfig{
			ID: s.id, Label: func() string { return a.t(s.key) }, Icon: s.icon,
			Selected: func() bool { _ = a.paramsTick.Get(); return a.params.Season == s.value },
			OnPress: func() {
				a.showPanel(panelNone)
				a.switchSeason(s.value)
			},
		}))
	}
	return a.popover("label.season", choices...)
}

func (a *valleyApp) seedRow() core.Node {
	seedBox := core.View{TestID: "seed-field", StyleFunc: func() core.Style {
		border := core.RGB(ui.Track)
		if a.seedFocused.Get() {
			border = core.RGB(ui.Accent)
		}
		return core.Style{FlexGrow: 1, Background: core.RGB(ui.PaperLight), BorderWidth: 2, BorderColor: border, CornerRadius: 9, Padding: core.Symmetric(6, 10)}
	}, OnPressDown: func(core.PressEvent) {
		a.seedFocused.Set(true)
		a.seedReplace = true
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
	}, Children: []core.Node{core.Text{TestID: "seed-text", ContentFunc: func() string {
		v := a.seedInput.Get()
		if a.seedFocused.Get() {
			v += "|"
		}
		return v
	}, Style: core.Style{Color: core.RGB(ui.Pine), FontSize: 15, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}}}}
	return core.View{Style: row(9), Children: []core.Node{
		a.label("label.seed", ui.Brown, 13), seedBox,
		ui.SmallButton("regenerate", func() string { return a.t("button.generate") }, func() { a.seedFocused.Set(false); a.applySeedInput() }, false),
	}}
}

func (a *valleyApp) controlPanel() core.Node {
	st := ui.PaperCard()
	st.Width = core.Pt(min(474, a.cx.Env().Window().Width-24))
	st.Gap = 12
	slider := func(id, labelKey string, lo, hi float32, get func(*mapgen.Params) *float32, format func(float32) string) core.Node {
		return ui.Slider(ui.SliderConfig{ID: id, Label: func() string { return a.t(labelKey) }, Min: lo, Max: hi,
			Value: func() float32 { _ = a.paramsTick.Get(); return *get(&a.params) }, Format: format,
			OnChange: func(v float32) {
				a.setParam(func(p *mapgen.Params) { *get(p) = v })
				a.schedulePreview()
			},
			OnCommit: a.commitSliderGeneration})
	}
	pair := func(left, right core.Node) core.Node {
		wrap := func(slider core.Node) core.Node {
			return core.View{Style: core.Style{Width: core.Pct(47)}, Children: []core.Node{slider}}
		}
		s := row(0)
		s.JustifyContent = core.JustifySpaceBetween
		return core.View{Style: s, Children: []core.Node{wrap(left), wrap(right)}}
	}
	footer := core.Text{TestID: "stats-detail", ContentFunc: func() string {
		_ = a.mapTick.Get()
		s := a.mapData.Stats
		return fmt.Sprintf("%s %d   ·   %s %d   ·   %s %.2fs", a.t("stat.rocks"), s.Rocks, a.t("stat.bushes"), s.Bushes, a.t("stat.genTime"), a.mapDuration.Seconds())
	}, Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 11, FontVariant: core.FontTabularNums}}
	return bottomCenter(90, ui.HoverCard("tool-panel", a.onHover, st,
		a.heading("panel.title"), a.seedRow(),
		pair(slider("valley-size", "label.valleySize", 0.6, 1.3, func(p *mapgen.Params) *float32 { return &p.ValleySize }, func(v float32) string { return fmt.Sprintf("%.2f", v) }),
			slider("mountain-height", "label.mountainHeight", 14, 44, func(p *mapgen.Params) *float32 { return &p.MountainHeight }, func(v float32) string { return fmt.Sprintf("%.0f m", v) })),
		pair(slider("water-level", "label.waterLevel", 0, 1, func(p *mapgen.Params) *float32 { return &p.WaterLevel }, func(v float32) string { return fmt.Sprintf("%.0f%%", v*100) }),
			slider("valley-relief", "label.valleyRelief", 0.2, 1.6, func(p *mapgen.Params) *float32 { return &p.ValleyRelief }, func(v float32) string { return fmt.Sprintf("%.2fx", v) })),
		slider("forest-density", "label.forestDensity", 0.2, 1.6, func(p *mapgen.Params) *float32 { return &p.ForestDensity }, func(v float32) string { return fmt.Sprintf("%.2fx", v) }),
		footer))
}
