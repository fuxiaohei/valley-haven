package mapgen

import (
	"math"
	"testing"
)

func TestCoverPriorityIsStableAndNested(t *testing.T) {
	a := coverPriority(3.25, -7.5, 427)
	b := coverPriority(3.25, -7.5, 427)
	if a != b {
		t.Fatalf("coverPriority not deterministic: %v vs %v", a, b)
	}
	if a < 0 || a >= 1 || math.IsNaN(float64(a)) {
		t.Fatalf("coverPriority out of [0,1): %v", a)
	}
	if other := coverPriority(3.25, -7.5, 428); other == a {
		t.Fatalf("coverPriority ignored seed: %v", a)
	}
	// Exercise the real predicate on sampled world centers of a generated map.
	p := DefaultParams()
	p.Seed = 427
	p.Season = SeasonSpring
	m := Generate(p)
	var out50, out70, bankSamples, bankOut int
	for z := float32(-30); z <= 40; z += 2.25 {
		for x := float32(-30); x <= 30; x += 2.25 {
			forest := smoothstep(0.42, 0.80, m.SampleGrid(m.Forest, x, z))
			clearing := clearingField(x, z, p.Seed)
			weight := springGrassSiftWeight(m, x, z, p.Seed, forest, clearing, 0)
			prio := coverPriority(x, z, p.Seed)
			o50 := coverSiftOut(prio, weight, 0.50)
			o70 := coverSiftOut(prio, weight, 0.70)
			if o50 && !o70 {
				t.Fatalf("stronger sift removed set is not a superset at (%.2f,%.2f): prio=%.3f weight=%.3f", x, z, prio, weight)
			}
			if o50 {
				out50++
			}
			if o70 {
				out70++
			}
			if m.SampleGrid(m.bankDistance, x, z) < 2.6 {
				bankSamples++
				if o50 || o70 {
					bankOut++
				}
			}
		}
	}
	if out50 == 0 || out70 <= out50 {
		t.Fatalf("sampled sift did not produce nested non-empty sets: out50=%d out70=%d", out50, out70)
	}
	if bankSamples == 0 || bankOut != 0 {
		t.Fatalf("bank protection failed on sampled cells: bankSamples=%d bankOut=%d", bankSamples, bankOut)
	}
}

func TestSpringGrassSiftProtectsEdgeFlowerAndBank(t *testing.T) {
	p := DefaultParams()
	p.Seed = 427
	p.Season = SeasonSpring
	m := Generate(p)
	if len(m.Trees) != 1808 || len(m.Bushes) != 742 || len(m.Rocks) != 721 {
		t.Fatalf("0.1.5-B/C must not move trees/bushes/rocks: trees=%d bushes=%d rocks=%d", len(m.Trees), len(m.Bushes), len(m.Rocks))
	}
	// Find a bank cell and an open slope cell to verify the regional weighting.
	var bankX, bankZ, openX, openZ float32 = 999, 999, 0, 0
	foundBank, foundOpen := false, false
	for z := float32(-100); z < 100 && (!foundBank || !foundOpen); z += 2 {
		for x := float32(-100); x < 100; x += 2 {
			h := m.HeightAt(x, z) - m.WaterAt(x, z)
			if !foundBank && h > 0.05 && h < 2.0 && m.SampleGrid(m.bankDistance, x, z) < 2.4 {
				bankX, bankZ, foundBank = x, z, true
			}
			f := m.SampleGrid(m.Forest, x, z)
			if !foundOpen && h > 0.5 && h < 4.0 && f < 0.5 {
				openX, openZ, foundOpen = x, z, true
			}
		}
	}
	if !foundBank || !foundOpen {
		t.Fatal("could not locate bank and open slope probes")
	}
	if w := springGrassSiftWeight(m, bankX, bankZ, m.Params.Seed, 0, 0, 0); w != 0 {
		t.Fatalf("bank margin should be protected, weight=%v", w)
	}
	openW := springGrassSiftWeight(m, openX, openZ, m.Params.Seed, 0.05, 0, 0)
	flowerW := springGrassSiftWeight(m, openX, openZ, m.Params.Seed, 0.05, 0, 1)
	if flowerW >= openW {
		t.Fatalf("flower meadow should reduce less than open grass: open=%v flower=%v", openW, flowerW)
	}
	// Bank reeds are appended by dressBanks after/independently of the sift;
	// at least some kind-0 tufts must remain along the shore.
	bankTufts := 0
	for i := range m.Tufts {
		if m.Tufts[i].Kind == 0 && m.SampleGrid(m.bankDistance, m.Tufts[i].Pos.X, m.Tufts[i].Pos.Z) < 1.2 {
			bankTufts++
		}
	}
	if bankTufts == 0 {
		t.Fatal("shore grass/reeds were all removed by the grass sift")
	}
}

func TestFlowerClusterLayoutIsIndependentAndDeterministic(t *testing.T) {
	const x, z, spread = 12.5, -3.25, 0.4
	px, pz, s1, r1, k1 := flowerClusterMember(x, z, spread, 427, 3)
	px2, pz2, s2, r2, k2 := flowerClusterMember(x, z, spread, 427, 3)
	if px != px2 || pz != pz2 || s1 != s2 || r1 != r2 || k1 != k2 {
		t.Fatal("flowerClusterMember is not deterministic")
	}
	// Layout stays within a bounded radius around the center and varies sizes.
	rad := float32(math.Hypot(float64(px-x), float64(pz-z)))
	if rad > spread*1.8 {
		t.Fatalf("flower member too far from center: %.2f (spread %.2f)", rad, spread)
	}
	if s1 < 0.5 || s1 > 1.3 {
		t.Fatalf("flower size multiplier out of range: %v", s1)
	}
	var kept, changed int
	for i := 0; i < 18; i++ {
		a, b, s, r, k := flowerClusterMember(x, z, spread, 427, i)
		c, d, s0, r0, _ := flowerClusterMember(x, z+flowerProbeOffset(i), spread, 427, i)
		if k {
			kept++
		}
		if a != c || b != d || s != s0 || r != r0 {
			changed++
		}
	}
	if kept == 0 || kept == 18 {
		t.Fatalf("flower cluster should have sparse edge gaps, kept=%d/18", kept)
	}
	if changed == 0 {
		t.Fatal("flower layout did not vary with cluster center")
	}
}

func flowerProbeOffset(i int) float32 { return float32(i)*1.7 + 0.31 }
