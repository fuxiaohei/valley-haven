// Package hud owns the in-game title bar, bottom dock, build menu/picker and
// sandbox terrain/season/help panels. It reads app state through Host.
package hud

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/app/placement"
	"valleyhaven/internal/app/settings"
	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

type Panel uint8

const (
	PanelNone Panel = iota
	PanelTerrain
	PanelSeason
	PanelWeather
	PanelHelp
)

type Host interface {
	T(string) string
	LocaleSignal() *core.Signal[string]
	DisplayWorldName(worldname.Name) string
	WorldName() worldname.Name
	IsGameMode() bool
	OnTitleScreen() bool
	Settings() *settings.Controller
	Place() *placement.Controller
	NewGameOpen() bool
	Actions() *input.Actions
	Scope() *core.Scope
	UIHover() map[string]bool
	PanelSignal() *core.Signal[Panel]
	BuildMenuSignal() *core.Signal[bool]
	HUDVisibleSignal() *core.Signal[bool]
	SeedFocusedSignal() *core.Signal[bool]
	SeedInputSignal() *core.Signal[string]
	SeedReplace() *bool
	Params() mapgen.Params
	SetParam(func(*mapgen.Params))
	Map() *mapgen.Map
	MapDuration() time.Duration
	MapTickSignal() *core.Signal[uint64]
	ParamsTickSignal() *core.Signal[uint64]
	FPSTickSignal() *core.Signal[uint64]
	FPSValue() int
	TimeTickSignal() *core.Signal[uint64]
	TimeMinute() int
	GPUStatusSignal() *core.Signal[string]
	TitleOpenSignal() *core.Signal[bool]
	ApplySeedInput()
	RandomizeSeed()
	ResetCamera()
	SchedulePreview()
	CommitSlider()
	IsTimePlaying() bool
	IsTimePlayingReactive() bool
	ToggleTimePlay()
	SetTimeMinute(int)
	BeginTimeScrub()
	EndTimeScrub()
	SwitchSeason(int)
	WeatherState() environment.WeatherState
	WeatherSelection() (environment.WeatherKind, bool)
	SetWeather(kind environment.WeatherKind, auto bool) bool
}

type Controller struct {
	host         Host
	timeBarWidth float32
	timeDrag     timeDragState
}

func NewController(host Host) *Controller { return &Controller{host: host} }

const TitleBarHeight core.Points = 48

func (h *Controller) ShowPanel(p Panel) {
	if h.host.IsGameMode() && (p == PanelSeason || p == PanelTerrain || p == PanelWeather) {
		// A regular game owns its world: seasons and terrain are fixed once the
		// valley is generated.
		return
	}
	h.CloseBuildMenu()
	if p != PanelNone && (h.host.Place().Active || h.host.Place().PaintActive) {
		h.host.Place().CancelTool()
	}
	if h.host.PanelSignal().GetUntracked() == p {
		p = PanelNone
	}
	if h.host.SeedFocusedSignal().GetUntracked() {
		h.host.SeedFocusedSignal().Set(false)
		h.host.SeedInputSignal().Set(strconv.FormatUint(h.host.Params().Seed, 10))
	}
	h.host.PanelSignal().Set(p)
}

func (h *Controller) ToggleHUD() {
	h.CloseBuildMenu()
	if h.host.HUDVisibleSignal().GetUntracked() {
		h.host.Place().CancelTool()
	}
	h.ShowPanel(PanelNone)
	h.host.HUDVisibleSignal().Update(func(v bool) bool { return !v })
	log.Printf("hud toggled: visible=%v", h.host.HUDVisibleSignal().GetUntracked())
}

func (h *Controller) OnHover(id string, over bool) {
	if over {
		h.host.UIHover()[id] = true
	} else {
		delete(h.host.UIHover(), id)
	}
}

func (h *Controller) IsUIHovered() bool { return len(h.host.UIHover()) > 0 }

// clearUIHover drops hover flags for UI that is about to be covered or
// replaced (title cards, settings modal, session switch). Without it a card
// that unmounts while the pointer is over it leaves a stale flag and blocks
// map drag, wheel and pinch input.
func (h *Controller) ClearUIHover() { clear(h.host.UIHover()) }

func row(gap core.Points) core.Style {
	return core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap}
}

func divider() core.Node {
	return core.View{Style: core.Style{Width: core.Pt(1), Height: core.Pt(21), Background: core.RGBA(ui.Mint, 0.26)}}
}

func (h *Controller) Label(key string, color uint32, size core.Points) core.Text {
	return core.Text{ContentFunc: func() string { return h.host.T(key) }, Style: core.Style{Color: core.RGB(color), FontSize: size, FontWeight: core.FontWeightNormal}}
}

func (h *Controller) LabelMedium(key string, color uint32, size core.Points) core.Text {
	t := h.Label(key, color, size)
	t.Style.FontWeight = core.FontWeightMedium
	return t
}

