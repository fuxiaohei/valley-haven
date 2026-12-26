package app

import (
	"fmt"
	"log"
	"runtime"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/ui"
)

type settingsTab uint8

const (
	settingsTabAudio settingsTab = iota
	settingsTabVideo
	settingsTabControls
	settingsTabLanguage
	settingsTabAccessibility
	settingsTabOther
)

const settingsTabCount = int(settingsTabOther) + 1

type settingsTabDef struct {
	tab   settingsTab
	key   string
	glyph ui.Glyph
}

var settingsTabs = [settingsTabCount]settingsTabDef{
	{settingsTabAudio, "settings.tab.audio", ui.GlyphSpeaker},
	{settingsTabVideo, "settings.tab.video", ui.GlyphMonitor},
	{settingsTabControls, "settings.tab.controls", ui.GlyphMouse},
	{settingsTabLanguage, "settings.tab.language", ui.GlyphChat},
	{settingsTabAccessibility, "settings.tab.accessibility", ui.GlyphHeart},
	{settingsTabOther, "settings.tab.other", ui.GlyphFolder},
}

func (t settingsTab) titleKey() string {
	if t < 0 || int(t) >= len(settingsTabs) {
		return settingsTabs[0].key
	}
	return settingsTabs[t].key
}

func (t settingsTab) glyph() ui.Glyph {
	if t < 0 || int(t) >= len(settingsTabs) {
		return settingsTabs[0].glyph
	}
	return settingsTabs[t].glyph
}

func (g *valleyApp) openSettings() { g.openSettingsTab(g.settingsTab) }

func (g *valleyApp) openSettingsTab(tab settingsTab) {
	if g.settingsOpen == nil || g.settingsOpen.GetUntracked() {
		return
	}
	g.clearUIHover()
	g.closeBuildMenu()
	if g.settingsMenu == nil {
		return
	}
	if valleyLocale(g.currentLocale()) != g.settingsBuiltLocale {
		g.buildSettingsMenu(g.cx)
	}
	g.settingsTab = tab
	g.settingsStatus = ""
	g.actions.Reset()
	g.settingsMenu.SyncGamepad(g.actions.Gamepads())
	g.settingsOpen.Set(true)
	g.bumpSettings()
	log.Printf("settings opened: tab=%s", settingsTabs[tab].key)
}

func (g *valleyApp) setSettingsTab(tab settingsTab) {
	if tab < 0 || int(tab) >= settingsTabCount {
		tab = settingsTabAudio
	}
	if g.settingsMenu != nil {
		g.settingsMenu.CancelCapture()
	}
	g.settingsTab = tab
	g.settingsStatus = ""
	g.bumpSettings()
}

func (g *valleyApp) closeSettings() {
	if g.settingsOpen == nil || !g.settingsOpen.GetUntracked() {
		return
	}
	if g.settingsMenu != nil {
		g.settingsMenu.CancelCapture()
	}
	g.clearUIHover()
	g.settingsOpen.Set(false)
	g.settingsStatus = ""
	g.actions.Reset()
	log.Printf("settings closed")
}

// changeSettings mutates the working copy, persists/applies it immediately and
// rebuilds the settings screen. Use commitSettings for slider drags so the
// screen is not rebuilt while the pointer is down.
func (g *valleyApp) changeSettings(fn func(*save.Settings)) {
	g.saveSettings(fn)
	g.bumpSettings()
}

func (g *valleyApp) commitSettings(fn func(*save.Settings)) {
	g.saveSettings(fn)
}

func (g *valleyApp) saveSettings(fn func(*save.Settings)) {
	if g.settingsMenu == nil {
		return
	}
	s := g.settingsMenu.Settings()
	fn(&s)
	s.Validate()
	g.settingsMenu.SetSettings(s)
	g.settingsStatus = ""
	if err := g.settingsMenu.Save(); err != nil {
		g.settingsStatus = g.t("settings.status.failed", l10n.Param("error", err.Error()))
		log.Printf("settings save failed: %v", err)
	}
}

func (g *valleyApp) applySettings() {
	if g.settingsMenu == nil {
		return
	}
	if err := g.settingsMenu.Apply(); err != nil {
		g.settingsStatus = g.t("settings.status.failed", l10n.Param("error", err.Error()))
	} else {
		g.settingsStatus = g.t("settings.status.applied")
	}
	g.bumpSettings()
}

func (g *valleyApp) saveSettingsExplicit() {
	if g.settingsMenu == nil {
		return
	}
	if err := g.settingsMenu.Save(); err != nil {
		g.settingsStatus = g.t("settings.status.failed", l10n.Param("error", err.Error()))
	} else {
		g.settingsStatus = g.t("settings.status.saved")
	}
	g.bumpSettings()
}

func (g *valleyApp) resetAllSettings() {
	if g.settingsMenu == nil {
		return
	}
	g.settingsMenu.Reset()
	g.settingsStatus = g.t("settings.status.reset")
	g.bumpSettings()
}

