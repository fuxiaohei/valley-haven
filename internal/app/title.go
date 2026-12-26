package app

import (
	_ "embed"
	"log"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/ui"
)

// title-logo.svg is the transparent crest logo derived from the app icon's
// landscape motif (assets/Icon.png / assets/Icon.svg): the geometry is kept,
// the paper tile is removed, and a cream + pale-sage sticker outline and soft
// shadow are added. It is embedded as vector source so the title stays crisp.
//
//go:embed title-logo.svg
var titleLogoSVG []byte

var titleLogo = core.MustParseSVG(titleLogoSVG)

// titleView is the main menu shown at startup unless --sandbox/--game/--save
// skips it. The generated valley keeps rendering as a live backdrop behind a
// centered illustrated crest + wordmark and a translucent dark-teal menu
// panel, matching docs/refs/jm-4-open.png.
func (a *valleyApp) titleView() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.titleOpen == nil || !a.titleOpen.Get() {
			return core.View{}
		}
		if a.previewOpen != nil && a.previewOpen.Get() {
			return core.View{}
		}
		if a.NewGame.Open != nil && a.NewGame.Open.Get() {
			return a.NewGame.View(cx, float32(cx.Env().Window().Width), float32(cx.Env().Window().Height))
		}
		// The menu card is a HoverCard: clear its hover flag when the title
		// unmounts, or map drag/wheel/pinch stay blocked forever after starting
		// a session from the menu.
		cx.Cleanup(func() { delete(a.uiHover, "title-card") })
		if a.saveTick != nil {
			_ = a.saveTick.Get()
		}
		loc := ""
		if a.locale != nil {
			loc = a.locale.Get()
		}
		notice := ""
		if a.titleNotice != nil {
			notice = a.titleNotice.Get()
		}
		winW := float32(cx.Env().Window().Width)
		winH := float32(cx.Env().Window().Height)

		// The startup composition is authored at 1280x720 and scales to the
		// 1920x1080 reference at 1.5x.
		scale := min(float32(1.5), winW/1280, winH/720)
		if scale < 0.5 {
			scale = 0.5
		}
		pt := func(v float32) core.Points { return core.Points(v * scale) }
		sz := pt
		zh := valleyLocale(loc) == "zh-Hans"

		localized := func(key string) string {
			if a.locale != nil {
				_ = a.locale.Get()
			}
			return a.t(key)
		}

		_, _, hasSave := a.continueSlot()

		// Centered crest, wordmark, ornamental subtitle and tagline.
		wordmarkW := float32(600)
		wordmarkH := wordmarkW * float32(titleWordmarkH) / float32(titleWordmarkW)
		wordmark := core.SVGView{
			TestID: "title-wordmark",
			Label:  "Valleyhaven",
			SVG:    titleWordmark,
			Style: core.Style{
				Width:  core.Pt(pt(wordmarkW)),
				Height: core.Pt(pt(wordmarkH)),
				Margin: core.Edges{Top: pt(-4.2)},
			},
		}

		subSize, subSpace := float32(19.5), float32(10.0)
		if !zh {
			subSize, subSpace = 16.5, 3.2
		}
		subtitleRow := core.View{
			TestID: "title-subtitle-row",
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            pt(10),
				Margin:         core.Edges{Top: pt(-8.3)},
			},
			Children: []core.Node{
				ui.TitleFlourish(pt(205), false),
				core.Text{
					TestID:      "title-subtitle-lines",
					ContentFunc: func() string { return localized("title.subtitle") },
					Style: core.Style{
						Color:            core.RGB(0xf2cb72),
						FontSize:         sz(subSize),
						FontWeight:       core.FontWeightBold,
						LetterSpacing:    sz(subSpace),
						TextShadowColor:  core.RGBA(0x0a1d16, 0.65),
						TextShadowOffset: core.Point{Y: pt(2)},
						TextShadowRadius: pt(4),
					},
				},
				ui.TitleFlourish(pt(205), true),
			},
		}

		tagW, tagSize, tagLine := float32(226), float32(15.8), float32(23.5)
		if !zh {
			tagW, tagSize, tagLine = 330, 13.2, 21
		}
		tagline := core.Text{
			TestID: "title-tagline",
			ContentFunc: func() string {
				return localized("title.tagline")
			},
			Style: core.Style{
				Width:            core.Pt(pt(tagW)),
				Color:            core.RGB(0xefe9d8),
				FontSize:         sz(tagSize),
				LineHeight:       pt(tagLine),
				TextAlign:        core.TextAlignCenter,
				Margin:           core.Edges{Top: pt(16.7)},
				TextShadowColor:  core.RGBA(0x06140f, 0.62),
				TextShadowOffset: core.Point{Y: pt(1.5)},
				TextShadowRadius: pt(3),
			},
		}

		// Transparent crest logo optimized from the app icon's landscape motif:
		// no square paper background, matching the reference sticker-style
		// emblem and keeping the top composition compact.
		logo := core.SVGView{
			TestID: "title-logo-image",
			Label:  "Valleyhaven",
			SVG:    titleLogo,
			Style:  core.Style{Width: core.Pt(pt(138)), Height: core.Pt(pt(124))},
		}

		brandChildren := []core.Node{
			logo,
			wordmark,
			subtitleRow,
			tagline,
		}
		if notice != "" {
			brandChildren = append(brandChildren, core.View{
				TestID: "title-notice",
				Style: core.Style{
					Margin:       core.Edges{Top: pt(11)},
					Background:   core.RGBA(0x173b35, 0.88),
					BorderWidth:  pt(1),
					BorderColor:  core.RGBA(0xd6ad5d, 0.85),
					CornerRadius: pt(8),
					Padding:      core.Symmetric(pt(5), pt(11)),
				},
				Children: []core.Node{core.Text{
					Content: notice,
					Style:   core.Style{Color: core.RGB(0xf5e9c6), FontSize: sz(11.5), FontWeight: core.FontWeightMedium},
				}},
			})
		}
		brandBlock := core.View{
			TestID: "title-brand",
			Style: core.Style{
				Position:   core.Absolute,
				Left:       core.Pt(0),
				Top:        core.Pt(pt(67.5)),
				Width:      core.Pt(core.Points(winW)),
				Direction:  core.Column,
				AlignItems: core.AlignCenter,
				Gap:        0,
			},
			Children: brandChildren,
		}

		separator := func(top, bottom float32) core.Node {
			return core.View{Style: core.Style{
				Height:     core.Pt(core.Points(max(float32(1), float32(pt(1))))),
				Background: core.RGBA(0xe8dcc0, 0.16),
				Margin:     core.Edges{Top: pt(top), Bottom: pt(bottom)},
			}}
		}

		panelChildren := []core.Node{
			a.titleButton(titleButtonConfig{
				id:       "title-continue",
				icon:     ui.Compass,
				key:      "title.continue",
				subKey:   "title.continueSub",
				primary:  hasSave,
				scale:    scale,
				height:   48,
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
			separator(5, 6),
			a.titleButton(titleButtonConfig{
				id:      "title-new-game",
				icon:    ui.Cottage,
				key:     "title.newGame",
				subKey:  "title.newGameSub",
				primary: !hasSave,
				scale:   scale,
				height:  54,
				onPress: func() { a.NewGame.OpenSetup() },
			}),
			a.titleButton(titleButtonConfig{
				id:        "title-sandbox",
				icon:      ui.Atlas,
				key:       "title.sandbox",
				subKey:    "title.sandboxSub",
				scale:     scale,
				height:    48,
				marginTop: 10.3,
				onPress: func() {
					a.startNewSession(modeSandbox, a.sessionSeed(false), "", false)
					a.setTitle(false, "")
				},
			}),
			separator(8, 6.5),
			a.titleButton(titleButtonConfig{
				id:      "title-settings",
				icon:    ui.Gear,
				key:     "title.settings",
				subKey:  "title.settingsSub",
				scale:   scale,
				height:  48,
				onPress: func() { a.Settings.OpenSettings() },
			}),
		}

		panelLeft := winW * 0.0755
		if panelLeft < float32(pt(14)) {
			panelLeft = float32(pt(14))
		}
		panelBottom := winH * 0.106
		if panelBottom < float32(pt(14)) {
			panelBottom = float32(pt(14))
		}
		panelStyle := core.Style{
			Position:        core.Absolute,
			Left:            core.Pt(core.Points(panelLeft)),
			Bottom:          core.Pt(core.Points(panelBottom)),
			Width:           core.Pt(pt(335)),
			Direction:       core.Column,
			AlignItems:      core.AlignStretch,
			Padding:         core.Edges{Top: pt(16), Right: pt(20.5), Bottom: pt(22.2), Left: pt(20.5)},
			Background:      core.RGBA(0x305d57, 0.88),
			BorderWidth:     pt(1.4),
			BorderColor:     core.RGB(0xc9a15a),
			CornerRadius:    pt(12),
			ShadowColor:     core.RGBA(0x04110c, 0.55),
			ShadowOffset:    core.Point{Y: pt(7)},
			ShadowRadius:    pt(22),
			BackdropFilters: []core.Filter{core.Blur(pt(8))},
		}
		panel := ui.HoverCard("title-card", a.Hud.OnHover, panelStyle, panelChildren...)

		// Quit and the experimental asset preview sit outside the menu panel at
		// the viewport's bottom-right corner, with preview directly above Quit.
		quitRight := winW * 0.0167
		quitBottom := winH * 0.0288
		cornerLink := func(id, key string, bottom float32, onPress func()) core.Node {
			return base.Button{
				TestID: id,
				LabelFunc: func() string {
					return localized(key)
				},
				OnPress: func(core.PressEvent) { onPress() },
				Style: core.Style{
					Position:     core.Absolute,
					Right:        core.Pt(core.Points(quitRight)),
					Bottom:       core.Pt(core.Points(bottom)),
					Padding:      core.Symmetric(pt(5), pt(10)),
					CornerRadius: pt(8),
					Background:   core.Transparent,
					Hover:        &core.Style{Background: core.RGBA(0x1b3d37, 0.55)},
					Active:       &core.Style{Opacity: core.Alpha(0.7)},
				},
				Children: []core.Node{core.Text{
					ContentFunc: func() string { return localized(key) },
					Style: core.Style{
						Color:            core.RGB(0xf7f0d8),
						FontSize:         sz(16),
						FontWeight:       core.FontWeightMedium,
						TextShadowColor:  core.RGBA(0x06130f, 0.65),
						TextShadowOffset: core.Point{Y: sz(1.5)},
						TextShadowRadius: sz(3),
					},
				}},
			}
		}
		quit := cornerLink("title-quit", "title.quit", quitBottom, func() {
			desktop.RequestQuit(a.cx)
		})
		preview := cornerLink("title-preview", "title.preview", quitBottom+38*scale, func() {
			a.openAssetsPreview()
		})

		wrap := ui.Fill()
		wrap.Background = core.RGBA(0x06140f, 0.46)
		wrap.Gradients = []core.Gradient{core.LinearGradient(96,
			core.RGBA(0x071a14, 0.60),
			core.RGBA(0x071a14, 0.18),
			core.RGBA(0x071a14, 0.03),
		)}
		return core.View{
			TestID:   "title-screen",
			Style:    wrap,
			Children: []core.Node{brandBlock, panel, preview, quit},
		}
	})
}

