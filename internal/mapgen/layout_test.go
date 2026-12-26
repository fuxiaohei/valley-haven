package mapgen

import "testing"

func TestLayoutSpecificationsAndSampling(t *testing.T) {
	legacy := DefaultParams()
	next := NewWorldParams()
	if legacy.LayoutVersion != LayoutLegacy || legacy.Layout().Half != 120 || legacy.Layout().Cells != 256 {
		t.Fatalf("legacy layout changed: %+v", legacy.Layout())
	}
	if next.LayoutVersion != Layout480 {
		t.Fatalf("NewWorldParams layout = %d, want %d", next.LayoutVersion, Layout480)
	}
	l := next.Layout()
	if l.Half != 240 || l.Cells != 512 || l.AlbedoSize != 4096 || l.WaterMapSize != 2048 {
		t.Fatalf("480 layout = %+v", l)
	}
	if l.Span() != 480 || l.Stride() != 513 || l.Step() != 480.0/512 {
		t.Fatalf("480 derived layout span/stride/step = %v/%d/%v", l.Span(), l.Stride(), l.Step())
	}
	if defaultParams := DefaultParams().Normalize(); defaultParams.LayoutVersion != LayoutLegacy {
		t.Fatalf("Normalize changed legacy layout to %d", defaultParams.LayoutVersion)
	}
	bad := Params{LayoutVersion: 99}.Normalize()
	if bad.LayoutVersion != LayoutLegacy {
		t.Fatalf("unknown layout version normalized to %d, want legacy", bad.LayoutVersion)
	}
	if next.GeometryKey() == legacy.GeometryKey() {
		t.Fatal("geometry key does not include layout version")
	}
	// Zero params normalize to the legacy baseline, not the 480 layout.
	var zero Params
	if zero.Normalize() != DefaultParams() {
		t.Fatalf("zero params = %+v, want DefaultParams", zero.Normalize())
	}
}

func TestDualLayoutGenerationIsDeterministicAndIndependent(t *testing.T) {
	seed := uint64(427)
	oldP := DefaultParams()
	oldP.Seed = seed
	newP := NewWorldParams()
	newP.Seed = seed

	// Sampling works at the center, both positive and negative boundaries and
	// the last corner for each grid specification.
	checkSamples := func(name string, m *Map, half, step float32) {
		t.Helper()
		for _, pt := range [][2]float32{{0, 0}, {half, 0}, {-half, half}, {half - step, half - step}, {half, half}} {
			h := m.HeightAt(pt[0], pt[1])
			if h != h { // NaN check
				t.Fatalf("%s HeightAt(%v,%v) is NaN", name, pt[0], pt[1])
			}
			s := m.SampleGrid(m.Slope, pt[0], pt[1])
			if s < 0 || s != s {
				t.Fatalf("%s SampleGrid(%v,%v) = %v", name, pt[0], pt[1], s)
			}
			n := m.NormalAt(pt[0], pt[1])
			if n.Y <= 0 {
				t.Fatalf("%s NormalAt(%v,%v) = %+v", name, pt[0], pt[1], n)
			}
		}
	}

	old1 := Generate(oldP)
	if len(old1.Heights) != 257*257 {
		t.Fatalf("legacy heights = %d, want 257²", len(old1.Heights))
	}
	checkSamples("legacy", old1, 120, WorldSize/GridResolution)
	oldDigest := digestMap(old1)
	old1 = nil

	new1 := Generate(newP)
	if len(new1.Heights) != 513*513 {
		t.Fatalf("new heights = %d, want 513²", len(new1.Heights))
	}
	if len(new1.Albedo) != 4096*4096*4 || new1.AlbedoResolution() != 4096 {
		t.Fatalf("new albedo bytes = %d res=%d", len(new1.Albedo), new1.AlbedoResolution())
	}
	if len(new1.WaterMap) != 2048*2048*4 || new1.WaterMapResolution() != 2048 {
		t.Fatalf("new water map bytes = %d res=%d", len(new1.WaterMap), new1.WaterMapResolution())
	}
	checkSamples("new", new1, 240, 480.0/512)
	newDigest := digestMap(new1)
	new1 = nil

	// Regenerating legacy after a 480 map in the same process must produce the
	// identical legacy result (no global layout or cache leakage).
	old2 := Generate(oldP)
	if len(old2.Heights) != 257*257 {
		t.Fatalf("regenerated legacy heights = %d, want 257²", len(old2.Heights))
	}
	if oldDigest != digestMap(old2) {
		t.Fatal("legacy generation changed after a 480 map was generated")
	}
	old2 = nil
	new2 := Generate(newP)
	if len(new2.Heights) != 513*513 {
		t.Fatalf("regenerated new heights = %d, want 513²", len(new2.Heights))
	}
	if newDigest != digestMap(new2) {
		t.Fatal("480 generation is not deterministic")
	}
	new2 = nil
	if oldDigest == newDigest {
		t.Fatal("different layouts produced identical maps")
	}

	// Preview keeps the new terrain grid but uses the 480 layout preview sizes.
	prev := GeneratePreview(newP)
	if len(prev.Heights) != 513*513 {
		t.Fatal("480 preview height grid differs")
	}
	if prev.AlbedoResolution() != layout480.PreviewAlbedoSize || prev.WaterMapResolution() != layout480.PreviewWaterMapSize {
		t.Fatalf("480 preview textures = %d/%d", prev.AlbedoResolution(), prev.WaterMapResolution())
	}
	if len(prev.Albedo) != layout480.PreviewAlbedoSize*layout480.PreviewAlbedoSize*4 {
		t.Fatalf("480 preview albedo bytes = %d", len(prev.Albedo))
	}
	// A hand-built zero-Params map still samples with the legacy spec.
	hand := &Map{Heights: make([]float32, 257*257)}
	if hand.layout().Cells != 256 || hand.AlbedoResolution() != 3072 {
		t.Fatalf("hand-built map layout = %+v res=%d", hand.layout(), hand.AlbedoResolution())
	}
}
