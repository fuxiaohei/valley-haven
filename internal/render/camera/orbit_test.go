package camera

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func testCameraPanOrbitZoomAndReset(t *testing.T) {
	c := NewCamera()
	cam := c.Frame(16.0/9.0, 1440, 900)
	if cam == nil {
		t.Fatal("Frame returned nil camera")
	}
	if math.Abs(float64(c.Yaw-camDefaultYaw)) > 1e-5 || math.Abs(float64(c.Pitch-camDefaultPitch)) > 1e-5 {
		t.Fatalf("fresh camera yaw/pitch = %v/%v", c.Yaw, c.Pitch)
	}

	yaw := c.Yaw
	c.Orbit(20, 0)
	if c.Yaw <= yaw {
		t.Fatalf("Orbit(+dx) did not turn yaw: %v -> %v", yaw, c.Yaw)
	}
	pitch := c.Pitch
	c.Orbit(0, 20)
	if c.Pitch >= pitch {
		t.Fatalf("Orbit(+dy) did not lower pitch: %v -> %v", pitch, c.Pitch)
	}

	dist := c.Dist
	c.Zoom(-10)
	if c.Dist >= dist {
		t.Fatalf("Zoom(-) did not move closer: %v -> %v", dist, c.Dist)
	}
	c.Zoom(10000)
	if c.Dist > camMaxDist {
		t.Fatalf("zoom out exceeded max distance: %v", c.Dist)
	}

	c.Reset()
	beforeX, beforeZ := c.TargetX, c.TargetZ
	c.Pan(100, 40)
	if c.TargetX == beforeX && c.TargetZ == beforeZ {
		t.Fatal("Pan did not move the camera target")
	}
	c.Pan(100000, 100000)
	lim := float32(120 * 0.94)
	if math.Abs(float64(c.TargetX)) > float64(lim)+1e-4 || math.Abs(float64(c.TargetZ)) > float64(lim)+1e-4 {
		t.Fatalf("target not clamped: (%v, %v) limit %v", c.TargetX, c.TargetZ, lim)
	}

	c.Reset()
	if c.Yaw != camDefaultYaw || c.Pitch != camDefaultPitch || c.Dist != camDefaultDist || c.TargetX != camDefaultTargetX || c.TargetZ != camDefaultTargetZ {
		t.Fatalf("Reset did not restore defaults: %+v", c)
	}
}

func testDefaultCameraFacesMapEdgeHorizontally(t *testing.T) {
	c := NewCamera()
	if c.Yaw != 0 {
		t.Fatalf("default yaw = %v, want 0 (front-facing map edge)", c.Yaw)
	}
	cam := c.Frame(16.0/9.0, 1440, 900)
	// Same-height left/right endpoints on the near and far sides of the
	// framing must project to the same screen Y when yaw is zero.
	tx, tz := c.TargetX, c.TargetZ
	const dx, dz = float32(10), float32(10)
	nearL, _, okL1 := cam.WorldToScreen(math3d.Vec3{X: tx - dx, Y: 4, Z: tz - dz}, 1440, 900)
	nearR, _, okR1 := cam.WorldToScreen(math3d.Vec3{X: tx + dx, Y: 4, Z: tz - dz}, 1440, 900)
	farL, _, okL2 := cam.WorldToScreen(math3d.Vec3{X: tx - dx, Y: 4, Z: tz + dz}, 1440, 900)
	farR, _, okR2 := cam.WorldToScreen(math3d.Vec3{X: tx + dx, Y: 4, Z: tz + dz}, 1440, 900)
	if !okL1 || !okR1 || !okL2 || !okR2 {
		t.Fatal("frame corners not visible from default camera")
	}
	if dy := float32(math.Abs(float64(nearL.Y - nearR.Y))); dy >= 1 {
		t.Fatalf("near edge is not horizontal: y difference %.3f px", dy)
	}
	if dy := float32(math.Abs(float64(farL.Y - farR.Y))); dy >= 1 {
		t.Fatalf("far edge is not horizontal: y difference %.3f px", dy)
	}
	// Orbit away and reset: the reset must return to the front-facing yaw.
	c.Orbit(80, 0)
	if c.Yaw == 0 {
		t.Fatal("orbit did not turn camera away")
	}
	c.Reset()
	if c.Yaw != 0 {
		t.Fatalf("Reset yaw = %v, want 0", c.Yaw)
	}
}

