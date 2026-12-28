package app

import (
	"math"
	"slices"
	"time"
	"valleyhaven/internal/app/settings"

	"github.com/nsgo-dev/nsgo/core"
)

func (a *valleyApp) stepLoop(dt time.Duration) {
	a.elapsed += dt
	a.pumpBackdrop(dt)
	a.pumpThemeSwitch()
	a.Gen.AdvanceTransition()
	if a.themeSwitching == nil {
		a.advanceTime(dt)
	}
	a.Gen.Pump()
	a.pumpLoading()

	pressed, nextHeld := a.pollPressedKeys()

	if a.stepThemeInput(dt, pressed) {
		return
	}
	if a.stepLoadingInput(dt, pressed) {
		return
	}
	if a.actions != nil {
		a.actions.Step()
	}
	if a.stepModalInput() {
		return
	}
	if a.onTitleScreen() {
		a.stepTitleInput(dt, pressed)
		return
	}
	if a.stepGameplayInput(pressed) {
		return
	}
	a.stepCameraHold(dt, nextHeld)
	a.updateCaptions(dt)
	a.tickAutoSave()
}

// pollPressedKeys turns raw key state into one-frame key edges. It returns the
// pressed-edge slice (reused per frame) and the current held-key set.
func (a *valleyApp) pollPressedKeys() ([]string, map[string]bool) {
	keys := core.KeysDown(a.cx)
	a.pressedKeys = a.pressedKeys[:0]
	for _, k := range keys {
		if !a.prevKeys[k] {
			a.pressedKeys = append(a.pressedKeys, k)
		}
	}
	nextHeld := a.heldKeys
	if nextHeld == nil {
		nextHeld = make(map[string]bool, len(keys))
	} else {
		clear(nextHeld)
	}
	for _, k := range keys {
		nextHeld[k] = true
	}
	a.heldKeys = a.prevKeys
	a.prevKeys = nextHeld
	return a.pressedKeys, nextHeld
}

func (a *valleyApp) updateCaptions(dt time.Duration) {
	if a.Settings.Captions != nil {
		a.Settings.Captions.Update(dt)
	}
}

// stepThemeInput handles the theme-switching overlay and its failure notice.
// Both branches keep captions advancing and stop the frame early.
func (a *valleyApp) stepThemeInput(dt time.Duration, pressed []string) bool {
	if a.themeSwitching != nil {
		if slices.Contains(pressed, "escape") {
			a.cancelThemeSwitch()
		}
		a.updateCaptions(dt)
		return true
	}
	if a.themeSwitchFailed {
		if slices.Contains(pressed, "escape") {
			a.themeSwitchFailed = false
			if a.mapTick != nil {
				a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
			}
		}
		a.updateCaptions(dt)
		return true
	}
	return false
}

// stepLoadingInput lets Esc cancel a still-loading transition and keeps
// captions advancing while the loading overlay is active.
func (a *valleyApp) stepLoadingInput(dt time.Duration, pressed []string) bool {
	if !a.loadingActive {
		return false
	}
	if !a.loadingFading && slices.Contains(pressed, "escape") {
		a.cancelLoading()
	}
	a.updateCaptions(dt)
	return true
}

// stepModalInput handles the settings panel (including gamepad action capture)
// and the first-launch accessibility prompt. Both swallow the frame.
func (a *valleyApp) stepModalInput() bool {
	if a.Settings.OpenSignal.GetUntracked() {
		if a.Settings.Menu.CapturingAction() != "" && a.Settings.Menu.StepGamepad(a.actions.Gamepads()) {
			a.Settings.Bump()
		}
		return true
	}
	if a.Settings.FirstLaunchOpen.GetUntracked() {
		switch {
		case a.actions.JustPressed(actionSettings):
			if a.Settings.CompleteFirstLaunch() {
				a.Settings.OpenTab(settings.TabAccessibility)
			}
		case a.actions.JustPressed(actionRegenerate):
			a.Settings.CompleteFirstLaunch()
		}
		return true
	}
	return false
}

// stepTitleInput handles the title screen as a live backdrop: the clock keeps
// advancing, but gameplay shortcuts must not touch the map.
func (a *valleyApp) stepTitleInput(dt time.Duration, pressed []string) {
	if a.previewActive() {
		if slices.Contains(pressed, "escape") {
			if a.previewSeasonOpen != nil && a.previewSeasonOpen.GetUntracked() {
				a.previewSeasonOpen.Set(false)
			} else {
				a.closeAssetsPreview()
			}
		}
		a.updateCaptions(dt)
		return
	}
	if a.NewGame.Open != nil && a.NewGame.Open.GetUntracked() {
		if a.NewGame.SeedFocused.GetUntracked() {
			a.NewGame.HandleSeedKeys(pressed)
		} else if slices.Contains(pressed, "escape") {
			a.NewGame.Close()
		}
	}
	a.updateCaptions(dt)
}

// stepGameplayInput applies in-game shortcuts with their priority order:
// settings capture first, then Escape (build menu → active tool → side panel),
// then seed/regen/camera reset. It returns true when a modal opened and the
// rest of the frame (camera keys, captions, autosave) must be skipped.
func (a *valleyApp) stepGameplayInput(pressed []string) bool {
	if a.seedFocused.GetUntracked() {
		a.handleSeedKeys(pressed)
		return false
	}
	if a.actions.JustPressed(actionSettings) {
		a.Settings.OpenSettings()
		return true
	}
	if a.actions.JustPressed(actionHud) {
		a.Hud.ToggleHUD()
	}
	if slices.Contains(pressed, "escape") {
		if a.Hud.BuildMenuOpen() {
			a.Hud.CloseBuildMenu()
		} else if a.Place.Active || a.Place.PaintActive {
			a.Place.CancelTool()
		} else if a.panel.GetUntracked() != panelNone {
			a.Hud.ShowPanel(panelNone)
		}
	}
	if a.actions.JustPressed(actionRegenerate) {
		a.randomizeSeed()
	}
	if a.actions.JustPressed(actionResetCamera) {
		a.resetCamera()
	}
	return false
}

// stepCameraHold applies continuous camera keyboard panning/rotation/zoom when
// no text field is focused.
func (a *valleyApp) stepCameraHold(dt time.Duration, nextHeld map[string]bool) {
	if a.seedFocused.GetUntracked() {
		return
	}
	dtSec := float32(dt.Seconds())
	var dx, dy float32
	if nextHeld["w"] || nextHeld["up"] {
		dy++
	}
	if nextHeld["s"] || nextHeld["down"] {
		dy--
	}
	if nextHeld["a"] || nextHeld["left"] {
		dx--
	}
	if nextHeld["d"] || nextHeld["right"] {
		dx++
	}
	if dx != 0 || dy != 0 {
		const panSpeed = float32(560) // screen points per second
		a.cam.Pan(dx*panSpeed*dtSec, dy*panSpeed*dtSec)
	}
	if nextHeld["q"] {
		a.cam.Yaw -= dtSec * 1.2
		a.cam.Clamp()
	}
	if nextHeld["e"] {
		a.cam.Yaw += dtSec * 1.2
		a.cam.Clamp()
	}
	if nextHeld["="] || nextHeld["+"] {
		a.cam.ZoomScale(float32(math.Exp(float64(dtSec * keyZoomRate))))
	}
	if nextHeld["-"] {
		a.cam.ZoomScale(float32(math.Exp(float64(-dtSec * keyZoomRate))))
	}
}
