package app

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
	"valleyhaven/internal/app/newgame"

	"github.com/nsgo-dev/nsgo-game/pkg/l10n"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/app/worldname"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

const (
	// loadingMinDuration keeps the logo/progress animation on screen for at
	// least one second even when generation finishes sooner.
	loadingMinDuration = time.Second
	// loadingFadeDuration is the dissolve from the loading layer into the new
	// world once generation is complete and the minimum time has elapsed.
	loadingFadeDuration = 200 * time.Millisecond
)

var loadingStageKeys = [...]string{
	"loading.stepTerrain",
	"loading.stepWater",
	"loading.stepVegetation",
	"loading.stepSurface",
	"loading.stepPrepare",
}

// loadingPreviewFromEnv is a development/screenshot helper: setting
// VALLEYHAVEN_LOADING_PREVIEW=5s stretches the loading display and walks all
// stages over that duration so the animation can be inspected comfortably.
func loadingPreviewFromEnv() time.Duration {
	v := strings.TrimSpace(os.Getenv("VALLEYHAVEN_LOADING_PREVIEW"))
	if v == "" {
		return 0
	}
	if d, err := time.ParseDuration(v); err == nil && d > 0 {
		return d
	}
	return 0
}

type loadingEvent struct {
	token    uint64
	stage    int
	fraction float32
}

type loadingResult struct {
	token    uint64
	m        *mapgen.Map
	duration time.Duration
	err      error
}