func (g *valleyApp) settingsHomeHeader() core.Node {
	label := func() string { return g.t("settings.home") }
	return base.Button{
		TestID:    "settings-home",
		LabelFunc: label,
		OnPress: func(core.PressEvent) {
			g.closeSettings()
			g.flushSave()
			g.returnToTitle()
			log.Printf("settings: returned to title")
		},
		Style: core.Style{
			Height:         core.Pt(30),
			Padding:        core.Symmetric(0, 12),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGBA(0xf7f2e3, 0.46),
			BorderWidth:    1,
			BorderColor:    core.RGBA(0xffffff, 0.38),
			CornerRadius:   8,
			Hover:          &core.Style{Background: core.RGBA(0xf7f2e3, 0.76)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		},
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{core.Text{
			TestID:      "settings-home-label",
			ContentFunc: label,
			Style:       core.Style{Color: core.RGB(setInk), FontSize: 11, FontWeight: core.FontWeightMedium},
		}},
	}
}

func (g *valleyApp) settingsCloseHeader() core.Node {
	return base.Button{
		TestID:    "close-settings",
		LabelFunc: func() string { return g.t("settings.close") },
		OnPress:   func(core.PressEvent) { g.closeSettings() },
		Style: core.Style{
			Width:          core.Pt(30),
			Height:         core.Pt(30),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGBA(0xf7f2e3, 0.46),
			BorderWidth:    1,
			BorderColor:    core.RGBA(0xffffff, 0.38),
			CornerRadius:   15,
			Hover:          &core.Style{Background: core.RGBA(0xf7f2e3, 0.8)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		},
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{ui.Close.Icon(13)},
	}
}

// handleSettingsKey routes keys while the settings screen is open: capture
// keys go to the shared menu's rebinding state; bracket keys cycle tabs and
// Escape closes the panel. It reports whether the screen should re-render.
func (g *valleyApp) handleSettingsKey(k string) bool {
	if g.settingsMenu == nil {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(k))
	if g.settingsMenu.CapturingAction() != "" {
		return g.settingsMenu.OnKeyDown(core.KeyEvent{Key: key})
	}
	switch key {
	case "]", "pagedown":
		g.settingsMenu.CancelCapture()
		g.settingsTab = settingsTab((int(g.settingsTab) + 1) % settingsTabCount)
		g.settingsStatus = ""
		return true
	case "[", "pageup":
		g.settingsMenu.CancelCapture()
		g.settingsTab = settingsTab((int(g.settingsTab) + settingsTabCount - 1) % settingsTabCount)
		g.settingsStatus = ""
		return true
	case "escape", "esc":
		g.closeSettings()
		return false
	}
	return false
}

func (g *valleyApp) settingsView() core.Node {
	return core.Show{
		When: g.settingsOpen.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				_ = g.settingsTick.Get()
				_ = g.locale.Get()
				return g.settingsScreen(cx)
			})
		},
	}
}

func (g *valleyApp) settingsScreen(cx *core.Scope) core.Node {
	win := cx.Env().Window()
	cardW := min(float32(1000), max(float32(300), float32(win.Width)-64))
	cardH := min(float32(820), max(float32(240), float32(win.Height)-72))
	compact := cardW < 820 || cardH < 600
	tiny := cardW < 600 || cardH < 520
	sideW := float32(224)
	if cardW < 820 {
		sideW = 178
	}
	if cardW < 640 {
		sideW = 148
	}
	if cardH < 360 {
		cardH = 300
	}
	s := g.settingsMenu.Settings()
	header := g.settingsHeaderBlock(cardW, compact, tiny)
	sidebar := g.settingsSidebarTabs(sideW, compact, tiny)
	panel := g.settingsContentPanel(cx, s, compact)
	body := core.View{
		Style: core.Style{
			FlexGrow:   1,
			MinHeight:  core.Pt(0),
			Direction:  core.Row,
			Gap:        12,
			AlignItems: core.AlignStretch,
		},
		Children: []core.Node{sidebar, panel},
	}

	card := core.View{
		TestID: "settings-card",
		Style: core.Style{
			Width:        core.Pt(core.Points(cardW)),
			Height:       core.Pt(core.Points(cardH)),
			Direction:    core.Column,
			AlignItems:   core.AlignStretch,
			Padding:      core.Edges{Top: 16, Right: 22, Bottom: 20, Left: 18},
			Gap:          8,
			Background:   core.RGB(setPanel),
			Gradients:    []core.Gradient{core.LinearGradient(155, core.RGBA(0x3b675a, 0.97), core.RGBA(0x294c43, 0.97), core.RGBA(0x1a3932, 0.98))},
			BorderWidth:  2,
			BorderColor:  core.RGBA(0xd9b56a, 0.88),
			CornerRadius: 26,
			ShadowColor:  core.RGBA(0x051411, 0.55),
			ShadowOffset: core.Point{Y: 14},
			ShadowRadius: 32,
		},
		Children: []core.Node{header, body},
	}

	overlay := core.View{
		TestID: "settings-menu",
		Style: core.Style{
			Position:       core.Absolute,
			Top:            core.Pt(0),
			Right:          core.Pt(0),
			Bottom:         core.Pt(0),
			Left:           core.Pt(0),
			Background:     core.RGBA(0x0b1f1a, 0.46),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			PaddingEnv:     core.EnvAll(core.EnvSafeArea),
		},
		Children: []core.Node{card},
	}
	return overlay
}

