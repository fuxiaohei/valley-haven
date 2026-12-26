package app

import (
	"log"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"valleyhaven/internal/app/hud"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/ui"
)

// Asset Preview is an isolated title-screen viewer for the valley's vegetation
// assets. It deliberately shares no geometry with the live map except the
// natural prop meshes it displays: the in-game trees, shrubs and grass are
// shown on a preview meadow under the selected season's light and palette.
// Shuffle rearranges the specimens.

type previewCameraPreset struct {
	minDist, maxDist, focusY float32
	targetX, targetZ         float32
	dist, pitch, yaw         float32
	panX, panZ               float32
}

const (
	previewCategoryMixed   = "mixed"
	previewCategoryCottage = "cottage"
)

var previewCameras = map[string]previewCameraPreset{
	previewCategoryMixed: {
		minDist: 16, maxDist: 110, focusY: 2.7,
		targetX: 0, targetZ: 0, dist: 42, pitch: 0.64, yaw: 0,
		panX: 12, panZ: 8,
	},
	previewCategoryCottage: {
		minDist: 9, maxDist: 75, focusY: 1.5,
		targetX: 0, targetZ: 0, dist: 23, pitch: 0.62, yaw: 0,
		panX: 9, panZ: 7,
	},
}

func previewCameraPresetFor(category string) previewCameraPreset {
	if p, ok := previewCameras[category]; ok {
		return p
	}
	return previewCameras[previewCategoryMixed]
}

func (a *valleyApp) previewActive() bool {
	return a.previewOpen != nil && a.previewOpen.GetUntracked() && a.titleOpen != nil && a.titleOpen.GetUntracked()
}

func (a *valleyApp) previewCategoryValue() string {
	if a.previewCategory != nil {
		if c := a.previewCategory.GetUntracked(); c != "" {
			return c
		}
	}
	return previewCategoryMixed
}

func (a *valleyApp) previewSeasonValue() int {
	if a.previewSeason != nil {
		if s := a.previewSeason.GetUntracked(); s != 0 {
			return s
		}
	}
	return mapgen.SeasonSpring
}

func (a *valleyApp) resetPreviewCamera() {
	if a.previewCam == nil {
		a.previewCam = camera.NewCamera()
	}
	p := previewCameraPresetFor(a.previewCategoryValue())
	c := a.previewCam
	c.SetOrbitLimits(p.minDist, p.maxDist, p.focusY)
	c.TargetX, c.TargetZ = p.targetX, p.targetZ
	c.Dist = p.dist
	c.Yaw = p.yaw
	c.Pitch = p.pitch
	a.clampPreviewCamera()
}

func (a *valleyApp) clampPreviewCamera() {
	c := a.previewCam
	if c == nil {
		return
	}
	p := previewCameraPresetFor(a.previewCategoryValue())
	c.TargetX = max(-p.panX, min(p.panX, c.TargetX))
	c.TargetZ = max(-p.panZ, min(p.panZ, c.TargetZ))
	c.Clamp()
}

func (a *valleyApp) setPreviewCategory(category string) {
	if category != previewCategoryCottage {
		category = previewCategoryMixed
	}
	if a.previewCategory != nil {
		a.previewCategory.Set(category)
	}
	a.resetPreviewCamera()
	a.dragging = false
	a.pinchScale = 0
	a.Hud.ClearUIHover()
}

func (a *valleyApp) openAssetsPreview() {
	if a.previewOpen == nil || a.titleOpen == nil || !a.titleOpen.GetUntracked() {
		return
	}
	a.Hud.ClearUIHover()
	a.dragging = false
	a.pinchScale = 0
	if a.previewSeed == 0 {
		a.previewSeed = 1
	}
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	a.resetPreviewCamera()
	a.previewOpen.Set(true)
	log.Printf("asset preview opened: category=%s seed=%d season=%d", a.previewCategoryValue(), a.previewSeed, a.previewSeasonValue())
}

func (a *valleyApp) closeAssetsPreview() {
	if a.previewOpen == nil {
		return
	}
	if a.previewOpen.GetUntracked() {
		log.Printf("asset preview closed")
	}
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	a.previewOpen.Set(false)
	a.dragging = false
	a.pinchScale = 0
	a.Hud.ClearUIHover()
}

func (a *valleyApp) randomizePreview() {
	a.previewSeed++
	if a.previewSeed == 0 {
		a.previewSeed = 1
	}
	log.Printf("asset preview shuffled: category=%s seed=%d", a.previewCategoryValue(), a.previewSeed)
}