// The native insets can change at runtime (including when entering full
// screen). While the controls are present, keep a draggable strip behind
// them even with the HUD hidden.
func (h *Controller) TitleBar() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		e := cx.Env()
		if h.host.TitleOpenSignal().Get() {
			return core.View{}
		}
		insets := desktop.TitleBar(cx)
		launch := h.host.Settings().FirstLaunchOpen.Get()
		visible := h.host.HUDVisibleSignal().Get() && !launch
		macWindow := e.OS() == core.OSMacOS && !desktop.FullScreen(cx) && !e.Simulated()
		if !visible && insets.Top == 0 && !macWindow {
			return core.View{}
		}
		cx.Cleanup(func() {
			h.cancelTimeDrag()
			delete(h.host.UIHover(), "title-bar")
		})
		left, right := insets.Left, insets.Right
		if macWindow && left == 0 {
			left = 78 // before the host reports its first traffic-light frame
		}
		width := e.Window().Width - left - right
		st := row(10)
		st.Position = core.Absolute
		st.Top, st.Left, st.Right = core.Pt(0), core.Pt(0), core.Pt(0)
		st.Height = core.Pt(max(TitleBarHeight, insets.Top))
		st.Padding = core.Edges{Left: left + 14, Right: right + 14}
		st.Background = core.RGB(ui.Pine)
		st.ShadowColor, st.ShadowRadius, st.ShadowOffset = core.RGBA(0x16261a, 0.30), 7, core.Point{Y: 3}
		// The title bar's left side names the current valley instead of showing
		// the Valleyhaven wordmark or a mode badge. Sandbox has no formal world
		// name and falls back to its sandbox label.
		// The terrain stats are a sandbox editing readout; regular games keep
		// the title bar focused on the world name, clock and controls.
		showStats := visible && width >= 600 && !h.host.IsGameMode()
		brandSt := row(9)
		brandSt.FlexShrink = core.Shrink(1)
		brandSt.MinWidth = core.Pt(0)
		logo := core.View{
			TestID:        "brand-logo",
			PointerEvents: core.PointerEventsNone,
			Style:         core.Style{Width: core.Pt(35), Height: core.Pt(35)},
			Children:      []core.Node{ui.Valley.Icon(35)},
		}
		worldTitle := core.Text{
			TestID:        "title-bar-world-name",
			ContentFunc:   func() string { return h.WorldTitle() },
			MaxLines:      1,
			EllipsizeMode: core.EllipsizeTail,
			Style: core.Style{
				Color:      core.RGB(ui.PaperLight),
				FontSize:   16,
				FontWeight: core.FontWeightMedium,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
			},
		}
		items := []core.Node{core.View{TestID: "brand", Style: brandSt, Children: []core.Node{logo, worldTitle}}}
		space := func() core.Node { return core.View{Style: core.Style{FlexGrow: 1}} }
		items = append(items, space())
		if showStats {
			items = append(items, h.statsBar(width), space())
		}
		var controls []core.Node
		if visible {
			if width >= 230 {
				showLabels := width >= 860
				if width >= 600 {
					controls = append(controls, h.fpsStat())
				}
				// Regular games fix the season at spring and hide the season
				// picker, but still expose the clock and pause toggle.
				if !h.host.IsGameMode() {
					controls = append(controls, h.seasonTrigger(showLabels))
				}
				controls = append(controls, h.weatherIndicator())
				controls = append(controls, h.timeToggle(showLabels))
				if width >= 720 {
					barWidth := timeBarWideWidth
					if width < 760 {
						barWidth = timeBarNarrowWidth
					}
					controls = append(controls, h.timeBar(barWidth))
				}
				if !h.host.IsGameMode() {
					controls = append(controls, divider())
				}
			}
			controls = append(controls,
				h.barButton("help", "panel.help", func() { h.ShowPanel(PanelHelp) }, core.Text{Content: "?", Style: core.Style{FontSize: 19, FontWeight: core.FontWeightMedium, Color: core.RGB(ui.PaperLight)}}),
				h.barButton("open-settings", "settings", func() { h.ShowPanel(PanelNone); h.host.Settings().OpenSettings() }, ui.Gear.Icon(21)))
		} else if !launch {
			controls = append(controls, h.barButton("restore-hud", "button.showHUD", h.ToggleHUD, ui.Eye.Icon(20), h.Label("button.showHUD", ui.PaperLight, 12)))
		}
		items = append(items, core.View{TestID: "title-actions", Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff}, Style: row(6), Children: controls})
		items = append(items, core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Height: core.Pt(2), Background: core.RGB(ui.Brass)}})
		bar := ui.HoverCard("title-bar", h.OnHover, st, items...)
		bar.Desktop = core.DesktopViewProps{WindowDrag: core.WindowDragOn}
		return bar
	})
}

// hudWorldTitle is the reactive title-bar name: the current world's map name
// for a regular game, or the sandbox label when no formal world is loaded.
func (h *Controller) WorldTitle() string {
	if h.host.LocaleSignal() != nil {
		_ = h.host.LocaleSignal().Get()
	}
	if h.host.MapTickSignal() != nil {
		_ = h.host.MapTickSignal().Get()
	}
	if !h.host.IsGameMode() {
		return h.host.T("subtitle")
	}
	name := h.host.WorldName().Normalized()
	if name.IsZero() {
		name = worldname.Fallback(h.host.Params().Seed)
	}
	if text := h.host.DisplayWorldName(name); text != "" {
		return text
	}
	return h.host.T("newGame.unnamed")
}

func (h *Controller) barButton(id, key string, press func(), children ...core.Node) core.Node {
	st := row(7)
	st.Height, st.MinWidth = core.Pt(32), core.Pt(32)
	st.JustifyContent = core.JustifyCenter
	st.Padding = core.Symmetric(0, 7)
	st.CornerRadius = 9
	st.Hover = &core.Style{Background: core.RGB(ui.PineLight)}
	st.Active = &core.Style{Opacity: core.Alpha(0.75)}
	return base.Button{TestID: id, LabelFunc: func() string { return h.host.T(key) }, OnPress: func(core.PressEvent) { press() }, Style: st, Children: children}
}

func (h *Controller) statsBar(width core.Points) core.Node {
	showNames := width >= 1120
	item := func(icon ui.Badge, name string, value func() string) core.Node {
		children := []core.Node{icon.Icon(23)}
		if showNames {
			children = append(children, h.Label("stat."+name, ui.Mint, 12))
		}
		children = append(children, core.Text{TestID: "stat-" + name, ContentFunc: func() string { _ = h.host.MapTickSignal().Get(); return value() }, Style: core.Style{Color: core.RGB(ui.PaperLight), FontSize: 14, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}})
		return core.View{Style: row(5), Children: children}
	}
	gap := core.Points(12)
	if showNames {
		gap = 24
	}
	return core.View{TestID: "stats", Style: row(gap), Children: []core.Node{
		item(ui.Pines, "trees", func() string { return strconv.Itoa(h.host.Map().Stats.Trees) }),
		item(ui.Lake, "water", func() string { return fmt.Sprintf("%.0f%%", h.host.Map().Stats.WaterFraction*100) }),
		item(ui.Peaks, "peak", func() string { return fmt.Sprintf("%.0f m", h.host.Map().Stats.MaxHeight) }),
		item(ui.Wheat, "fields", func() string { return strconv.Itoa(h.host.Map().Stats.Fields) }),
	}}
}