// settingsHeaderBlock is the centered crest, title and subtitle sitting above
// the tab strip + content panel, matching the reference left panel.
func (g *valleyApp) settingsHeaderBlock(cardW float32, compact, tiny bool) core.Node {
	badgeSize := float32(78)
	iconSize := core.Points(60)
	titleSize := core.Points(30)
	subtitleSize := core.Points(12)
	if compact {
		badgeSize = 60
		iconSize = 46
		titleSize = 24
		subtitleSize = 11
	}
	if tiny {
		badgeSize = 48
		iconSize = 38
		titleSize = 20
		subtitleSize = 10
	}
	badge := core.View{
		TestID: "settings-badge",
		Style: core.Style{
			Width:          core.Pt(core.Points(badgeSize)),
			Height:         core.Pt(core.Points(badgeSize)),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGB(0xf6ecd4),
			Gradients:      []core.Gradient{core.LinearGradient(155, core.RGBA(0xfef8e8, 1), core.RGBA(0xe7d4a8, 1))},
			BorderWidth:    2.2,
			BorderColor:    core.RGB(0xc9a35b),
			CornerRadius:   core.Points(badgeSize * 0.29),
			ShadowColor:    core.RGBA(0x081a16, 0.38),
			ShadowOffset:   core.Point{Y: 5},
			ShadowRadius:   9,
		},
		Children: []core.Node{ui.Valley.Icon(iconSize)},
	}
	subW := cardW - 80
	if subW > 460 {
		subW = 460
	}
	if subW < 180 {
		subW = 180
	}
	return core.View{
		TestID: "settings-header-block",
		Style:  core.Style{AlignSelf: core.AlignCenter, AlignItems: core.AlignCenter, Gap: 0},
		Children: []core.Node{
			badge,
			core.Text{
				TestID:  "settings-title",
				Content: g.t("settings.title"),
				Style: core.Style{
					Color:            core.RGB(0xf3d48a),
					FontSize:         titleSize,
					FontWeight:       core.FontWeightBold,
					Margin:           core.Edges{Top: 7},
					TextShadowColor:  core.RGBA(0x0b211c, 0.55),
					TextShadowOffset: core.Point{Y: 2},
					TextShadowRadius: 4,
				},
			},
			core.Text{
				TestID:  "settings-subtitle",
				Content: g.t("settings.subtitle"),
				Style: core.Style{
					Width:      core.Pt(core.Points(subW)),
					Color:      core.RGB(setSidebarMuted),
					FontSize:   subtitleSize,
					LineHeight: core.Points(float32(subtitleSize) + 4),
					TextAlign:  core.TextAlignCenter,
					Margin:     core.Edges{Top: 2},
				},
			},
		},
	}
}

func (g *valleyApp) settingsSidebarTabs(width float32, compact, tiny bool) core.Node {
	tabH := core.Points(48)
	iconSize := core.Points(21)
	fontSize := core.Points(15)
	gap := core.Points(7)
	if compact {
		tabH = 38
		iconSize = 17
		fontSize = 12
		gap = 5
	}
	if tiny {
		tabH = 30
		iconSize = 15
		fontSize = 11
		gap = 4
	}
	tabs := make([]core.Node, 0, len(settingsTabs))
	for _, def := range settingsTabs {
		tab := def.tab
		active := g.settingsTab == tab
		st := core.Style{
			Width:        core.Pct(100),
			Height:       core.Pt(tabH),
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          11,
			Padding:      core.Symmetric(0, 13),
			Background:   core.Transparent,
			BorderWidth:  1,
			BorderColor:  core.Transparent,
			CornerRadius: 12,
			Hover:        &core.Style{Background: core.RGBA(0xf3f8ed, 0.10)},
			Active:       &core.Style{Opacity: core.Alpha(0.8)},
		}
		fg := uint32(setSidebarText)
		iconColor := fg
		if active {
			st.Background = core.RGB(setGold)
			st.Gradients = []core.Gradient{core.LinearGradient(165, core.RGBA(0xf6d992, 1), core.RGBA(0xe2b455, 1))}
			st.BorderWidth = 1.5
			st.BorderColor = core.RGBA(0xfbe8b6, 0.75)
			st.Hover = &core.Style{Background: core.RGB(0xf7dc9e)}
			st.ShadowColor = core.RGBA(0x081a16, 0.30)
			st.ShadowOffset = core.Point{Y: 3}
			st.ShadowRadius = 7
			fg = 0x334219
			iconColor = fg
		}
		label := g.t(def.key)
		tabs = append(tabs, base.Button{
			TestID:    fmt.Sprintf("settings-tab-%d", tab),
			LabelFunc: func() string { return label },
			OnPress:   func(core.PressEvent) { g.setSettingsTab(tab) },
			Style:     st,
			Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Children: []core.Node{
				def.glyph.Icon(iconSize, iconColor),
				core.Text{
					Content:  label,
					MaxLines: 1,
					Style:    core.Style{Color: core.RGB(fg), FontSize: fontSize, FontWeight: core.FontWeightMedium, TextShadowColor: core.RGBA(0x0c241e, 0.28), TextShadowOffset: core.Point{Y: 1}, TextShadowRadius: 2},
				},
			},
		})
	}
	return core.View{
		TestID: "settings-tabs",
		Style: core.Style{
			Width:      core.Pt(core.Points(width)),
			Direction:  core.Column,
			AlignItems: core.AlignCenter,
			Gap:        gap,
			Padding:    core.Edges{Top: 10, Bottom: 4},
		},
		Children: tabs,
	}
}

