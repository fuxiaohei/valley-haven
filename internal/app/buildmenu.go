package app

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/build"
	"valleyhaven/internal/ui"
)

func (a *valleyApp) buildMenuOpen() bool {
	return a.buildMenu != nil && a.buildMenu.GetUntracked()
}

func (a *valleyApp) closeBuildMenu() {
	if a.buildMenu != nil && a.buildMenu.GetUntracked() {
		a.buildMenu.Set(false)
		delete(a.uiHover, "build-menu")
	}
}

// toggleBuildMenu opens the build picker above the dock (closing any side
// panel and seed editing) or closes it again. Selecting a card activates that
// tool and closes the picker.
func (a *valleyApp) toggleBuildMenu() {
	if a.buildMenu == nil {
		return
	}
	if a.buildMenu.GetUntracked() {
		a.closeBuildMenu()
		return
	}
	if a.panel != nil && a.panel.GetUntracked() != panelNone {
		a.panel.Set(panelNone)
	}
	if a.seedFocused != nil && a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
	}
	if a.newGameOpen == nil || a.newGameOpen.GetUntracked() {
		// The picker lives in the HUD and is hidden behind the title screen.
	}
	a.buildMenu.Set(true)
}

func (a *valleyApp) selectBuildTool(kind build.StructureKind) {
	a.closeBuildMenu()
	a.togglePlaceTool(kind)
}

// buildMenuPopup renders the picker inside the Build button's slot so its
// arrow stays centered over that button. The button's own width defines the
// slot's center, while the picker floats upward outside normal layout.
func (a *valleyApp) buildMenuPopup(winW float32, buttonHeight core.Points) core.Node {
	return core.Show{
		When: func() bool { return a.buildMenu != nil && a.buildMenu.Get() },
		Then: func(cx *core.Scope) core.Node {
			cx.Cleanup(func() { delete(a.uiHover, "build-menu") })
			return a.buildMenuOverlay(winW, buttonHeight)
		},
	}
}

func (a *valleyApp) buildMenuOverlay(winW float32, buttonHeight core.Points) core.Node {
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
				Content: a.t("buildMenu.title"),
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
				Content: a.t("buildMenu.subtitle"),
				Style:   core.Style{Color: core.RGBA(ui.Mint, 0.78), FontSize: 10.5},
			},
		},
	}
	closeBtn := base.Button{
		TestID:    "build-menu-close",
		LabelFunc: func() string { return a.t("buildMenu.close") },
		OnPress:   func(core.PressEvent) { a.closeBuildMenu() },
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
		active := a.placeActive && a.placeKind == kind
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
		title := a.t(titleKey)
		label := a.t(titleKey) + " · " + a.t(subKey)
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
				Content: a.t(subKey),
				Style:   core.Style{Color: subColor, FontSize: 10.5},
			},
		}
		return base.Button{
			TestID:    id,
			LabelFunc: func() string { return label },
			Selected:  func() bool { return active },
			OnPress:   func(core.PressEvent) { a.selectBuildTool(kind) },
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

	popup := ui.HoverCard("build-menu", a.onHover, core.Style{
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
