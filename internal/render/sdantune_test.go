package render

import "testing"

func TestSdanTuningZeroValueIsProductionDefault(t *testing.T) {
	var r Renderer
	d := r.SdanTuning()
	if d.AmbientScale != 1 || d.SunScale != 1 || d.ShadeStrength != 1 {
		t.Fatalf("default SdanTuning = %+v, want ambient/sun/shade all 1", d)
	}
	r.SetSdanTuning(SdanTuning{AmbientScale: 1.32, SunScale: 0.873, ShadeStrength: 0})
	got := r.SdanTuning()
	if got.AmbientScale != 1.32 || got.SunScale != 0.873 || got.ShadeStrength != 0 {
		t.Fatalf("SetSdanTuning did not round-trip: %+v", got)
	}
}