func (g *valleyApp) settingsContentPanel(cx *core.Scope, s save.Settings, compact bool) core.Node {
	title := core.Text{
		TestID:  "settings-panel-title",
		Content: g.t(g.settingsTab.titleKey()),
		Style: core.Style{
			Color:            core.RGB(0xfff9e9),
			FontSize:         26,
			FontWeight:       core.FontWeightBold,
			LetterSpacing:    0.4,
			TextShadowColor:  core.RGBA(0x27473d, 0.45),
			TextShadowOffset: core.Point{Y: 2},
			TextShadowRadius: 3,
		},
	}
	headerChildren := []core.Node{title, core.View{Style: core.Style{FlexGrow: 1}}}
	if g.settingsStatus != "" {
		headerChildren = append(headerChildren, core.View{
			Style: core.Style{
				Background:   core.RGBA(0xf8f3e2, 0.55),
				BorderWidth:  1,
				BorderColor:  core.RGBA(0xffffff, 0.35),
				CornerRadius: 8,
				Padding:      core.Symmetric(3, 9),
			},
			Children: []core.Node{core.Text{
				TestID:  "settings-status",
				Content: g.settingsStatus,
				Style:   core.Style{Color: core.RGB(setInk), FontSize: 11, FontWeight: core.FontWeightMedium},
			}},
		})
	}
	headerChildren = append(headerChildren, g.settingsHomeHeader(), g.settingsCloseHeader())
	header := core.View{
		TestID:   "settings-header",
		Style:    row(8),
		Children: headerChildren,
	}

	body := g.settingsTabBody(cx, s, compact)
	scroll := core.Scroll{
		TestID:        "settings-scroll",
		HideIndicator: false,
		Style:         core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Margin: core.Edges{Top: 8, Bottom: 6}},
		Children:      []core.Node{core.View{Style: core.Style{Width: core.Pct(100), Gap: 7, Padding: core.Edges{Right: 6}}, Children: body}},
	}

	footer := core.View{
		TestID: "settings-footer",
		Style:  row(10),
		Children: []core.Node{
			g.settingsFooterButton("settings-apply", "settings.apply", ui.GlyphApply, g.applySettings),
			g.settingsFooterButton("settings-save", "settings.save", ui.GlyphSave, g.saveSettingsExplicit),
			g.settingsFooterButton("settings-back", "settings.back", ui.GlyphBack, g.closeSettings),
		},
	}

	return core.View{
		TestID: "settings-panel",
		Style: core.Style{
			FlexGrow:     1,
			Direction:    core.Column,
			Padding:      core.Edges{Top: 18, Right: 20, Bottom: 14, Left: 20},
			Gap:          4,
			Background:   core.RGB(setCardTop),
			Gradients:    []core.Gradient{core.LinearGradient(180, core.RGBA(0xa9b3a7, 0.96), core.RGBA(0x87988e, 0.96))},
			BorderWidth:  1.5,
			BorderColor:  core.RGBA(0xf0e6c6, 0.55),
			CornerRadius: 18,
			ShadowColor:  core.RGBA(0x10261f, 0.22),
			ShadowOffset: core.Point{Y: 4},
			ShadowRadius: 12,
			Overflow:     core.Hidden,
		},
		Children: []core.Node{header, scroll, footer},
	}
}

func (g *valleyApp) settingsLabelWidth(compact bool) core.Points {
	if compact {
		return 122
	}
	return 156
}

func (g *valleyApp) settingsTabBody(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	switch g.settingsTab {
	case settingsTabAudio:
		return g.settingsAudioTab(cx, s, compact)
	case settingsTabVideo:
		return g.settingsVideoTab(s, compact)
	case settingsTabControls:
		return g.settingsControlsTab(cx, s, compact)
	case settingsTabLanguage:
		return g.settingsLanguageTab(s, compact)
	case settingsTabAccessibility:
		return g.settingsAccessibilityTab(cx, s, compact)
	case settingsTabOther:
		return g.settingsOtherTab(s, compact)
	}
	return nil
}

func (g *valleyApp) settingsAudioTab(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	lw := g.settingsLabelWidth(compact)
	audio := s.Audio
	groupVal := func(name string) float64 {
		if v, ok := audio.Groups[name]; ok {
			return v
		}
		return 1
	}
	balanceText := func(v float64) string {
		p := int(v*100 + 0.5)
		switch {
		case p < 0:
			return fmt.Sprintf("%s %d%%", g.t("settings.audio.left"), -p)
		case p > 0:
			return fmt.Sprintf("%s %d%%", g.t("settings.audio.right"), p)
		default:
			return g.t("settings.audio.center")
		}
	}
	monoValue := "system"
	if audio.Mono != nil {
		if *audio.Mono {
			monoValue = "on"
		} else {
			monoValue = "off"
		}
	}
	return []core.Node{
		g.settingsToggleRow("settings-audio-mute", g.t("settings.audio.mute"), ui.GlyphSpeaker, audio.Muted, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Audio.Muted = v })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "master", Label: g.t("settings.audio.master"), Glyph: ui.GlyphSpeaker, LabelWidth: lw, Min: 0, Max: 1, Value: audio.Master, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Audio.Master = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "music", Label: g.t("settings.audio.music"), Glyph: ui.GlyphMusic, LabelWidth: lw, Min: 0, Max: 1, Value: groupVal("music"), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) {
				if s.Audio.Groups == nil {
					s.Audio.Groups = map[string]float64{}
				}
				s.Audio.Groups["music"] = v
			})
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "sfx", Label: g.t("settings.audio.sfx"), Glyph: ui.GlyphWave, LabelWidth: lw, Min: 0, Max: 1, Value: groupVal("sfx"), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) {
				if s.Audio.Groups == nil {
					s.Audio.Groups = map[string]float64{}
				}
				s.Audio.Groups["sfx"] = v
			})
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "ui", Label: g.t("settings.audio.ui"), Glyph: ui.GlyphMonitor, LabelWidth: lw, Min: 0, Max: 1, Value: groupVal("ui"), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) {
				if s.Audio.Groups == nil {
					s.Audio.Groups = map[string]float64{}
				}
				s.Audio.Groups["ui"] = v
			})
		}}),
		settingsDivider(),
		settingsSlider(cx, settingsSliderConfig{ID: "balance", Label: g.t("settings.audio.balance"), Glyph: ui.GlyphBalance, LabelWidth: lw, Min: -1, Max: 1, Value: audio.Balance, Format: balanceText, Center: true, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Audio.Balance = v })
		}}),
		settingsDivider(),
		settingsChoiceRow("settings-audio-mono", g.t("settings.audio.mono"), ui.GlyphHeadphones, lw, []settingsOption{
			{Value: "system", Label: g.t("settings.audio.system")},
			{Value: "on", Label: g.t("settings.audio.on")},
			{Value: "off", Label: g.t("settings.audio.off")},
		}, monoValue, func(v string) {
			g.changeSettings(func(s *save.Settings) {
				switch v {
				case "system":
					s.Audio.Mono = nil
				case "on":
					on := true
					s.Audio.Mono = &on
				case "off":
					off := false
					s.Audio.Mono = &off
				}
			})
		}),
		g.settingsToggleRow("settings-audio-captions", g.t("settings.audio.captions"), ui.GlyphCaptions, s.Accessibility.Caption.Dialogue, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) {
				s.Accessibility.Caption.SetDialogue(v)
				if v {
					s.Accessibility.SetCaptions(true)
				}
			})
		}),
	}
}

