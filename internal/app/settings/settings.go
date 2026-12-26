package settings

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
	{Name: ActionRegenerate, Label: "Random Map", Group: "map"},
	{Name: ActionResetCamera, Label: "Reset Camera", Group: "map"},
	{Name: ActionHud, Label: "Toggle HUD", Group: "map"},
	{Name: ActionSettings, Label: "Settings", Group: "system"},
}

func (g *Controller) settingsActions() []gameui.SettingsAction {
	out := slices.Clone(rebindable)
	zh := valleyLocale(g.currentLocale()) == "zh-Hans"
	for i := range out {
		if zh {
			if label, ok := actionLabelsZH[out[i].Name]; ok {
				out[i].Label = label
			}
		}
		out[i].Defaults = nil
		for _, in := range g.host.Actions().Bindings(out[i].Name) {
			if tok := gameui.FormatBindingToken(in); tok != "" {
				out[i].Defaults = append(out[i].Defaults, tok)
			}
		}
	}
	return out
}

// actionLabelsZH localizes the rebindable action names shown in the Controls tab.
var actionLabelsZH = map[string]string{
	ActionRegenerate:  "随机山谷",
	ActionResetCamera: "重置视角",
	ActionHud:         "切换界面",
	ActionSettings:    "设置",
}

func (g *Controller) defaultSettings(actions []gameui.SettingsAction) save.Settings {
	s := save.DefaultSettings()
	s.Bindings = make(map[string][]string, len(actions))
	for _, a := range actions {
		s.Bindings[a.Name] = slices.Clone(a.Defaults)
	}
	return s
}

func (g *Controller) settingsTargets() save.SettingsTargets {
	return save.SettingsTargets{
		ApplyDisplay: func(d save.DisplaySettings) error {
			if err := g.Video.Apply(d); err != nil {
				return err
			}
			if err := g.host.Quality().SetSetting(d.Quality); err != nil {
				return err
			}
			log.Printf("settings applied: display fullscreen=%v quality=%s scale=%s framecap=%d", d.Fullscreen, d.Quality, d.ScaleMode, d.FrameCap)
			return nil
		},
		ApplyBindings: func(b map[string][]string) error {
			gameui.ApplyBindingsToActions(g.host.Actions(), b, true)
			log.Printf("settings applied: key bindings (%d actions)", len(b))
			return nil
		},
		ApplyLocale: func(tag string) error {
			if tag == "" {
				tag = g.cx.Env().Locale()
			}
			g.host.LocaleSignal().Set(valleyLocale(tag))
			if g.Menu != nil {
				g.Menu.SetText(g.settingsText())
			}
			log.Printf("settings applied: locale=%s", valleyLocale(tag))
			return nil
		},
		ApplyAccessibility: func(a save.AccessibilitySettings) error {
			if err := g.Assist.ApplySettings(a); err != nil {
				return err
			}
			log.Printf("settings applied: accessibility captions=%v highcontrast=%v reducemotion=%v textscale=%.2f", a.Captions, a.HighContrast, a.ReduceMotion, a.CaptionScale)
			return nil
		},
	}
}

