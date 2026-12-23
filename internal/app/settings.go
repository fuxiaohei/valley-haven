package app

import (
	"log"
	"slices"

	"github.com/nsgo-dev/nsgo-game/pkg/a11y"
	"github.com/nsgo-dev/nsgo-game/pkg/gameui"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/ui"
)

// settingsKey is where the player's settings live in the app's storage.
const settingsKey = "valleyhaven.settings"

var rebindable = []gameui.SettingsAction{
	{Name: actionRegenerate, Label: "Random Map", Group: "map"},
	{Name: actionResetCamera, Label: "Reset Camera", Group: "map"},
	{Name: actionHud, Label: "Toggle HUD", Group: "map"},
	{Name: actionSettings, Label: "Settings", Group: "system"},
}

func (g *valleyApp) settingsActions() []gameui.SettingsAction {
	out := slices.Clone(rebindable)
	zh := valleyLocale(g.currentLocale()) == "zh-Hans"
	for i := range out {
		if zh {
			if label, ok := actionLabelsZH[out[i].Name]; ok {
				out[i].Label = label
			}
		}
		out[i].Defaults = nil
		for _, in := range g.actions.Bindings(out[i].Name) {
			if tok := gameui.FormatBindingToken(in); tok != "" {
				out[i].Defaults = append(out[i].Defaults, tok)
			}
		}
	}
	return out
}

// actionLabelsZH localizes the rebindable action names shown in the Controls tab.
var actionLabelsZH = map[string]string{
	actionRegenerate:  "随机山谷",
	actionResetCamera: "重置视角",
	actionHud:         "切换界面",
	actionSettings:    "设置",
}

func (g *valleyApp) defaultSettings(actions []gameui.SettingsAction) save.Settings {
	s := save.DefaultSettings()
	s.Bindings = make(map[string][]string, len(actions))
	for _, a := range actions {
		s.Bindings[a.Name] = slices.Clone(a.Defaults)
	}
	return s
}

func (g *valleyApp) settingsTargets() save.SettingsTargets {
	return save.SettingsTargets{
		ApplyDisplay: func(d save.DisplaySettings) error {
			if err := g.video.Apply(d); err != nil {
				return err
			}
			if err := g.quality.SetSetting(d.Quality); err != nil {
				return err
			}
			log.Printf("settings applied: display fullscreen=%v quality=%s scale=%s framecap=%d", d.Fullscreen, d.Quality, d.ScaleMode, d.FrameCap)
			return nil
		},
		ApplyBindings: func(b map[string][]string) error {
			gameui.ApplyBindingsToActions(g.actions, b, true)
			log.Printf("settings applied: key bindings (%d actions)", len(b))
			return nil
		},
		ApplyLocale: func(tag string) error {
			if tag == "" {
				tag = g.cx.Env().Locale()
			}
			g.locale.Set(valleyLocale(tag))
			if g.settingsMenu != nil {
				g.settingsMenu.SetText(g.settingsText())
			}
			log.Printf("settings applied: locale=%s", valleyLocale(tag))
			return nil
		},
		ApplyAccessibility: func(a save.AccessibilitySettings) error {
			if err := g.assist.ApplySettings(a); err != nil {
				return err
			}
			log.Printf("settings applied: accessibility captions=%v highcontrast=%v reducemotion=%v textscale=%.2f", a.Captions, a.HighContrast, a.ReduceMotion, a.CaptionScale)
			return nil
		},
	}
}

func (g *valleyApp) initSettings(cx *core.Scope) {
	g.settingsStore = save.NewStorageSettingsStore(cx.Storage(), settingsKey)
	g.assist = a11y.NewAssistFromSettings(cx, g.settingsStore)
	g.captions = a11y.NewCaptionTrack(cx)
	g.settingsOpen = core.NewSignal(cx, false)
	g.settingsTick = core.NewSignal(cx, uint64(0))
	g.video = &screen.Video{
		Loop:             g.loop,
		NativeWindowSize: core.Size{Width: g.cfg.WindowWidth, Height: g.cfg.WindowHeight},
		OnWindowChanged: func(d save.DisplaySettings) {
			s := g.settingsMenu.Settings()
			s.Display.Fullscreen = d.Fullscreen
			g.settingsMenu.SetSettings(s)
			g.bumpSettings()
		},
	}
	g.video.Run(cx)

	defaults := g.defaultSettings(g.settingsActions())
	g.buildSettingsMenu(cx)
	if g.settingsStore.Exists() {
		_ = save.Apply(g.settingsMenu.Settings(), g.settingsTargets())
	}

	g.firstLaunch = gameui.NewFirstLaunchSettings(gameui.FirstLaunchSettingsConfig{
		Store:   g.settingsStore,
		Initial: &defaults,
		OnMoreOptions: func() {
			if g.completeFirstLaunch() {
				g.openSettingsTab(gameui.SettingsTabAccessibility)
			}
		},
		OnComplete: func(s save.Settings) error {
			next := g.settingsMenu.Settings()
			next.Accessibility = s.Accessibility
			if !next.Accessibility.Caption.SoundsSet && !next.Accessibility.SFXCaptions {
				next.Accessibility.SFXCaptions = true
			}
			gameui.SetFirstLaunchComplete(&next, true)
			if err := g.settingsStore.Save(next); err != nil {
				return err
			}
			g.settingsMenu.SetSettings(next)
			if err := g.assist.ApplySettings(next.Accessibility); err != nil {
				return err
			}
			g.firstLaunchOpen.Set(false)
			return nil
		},
	})
	g.firstLaunchOpen = core.NewSignal(cx, g.firstLaunch.Required())
	g.watchSettingsKeys(cx)
}

