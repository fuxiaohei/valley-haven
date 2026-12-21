package app

import (
	"fmt"
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

func (a *valleyApp) onHover(cardID string, over bool) {
	if over {
		a.uiHover[cardID] = true
		return
	}
	delete(a.uiHover, cardID)
}

func (a *valleyApp) isUIHovered() bool {
	for _, v := range a.uiHover {
		if v {
			return true
		}
	}
	return false
}

func (a *valleyApp) hudView() core.Node {
	return core.View{
		TestID:        "hud-overlay",
		PointerEvents: core.PointerEventsBoxNone,
		Style:         ui.Fill(),
		Children: []core.Node{
			a.brandCard(),
			a.statsBar(),
			a.controlPanel(),
			a.hintCard(),
			a.statusCard(),
		},
	}
}

func (a *valleyApp) brandCard() core.Node {
	st := ui.PaperCard()
	st.Position = core.Absolute
	st.Top = core.Pt(16)
	st.Left = core.Pt(16)
	st.Padding = core.Symmetric(10, 16)
	st.Gap = 0
	return ui.HoverCard("brand", a.onHover, st,
		core.Text{Content: "Valleyhaven", Style: core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 25, FontWeight: core.FontWeightBold}},
		core.Text{ContentFunc: func() string { return a.t("subtitle") }, Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 12, FontWeight: core.FontWeightMedium}},
	)
}

func (a *valleyApp) statsBar() core.Node {
	item := func(color core.Color, labelKey, valueID string, value func() string) core.Node {
		return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(9), Height: core.Pt(9), CornerRadius: 5, Background: color}},
			core.Text{ContentFunc: func() string { return a.t(labelKey) }, Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 12}},
			core.Text{TestID: valueID, ContentFunc: value, Style: core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 13, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums}},
		}}
	}
	bar := ui.PaperCard()
	bar.Direction = core.Row
	bar.AlignItems = core.AlignCenter
	bar.Gap = 18
	bar.Padding = core.Symmetric(8, 18)
	bar.CornerRadius = 14
	return core.View{
		Style:         core.Style{Position: core.Absolute, Top: core.Pt(16), Left: core.Pt(0), Right: core.Pt(0), AlignItems: core.AlignCenter},
		PointerEvents: core.PointerEventsBoxNone,
		Children: []core.Node{
			ui.HoverCard("stats", a.onHover, bar,
				item(core.RGB(ui.Green), "stat.trees", "stat-trees", func() string {
					_ = a.mapTick.Get()
					return strconv.Itoa(a.mapData.Stats.Trees)
				}),
				item(core.RGB(ui.Blue), "stat.water", "stat-water", func() string {
					_ = a.mapTick.Get()
					return fmt.Sprintf("%.0f%%", a.mapData.Stats.WaterFraction*100)
				}),
				item(core.RGB(0xb5a98f), "stat.peak", "stat-peak", func() string {
					_ = a.mapTick.Get()
					return fmt.Sprintf("%.0f m", a.mapData.Stats.MaxHeight)
				}),
				item(core.RGB(ui.Gold), "stat.fields", "stat-fields", func() string {
					_ = a.mapTick.Get()
					return strconv.Itoa(a.mapData.Stats.Fields)
				}),
			),
		},
	}
}

