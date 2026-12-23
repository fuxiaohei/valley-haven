package app

import (
	"log"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/ui"
)

// titleView is the main menu shown at startup unless --sandbox/--game/--save
// skips it. The generated valley keeps rendering as a live backdrop.
func (a *valleyApp) titleView() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.titleOpen == nil || !a.titleOpen.Get() {
			return core.View{}
		}
		if a.saveTick != nil {
			_ = a.saveTick.Get()
		}
		loc := ""
		if a.locale != nil {
			loc = a.locale.Get()
		}
		_ = loc
		notice := ""
		if a.titleNotice != nil {
			notice = a.titleNotice.Get()
		}
		winW := float32(cx.Env().Window().Width)
		winH := float32(cx.Env().Window().Height)
		_ = winH

		// Order the primary action around what is actually available: start a
		// new game on a first visit, continue once a save exists.
		_, _, hasSave := a.continueSlot()
		cardW := float32(392)
		if winW < 470 {
			cardW = winW - 36
		}
		if cardW < 280 {
			cardW = 280
		}

		brandRow := core.View{
			TestID: "title-brand",
			Style:  row(12),
			Children: []core.Node{
				ui.Valley.Icon(52),
				core.View{
					Style: core.Style{Gap: 0},
					Children: []core.Node{
						core.Text{
							TestID: "title-wordmark",
							ContentFunc: func() string {
								if a.locale != nil {
									_ = a.locale.Get()
								}
								return "Valleyhaven"
							},
							Style: core.Style{Color: core.RGB(ui.Pine), FontSize: 36, FontWeight: core.FontWeightBold},
						},
						core.Text{
							ContentFunc: func() string {
								if a.locale != nil {
									_ = a.locale.Get()
								}
								return a.t("title.subtitle")
							},
							Style: core.Style{Color: core.RGB(ui.Brass), FontSize: 12, FontWeight: core.FontWeightSemibold, LetterSpacing: 1.2},
						},
					},
				},
			},
		}

		tagline := core.Text{
			ContentFunc: func() string {
				if a.locale != nil {
					_ = a.locale.Get()
				}
				return a.t("title.tagline")
			},
			Style: core.Style{Color: core.RGB(ui.Brown), FontSize: 13},
		}

		children := []core.Node{
			brandRow,
			tagline,
			core.View{Style: core.Style{Height: core.Pt(2), Background: core.RGBA(ui.Brass, 0.35)}},
		}
		if notice != "" {
			children = append(children, core.View{
				TestID: "title-notice",
				Style: core.Style{
					Background:   core.RGBA(ui.Gold, 0.22),
					BorderWidth:  1,
					BorderColor:  core.RGBA(ui.Brass, 0.85),
					CornerRadius: 9,
					Padding:      core.Symmetric(8, 11),
				},
				Children: []core.Node{core.Text{
					Content: notice,
					Style:   core.Style{Color: core.RGB(ui.BrownDeep), FontSize: 12, FontWeight: core.FontWeightSemibold},
				}},
			})
		}

		children = append(children,
			a.titleButton(titleButtonConfig{
				id:       "title-continue",
				icon:     ui.Compass,
				key:      "title.continue",
				subKey:   "title.continueSub",
				primary:  hasSave,
				disabled: func() bool { _, _, ok := a.continueSlot(); return !ok },
				onPress: func() {
					slot, _, ok := a.continueSlot()
					if !ok {
						return
					}
					if err := a.loadSave(slot); err != nil {
						log.Printf("continue failed: slot=%q %v", slot, err)
						a.setTitle(true, a.t("title.saveBroken", l10nSlot(slot)))
					}
				},
			}),
			a.titleButton(titleButtonConfig{
				id:      "title-new-game",
				icon:    ui.Cottage,
				key:     "title.newGame",
				subKey:  "title.newGameSub",
				primary: !hasSave,
				onPress: func() {
					a.startNewSession(modeGame, freshSeed(), defaultSaveSlot, true)
					a.setTitle(false, "")
				},
			}),
			a.titleButton(titleButtonConfig{
				id:     "title-sandbox",
				icon:   ui.Atlas,
				key:    "title.sandbox",
				subKey: "title.sandboxSub",
				onPress: func() {
					a.startNewSession(modeSandbox, a.sessionSeed(false), "", false)
					a.setTitle(false, "")
				},
			}),
			a.titleButton(titleButtonConfig{
				id:      "title-settings",
				icon:    ui.Gear,
				key:     "title.settings",
				subKey:  "title.settingsSub",
				compact: true,
				onPress: func() { a.openSettings() },
			}),
		)
		// Quit is a desktop convenience and a no-op on platforms without a
		// native quit command.
		children = append(children, core.View{
			Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd},
			Children: []core.Node{
				base.Button{
					TestID:    "title-quit",
					LabelFunc: func() string { return a.t("title.quit") },
					OnPress:   func(core.PressEvent) { desktop.RequestQuit(a.cx) },
					Style: core.Style{
						Background:   core.Transparent,
						Padding:      core.Symmetric(5, 9),
						CornerRadius: 8,
						Hover:        &core.Style{Background: core.RGBA(ui.Track, 0.7)},
						Active:       &core.Style{Opacity: core.Alpha(0.7)},
					},
					Children: []core.Node{core.Text{
						ContentFunc: func() string {
							if a.locale != nil {
								_ = a.locale.Get()
							}
							return a.t("title.quit")
						},
						Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 12, FontWeight: core.FontWeightSemibold},
					}},
				},
			},
		})
		cardStyle := ui.PaperCard()
		cardStyle.Width = core.Pt(core.Points(cardW))
		cardStyle.Padding = core.All(22)
		cardStyle.Gap = 10
		cardStyle.CornerRadius = 18
		cardStyle.ShadowColor = core.RGBA(0x08140f, 0.36)
		cardStyle.ShadowRadius = 18
		cardStyle.ShadowOffset = core.Point{Y: 6}
		card := ui.HoverCard("title-card", a.onHover, cardStyle, children...)

		wrap := ui.Fill()
		wrap.Direction = core.Row
		wrap.AlignItems = core.AlignCenter
		wrap.JustifyContent = core.JustifyCenter
		wrap.Background = core.RGBA(0x10231d, 0.16)
		wrap.Gradients = []core.Gradient{
			core.LinearGradient(96,
				core.RGBA(0x0b1f19, 0.90),
				core.RGBA(0x0b1f19, 0.52),
				core.RGBA(0x0b1f19, 0.04),
			),
		}
		if winW >= 900 {
			wrap.JustifyContent = core.JustifyStart
			wrap.Padding = core.Edges{Left: core.Points(max(72, winW*0.075)), Right: 24}
		} else {
			wrap.Padding = core.Symmetric(18, 12)
		}
		return core.View{
			TestID:   "title-screen",
			Style:    wrap,
			Children: []core.Node{card},
		}
	})
}