func (g *valleyApp) settingsVideoTab(s save.Settings, compact bool) []core.Node {
	lw := g.settingsLabelWidth(compact)
	winMode := "windowed"
	if s.Display.Fullscreen {
		winMode = "fullscreen"
	}
	res := gameui.SettingsResolutionFrom(s)
	if res == "" {
		res = "native"
	}
	quality := s.Display.Quality
	if quality == "" {
		quality = "auto"
	}
	return []core.Node{
		settingsChoiceRow("settings-video-window", g.t("settings.video.windowMode"), ui.GlyphMonitor, lw, []settingsOption{
			{Value: "windowed", Label: g.t("settings.video.windowed")},
			{Value: "fullscreen", Label: g.t("settings.video.fullscreen")},
		}, winMode, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Display.Fullscreen = v == "fullscreen" })
		}),
		settingsChoiceRow("settings-video-resolution", g.t("settings.video.resolution"), ui.GlyphExpand, lw, []settingsOption{
			{Value: "native", Label: g.t("settings.video.native")},
			{Value: "960x540", Label: "960×540"},
			{Value: "1280x720", Label: "1280×720"},
			{Value: "1920x1080", Label: "1920×1080"},
		}, res, func(v string) {
			g.changeSettings(func(s *save.Settings) { gameui.SetSettingsResolution(s, v) })
		}),
		settingsChoiceRow("settings-video-scale", g.t("settings.video.scaleMode"), ui.GlyphExpand, lw, []settingsOption{
			{Value: "fit", Label: g.t("settings.video.scaleFit")},
			{Value: "fill", Label: g.t("settings.video.scaleFill")},
			{Value: "stretch", Label: g.t("settings.video.scaleStretch")},
			{Value: "expand", Label: g.t("settings.video.scaleExpand")},
		}, s.Display.ScaleMode, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Display.ScaleMode = v })
		}),
		settingsDivider(),
		settingsChoiceRow("settings-video-quality", g.t("settings.video.quality"), ui.GlyphSpark, lw, []settingsOption{
			{Value: "auto", Label: g.t("settings.video.qualityAuto")},
			{Value: "low", Label: g.t("settings.video.qualityLow")},
			{Value: "medium", Label: g.t("settings.video.qualityMedium")},
			{Value: "high", Label: g.t("settings.video.qualityHigh")},
		}, quality, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Display.Quality = v })
		}),
		g.settingsToggleRow("settings-video-integer-scale", g.t("settings.video.integerScale"), ui.GlyphGrid, s.Display.IntegerScale, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Display.IntegerScale = v })
		}),
		settingsChoiceRow("settings-video-framecap", g.t("settings.video.frameCap"), ui.GlyphClock, lw, []settingsOption{
			{Value: "0", Label: g.t("settings.video.uncapped")},
			{Value: "30", Label: "30"},
			{Value: "60", Label: "60"},
			{Value: "120", Label: "120"},
		}, strconv.Itoa(s.Display.FrameCap), func(v string) {
			n, _ := strconv.Atoi(v)
			g.changeSettings(func(s *save.Settings) { s.Display.FrameCap = n })
		}),
	}
}

