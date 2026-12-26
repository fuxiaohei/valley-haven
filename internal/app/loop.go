package app

import (
	"math"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func (a *valleyApp) stepLoop(dt time.Duration) {
	a.elapsed += dt
	a.pumpBackdrop(dt)
	a.advanceSeasonTransition()
	a.advanceTime(dt)
	a.pumpGeneration()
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
	if a.loadingActive {
		if !a.loadingFading && slices.Contains(pressed, "escape") {
			a.cancelLoading()
		}
		if a.captions != nil {
			a.captions.Update(dt)
		}
		return
	}
	if a.actions != nil {
		a.actions.Step()
	}
	if a.settingsOpen.GetUntracked() {
		if a.settingsMenu.CapturingAction() != "" && a.settingsMenu.StepGamepad(a.actions.Gamepads()) {
			a.bumpSettings()
		}
		return
	}
	if a.firstLaunchOpen.GetUntracked() {
		switch {
		case a.actions.JustPressed(actionSettings):
			if a.completeFirstLaunch() {
				a.openSettingsTab(settingsTabAccessibility)
			}
		case a.actions.JustPressed(actionRegenerate):
			a.completeFirstLaunch()
		}
		return
	}
	if a.onTitleScreen() {
		// The title screen is a live backdrop: keep the clock/captions
		// advancing, but do not let gameplay shortcuts touch the map.
		if a.previewActive() {
			if slices.Contains(pressed, "escape") {
				a.closeAssetsPreview()
			}
			if a.captions != nil {
				a.captions.Update(dt)
			}
			return
		}
		if a.newGameOpen != nil && a.newGameOpen.GetUntracked() {
			if a.newGameSeedFocused.GetUntracked() {
				a.handleNewGameSeedKeys(pressed)
			} else if slices.Contains(pressed, "escape") {
				a.closeNewGame()
			}
		}
		if a.captions != nil {
			a.captions.Update(dt)
		}
		return
	}

	if a.seedFocused.GetUntracked() {
		a.handleSeedKeys(pressed)
	} else {
		if a.actions.JustPressed(actionSettings) {
			a.openSettings()
			return
		}
		if a.actions.JustPressed(actionHud) {
			a.toggleHUD()
		}
		if slices.Contains(pressed, "escape") {
			if a.buildMenuOpen() {
				a.closeBuildMenu()
			} else if a.placeActive || a.paintActive {
				a.cancelPlaceTool()
			} else if a.panel.GetUntracked() != panelNone {
				a.showPanel(panelNone)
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

	if a.captions != nil {
		a.captions.Update(dt)
	}
	a.tickAutoSave()
}