func (g *valleyApp) watchSettingsKeys(cx *core.Scope) {
	var held []string
	cx.Effect(func() {
		keys := core.KeysDown(cx)
		cx.Untrack(func() {
			pressed := make([]string, 0, len(keys))
			for _, k := range keys {
				if !slices.Contains(held, k) {
					pressed = append(pressed, k)
				}
			}
			held = slices.Clone(keys)
			for _, k := range pressed {
				if g.settingsOpen.GetUntracked() && g.settingsMenu.OnKeyDown(core.KeyEvent{Key: k}) {
					g.bumpSettings()
				}
			}
		})
	})
}

func (g *valleyApp) completeFirstLaunch() bool {
	if err := g.firstLaunch.Complete(); err != nil {
		return false
	}
	g.actions.Reset()
	log.Printf("first launch complete")
	return true
}

func (g *valleyApp) openSettings() { g.openSettingsTab(g.settingsMenu.Tab()) }

func (g *valleyApp) openSettingsTab(tab gameui.SettingsTab) {
	if g.settingsOpen.GetUntracked() {
		return
	}
	g.clearUIHover()
	if valleyLocale(g.currentLocale()) != g.settingsBuiltLocale {
		g.buildSettingsMenu(g.cx)
	}
	pads := g.actions.Gamepads()
	g.actions.Reset()
	g.settingsMenu.SetText(g.settingsText())
	g.settingsMenu.SetTab(tab)
	g.settingsMenu.SyncGamepad(pads)
	g.settingsOpen.Set(true)
	g.bumpSettings()
	log.Printf("settings opened: tab=%s", tab.String())
}

func (g *valleyApp) closeSettings() {
	if !g.settingsOpen.GetUntracked() {
		return
	}
	g.clearUIHover()
	g.settingsOpen.Set(false)
	g.actions.Reset()
	log.Printf("settings closed")
}

func (g *valleyApp) bumpSettings() { g.settingsTick.Update(func(n uint64) uint64 { return n + 1 }) }

// buildSettingsMenu constructs the shared settings menu dressed in the paper
// theme, with option lists localized for the active locale. It is called once at
// startup and again when the modal is reopened after a language change.
func (g *valleyApp) buildSettingsMenu(cx *core.Scope) {
	actions := g.settingsActions()
	defaults := g.defaultSettings(actions)
	loc := valleyLocale(g.currentLocale())
	buses, scale, qual, blind, capSize, capBg, capText, res := localizedSettingsOptions(loc)
	g.settingsMenu = gameui.NewSettingsMenu(gameui.SettingsMenuConfig{
		Store:    g.settingsStore,
		Targets:  g.settingsTargets(),
		Video:    g.video,
		Env:      cx.Env(),
		Scope:    cx,
		Initial:  &defaults,
		Defaults: &defaults,
		Actions:  actions,
		Locales: []gameui.SettingsLocale{
			{Tag: ""},
			{Tag: "en", Label: "English"},
			{Tag: "zh-Hans", Label: "简体中文"},
		},
		AudioBuses:         buses,
		ScaleModes:         scale,
		QualityPresets:     qual,
		ColorBlindModes:    blind,
		CaptionSizes:       capSize,
		CaptionBackgrounds: capBg,
		CaptionTextColors:  capText,
		Resolutions:        res,
		UseDropdowns:       true,
		AutoSave:           true,
		Theme:              valleySettingsTheme(),
		OnBack:             g.closeSettings,
		OnReset:            func(save.Settings) { log.Printf("settings reset to defaults") },
	})
	g.settingsMenu.SetText(g.settingsText())
	g.settingsBuiltLocale = loc
	g.styleSettingsChromeOnce()
}

