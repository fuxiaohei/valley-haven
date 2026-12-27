package camera

import "testing"

// TestNoLegalOrbitCameraSeesRealSky documents the 0.2.5 star/moon deferral.
// The gameplay orbit clamps pitch to at least camMinPitch (0.42 rad) while the
// vertical half-FOV is FOV/2 (0.28 rad), so the top row of pixels at the
// lowest legal pitch still points 0.14 rad (~8 degrees) below the horizon. No
// legal orbit therefore has a real sky region a world-ray star pass could draw
// into; only the map-outside clear-colour blank can appear at extreme zoom-out,
// and the plan forbids painting stars there or changing the camera limits.
//
// If this guard fails, revisit the 0.2.5 deferral (and the Starlight weight in
// environment.AmbientLifeAt) instead of silently keeping the stars invisible.
func TestNoLegalOrbitCameraSeesRealSky(t *testing.T) {
	topRayElevation := camMinPitch - FOV/2
	if topRayElevation <= 0 {
		t.Fatalf("top ray at min pitch is %.3f rad above horizon; a real sky region is now visible — revisit the 0.2.5 star/moon deferral", topRayElevation)
	}
	if camMinPitch < 0.42 {
		t.Fatalf("min pitch lowered to %.2f; the 0.2.5 sky deferral assumed 0.42 rad", camMinPitch)
	}
	if camMaxPitch < camMinPitch {
		t.Fatalf("pitch bounds inverted: %.2f..%.2f", camMinPitch, camMaxPitch)
	}
	// The deferral is independent of aspect: the vertical FOV is what bounds
	// the top row, so a wider viewport cannot reveal real sky either.
}
