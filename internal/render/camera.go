package render

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/mapgen"
)

// Default isometric-style camera. Pitch is the elevation above the horizon in
// radians.
const (
	camDefaultYaw   = float32(-0.62)
	camDefaultPitch = float32(0.92)
	camDefaultDist  = float32(96)
	// Default framing looks toward the forested side of the valley rather than
	// dead centre (which tends to be open fields and lake), showing a mix of
	// woods, cropland, trails and the stream in the opening view.
	camDefaultTargetX = float32(-0.25) * float32(mapgen.WorldHalf)
	camDefaultTargetZ = float32(0.20) * float32(mapgen.WorldHalf)
	camFOV            = float32(0.56) // ~32 degrees
	camNear           = float32(0.5)
	camFar            = float32(900)

	// camZoomWheelRate keeps a 40-point wheel notch near a 10% distance step.
	camZoomWheelRate = float32(0.0025)

	camMinDist  = float32(28)
	camMaxDist  = float32(330)
	camMinPitch = float32(0.42)
	camMaxPitch = float32(1.32)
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

// Reset returns to the default framing.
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

// ZoomScale scales magnification by factor: >1 zooms in, <1 zooms out.
func (c *Camera) ZoomScale(scale float32) {
	if !(scale > 0) || math.IsInf(float64(scale), 0) || math.IsNaN(float64(scale)) {
		return
	}
	c.Dist = clampF32(c.Dist/scale, camMinDist, camMaxDist)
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

// Clamp keeps the target, pitch and distance inside sensible bounds.
func (c *Camera) Clamp() {
	lim := float32(mapgen.WorldHalf * 0.94) // inspect the springs and mountain passes up close
	c.TargetX = clampF32(c.TargetX, -lim, lim)
	c.TargetZ = clampF32(c.TargetZ, -lim, lim)
	c.Pitch = clampF32(c.Pitch, camMinPitch, camMaxPitch)
	c.Dist = clampF32(c.Dist, camMinDist, camMaxDist)
}

// Frame updates and returns the scene3d camera for the given aspect ratio and
// logical viewport size.
func (c *Camera) Frame(aspect, viewW, viewH float32) *scene3d.Camera {
	c.SetViewSize(viewW, viewH)
	if aspect <= 0 {
		aspect = 1
	}
	if c.cam == nil {
		c.cam = scene3d.NewPerspectiveCamera(math3d.Vec3{}, camFOV, aspect, camNear, camFar)
	}
	c.Clamp()
	c.cam.Projection = scene3d.PerspectiveProjection(camFOV, aspect, camNear, camFar)
	target := math3d.Vec3{X: c.TargetX, Y: 1.5, Z: c.TargetZ}
	cp := float32(math.Cos(float64(c.Pitch)))
	sp := float32(math.Sin(float64(c.Pitch)))
	offset := math3d.Vec3{
		X: float32(math.Sin(float64(c.Yaw))) * cp,
		Y: sp,
		Z: float32(math.Cos(float64(c.Yaw))) * cp,
	}.Scale(c.Dist)
	c.cam.Pos = target.Add(offset)
	c.cam.LookAt(target, math3d.Vec3Up())
	c.cam.SetViewport(viewW, viewH)
	return c.cam
}

// groundBasis returns the camera's screen-right and screen-up (away from the
// camera) directions projected onto the ground plane, plus world units per
// screen point at the target.
func (c *Camera) groundBasis() (right, forward math3d.Vec3, worldPerPoint float32) {
	screenDown := math3d.Vec3{
		X: float32(math.Sin(float64(c.Yaw))),
		Z: float32(math.Cos(float64(c.Yaw))),
	}.Norm()
	right = math3d.Vec3{X: screenDown.Z, Y: 0, Z: -screenDown.X}
	forward = screenDown.Scale(-1)
	h := c.viewH
	if h <= 0 {
		h = 900
	}
	worldPerPoint = 2 * c.Dist * float32(math.Tan(float64(camFOV)/2)) / h
	return right, forward, worldPerPoint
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
