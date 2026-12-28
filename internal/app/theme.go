package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render"
	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/catalog"
	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/ui"
)

// themeStorageKey is a standalone versioned presentation setting. Saves and
// map Params never carry the theme: the same world keeps its seed, geometry,
// structures and clock and is simply repainted.
const themeStorageKey = "valleyhaven.theme.v1"

type themeSwitchResult struct {
	token uint64
	m     *mapgen.Map
	err   error
}

type themeSwitchState struct {
	token   uint64
	id      theme.ID
	bundle  kit.Bundle
	result  chan themeSwitchResult
	started time.Time
}

// initTheme selects the startup presentation theme from the development env
// override. The persisted setting is applied later, once storage exists.
func (a *valleyApp) initTheme() {
	if raw := strings.TrimSpace(strings.ToLower(os.Getenv("VALLEYHAVEN_THEME"))); raw != "" {
		id := theme.ID(raw)
		bundle, err := catalog.Resolve(id)
		if err == nil {
			a.themeEnvLocked = true
			a.applyThemeState(id, bundle)
			return
		}
		log.Printf("theme override %q rejected: %v; continuing with saved/default theme", raw, err)
	}
	bundle, _ := catalog.Resolve(theme.Valley)
	a.applyThemeState(theme.Valley, bundle)
}

func (a *valleyApp) applyThemeState(id theme.ID, bundle kit.Bundle) {
	a.themeID = id
	a.themeBundle = bundle
	a.render.SetTheme(bundle)
	ui.ApplySkin(bundle.UI)
}

func (a *valleyApp) paintOptions() mapgen.PaintOptions {
	if a.themeBundle.Palette.IsZero() {
		return mapgen.PaintOptions{ThemeID: theme.Valley, Palette: theme.ValleyPalette()}
	}
	return mapgen.PaintOptions{ThemeID: a.themeID, Palette: a.themeBundle.Palette}
}

func (a *valleyApp) themeKit() kit.Bundle { return a.themeBundle }

// loadStoredTheme applies the saved presentation choice once the scope storage
// exists. An env override wins and locks the setting for this process.
func (a *valleyApp) loadStoredTheme() {
	if a.themeEnvLocked || a.storage == (core.Storage{}) {
		return
	}
	raw, ok := a.storage.GetItem(themeStorageKey)
	if !ok {
		return
	}
	id := theme.ID(strings.TrimSpace(strings.ToLower(raw)))
	if id == "" || id == a.themeID {
		return
	}
	desc, ok := catalog.Lookup(id)
	if !ok {
		log.Printf("saved theme %q rejected: unknown theme; using %s", raw, a.themeID)
		return
	}
	if desc.Development && !a.themeDevEnabled() {
		log.Printf("saved development theme %q ignored outside dev mode; using %s", raw, a.themeID)
		return
	}
	bundle, err := catalog.Resolve(id)
	if err != nil {
		log.Printf("saved theme %q rejected: %v; using %s", raw, err, a.themeID)
		return
	}
	a.applyThemeState(id, bundle)
	if a.mapData == nil {
		return
	}
	start := time.Now()
	m := mapgen.Generate(a.params, a.paintOptions())
	if m == nil {
		return
	}
	a.mapData = m
	a.params = m.Params
	a.mapDuration = time.Since(start)
	a.mapRev++
	if a.cam != nil {
		a.cam.SetWorld(m.Params.Layout().Half)
	}
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.logMap("theme map loaded", string(id))
}

// themePersistFailure is a test-only hook for the settings-write rollback
// path. Production leaves it nil.
var themePersistFailure func(theme.ID) error

// themePrepareFailure is a test-only hook for the candidate-resource
// preparation failure path, after the candidate has been built and before the
// setting is persisted. Production leaves it nil.
var themePrepareFailure func() error

func (a *valleyApp) persistTheme(id theme.ID) error {
	if a.storage == (core.Storage{}) {
		return nil
	}
	if themePersistFailure != nil {
		if err := themePersistFailure(id); err != nil {
			return fmt.Errorf("save theme setting: %w", err)
		}
	}
	if err := a.storage.SetItem(themeStorageKey, string(id)); err != nil {
		return fmt.Errorf("save theme setting: %w", err)
	}
	return nil
}

// themeSwitchBlockReason returns why a theme repaint cannot start right now.
// Season generation/transitions, terrain previews and an active brush stroke
// own the current params/map pair; a theme request must not cancel them.
func (a *valleyApp) themeSwitchBlockReason() error {
	if a.themeEnvLocked {
		return fmt.Errorf("theme is locked by VALLEYHAVEN_THEME")
	}
	if a.loadingActive {
		return errors.New("cannot switch theme while a world is loading")
	}
	if a.Gen.SeasonPending || a.Gen.Transitioning {
		return errors.New("cannot switch theme while a season change is pending")
	}
	if a.Gen.PreviewScheduled || a.Gen.PreviewDirty {
		return errors.New("cannot switch theme while a terrain preview is pending")
	}
	if a.Place.PaintActive {
		return errors.New("cannot switch theme while painting")
	}
	if a.mapData != nil && (a.mapData.Params != a.params || a.mapData.AlbedoResolution() != a.params.Layout().AlbedoSize) {
		return errors.New("cannot switch theme while map generation is pending")
	}
	return nil
}

