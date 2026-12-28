package settings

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

type Tab uint8

const (
	TabAudio Tab = iota
	TabVideo
	TabControls
	TabLanguage
	TabAccessibility
	TabOther
)

const TabCount = int(TabOther) + 1

type TabDef struct {
	Tab   Tab
	Key   string
	Glyph ui.Glyph
}

var Tabs = [TabCount]TabDef{
	{Tab: TabAudio, Key: "settings.tab.audio", Glyph: ui.GlyphSpeaker},
	{Tab: TabVideo, Key: "settings.tab.video", Glyph: ui.GlyphMonitor},
	{Tab: TabControls, Key: "settings.tab.controls", Glyph: ui.GlyphMouse},
	{Tab: TabLanguage, Key: "settings.tab.language", Glyph: ui.GlyphChat},
	{Tab: TabAccessibility, Key: "settings.tab.accessibility", Glyph: ui.GlyphHeart},
	{Tab: TabOther, Key: "settings.tab.other", Glyph: ui.GlyphFolder},
}

func (t Tab) titleKey() string {
	if t < 0 || int(t) >= len(Tabs) {
		return Tabs[0].Key
	}
	return Tabs[t].Key
}

func (t Tab) glyph() ui.Glyph {
	if t < 0 || int(t) >= len(Tabs) {
		return Tabs[0].Glyph
	}
	return Tabs[t].Glyph
}

func (g *Controller) OpenSettings() { g.OpenTab(g.Tab) }

func (g *Controller) OpenTab(tab Tab) {
	if g.OpenSignal == nil || g.OpenSignal.GetUntracked() {
		return
	}
	g.host.ClearUIHover()
	g.host.CloseBuildMenu()
	if g.Menu == nil {
		return
	}
	if valleyLocale(g.currentLocale()) != g.BuiltLocale {
		g.buildSettingsMenu(g.cx)
	}
	g.Tab = tab
	g.Status = ""
	g.host.Actions().Reset()
	g.Menu.SyncGamepad(g.host.Actions().Gamepads())
	g.OpenSignal.Set(true)
	g.Bump()
	log.Printf("settings opened: tab=%s", Tabs[tab].Key)
}

func (g *Controller) SetTab(tab Tab) {
	if tab < 0 || int(tab) >= TabCount {
		tab = TabAudio
	}
	if g.Menu != nil {
		g.Menu.CancelCapture()
	}
	g.Tab = tab
	g.Status = ""
	g.Bump()
}

func (g *Controller) Close() {
	if g.OpenSignal == nil || !g.OpenSignal.GetUntracked() {
		return
	}
	if g.Menu != nil {
		g.Menu.CancelCapture()
	}
	g.host.ClearUIHover()
	g.OpenSignal.Set(false)
	g.Status = ""
	g.host.Actions().Reset()
	log.Printf("settings closed")
}

// changeSettings mutates the working copy, persists/applies it immediately and
// rebuilds the settings screen. Use commitSettings for slider drags so the
// screen is not rebuilt while the pointer is down.
func (g *Controller) changeSettings(fn func(*save.Settings)) {
	g.saveSettings(fn)
	g.Bump()
}

func (g *Controller) commitSettings(fn func(*save.Settings)) {
	g.saveSettings(fn)
}

func (g *Controller) saveSettings(fn func(*save.Settings)) {
	if g.Menu == nil {
		return
	}
	s := g.Menu.Settings()
	fn(&s)
	s.Validate()
	g.Menu.SetSettings(s)
	g.Status = ""
	if err := g.Menu.Save(); err != nil {
		g.Status = g.host.T("settings.status.failed", l10n.Param("error", err.Error()))
		log.Printf("settings save failed: %v", err)
	}
}

func (g *Controller) applySettings() {
	if g.Menu == nil {
		return
	}
	if err := g.Menu.Apply(); err != nil {
		g.Status = g.host.T("settings.status.failed", l10n.Param("error", err.Error()))
	} else {
		g.Status = g.host.T("settings.status.applied")
	}
	g.Bump()
}

