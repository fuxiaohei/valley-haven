package render

import (
	"math"
	"testing"
)

func TestCameraPanOrbitZoomAndReset(t *testing.T) {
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
