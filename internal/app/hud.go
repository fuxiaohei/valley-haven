package app

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/ui"
)

// TitleBarHeight also tells the desktop host where to center native controls.
const TitleBarHeight core.Points = 48

type hudPanel uint8

const (
	panelNone hudPanel = iota
	panelTerrain
	panelSeason
	panelHelp
)

func (a *valleyApp) showPanel(p hudPanel) {
	if a.mode == modeGame && (p == panelSeason || p == panelTerrain) {
		// A regular game owns its world: seasons and terrain are fixed once the
		// valley is generated.
		return
	}
	a.closeBuildMenu()
	if p != panelNone && (a.placeActive || a.paintActive) {
		a.cancelPlaceTool()
	}
	if a.panel.GetUntracked() == p {
		p = panelNone
	}
	if a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
	}
	a.panel.Set(p)
}

func (a *valleyApp) toggleHUD() {
	a.closeBuildMenu()
	if a.hudVisible.GetUntracked() {
		a.cancelPlaceTool()
	}
	a.showPanel(panelNone)
	a.hudVisible.Update(func(v bool) bool { return !v })
	log.Printf("hud toggled: visible=%v", a.hudVisible.GetUntracked())
}

func (a *valleyApp) onHover(id string, over bool) {
	if over {
		a.uiHover[id] = true
	} else {
		delete(a.uiHover, id)
	}
}

func (a *valleyApp) isUIHovered() bool { return len(a.uiHover) > 0 }

// clearUIHover drops hover flags for UI that is about to be covered or
// replaced (title cards, settings modal, session switch). Without it a card
// that unmounts while the pointer is over it leaves a stale flag and blocks
// map drag, wheel and pinch input.
func (a *valleyApp) clearUIHover() { clear(a.uiHover) }

func row(gap core.Points) core.Style {
	return core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: gap}
}

func divider() core.Node {
	return core.View{Style: core.Style{Width: core.Pt(1), Height: core.Pt(21), Background: core.RGBA(ui.Mint, 0.26)}}
}

func (a *valleyApp) label(key string, color uint32, size core.Points) core.Text {
	return core.Text{ContentFunc: func() string { return a.t(key) }, Style: core.Style{Color: core.RGB(color), FontSize: size, FontWeight: core.FontWeightNormal}}
}

func (a *valleyApp) labelMedium(key string, color uint32, size core.Points) core.Text {
	t := a.label(key, color, size)
	t.Style.FontWeight = core.FontWeightMedium
	return t
}

// The native insets can change at runtime (including when entering full
// screen). While the controls are present, keep a draggable strip behind
// them even with the HUD hidden.
func (a *valleyApp) titleBar() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		e := cx.Env()
		if a.titleOpen.Get() {
			return core.View{}
		}
		insets := desktop.TitleBar(cx)
		launch := a.firstLaunchOpen.Get()
		visible := a.hudVisible.Get() && !launch
		macWindow := e.OS() == core.OSMacOS && !desktop.FullScreen(cx) && !e.Simulated()
		if !visible && insets.Top == 0 && !macWindow {
			return core.View{}
		}
		cx.Cleanup(func() { delete(a.uiHover, "title-bar") })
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
		showStats := visible && width >= 540 && a.mode != modeGame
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
			ContentFunc:   func() string { return a.hudWorldTitle() },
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
			items = append(items, a.statsBar(width), space())
		}
		var controls []core.Node
		if visible {
			if width >= 230 {
				showLabels := width >= 860
				if width >= 600 {
					controls = append(controls, a.fpsStat())
				}
				// Regular games fix the season at spring and hide the season
				// picker, but still expose the clock and pause toggle.
				if a.mode != modeGame {
					controls = append(controls, a.seasonTrigger(showLabels))
				}
				controls = append(controls, a.timeToggle(showLabels))
				if a.mode != modeGame {
					controls = append(controls, divider())
				}
			}
			controls = append(controls,
				a.barButton("help", "panel.help", func() { a.showPanel(panelHelp) }, core.Text{Content: "?", Style: core.Style{FontSize: 19, FontWeight: core.FontWeightMedium, Color: core.RGB(ui.PaperLight)}}),
				a.barButton("open-settings", "settings", func() { a.showPanel(panelNone); a.openSettings() }, ui.Gear.Icon(21)))
		} else if !launch {
			controls = append(controls, a.barButton("restore-hud", "button.showHUD", a.toggleHUD, ui.Eye.Icon(20), a.label("button.showHUD", ui.PaperLight, 12)))
		}
		items = append(items, core.View{TestID: "title-actions", Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff}, Style: row(6), Children: controls})
		items = append(items, core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Height: core.Pt(2), Background: core.RGB(ui.Brass)}})
		bar := ui.HoverCard("title-bar", a.onHover, st, items...)
		bar.Desktop = core.DesktopViewProps{WindowDrag: core.WindowDragOn}
		return bar
	})
}