// weatherBadge maps a canonical weather icon kind to its enamel badge.
func weatherBadge(kind environment.WeatherKind) ui.Badge {
	switch kind {
	case environment.WeatherFair:
		return ui.WeatherFair
	case environment.WeatherCloudy:
		return ui.WeatherCloudy
	case environment.WeatherOvercast:
		return ui.WeatherOvercast
	case environment.WeatherLightRain:
		return ui.WeatherLightRain
	case environment.WeatherHeavyRain:
		return ui.WeatherHeavyRain
	case environment.WeatherLightSnow:
		return ui.WeatherLightSnow
	case environment.WeatherHeavySnow:
		return ui.WeatherHeavySnow
	case environment.WeatherFog:
		return ui.WeatherFog
	default:
		return ui.Sun
	}
}

// weatherKey returns the localized string key for a weather kind.
func weatherKey(kind environment.WeatherKind) string {
	switch kind {
	case environment.WeatherFair:
		return "weather.fair"
	case environment.WeatherCloudy:
		return "weather.cloudy"
	case environment.WeatherOvercast:
		return "weather.overcast"
	case environment.WeatherLightRain:
		return "weather.lightRain"
	case environment.WeatherHeavyRain:
		return "weather.heavyRain"
	case environment.WeatherLightSnow:
		return "weather.lightSnow"
	case environment.WeatherHeavySnow:
		return "weather.heavySnow"
	case environment.WeatherFog:
		return "weather.fog"
	default:
		return "weather.clear"
	}
}

var weatherKinds = [...]environment.WeatherKind{
	environment.WeatherClear,
	environment.WeatherFair,
	environment.WeatherCloudy,
	environment.WeatherOvercast,
	environment.WeatherLightRain,
	environment.WeatherHeavyRain,
	environment.WeatherLightSnow,
	environment.WeatherHeavySnow,
	environment.WeatherFog,
}

// weatherIndicator shows the current weather icon next to the clock. Sandbox
// can open the picker; a formal game keeps it read-only (the button callback
// still refuses modification).
func (h *Controller) weatherIndicator() core.Node {
	icon := core.Dynamic(func(*core.Scope) core.Node {
		if h.host.TimeTickSignal() != nil {
			_ = h.host.TimeTickSignal().Get()
		}
		if h.host.MapTickSignal() != nil {
			_ = h.host.MapTickSignal().Get()
		}
		badge := weatherBadge(h.host.WeatherState().IconKind())
		return core.View{TestID: "weather-icon", Style: row(0), Children: []core.Node{badge.Icon(21)}}
	})
	return h.barButton("weather-button", "label.weather", func() {
		if h.host.IsGameMode() {
			return
		}
		h.ShowPanel(PanelWeather)
	}, icon)
}

// weatherOptionKinds returns the selectable weather kinds for season: snow
// kinds only appear in early/deep winter.
func weatherOptionKinds(season int) []environment.WeatherKind {
	out := make([]environment.WeatherKind, 0, len(weatherKinds))
	for _, kind := range weatherKinds {
		if environment.WeatherKindAllowed(kind, season) {
			out = append(out, kind)
		}
	}
	return out
}

// weatherPanel lists automatic weather plus the season's legal weather kinds.
// The selection applies only to the current sandbox session.
func (h *Controller) weatherPanel() core.Node {
	selected := func(kind environment.WeatherKind, auto bool) func() bool {
		return func() bool {
			if h.host.TimeTickSignal() != nil {
				_ = h.host.TimeTickSignal().Get()
			}
			if h.host.MapTickSignal() != nil {
				_ = h.host.MapTickSignal().Get()
			}
			cur, manual := h.host.WeatherSelection()
			if auto {
				return !manual
			}
			return manual && cur == kind
		}
	}
	choices := []core.Node{ui.ToggleButton(ui.ToggleButtonConfig{
		ID: "weather-auto", Label: func() string { return h.host.T("weather.auto") }, Icon: ui.Compass,
		Selected: selected(0, true),
		OnPress: func() {
			h.ShowPanel(PanelNone)
			h.host.SetWeather(0, true)
		},
	})}
	for _, kind := range weatherOptionKinds(h.displayedSeason()) {
		kind := kind
		choices = append(choices, ui.ToggleButton(ui.ToggleButtonConfig{
			ID: "weather-" + kind.String(), Label: func() string { return h.host.T(weatherKey(kind)) }, Icon: weatherBadge(kind),
			Selected: selected(kind, false),
			OnPress: func() {
				h.ShowPanel(PanelNone)
				h.host.SetWeather(kind, false)
			},
		}))
	}
	return h.popover("label.weather", choices...)
}

// fpsStat shows the current frame rate between the world stats and the season
// selector, styled like the other paper-on-pine status readouts.
func (h *Controller) fpsStat() core.Node {
	st := row(5)
	st.Height = core.Pt(32)
	st.Padding = core.Symmetric(0, 4)
	return core.View{TestID: "fps-stat", Style: st, Children: []core.Node{
		h.Label("stat.fps", ui.Mint, 12),
		core.Text{
			TestID: "fps-value",
			ContentFunc: func() string {
				if h.host.FPSTickSignal() != nil {
					_ = h.host.FPSTickSignal().Get()
				}
				if h.host.FPSValue() < 0 {
					return "--"
				}
				return strconv.Itoa(h.host.FPSValue())
			},
			Style: core.Style{Color: core.RGB(ui.PaperLight), FontSize: 14, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
		},
	}}
}

func (h *Controller) seasonTrigger(showName bool) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		_ = h.host.ParamsTickSignal().Get()
		season := seasons[0]
		for _, s := range seasons {
			if s.value == h.host.Params().Season {
				season = s
				break
			}
		}
		children := []core.Node{season.icon.Icon(23)}
		if showName {
			children = append(children, h.LabelMedium(season.key, ui.PaperLight, 13))
		}
		return h.barButton("choose-season", "label.season", func() { h.ShowPanel(PanelSeason) }, append(children, ui.Down.Icon(11))...)
	})
}