// settingsText localizes the high-level menu chrome while leaving longer
// detail labels to the NSGo defaults.
func (g *valleyApp) settingsText() gameui.SettingsText {
	if valleyLocale(g.currentLocale()) != "zh-Hans" {
		return gameui.SettingsText{}
	}
	return gameui.SettingsText{
		Title:                 "设置",
		TabAudio:              "音频",
		TabVideo:              "画面",
		TabControls:           "操作",
		TabLanguage:           "语言",
		TabAccessibility:      "辅助功能",
		MuteAll:               "全部静音",
		MasterVolume:          "主音量",
		MonoAudio:             "单声道",
		MonoOn:                "开",
		MonoOff:               "关",
		Balance:               "左右平衡",
		BalanceLeft:           "左",
		BalanceCenter:         "居中",
		BalanceRight:          "右",
		WindowMode:            "窗口模式",
		Windowed:              "窗口",
		Fullscreen:            "全屏",
		Resolution:            "分辨率",
		ScaleMode:             "缩放模式",
		IntegerScale:          "整数缩放",
		QualityPreset:         "画质",
		FrameCap:              "帧率上限",
		Uncapped:              "不限",
		ControlsHint:          "选择动作后按下按键或手柄按钮重新绑定。",
		CapturePrompt:         "请按键或按钮…",
		ConflictStatus:        "与 %s 冲突",
		Unbound:               "未绑定",
		ResetControls:         "恢复默认按键",
		ActionToggle:          "按住切换",
		ActionMash:            "按住连按",
		MinPressTime:          "最短按下时间",
		AcceptDelay:           "确认延迟",
		AssistOff:             "关闭",
		MouseSensitivity:      "鼠标灵敏度",
		StickSensitivity:      "摇杆灵敏度",
		TouchSensitivity:      "触控灵敏度",
		GyroSensitivity:       "陀螺仪灵敏度",
		InvertX:               "反转 X 轴",
		InvertY:               "反转 Y 轴",
		StickDeadZone:         "摇杆死区",
		TriggerThreshold:      "扳机阈值",
		Vibration:             "震动",
		FieldOfView:           "视野范围",
		CameraBob:             "镜头晃动",
		CameraSway:            "镜头摇摆",
		MotionBlur:            "动态模糊",
		LanguageHint:          "选择显示语言",
		SystemDefault:         "跟随系统",
		CaptionsSection:       "字幕",
		AssistSection:         "显示与辅助",
		Subtitles:             "显示字幕",
		DialogueCaptions:      "对话字幕",
		ChatterCaptions:       "背景闲聊字幕",
		SFXCaptions:           "音效字幕",
		CaptionSize:           "字幕大小",
		CaptionBackground:     "字幕背景",
		CaptionOpacity:        "背景不透明度",
		CaptionTextColor:      "字幕文字颜色",
		SpeakerColors:         "说话人颜色",
		CaptionsOffPreview:    "字幕已关闭",
		PreviewLight:          "浅色",
		PreviewDark:           "深色",
		PreviewSpeaker:        "向导",
		PreviewQualifier:      "无线电",
		PreviewDialogue:       "注意前方桥面！",
		PreviewChatterSpeaker: "侦察兵",
		PreviewChatter:        "你听到了吗？",
		PreviewSFX:            "风声呼啸",
		TextScale:             "文字缩放",
		HighContrast:          "高对比度",
		ReduceMotion:          "减少动态效果",
		ScreenShake:           "屏幕震动",
		ReduceFlashes:         "减少闪光",
		ColorBlind:            "色盲模式",
		ColorBlindSeverity:    "色盲强度",
		GameSpeed:             "游戏速度",
		Invincibility:         "无敌",
		AutoAim:               "自动瞄准",
		HoldToToggle:          "按住切换",
		Apply:                 "应用",
		Save:                  "保存",
		Reset:                 "重置",
		Back:                  "返回",
		SavedStatus:           "设置已保存",
		AppliedStatus:         "设置已应用",
		ResetStatus:           "已恢复默认设置",
	}
}

func (g *valleyApp) currentLocale() string {
	if g.locale == nil {
		return "en"
	}
	return g.locale.Get()
}