// startThemeSwitch begins a theme repaint on the background generator. The
// active map, session, camera and settings stay untouched until the result is
// committed from the main loop. A second request or cancel increments the
// sequence and late results are ignored.
func (a *valleyApp) startThemeSwitch(id theme.ID) error {
	id = theme.ID(strings.TrimSpace(strings.ToLower(string(id))))
	if id == a.themeID {
		return nil
	}
	if err := a.themeSwitchBlockReason(); err != nil {
		return err
	}
	bundle, err := catalog.Resolve(id)
	if err != nil {
		return err
	}
	if a.themeSwitching != nil {
		a.cancelThemeSwitch()
	}
	if a.Settings != nil {
		a.Settings.Close()
	}
	a.themeSwitchFailed = false

	token := a.themeSwitchSeq.Add(1)
	state := &themeSwitchState{
		token:   token,
		id:      id,
		bundle:  bundle,
		result:  make(chan themeSwitchResult, 1),
		started: time.Now(),
	}
	a.themeSwitching = state
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	params := a.params
	paint := mapgen.PaintOptions{ThemeID: id, Palette: bundle.Palette}
	go func() {
		res := themeSwitchResult{token: token}
		func() {
			defer func() {
				if r := recover(); r != nil {
					res.err = fmt.Errorf("theme generation: %v", r)
				}
			}()
			m, ok := mapgen.GenerateCancelable(params, mapgen.DetailFull, func() bool {
				return a.themeSwitchSeq.Load() != token
			}, paint)
			if ok {
				res.m = m
			}
		}()
		state.result <- res
	}()
	return nil
}

// cancelThemeSwitch abandons a pending repaint without touching the active
// world. The worker may still finish its CPU work, but its result is dropped.
func (a *valleyApp) cancelThemeSwitch() {
	if a.themeSwitching == nil {
		return
	}
	a.themeSwitchSeq.Add(1)
	a.themeSwitching = nil
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	log.Printf("theme switch cancelled")
}

