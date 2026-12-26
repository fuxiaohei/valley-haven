package camera

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
)

// Frame updates and returns the scene3d camera for the given aspect ratio and
// logical viewport size.
func (c *Camera) Frame(aspect, viewW, viewH float32) *scene3d.Camera {
	c.SetViewSize(viewW, viewH)
	if aspect <= 0 {
		aspect = 1
	}
	far := camFar
	if c.expandedWorld() {
		far = max(camFar, c.worldHalf*10)
	}
	if c.cam == nil {
		c.cam = scene3d.NewPerspectiveCamera(math3d.Vec3{}, FOV, aspect, camNear, far)
	}
	c.Clamp()
	c.cam.Projection = scene3d.PerspectiveProjection(FOV, aspect, camNear, far)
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
	limit := c.halfExtent() * 0.985
	surface := func(x, z float32) float32 {
		h := m.HeightAt(x, z)
		if w := m.WaterAt(x, z); w > h {
			return w
		}
		return h
	}
	maxDist := float32(620)
	if c.expandedWorld() {
		maxDist = max(maxDist, c.worldHalf*10)
	}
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
	worldPerPoint = 2 * c.Dist * float32(math.Tan(float64(FOV)/2)) / h
	return right, forward, worldPerPoint
}