func (g *Controller) saveSettingsExplicit() {
	if g.Menu == nil {
		return
	}
	if err := g.Menu.Save(); err != nil {
		g.Status = g.host.T("settings.status.failed", l10n.Param("error", err.Error()))
	} else {
		g.Status = g.host.T("settings.status.saved")
	}
	g.Bump()
}

func (g *Controller) resetAllSettings() {
	if g.Menu == nil {
		return
	}
	g.Menu.Reset()
	g.Status = g.host.T("settings.status.reset")
	g.Bump()
}

func (g *Controller) settingsHomeHeader() core.Node {
	label := func() string { return g.host.T("settings.home") }
	return base.Button{
		TestID:    "settings-home",
		LabelFunc: label,
		OnPress: func(core.PressEvent) {
			g.Close()
			g.host.FlushSave()
			g.host.ReturnToTitle()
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
			Style:       core.Style{Color: core.RGB(ui.SettingInk), FontSize: 11, FontWeight: core.FontWeightMedium},
		}},
	}
}

func (g *Controller) settingsCloseHeader() core.Node {
	return base.Button{
		TestID:    "close-settings",
		LabelFunc: func() string { return g.host.T("settings.close") },
		OnPress:   func(core.PressEvent) { g.Close() },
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
func (g *Controller) HandleSettingsKey(k string) bool {
	if g.Menu == nil {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(k))
	if g.Menu.CapturingAction() != "" {
		return g.Menu.OnKeyDown(core.KeyEvent{Key: key})
	}
	switch key {
	case "]", "pagedown":
		g.Menu.CancelCapture()
		g.Tab = Tab((int(g.Tab) + 1) % TabCount)
		g.Status = ""
		return true
	case "[", "pageup":
		g.Menu.CancelCapture()
		g.Tab = Tab((int(g.Tab) + TabCount - 1) % TabCount)
		g.Status = ""
		return true
	case "escape", "esc":
		g.Close()
		return false
	}
	return false
}

func (g *Controller) View() core.Node {
	return core.Show{
		When: g.OpenSignal.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				_ = g.Tick.Get()
				_ = g.host.LocaleSignal().Get()
				return g.settingsScreen(cx)
			})
		},
	}
}

func (g *Controller) settingsScreen(cx *core.Scope) core.Node {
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
	s := g.Menu.Settings()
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
			Background:   core.RGB(ui.SettingPanel),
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
func (g *Controller) settingsHeaderBlock(cardW float32, compact, tiny bool) core.Node {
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
				Content: g.host.T("settings.title"),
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
				Content: g.host.T("settings.subtitle"),
				Style: core.Style{
					Width:      core.Pt(core.Points(subW)),
					Color:      core.RGB(ui.SettingSidebarMuted),
					FontSize:   subtitleSize,
					LineHeight: core.Points(float32(subtitleSize) + 4),
					TextAlign:  core.TextAlignCenter,
					Margin:     core.Edges{Top: 2},
				},
			},
		},
	}
}