func (a *valleyApp) controlPanel() core.Node {
	st := ui.PaperCard()
	st.Position = core.Absolute
	st.Top = core.Pt(16)
	st.Right = core.Pt(16)
	st.Width = core.Pt(316)
	st.Padding = core.All(16)
	st.Gap = 12

	label := func(key string) core.Node {
		return core.Text{ContentFunc: func() string { return a.t(key) }, Style: core.Style{Color: core.RGB(ui.Brown), FontSize: 12, FontWeight: core.FontWeightSemibold}}
	}

	header := core.View{
		Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.Text{ContentFunc: func() string { return a.t("panel.title") }, Style: core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 18, FontWeight: core.FontWeightBold}},
			ui.SmallButton("open-settings", func() string { return a.t("settings") }, a.openSettings, false),
		},
	}

	seedBox := core.View{
		TestID: "seed-field",
		StyleFunc: func() core.Style {
			border := core.RGB(ui.PanelBorder)
			if a.seedFocused.Get() {
				border = core.RGB(0xb98538)
			}
			return core.Style{Background: core.RGB(ui.PaperLight), BorderWidth: 2, BorderColor: border, CornerRadius: 9, Padding: core.Symmetric(6, 10)}
		},
		OnPressDown: func(ev core.PressEvent) {
			a.seedFocused.Set(true)
			a.seedReplace = true
			a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		},
		Children: []core.Node{
			core.Text{
				TestID: "seed-text",
				ContentFunc: func() string {
					v := a.seedInput.Get()
					if a.seedFocused.Get() {
						v += "|"
					}
					return v
				},
				Style: core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 15, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums},
			},
		},
	}
	seedRow := core.View{
		Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.View{Style: core.Style{FlexGrow: 1, Gap: 4}, Children: []core.Node{label("label.seed"), seedBox}},
			core.View{Style: core.Style{Direction: core.Row, Gap: 6, AlignItems: core.AlignEnd, Padding: core.Edges{Bottom: 1}}, Children: []core.Node{
				ui.SmallButton("random-seed", func() string { return a.t("button.random") }, a.randomizeSeed, false),
				ui.SmallButton("regenerate", func() string { return a.t("button.generate") }, func() { a.applySeedInput() }, true),
			}},
		},
	}

	slider := func(id, labelKey string, minV, maxV float32, get func() float32, set func(*mapgen.Params, float32), format func(float32) string) core.Node {
		return ui.Slider(ui.SliderConfig{
			ID:    id,
			Label: func() string { return a.t(labelKey) },
			Min:   minV,
			Max:   maxV,
			Value: func() float32 {
				_ = a.paramsTick.Get()
				return get()
			},
			Format: format,
			OnChange: func(v float32) {
				a.setParam(func(p *mapgen.Params) { set(p, v) })
			},
			OnCommit: a.regenerate,
		})
	}

	sliders := core.View{Style: core.Style{Gap: 6}, Children: []core.Node{
		slider("valley-size", "label.valleySize", 0.6, 1.3,
			func() float32 { return a.params.ValleySize },
			func(p *mapgen.Params, v float32) { p.ValleySize = v },
			func(v float32) string { return fmt.Sprintf("%.2f", v) }),
		slider("mountain-height", "label.mountainHeight", 14, 44,
			func() float32 { return a.params.MountainHeight },
			func(p *mapgen.Params, v float32) { p.MountainHeight = v },
			func(v float32) string { return fmt.Sprintf("%.0f m", v) }),
		slider("water-level", "label.waterLevel", 0, 1,
			func() float32 { return a.params.WaterLevel },
			func(p *mapgen.Params, v float32) { p.WaterLevel = v },
			func(v float32) string { return fmt.Sprintf("%.0f%%", v*100) }),
		slider("forest-density", "label.forestDensity", 0.2, 1.6,
			func() float32 { return a.params.ForestDensity },
			func(p *mapgen.Params, v float32) { p.ForestDensity = v },
			func(v float32) string { return fmt.Sprintf("%.2fx", v) }),
	}}

	season := core.View{Style: core.Style{Gap: 5}, Children: []core.Node{
		label("label.season"),
		core.View{Style: core.Style{Direction: core.Row, Gap: 6}, Children: []core.Node{
			a.seasonButton("season-summer", mapgen.SeasonSummer, "season.summer"),
			a.seasonButton("season-early", mapgen.SeasonEarly, "season.early"),
			a.seasonButton("season-late", mapgen.SeasonLate, "season.late"),
		}},
	}}

	actionsRow := core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
		ui.SmallButton("reset-camera", func() string { return a.t("button.resetCamera") }, func() { a.resetCamera() }, false),
		ui.SmallButton("toggle-hud", func() string { return a.t("button.hideHUD") }, func() { a.hudVisible.Set(false) }, false),
	}}

	footer := core.View{Style: core.Style{Gap: 3}, Children: []core.Node{
		core.Text{TestID: "stats-detail", ContentFunc: func() string {
			_ = a.mapTick.Get()
			s := a.mapData.Stats
			return fmt.Sprintf("%s %.2fs  ·  %s %d  ·  %s %d", a.t("stat.genTime"), a.mapDuration.Seconds(), a.t("stat.rocks"), s.Rocks, a.t("stat.bushes"), s.Bushes)
		}, Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 11, FontVariant: core.FontTabularNums}},
	}}

	return ui.HoverCard("panel", a.onHover, st, header, seedRow, sliders, season, actionsRow, footer)
}

func (a *valleyApp) seasonButton(id string, season int, key string) core.Node {
	return ui.ToggleButton(ui.ToggleButtonConfig{
		ID:       id,
		Label:    func() string { return a.t(key) },
		Selected: func() bool { _ = a.paramsTick.Get(); return a.params.Season == season },
		OnPress: func() {
			if a.params.Season == season {
				return
			}
			a.params.Season = season
			a.regenerate()
			if a.paramsTick != nil {
				a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
			}
		},
	})
}

func (a *valleyApp) hintCard() core.Node {
	st := ui.PaperCard()
	st.Position = core.Absolute
	st.Left = core.Pt(16)
	st.Bottom = core.Pt(16)
	st.Padding = core.Symmetric(8, 14)
	st.Gap = 2
	st.CornerRadius = 12
	return ui.HoverCard("hint", a.onHover, st,
		core.Text{TestID: "hint-text", ContentFunc: func() string { return a.t("hint.controls") }, Style: core.Style{Color: core.RGB(ui.Brown), FontSize: 11.5}},
	)
}

func (a *valleyApp) statusCard() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		msg := a.gpuStatus.Get()
		if msg == "" {
			return core.View{}
		}
		st := core.Style{Position: core.Absolute, Bottom: core.Pt(16), Right: core.Pt(16), Background: core.RGBA(0x4b2a22, 0.9), CornerRadius: 10, Padding: core.Symmetric(8, 12)}
		return core.View{Style: st, Children: []core.Node{core.Text{TestID: "gpu-status", Content: msg, Style: core.Style{Color: core.RGB(0xffe8d6), FontSize: 12}}}}
	})
}
