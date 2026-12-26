// Package camera owns the orbit camera rig, framing math, ground picking and
// operating-camera target selection for Valleyhaven's valley view. It is pure
// CPU code with no GPU resources or renderer dependency.
package camera

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/mapgen"
)

// Default isometric-style camera. Pitch is the elevation above the horizon in
// radians.
const (
	camDefaultYaw   = float32(0)
	camDefaultPitch = float32(0.80)
	camDefaultDist  = float32(84)
	// Default framing looks toward the forested side of the valley rather than
	// dead centre (which tends to be open meadow and lake), showing a mix of
	// woods, meadow and the stream in the opening view.
	camDefaultTargetX = float32(-0.25) * float32(mapgen.WorldHalf)
	camDefaultTargetZ = float32(0.20) * float32(mapgen.WorldHalf)
	// GameCameraDistance is the closer operating distance used by regular
	// games (plan 0.1.9). Sandbox, title and old saves keep the 84m default.
	GameCameraDistance = float32(60)
	FOV                = float32(0.56) // ~32 degrees
	camNear            = float32(0.5)
	camFar             = float32(900)

	// camZoomWheelRate keeps a 40-point wheel notch near a 10% distance step.
	camZoomWheelRate = float32(0.0025)

	camMinDist  = float32(28)
	camMaxDist  = float32(330)
	camMinPitch = float32(0.42)
	camMaxPitch = float32(1.32)

	// The expanded layout allows zooming out to 360 m; Reset still keeps the
	// original close opening framing. Panning may leave at most 20% of the
	// viewport beyond the map edge on each side.
	camWorldMaxDist       = float32(360)
	camPanOutsideFraction = float32(0.20)
)

// BackgroundColor is the clear color behind the map; app and launch-screen
// tests share it so a cold start does not flash a different color.
const BackgroundColor = 0xcfe3df

// Camera is the orbit camera rig for the valley view. It stores the orbit
// parameters in world space and builds the scene3d camera used for drawing.
type Camera struct {
	Yaw     float32
	Pitch   float32
	Dist    float32
	TargetX float32
	TargetZ float32

	// Optional orbit overrides for dedicated viewers (asset preview). Zero
	// keeps the normal valley limits and the 1.5 m ground focus.
	minDist, maxDist, focusY float32
	// worldHalf selects the current map's layout limits; zero keeps the legacy
	// 120 m half extent (asset preview / hand-built test cameras).
	worldHalf float32

	cam   *scene3d.Camera
	viewW float32
	viewH float32
}

// NewCamera returns the default framing of a generated valley.
func NewCamera() *Camera {
	c := &Camera{}
	c.Reset()
	return c
}

// SetOrbitLimits overrides distance bounds and focus height for a dedicated
// viewer. Passing zero restores the normal valley defaults.
func (c *Camera) SetOrbitLimits(minDist, maxDist, focusY float32) {
	c.minDist, c.maxDist, c.focusY = minDist, maxDist, focusY
	c.Clamp()
}

// SetWorld updates the layout limits for a map's half extent without
// resetting the current orbit pose.
func (c *Camera) SetWorld(half float32) {
	if half <= 0 {
		return
	}
	if half == float32(mapgen.WorldHalf) {
		c.worldHalf = 0
	} else {
		c.worldHalf = half
	}
	c.Clamp()
}

func (c *Camera) halfExtent() float32 {
	if c.worldHalf > 0 {
		return c.worldHalf
	}
	return float32(mapgen.WorldHalf)
}

func (c *Camera) expandedWorld() bool {
	return c.worldHalf > float32(mapgen.WorldHalf)
}

// Reset returns to the default opening framing. Both layouts keep the original
// close operating magnification; zooming out (not Reset) reveals the full map.
func (c *Camera) Reset() {
	c.Yaw = camDefaultYaw
	c.Pitch = camDefaultPitch
	c.Dist = camDefaultDist
	c.TargetX = camDefaultTargetX
	c.TargetZ = camDefaultTargetZ
}

// SetViewSize records the logical view size in points for pan scaling.
func (c *Camera) SetViewSize(width, height float32) {
	if width > 0 {
		c.viewW = width
	}
	if height > 0 {
		c.viewH = height
	}
}

// Orbit applies a drag delta in screen points: right drag turns the camera
// around the target and tilts its elevation.
func (c *Camera) Orbit(dx, dy float32) {
	c.Yaw += dx * 0.006
	c.Pitch -= dy * 0.004
	c.Clamp()
}

// Zoom scales the orbit distance by a wheel delta (negative zooms in). The
// scale is exponential so one notch is a steady ~10% step rather than a jump.
func (c *Camera) Zoom(delta float32) {
	if delta == 0 {
		return
	}
	c.ZoomScale(float32(math.Exp(float64(-delta * camZoomWheelRate))))
}

