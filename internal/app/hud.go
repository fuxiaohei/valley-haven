package app

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/build"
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
	if a.mode == modeGame && p == panelSeason {
		// A regular game keeps its clock and season in the world's hands.
		return
	}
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
		showStats := visible && width >= 540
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
				// Regular games run on their own clock and season; only the
				// sandbox exposes manual season switching and time pause.
				if a.mode != modeGame {
					controls = append(controls, a.seasonTrigger(showLabels), a.timeToggle(showLabels), divider())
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
	name := a.worldName.normalized()
	if name.isZero() {
		name = fallbackWorldName(a.params.Seed)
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

func (a *valleyApp) dock(width core.Points) core.Node {
	_ = a.settingsOpen.Get() // refresh keycaps after rebinding
	gap, pad, iconSize := core.Points(8), core.Points(12), core.Points(28)
	if width < 600 {
		gap, pad, iconSize = 6, 7, 26
	}
	if width < 400 {
		gap, pad, iconSize = 4, 4, 23
	}
	button := func(id, key, action string, icon ui.Badge, press func(), selected func() bool) core.Node {
		primary := icon == ui.Atlas
		st := row(gap)
		st.Height, st.CornerRadius = core.Pt(46), 11
		st.Padding = core.Symmetric(0, pad)
		st.Active = &core.Style{Opacity: core.Alpha(0.76)}
		st.Hover = &core.Style{Background: core.RGB(ui.PineLight)}
		color := uint32(ui.PaperLight)
		if primary {
			st.Background = core.RGB(ui.Gold)
			st.Hover = &core.Style{Background: core.RGB(0xffdb84)}
			color = ui.DarkText
		}
		children := []core.Node{icon.Icon(iconSize)}
		showLabel := width >= 860 || primary && width >= 360
		if showLabel {
			children = append(children, a.label(key, color, 14))
		}
		if width >= 1000 && action != "" {
			for _, binding := range a.actions.Bindings(action) {
				if len(binding.Key) == 1 {
					children = append(children, core.View{Style: core.Style{Background: core.RGB(ui.PineLight), BorderColor: core.RGBA(ui.Mint, 0.35), BorderWidth: 1, CornerRadius: 5, Padding: core.Symmetric(2, 5)}, Children: []core.Node{core.Text{Content: strings.ToUpper(binding.Key), Style: core.Style{FontSize: 11, Color: core.RGB(ui.Mint), FontWeight: core.FontWeightMedium}}}})
					break
				}
			}
		}
		btn := base.Button{TestID: id, LabelFunc: func() string { return a.t(key) }, OnPress: func(core.PressEvent) { press() }, Style: st, Children: children}
		if selected != nil {
			baseSt := st
			btn.StyleFunc = func() core.Style {
				s := baseSt
				if selected() {
					s.Background = core.RGBA(ui.Gold, 0.30)
					s.BorderWidth = 1.5
					s.BorderColor = core.RGBA(ui.Gold, 0.85)
				}
				return s
			}
		}
		if len(children) == 1 {
			btn.Tooltip = a.label(key, ui.PaperLight, 12)
		}
		if primary {
			btn.Expanded = func() bool { return a.panel.Get() == panelTerrain }
		}
		return btn
	}
	st := ui.PaperCard()
	st.Background = core.RGB(ui.Pine)
	st.Padding, st.Gap, st.Direction, st.AlignItems = core.All(6), 4, core.Row, core.AlignCenter
	if width < 400 {
		st.Padding, st.Gap = core.All(4), 2
	}
	return bottomCenter(18, ui.HoverCard("dock", a.onHover, st,
		button("edit-terrain", "panel.title", "", ui.Atlas, func() { a.showPanel(panelTerrain) }, nil),
		button("place-building", "button.build", "", ui.Cottage, func() { a.togglePlaceTool(build.StructureCottage) }, a.isToolSelected(build.StructureCottage)),
		button("place-farm", "button.farm", "", ui.Farm, func() { a.togglePlaceTool(build.StructureFarm) }, a.isToolSelected(build.StructureFarm)),
		button("place-road", "button.road", "", ui.Road, func() { a.togglePlaceTool(build.StructureRoad) }, a.isToolSelected(build.StructureRoad)),
		button("random-seed", "button.random", actionRegenerate, ui.Die, func() { a.seedFocused.Set(false); a.randomizeSeed() }, nil),
		divider(),
		button("reset-camera", "button.resetCamera", actionResetCamera, ui.Compass, a.resetCamera, nil),
		button("toggle-hud", "button.hideHUD", actionHud, ui.Eye, a.toggleHUD, nil),
	))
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