func (a *valleyApp) bumpLoadingTick() {
	if a.loadingTick != nil {
		a.loadingTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// isLoading reports whether the new-game loading layer is covering the UI.
func (a *valleyApp) isLoading() bool { return a.loadingActive }

// startNewGameLoading begins full-map generation on a worker goroutine and
// shows the logo loading overlay. The session is only installed (and the
// autosave written) after generation finishes and the minimum display time has
// elapsed, so cancel/failure leaves any existing save untouched.
func (a *valleyApp) startNewGameLoading(params mapgen.Params, name worldname.Name) {
	if a.loadingActive {
		return
	}
	a.Hud.ClearUIHover()
	a.Gen.CancelAsync()
	a.Place.CancelTool()
	a.Hud.ShowPanel(panelNone)
	a.Gen.Transitioning = false
	a.render.CancelTransition()

	token := a.loadingSeq.Add(1)
	events := make(chan loadingEvent, 256)
	done := make(chan loadingResult, 1)
	a.loadingToken = token
	a.loadingEvents = events
	a.loadingDone = done
	a.loadingActive = true
	a.loadingFading = false
	a.loadingFadeStart = 0
	a.loadingStart = a.elapsed
	a.loadingStage = 0
	a.loadingProgress = 0.01
	a.loadingSeed = params.Seed
	a.loadingName = name
	a.loadingPreset = a.NewGame.Preset
	a.loadingParams = params
	a.loadingPreview = loadingPreviewFromEnv()
	a.loadingResult = nil
	a.loadingResultDuration = 0
	a.loadingResultReady = false
	a.bumpLoadingTick()
	paint := a.paintOptions()
	log.Printf("new game loading started: seed=%d preset=%d name=%q", params.Seed, a.NewGame.Preset, a.displayWorldName(name))

	go func() {
		defer func() {
			if r := recover(); r != nil {
				select {
				case done <- loadingResult{token: token, err: fmt.Errorf("generate: %v", r)}:
				default:
				}
			}
		}()
		start := time.Now()
		m, ok := mapgen.GenerateFullWithProgress(params, func() bool {
			return a.loadingSeq.Load() != token
		}, func(p mapgen.Progress) {
			select {
			case events <- loadingEvent{token: token, stage: int(p.Stage), fraction: p.Fraction}:
			default:
			}
		}, nil, paint)
		if !ok || m == nil {
			return
		}
		select {
		case done <- loadingResult{token: token, m: m, duration: time.Since(start)}:
		default:
		}
	}()
}

// pumpLoading drains progress events and the generation result, advances the
// minimum-time hold, and drives the fade into the world. It runs once per loop
// step before input handling.
func (a *valleyApp) pumpLoading() {
	if !a.loadingActive {
		return
	}
	defer a.bumpLoadingTick()
	token := a.loadingToken

	if !a.loadingFading {
		minDuration := loadingMinDuration
		if a.loadingPreview > 0 {
			minDuration = a.loadingPreview
		}
		if a.loadingEvents != nil {
		events:
			for {
				select {
				case ev := <-a.loadingEvents:
					if ev.token != token || a.loadingResultReady {
						continue
					}
					stage := ev.stage
					if stage < 0 {
						stage = 0
					}
					if stage >= len(loadingStageKeys) {
						stage = len(loadingStageKeys) - 1
					}
					if stage > a.loadingStage {
						a.loadingStage = stage
					}
					if ev.fraction > a.loadingProgress {
						a.loadingProgress = ev.fraction
					}
				default:
					break events
				}
			}
		}
		if !a.loadingResultReady && a.loadingDone != nil {
			select {
			case res := <-a.loadingDone:
				if res.token == token {
					if res.err != nil {
						a.failLoading(res.err)
						return
					}
					if res.m != nil {
						a.loadingResult = res.m
						a.loadingResultDuration = res.duration
						a.loadingResultReady = true
						if a.loadingPreview <= 0 {
							a.loadingStage = len(loadingStageKeys) - 1
							if a.loadingProgress < 0.94 {
								a.loadingProgress = 0.94
							}
						}
					}
				}
			default:
			}
		}
		if a.loadingPreview > 0 {
			// Development preview: walk every stage evenly across the whole
			// preview window instead of showing real sub-second milestones.
			frac := float32((a.elapsed - a.loadingStart) / a.loadingPreview)
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			stage := int(frac * float32(len(loadingStageKeys)))
			if stage >= len(loadingStageKeys) {
				stage = len(loadingStageKeys) - 1
			}
			if frac < 0.05 {
				stage = 0
			}
			a.loadingStage = stage
			if p := 0.04 + 0.93*frac; p > a.loadingProgress {
				a.loadingProgress = p
			}
		}
		if !a.loadingResultReady {
			return
		}
		if a.loadingPreview <= 0 {
			// Fill 94% -> 100% smoothly across the minimum display window so a
			// fast generation never appears stuck while waiting.
			minFrac := float32((a.elapsed - a.loadingStart) / minDuration)
			if minFrac < 0 {
				minFrac = 0
			}
			if minFrac > 1 {
				minFrac = 1
			}
			if p := 0.94 + 0.06*minFrac; p > a.loadingProgress {
				a.loadingProgress = p
			}
		}
		if a.elapsed-a.loadingStart >= minDuration {
			a.beginLoadingFade()
		}
		return
	}

	if a.elapsed-a.loadingFadeStart >= loadingFadeDuration {
		a.finishLoading()
	}
}

func (a *valleyApp) beginLoadingFade() {
	if a.loadingFading || a.loadingResult == nil {
		return
	}
	// Invalidate any late worker callbacks; the map is complete.
	a.loadingSeq.Add(1)
	a.loadingFading = true
	a.loadingFadeStart = a.elapsed
	a.loadingProgress = 1
	a.loadingStage = len(loadingStageKeys) - 1

	m := a.loadingResult
	genTime := a.loadingResultDuration

	a.Gen.CancelAsync()
	a.Place.CancelTool()
	a.Hud.ShowPanel(panelNone)
	a.Gen.Transitioning = false
	a.render.CancelTransition()
	a.installSessionMap(modeGame, m, genTime, defaultSaveSlot, true, a.loadingName)
	a.NewGame.Open.Set(false)
	a.NewGame.SeedFocused.Set(false)
	a.NewGame.SeedReplace = false
	a.NewGame.SetError("")
	a.NewGame.Bump()
	a.setTitle(false, "")
	log.Printf("new game loading ready: seed=%d name=%q generate=%s elapsed=%s",
		m.Params.Seed, a.displayWorldName(a.worldName), genTime.Round(time.Millisecond), (a.elapsed - a.loadingStart).Round(time.Millisecond))
}

func (a *valleyApp) finishLoading() {
	a.loadingActive = false
	a.loadingFading = false
	a.loadingFadeStart = 0
	a.loadingEvents = nil
	a.loadingDone = nil
	a.loadingResult = nil
	a.loadingResultReady = false
	a.loadingProgress = 0
	a.loadingStage = 0
	a.loadingPreview = 0
	a.loadingName = worldname.Name{}
	log.Printf("new game loading finished: seed=%d name=%q", a.params.Seed, a.displayWorldName(a.worldName))
}

// cancelLoading aborts generation and returns to the new-game setup card with
// all selections intact. It is unavailable once the fade into the world began.
func (a *valleyApp) cancelLoading() {
	if !a.loadingActive || a.loadingFading {
		return
	}
	a.loadingSeq.Add(1)
	a.loadingActive = false
	a.loadingFading = false
	a.loadingFadeStart = 0
	a.loadingEvents = nil
	a.loadingDone = nil
	a.loadingResult = nil
	a.loadingResultReady = false
	a.loadingProgress = 0
	a.loadingStage = 0
	a.loadingPreview = 0
	a.loadingName = worldname.Name{}
	a.Hud.ClearUIHover()
	a.bumpLoadingTick()
	log.Printf("new game loading cancelled")
}

func (a *valleyApp) failLoading(err error) {
	if !a.loadingActive {
		return
	}
	a.loadingSeq.Add(1)
	a.loadingActive = false
	a.loadingFading = false
	a.loadingFadeStart = 0
	a.loadingEvents = nil
	a.loadingDone = nil
	a.loadingResult = nil
	a.loadingResultReady = false
	a.loadingProgress = 0
	a.loadingStage = 0
	a.loadingPreview = 0
	name := a.loadingName
	a.loadingName = worldname.Name{}
	a.NewGame.SetError(a.t("loading.failed"))
	a.NewGame.Bump()
	a.bumpLoadingTick()
	log.Printf("new game loading failed: seed=%d name=%q %v", a.loadingSeed, a.displayWorldName(name), err)
}

// loadingOverlayStyle is the static full-screen backdrop behind the loading
// logo; only its opacity is bound per frame.
func loadingOverlayStyle() core.Style {
	return core.Style{
		Position:       core.Absolute,
		Top:            core.Pt(0),
		Right:          core.Pt(0),
		Bottom:         core.Pt(0),
		Left:           core.Pt(0),
		ZIndex:         60,
		Direction:      core.Column,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Gap:            18,
		Background:     core.RGB(ui.Pine),
		Gradients: []core.Gradient{
			core.RadialGradient(
				core.RGBA(0x3d6759, 0.92),
				core.RGBA(ui.Pine, 0.96),
				core.RGBA(0x0a1c18, 1),
			),
		},
	}
}

// loadingView draws the full-screen app-icon loading animation above the title
// card and below any debug overlay. The node tree is static; only style and
// text bindings read loadingTick so the decoded app icon stays mounted instead
// of reloading/flickering every frame.
func (a *valleyApp) loadingView() core.Node {
	return core.Show{
		When: func() bool {
			if a.loadingTick != nil {
				_ = a.loadingTick.Get()
			}
			return a.loadingActive
		},
		Then: func(cx *core.Scope) core.Node { return a.loadingOverlay() },
	}
}

func (a *valleyApp) loadingOverlay() core.Node {
	localized := func(key string) string { return a.t(key) }
	snapshot := func() (t, opacity float32, stage int, progress float32) {
		if a.loadingTick != nil {
			_ = a.loadingTick.Get()
		}
		t = float32((a.elapsed - a.loadingStart).Seconds())
		if t < 0 {
			t = 0
		}
		opacity = 1
		if a.loadingFading {
			p := float32((a.elapsed - a.loadingFadeStart) / loadingFadeDuration)
			if p < 0 {
				p = 0
			}
			if p > 1 {
				p = 1
			}
			opacity = 1 - p*p*(3-2*p)
		}
		stage = a.loadingStage
		if stage < 0 {
			stage = 0
		}
		if stage >= len(loadingStageKeys) {
			stage = len(loadingStageKeys) - 1
		}
		progress = a.loadingProgress
		if progress < 0.01 {
			progress = 0.01
		}
		if progress > 1 {
			progress = 1
		}
		return
	}
	stageKey := func() string {
		_, _, stage, _ := snapshot()
		if a.locale != nil {
			_ = a.locale.Get()
		}
		return localized(loadingStageKeys[stage])
	}

	// Stable app-icon image (no per-frame rebuilding): the parent wrapper only
	// animates its transform, so the platform keeps the decoded bitmap.
	var logo core.Node
	if len(a.cfg.IconPNG) > 0 {
		logo = core.Image{
			TestID:     "loading-logo-image",
			Source:     core.ImageSource{Data: a.cfg.IconPNG, Size: core.Size{Width: 1024, Height: 1024}},
			ResizeMode: core.Contain,
			Style:      core.Style{Width: core.Pt(150), Height: core.Pt(150)},
		}
	} else {
		logo = core.View{
			TestID:   "loading-logo-fallback",
			Style:    core.Style{Width: core.Pt(150), Height: core.Pt(150), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{ui.Valley.Icon(144)},
		}
	}
	logoMotion := core.View{
		TestID: "loading-logo-image-wrap",
		StyleFunc: func() core.Style {
			t, _, _, _ := snapshot()
			return core.Style{
				Width:  core.Pt(150),
				Height: core.Pt(150),
				Transform: core.Transform{
					Scale:      1.0 + 0.028*float32(math.Sin(float64(t*2.5+0.8))),
					TranslateY: core.Points(3.5 * float32(math.Sin(float64(t*1.65)))),
				},
			}
		},
		Children: []core.Node{logo},
	}
	logoArea := core.View{
		TestID: "loading-logo",
		Style: core.Style{
			Width:          core.Pt(224),
			Height:         core.Pt(224),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{
			core.View{
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					t, _, _, _ := snapshot()
					return core.Style{
						Position:     core.Absolute,
						Width:        core.Pt(188),
						Height:       core.Pt(188),
						CornerRadius: 94,
						Gradients: []core.Gradient{core.RadialGradient(
							core.RGBA(ui.Gold, 0.34),
							core.RGBA(ui.Gold, 0.10),
							core.RGBA(ui.Gold, 0.0),
						)},
						Transform: core.Transform{Scale: 1.05 + 0.07*float32(math.Sin(float64(t*2.5)))},
					}
				},
			},
			core.View{
				PointerEvents: core.PointerEventsNone,
				Style: core.Style{
					Position:     core.Absolute,
					Width:        core.Pt(204),
					Height:       core.Pt(204),
					CornerRadius: 102,
					BorderWidth:  2,
					BorderColor:  core.RGBA(ui.Gold, 0.28),
				},
			},
			core.View{
				PointerEvents: core.PointerEventsNone,
				StyleFunc: func() core.Style {
					t, _, _, _ := snapshot()
					return core.Style{
						Position: core.Absolute,
						Width:    core.Pt(204),
						Height:   core.Pt(204),
						Transform: core.Transform{
							Rotate: float32(math.Mod(float64(t*135), 360)),
						},
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Position:     core.Absolute,
							Top:          core.Pt(-4),
							Left:         core.Pt(96),
							Width:        core.Pt(12),
							Height:       core.Pt(12),
							CornerRadius: 6,
							Background:   core.RGB(ui.Gold),
							ShadowColor:  core.RGBA(ui.Gold, 0.85),
							ShadowRadius: 9,
						},
					},
				},
			},
			logoMotion,
		},
	}

	bar := core.View{
		TestID: "loading-progress",
		Style: core.Style{
			Width:        core.Pt(320),
			Height:       core.Pt(8),
			Background:   core.RGBA(0x0c1f1b, 0.72),
			BorderWidth:  1,
			BorderColor:  core.RGBA(ui.Gold, 0.26),
			CornerRadius: 4,
			Overflow:     core.Hidden,
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
		},
		Children: []core.Node{
			core.View{
				TestID: "loading-progress-fill",
				StyleFunc: func() core.Style {
					_, _, _, progress := snapshot()
					return core.Style{
						Width:        core.Pct(progress * 100),
						Height:       core.Pt(8),
						CornerRadius: 4,
						Gradients: []core.Gradient{core.LinearGradient(90,
							core.RGBA(0xffe19a, 1),
							core.RGBA(ui.Gold, 1),
							core.RGBA(ui.Brass, 1),
						)},
						ShadowColor:  core.RGBA(ui.Gold, 0.55),
						ShadowRadius: 6,
					}
				},
			},
		},
	}

	stageRow := core.View{
		Style: core.Style{
			Width:          core.Pt(320),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
		},
		Children: []core.Node{
			core.Text{
				TestID:      "loading-stage",
				ContentFunc: stageKey,
				Style:       core.Style{Color: core.RGB(ui.PaperLight), FontSize: 15, FontWeight: core.FontWeightMedium},
			},
			core.Text{
				TestID: "loading-percent",
				ContentFunc: func() string {
					_, _, _, progress := snapshot()
					percent := int(progress*100 + 0.5)
					if percent > 100 {
						percent = 100
					}
					return strconv.Itoa(percent) + "%"
				},
				Style: core.Style{Color: core.RGB(ui.Gold), FontSize: 13, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
			},
		},
	}

	summaryRow := core.View{
		Style: core.Style{
			Width:          core.Pt(320),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
		},
		Children: []core.Node{
			core.Text{
				TestID: "loading-summary",
				ContentFunc: func() string {
					if a.locale != nil {
						_ = a.locale.Get()
					}
					terrainKey := "loading.customTerrain"
					if key := newgame.PresetLocalizationKey(a.loadingPreset); key != "" {
						terrainKey = key
					}
					name := a.displayWorldName(a.loadingName)
					if name == "" {
						name = localized("newGame.unnamed")
					}
					return a.t("loading.seedSummary",
						l10n.Param("name", name),
						l10n.Param("seed", strconv.FormatUint(a.loadingSeed, 10)),
						l10n.Param("terrain", localized(terrainKey)))
				},
				Style: core.Style{Color: core.RGB(ui.Mint), FontSize: 11, Opacity: core.Alpha(0.86)},
			},
		},
	}

	cancelButton := base.Button{
		TestID:    "loading-cancel",
		LabelFunc: func() string { return localized("loading.cancel") },
		OnPress:   func(core.PressEvent) { a.cancelLoading() },
		Disabled:  func() bool { return a.loadingFading },
		Style: core.Style{
			Height:         core.Pt(32),
			MinWidth:       core.Pt(112),
			Padding:        core.Symmetric(0, 16),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Background:     core.RGBA(ui.PaperLight, 0.06),
			BorderWidth:    1,
			BorderColor:    core.RGBA(ui.Mint, 0.36),
			CornerRadius:   9,
			Hover:          &core.Style{Background: core.RGBA(ui.PaperLight, 0.13)},
			Active:         &core.Style{Opacity: core.Alpha(0.72)},
			Disabled:       &core.Style{Opacity: core.Alpha(0.25)},
		},
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		Children: []core.Node{core.Text{
			ContentFunc: func() string { return localized("loading.cancel") },
			Style:       core.Style{Color: core.RGB(ui.PaperLight), FontSize: 12, FontWeight: core.FontWeightNormal},
		}},
	}

	overlay := core.View{
		TestID: "loading-screen",
		Desktop: core.DesktopViewProps{
			WindowDrag: core.WindowDragOn,
		},
		StyleFunc: func() core.Style {
			_, opacity, _, _ := snapshot()
			st := loadingOverlayStyle()
			st.Opacity = core.Alpha(opacity)
			return st
		},
		Children: []core.Node{
			logoArea,
			core.View{
				Style: core.Style{Gap: 10, AlignItems: core.AlignCenter},
				Children: []core.Node{
					stageRow,
					bar,
					summaryRow,
				},
			},
			cancelButton,
		},
	}
	return overlay
}