func (c *Camera) worldDistLimits() (float32, float32) {
	minD, maxD := camMinDist, camMaxDist
	if c.expandedWorld() {
		maxD = max(camMaxDist, camWorldMaxDist)
	}
	return minD, maxD
}

func (c *Camera) distLimits() (float32, float32) {
	minD, maxD := c.worldDistLimits()
	if c.minDist > 0 {
		minD = c.minDist
	}
	if c.maxDist > 0 {
		maxD = c.maxDist
	}
	if maxD < minD {
		maxD = minD
	}
	return minD, maxD
}

// ZoomScale scales magnification by factor: >1 zooms in, <1 zooms out.
func (c *Camera) ZoomScale(scale float32) {
	if !(scale > 0) || math.IsInf(float64(scale), 0) || math.IsNaN(float64(scale)) {
		return
	}
	minD, maxD := c.distLimits()
	c.Dist = clampF32(c.Dist/scale, minD, maxD)
	c.Clamp()
}

// Pan moves the target across the ground so that content follows a drag of
// (dx,dy) screen points. Positive dx drags content right, positive dy drags it
// down.
func (c *Camera) Pan(dx, dy float32) {
	right, forward, wpp := c.groundBasis()
	sx := -dx * wpp
	sy := dy * wpp
	c.TargetX += right.X*sx + forward.X*sy
	c.TargetZ += right.Z*sx + forward.Z*sy
	c.Clamp()
}

// expandedPanLimits returns the target range keeping the central 60% of the
// viewport (20% inset from every edge) over the map, so panning to an edge
// leaves at most 20% blank background on that side at the current zoom.
func (c *Camera) expandedPanLimits() (loX, hiX, loZ, hiZ float32) {
	half := c.halfExtent()
	sp, cp := float32(math.Sin(float64(c.Pitch))), float32(math.Cos(float64(c.Pitch)))
	sy, cy := float32(math.Sin(float64(c.Yaw))), float32(math.Cos(float64(c.Yaw)))
	w, h := c.viewW, c.viewH
	if w <= 0 || h <= 0 {
		w, h = 1440, 900
	}
	tanHalf := float32(math.Tan(float64(FOV) * 0.5))
	aspect := w / h
	// Camera basis (yaw 0 looks toward -Z; offset points target -> camera).
	offX, offY, offZ := sy*cp*c.Dist, sp*c.Dist, cy*cp*c.Dist
	fwdX, fwdY, fwdZ := -sy*cp, -sp, -cy*cp
	rightX, rightZ := cy, -sy
	upX, upY, upZ := -sy*sp, cp, -cy*sp
	// NDC extent of the central 60% after the allowed 20% outer margin.
	ndc := 1 - 2*camPanOutsideFraction
	minDX, maxDX := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	minDZ, maxDZ := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	for _, nx := range [...]float32{-ndc, ndc} {
		for _, ny := range [...]float32{-ndc, ndc} {
			tx := nx * tanHalf * aspect
			ty := ny * tanHalf
			dx := fwdX + rightX*tx + upX*ty
			dy := fwdY + upY*ty
			dz := fwdZ + rightZ*tx + upZ*ty
			if dy >= -1e-4 {
				return -half, half, -half, half
			}
			t := -offY / dy
			rx, rz := offX+dx*t, offZ+dz*t
			if rx < minDX {
				minDX = rx
			}
			if rx > maxDX {
				maxDX = rx
			}
			if rz < minDZ {
				minDZ = rz
			}
			if rz > maxDZ {
				maxDZ = rz
			}
		}
	}
	loX = -half - minDX
	hiX = half - maxDX
	loZ = -half - minDZ
	hiZ = half - maxDZ
	if loX > hiX {
		mid := (loX + hiX) * 0.5
		loX, hiX = mid, mid
	}
	if loZ > hiZ {
		mid := (loZ + hiZ) * 0.5
		loZ, hiZ = mid, mid
	}
	return loX, hiX, loZ, hiZ
}

// Clamp keeps the target, pitch and distance inside sensible bounds. Pitch and
// distance are clamped first so the viewport-dependent pan limits are derived
// from the pose that will actually be rendered (a single Clamp call is stable).
func (c *Camera) Clamp() {
	c.Pitch = clampF32(c.Pitch, camMinPitch, camMaxPitch)
	minD, maxD := c.distLimits()
	c.Dist = clampF32(c.Dist, minD, maxD)
	if c.expandedWorld() && c.minDist == 0 && c.maxDist == 0 {
		loX, hiX, loZ, hiZ := c.expandedPanLimits()
		c.TargetX = clampF32(c.TargetX, loX, hiX)
		c.TargetZ = clampF32(c.TargetZ, loZ, hiZ)
	} else {
		lim := c.halfExtent() * 0.94 // inspect the springs and mountain passes up close
		c.TargetX = clampF32(c.TargetX, -lim, lim)
		c.TargetZ = clampF32(c.TargetZ, -lim, lim)
	}
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
