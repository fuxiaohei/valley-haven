package app

import (
	"log"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/ui"
)

// Asset Preview is an isolated title-screen viewer for experimental vegetation
// designs. It deliberately shares no geometry with the live map's natural
// props: the in-game trees, shrubs and grass remain untouched. Category tabs
// show several randomized individuals of each tree/shrub/grass archetype.

type previewCameraPreset struct {
	minDist, maxDist, focusY float32
	targetX, targetZ         float32
	dist, pitch, yaw         float32
	panX, panZ               float32
}

func previewCameraPresetFor(category string) previewCameraPreset {
	// All category scenes show the original assets on the left and the
	// experimental designs on the right under the same light and camera, so
	// yaw is kept straight-on and distances frame both groups side by side.
	switch category {
	case "broadleaf":
		return previewCameraPreset{minDist: 26, maxDist: 120, focusY: 2.6, targetX: 0, targetZ: -0.3, dist: 50, pitch: 0.64, yaw: 0, panX: 27, panZ: 13}
	case "conifer":
		return previewCameraPreset{minDist: 20, maxDist: 135, focusY: 3.7, targetX: 0, targetZ: 0, dist: 56, pitch: 0.66, yaw: 0, panX: 25, panZ: 19}
	case "shrub":
		return previewCameraPreset{minDist: 7, maxDist: 45, focusY: 0.65, targetX: 0, targetZ: 0, dist: 24, pitch: 0.60, yaw: 0, panX: 13, panZ: 6}
	case "grass":
		return previewCameraPreset{minDist: 3.5, maxDist: 28, focusY: 0.40, targetX: 0, targetZ: 0, dist: 15.5, pitch: 0.56, yaw: 0, panX: 13, panZ: 4}
	case "compare":
		return previewCameraPreset{minDist: 16, maxDist: 75, focusY: 1.9, targetX: 0, targetZ: -0.2, dist: 35, pitch: 0.62, yaw: 0, panX: 15, panZ: 9}
	default: // mixed
		return previewCameraPreset{minDist: 16, maxDist: 120, focusY: 2.7, targetX: 0, targetZ: 0, dist: 50, pitch: 0.64, yaw: 0, panX: 26, panZ: 11}
	}
}

func (a *valleyApp) currentPreviewCategory() string {
	if a.previewCategory != nil {
		if cat := a.previewCategory.GetUntracked(); cat != "" {
			return cat
		}
	}
	return "mixed"
}

func (a *valleyApp) previewActive() bool {
	return a.previewOpen != nil && a.previewOpen.GetUntracked() && a.titleOpen != nil && a.titleOpen.GetUntracked()
}

func (a *valleyApp) resetPreviewCamera(category string) {
	if a.previewCam == nil {
		a.previewCam = camera.NewCamera()
	}
	p := previewCameraPresetFor(category)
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
	p := previewCameraPresetFor(a.currentPreviewCategory())
	c.TargetX = max(-p.panX, min(p.panX, c.TargetX))
	c.TargetZ = max(-p.panZ, min(p.panZ, c.TargetZ))
	c.Clamp()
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
	a.resetPreviewCamera(a.currentPreviewCategory())
	a.previewOpen.Set(true)
	log.Printf("asset preview opened: category=%s seed=%d", a.currentPreviewCategory(), a.previewSeed)
}

func (a *valleyApp) closeAssetsPreview() {
	if a.previewOpen == nil {
		return
	}
	if a.previewOpen.GetUntracked() {
		log.Printf("asset preview closed")
	}
	a.previewOpen.Set(false)
	a.dragging = false
	a.pinchScale = 0
	a.Hud.ClearUIHover()
}

func (a *valleyApp) setPreviewCategory(category string) {
	if a.previewCategory != nil {
		a.previewCategory.Set(category)
	}
	a.resetPreviewCamera(category)
	a.dragging = false
	a.pinchScale = 0
	a.Hud.ClearUIHover()
}

func (a *valleyApp) randomizePreview() {
	a.previewSeed++
	if a.previewSeed == 0 {
		a.previewSeed = 1
	}
	log.Printf("asset preview shuffled: category=%s seed=%d", a.currentPreviewCategory(), a.previewSeed)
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
			cx.Cleanup(func() { delete(a.uiHover, "preview-hud") })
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
			title := core.Text{
				TestID:      "preview-title",
				ContentFunc: func() string { return localized("preview.title") },
				Style: core.Style{
					Color:      core.RGB(0xf7e8c2),
					FontSize:   sz(15.5),
					FontWeight: core.FontWeightBold,
				},
			}
			subtitle := core.Text{
				TestID:      "preview-subtitle",
				ContentFunc: func() string { return localized("preview.subtitle") },
				Style: core.Style{
					Color:    core.RGB(0xcadbd0),
					FontSize: sz(10.5),
				},
			}
			hint := core.Text{
				TestID: "preview-hint",
				ContentFunc: func() string {
					return localized("preview.compareHint")
				},
				Style: core.Style{
					Color:    core.RGBA(0xf2e8cf, 0.80),
					FontSize: sz(10.0),
				},
			}

			// Category tabs + shuffle. Each button is a plain text pill; the
			// selected category is filled gold and the others stay translucent.
			type tabDef struct{ key, labelKey string }
			tabs := []tabDef{
				{"mixed", "preview.cat.mixed"},
				{"broadleaf", "preview.cat.broadleaf"},
				{"conifer", "preview.cat.conifer"},
				{"shrub", "preview.cat.shrub"},
				{"grass", "preview.cat.grass"},
				{"compare", "preview.cat.compare"},
			}
			tabRow := core.Dynamic(func(cx *core.Scope) core.Node {
				current := "mixed"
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
				Top:             core.Pt(pt(18)),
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
				Children: []core.Node{
					back,
					core.View{
						Style:    core.Style{Direction: core.Column, Gap: pt(1)},
						Children: []core.Node{title, subtitle},
					},
				},
			}
			hud := ui.HoverCard("preview-hud", a.Hud.OnHover, hudStyle, topRow, tabRow, hint)
			return core.View{
				TestID: "preview-screen",
				Style:  core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Width: core.Pct(100), Height: core.Pct(100)},
				Children: []core.Node{
					hud,
				},
			}
		},
	}
}
