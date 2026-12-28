package mapgen

import (
	"bytes"
	"testing"

	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/proof"
)

func testPaletteDoesNotChangeGeneratedGeometry(t *testing.T) {
	p := DefaultParams()
	p.Seed = 427
	p.Season = SeasonSpring
	base := Generate(p)
	bundle := proof.Bundle()
	alt := Generate(p, PaintOptions{ThemeID: theme.Proof, Palette: bundle.Palette})

	if base == nil || alt == nil {
		t.Fatal("generation failed")
	}
	if base.PaletteHash == alt.PaletteHash {
		t.Fatal("proof palette hash equals valley")
	}
	if bytes.Equal(base.Albedo, alt.Albedo) {
		t.Fatal("proof palette produced identical albedo")
	}
	if len(base.Heights) != len(alt.Heights) {
		t.Fatal("height grid length changed")
	}
	for i := range base.Heights {
		if base.Heights[i] != alt.Heights[i] || base.WaterSurface[i] != alt.WaterSurface[i] {
			t.Fatalf("terrain sample %d changed with theme", i)
		}
	}
	compareTrees := func(name string, a, b []Tree) {
		t.Helper()
		if len(a) != len(b) {
			t.Fatalf("%s count %d != %d", name, len(a), len(b))
		}
		for i := range a {
			x, y := a[i], b[i]
			x.Color, y.Color = [3]float32{}, [3]float32{}
			if x != y {
				t.Fatalf("%s %d geometry changed with theme: %+v != %+v", name, i, a[i], b[i])
			}
		}
	}
	compareTrees("trees", base.Trees, alt.Trees)
	compareTrees("natural trees", base.NaturalTrees, alt.NaturalTrees)
	for name, pair := range map[string][2]int{"rocks": {len(base.Rocks), len(alt.Rocks)}, "bushes": {len(base.Bushes), len(alt.Bushes)}, "tufts": {len(base.Tufts), len(alt.Tufts)}, "structures": {len(base.Structures), len(alt.Structures)}} {
		if pair[0] != pair[1] {
			t.Fatalf("%s count %d != %d", name, pair[0], pair[1])
		}
	}
	for i := range base.Rocks {
		x, y := base.Rocks[i], alt.Rocks[i]
		x.Color, y.Color = [3]float32{}, [3]float32{}
		if x != y {
			t.Fatalf("rock %d geometry changed with theme", i)
		}
	}
	for i := range base.Bushes {
		x, y := base.Bushes[i], alt.Bushes[i]
		x.Color, y.Color = [3]float32{}, [3]float32{}
		if x != y {
			t.Fatalf("bush %d geometry changed with theme", i)
		}
	}
	for i := range base.Tufts {
		x, y := base.Tufts[i], alt.Tufts[i]
		x.Color, y.Color = [3]float32{}, [3]float32{}
		if x != y {
			t.Fatalf("tuft %d geometry changed with theme", i)
		}
	}
	a := base.Stats
	b := alt.Stats
	a.Duration, b.Duration = 0, 0
	if a != b {
		t.Fatalf("stats changed with theme: %+v != %+v", a, b)
	}
}

func testGenerateFromBaseDoesNotReuseOtherPalette(t *testing.T) {
	p := DefaultParams()
	p.Seed = 427
	p.Season = SeasonSpring
	base := Generate(p)
	bundle := proof.Bundle()
	paint := PaintOptions{ThemeID: theme.Proof, Palette: bundle.Palette}
	reused, ok := GenerateFromBase(base, p, DetailFull, nil, paint)
	if !ok || reused == nil {
		t.Fatal("cross-theme generation from base failed")
	}
	if reused == base || reused.PaletteHash == base.PaletteHash {
		t.Fatal("cross-theme GenerateFromBase reused the base map")
	}
	fresh := Generate(p, paint)
	if !bytes.Equal(reused.Albedo, fresh.Albedo) {
		t.Fatal("cross-theme base repaint differs from a fresh proof paint")
	}
	if len(reused.Trees) != len(fresh.Trees) || (len(reused.Trees) > 0 && reused.Trees[0] != fresh.Trees[0]) {
		t.Fatal("cross-theme base repaint changed generated props")
	}
}

func TestThemePaintContracts(t *testing.T) {
	t.Run("PaletteDoesNotChangeGeneratedGeometry", testPaletteDoesNotChangeGeneratedGeometry)
	t.Run("GenerateFromBaseDoesNotReuseOtherPalette", testGenerateFromBaseDoesNotReuseOtherPalette)
}