// timeToggle is the top-bar switch for the day/night clock. It shows the
// current sun/moon icon, clock time and play/pause state; pressing it pauses
// or resumes the time flow.
func (h *Controller) timeToggle(showName bool) core.Node {
	sunMoon := core.Dynamic(func(*core.Scope) core.Node {
		if h.host.TimeTickSignal() != nil {
			_ = h.host.TimeTickSignal().Get()
		}
		season := h.displayedSeason()
		icon := ui.Moon
		if environment.IsDayTimeMinute(h.host.TimeMinute(), season) {
			icon = ui.Sun
		}
		return icon.Icon(21)
	})
	// Narrow title bars prioritize the clock digits and pause entry; the
	// sun/moon icon is decorative and only appears with labels.
	children := make([]core.Node, 0, 3)
	if showName {
		children = append(children, sunMoon)
	}
	children = append(children, core.Text{
		TestID: "time-clock",
		ContentFunc: func() string {
			if h.host.TimeTickSignal() != nil {
				_ = h.host.TimeTickSignal().Get()
			}
			return environment.FormatMinute(h.host.TimeMinute())
		},
		Style: core.Style{Color: core.RGB(ui.PaperLight), FontSize: 13, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
	})
	stateIcon := core.Dynamic(func(*core.Scope) core.Node {
		icon := ui.Pause
		if !h.host.IsTimePlayingReactive() {
			icon = ui.Play
		}
		return icon.Icon(11)
	})
	children = append(children, stateIcon)
	st := row(0)
	st.Height, st.MinWidth = core.Pt(32), core.Pt(32)
	st.JustifyContent = core.JustifyCenter
	st.Padding = core.Symmetric(0, 8)
	st.CornerRadius = 9
	st.Background = core.RGBA(ui.PineLight, 0.38)
	st.Hover = &core.Style{Background: core.RGB(ui.PineLight)}
	st.Active = &core.Style{Opacity: core.Alpha(0.75)}
	// Keep the whole pill as one hit target: the icon/clock/state glyphs
	// are display-only and must never swallow presses meant for the
	// play/pause toggle.
	content := core.View{
		PointerEvents: core.PointerEventsNone,
		Style:         row(6),
		Children:      children,
	}
	// Build the button once instead of inside a Dynamic: timeTick bumps every
	// displayed game minute (~250 ms at 1x), and rebuilding the button between press
	// down and up drops the native pressed state, so OnPress never fires.
	// Only the clock/icon children update reactively.
	return base.Button{
		TestID: "toggle-time-play",
		LabelFunc: func() string {
			if h.host.IsTimePlayingReactive() {
				return h.host.T("button.pauseTime")
			}
			return h.host.T("button.playTime")
		},
		OnPressDown: func(ev core.PressEvent) {
			log.Printf("time control press down: playing=%v at=(%.1f,%.1f)", h.host.IsTimePlaying(), ev.Position.X, ev.Position.Y)
		},
		OnPress: func(core.PressEvent) { h.host.ToggleTimePlay() },
		Style:   st,
		StyleFunc: func() core.Style {
			s := st
			if !h.host.IsTimePlayingReactive() {
				s.Background = core.RGBA(ui.Brass, 0.30)
				s.BorderWidth = 1
				s.BorderColor = core.RGBA(ui.Gold, 0.45)
			}
			return s
		},
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{content},
	}
}

func (h *Controller) View(cx *core.Scope) core.Node {
	cx.Cleanup(func() { delete(h.host.UIHover(), "dock") })
	return core.View{TestID: "hud-overlay", PointerEvents: core.PointerEventsBoxNone, Style: ui.Fill(), Children: []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node { return h.dock(cx.Env().Window().Width) }),
		core.Dynamic(func(cx *core.Scope) core.Node {
			cx.Cleanup(func() { delete(h.host.UIHover(), "tool-panel") })
			switch h.host.PanelSignal().Get() {
			case PanelTerrain:
				return h.controlPanel()
			case PanelSeason:
				return h.seasonPanel()
			case PanelWeather:
				return h.weatherPanel()
			case PanelHelp:
				return h.helpPanel()
			}
			return core.View{}
		}),
		h.host.Place().Hint(),
		h.statusCard(),
	}}
}

func (h *Controller) buildButtonSelected() bool {
	open := false
	if h.host.BuildMenuSignal() != nil {
		open = h.host.BuildMenuSignal().Get()
	}
	active := false
	if h.host.Place().Tick != nil {
		_ = h.host.Place().Tick.Get()
		active = h.host.Place().Active
	}
	return open || active
}