// failThemeSwitch is the single terminal failure path for both background
// generation and candidate commit. It clears any loading state before the
// caller drops themeSwitching, shows a dismissible failure notice and bumps the
// map signal so the overlay is removed on the very next view evaluation.
func (a *valleyApp) failThemeSwitch(err error) {
	log.Printf("theme switch failed: %v", err)
	a.themeSwitchFailed = true
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// pumpThemeSwitch is called once per main-loop step. It commits only after the
// worker returned a full map, a candidate Renderer compiled and the setting
// was persisted; failures release the candidate and keep the current world.
func (a *valleyApp) pumpThemeSwitch() {
	st := a.themeSwitching
	if st == nil {
		return
	}
	select {
	case res := <-st.result:
		if a.themeSwitching != st || res.token != st.token || a.themeSwitchSeq.Load() != st.token {
			return
		}
		a.themeSwitching = nil
		if res.err != nil {
			a.failThemeSwitch(res.err)
			return
		}
		if res.m == nil {
			a.failThemeSwitch(errors.New("theme map regeneration returned no map"))
			return
		}
		if err := a.installThemeMap(st.id, st.bundle, res.m, time.Since(st.started)); err != nil {
			a.failThemeSwitch(err)
			return
		}
	default:
	}
}

// installThemeMap commits a generated themed map. It first builds a complete
// candidate renderer (so a shader compile failure leaves the old frame
// untouched), then persists the setting and only then swaps references.
func (a *valleyApp) installThemeMap(id theme.ID, bundle kit.Bundle, m *mapgen.Map, elapsed time.Duration) error {
	if m == nil {
		return errors.New("theme map regeneration failed")
	}
	if a.gpuDevice != nil && a.cx != nil {
		next := &render.Renderer{}
		next.SetTheme(bundle)
		w, h := a.gpuDevice.SurfaceSize()
		if err := next.Setup(a.cx, a.gpuDevice, w, h); err != nil {
			next.Close()
			return fmt.Errorf("theme GPU setup: %w", err)
		}
		// Setup only compiles base resources. Upload the complete candidate
		// map (terrain, instances, structures, shadows and LODs) before the
		// setting or the live renderer is allowed to change.
		viewW, viewH := a.viewW, a.viewH
		if viewW <= 0 || viewH <= 0 {
			viewW, viewH = float32(w), float32(h)
		}
		cam := a.cam.Frame(float32(w)/float32(h), viewW, viewH)
		if err := next.PrepareMap(a.gpuDevice, m, a.mapRev+1, cam, w, h); err != nil {
			next.Close()
			return fmt.Errorf("theme GPU map prepare: %w", err)
		}
		if themePrepareFailure != nil {
			if err := themePrepareFailure(); err != nil {
				next.Close()
				return fmt.Errorf("theme map prepare: %w", err)
			}
		}
		if err := a.persistTheme(id); err != nil {
			next.Close()
			return err
		}
		old := a.render
		a.render = next
		a.themeID, a.themeBundle = id, bundle
		ui.ApplySkin(bundle.UI)
		old.Close()
	} else {
		if themePrepareFailure != nil {
			if err := themePrepareFailure(); err != nil {
				return fmt.Errorf("theme map prepare: %w", err)
			}
		}
		if err := a.persistTheme(id); err != nil {
			return err
		}
		a.applyThemeState(id, bundle)
	}

	a.mapData = m
	a.params = m.Params
	a.mapDuration = elapsed
	a.mapRev++
	if a.cam != nil {
		a.cam.SetWorld(m.Params.Layout().Half)
	}
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	a.logMap("theme switched", string(id))
	if a.Settings != nil {
		a.Settings.Bump()
	}
	return nil
}

// switchTheme is the synchronous test/review helper. The interactive settings
// entry uses startThemeSwitch/pumpThemeSwitch so generation never blocks input.
func (a *valleyApp) switchTheme(id theme.ID) error {
	id = theme.ID(strings.TrimSpace(strings.ToLower(string(id))))
	if id == a.themeID {
		return nil
	}
	if err := a.themeSwitchBlockReason(); err != nil {
		return err
	}
	bundle, err := catalog.Resolve(id)
	if err != nil {
		return err
	}
	a.cancelThemeSwitch()
	if a.Settings != nil {
		a.Settings.Close()
	}
	a.themeSwitchFailed = false

	start := time.Now()
	m, ok := mapgen.GenerateCancelable(a.params, mapgen.DetailFull, nil, mapgen.PaintOptions{ThemeID: id, Palette: bundle.Palette})
	if !ok {
		return errors.New("theme map regeneration failed")
	}
	return a.installThemeMap(id, bundle, m, time.Since(start))
}

// themeSwitchView shows a blocking, cancelable state while the candidate map
// is generated in the background. It intentionally covers the old world so
// no partially-themed frame can be mistaken for the committed result.
func (a *valleyApp) themeSwitchView() core.Node {
	return core.Show{
		When: func() bool {
			if a.mapTick != nil {
				_ = a.mapTick.Get()
			}
			return a.themeSwitching != nil
		},
		Then: func(cx *core.Scope) core.Node {
			target := ""
			if a.themeSwitching != nil {
				target = a.t("theme." + string(a.themeSwitching.id))
			}
			return core.View{
				TestID: "theme-switch-overlay",
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(0),
					Left:           core.Pt(0),
					Right:          core.Pt(0),
					Bottom:         core.Pt(0),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Background:     core.RGBA(0x081814, 0.46),
				},
				Children: []core.Node{
					core.View{
						TestID: "theme-switch-card",
						Style: core.Style{
							Padding:      core.All(22),
							CornerRadius: 14,
							BorderWidth:  1.5,
							BorderColor:  core.RGBA(ui.Brass, 0.9),
							Background:   core.RGBA(ui.Paper, 0.97),
							AlignItems:   core.AlignCenter,
						},
						Children: []core.Node{
							core.Text{Content: a.t("theme.switching"), Style: core.Style{Color: core.RGB(ui.Pine), FontSize: 20, FontWeight: core.FontWeightSemibold}},
							core.Text{Content: target, Style: core.Style{Color: core.RGB(ui.Brown), FontSize: 14, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: core.Points(6)}}},
							core.Text{Content: a.t("theme.switching.hint"), Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 12, Margin: core.Edges{Top: core.Points(8)}}},
						},
					},
				},
			}
		},
	}
}

// themeSwitchFailureView is a compact, dismissible failure notice. It is
// separate from themeSwitchView so a failed commit can never leave the
// blocking loading overlay on screen.
func (a *valleyApp) themeSwitchFailureView() core.Node {
	return core.Show{
		When: func() bool {
			if a.mapTick != nil {
				_ = a.mapTick.Get()
			}
			return a.themeSwitchFailed && a.themeSwitching == nil
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "theme-switch-failure",
				Style: core.Style{
					Position:   core.Absolute,
					Top:        core.Pt(24),
					Left:       core.Pt(0),
					Right:      core.Pt(0),
					AlignItems: core.AlignCenter,
				},
				Children: []core.Node{
					core.View{
						TestID: "theme-switch-failure-card",
						Style: core.Style{
							Padding:      core.All(16),
							CornerRadius: 12,
							BorderWidth:  1.5,
							BorderColor:  core.RGBA(ui.Brass, 0.95),
							Background:   core.RGBA(ui.Paper, 0.98),
							AlignItems:   core.AlignCenter,
							ShadowColor:  core.RGBA(0x081814, 0.32),
							ShadowOffset: core.Point{Y: 3},
							ShadowRadius: 12,
						},
						Children: []core.Node{
							core.Text{Content: a.t("theme.switching.failed"), Style: core.Style{Color: core.RGB(ui.Pine), FontSize: 16, FontWeight: core.FontWeightSemibold}},
							core.Text{Content: a.t("theme.switching.failed.hint"), Style: core.Style{Color: core.RGB(ui.BrownMuted), FontSize: 12, Margin: core.Edges{Top: core.Points(6)}}},
						},
					},
				},
			}
		},
	}
}