func (g *valleyApp) settingsControlsTab(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	lw := g.settingsLabelWidth(compact)
	nodes := []core.Node{settingsHint(g.t("settings.controls.hint"))}
	actions := g.settingsActions()
	capturing := ""
	if g.settingsMenu != nil {
		capturing = g.settingsMenu.CapturingAction()
	}
	for _, action := range actions {
		nodes = append(nodes, g.settingsBindingRow(action, s, capturing, lw))
	}
	nodes = append(nodes, core.View{
		TestID: "settings-controls-reset-row",
		Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 10},
		Children: []core.Node{
			settingsHint(g.t("settings.controls.bindingHint")),
			base.Button{
				TestID:    "settings-reset-controls",
				LabelFunc: func() string { return g.t("settings.controls.reset") },
				OnPress: func(core.PressEvent) {
					if g.settingsMenu != nil {
						g.settingsMenu.ResetControls()
					}
					g.bumpSettings()
				},
				Style: core.Style{
					Height:         core.Pt(30),
					Padding:        core.Symmetric(0, 11),
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            6,
					Background:     core.RGBA(0xf5efde, 0.84),
					BorderWidth:    1,
					BorderColor:    core.RGBA(setChipBorder, 0.72),
					CornerRadius:   8,
					Hover:          &core.Style{Background: core.RGB(0xfff8e9)},
					Active:         &core.Style{Opacity: core.Alpha(0.78)},
				},
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
				Children: []core.Node{
					ui.GlyphReset.Icon(15, setInk),
					core.Text{ContentFunc: func() string { return g.t("settings.controls.reset") }, Style: core.Style{Color: core.RGB(setInk), FontSize: 11, FontWeight: core.FontWeightMedium}},
				},
			},
		},
	})
	nodes = append(nodes, settingsDivider())
	nodes = append(nodes,
		settingsSlider(cx, settingsSliderConfig{ID: "mouse-sensitivity", Label: g.t("settings.controls.mouse"), Glyph: ui.GlyphMouse, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.MouseSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.MouseSensitivity = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "stick-sensitivity", Label: g.t("settings.controls.stick"), Glyph: ui.GlyphBalance, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.StickSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.StickSensitivity = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "touch-sensitivity", Label: g.t("settings.controls.touch"), Glyph: ui.GlyphExpand, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.TouchSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.TouchSensitivity = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "gyro-sensitivity", Label: g.t("settings.controls.gyro"), Glyph: ui.GlyphGlobe, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.GyroSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.GyroSensitivity = v })
		}}),
		g.settingsToggleRow("settings-controls-invert-x", g.t("settings.controls.invertX"), ui.GlyphBalance, s.Controls.InvertX, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Controls.InvertX = v })
		}),
		g.settingsToggleRow("settings-controls-invert-y", g.t("settings.controls.invertY"), ui.GlyphBalance, s.Controls.InvertY, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Controls.InvertY = v })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "dead-zone", Label: g.t("settings.controls.deadZone"), Glyph: ui.GlyphGrid, LabelWidth: lw, Min: 0, Max: save.MaxStickDeadZone, Value: s.Controls.StickDeadZone, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.StickDeadZone = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "vibration", Label: g.t("settings.controls.vibration"), Glyph: ui.GlyphWave, LabelWidth: lw, Min: 0, Max: 1, Value: s.Controls.Vibration, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.Vibration = v })
		}}),
	)
	return nodes
}

func (g *valleyApp) settingsBindingRow(action gameui.SettingsAction, s save.Settings, capturing string, labelWidth core.Points) core.Node {
	labelKey := "settings.controls.action." + action.Name
	label := g.t(labelKey)
	if strings.HasPrefix(label, "settings.controls.action.") {
		label = action.Label
	}
	isCapturing := capturing == action.Name
	var rightChildren []core.Node
	if isCapturing {
		rightChildren = append(rightChildren, core.View{
			Style: core.Style{
				Padding:      core.Symmetric(5, 10),
				Background:   core.RGB(setGold),
				BorderWidth:  1.5,
				BorderColor:  core.RGB(0xffeab7),
				CornerRadius: 8,
			},
			Children: []core.Node{core.Text{Content: g.t("settings.controls.capture"), Style: core.Style{Color: core.RGB(0x344016), FontSize: 11, FontWeight: core.FontWeightMedium}}},
		})
	} else {
		tokens := settingsBindingTokens(s.Bindings[action.Name])
		if len(tokens) == 0 {
			rightChildren = append(rightChildren, core.Text{Content: g.t("settings.controls.unbound"), Style: core.Style{Color: core.RGBA(setInk, 0.72), FontSize: 12, FontStyle: core.FontStyleItalic}})
		} else {
			for _, token := range tokens {
				rightChildren = append(rightChildren, core.View{
					Style: core.Style{
						Padding:      core.Symmetric(4, 9),
						Background:   core.RGB(setChip),
						BorderWidth:  1,
						BorderColor:  core.RGBA(setChipBorder, 0.72),
						CornerRadius: 7,
					},
					Children: []core.Node{core.Text{Content: token, Style: core.Style{Color: core.RGB(setInk), FontSize: 12, FontWeight: core.FontWeightMedium}}},
				})
			}
		}
	}
	left := settingsLabelNode(label, labelWidth, ui.GlyphMouse)
	btn := base.Button{
		TestID:    "settings-binding-" + action.Name,
		LabelFunc: func() string { return label },
		OnPress: func(core.PressEvent) {
			if g.settingsMenu != nil {
				g.settingsMenu.BeginCapture(action.Name)
				g.settingsStatus = ""
			}
			g.bumpSettings()
		},
		Style: core.Style{
			FlexGrow:       1,
			MinHeight:      core.Pt(34),
			Padding:        core.Symmetric(4, 8),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyEnd,
			Gap:            6,
			Background:     core.RGBA(0xf3eedf, 0.30),
			BorderWidth:    1,
			BorderColor:    core.RGBA(0x24453c, 0.18),
			CornerRadius:   8,
			Hover:          &core.Style{Background: core.RGBA(0xf3eedf, 0.48)},
			Active:         &core.Style{Opacity: core.Alpha(0.8)},
		},
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, Wrap: core.Wrap, Gap: 6, JustifyContent: core.JustifyEnd, AlignItems: core.AlignCenter}, Children: rightChildren}},
	}
	return core.View{Style: row(10), Children: []core.Node{left, btn}}
}