type titleButtonConfig struct {
	id        string
	icon      ui.Badge
	key       string
	subKey    string
	primary   bool
	scale     float32
	height    float32
	marginTop float32
	disabled  func() bool
	onPress   func()
}

// titleButton renders one row of the dark-teal title menu: a rounded green
// icon tile and a title/subtitle stack. The primary row is a warm gold pill
// with dark-green type; disabled rows fade out while keeping the same layout.
func (a *valleyApp) titleButton(cfg titleButtonConfig) core.Node {
	s := cfg.scale
	if s <= 0 {
		s = 1
	}
	pt := func(v float32) core.Points { return core.Points(v * s) }
	rowH := cfg.height
	if rowH <= 0 {
		rowH = 48
	}
	disabledNow := cfg.disabled != nil && cfg.disabled()
	st := core.Style{
		Direction:    core.Row,
		AlignItems:   core.AlignCenter,
		Width:        core.Pct(100),
		Height:       core.Pt(pt(rowH)),
		Padding:      core.Symmetric(0, pt(13)),
		Gap:          pt(12.5),
		CornerRadius: pt(10),
		Background:   core.Transparent,
		Hover:        &core.Style{Background: core.RGBA(0xf5e5bc, 0.09)},
		Active:       &core.Style{Opacity: core.Alpha(0.8)},
		Disabled:     &core.Style{Background: core.Transparent, Opacity: core.Alpha(0.94)},
		Margin:       core.Edges{Top: pt(cfg.marginTop)},
	}
	tile := core.Style{
		Width:          core.Pt(pt(30)),
		Height:         core.Pt(pt(30)),
		CornerRadius:   pt(8),
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Background:     core.RGB(0x47735f),
		Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0x4f7d68, 1), core.RGBA(0x3b6553, 1))},
		BorderWidth:    pt(1),
		BorderColor:    core.RGBA(0xffffff, 0.12),
	}
	fg := uint32(0xfff8e6)
	subFg := uint32(0xcbdbd0)
	if cfg.primary {
		st.Background = core.RGB(0xfad99b)
		st.BorderWidth = pt(1.2)
		st.BorderColor = core.RGB(0xd3a24b)
		st.Hover = &core.Style{Background: core.RGB(0xffe5a8), BorderColor: core.RGB(0xe4b65f)}
		st.Active = &core.Style{Opacity: core.Alpha(0.84)}
		st.Disabled = &core.Style{Background: core.RGB(0xd6c09a), Opacity: core.Alpha(0.55)}
		st.ShadowColor = core.RGBA(0x0b1f18, 0.45)
		st.ShadowOffset = core.Point{Y: pt(3)}
		st.ShadowRadius = pt(6)
		tile.Background = core.RGBA(0xffffff, 0.34)
		tile.Gradients = nil
		tile.BorderColor = core.RGBA(0xffffff, 0.42)
		fg = 0x1f4b3d
		subFg = 0x335b4b
	}
	if disabledNow && !cfg.primary {
		tile.Background = core.RGB(0x6c9680)
		tile.Gradients = []core.Gradient{core.LinearGradient(180, core.RGBA(0x79a48e, 1), core.RGBA(0x688f7b, 1))}
		tile.BorderColor = core.RGBA(0xffffff, 0.10)
		fg = 0xe2eae1
		subFg = 0xb2c4b8
	}
	icon := core.View{
		PointerEvents: core.PointerEventsNone,
		Style:         tile,
		Children:      []core.Node{cfg.icon.Icon(pt(25))},
	}
	texts := []core.Node{core.Text{
		TestID: cfg.id + "-label",
		ContentFunc: func() string {
			if a.locale != nil {
				_ = a.locale.Get()
			}
			return a.t(cfg.key)
		},
		MaxLines:             1,
		AdjustsFontSizeToFit: true,
		MinimumFontScale:     0.78,
		Style:                core.Style{Color: core.RGB(fg), FontSize: pt(15.5), FontWeight: core.FontWeightMedium},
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
			MaxLines:             1,
			AdjustsFontSizeToFit: true,
			MinimumFontScale:     0.74,
			Style:                core.Style{Color: core.RGB(subFg), FontSize: pt(10.5)},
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
			core.View{
				PointerEvents: core.PointerEventsNone,
				Style:         core.Style{FlexGrow: 1, Gap: pt(1)},
				Children:      texts,
			},
		},
	}
}

func (a *valleyApp) onTitleScreen() bool {
	return a.titleOpen != nil && a.titleOpen.GetUntracked()
}

// brandWordmark lays out the small hand-drawn Valleyhaven wordmark. The SVG
// scales to the available card width while keeping its aspect ratio, and stays
// labelled for assistive technology.
func (a *valleyApp) brandWordmark(cardW float32) core.Node {
	const gap, pad, iconSize = float32(12), float32(22), float32(58)
	avail := cardW - pad*2 - iconSize - gap
	if avail < 120 {
		avail = 120
	}
	w := float32(wordmarkW)
	h := float32(wordmarkH)
	if avail < w {
		h = avail * h / w
		w = avail
	}
	return core.SVGView{
		TestID: "title-small-wordmark",
		Label:  "Valleyhaven",
		SVG:    valleyWordmark,
		Style:  core.Style{Width: core.Pt(core.Points(w)), Height: core.Pt(core.Points(h))},
	}
}
