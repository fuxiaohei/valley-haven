package mapgen

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"testing"
)

func digestMap(m *Map) [32]byte {
	h := sha256.New()
	writeFloats := func(vs []float32) {
		var buf [4]byte
		for _, v := range vs {
			binary.LittleEndian.PutUint32(buf[:], math.Float32bits(v))
			h.Write(buf[:])
		}
	}
	writeFloats(m.Heights)
	writeFloats(m.WaterSurface)
	writeFloats(m.Slope)
	writeFloats(m.Moisture)
	writeFloats(m.Forest)
	writeFloats(m.Rim)
	h.Write(m.Albedo)
	h.Write(m.WaterMap)
	for _, t := range m.Trees {
		writeFloats([]float32{t.Pos.X, t.Pos.Y, t.Pos.Z, t.Scale, t.RotY})
		writeFloats(t.Color[:])
		h.Write([]byte{byte(t.Kind)})
	}
	for _, r := range m.Rocks {
		writeFloats([]float32{r.Pos.X, r.Pos.Y, r.Pos.Z, r.Scale, r.RotY})
		writeFloats(r.Color[:])
		h.Write([]byte{r.Variant})
	}
	for _, b := range m.Bushes {
		writeFloats([]float32{b.Pos.X, b.Pos.Y, b.Pos.Z, b.Scale, b.RotY})
		writeFloats(b.Color[:])
	}
	for _, tu := range m.Tufts {
		writeFloats([]float32{tu.Pos.X, tu.Pos.Y, tu.Pos.Z, tu.Scale, tu.RotY})
		writeFloats(tu.Color[:])
		h.Write([]byte{tu.Kind})
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func TestGenerateIsDeterministic(t *testing.T) {
	p := DefaultParams()
	m1 := Generate(p)
	m2 := Generate(p)
	if digestMap(m1) != digestMap(m2) {
		t.Fatal("two generates with the same params produced different maps")
	}
	p2 := p
	p2.Seed = p.Seed + 1
	m3 := Generate(p2)
	if digestMap(m1) == digestMap(m3) {
		t.Fatal("a different seed produced the same map")
	}
}

func TestValleyIsEnclosedByMountains(t *testing.T) {
	m := Generate(DefaultParams())
	// Center of the map is valley floor (or lake), much lower than the rim.
	centerH := m.HeightAt(0, 0)
	var edgeSum float32
	var edgeMin float32 = 1e9
	const samples = 48
	for i := 0; i < samples; i++ {
		a := float32(i) / samples * 2 * math.Pi
		// Sample near the four borders/corners rather than an exact circle.
		cs := float32(math.Cos(float64(a)))
		sn := float32(math.Sin(float64(a)))
		k := float32(1) / max32(abs32(cs), abs32(sn))
		x := cs * k * WorldHalf * 0.93
		z := sn * k * WorldHalf * 0.93
		h := m.HeightAt(x, z)
		edgeSum += h
		if h < edgeMin {
			edgeMin = h
		}
	}
	edgeAvg := edgeSum / samples
	t.Logf("center=%.2f edgeAvg=%.2f edgeMin=%.2f max=%.2f stats=%+v", centerH, edgeAvg, edgeMin, m.Stats.MaxHeight, m.Stats)

	if edgeAvg < centerH+10 {
		t.Fatalf("edge average height %.2f is not a high mountain wall over center %.2f", edgeAvg, centerH)
	}
	if edgeMin < m.WaterY+6 {
		t.Fatalf("lowest border sample %.2f is too low to enclose the valley (water %.2f)", edgeMin, m.WaterY)
	}
	if edgeAvg < m.Params.MountainHeight*0.45 {
		t.Fatalf("border height %.2f is low relative to MountainHeight %.2f", edgeAvg, m.Params.MountainHeight)
	}
}

func TestMapHasWaterFieldsAndForest(t *testing.T) {
	m := Generate(DefaultParams())
	s := m.Stats
	if s.WaterFraction <= 0.008 {
		t.Fatalf("water fraction %.4f is too small; map has no lake", s.WaterFraction)
	}
	if s.WaterFraction > 0.35 {
		t.Fatalf("water fraction %.4f floods the valley", s.WaterFraction)
	}
	if s.Trees < 500 {
		t.Fatalf("only %d trees placed", s.Trees)
	}
	if s.Broadleaf == 0 || s.Conifer == 0 {
		t.Fatalf("expected both broadleaf and conifer trees, got %d/%d", s.Broadleaf, s.Conifer)
	}
	if s.Rocks == 0 {
		t.Fatal("no rocks placed")
	}
	if s.Bushes == 0 || s.Tufts == 0 {
		t.Fatalf("missing small props: bushes=%d tufts=%d", s.Bushes, s.Tufts)
	}
	if s.Fields == 0 {
		t.Fatal("no crop fields generated")
	}
	if len(m.Albedo) != AlbedoSize*AlbedoSize*4 {
		t.Fatalf("albedo size = %d", len(m.Albedo))
	}
	if len(m.WaterMap) != WaterMapSize*WaterMapSize*4 {
		t.Fatalf("water map size = %d", len(m.WaterMap))
	}
	// A low meadow can support trees, but keep the beach clear.
	for _, tr := range m.Trees {
		if tr.Pos.Y <= m.WaterAt(tr.Pos.X, tr.Pos.Z) || m.SampleGrid(m.bankDistance, tr.Pos.X, tr.Pos.Z) < 1.3 {
			t.Fatalf("tree at (%.1f,%.1f) stands in water: y=%.2f water=%.2f", tr.Pos.X, tr.Pos.Z, tr.Pos.Y, m.WaterY)
		}
	}
}

func TestBankDistanceFollowsWaterline(t *testing.T) {
	m := &Map{Heights: make([]float32, gridCount*gridCount), WaterSurface: make([]float32, gridCount*gridCount)}
	// Low plateau a few centimeters above the water, with a single wet
	// vertex. The contour crosses at 3/4 of a cell from that vertex.
	for i := range m.Heights {
		m.Heights[i] = 0.01
	}
	center := gridIndex(100, 100)
	m.Heights[center] = -0.03
	m.buildBankDistance()
	for _, step := range []int{-1, 1, -gridCount, gridCount} {
		for j := 0; j < 6; j++ {
			want := abs32(float32(j)-0.75) * cellSize
			if got := m.bankDistance[center+j*step]; abs32(got-want) > 1e-5 {
				t.Fatalf("bank distance at offset %d: got %v, want %v", j*step, got, want)
			}
		}
	}
	if m.bankDistance[0] < 3 {
		t.Fatal("distant low meadow classified as beach")
	}
}

func TestGroundCoverAvoidsCropsAndTrails(t *testing.T) {
	m := Generate(DefaultParams())
	var counts [3]int
	for _, tuft := range m.Tufts {
		x, z := tuft.Pos.X, tuft.Pos.Z
		if m.PathDistance(x, z) < 1 || m.FieldAt(x, z, 0.25) != nil {
			t.Fatalf("plant in trail or crop at %v", tuft.Pos)
		}
		counts[tuft.Kind]++
	}
	for kind, n := range counts {
		if n == 0 {
			t.Errorf("missing ground cover kind %d", kind)
		}
	}
}

func TestParamsNormalize(t *testing.T) {
	var p Params
	got := p.Normalize()
	if got != DefaultParams() {
		t.Fatalf("zero params normalized to %+v, want defaults %+v", got, DefaultParams())
	}
	if got.WaterWorldY() <= 0 {
		t.Fatal("default water level is not above zero")
	}
	p.Season = SeasonSpring
	if p.Normalize().Season != SeasonSpring {
		t.Fatal("spring season was not preserved by Normalize")
	}
}

func TestSpringAddsBlossomsAndMoreFlowers(t *testing.T) {
	autumn := DefaultParams()
	spring := autumn
	spring.Season = SeasonSpring
	m := Generate(spring)
	if m.Params.Season != SeasonSpring {
		t.Fatalf("spring normalized to %d", m.Params.Season)
	}
	flowers := 0
	for _, tu := range m.Tufts {
		if tu.Kind == 1 {
			flowers++
		}
	}
	if flowers < 1000 {
		t.Fatalf("spring has only %d flower clusters", flowers)
	}
	// Spring blossoms are pale pink/cream; at least some broadleaf trees should
	// pick them up, proving the spring palette is wired into foliageColor.
	blossoms := 0
	for _, tr := range m.Trees {
		if tr.Kind == TreeBroadleaf && tr.Color[0] > 0.9 && tr.Color[2] > 0.7 {
			blossoms++
		}
	}
	if blossoms < 50 {
		t.Fatalf("spring has only %d blossom trees", blossoms)
	}
}