func (g *valleyApp) settingsLanguageTab(s save.Settings, compact bool) []core.Node {
	_ = compact
	locales := []struct {
		value string
		label string
	}{
		{"", g.t("settings.language.system")},
		{"zh-Hans", "简体中文"},
		{"en", "English"},
	}
	selected := s.Locale
	nodes := []core.Node{settingsHint(g.t("settings.language.hint")), settingsDivider()}
	for _, opt := range locales {
		value := opt.value
		label := opt.label
		active := selected == value
		st := core.Style{
			Width:        core.Pct(100),
			Height:       core.Pt(48),
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          12,
			Padding:      core.Symmetric(0, 14),
			Background:   core.RGBA(0xf4efdf, 0.42),
			BorderWidth:  1,
			BorderColor:  core.RGBA(setChipBorder, 0.45),
			CornerRadius: 10,
			Hover:        &core.Style{Background: core.RGBA(0xf6f1e2, 0.68)},
			Active:       &core.Style{Opacity: core.Alpha(0.8)},
		}
		fg := uint32(setInk)
		if active {
			st.Background = core.RGB(setChip)
			st.Gradients = []core.Gradient{core.LinearGradient(170, core.RGBA(0xfbf6e9, 0.98), core.RGBA(0xe9e5d4, 0.98))}
			st.BorderColor = core.RGB(setGold)
			st.BorderWidth = 1.5
			st.ShadowColor = core.RGBA(0x10261f, 0.18)
			st.ShadowOffset = core.Point{Y: 2}
			st.ShadowRadius = 5
		}
		id := "settings-language-" + value
		if value == "" {
			id = "settings-language-system"
		}
		rowChildren := []core.Node{
			ui.GlyphGlobe.Icon(19, setInkSoft),
			core.Text{Content: label, Style: core.Style{Color: core.RGB(fg), FontSize: 14, FontWeight: core.FontWeightMedium, FlexGrow: 1}},
		}
		if active {
			rowChildren = append(rowChildren, core.Text{Content: "✓", Style: core.Style{Color: core.RGB(setInk), FontSize: 15, FontWeight: core.FontWeightBold}})
		}
		nodes = append(nodes, base.Button{
			TestID:    id,
			LabelFunc: func() string { return label },
			OnPress: func(core.PressEvent) {
				g.changeSettings(func(s *save.Settings) { s.Locale = value })
			},
			Style:    st,
			Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Children: rowChildren,
		})
	}
	return nodes
}

func (g *valleyApp) settingsAccessibilityTab(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	lw := g.settingsLabelWidth(compact)
	a := s.Accessibility
	caption := a.Caption
	sizeValue := save.NormalizeCaptionSize(caption.Size)
	bgValue := save.NormalizeCaptionBackground(caption.Background)
	textValue := save.NormalizeCaptionTextColor(caption.TextColor)
	cbValue := save.NormalizeColorBlindMode(a.ColorBlindMode)
	return []core.Node{
		settingsSectionTitle(g.t("settings.a11y.captions")),
		g.settingsToggleRow("settings-a11y-captions", g.t("settings.a11y.captions"), ui.GlyphCaptions, a.Captions, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetCaptions(v) })
		}),
		g.settingsToggleRow("settings-a11y-dialogue", g.t("settings.a11y.dialogue"), ui.GlyphChat, caption.Dialogue, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.SetDialogue(v) })
		}),
		g.settingsToggleRow("settings-a11y-chatter", g.t("settings.a11y.chatter"), ui.GlyphChat, caption.Chatter, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.Chatter = v })
		}),
		g.settingsToggleRow("settings-a11y-sfx", g.t("settings.a11y.sfx"), ui.GlyphWave, a.EffectiveSoundCaptions(), lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetSoundCaptions(v) })
		}),
		settingsDivider(),
		settingsSectionTitle(g.t("settings.a11y.captionStyle")),
		settingsChoiceRow("settings-a11y-size", g.t("settings.a11y.size"), ui.GlyphExpand, lw, []settingsOption{
			{Value: save.CaptionSizeSmall, Label: g.t("settings.a11y.sizeSmall")},
			{Value: save.CaptionSizeMedium, Label: g.t("settings.a11y.sizeMedium")},
			{Value: save.CaptionSizeLarge, Label: g.t("settings.a11y.sizeLarge")},
			{Value: save.CaptionSizeXLarge, Label: g.t("settings.a11y.sizeXLarge")},
		}, sizeValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.Size = save.NormalizeCaptionSize(v) })
		}),
		settingsChoiceRow("settings-a11y-bg", g.t("settings.a11y.background"), ui.GlyphMonitor, lw, []settingsOption{
			{Value: save.CaptionBackgroundBlack, Label: g.t("settings.a11y.bgBlack")},
			{Value: save.CaptionBackgroundGray, Label: g.t("settings.a11y.bgGray")},
			{Value: save.CaptionBackgroundBlue, Label: g.t("settings.a11y.bgBlue")},
			{Value: save.CaptionBackgroundWhite, Label: g.t("settings.a11y.bgWhite")},
		}, bgValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.Background = save.NormalizeCaptionBackground(v) })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "caption-opacity", Label: g.t("settings.a11y.opacity"), Glyph: ui.GlyphMonitor, LabelWidth: lw, Min: 0, Max: 1, Value: caption.BackgroundOpacity, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.Caption.SetBackgroundOpacity(v) })
		}}),
		settingsChoiceRow("settings-a11y-text-color", g.t("settings.a11y.textColor"), ui.GlyphCaptions, lw, []settingsOption{
			{Value: save.CaptionTextWhite, Label: g.t("settings.a11y.textWhite")},
			{Value: save.CaptionTextYellow, Label: g.t("settings.a11y.textYellow")},
			{Value: save.CaptionTextCyan, Label: g.t("settings.a11y.textCyan")},
			{Value: save.CaptionTextGreen, Label: g.t("settings.a11y.textGreen")},
			{Value: save.CaptionTextBlack, Label: g.t("settings.a11y.textBlack")},
		}, textValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.TextColor = save.NormalizeCaptionTextColor(v) })
		}),
		g.settingsToggleRow("settings-a11y-speaker-colors", g.t("settings.a11y.speakerColors"), ui.GlyphChat, caption.SpeakerColors, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.SetSpeakerColors(v) })
		}),
		settingsDivider(),
		settingsSectionTitle(g.t("settings.a11y.displayAssist")),
		settingsSlider(cx, settingsSliderConfig{ID: "text-scale", Label: g.t("settings.a11y.textScale"), Glyph: ui.GlyphExpand, LabelWidth: lw, Min: save.MinCaptionScale, Max: save.MaxCaptionScale, Value: a.CaptionScale, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.SetCaptionScale(v) })
		}}),
		g.settingsToggleRow("settings-a11y-high-contrast", g.t("settings.a11y.highContrast"), ui.GlyphMonitor, a.HighContrast, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetHighContrast(v) })
		}),
		g.settingsToggleRow("settings-a11y-reduce-motion", g.t("settings.a11y.reduceMotion"), ui.GlyphHeart, a.ReduceMotion, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetReduceMotion(v) })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "screen-shake", Label: g.t("settings.a11y.screenShake"), Glyph: ui.GlyphWave, LabelWidth: lw, Min: 0, Max: 1, Value: a.ScreenShake, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.ScreenShake = v })
		}}),
		g.settingsToggleRow("settings-a11y-reduce-flashes", g.t("settings.a11y.reduceFlashes"), ui.GlyphSpark, a.ReduceFlashes, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.ReduceFlashes = v })
		}),
		settingsChoiceRow("settings-a11y-colorblind", g.t("settings.a11y.colorBlind"), ui.GlyphGlobe, lw, []settingsOption{
			{Value: "none", Label: g.t("settings.a11y.colorBlindNone")},
			{Value: "protanopia", Label: g.t("settings.a11y.colorBlindProtanopia")},
			{Value: "deuteranopia", Label: g.t("settings.a11y.colorBlindDeuteranopia")},
			{Value: "tritanopia", Label: g.t("settings.a11y.colorBlindTritanopia")},
		}, cbValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.ColorBlindMode = save.NormalizeColorBlindMode(v) })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "colorblind-severity", Label: g.t("settings.a11y.colorBlindSeverity"), Glyph: ui.GlyphSpark, LabelWidth: lw, Min: 0, Max: 1, Value: a.EffectiveColorBlindSeverity(), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.SetColorBlindSeverity(v) })
		}}),
	}
}