func (g *Controller) settingsSidebarTabs(width float32, compact, tiny bool) core.Node {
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
	tabs := make([]core.Node, 0, len(Tabs))
	for _, def := range Tabs {
		tab := def.Tab
		active := g.Tab == tab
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
		fg := uint32(ui.SettingSidebarText)
		iconColor := fg
		if active {
			st.Background = core.RGB(ui.SettingGold)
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
		label := g.host.T(def.Key)
		tabs = append(tabs, base.Button{
			TestID:    fmt.Sprintf("settings-tab-%d", tab),
			LabelFunc: func() string { return label },
			OnPress:   func(core.PressEvent) { g.SetTab(tab) },
			Style:     st,
			Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Children: []core.Node{
				def.Glyph.Icon(iconSize, iconColor),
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

func (g *Controller) settingsContentPanel(cx *core.Scope, s save.Settings, compact bool) core.Node {
	title := core.Text{
		TestID:  "settings-panel-title",
		Content: g.host.T(g.Tab.titleKey()),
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
	if g.Status != "" {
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
				Content: g.Status,
				Style:   core.Style{Color: core.RGB(ui.SettingInk), FontSize: 11, FontWeight: core.FontWeightMedium},
			}},
		})
	}
	headerChildren = append(headerChildren, g.settingsHomeHeader(), g.settingsCloseHeader())
	header := core.View{
		TestID:   "settings-header",
		Style:    row(8),
		Children: headerChildren,
	}

	body := g.TabBody(cx, s, compact)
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
			g.settingsFooterButton("settings-back", "settings.back", ui.GlyphBack, g.Close),
		},
	}

	return core.View{
		TestID: "settings-panel",
		Style: core.Style{
			FlexGrow:     1,
			Direction:    core.Column,
			Padding:      core.Edges{Top: 18, Right: 20, Bottom: 14, Left: 20},
			Gap:          4,
			Background:   core.RGB(ui.SettingCardTop),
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

func (g *Controller) settingsLabelWidth(compact bool) core.Points {
	if compact {
		return 122
	}
	return 156
}

func (g *Controller) TabBody(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	switch g.Tab {
	case TabAudio:
		return g.settingsAudioTab(cx, s, compact)
	case TabVideo:
		return g.settingsVideoTab(s, compact)
	case TabControls:
		return g.settingsControlsTab(cx, s, compact)
	case TabLanguage:
		return g.settingsLanguageTab(s, compact)
	case TabAccessibility:
		return g.settingsAccessibilityTab(cx, s, compact)
	case TabOther:
		return g.settingsOtherTab(s, compact)
	}
	return nil
}

func (g *Controller) settingsAudioTab(cx *core.Scope, s save.Settings, compact bool) []core.Node {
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
			return fmt.Sprintf("%s %d%%", g.host.T("settings.audio.left"), -p)
		case p > 0:
			return fmt.Sprintf("%s %d%%", g.host.T("settings.audio.right"), p)
		default:
			return g.host.T("settings.audio.center")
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
		g.settingsToggleRow("settings-audio-mute", g.host.T("settings.audio.mute"), ui.GlyphSpeaker, audio.Muted, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Audio.Muted = v })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "master", Label: g.host.T("settings.audio.master"), Glyph: ui.GlyphSpeaker, LabelWidth: lw, Min: 0, Max: 1, Value: audio.Master, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Audio.Master = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "music", Label: g.host.T("settings.audio.music"), Glyph: ui.GlyphMusic, LabelWidth: lw, Min: 0, Max: 1, Value: groupVal("music"), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) {
				if s.Audio.Groups == nil {
					s.Audio.Groups = map[string]float64{}
				}
				s.Audio.Groups["music"] = v
			})
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "sfx", Label: g.host.T("settings.audio.sfx"), Glyph: ui.GlyphWave, LabelWidth: lw, Min: 0, Max: 1, Value: groupVal("sfx"), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) {
				if s.Audio.Groups == nil {
					s.Audio.Groups = map[string]float64{}
				}
				s.Audio.Groups["sfx"] = v
			})
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "ui", Label: g.host.T("settings.audio.ui"), Glyph: ui.GlyphMonitor, LabelWidth: lw, Min: 0, Max: 1, Value: groupVal("ui"), Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) {
				if s.Audio.Groups == nil {
					s.Audio.Groups = map[string]float64{}
				}
				s.Audio.Groups["ui"] = v
			})
		}}),
		settingsDivider(),
		settingsSlider(cx, settingsSliderConfig{ID: "balance", Label: g.host.T("settings.audio.balance"), Glyph: ui.GlyphBalance, LabelWidth: lw, Min: -1, Max: 1, Value: audio.Balance, Format: balanceText, Center: true, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Audio.Balance = v })
		}}),
		settingsDivider(),
		settingsChoiceRow("settings-audio-mono", g.host.T("settings.audio.mono"), ui.GlyphHeadphones, lw, []settingsOption{
			{Value: "system", Label: g.host.T("settings.audio.system")},
			{Value: "on", Label: g.host.T("settings.audio.on")},
			{Value: "off", Label: g.host.T("settings.audio.off")},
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
		g.settingsToggleRow("settings-audio-captions", g.host.T("settings.audio.captions"), ui.GlyphCaptions, s.Accessibility.Caption.Dialogue, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) {
				s.Accessibility.Caption.SetDialogue(v)
				if v {
					s.Accessibility.SetCaptions(true)
				}
			})
		}),
	}
}