func testCameraWheelAndPinchZoomSensitivity(t *testing.T) {
	c := NewCamera()
	base := c.Dist
	c.Zoom(40)
	if c.Dist <= base {
		t.Fatalf("Zoom(+40) did not zoom out: %v -> %v", base, c.Dist)
	}
	if ratio := c.Dist / base; ratio > 1.2 {
		t.Fatalf("one wheel notch zoomed too far: ratio %v", ratio)
	}
	c.Reset()
	c.ZoomScale(1.25)
	if math.Abs(float64(c.Dist-camDefaultDist/1.25)) > 1e-3 {
		t.Fatalf("ZoomScale(1.25) dist = %v, want %v", c.Dist, camDefaultDist/1.25)
	}
	c.ZoomScale(0)
	if c.Dist != camDefaultDist/1.25 {
		t.Fatalf("ZoomScale(0) changed dist to %v", c.Dist)
	}
}

func testExpandedCameraClampIsOrderStableAndPitchDragDoesNotShiftTarget(t *testing.T) {
	c := NewCamera()
	c.SetWorld(240)
	c.SetViewSize(1440, 900)
	c.Reset()
	c.Dist = 360
	c.TargetX, c.TargetZ = 0, 0
	c.Clamp()
	// Clamp is idempotent: one call already uses the clamped pitch/dist.
	c.Pitch = 100
	c.TargetX, c.TargetZ = 1e6, -1e6
	c.Clamp()
	x1, z1, p1 := c.TargetX, c.TargetZ, c.Pitch
	c.Clamp()
	if x1 != c.TargetX || z1 != c.TargetZ || p1 != c.Pitch {
		t.Fatalf("Clamp not idempotent: (%.2f,%.2f,%.2f) -> (%.2f,%.2f,%.2f)", x1, z1, p1, c.TargetX, c.TargetZ, c.Pitch)
	}
	if c.Pitch != camMaxPitch {
		t.Fatalf("pitch clamp = %.2f, want %.2f", c.Pitch, camMaxPitch)
	}

	// Repeated downward pitch drags at maximum zoom must settle once pitch is
	// at the limit instead of moving the target every event.
	c = NewCamera()
	c.SetWorld(240)
	c.SetViewSize(1440, 900)
	c.Reset()
	c.Dist = 360
	c.TargetX, c.TargetZ = 0, 0
	c.Clamp()
	var prevX, prevZ float32
	for i := 0; i < 12; i++ {
		c.Orbit(0, 500)
		if i > 0 && (c.TargetX != prevX || c.TargetZ != prevZ) {
			t.Fatalf("pitch drag step %d shifted target: (%.2f,%.2f) -> (%.2f,%.2f)", i, prevX, prevZ, c.TargetX, c.TargetZ)
		}
		prevX, prevZ = c.TargetX, c.TargetZ
	}
	if c.Pitch != camMinPitch {
		t.Fatalf("pitch did not reach lower limit: %.2f", c.Pitch)
	}
}

func testCameraLimitsAndOperatingDefaults(t *testing.T) {
	c := NewCamera()
	if c.Yaw != camDefaultYaw || c.Pitch != camDefaultPitch || c.Dist != camDefaultDist || c.TargetX != camDefaultTargetX || c.TargetZ != camDefaultTargetZ {
		t.Fatalf("fresh camera = %+v, want default framing", c)
	}
	minD, maxD := c.distLimits()
	if minD != camMinDist || maxD != camMaxDist {
		t.Fatalf("legacy distance limits = %v..%v, want %v..%v", minD, maxD, camMinDist, camMaxDist)
	}
	c.SetWorld(240)
	minD, maxD = c.distLimits()
	if minD != camMinDist || maxD != 360 {
		t.Fatalf("expanded distance limits = %v..%v, want %v..360", minD, maxD, camMinDist)
	}
	c.Reset()
	if c.Yaw != camDefaultYaw || c.Pitch != camDefaultPitch || c.Dist != camDefaultDist || c.TargetX != camDefaultTargetX || c.TargetZ != camDefaultTargetZ {
		t.Fatalf("expanded Reset = %+v, want original close framing", c)
	}
	if maxD < camDefaultDist {
		t.Fatalf("opening distance %.1f is not the original zoom in range (max %.1f)", c.Dist, maxD)
	}
	c.Zoom(10000)
	if c.Dist != 360 {
		t.Fatalf("expanded max zoom = %.1f, want 360", c.Dist)
	}
	c.Zoom(-10000)
	if c.Dist != camMinDist {
		t.Fatalf("min zoom = %.1f, want %v", c.Dist, camMinDist)
	}

	// Operating camera without a map falls back to the valley centre.
	c.ResetGame(nil)
	if c.Dist != GameCameraDistance || c.Yaw != camDefaultYaw || c.Pitch != camDefaultPitch || c.TargetX != 0 || c.TargetZ != 0 {
		t.Fatalf("ResetGame(nil) = %+v, want operating defaults at centre", c)
	}
	c.Reset()
	if c.Dist != camDefaultDist || c.TargetX != camDefaultTargetX || c.TargetZ != camDefaultTargetZ {
		t.Fatalf("Reset after ResetGame did not restore legacy framing: %+v", c)
	}

	// Dedicated viewers override distance bounds; zero restores defaults.
	c.SetOrbitLimits(10, 50, 2)
	c.Zoom(10000)
	if c.Dist != 50 {
		t.Fatalf("SetOrbitLimits max zoom = %.1f, want 50", c.Dist)
	}
	c.Zoom(-10000)
	if c.Dist != 10 {
		t.Fatalf("SetOrbitLimits min zoom = %.1f, want 10", c.Dist)
	}
	c.SetOrbitLimits(0, 0, 0)
	c.SetWorld(120)
	c.Zoom(10000)
	if c.Dist != camMaxDist {
		t.Fatalf("cleared SetOrbitLimits max zoom = %.1f, want %v", c.Dist, camMaxDist)
	}
}