type titleButtonConfig struct {
	id       string
	icon     ui.Badge
	key      string
	subKey   string
	primary  bool
	compact  bool
	disabled func() bool
	onPress  func()
}

func (a *valleyApp) titleButton(cfg titleButtonConfig) core.Node {
	height := core.Points(64)
	if cfg.compact {
		height = 44
	}
	st := core.Style{
		Direction:      core.Row,
		AlignItems:     core.AlignCenter,
		Gap:            12,
		Width:          core.Pct(100),
		MinHeight:      core.Pt(height),
		Padding:        core.Symmetric(8, 14),
		CornerRadius:   12,
		Background:     core.RGB(ui.PaperLight),
		BorderWidth:    1.5,
		BorderColor:    core.RGB(ui.PanelBorder),
		Hover:          &core.Style{Background: core.RGB(ui.Track)},
		Active:         &core.Style{Opacity: core.Alpha(0.82)},
		Disabled:       &core.Style{Background: core.RGBA(ui.Track, 0.7), Opacity: core.Alpha(0.68)},
		ShadowColor:    core.RGBA(0x3a2a1b, 0.16),
		ShadowRadius:   3,
		ShadowOffset:   core.Point{Y: 2},
		JustifyContent: core.JustifyStart,
	}
	fg := uint32(ui.BrownDeep)
	iconBg := core.RGB(ui.PineLight)
	if cfg.primary {
		st.Background = core.RGB(ui.Gold)
		st.BorderColor = core.RGBA(ui.Brass, 0.9)
		st.Hover = &core.Style{Background: core.RGB(0xffd987)}
		st.Disabled = &core.Style{Background: core.RGB(ui.Track), Opacity: core.Alpha(0.68)}
		fg = ui.DarkText
		iconBg = core.RGBA(0xffffff, 0.34)
	}
	icon := core.View{
		PointerEvents: core.PointerEventsNone,
		Style:         core.Style{Width: core.Pt(34), Height: core.Pt(34), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Background: iconBg, CornerRadius: 9},
		Children:      []core.Node{cfg.icon.Icon(26)},
	}
	texts := []core.Node{core.Text{
		TestID: cfg.id + "-label",
		ContentFunc: func() string {
			if a.locale != nil {
				_ = a.locale.Get()
			}
			return a.t(cfg.key)
		},
		Style: core.Style{Color: core.RGB(fg), FontSize: 15, FontWeight: core.FontWeightBold},
	}}
	if cfg.subKey != "" {
		sub := core.Text{
			TestID: cfg.id + "-sub",
			ContentFunc: func() string {
				if cfg.id == "title-continue" {
					return a.continueSummary()
				}
				if a.locale != nil {
					_ = a.locale.Get()
				}
				return a.t(cfg.subKey)
			},
			Style: core.Style{Color: core.RGB(ui.Brown), FontSize: 11},
		}
		if cfg.id == "title-continue" && a.saveTick != nil {
			// continueSummary depends on the saved slots; subscribe explicitly
			// so the subtitle refreshes after save/delete.
			original := sub.ContentFunc
			sub.ContentFunc = func() string {
				_ = a.saveTick.Get()
				return original()
			}
		}
		texts = append(texts, sub)
	}
	return base.Button{
		TestID: cfg.id,
		LabelFunc: func() string {
			if a.locale != nil {
				_ = a.locale.Get()
			}
			return a.t(cfg.key)
		},
		Disabled: cfg.disabled,
		OnPress:  func(core.PressEvent) { cfg.onPress() },
		Style:    st,
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{
			icon,
			core.View{PointerEvents: core.PointerEventsNone, Style: core.Style{FlexGrow: 1, Gap: 2}, Children: texts},
		},
	}
}

func (a *valleyApp) onTitleScreen() bool {
	return a.titleOpen != nil && a.titleOpen.GetUntracked()
}