// hudWorldTitle is the reactive title-bar name: the current world's map name
// for a regular game, or the sandbox label when no formal world is loaded.
func (a *valleyApp) hudWorldTitle() string {
	if a.locale != nil {
		_ = a.locale.Get()
	}
	if a.mapTick != nil {
		_ = a.mapTick.Get()
	}
	if a.mode != modeGame {
		return a.t("subtitle")
	}
	name := a.worldName.Normalized()
	if name.IsZero() {
		name = worldname.Fallback(a.params.Seed)
	}
	if text := a.displayWorldName(name); text != "" {
		return text
	}
	return a.t("newGame.unnamed")
}

func (a *valleyApp) barButton(id, key string, press func(), children ...core.Node) core.Node {
	st := row(7)
	st.Height, st.MinWidth = core.Pt(32), core.Pt(32)
	st.JustifyContent = core.JustifyCenter
	st.Padding = core.Symmetric(0, 7)
	st.CornerRadius = 9
	st.Hover = &core.Style{Background: core.RGB(ui.PineLight)}
	st.Active = &core.Style{Opacity: core.Alpha(0.75)}
	return base.Button{TestID: id, LabelFunc: func() string { return a.t(key) }, OnPress: func(core.PressEvent) { press() }, Style: st, Children: children}
}

func (a *valleyApp) statsBar(width core.Points) core.Node {
	showNames := width >= 1120
	item := func(icon ui.Badge, name string, value func() string) core.Node {
		children := []core.Node{icon.Icon(23)}
		if showNames {
			children = append(children, a.label("stat."+name, ui.Mint, 12))
		}
		children = append(children, core.Text{TestID: "stat-" + name, ContentFunc: func() string { _ = a.mapTick.Get(); return value() }, Style: core.Style{Color: core.RGB(ui.PaperLight), FontSize: 14, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums}})
		return core.View{Style: row(5), Children: children}
	}
	gap := core.Points(12)
	if showNames {
		gap = 24
	}
	return core.View{TestID: "stats", Style: row(gap), Children: []core.Node{
		item(ui.Pines, "trees", func() string { return strconv.Itoa(a.mapData.Stats.Trees) }),
		item(ui.Lake, "water", func() string { return fmt.Sprintf("%.0f%%", a.mapData.Stats.WaterFraction*100) }),
		item(ui.Peaks, "peak", func() string { return fmt.Sprintf("%.0f m", a.mapData.Stats.MaxHeight) }),
		item(ui.Wheat, "fields", func() string { return strconv.Itoa(a.mapData.Stats.Fields) }),
	}}
}

// fpsStat shows the current frame rate between the world stats and the season
// selector, styled like the other paper-on-pine status readouts.
func (a *valleyApp) fpsStat() core.Node {
	st := row(5)
	st.Height = core.Pt(32)
	st.Padding = core.Symmetric(0, 4)
	return core.View{TestID: "fps-stat", Style: st, Children: []core.Node{
		a.label("stat.fps", ui.Mint, 12),
		core.Text{
			TestID: "fps-value",
			ContentFunc: func() string {
				if a.fpsTick != nil {
					_ = a.fpsTick.Get()
				}
				if a.fpsValue < 0 {
					return "--"
				}
				return strconv.Itoa(a.fpsValue)
			},
			Style: core.Style{Color: core.RGB(ui.PaperLight), FontSize: 14, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
		},
	}}
}

func (a *valleyApp) seasonTrigger(showName bool) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		_ = a.paramsTick.Get()
		season := seasons[0]
		for _, s := range seasons {
			if s.value == a.params.Season {
				season = s
				break
			}
		}
		children := []core.Node{season.icon.Icon(23)}
		if showName {
			children = append(children, a.labelMedium(season.key, ui.PaperLight, 13))
		}
		return a.barButton("choose-season", "label.season", func() { a.showPanel(panelSeason) }, append(children, ui.Down.Icon(11))...)
	})
}