func (h *Controller) dock(width core.Points) core.Node {
	_ = h.host.Settings().OpenSignal.Get() // refresh keycaps after rebinding
	gap, pad, iconSize, btnH := core.Points(8), core.Points(12), core.Points(28), core.Points(46)
	if width < 720 {
		gap, pad, iconSize, btnH = 6, 8, 26, 44
	}
	if width < 520 {
		gap, pad, iconSize, btnH = 4, 6, 24, 42
	}
	if width < 400 {
		gap, pad, iconSize, btnH = 3, 4, 22, 40
	}
	showLabels := width >= 820
	showKey := width >= 1040
	baseLabelSize := core.Points(14)
	if width < 720 {
		baseLabelSize = 13
	}
	keycap := func(action string) (core.Node, bool) {
		if !showKey || action == "" {
			return nil, false
		}
		for _, binding := range h.host.Actions().Bindings(action) {
			if len(binding.Key) == 1 {
				return core.View{
					Style: core.Style{
						MinWidth:       core.Pt(22),
						Height:         core.Pt(21),
						Padding:        core.Symmetric(0, 4),
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Background:     core.RGBA(0x0b211c, 0.55),
						BorderWidth:    1,
						BorderColor:    core.RGBA(0xd8c28a, 0.34),
						CornerRadius:   5,
					},
					Children: []core.Node{core.Text{
						Content: strings.ToUpper(binding.Key),
						Style:   core.Style{Color: core.RGB(ui.Mint), FontSize: 10.5, FontWeight: core.FontWeightMedium},
					}},
				}, true
			}
		}
		return nil, false
	}
	button := func(id, key, action string, icon func(core.Points) core.Node, press func(), opts ...func() bool) base.Button {
		st := row(gap)
		st.Height, st.CornerRadius = core.Pt(btnH), 12
		st.Padding = core.Symmetric(0, pad)
		st.Background = core.Transparent
		st.BorderWidth = 1.5
		st.BorderColor = core.Transparent
		st.Hover = &core.Style{Background: core.RGBA(0xf4f8ed, 0.10)}
		st.Active = &core.Style{Opacity: core.Alpha(0.74)}
		var selected func() bool
		for _, fn := range opts {
			if fn != nil {
				selected = fn
				break
			}
		}
		color := uint32(ui.PaperLight)
		if selected != nil {
			baseSt := st
			baseSt.Hover = &core.Style{Background: core.RGBA(0xf4f8ed, 0.10)}
		}
		children := []core.Node{icon(iconSize)}
		if showLabels {
			labelColor := color
			if selected != nil {
				children = append(children, core.Text{
					ContentFunc: func() string { return h.host.T(key) },
					StyleFunc: func() core.Style {
						fg := uint32(ui.PaperLight)
						if selected() {
							fg = ui.DarkText
						}
						_ = labelColor
						return core.Style{Color: core.RGB(fg), FontSize: baseLabelSize, FontWeight: core.FontWeightNormal}
					},
				})
			} else {
				children = append(children, h.Label(key, labelColor, baseLabelSize))
			}
		}
		if cap, ok := keycap(action); ok {
			children = append(children, cap)
		}
		btn := base.Button{
			TestID:    id,
			LabelFunc: func() string { return h.host.T(key) },
			OnPress:   func(core.PressEvent) { press() },
			Style:     st,
			Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Children:  children,
		}
		if selected != nil {
			baseSt := st
			btn.StyleFunc = func() core.Style {
				s := baseSt
				if selected() {
					s.Background = core.RGB(0xe8bc60)
					s.Gradients = []core.Gradient{core.LinearGradient(180, core.RGBA(0xfbe4a8, 1), core.RGBA(0xe2b152, 1))}
					s.BorderWidth = 2.5
					s.BorderColor = core.RGB(0xfff3c4)
					s.ShadowColor = core.RGBA(0xf7d078, 0.55)
					s.ShadowOffset = core.Point{Y: 0}
					s.ShadowRadius = 12
					s.Hover = &core.Style{Background: core.RGB(0xf6d98e), BorderColor: core.RGB(0xfff7da)}
				}
				return s
			}
		}
		if !showLabels {
			btn.Tooltip = h.Label(key, ui.PaperLight, 12)
		}
		return btn
	}

	primary := base.Button{
		TestID:    "edit-terrain",
		LabelFunc: func() string { return h.host.T("panel.title") },
		OnPress:   func(core.PressEvent) { h.ShowPanel(PanelTerrain) },
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          gap,
			Height:       core.Pt(btnH),
			Padding:      core.Symmetric(0, pad),
			Background:   core.RGB(0xe8bc61),
			Gradients:    []core.Gradient{core.LinearGradient(180, core.RGBA(0xf7db97, 1), core.RGBA(0xe2b257, 1))},
			BorderWidth:  1.5,
			BorderColor:  core.RGBA(0xfff0c8, 0.78),
			CornerRadius: 12,
			Hover:        &core.Style{Background: core.RGB(0xf6dc9b)},
			Active:       &core.Style{Opacity: core.Alpha(0.8)},
			ShadowColor:  core.RGBA(0x0a1c17, 0.32),
			ShadowOffset: core.Point{Y: 2},
			ShadowRadius: 5,
		},
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Expanded: func() bool { return h.host.PanelSignal().Get() == PanelTerrain },
		Children: func() []core.Node {
			ch := []core.Node{ui.ArtMap(iconSize)}
			if showLabels || width >= 380 {
				ch = append(ch, h.LabelMedium("panel.title", ui.DarkText, baseLabelSize))
			}
			return ch
		}(),
	}

	buildActive := func() bool { return h.buildButtonSelected() }
	buildButton := button("open-build-menu", "toolbar.build", "", ui.ArtHouse, h.ToggleBuildMenu, buildActive)
	buildButton.Selected = buildActive
	buildButton.Expanded = func() bool {
		if h.host.BuildMenuSignal() == nil {
			return false
		}
		return h.host.BuildMenuSignal().Get()
	}

	st := core.Style{
		Direction:    core.Row,
		AlignItems:   core.AlignCenter,
		Gap:          gap,
		Padding:      core.Symmetric(6, 8),
		Background:   core.RGBA(0x17342e, 0.96),
		Gradients:    []core.Gradient{core.LinearGradient(180, core.RGBA(0x2c4b42, 0.97), core.RGBA(0x142e29, 0.98))},
		BorderWidth:  1.5,
		BorderColor:  core.RGBA(0xd8b36a, 0.72),
		CornerRadius: 16,
		ShadowColor:  core.RGBA(0x05130f, 0.55),
		ShadowOffset: core.Point{Y: 7},
		ShadowRadius: 20,
	}
	if width < 400 {
		st.Padding, st.Gap = core.All(4), 2
	}
	dividerNode := core.View{Style: core.Style{Width: core.Pt(1.5), Height: core.Pt(26), Margin: core.Symmetric(0, 2), Background: core.RGBA(0xd8c28a, 0.26)}}
	buildSlot := core.View{
		Style: core.Style{Position: core.Relative, Direction: core.Row, AlignItems: core.AlignCenter},
		Children: []core.Node{
			buildButton,
			h.buildMenuPopup(float32(width), btnH),
		},
	}
	controls := []core.Node{buildSlot}
	if !h.host.IsGameMode() {
		// Terrain shaping and seed rerolls are sandbox tools; a regular game
		// keeps its generated valley and only offers building and view controls.
		controls = append([]core.Node{primary}, controls...)
		controls = append(controls, button("random-seed", "button.random", settings.ActionRegenerate, ui.ArtValley, func() {
			h.CloseBuildMenu()
			if h.host.SeedFocusedSignal() != nil {
				h.host.SeedFocusedSignal().Set(false)
			}
			h.host.RandomizeSeed()
		}))
	}
	controls = append(controls, dividerNode,
		button("reset-camera", "button.resetCamera", settings.ActionResetCamera, ui.ArtCompass, func() { h.CloseBuildMenu(); h.host.ResetCamera() }),
		button("toggle-hud", "button.hideHUD", settings.ActionHud, ui.ArtEye, h.ToggleHUD),
	)
	return bottomCenter(18, ui.HoverCard("dock", h.OnHover, st, controls...))
}

