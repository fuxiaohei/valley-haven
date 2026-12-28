package theme

import "testing"

func testValleyPaletteCoversAllSeasons(t *testing.T) {
	p := ValleyPalette()
	for season := 1; season <= 6; season++ {
		if p.Ground[season] == (GroundPalette{}) {
			t.Fatalf("season %d has no ground palette", season)
		}
		if len(p.GrassTufts[season]) == 0 {
			t.Fatalf("season %d has no grass tuft palette", season)
		}
	}
	// 0.2.5 lengths are part of the RNG-visible colour slot contract. A theme
	// may reuse colours but must keep these default lists non-empty.
	if len(p.GrassTufts[6]) != 4 {
		t.Fatalf("deep winter grass slots = %d, want 4", len(p.GrassTufts[6]))
	}
}

func testPaletteHashAndClone(t *testing.T) {
	a := ValleyPalette()
	b := ValleyPalette()
	if a.Hash() != b.Hash() {
		t.Fatal("default palette hash is not stable")
	}
	if a.Hash() == 0 {
		t.Fatal("default palette hash is zero")
	}
	c := a.Clone()
	c.GrassTufts[4][0] = 0x010203
	if a.GrassTufts[4][0] == c.GrassTufts[4][0] {
		t.Fatal("Clone aliases grass slots")
	}
	if a.Hash() == c.Hash() {
		t.Fatal("hash does not cover grass colours")
	}
	if (&Palette{}).Hash() == a.Hash() {
		t.Fatal("zero palette hash must differ from valley")
	}
}

func TestPaletteContracts(t *testing.T) {
	t.Run("ValleyPaletteCoversAllSeasons", testValleyPaletteCoversAllSeasons)
	t.Run("PaletteHashAndClone", testPaletteHashAndClone)
}
