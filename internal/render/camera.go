package render

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// Default isometric-style camera. Pitch is the elevation above the horizon in
// radians.
const (
	camDefaultYaw   = float32(-0.62)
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
	camFOV             = float32(0.56) // ~32 degrees
	camNear            = float32(0.5)
	camFar             = float32(900)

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

	// Optional orbit overrides for dedicated viewers (asset preview). Zero
	// keeps the normal valley limits and the 1.5 m ground focus.
	minDist, maxDist, focusY float32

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

// Reset returns to the default framing.
func (c *Camera) Reset() {
	c.Yaw = camDefaultYaw
	c.Pitch = camDefaultPitch
	c.Dist = camDefaultDist
	c.TargetX = camDefaultTargetX
	c.TargetZ = camDefaultTargetZ
}

// visibleWaterFraction projects a coarse ground grid around a candidate
// operating-camera target and returns the fraction of in-frame ground samples
// that are water. It uses only natural terrain/water grids and the fixed
// operating-camera lens (dist 60, yaw -0.62, pitch 0.80, 16:9 review aspect).
func visibleWaterFraction(m *mapgen.Map, tx, tz float32) float32 {
	if m == nil {
		return 0
	}
	c := &Camera{Dist: GameCameraDistance, Yaw: camDefaultYaw, Pitch: camDefaultPitch, TargetX: tx, TargetZ: tz}
	cam := c.Frame(16.0/9.0, 1440, 900)
	const marginX, marginY = float32(60), float32(80)
	const bottomY = float32(830)
	var total, water int
	for dz := float32(-44); dz <= 44; dz += 4 {
		for dx := float32(-56); dx <= 56; dx += 4 {
			x, z := tx+dx, tz+dz
			if x < -mapgen.WorldHalf || x > mapgen.WorldHalf || z < -mapgen.WorldHalf || z > mapgen.WorldHalf {
				continue
			}
			h, w := m.HeightAt(x, z), m.WaterAt(x, z)
			y := h
			if w > y {
				y = w
			}
			p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, 1440, 900)
			if !vis || p.X < marginX || p.X > 1440-marginX || p.Y < marginY || p.Y > bottomY {
				continue
			}
			total++
			if w > h+0.05 {
				water++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float32(water) / float32(total)
}

// VisibleWaterFraction reports the projected water fraction for the fixed
// 60m operating-camera lens at a target. It is read-only and used by review
// metrics/tests to quantify lake visibility.
func VisibleWaterFraction(m *mapgen.Map, tx, tz float32) float32 {
	return visibleWaterFraction(m, tx, tz)
}

// GameCameraTarget chooses the operating-camera target from natural terrain
// only (never from player structures or cleared yard props). It scans a fixed
// central grid for a low-slope, dry, open valley-floor spot with few natural
// trees, then rewards candidates whose 60m operating frame actually contains
// water and shoreline (without letting water fill the frame). A two-pass
// threshold keeps the visibility projection cost to a handful of finalists.
// The rule is deterministic and works for every seed/preset; NaturalTrees
// keeps the natural tree snapshot so building/clearing sites cannot move it.
func GameCameraTarget(m *mapgen.Map) (x, z float32) {
	if m == nil || len(m.Heights) == 0 {
		return 0, 0
	}
	trees := m.NaturalTrees
	if len(trees) == 0 {
		trees = m.Trees
	}
	type candidate struct {
		x, z, base float32
	}
	var cands []candidate
	lim := float32(mapgen.WorldHalf * 0.42)
	const step = float32(5)
	bestBase := float32(math.MaxFloat32)
	for gz := -lim; gz <= lim+0.01; gz += step {
		for gx := -lim; gx <= lim+0.01; gx += step {
			h := m.HeightAt(gx, gz)
			w := m.WaterAt(gx, gz)
			if h <= w+1.1 {
				continue
			}
			slope := m.SampleGrid(m.Slope, gx, gz)
			if slope > 0.58 {
				continue
			}
			forest := m.SampleGrid(m.Forest, gx, gz)
			trees12, near22 := 0, 0
			for i := range trees {
				dx := trees[i].Pos.X - gx
				dz := trees[i].Pos.Z - gz
				d2 := dx*dx + dz*dz
				if d2 < 22*22 {
					near22++
					if d2 < 12*12 {
						trees12++
					}
				}
			}
			ringSlope, ringForest := float32(0), float32(0)
			wet := 0
			for _, off := range [][2]float32{{12, 0}, {-12, 0}, {0, 12}, {0, -12}} {
				rx, rz := gx+off[0], gz+off[1]
				ringSlope += m.SampleGrid(m.Slope, rx, rz)
				ringForest += m.SampleGrid(m.Forest, rx, rz)
				if m.HeightAt(rx, rz) <= m.WaterAt(rx, rz)+0.45 {
					wet++
				}
			}
			ringSlope *= 0.25
			ringForest *= 0.25
			centre := float32(math.Hypot(float64(gx), float64(gz)))
			base := centre*0.06 + slope*2.5 + forest*2.0 + ringSlope*0.35 + ringForest*0.6 +
				float32(trees12)*0.22 + float32(near22)*0.035 + float32(wet)*0.35
			cands = append(cands, candidate{gx, gz, base})
			if base < bestBase {
				bestBase = base
			}
		}
	}
	if len(cands) == 0 {
		return 0, 0
	}
	// Max water bonus is 1.0 (visible fraction capped at 0.12); only
	// candidates within 1.0 of the best base score can win.
	best := float32(math.MaxFloat32)
	bestX, bestZ := cands[0].x, cands[0].z
	for _, c := range cands {
		if c.base > bestBase+1.0 {
			continue
		}
		wf := visibleWaterFraction(m, c.x, c.z)
		bonus := -min(wf/0.12, float32(1.0)) // reward seeing water/shore, capped
		if wf > 0.55 {
			bonus += (wf - 0.55) * 8 // reject frames dominated by water
		}
		score := c.base + bonus
		if score < best {
			best = score
			bestX, bestZ = c.x, c.z
		}
	}
	return bestX, bestZ
}

// ResetGame restores the selected operating camera for a regular game. The
// target follows natural terrain via GameCameraTarget; sandbox and title keep
// Reset/NewCamera's legacy framing.
func (c *Camera) ResetGame(m *mapgen.Map) {
	c.Yaw = camDefaultYaw
	c.Pitch = camDefaultPitch
	c.Dist = GameCameraDistance
	c.TargetX, c.TargetZ = GameCameraTarget(m)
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

func (c *Camera) distLimits() (float32, float32) {
	minD, maxD := camMinDist, camMaxDist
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
	minD, maxD := c.distLimits()
	c.Dist = clampF32(c.Dist, minD, maxD)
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
	targetY := float32(1.5)
	if c.focusY > 0 {
		targetY = c.focusY
	}
	target := math3d.Vec3{X: c.TargetX, Y: targetY, Z: c.TargetZ}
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

// GroundPoint intersects the screen ray with the visible ground/water surface
// of m. screenX,screenY are view-space logical points; viewW,viewH are the
// logical view size and aspect its width/height ratio. It returns false when
// the ray misses the map.
func (c *Camera) GroundPoint(screenX, screenY, viewW, viewH, aspect float32, m *mapgen.Map) (geom.Vec3, bool) {
	if m == nil || viewW <= 0 || viewH <= 0 {
		return geom.Vec3{}, false
	}
	if aspect <= 0 {
		aspect = viewW / viewH
	}
	cam := c.Frame(aspect, viewW, viewH)
	ray := cam.ScreenRay(screenX, screenY, viewW, viewH)
	origin, dir := ray.Origin, ray.Dir
	limit := float32(mapgen.WorldHalf * 0.985)
	surface := func(x, z float32) float32 {
		h := m.HeightAt(x, z)
		if w := m.WaterAt(x, z); w > h {
			return w
		}
		return h
	}
	const maxDist = float32(620)
	const step = float32(0.55)
	prevT := float32(0)
	havePrev := false
	for t := float32(0.4); t < maxDist; t += step {
		p := origin.Add(dir.Scale(t))
		inside := p.X >= -limit && p.X <= limit && p.Z >= -limit && p.Z <= limit
		if inside {
			gap := p.Y - surface(p.X, p.Z)
			if gap <= 0 {
				if !havePrev {
					return geom.Vec3{X: p.X, Y: surface(p.X, p.Z), Z: p.Z}, true
				}
				lo, hi := prevT, t
				for i := 0; i < 14; i++ {
					mid := (lo + hi) * 0.5
					q := origin.Add(dir.Scale(mid))
					mg := q.Y - surface(q.X, q.Z)
					if mg > 0 {
						lo = mid
					} else {
						hi = mid
					}
				}
				hit := origin.Add(dir.Scale((lo + hi) * 0.5))
				return geom.Vec3{X: hit.X, Y: surface(hit.X, hit.Z), Z: hit.Z}, true
			}
			prevT = t
			havePrev = true
		} else {
			havePrev = false
		}
	}
	return geom.Vec3{}, false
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