func bottomCenter(offset core.Points, child core.Node) core.Node {
	return core.View{Style: core.Style{Position: core.Absolute, Bottom: core.Pt(offset), Left: core.Pt(0), Right: core.Pt(0), AlignItems: core.AlignCenter}, PointerEvents: core.PointerEventsBoxNone, Children: []core.Node{child}}
}

func (h *Controller) statusCard() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		msg := h.host.GPUStatusSignal().Get()
		if msg == "" {
			return core.View{}
		}
		st := core.Style{Position: core.Absolute, Top: core.Pt(62), Left: core.Pt(16), Background: core.RGBA(0x4b2a22, 0.9), CornerRadius: 10, Padding: core.Symmetric(8, 12)}
		return core.View{Style: st, Children: []core.Node{core.Text{TestID: "gpu-status", Content: msg, Style: core.Style{Color: core.RGB(0xffe8d6), FontSize: 12}}}}
	})
}

func (h *Controller) BuildMenuOpen() bool {
	return h.host.BuildMenuSignal() != nil && h.host.BuildMenuSignal().GetUntracked()
}

func (h *Controller) CloseBuildMenu() {
	if h.host.BuildMenuSignal() != nil && h.host.BuildMenuSignal().GetUntracked() {
		h.host.BuildMenuSignal().Set(false)
		delete(h.host.UIHover(), "build-menu")
	}
}

// toggleBuildMenu opens the build picker above the dock (closing any side
// panel and seed editing) or closes it again. Selecting a card activates that
// tool and closes the picker.
func (h *Controller) ToggleBuildMenu() {
	if h.host.BuildMenuSignal() == nil {
		return
	}
	if h.host.BuildMenuSignal().GetUntracked() {
		h.CloseBuildMenu()
		return
	}
	if h.host.PanelSignal() != nil && h.host.PanelSignal().GetUntracked() != PanelNone {
		h.host.PanelSignal().Set(PanelNone)
	}
	if h.host.SeedFocusedSignal() != nil && h.host.SeedFocusedSignal().GetUntracked() {
		h.host.SeedFocusedSignal().Set(false)
	}
	h.host.BuildMenuSignal().Set(true)
}

func (h *Controller) SelectBuildTool(kind build.StructureKind) {
	h.CloseBuildMenu()
	h.host.Place().ToggleTool(kind)
}

// buildMenuPopup renders the picker inside the Build button's slot so its
// arrow stays centered over that button. The button's own width defines the
// slot's center, while the picker floats upward outside normal layout.
func (h *Controller) buildMenuPopup(winW float32, buttonHeight core.Points) core.Node {
	return core.Show{
		When: func() bool { return h.host.BuildMenuSignal() != nil && h.host.BuildMenuSignal().Get() },
		Then: func(cx *core.Scope) core.Node {
			cx.Cleanup(func() { delete(h.host.UIHover(), "build-menu") })
			return h.buildMenuOverlay(winW, buttonHeight)
		},
	}
}