func (g *Controller) settingsVideoTab(s save.Settings, compact bool) []core.Node {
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
		settingsChoiceRow("settings-video-window", g.host.T("settings.video.windowMode"), ui.GlyphMonitor, lw, []settingsOption{
			{Value: "windowed", Label: g.host.T("settings.video.windowed")},
			{Value: "fullscreen", Label: g.host.T("settings.video.fullscreen")},
		}, winMode, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Display.Fullscreen = v == "fullscreen" })
		}),
		settingsChoiceRow("settings-video-resolution", g.host.T("settings.video.resolution"), ui.GlyphExpand, lw, []settingsOption{
			{Value: "native", Label: g.host.T("settings.video.native")},
			{Value: "960x540", Label: "960×540"},
			{Value: "1280x720", Label: "1280×720"},
			{Value: "1920x1080", Label: "1920×1080"},
		}, res, func(v string) {
			g.changeSettings(func(s *save.Settings) { gameui.SetSettingsResolution(s, v) })
		}),
		settingsChoiceRow("settings-video-scale", g.host.T("settings.video.scaleMode"), ui.GlyphExpand, lw, []settingsOption{
			{Value: "fit", Label: g.host.T("settings.video.scaleFit")},
			{Value: "fill", Label: g.host.T("settings.video.scaleFill")},
			{Value: "stretch", Label: g.host.T("settings.video.scaleStretch")},
			{Value: "expand", Label: g.host.T("settings.video.scaleExpand")},
		}, s.Display.ScaleMode, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Display.ScaleMode = v })
		}),
		settingsDivider(),
		settingsChoiceRow("settings-video-quality", g.host.T("settings.video.quality"), ui.GlyphSpark, lw, []settingsOption{
			{Value: "auto", Label: g.host.T("settings.video.qualityAuto")},
			{Value: "low", Label: g.host.T("settings.video.qualityLow")},
			{Value: "medium", Label: g.host.T("settings.video.qualityMedium")},
			{Value: "high", Label: g.host.T("settings.video.qualityHigh")},
		}, quality, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Display.Quality = v })
		}),
		g.settingsToggleRow("settings-video-integer-scale", g.host.T("settings.video.integerScale"), ui.GlyphGrid, s.Display.IntegerScale, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Display.IntegerScale = v })
		}),
		settingsChoiceRow("settings-video-framecap", g.host.T("settings.video.frameCap"), ui.GlyphClock, lw, []settingsOption{
			{Value: "0", Label: g.host.T("settings.video.uncapped")},
			{Value: "30", Label: "30"},
			{Value: "60", Label: "60"},
			{Value: "120", Label: "120"},
		}, strconv.Itoa(s.Display.FrameCap), func(v string) {
			n, _ := strconv.Atoi(v)
			g.changeSettings(func(s *save.Settings) { s.Display.FrameCap = n })
		}),
	}
}