func (g *valleyApp) settingsView() core.Node {
	return core.Show{
		When: g.settingsOpen.Get,
		Then: func(cx *core.Scope) core.Node {
			var ref core.Ref
			focused := false
			handled := func(ok bool) {
				if ok {
					g.bumpSettings()
				}
			}
			win := cx.Env().Window()
			cardW := min(840, max(300, win.Width-64))
			cardH := min(620, max(240, win.Height-72))
			card := core.View{
				TestID:    "settings-card",
				Ref:       &ref,
				Focusable: func() bool { return true },
				Style: core.Style{
					Width:        core.Pt(cardW),
					Height:       core.Pt(cardH),
					Background:   core.RGB(ui.Paper),
					BorderWidth:  2,
					BorderColor:  core.RGB(ui.Brass),
					CornerRadius: 18,
					ShadowColor:  core.RGBA(0x0e2420, 0.36),
					ShadowOffset: core.Point{X: 0, Y: 10},
					ShadowRadius: 28,
					Overflow:     core.Visible,
				},
				OnLayout: func(core.Bounds) {
					if !focused {
						focused = true
						cx.Post(func() { ref.Focus() })
					}
				},
				OnMouseMove: func(ev core.MouseEvent) { handled(g.settingsMenu.OnPointerMove(ev.Position)) },
				OnPressDown: func(ev core.PressEvent) { handled(g.settingsMenu.OnPointerDown(ev.Position)) },
				OnPressUp:   func(ev core.PressEvent) { handled(g.settingsMenu.OnPointerUp(ev.Position)) },
				OnTouch: func(ev core.TouchEvent) {
					handled(g.settingsMenu.OnTouch(ev))
					ev.StopPropagation()
				},
				Children: []core.Node{
					core.Canvas{
						TestID: "settings-canvas",
						Label:  "Settings",
						Style:  core.Style{FlexGrow: 1},
						Draw: func(d *core.Drawing, size core.Size) {
							_ = g.frame.Get()
							_ = g.settingsTick.Get()
							g.polishSettingsChrome()
							g.settingsMenu.Draw(d, core.Bounds{Size: size})
						},
					},
					core.View{
						TestID:  "close-settings",
						NoFocus: true,
						OnPress: func(core.PressEvent) { g.closeSettings() },
						Style: core.Style{
							Position:       core.Absolute,
							Top:            core.Pt(-13),
							Right:          core.Pt(-13),
							Width:          core.Pt(34),
							Height:         core.Pt(34),
							Background:     core.RGB(ui.Paper),
							BorderWidth:    2,
							BorderColor:    core.RGB(ui.Brass),
							CornerRadius:   17,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							ShadowColor:    core.RGBA(0x0e2420, 0.28),
							ShadowOffset:   core.Point{X: 0, Y: 3},
							ShadowRadius:   6,
							Hover:          &core.Style{Background: core.RGB(ui.PaperLight)},
						},
						Children: []core.Node{ui.Close.Icon(16)},
					},
					g.settingsHomeButton(),
				},
			}
			return core.View{
				TestID: "settings-menu",
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(0),
					Right:          core.Pt(0),
					Bottom:         core.Pt(0),
					Left:           core.Pt(0),
					Background:     core.RGBA(0x102a25, 0.6),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					PaddingEnv:     core.EnvAll(core.EnvSafeArea),
				},
				Children: []core.Node{card},
			}
		},
	}
}

// settingsHomeButton returns to the title screen from any settings tab. It
// flushes the current session first, so Continue still offers the valley that
// was left behind while New Game/Sandbox can start over from the title menu.
func (g *valleyApp) settingsHomeButton() core.Node {
	st := core.Style{
		Position:       core.Absolute,
		Top:            core.Pt(6),
		Right:          core.Pt(18),
		Height:         core.Pt(28),
		Padding:        core.Symmetric(4, 12),
		Direction:      core.Row,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Background:     core.RGB(ui.PaperLight),
		BorderWidth:    1.5,
		BorderColor:    core.RGB(ui.PanelBorder),
		CornerRadius:   9,
		Hover:          &core.Style{Background: core.RGB(ui.Track)},
		Active:         &core.Style{Opacity: core.Alpha(0.78)},
		ShadowColor:    core.RGBA(0x3a2a1b, 0.15),
		ShadowOffset:   core.Point{X: 0, Y: 2},
		ShadowRadius:   3,
	}
	label := func() string {
		if g.locale != nil {
			_ = g.locale.Get()
		}
		return g.t("settings.home")
	}
	return base.Button{
		TestID:    "settings-home",
		LabelFunc: label,
		OnPress: func(core.PressEvent) {
			g.closeSettings()
			g.flushSave()
			g.returnToTitle()
			log.Printf("settings: returned to title")
		},
		Style:   st,
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{core.Text{
			TestID:      "settings-home-label",
			ContentFunc: label,
			Style:       core.Style{Color: core.RGB(ui.Pine), FontSize: 12, FontWeight: core.FontWeightMedium},
		}},
	}
}

func (g *valleyApp) captionsView(cx *core.Scope) core.Node {
	return core.View{
		PointerEvents: core.PointerEventsNone,
		Style:         core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(24), AlignItems: core.AlignCenter, PaddingEnv: core.EnvAll(core.EnvSafeArea)},
		Children:      []core.Node{a11y.CaptionsView(cx, g.captions, a11y.CaptionStyle{Assist: g.assist, MaxWidth: 300})},
	}
}