func (a *valleyApp) togglePreviewSeasonPanel() {
	if a.previewSeasonOpen == nil {
		return
	}
	a.previewSeasonOpen.Update(func(open bool) bool { return !open })
}

func (a *valleyApp) setPreviewSeason(season int) {
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	if a.previewSeason != nil {
		a.previewSeason.Set(season)
	}
	log.Printf("asset preview season: %d", season)
}

func (a *valleyApp) openPreviewSettings() {
	if a.previewSeasonOpen != nil {
		a.previewSeasonOpen.Set(false)
	}
	a.Settings.OpenSettings()
}

func (a *valleyApp) previewSeasonOption() hud.SeasonOption {
	current := a.previewSeasonValue()
	for _, s := range hud.SeasonOptions() {
		if s.Value == current {
			return s
		}
	}
	return hud.SeasonOptions()[0]
}

func (a *valleyApp) assetsPreviewView() core.Node {
	return core.Show{
		When: func() bool {
			// Read tracked signals here so the overlay mounts/unmounts when the
			// title preview opens, closes, or the title screen disappears.
			return a.previewOpen != nil && a.previewOpen.Get() &&
				a.titleOpen != nil && a.titleOpen.Get()
		},
		Then: func(cx *core.Scope) core.Node {
			cx.Cleanup(func() {
				delete(a.uiHover, "preview-hud")
				delete(a.uiHover, "preview-top-bar")
				delete(a.uiHover, "preview-season-panel")
			})
			winW := float32(cx.Env().Window().Width)
			winH := float32(cx.Env().Window().Height)
			scale := min(float32(1.5), winW/1280, winH/720)
			if scale < 0.5 {
				scale = 0.5
			}
			pt := func(v float32) core.Points { return core.Points(v * scale) }
			sz := pt
			localized := func(key string) string {
				if a.locale != nil {
					_ = a.locale.Get()
				}
				return a.t(key)
			}

			// ---- top bar (mirrors the in-game HUD title bar) -------------
			insets := desktop.TitleBar(cx)
			left, right := insets.Left, insets.Right
			macWindow := cx.Env().OS() == core.OSMacOS && !desktop.FullScreen(cx) && !cx.Env().Simulated()
			if macWindow && left == 0 {
				left = 78
			}
			barH := max(hud.TitleBarHeight, insets.Top)
			availW := winW - float32(left) - float32(right)
			topSt := core.Style{
				Position:     core.Absolute,
				Top:          core.Pt(0),
				Left:         core.Pt(0),
				Right:        core.Pt(0),
				Height:       core.Pt(barH),
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          10,
				Padding:      core.Edges{Left: left + 14, Right: right + 14},
				Background:   core.RGB(ui.Pine),
				ShadowColor:  core.RGBA(0x16261a, 0.30),
				ShadowRadius: 7,
				ShadowOffset: core.Point{Y: 3},
			}
			brandSt := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 9, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
			logo := core.View{
				TestID:        "brand-logo",
				PointerEvents: core.PointerEventsNone,
				Style:         core.Style{Width: core.Pt(35), Height: core.Pt(35)},
				Children:      []core.Node{ui.Valley.Icon(35)},
			}
			title := core.Text{
				TestID:        "preview-title",
				ContentFunc:   func() string { return localized("preview.title") },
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
			barButton := func(id, key string, press func(), children ...core.Node) core.Node {
				st := core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            7,
					Height:         core.Pt(32),
					MinWidth:       core.Pt(32),
					Padding:        core.Symmetric(0, 7),
					CornerRadius:   9,
					Hover:          &core.Style{Background: core.RGB(ui.PineLight)},
					Active:         &core.Style{Opacity: core.Alpha(0.75)},
				}
				return base.Button{
					TestID:    id,
					LabelFunc: func() string { return localized(key) },
					OnPress:   func(core.PressEvent) { press() },
					Style:     st,
					Children:  children,
				}
			}
			showSeasonName := availW >= 520
			seasonTrigger := core.Dynamic(func(*core.Scope) core.Node {
				if a.previewSeason != nil {
					_ = a.previewSeason.Get()
				}
				opt := a.previewSeasonOption()
				children := []core.Node{opt.Icon.Icon(23)}
				if showSeasonName {
					children = append(children, core.Text{
						TestID:      "preview-season-label",
						ContentFunc: func() string { return localized(opt.Key) },
						Style: core.Style{
							Color:      core.RGB(ui.PaperLight),
							FontSize:   13,
							FontWeight: core.FontWeightMedium,
						},
					})
				}
				children = append(children, ui.Down.Icon(11))
				return barButton("choose-season", "label.season", func() { a.togglePreviewSeasonPanel() }, children...)
			})
			settingsBtn := barButton("open-settings", "settings", func() { a.openPreviewSettings() }, ui.Gear.Icon(21))
			topBar := ui.HoverCard("preview-top-bar", a.Hud.OnHover, topSt,
				core.View{TestID: "brand", Style: brandSt, Children: []core.Node{logo, title}},
				core.View{Style: core.Style{FlexGrow: 1}},
				core.View{
					TestID:   "preview-actions",
					Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOff},
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
					Children: []core.Node{seasonTrigger, settingsBtn},
				},
				core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Height: core.Pt(2), Background: core.RGB(ui.Brass)}},
			)
			topBar.Desktop = core.DesktopViewProps{WindowDrag: core.WindowDragOn}

			// ---- left tool card: what to view + controls -----------------
			back := base.Button{
				TestID:    "preview-back",
				LabelFunc: func() string { return localized("preview.back") },
				OnPress:   func(core.PressEvent) { a.closeAssetsPreview() },
				Style: core.Style{
					Padding:      core.Symmetric(pt(4), pt(10)),
					CornerRadius: pt(8),
					Background:   core.RGBA(0xfad99b, 0.96),
					BorderWidth:  pt(1),
					BorderColor:  core.RGBA(0xd3a24b, 0.95),
					Hover:        &core.Style{Background: core.RGB(0xffe5a8)},
					Active:       &core.Style{Opacity: core.Alpha(0.82)},
				},
				Children: []core.Node{core.Text{
					ContentFunc: func() string { return localized("preview.back") },
					Style: core.Style{
						Color:      core.RGB(0x1f4b3d),
						FontSize:   sz(12.5),
						FontWeight: core.FontWeightMedium,
					},
				}},
			}
			subtitle := core.Text{
				TestID: "preview-subtitle",
				ContentFunc: func() string {
					if a.previewCategory != nil && a.previewCategory.Get() == previewCategoryCottage {
						return localized("preview.subtitle.cottage")
					}
					return localized("preview.subtitle")
				},
				Style: core.Style{
					Color:    core.RGB(0xcadbd0),
					FontSize: sz(10.5),
				},
			}
			hint := core.Text{
				TestID: "preview-hint",
				ContentFunc: func() string {
					return localized("preview.hint")
				},
				Style: core.Style{
					Color:    core.RGBA(0xf2e8cf, 0.80),
					FontSize: sz(10.0),
				},
			}

			// Asset-type tabs + shuffle. The active tab is filled gold and
			// the others stay translucent; Shuffle rearranges the selected type.
			type tabDef struct{ key, labelKey string }
			tabs := []tabDef{
				{previewCategoryMixed, "preview.cat.mixed"},
				{previewCategoryCottage, "preview.cat.cottage"},
			}
			tabRow := core.Dynamic(func(cx *core.Scope) core.Node {
				current := previewCategoryMixed
				if a.previewCategory != nil {
					current = a.previewCategory.Get()
				}
				children := make([]core.Node, 0, len(tabs)+1)
				for _, tab := range tabs {
					key := tab.key
					labelKey := tab.labelKey
					active := current == key
					st := core.Style{
						Padding:      core.Symmetric(pt(4), pt(9)),
						CornerRadius: pt(7),
						Background:   core.RGBA(0xf5e5bc, 0.10),
						BorderWidth:  pt(1),
						BorderColor:  core.RGBA(0xe8dcc0, 0.20),
						Hover:        &core.Style{Background: core.RGBA(0xf5e5bc, 0.20)},
						Active:       &core.Style{Opacity: core.Alpha(0.82)},
					}
					fg := uint32(0xf2e8cf)
					if active {
						st.Background = core.RGBA(0xfad99b, 0.96)
						st.BorderColor = core.RGBA(0xd3a24b, 0.95)
						st.Hover = &core.Style{Background: core.RGB(0xffe5a8)}
						fg = 0x1f4b3d
					}
					children = append(children, base.Button{
						TestID: "preview-cat-" + key,
						LabelFunc: func() string {
							return localized(labelKey)
						},
						OnPress: func(core.PressEvent) { a.setPreviewCategory(key) },
						Style:   st,
						Children: []core.Node{core.Text{
							ContentFunc: func() string { return localized(labelKey) },
							Style: core.Style{
								Color:      core.RGB(fg),
								FontSize:   sz(11.0),
								FontWeight: core.FontWeightMedium,
							},
						}},
					})
				}
				children = append(children, base.Button{
					TestID:    "preview-random",
					LabelFunc: func() string { return localized("preview.random") },
					OnPress:   func(core.PressEvent) { a.randomizePreview() },
					Style: core.Style{
						Padding:      core.Symmetric(pt(4), pt(9)),
						CornerRadius: pt(7),
						Background:   core.RGBA(0x47735f, 0.72),
						BorderWidth:  pt(1),
						BorderColor:  core.RGBA(0xffffff, 0.16),
						Hover:        &core.Style{Background: core.RGBA(0x5c8b75, 0.82)},
						Active:       &core.Style{Opacity: core.Alpha(0.8)},
					},
					Children: []core.Node{core.Text{
						ContentFunc: func() string { return localized("preview.random") },
						Style: core.Style{
							Color:      core.RGB(0xf7e8c2),
							FontSize:   sz(11.0),
							FontWeight: core.FontWeightMedium,
						},
					}},
				})
				return core.View{
					TestID:   "preview-tabs",
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: pt(5), MaxWidth: core.Pt(pt(640))},
					Children: children,
				}
			})

			hudStyle := core.Style{
				Position:        core.Absolute,
				Left:            core.Pt(pt(20)),
				Top:             core.Pt(barH + pt(10)),
				Direction:       core.Column,
				AlignItems:      core.AlignStart,
				Gap:             pt(6),
				Padding:         core.Edges{Top: pt(10), Right: pt(14), Bottom: pt(10), Left: pt(12)},
				Background:      core.RGBA(0x16342e, 0.82),
				BorderWidth:     pt(1),
				BorderColor:     core.RGBA(0xd6ad5d, 0.58),
				CornerRadius:    pt(10),
				ShadowColor:     core.RGBA(0x04110c, 0.40),
				ShadowOffset:    core.Point{Y: pt(4)},
				ShadowRadius:    pt(12),
				BackdropFilters: []core.Filter{core.Blur(pt(6))},
			}
			topRow := core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        pt(10),
				},
				Children: []core.Node{back, subtitle},
			}
			hudCard := ui.HoverCard("preview-hud", a.Hud.OnHover, hudStyle, topRow, tabRow, hint)

			seasonPanel := core.Show{
				When: func() bool {
					return a.previewSeasonOpen != nil && a.previewSeasonOpen.Get()
				},
				Then: func(cx *core.Scope) core.Node {
					cx.Cleanup(func() { delete(a.uiHover, "preview-season-panel") })
					st := ui.PaperCard()
					pi := desktop.TitleBar(cx)
					st.Position = core.Absolute
					st.Top = core.Pt(max(hud.TitleBarHeight, pi.Top) + 10)
					st.Right = core.Pt(pi.Right + 12)
					st.Gap = 9
					headerRow := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 10}
					closeBtn := base.Button{
						TestID:    "preview-season-close",
						LabelFunc: func() string { return localized("button.close") },
						OnPress: func(core.PressEvent) {
							if a.previewSeasonOpen != nil {
								a.previewSeasonOpen.Set(false)
							}
						},
						Style: core.Style{
							Padding:      core.All(4),
							CornerRadius: 7,
							Hover:        &core.Style{Background: core.RGB(ui.Track)},
						},
						Children: []core.Node{ui.Close.Icon(18)},
					}
					header := core.View{
						Style: headerRow,
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return localized("label.season") },
								Style: core.Style{
									Color:      core.RGB(ui.Pine),
									FontSize:   17,
									FontWeight: core.FontWeightMedium,
								},
							},
							closeBtn,
						},
					}
					children := []core.Node{header}
					for _, opt := range hud.SeasonOptions() {
						o := opt
						children = append(children, ui.ToggleButton(ui.ToggleButtonConfig{
							ID:    o.ID,
							Label: func() string { return localized(o.Key) },
							Icon:  o.Icon,
							Selected: func() bool {
								_ = a.previewSeason.Get()
								return a.previewSeasonValue() == o.Value
							},
							OnPress: func() { a.setPreviewSeason(o.Value) },
						}))
					}
					return ui.HoverCard("preview-season-panel", a.Hud.OnHover, st, children...)
				},
			}

			return core.View{
				TestID: "preview-screen",
				Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Width: core.Pct(100), Height: core.Pct(100)},
				Children: []core.Node{
					topBar,
					hudCard,
					seasonPanel,
				},
			}
		},
	}
}