func (h *Controller) buildMenuOverlay(winW float32, buttonHeight core.Points) core.Node {
	// The reference build picker is a compact card a little over half the
	// toolbar's width rather than a near-full-size panel.
	popupW := min(float32(460), max(float32(292), winW*0.36))
	compact := popupW < 390 || winW < 600
	cardH := float32(138)
	iconSize := core.Points(78)
	if compact {
		cardH = 108
		iconSize = core.Points(62)
	}

	headerIconSize := core.Points(34)
	if compact {
		headerIconSize = 28
	}
	iconBox := core.View{
		Style: core.Style{
			Width:          core.Pt(headerIconSize),
			Height:         core.Pt(headerIconSize),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{ui.ArtHouse(headerIconSize)},
	}
	titleBlock := core.View{
		Style: core.Style{FlexGrow: 1, Gap: 1},
		Children: []core.Node{
			core.Text{
				TestID:  "build-menu-title",
				Content: h.host.T("buildMenu.title"),
				Style: core.Style{
					Color:            core.RGB(ui.PaperLight),
					FontSize:         19,
					FontWeight:       core.FontWeightMedium,
					TextShadowColor:  core.RGBA(0x061510, 0.45),
					TextShadowOffset: core.Point{Y: 1},
					TextShadowRadius: 2,
				},
			},
			core.Text{
				Content: h.host.T("buildMenu.subtitle"),
				Style:   core.Style{Color: core.RGBA(ui.Mint, 0.78), FontSize: 10.5},
			},
		},
	}
	closeBtn := base.Button{
		TestID:    "build-menu-close",
		LabelFunc: func() string { return h.host.T("buildMenu.close") },
		OnPress:   func(core.PressEvent) { h.CloseBuildMenu() },
		Style: core.Style{
			Width:          core.Pt(28),
			Height:         core.Pt(28),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGBA(0xf4ebd6, 0.14),
			BorderWidth:    1,
			BorderColor:    core.RGBA(0xf4ebd6, 0.26),
			CornerRadius:   14,
			Hover:          &core.Style{Background: core.RGBA(0xf4ebd6, 0.26)},
			Active:         &core.Style{Opacity: core.Alpha(0.78)},
		},
		Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{ui.GlyphClose.Icon(12, 0xf4e7c7)},
	}
	header := core.View{
		TestID: "build-menu-header",
		Style:  row(9),
		Children: []core.Node{
			iconBox,
			titleBlock,
			closeBtn,
		},
	}

	card := func(id string, kind build.StructureKind, icon func(core.Points) core.Node, titleKey, subKey string) core.Node {
		active := h.host.Place().Active && h.host.Place().Kind == kind
		st := core.Style{
			FlexGrow:       1,
			MinHeight:      core.Pt(core.Points(cardH)),
			Direction:      core.Column,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            2,
			Padding:        core.Symmetric(6, 6),
			Background:     core.RGBA(0x27463e, 0.88),
			Gradients:      []core.Gradient{core.LinearGradient(180, core.RGBA(0x35594f, 0.94), core.RGBA(0x203d36, 0.96))},
			BorderWidth:    1.5,
			BorderColor:    core.RGBA(0xd7b36b, 0.34),
			CornerRadius:   12,
			Hover:          &core.Style{Background: core.RGBA(0x3a6256, 0.96), BorderColor: core.RGBA(0xf0d18c, 0.72)},
			Active:         &core.Style{Opacity: core.Alpha(0.84)},
		}
		titleColor := uint32(ui.PaperLight)
		subColor := core.RGBA(ui.Mint, 0.72)
		if active {
			st.Background = core.RGB(0xebc064)
			st.Gradients = []core.Gradient{core.LinearGradient(180, core.RGBA(0xfae3a6, 1), core.RGBA(0xe1b157, 1))}
			st.BorderWidth = 2
			st.BorderColor = core.RGB(0xfff0c2)
			st.Hover = &core.Style{Background: core.RGB(0xf7dfa4), BorderColor: core.RGB(0xfff4d2)}
			st.ShadowColor = core.RGBA(0xf2c969, 0.35)
			st.ShadowOffset = core.Point{Y: 2}
			st.ShadowRadius = 12
			titleColor = 0x3d3115
			subColor = core.RGBA(0x4c3d1d, 0.82)
		}
		title := h.host.T(titleKey)
		label := h.host.T(titleKey) + " · " + h.host.T(subKey)
		iconStage := core.View{
			PointerEvents: core.PointerEventsNone,
			Style: core.Style{
				Width:          core.Pt(iconSize + 14),
				Height:         core.Pt(iconSize + 8),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{icon(iconSize)},
		}
		titleShadow := core.RGBA(0x081812, 0.34)
		if active {
			titleShadow = core.RGBA(0xfff2c7, 0.45)
		}
		children := []core.Node{
			iconStage,
			core.Text{
				Content: title,
				Style: core.Style{
					Color:            core.RGB(titleColor),
					FontSize:         14,
					FontWeight:       core.FontWeightMedium,
					TextShadowColor:  titleShadow,
					TextShadowOffset: core.Point{Y: 1},
					TextShadowRadius: 2,
				},
			},
			core.Text{
				Content: h.host.T(subKey),
				Style:   core.Style{Color: subColor, FontSize: 10.5},
			},
		}
		return base.Button{
			TestID:    id,
			LabelFunc: func() string { return label },
			Selected:  func() bool { return active },
			OnPress:   func(core.PressEvent) { h.SelectBuildTool(kind) },
			Style:     st,
			Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
			Children:  children,
		}
	}

	cards := core.View{
		TestID: "build-menu-cards",
		Style:  core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignStretch},
		Children: []core.Node{
			card("place-building", build.StructureCottage, ui.CottageArtwork, "buildMenu.cottage", "buildMenu.cottageSub"),
			card("place-farm", build.StructureFarm, ui.FarmArtwork, "buildMenu.farm", "buildMenu.farmSub"),
			card("place-road", build.StructureRoad, ui.RoadArtwork, "buildMenu.road", "buildMenu.roadSub"),
		},
	}

	popup := ui.HoverCard("build-menu", h.OnHover, core.Style{
		Width:        core.Pt(core.Points(popupW)),
		Direction:    core.Column,
		Gap:          12,
		Padding:      core.Symmetric(14, 16),
		Background:   core.RGBA(0x1b3a33, 0.96),
		Gradients:    []core.Gradient{core.LinearGradient(180, core.RGBA(0x2d4d44, 0.97), core.RGBA(0x17322c, 0.98))},
		BorderWidth:  1.5,
		BorderColor:  core.RGBA(0xd8b46b, 0.78),
		CornerRadius: 16,
		ShadowColor:  core.RGBA(0x05130f, 0.58),
		ShadowOffset: core.Point{Y: 9},
		ShadowRadius: 22,
	}, header, cards)

	arrow := core.Canvas{
		TestID: "build-menu-arrow",
		Style:  core.Style{Width: core.Pt(22), Height: core.Pt(10), Margin: core.Edges{Top: -2}},
		Draw: func(d *core.Drawing, s core.Size) {
			w, h := float32(s.Width), float32(s.Height)
			d.BeginPath().MoveTo(1, 0).LineTo(w-1, 0).LineTo(w/2, h-1).ClosePath()
			d.SetFillColor(core.RGB(0x17322c)).Fill()
			d.BeginPath().MoveTo(1, 0).LineTo(w/2, h-1).LineTo(w-1, 0)
			d.SetStrokeColor(core.RGBA(0xd8b46b, 0.78)).SetLineWidth(1.2).Stroke()
		},
	}

	return core.View{
		TestID: "build-menu-anchor",
		Style: core.Style{
			Position:   core.Absolute,
			Bottom:     core.Pt(buttonHeight + 18),
			Left:       core.Pct(50),
			Transform:  core.Transform{TranslateX: core.Points(-popupW / 2)},
			AlignItems: core.AlignCenter,
		},
		Children: []core.Node{popup, arrow},
	}
}

func (h *Controller) heading(key string) core.Node {
	st := row(10)
	st.JustifyContent = core.JustifySpaceBetween
	return core.View{Style: st, Children: []core.Node{
		h.LabelMedium(key, ui.Pine, 17),
		base.Button{TestID: "close-panel", LabelFunc: func() string { return h.host.T("button.close") }, OnPress: func(core.PressEvent) { h.ShowPanel(PanelNone) }, Style: core.Style{Padding: core.All(4), CornerRadius: 7, Hover: &core.Style{Background: core.RGB(ui.Track)}}, Children: []core.Node{ui.Close.Icon(18)}},
	}}
}

func (h *Controller) popover(key string, content ...core.Node) core.Node {
	st := ui.PaperCard()
	insets := desktop.TitleBar(h.host.Scope())
	st.Position, st.Top, st.Right = core.Absolute, core.Pt(max(TitleBarHeight, insets.Top)+10), core.Pt(insets.Right+12)
	st.Gap = 9
	return ui.HoverCard("tool-panel", h.OnHover, st, append([]core.Node{h.heading(key)}, content...)...)
}

func (h *Controller) helpPanel() core.Node {
	return h.popover("panel.help", h.Label("hint.pan", ui.Brown, 13), h.Label("hint.orbit", ui.Brown, 13), h.Label("hint.zoom", ui.Brown, 13), h.Label("hint.placeRoad", ui.Brown, 13))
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

func (h *Controller) seasonPanel() core.Node {
	var choices []core.Node
	for _, s := range seasons {
		choices = append(choices, ui.ToggleButton(ui.ToggleButtonConfig{
			ID: s.id, Label: func() string { return h.host.T(s.key) }, Icon: s.icon,
			Selected: func() bool { _ = h.host.ParamsTickSignal().Get(); return h.host.Params().Season == s.value },
			OnPress: func() {
				h.ShowPanel(PanelNone)
				h.host.SwitchSeason(s.value)
			},
		}))
	}
	return h.popover("label.season", choices...)
}

func (h *Controller) seedRow() core.Node {
	seedBox := core.View{TestID: "seed-field", StyleFunc: func() core.Style {
		border := core.RGB(ui.Track)
		if h.host.SeedFocusedSignal().Get() {
			border = core.RGB(ui.Accent)
		}
		return core.Style{FlexGrow: 1, Background: core.RGB(ui.PaperLight), BorderWidth: 2, BorderColor: border, CornerRadius: 9, Padding: core.Symmetric(6, 10)}
	}, OnPressDown: func(core.PressEvent) {
		h.host.SeedFocusedSignal().Set(true)
		*h.host.SeedReplace() = true
		h.host.SeedInputSignal().Set(strconv.FormatUint(h.host.Params().Seed, 10))
	}, Children: []core.Node{core.Text{TestID: "seed-text", ContentFunc: func() string {
		v := h.host.SeedInputSignal().Get()
		if h.host.SeedFocusedSignal().Get() {
			v += "|"
		}
		return v
	}, Style: core.Style{Color: core.RGB(ui.Pine), FontSize: 15, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}}}}
	return core.View{Style: row(9), Children: []core.Node{
		h.Label("label.seed", ui.Brown, 13), seedBox,
		ui.SmallButton("regenerate", func() string { return h.host.T("button.generate") }, func() { h.host.SeedFocusedSignal().Set(false); h.host.ApplySeedInput() }, false),
	}}
}

func (h *Controller) controlPanel() core.Node {
	p := h.host.Params()
	st := ui.PaperCard()
	st.Width = core.Pt(min(474, h.host.Scope().Env().Window().Width-24))
	st.Gap = 12
	slider := func(id, labelKey string, lo, hi float32, get func(*mapgen.Params) *float32, format func(float32) string) core.Node {
		return ui.Slider(ui.SliderConfig{ID: id, Label: func() string { return h.host.T(labelKey) }, Min: lo, Max: hi,
			Value: func() float32 { _ = h.host.ParamsTickSignal().Get(); return *get(&p) }, Format: format,
			OnChange: func(v float32) {
				h.host.SetParam(func(p *mapgen.Params) { *get(p) = v })
				h.host.SchedulePreview()
			},
			OnCommit: h.host.CommitSlider})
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
		_ = h.host.MapTickSignal().Get()
		s := h.host.Map().Stats
		return fmt.Sprintf("%s %d   ·   %s %d   ·   %s %.2fs", h.host.T("stat.rocks"), s.Rocks, h.host.T("stat.bushes"), s.Bushes, h.host.T("stat.genTime"), h.host.MapDuration().Seconds())
	}, Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 11, FontVariant: core.FontTabularNums}}
	return bottomCenter(90, ui.HoverCard("tool-panel", h.OnHover, st,
		h.heading("panel.title"), h.seedRow(),
		pair(slider("valley-size", "label.valleySize", 0.6, 1.3, func(p *mapgen.Params) *float32 { return &p.ValleySize }, func(v float32) string { return fmt.Sprintf("%.2f", v) }),
			slider("mountain-height", "label.mountainHeight", 14, 44, func(p *mapgen.Params) *float32 { return &p.MountainHeight }, func(v float32) string { return fmt.Sprintf("%.0f m", v) })),
		pair(slider("water-level", "label.waterLevel", 0, 1, func(p *mapgen.Params) *float32 { return &p.WaterLevel }, func(v float32) string { return fmt.Sprintf("%.0f%%", v*100) }),
			slider("valley-relief", "label.valleyRelief", 0.2, 1.6, func(p *mapgen.Params) *float32 { return &p.ValleyRelief }, func(v float32) string { return fmt.Sprintf("%.2fx", v) })),
		slider("forest-density", "label.forestDensity", 0.2, 1.6, func(p *mapgen.Params) *float32 { return &p.ForestDensity }, func(v float32) string { return fmt.Sprintf("%.2fx", v) }),
		footer))
}

// SeasonOption is one selectable season shown by the top-bar picker.
type SeasonOption struct {
	ID    string
	Key   string
	Value int
	Icon  ui.Badge
}

// SeasonOptions returns the canonical season list shared by the game HUD and
// the title-screen asset preview.
func SeasonOptions() []SeasonOption {
	out := make([]SeasonOption, len(seasons))
	for i, s := range seasons {
		out[i] = SeasonOption{ID: s.id, Key: s.key, Value: s.value, Icon: s.icon}
	}
	return out
}

// SeasonKey returns the localization key for a season value.
func SeasonKey(value int) string {
	for _, s := range seasons {
		if s.value == value {
			return s.key
		}
	}
	return seasons[1].key
}