func (g *Controller) settingsControlsTab(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	lw := g.settingsLabelWidth(compact)
	nodes := []core.Node{settingsHint(g.host.T("settings.controls.hint"))}
	actions := g.settingsActions()
	capturing := ""
	if g.Menu != nil {
		capturing = g.Menu.CapturingAction()
	}
	for _, action := range actions {
		nodes = append(nodes, g.settingsBindingRow(action, s, capturing, lw))
	}
	nodes = append(nodes, core.View{
		TestID: "settings-controls-reset-row",
		Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 10},
		Children: []core.Node{
			settingsHint(g.host.T("settings.controls.bindingHint")),
			base.Button{
				TestID:    "settings-reset-controls",
				LabelFunc: func() string { return g.host.T("settings.controls.reset") },
				OnPress: func(core.PressEvent) {
					if g.Menu != nil {
						g.Menu.ResetControls()
					}
					g.Bump()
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
					BorderColor:    core.RGBA(ui.SettingChipBorder, 0.72),
					CornerRadius:   8,
					Hover:          &core.Style{Background: core.RGB(0xfff8e9)},
					Active:         &core.Style{Opacity: core.Alpha(0.78)},
				},
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
				Children: []core.Node{
					ui.GlyphReset.Icon(15, ui.SettingInk),
					core.Text{ContentFunc: func() string { return g.host.T("settings.controls.reset") }, Style: core.Style{Color: core.RGB(ui.SettingInk), FontSize: 11, FontWeight: core.FontWeightMedium}},
				},
			},
		},
	})
	nodes = append(nodes, settingsDivider())
	nodes = append(nodes,
		settingsSlider(cx, settingsSliderConfig{ID: "mouse-sensitivity", Label: g.host.T("settings.controls.mouse"), Glyph: ui.GlyphMouse, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.MouseSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.MouseSensitivity = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "stick-sensitivity", Label: g.host.T("settings.controls.stick"), Glyph: ui.GlyphBalance, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.StickSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.StickSensitivity = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "touch-sensitivity", Label: g.host.T("settings.controls.touch"), Glyph: ui.GlyphExpand, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.TouchSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.TouchSensitivity = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "gyro-sensitivity", Label: g.host.T("settings.controls.gyro"), Glyph: ui.GlyphGlobe, LabelWidth: lw, Min: save.MinLookSensitivity, Max: save.MaxLookSensitivity, Value: s.Controls.GyroSensitivity, Format: func(v float64) string { return fmt.Sprintf("%.2f×", v) }, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.GyroSensitivity = v })
		}}),
		g.settingsToggleRow("settings-controls-invert-x", g.host.T("settings.controls.invertX"), ui.GlyphBalance, s.Controls.InvertX, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Controls.InvertX = v })
		}),
		g.settingsToggleRow("settings-controls-invert-y", g.host.T("settings.controls.invertY"), ui.GlyphBalance, s.Controls.InvertY, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Controls.InvertY = v })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "dead-zone", Label: g.host.T("settings.controls.deadZone"), Glyph: ui.GlyphGrid, LabelWidth: lw, Min: 0, Max: save.MaxStickDeadZone, Value: s.Controls.StickDeadZone, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.StickDeadZone = v })
		}}),
		settingsSlider(cx, settingsSliderConfig{ID: "vibration", Label: g.host.T("settings.controls.vibration"), Glyph: ui.GlyphWave, LabelWidth: lw, Min: 0, Max: 1, Value: s.Controls.Vibration, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Controls.Vibration = v })
		}}),
	)
	return nodes
}

