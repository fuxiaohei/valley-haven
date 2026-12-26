package mapgen

import "testing"

// Interpolate on the same diagonal as the two render meshes. Bilinear sampling
// can conceal a gap on a bend if the wet corners touch only at a diagonal.
func surfaceSample(g []float32, p Vec2) float32 {
	x, z := (p.X+WorldHalf)/cellSize, (p.Z+WorldHalf)/cellSize
	i := gridIndex(int(x), int(z))
	u, v := x-float32(int(x)), z-float32(int(z))
	if u+v < 1 {
		return g[i]*(1-u-v) + g[i+1]*u + g[i+gridCount]*v
	}
	return g[i+1]*(1-v) + g[i+gridCount]*(1-u) + g[i+gridCount+1]*(u+v-1)
}

// Walk the same six edges per interior vertex as the terrain and water meshes.
// A visually detached puddle is a failure, even if it contains just one vertex.
func checkSingleLake(t *testing.T, m *Map) {
	t.Helper()
	wet := make([]bool, len(m.Heights))
	start, count, lake := -1, 0, 0
	for i, h := range m.Heights {
		if h >= m.WaterSurface[i] {
			continue
		}
		wet[i] = true
		count++
		if m.Lake[i] > 0 {
			start = i
			lake++
		}
	}
	if start < 0 {
		t.Fatalf("seed %d: missing lake", m.Params.Seed)
	}
	if m.Params == DefaultParams() {
		area := float32(lake) * cellSize * cellSize
		t.Logf("default lake area %.0f m²", area)
		if area < 500 {
			t.Errorf("expected a broad lake, got %.0f m²", area)
		}
	}
	queue := []int{start}
	wet[start] = false
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		if i < gridCount || i >= len(wet)-gridCount || i%gridCount == 0 || i%gridCount == gridCount-1 {
			t.Fatalf("seed %d: water reaches map edge", m.Params.Seed)
		}
		for _, j := range [...]int{i - 1, i + 1, i - gridCount, i + gridCount, i - gridCount + 1, i + gridCount - 1} {
			if wet[j] {
				wet[j] = false
				queue = append(queue, j)
			}
		}
	}
	if len(queue) != count {
		t.Errorf("seed %d: %d wet vertices disconnected from main lake", m.Params.Seed, count-len(queue))
	}
}

// checkMountainStreamCase builds one landform stage and verifies the single
// lake, channel profile, lowland width (default seed) and pass trails. It
// returns the number of passes for scan-level distribution assertions.
func checkMountainStreamCase(t *testing.T, params Params) int {
	t.Helper()
	p := params.Normalize()
	m := &Map{Params: p, WaterY: p.WaterWorldY()}
	m.buildLandform()
	checkSingleLake(t, m)
	r := m.River
	if r.Rise < 3 || r.Foot >= r.Length {
		t.Fatalf("seed %d: missing spring %+v", p.Seed, r)
	}
	last := m.WaterY
	for s := float32(0); s <= r.Length; s += 0.125 {
		pt := r.Point(s)
		level := surfaceSample(m.WaterSurface, pt)
		if level < last-0.025 || level <= surfaceSample(m.Heights, pt) {
			t.Errorf("seed %d: broken or reversed channel %.2f m from lake, level %.3f after %.3f, bed %.3f", p.Seed, s, level, last, surfaceSample(m.Heights, pt))
			break
		}
		last = level
	}
	// The default lowland reach was previously about 4 m across. Measure
	// actual wet cross sections, not the nominal carving radius.
	if p.Seed == DefaultSeed {
		var width float32
		for s := float32(20); s < 60; s++ {
			c := r.Point(s)
			for k := -30; k <= 30; k++ {
				off := float32(k) * 0.1
				pt := Vec2{X: c.X + off*r.Direction.Z, Z: c.Z - off*r.Direction.X}
				if surfaceSample(m.Heights, pt) < surfaceSample(m.WaterSurface, pt) {
					width += 0.1
				}
			}
		}
		width /= 40
		t.Logf("mean lowland width %.2f m", width)
		if width < 1.8 || width > 2.8 {
			t.Errorf("unexpected width %.2f m", width)
		}
	}
	if n := len(m.Passes); n < 1 || n > 2 {
		t.Fatalf("seed %d: got %d passes, want 1 or 2", p.Seed, n)
	}
	for _, pass := range m.Passes {
		height := m.HeightAt(pass.Exit.X, pass.Exit.Z) - m.WaterY
		if height < 6 || height > 9 {
			t.Errorf("seed %d: expected a low saddle, got %.2f m", p.Seed, height)
		}
		for d := float32(0); d <= 45; d += 0.5 {
			pt := pass.point(d)
			if m.HeightAt(pt.X, pt.Z) < m.WaterAt(pt.X, pt.Z)+0.15 || m.SampleGrid(m.Slope, pt.X, pt.Z) > 0.7 {
				t.Errorf("seed %d: impassable trail at %+v (slope %.2f)", p.Seed, pt, m.SampleGrid(m.Slope, pt.X, pt.Z))
				break
			}
		}
	}
	return len(m.Passes)
}

func TestMountainStreamsAndPasses(t *testing.T) {
	cases := []Params{DefaultParams(), {Seed: 427}}
	for seed := uint64(1); seed <= 96; seed++ {
		cases = append(cases, Params{Seed: seed, ValleySize: 0.6 + float32(seed%2)*0.7, MountainHeight: 14 + 30*float32(seed/2%2), WaterLevel: 0.1 + 0.9*float32(seed/4%2)})
	}
	var passCounts [3]int
	for _, p := range cases {
		passCounts[checkMountainStreamCase(t, p)]++
	}
	if passCounts[1] == 0 || passCounts[2] == 0 {
		t.Fatalf("expected both one- and two-pass maps, got %v", passCounts)
	}
}

// TestMountainStreamsRepresentativeSeeds is the quick daily entry for stream
// and pass checks; the full 98-case scan remains in TestMountainStreamsAndPasses.
func TestMountainStreamsRepresentativeSeeds(t *testing.T) {
	cases := []Params{DefaultParams(), {Seed: 427}}
	for seed := uint64(1); seed <= 8; seed++ {
		cases = append(cases, Params{Seed: seed, ValleySize: 0.6 + float32(seed%2)*0.7, MountainHeight: 14 + 30*float32(seed/2%2), WaterLevel: 0.1 + 0.9*float32(seed/4%2)})
	}
	for _, p := range cases {
		checkMountainStreamCase(t, p)
	}
}
