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
	// Raw key presses for seed editing and shortcuts that do not pass through
	// the action map while a text field is focused.
	keys := core.KeysDown(a.cx)
	a.pressedKeys = a.pressedKeys[:0]
	for _, k := range keys {
		if !a.prevKeys[k] {
			a.pressedKeys = append(a.pressedKeys, k)
		}
	}
	pressed := a.pressedKeys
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
	if a.themeSwitching != nil {
		if slices.Contains(pressed, "escape") {
			a.cancelThemeSwitch()
		}
		if a.Settings.Captions != nil {
			a.Settings.Captions.Update(dt)
		}
		return
	}
	if a.themeSwitchFailed {
		if slices.Contains(pressed, "escape") {
			a.themeSwitchFailed = false
			if a.mapTick != nil {
				a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
			}
		}
		if a.Settings.Captions != nil {
			a.Settings.Captions.Update(dt)
		}
		return
	}
	if a.loadingActive {
		if !a.loadingFading && slices.Contains(pressed, "escape") {
			a.cancelLoading()
		}
		if a.Settings.Captions != nil {
			a.Settings.Captions.Update(dt)
		}
		return
	}
	if a.actions != nil {
		a.actions.Step()
	}
	if a.Settings.OpenSignal.GetUntracked() {
		if a.Settings.Menu.CapturingAction() != "" && a.Settings.Menu.StepGamepad(a.actions.Gamepads()) {
			a.Settings.Bump()
		}
		return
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
		return
	}
	if a.onTitleScreen() {
		// The title screen is a live backdrop: keep the clock/captions
		// advancing, but do not let gameplay shortcuts touch the map.
		if a.previewActive() {
			if slices.Contains(pressed, "escape") {
				if a.previewSeasonOpen != nil && a.previewSeasonOpen.GetUntracked() {
					a.previewSeasonOpen.Set(false)
				} else {
					a.closeAssetsPreview()
				}
			}
			if a.Settings.Captions != nil {
				a.Settings.Captions.Update(dt)
			}
			return
		}
		if a.NewGame.Open != nil && a.NewGame.Open.GetUntracked() {
			if a.NewGame.SeedFocused.GetUntracked() {
				a.NewGame.HandleSeedKeys(pressed)
			} else if slices.Contains(pressed, "escape") {
				a.NewGame.Close()
			}
		}
		if a.Settings.Captions != nil {
			a.Settings.Captions.Update(dt)
		}
		return
	}

	if a.seedFocused.GetUntracked() {
		a.handleSeedKeys(pressed)
	} else {
		if a.actions.JustPressed(actionSettings) {
			a.Settings.OpenSettings()
			return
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
	}

	// Continuous camera keyboard panning / rotation when not typing.
	if !a.seedFocused.GetUntracked() {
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

	if a.Settings.Captions != nil {
		a.Settings.Captions.Update(dt)
	}
	a.tickAutoSave()
}