// timeToggle is the top-bar switch for the day/night clock. It shows the
// current sun/moon icon, clock time and play/pause state; pressing it pauses
// or resumes the time flow.
func (a *valleyApp) timeToggle(showName bool) core.Node {
	sunMoon := core.Dynamic(func(*core.Scope) core.Node {
		if a.timeTick != nil {
			_ = a.timeTick.Get()
		}
		icon := ui.Moon
		if environment.IsDayTime(a.timeOfDay) {
			icon = ui.Sun
		}
		return icon.Icon(21)
	})
	children := []core.Node{sunMoon}
	if showName {
		children = append(children, core.Text{
			TestID: "time-clock",
			ContentFunc: func() string {
				if a.timeTick != nil {
					_ = a.timeTick.Get()
				}
				return environment.FormatClock(a.timeOfDay)
			},
			Style: core.Style{Color: core.RGB(ui.PaperLight), FontSize: 13, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
		})
		stateIcon := core.Dynamic(func(*core.Scope) core.Node {
			icon := ui.Pause
			if !a.isTimePlayingReactive() {
				icon = ui.Play
			}
			return icon.Icon(11)
		})
		children = append(children, stateIcon)
	}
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
	// displayed game minute (~83 ms), and rebuilding the button between press
	// down and up drops the native pressed state, so OnPress never fires.
	// Only the clock/icon children update reactively.
	return base.Button{
		TestID: "toggle-time-play",
		LabelFunc: func() string {
			if a.isTimePlayingReactive() {
				return a.t("button.pauseTime")
			}
			return a.t("button.playTime")
		},
		OnPressDown: func(ev core.PressEvent) {
			log.Printf("time control press down: playing=%v at=(%.1f,%.1f)", a.isTimePlaying(), ev.Position.X, ev.Position.Y)
		},
		OnPress: func(core.PressEvent) { a.toggleTimePlay() },
		Style:   st,
		StyleFunc: func() core.Style {
			s := st
			if !a.isTimePlayingReactive() {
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

func (a *valleyApp) hudView(cx *core.Scope) core.Node {
	cx.Cleanup(func() { delete(a.uiHover, "dock") })
	return core.View{TestID: "hud-overlay", PointerEvents: core.PointerEventsBoxNone, Style: ui.Fill(), Children: []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node { return a.dock(cx.Env().Window().Width) }),
		core.Dynamic(func(cx *core.Scope) core.Node {
			cx.Cleanup(func() { delete(a.uiHover, "tool-panel") })
			switch a.panel.Get() {
			case panelTerrain:
				return a.controlPanel()
			case panelSeason:
				return a.seasonPanel()
			case panelHelp:
				return a.helpPanel()
			}
			return core.View{}
		}),
		a.placementHint(),
		a.statusCard(),
	}}
}

func (a *valleyApp) buildButtonSelected() bool {
	open := false
	if a.buildMenu != nil {
		open = a.buildMenu.Get()
	}
	active := false
	if a.placeTick != nil {
		_ = a.placeTick.Get()
		active = a.placeActive
	}
	return open || active
}

func (a *valleyApp) dock(width core.Points) core.Node {
	_ = a.settingsOpen.Get() // refresh keycaps after rebinding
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
		for _, binding := range a.actions.Bindings(action) {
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
					ContentFunc: func() string { return a.t(key) },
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
				children = append(children, a.label(key, labelColor, baseLabelSize))
			}
		}
		if cap, ok := keycap(action); ok {
			children = append(children, cap)
		}
		btn := base.Button{
			TestID:    id,
			LabelFunc: func() string { return a.t(key) },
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
			btn.Tooltip = a.label(key, ui.PaperLight, 12)
		}
		return btn
	}

	primary := base.Button{
		TestID:    "edit-terrain",
		LabelFunc: func() string { return a.t("panel.title") },
		OnPress:   func(core.PressEvent) { a.showPanel(panelTerrain) },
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
		Expanded: func() bool { return a.panel.Get() == panelTerrain },
		Children: func() []core.Node {
			ch := []core.Node{ui.ArtMap(iconSize)}
			if showLabels || width >= 380 {
				ch = append(ch, a.labelMedium("panel.title", ui.DarkText, baseLabelSize))
			}
			return ch
		}(),
	}

	buildActive := func() bool { return a.buildButtonSelected() }
	buildButton := button("open-build-menu", "toolbar.build", "", ui.ArtHouse, a.toggleBuildMenu, buildActive)
	buildButton.Selected = buildActive
	buildButton.Expanded = func() bool {
		if a.buildMenu == nil {
			return false
		}
		return a.buildMenu.Get()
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
			a.buildMenuPopup(float32(width), btnH),
		},
	}
	controls := []core.Node{buildSlot}
	if a.mode != modeGame {
		// Terrain shaping and seed rerolls are sandbox tools; a regular game
		// keeps its generated valley and only offers building and view controls.
		controls = append([]core.Node{primary}, controls...)
		controls = append(controls, button("random-seed", "button.random", actionRegenerate, ui.ArtValley, func() {
			a.closeBuildMenu()
			if a.seedFocused != nil {
				a.seedFocused.Set(false)
			}
			a.randomizeSeed()
		}))
	}
	controls = append(controls, dividerNode,
		button("reset-camera", "button.resetCamera", actionResetCamera, ui.ArtCompass, func() { a.closeBuildMenu(); a.resetCamera() }),
		button("toggle-hud", "button.hideHUD", actionHud, ui.ArtEye, a.toggleHUD),
	)
	return bottomCenter(18, ui.HoverCard("dock", a.onHover, st, controls...))
}

func bottomCenter(offset core.Points, child core.Node) core.Node {
	return core.View{Style: core.Style{Position: core.Absolute, Bottom: core.Pt(offset), Left: core.Pt(0), Right: core.Pt(0), AlignItems: core.AlignCenter}, PointerEvents: core.PointerEventsBoxNone, Children: []core.Node{child}}
}

func (a *valleyApp) statusCard() core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		msg := a.gpuStatus.Get()
		if msg == "" {
			return core.View{}
		}
		st := core.Style{Position: core.Absolute, Top: core.Pt(62), Left: core.Pt(16), Background: core.RGBA(0x4b2a22, 0.9), CornerRadius: 10, Padding: core.Symmetric(8, 12)}
		return core.View{Style: st, Children: []core.Node{core.Text{TestID: "gpu-status", Content: msg, Style: core.Style{Color: core.RGB(0xffe8d6), FontSize: 12}}}}
	})
}