func platformDisplayName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	case "js":
		return "Web"
	default:
		if runtime.GOOS == "" {
			return "Unknown"
		}
		return runtime.GOOS
	}
}

func (g *valleyApp) settingsOtherTab(s save.Settings, compact bool) []core.Node {
	_ = s
	_ = compact
	infoRow := func(labelKey, valueKey, value string) core.Node {
		return core.View{
			Style: row(10),
			Children: []core.Node{
				core.Text{Content: g.t(labelKey), Style: core.Style{Color: core.RGB(setLabel), FontSize: 13, FontWeight: core.FontWeightMedium, Width: core.Pt(120)}},
				core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, JustifyContent: core.JustifyEnd}, Children: []core.Node{core.Text{
					TestID:  valueKey,
					Content: value,
					Style:   core.Style{Color: core.RGB(setChip), FontSize: 13, FontWeight: core.FontWeightMedium},
				}}},
			},
		}
	}
	world := g.t("settings.other.noWorld")
	if g.mode == modeGame {
		if name := g.displayWorldName(g.worldName.Normalized()); name != "" {
			world = name
		}
	}
	gameInfo := core.View{
		TestID: "settings-game-info",
		Style: core.Style{
			Padding:      core.Symmetric(12, 14),
			Gap:          9,
			Background:   core.RGBA(0xf3eedf, 0.28),
			BorderWidth:  1,
			BorderColor:  core.RGBA(0x24453c, 0.16),
			CornerRadius: 10,
		},
		Children: []core.Node{
			infoRow("settings.other.version", "settings-about-version", g.cfg.Version),
			infoRow("settings.other.world", "settings-about-world", world),
			infoRow("settings.other.platform", "settings-about-platform", platformDisplayName()),
		},
	}
	resetBox := core.View{
		TestID: "settings-reset-section",
		Style: core.Style{
			Padding:        core.Symmetric(12, 14),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Gap:            12,
			Background:     core.RGBA(0xf3eedf, 0.28),
			BorderWidth:    1,
			BorderColor:    core.RGBA(0x24453c, 0.16),
			CornerRadius:   10,
		},
		Children: []core.Node{
			core.View{Style: core.Style{FlexGrow: 1, Gap: 3}, Children: []core.Node{
				core.Text{Content: g.t("settings.reset"), Style: core.Style{Color: core.RGB(setLabel), FontSize: 13, FontWeight: core.FontWeightMedium}},
				settingsHint(g.t("settings.resetHint")),
			}},
			base.Button{
				TestID:    "settings-reset",
				LabelFunc: func() string { return g.t("settings.reset") },
				OnPress:   func(core.PressEvent) { g.resetAllSettings() },
				Style: core.Style{
					Height:         core.Pt(32),
					Padding:        core.Symmetric(0, 12),
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            7,
					Background:     core.RGBA(0xf5efde, 0.9),
					BorderWidth:    1,
					BorderColor:    core.RGBA(setChipBorder, 0.75),
					CornerRadius:   8,
					Hover:          &core.Style{Background: core.RGB(0xfff8e9)},
					Active:         &core.Style{Opacity: core.Alpha(0.78)},
				},
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
				Children: []core.Node{
					ui.GlyphReset.Icon(15, setInk),
					core.Text{ContentFunc: func() string { return g.t("settings.reset") }, Style: core.Style{Color: core.RGB(setInk), FontSize: 12, FontWeight: core.FontWeightMedium}},
				},
			},
		},
	}
	return []core.Node{
		settingsSectionTitle(g.t("settings.other.gameInfo")),
		gameInfo,
		settingsDivider(),
		resetBox,
	}
}