func (g *Controller) settingsBindingRow(action gameui.SettingsAction, s save.Settings, capturing string, labelWidth core.Points) core.Node {
	labelKey := "settings.controls.action." + action.Name
	label := g.host.T(labelKey)
	if strings.HasPrefix(label, "settings.controls.action.") {
		label = action.Label
	}
	isCapturing := capturing == action.Name
	var rightChildren []core.Node
	if isCapturing {
		rightChildren = append(rightChildren, core.View{
			Style: core.Style{
				Padding:      core.Symmetric(5, 10),
				Background:   core.RGB(ui.SettingGold),
				BorderWidth:  1.5,
				BorderColor:  core.RGB(0xffeab7),
				CornerRadius: 8,
			},
			Children: []core.Node{core.Text{Content: g.host.T("settings.controls.capture"), Style: core.Style{Color: core.RGB(0x344016), FontSize: 11, FontWeight: core.FontWeightMedium}}},
		})
	} else {
		tokens := settingsBindingTokens(s.Bindings[action.Name])
		if len(tokens) == 0 {
			rightChildren = append(rightChildren, core.Text{Content: g.host.T("settings.controls.unbound"), Style: core.Style{Color: core.RGBA(ui.SettingInk, 0.72), FontSize: 12, FontStyle: core.FontStyleItalic}})
		} else {
			for _, token := range tokens {
				rightChildren = append(rightChildren, core.View{
					Style: core.Style{
						Padding:      core.Symmetric(4, 9),
						Background:   core.RGB(ui.SettingChip),
						BorderWidth:  1,
						BorderColor:  core.RGBA(ui.SettingChipBorder, 0.72),
						CornerRadius: 7,
					},
					Children: []core.Node{core.Text{Content: token, Style: core.Style{Color: core.RGB(ui.SettingInk), FontSize: 12, FontWeight: core.FontWeightMedium}}},
				})
			}
		}
	}
	left := settingsLabelNode(label, labelWidth, ui.GlyphMouse)
	btn := base.Button{
		TestID:    "settings-binding-" + action.Name,
		LabelFunc: func() string { return label },
		OnPress: func(core.PressEvent) {
			if g.Menu != nil {
				g.Menu.BeginCapture(action.Name)
				g.Status = ""
			}
			g.Bump()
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

func (g *Controller) settingsLanguageTab(s save.Settings, compact bool) []core.Node {
	_ = compact
	locales := []struct {
		value string
		label string
	}{
		{"", g.host.T("settings.language.system")},
		{"zh-Hans", "简体中文"},
		{"en", "English"},
	}
	selected := s.Locale
	nodes := []core.Node{settingsHint(g.host.T("settings.language.hint")), settingsDivider()}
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
			BorderColor:  core.RGBA(ui.SettingChipBorder, 0.45),
			CornerRadius: 10,
			Hover:        &core.Style{Background: core.RGBA(0xf6f1e2, 0.68)},
			Active:       &core.Style{Opacity: core.Alpha(0.8)},
		}
		fg := uint32(ui.SettingInk)
		if active {
			st.Background = core.RGB(ui.SettingChip)
			st.Gradients = []core.Gradient{core.LinearGradient(170, core.RGBA(0xfbf6e9, 0.98), core.RGBA(0xe9e5d4, 0.98))}
			st.BorderColor = core.RGB(ui.SettingGold)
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
			ui.GlyphGlobe.Icon(19, ui.SettingInkSoft),
			core.Text{Content: label, Style: core.Style{Color: core.RGB(fg), FontSize: 14, FontWeight: core.FontWeightMedium, FlexGrow: 1}},
		}
		if active {
			rowChildren = append(rowChildren, core.Text{Content: "✓", Style: core.Style{Color: core.RGB(ui.SettingInk), FontSize: 15, FontWeight: core.FontWeightBold}})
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

func (g *Controller) settingsAccessibilityTab(cx *core.Scope, s save.Settings, compact bool) []core.Node {
	lw := g.settingsLabelWidth(compact)
	a := s.Accessibility
	caption := a.Caption
	sizeValue := save.NormalizeCaptionSize(caption.Size)
	bgValue := save.NormalizeCaptionBackground(caption.Background)
	textValue := save.NormalizeCaptionTextColor(caption.TextColor)
	cbValue := save.NormalizeColorBlindMode(a.ColorBlindMode)
	return []core.Node{
		settingsSectionTitle(g.host.T("settings.a11y.captions")),
		g.settingsToggleRow("settings-a11y-captions", g.host.T("settings.a11y.captions"), ui.GlyphCaptions, a.Captions, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetCaptions(v) })
		}),
		g.settingsToggleRow("settings-a11y-dialogue", g.host.T("settings.a11y.dialogue"), ui.GlyphChat, caption.Dialogue, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.SetDialogue(v) })
		}),
		g.settingsToggleRow("settings-a11y-chatter", g.host.T("settings.a11y.chatter"), ui.GlyphChat, caption.Chatter, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.Chatter = v })
		}),
		g.settingsToggleRow("settings-a11y-sfx", g.host.T("settings.a11y.sfx"), ui.GlyphWave, a.EffectiveSoundCaptions(), lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetSoundCaptions(v) })
		}),
		settingsDivider(),
		settingsSectionTitle(g.host.T("settings.a11y.captionStyle")),
		settingsChoiceRow("settings-a11y-size", g.host.T("settings.a11y.size"), ui.GlyphExpand, lw, []settingsOption{
			{Value: save.CaptionSizeSmall, Label: g.host.T("settings.a11y.sizeSmall")},
			{Value: save.CaptionSizeMedium, Label: g.host.T("settings.a11y.sizeMedium")},
			{Value: save.CaptionSizeLarge, Label: g.host.T("settings.a11y.sizeLarge")},
			{Value: save.CaptionSizeXLarge, Label: g.host.T("settings.a11y.sizeXLarge")},
		}, sizeValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.Size = save.NormalizeCaptionSize(v) })
		}),
		settingsChoiceRow("settings-a11y-bg", g.host.T("settings.a11y.background"), ui.GlyphMonitor, lw, []settingsOption{
			{Value: save.CaptionBackgroundBlack, Label: g.host.T("settings.a11y.bgBlack")},
			{Value: save.CaptionBackgroundGray, Label: g.host.T("settings.a11y.bgGray")},
			{Value: save.CaptionBackgroundBlue, Label: g.host.T("settings.a11y.bgBlue")},
			{Value: save.CaptionBackgroundWhite, Label: g.host.T("settings.a11y.bgWhite")},
		}, bgValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.Background = save.NormalizeCaptionBackground(v) })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "caption-opacity", Label: g.host.T("settings.a11y.opacity"), Glyph: ui.GlyphMonitor, LabelWidth: lw, Min: 0, Max: 1, Value: caption.BackgroundOpacity, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.Caption.SetBackgroundOpacity(v) })
		}}),
		settingsChoiceRow("settings-a11y-text-color", g.host.T("settings.a11y.textColor"), ui.GlyphCaptions, lw, []settingsOption{
			{Value: save.CaptionTextWhite, Label: g.host.T("settings.a11y.textWhite")},
			{Value: save.CaptionTextYellow, Label: g.host.T("settings.a11y.textYellow")},
			{Value: save.CaptionTextCyan, Label: g.host.T("settings.a11y.textCyan")},
			{Value: save.CaptionTextGreen, Label: g.host.T("settings.a11y.textGreen")},
			{Value: save.CaptionTextBlack, Label: g.host.T("settings.a11y.textBlack")},
		}, textValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.TextColor = save.NormalizeCaptionTextColor(v) })
		}),
		g.settingsToggleRow("settings-a11y-speaker-colors", g.host.T("settings.a11y.speakerColors"), ui.GlyphChat, caption.SpeakerColors, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.Caption.SetSpeakerColors(v) })
		}),
		settingsDivider(),
		settingsSectionTitle(g.host.T("settings.a11y.displayAssist")),
		settingsSlider(cx, settingsSliderConfig{ID: "text-scale", Label: g.host.T("settings.a11y.textScale"), Glyph: ui.GlyphExpand, LabelWidth: lw, Min: save.MinCaptionScale, Max: save.MaxCaptionScale, Value: a.CaptionScale, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.SetCaptionScale(v) })
		}}),
		g.settingsToggleRow("settings-a11y-high-contrast", g.host.T("settings.a11y.highContrast"), ui.GlyphMonitor, a.HighContrast, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetHighContrast(v) })
		}),
		g.settingsToggleRow("settings-a11y-reduce-motion", g.host.T("settings.a11y.reduceMotion"), ui.GlyphHeart, a.ReduceMotion, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.SetReduceMotion(v) })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "screen-shake", Label: g.host.T("settings.a11y.screenShake"), Glyph: ui.GlyphWave, LabelWidth: lw, Min: 0, Max: 1, Value: a.ScreenShake, Format: pctText, OnCommit: func(v float64) {
			g.commitSettings(func(s *save.Settings) { s.Accessibility.ScreenShake = v })
		}}),
		g.settingsToggleRow("settings-a11y-reduce-flashes", g.host.T("settings.a11y.reduceFlashes"), ui.GlyphSpark, a.ReduceFlashes, lw, func(v bool) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.ReduceFlashes = v })
		}),
		settingsChoiceRow("settings-a11y-colorblind", g.host.T("settings.a11y.colorBlind"), ui.GlyphGlobe, lw, []settingsOption{
			{Value: "none", Label: g.host.T("settings.a11y.colorBlindNone")},
			{Value: "protanopia", Label: g.host.T("settings.a11y.colorBlindProtanopia")},
			{Value: "deuteranopia", Label: g.host.T("settings.a11y.colorBlindDeuteranopia")},
			{Value: "tritanopia", Label: g.host.T("settings.a11y.colorBlindTritanopia")},
		}, cbValue, func(v string) {
			g.changeSettings(func(s *save.Settings) { s.Accessibility.ColorBlindMode = save.NormalizeColorBlindMode(v) })
		}),
		settingsSlider(cx, settingsSliderConfig{ID: "colorblind-severity", Label: g.host.T("settings.a11y.colorBlindSeverity"), Glyph: ui.GlyphSpark, LabelWidth: lw, Min: 0, Max: 1, Value: a.EffectiveColorBlindSeverity(), Format: pctText, OnCommit: func(v float64) {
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

func (g *Controller) settingsOtherTab(s save.Settings, compact bool) []core.Node {
	_ = s
	_ = compact
	infoRow := func(labelKey, valueKey, value string) core.Node {
		return core.View{
			Style: row(10),
			Children: []core.Node{
				core.Text{Content: g.host.T(labelKey), Style: core.Style{Color: core.RGB(ui.SettingLabel), FontSize: 13, FontWeight: core.FontWeightMedium, Width: core.Pt(120)}},
				core.View{Style: core.Style{FlexGrow: 1, Direction: core.Row, JustifyContent: core.JustifyEnd}, Children: []core.Node{core.Text{
					TestID:  valueKey,
					Content: value,
					Style:   core.Style{Color: core.RGB(ui.SettingChip), FontSize: 13, FontWeight: core.FontWeightMedium},
				}}},
			},
		}
	}
	world := g.host.T("settings.other.noWorld")
	if g.host.IsGameMode() {
		if name := g.host.DisplayWorldName(g.host.WorldName().Normalized()); name != "" {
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
			infoRow("settings.other.version", "settings-about-version", g.host.Version()),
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
				core.Text{Content: g.host.T("settings.reset"), Style: core.Style{Color: core.RGB(ui.SettingLabel), FontSize: 13, FontWeight: core.FontWeightMedium}},
				settingsHint(g.host.T("settings.resetHint")),
			}},
			base.Button{
				TestID:    "settings-reset",
				LabelFunc: func() string { return g.host.T("settings.reset") },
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
					BorderColor:    core.RGBA(ui.SettingChipBorder, 0.75),
					CornerRadius:   8,
					Hover:          &core.Style{Background: core.RGB(0xfff8e9)},
					Active:         &core.Style{Opacity: core.Alpha(0.78)},
				},
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
				Children: []core.Node{
					ui.GlyphReset.Icon(15, ui.SettingInk),
					core.Text{ContentFunc: func() string { return g.host.T("settings.reset") }, Style: core.Style{Color: core.RGB(ui.SettingInk), FontSize: 12, FontWeight: core.FontWeightMedium}},
				},
			},
		},
	}
	nodes := make([]core.Node, 0, 7)
	if options := g.host.ThemeOptions(); len(options) > 1 {
		rows := make([]settingsOption, 0, len(options))
		for _, o := range options {
			rows = append(rows, settingsOption{Value: o.Value, Label: o.Label, Accent: o.Accent})
		}
		nodes = append(nodes,
			settingsSectionTitle(g.host.T("settings.theme")),
			settingsChoiceRow("settings-theme", g.host.T("settings.theme"), ui.GlyphSpark, g.settingsLabelWidth(compact), rows, g.host.ThemeID(), func(v string) {
				if g.host.SwitchTheme(v) {
					g.Bump()
				}
			}),
			settingsHint(g.host.T("settings.theme.hint")),
			settingsDivider(),
		)
	}
	nodes = append(nodes,
		settingsSectionTitle(g.host.T("settings.other.gameInfo")),
		gameInfo,
		settingsDivider(),
		resetBox,
	)
	return nodes
}
