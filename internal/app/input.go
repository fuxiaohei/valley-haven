package app

import (
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

func (a *valleyApp) resetCamera() {
	a.closeBuildMenu()
	if a.mode == modeGame && a.mapData != nil {
		a.cam.ResetGame(a.mapData)
		return
	}
	a.cam.Reset()
}

// ---- pointer and wheel input ---------------------------------------------

func (a *valleyApp) onMouseDown(ev core.MouseButtonEvent) {
	if a.isLoading() || a.isUIHovered() || a.onTitleScreen() {
		return
	}
	if a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
		a.seedInput.Set(strconv.FormatUint(a.params.Seed, 10))
		return
	}
	if a.buildMenuOpen() {
		a.closeBuildMenu()
		return
	}
	if a.placeActive && ev.Button == core.MouseButtonLeft && !ev.Modifiers.Shift {
		a.updatePlaceHover(ev.Position)
		if a.hoverCellActive {
			a.startPaint(a.hoverCell)
			return
		}
	}
	a.dragging = true
	a.dragButton = ev.Button
	a.dragModifiers = ev.Modifiers
	a.lastMouse = ev.Position
}

func (a *valleyApp) onMouseMove(ev core.MouseEvent) {
	if a.isLoading() || a.onTitleScreen() {
		return
	}
	if a.placeActive && !a.dragging {
		a.updatePlaceHover(ev.Position)
		if a.paintActive && ev.PressedButton == core.MouseButtonLeft && a.hoverCellActive {
			a.paintToCell(a.hoverCell)
		}
		return
	}
	if !a.dragging {
		return
	}
	if ev.PressedButton == core.MouseButtonNone {
		a.dragging = false
		return
	}
	dx := float32(ev.Position.X - a.lastMouse.X)
	dy := float32(ev.Position.Y - a.lastMouse.Y)
	a.lastMouse = ev.Position
	if dx == 0 && dy == 0 {
		return
	}
	orbit := a.dragButton == core.MouseButtonRight || a.dragButton == core.MouseButtonMiddle || (a.dragButton == core.MouseButtonLeft && ev.Modifiers.Shift)
	if orbit {
		a.cam.Orbit(dx, dy)
	} else {
		a.cam.Pan(dx, dy)
	}
}

func (a *valleyApp) onMouseUp(ev core.MouseButtonEvent) {
	if a.isLoading() || a.onTitleScreen() {
		a.dragging = false
		return
	}
	if a.paintActive {
		if ev.Button == core.MouseButtonLeft {
			a.updatePlaceHover(ev.Position)
			if a.hoverCellActive {
				a.paintToCell(a.hoverCell)
			}
			a.finishPaint()
		}
		return
	}
	if ev.Button == a.dragButton {
		a.dragging = false
	}
}

func (a *valleyApp) onWheel(ev core.WheelEvent) {
	if a.isLoading() || a.isUIHovered() || a.onTitleScreen() {
		return
	}
	// Some platforms (notably the web and precision touchpads) report a pinch
	// as a wheel turn with Control held.
	if ev.Modifiers.Control {
		if ev.Touchpad {
			a.cam.Zoom(float32(ev.Delta.Y))
		} else {
			a.applyWheelZoom(float32(ev.Delta.Y))
		}
		return
	}
	if ev.Touchpad {
		a.cam.Pan(float32(ev.Delta.X), float32(ev.Delta.Y))
		return
	}
	a.applyWheelZoom(float32(ev.Delta.Y))
}

// applyWheelZoom turns mouse-wheel deltas into zoom while filtering the small
// opposite turn a physical wheel often reports as it settles after release.
func (a *valleyApp) applyWheelZoom(delta float32) {
	if delta == 0 {
		return
	}
	if a.wheelDir == 0 || a.elapsed-a.wheelLast > wheelReverseWindow {
		a.wheelDir = 0
		a.wheelPending = 0
	}
	dir := 1
	if delta < 0 {
		dir = -1
	}
	if a.wheelDir != 0 && dir != a.wheelDir {
		a.wheelPending += delta
		if a.wheelPending*float32(dir) < wheelReverseSlop {
			return
		}
		delta = a.wheelPending
		a.wheelPending = 0
	} else {
		a.wheelPending = 0
	}
	a.wheelDir = dir
	a.wheelLast = a.elapsed
	a.cam.Zoom(delta)
}

// onPinch follows a trackpad or touch pinch. GestureEvent.Value is the
// cumulative scale since the gesture began, so zoom by each step's ratio.
func (a *valleyApp) onPinch(ev core.GestureEvent) {
	if a.isLoading() || a.onTitleScreen() {
		a.pinchScale = 0
		return
	}
	switch ev.Phase {
	case core.GestureBegan:
		if a.isUIHovered() {
			a.pinchScale = 0
			return
		}
		a.pinchScale = ev.Value
	case core.GestureChanged:
		if a.pinchScale <= 0 || ev.Value <= 0 {
			return
		}
		scale := ev.Value / a.pinchScale
		a.pinchScale = ev.Value
		a.cam.ZoomScale(scale)
	case core.GestureEnded, core.GestureCancelled:
		a.pinchScale = 0
	}
}