func testExpandedCameraPanLimitsKeepCentralViewportOverMap(t *testing.T) {
	c := NewCamera()
	c.SetWorld(240)
	c.SetViewSize(1440, 900)
	c.Reset()
	c.Dist = 360
	c.TargetX, c.TargetZ = 0, 0
	c.Clamp()
	loX, hiX, loZ, hiZ := c.expandedPanLimits()

	c.TargetX, c.TargetZ = 1e6, 1e6
	c.Clamp()
	if c.TargetX != hiX || c.TargetZ != hiZ {
		t.Fatalf("expanded pan target = (%.1f,%.1f), want clamp limits (%.1f,%.1f)", c.TargetX, c.TargetZ, hiX, hiZ)
	}
	c.TargetX, c.TargetZ = -1e6, -1e6
	c.Clamp()
	if c.TargetX != loX || c.TargetZ != loZ {
		t.Fatalf("expanded pan target = (%.1f,%.1f), want clamp limits (%.1f,%.1f)", c.TargetX, c.TargetZ, loX, loZ)
	}
	if hiX > 150 || loX < -150 || hiZ > 200 || loZ < -200 {
		t.Fatalf("max-zoom pan range too loose: x[%.1f,%.1f] z[%.1f,%.1f]", loX, hiX, loZ, hiZ)
	}

	// At either clamp extreme, every corner of the central 60% viewport
	// (20% inset from each edge) must still land inside the 480 m map.
	const half = float32(240)
	for _, target := range [][2]float32{{loX, loZ}, {hiX, hiZ}} {
		c.TargetX, c.TargetZ = target[0], target[1]
		c.Clamp()
		cam := c.Frame(1440.0/900.0, 1440, 900)
		for _, pt := range [][2]float32{{288, 180}, {1152, 180}, {288, 720}, {1152, 720}} {
			ray := cam.ScreenRay(pt[0], pt[1], 1440, 900)
			if math.Abs(float64(ray.Dir.Y)) < 1e-5 {
				t.Fatalf("central viewport ray at %v is parallel to ground", pt)
			}
			tt := float32(1.5-ray.Origin.Y) / ray.Dir.Y
			if tt <= 0 {
				t.Fatalf("central viewport ray at %v points away from ground", pt)
			}
			hit := ray.At(tt)
			if math.Abs(float64(hit.X)) > float64(half)+0.5 || math.Abs(float64(hit.Z)) > float64(half)+0.5 {
				t.Fatalf("pan target (%.1f,%.1f) puts central corner %v outside map at (%.1f,%.1f)",
					target[0], target[1], pt, hit.X, hit.Z)
			}
		}
	}

	// Zooming out after panning pulls the target back inside the new range.
	c.Dist = 84
	c.TargetX, c.TargetZ = 1e6, 1e6
	c.Clamp()
	farX := c.TargetX
	c.ZoomScale(84.0 / 360.0)
	if c.TargetX >= farX || c.Dist > 360.001 {
		t.Fatalf("zoom-out did not tighten pan target: x %.1f -> %.1f dist %.1f", farX, c.TargetX, c.Dist)
	}
}

func TestCameraOrbitBasics(t *testing.T) {
	t.Run("CameraPanOrbitZoomAndReset", testCameraPanOrbitZoomAndReset)
	t.Run("DefaultCameraFacesMapEdgeHorizontally", testDefaultCameraFacesMapEdgeHorizontally)
	t.Run("CameraWheelAndPinchZoomSensitivity", testCameraWheelAndPinchZoomSensitivity)
}

func TestCameraLimitsAndExpanded(t *testing.T) {
	t.Run("CameraLimitsAndOperatingDefaults", testCameraLimitsAndOperatingDefaults)
	t.Run("ExpandedCameraClampIsOrderStableAndPitchDragDoesNotShiftTarget", testExpandedCameraClampIsOrderStableAndPitchDragDoesNotShiftTarget)
	t.Run("ExpandedCameraPanLimitsKeepCentralViewportOverMap", testExpandedCameraPanLimitsKeepCentralViewportOverMap)
}