func (g *Controller) Init(cx *core.Scope) {
	g.cx = cx
	g.Store = save.NewStorageSettingsStore(cx.Storage(), settingsKey)
	g.Assist = a11y.NewAssistFromSettings(cx, g.Store)
	g.Captions = a11y.NewCaptionTrack(cx)
	g.OpenSignal = core.NewSignal(cx, false)
	g.Tick = core.NewSignal(cx, uint64(0))
	g.Video = &screen.Video{
		Loop:             g.host.Loop(),
		NativeWindowSize: core.Size{Width: g.host.WindowWidth(), Height: g.host.WindowHeight()},
		OnWindowChanged: func(d save.DisplaySettings) {
			s := g.Menu.Settings()
			s.Display.Fullscreen = d.Fullscreen
			g.Menu.SetSettings(s)
			g.Bump()
		},
	}
	g.Video.Run(cx)

	defaults := g.defaultSettings(g.settingsActions())
	g.buildSettingsMenu(cx)
	if g.Store.Exists() {
		_ = save.Apply(g.Menu.Settings(), g.settingsTargets())
	}

	g.FirstLaunch = gameui.NewFirstLaunchSettings(gameui.FirstLaunchSettingsConfig{
		Store:   g.Store,
		Initial: &defaults,
		OnMoreOptions: func() {
			if g.CompleteFirstLaunch() {
				g.OpenTab(TabAccessibility)
			}
		},
		OnComplete: func(s save.Settings) error {
			next := g.Menu.Settings()
			next.Accessibility = s.Accessibility
			if !next.Accessibility.Caption.SoundsSet && !next.Accessibility.SFXCaptions {
				next.Accessibility.SFXCaptions = true
			}
			gameui.SetFirstLaunchComplete(&next, true)
			if err := g.Store.Save(next); err != nil {
				return err
			}
			g.Menu.SetSettings(next)
			if err := g.Assist.ApplySettings(next.Accessibility); err != nil {
				return err
			}
			g.FirstLaunchOpen.Set(false)
			return nil
		},
	})
	g.FirstLaunchOpen = core.NewSignal(cx, g.FirstLaunch.Required())
	g.watchSettingsKeys(cx)
}

func (g *Controller) watchSettingsKeys(cx *core.Scope) {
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
				if g.OpenSignal.GetUntracked() && g.HandleSettingsKey(k) {
					g.Bump()
				}
			}
		})
	})
}

func (g *Controller) CompleteFirstLaunch() bool {
	if err := g.FirstLaunch.Complete(); err != nil {
		return false
	}
	g.host.Actions().Reset()
	log.Printf("first launch complete")
	return true
}

func (g *Controller) Bump() { g.Tick.Update(func(n uint64) uint64 { return n + 1 }) }

// buildSettingsMenu constructs the shared settings menu dressed in the paper
// theme, with option lists localized for the active locale. It is called once at
// startup and again when the modal is reopened after a language change.
func (g *Controller) buildSettingsMenu(cx *core.Scope) {
	actions := g.settingsActions()
	defaults := g.defaultSettings(actions)
	loc := valleyLocale(g.currentLocale())
	buses, scale, qual, blind, capSize, capBg, capText, res := localizedSettingsOptions(loc)
	g.Menu = gameui.NewSettingsMenu(gameui.SettingsMenuConfig{
		Store:    g.Store,
		Targets:  g.settingsTargets(),
		Video:    g.Video,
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
		OnBack:             g.Close,
		OnReset:            func(save.Settings) { log.Printf("settings reset to defaults") },
	})
	g.Menu.SetText(g.settingsText())
	g.BuiltLocale = loc
	g.styleSettingsChromeOnce()
}

// settingsText localizes the high-level menu chrome while leaving longer
// detail labels to the NSGo defaults.
func (g *Controller) settingsText() gameui.SettingsText {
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

func (g *Controller) currentLocale() string {
	if g.host.LocaleSignal() == nil {
		return "en"
	}
	return g.host.LocaleSignal().Get()
}

// settingsHomeButton returns to the title screen from any settings tab. It
// flushes the current session first, so Continue still offers the valley that
// was left behind while New Game/Sandbox can start over from the title menu.
func (g *Controller) settingsHomeButton() core.Node {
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
		if g.host.LocaleSignal() != nil {
			_ = g.host.LocaleSignal().Get()
		}
		return g.host.T("settings.home")
	}
	return base.Button{
		TestID:    "settings-home",
		LabelFunc: label,
		OnPress: func(core.PressEvent) {
			g.Close()
			g.host.FlushSave()
			g.host.ReturnToTitle()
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

func (g *Controller) CaptionsView(cx *core.Scope) core.Node {
	return core.View{
		PointerEvents: core.PointerEventsNone,
		Style:         core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(24), AlignItems: core.AlignCenter, PaddingEnv: core.EnvAll(core.EnvSafeArea)},
		Children:      []core.Node{a11y.CaptionsView(cx, g.Captions, a11y.CaptionStyle{Assist: g.Assist, MaxWidth: 300})},
	}
}
