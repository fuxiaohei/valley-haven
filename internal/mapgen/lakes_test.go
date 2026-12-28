package mapgen

import (
	"math"
	"testing"
)

// landformForTest runs only the landform stage (lake basins, traced streams,
// water surface and slope). It returns an independent map with normalized
// params and no props, bank distance or painted textures, so terrain-only
// assertions avoid paying for the full preview generation pipeline.
func landformForTest(params Params) *Map {
	p := params.Normalize()
	m := &Map{
		Params: p,
		WaterY: p.WaterWorldY(),
	}
	m.buildLandform()
	return m
}

func surfaceSampleLayout(g []float32, p Vec2, l Layout) float32 {
	x, z := (p.X+l.Half)/l.Step(), (p.Z+l.Half)/l.Step()
	stride := l.Stride()
	n := l.Cells
	ix := int(math.Floor(float64(x)))
	iz := int(math.Floor(float64(z)))
	if ix < 0 {
		ix = 0
	}
	if iz < 0 {
		iz = 0
	}
	if ix >= n {
		ix = n - 1
	}
	if iz >= n {
		iz = n - 1
	}
	u, v := x-float32(ix), z-float32(iz)
	i := iz*stride + ix
	if u+v < 1 {
		return g[i]*(1-u-v) + g[i+1]*u + g[i+stride]*v
	}
	return g[i+1]*(1-v) + g[i+stride]*(1-u) + g[i+stride+1]*(u+v-1)
}

func countLakeBasins(m *Map) []int {
	g := m.layout().Stride()
	seen := make([]bool, len(m.Lake))
	var areas []int
	for i, v := range m.Lake {
		if v <= 0.1 || seen[i] {
			continue
		}
		seen[i] = true
		queue := []int{i}
		area := 0
		for head := 0; head < len(queue); head++ {
			j := queue[head]
			area++
			x, z := j%g, j/g
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, nz := x+d[0], z+d[1]
				if nx < 0 || nz < 0 || nx >= g || nz >= g {
					continue
				}
				k := nz*g + nx
				if !seen[k] && m.Lake[k] > 0.1 {
					seen[k] = true
					queue = append(queue, k)
				}
			}
		}
		areas = append(areas, area)
	}
	return areas
}

func testExpandedMapHasTwoLakesAndTwoStreams(t *testing.T) {
	seeds := []uint64{427, DefaultSeed, 1, 2, 512, 513}
	for _, seed := range seeds {
		for _, wl := range []float32{0.1, 0.5, 0.9} {
			p := NewWorldParams()
			p.Seed = seed
			p.WaterLevel = wl
			m := landformForTest(p)
			if m.WaterFallback != "" {
				t.Fatalf("seed %d water %.1f unexpectedly fell back: %s", seed, wl, m.WaterFallback)
			}
			rivers := m.AllRivers()
			if len(rivers) != 2 || m.River != rivers[0] {
				t.Fatalf("seed %d water %.1f rivers=%d (want two, primary mirrored)", seed, wl, len(rivers))
			}
			areas := countLakeBasins(m)
			if len(areas) != 2 {
				t.Fatalf("seed %d water %.1f lake basins=%v, want two", seed, wl, areas)
			}
			l := m.layout()
			// Both streams rise monotonically uphill, keep their bed below the
			// local water surface and stay connected to their lake mouth.
			for ri, r := range rivers {
				if r.Length < 20 || r.Foot >= r.Length || r.Rise < 3 {
					t.Fatalf("seed %d river %d invalid trace %+v", seed, ri, r)
				}
				last := m.WaterY
				for s := float32(0); s <= r.Length; s += 0.25 {
					pt := r.Point(s)
					level := surfaceSampleLayout(m.WaterSurface, pt, l)
					bed := surfaceSampleLayout(m.Heights, pt, l)
					if level < last-0.025 || level <= bed+0.02 {
						t.Fatalf("seed %d water %.1f river %d s=%.2f: level %.3f last %.3f bed %.3f", seed, wl, ri, s, level, last, bed)
						break
					}
					last = level
				}
				// A point well upstream of the mouth reports this stream's
				// flow direction (so the second river does not inherit the
				// primary river's ripples).
				checkS := min(r.Length*0.5, float32(40))
				if checkS < 12 {
					checkS = 12
				}
				pt := r.Point(checkS)
				flow := m.WaterFlowAt(pt.X, pt.Z)
				if flow.X != r.Direction.X || flow.Z != r.Direction.Z {
					t.Fatalf("seed %d river %d flow at s=%.1f = %+v, want %+v", seed, ri, checkS, flow, r.Direction)
				}
			}
			// The two lake outlines must be disjoint (separate basins).
			if rivers[0].Mouth == rivers[1].Mouth {
				t.Fatalf("seed %d secondary stream shares main lake mouth", seed)
			}
			// Default water level keeps both lakes readable in area.
			if wl == 0.5 {
				big, small := max(areas[0], areas[1]), min(areas[0], areas[1])
				if big < 1800 {
					t.Fatalf("seed %d main lake area %d cells, want >=1800", seed, big)
				}
				if small < 220 {
					t.Fatalf("seed %d small lake area %d cells, want >=220", seed, small)
				}
			}
		}
	}
}

func TestLegacyLayoutKeepsSingleLakeAndRiver(t *testing.T) {
	p := DefaultParams()
	m := landformForTest(p)
	if len(m.AllRivers()) != 1 || m.WaterFallback != "" {
		t.Fatalf("legacy rivers=%d fallback=%q", len(m.AllRivers()), m.WaterFallback)
	}
	if areas := countLakeBasins(m); len(areas) != 1 {
		t.Fatalf("legacy lake basins=%v, want one", areas)
	}
}

func testExpandedWaterFallsBackWhenNoSecondaryCandidateValid(t *testing.T) {
	p := NewWorldParams()
	p.Seed = 427
	m := &Map{Params: p, WaterY: p.WaterWorldY()}
	m.buildPasses(Vec2{X: 1})
	// A basin far larger than any valid secondary-lake distance leaves no
	// acceptable candidate, forcing the documented bounded fallback.
	m.buildExpandedWater(lakeSpec{Center: Vec2{}, Radius: 2000, StreamDir: Vec2{X: 1}})
	if len(m.AllRivers()) != 1 || m.River != m.AllRivers()[0] {
		t.Fatalf("fallback rivers = %d, want main stream only", len(m.AllRivers()))
	}
	if m.WaterFallback == "" {
		t.Fatal("fallback did not record its reason")
	}
	if len(m.Heights) != 513*513 || len(m.WaterSurface) != 513*513 || len(m.Slope) != 513*513 {
		t.Fatalf("fallback grids malformed: h=%d w=%d slope=%d", len(m.Heights), len(m.WaterSurface), len(m.Slope))
	}
}

func testExpandedWaterDoesNotMoveAcrossSeasons(t *testing.T) {
	springP := NewWorldParams()
	springP.Seed = 427
	springP.Season = SeasonSpring
	autumnP := springP
	autumnP.Season = SeasonLate
	spring := GeneratePreview(springP)
	autumn := GeneratePreview(autumnP)
	if len(spring.Heights) != len(autumn.Heights) || len(spring.WaterSurface) != len(autumn.WaterSurface) {
		t.Fatal("season change altered map grid dimensions")
	}
	for i := range spring.Heights {
		if spring.Heights[i] != autumn.Heights[i] || spring.WaterSurface[i] != autumn.WaterSurface[i] || spring.Lake[i] != autumn.Lake[i] {
			t.Fatalf("season change moved terrain/water at vertex %d", i)
		}
	}
	if len(spring.AllRivers()) != len(autumn.AllRivers()) {
		t.Fatal("season change altered river count")
	}
	for i := range spring.AllRivers() {
		if spring.AllRivers()[i] != autumn.AllRivers()[i] {
			t.Fatalf("season change moved river %d", i)
		}
	}
}

func testExpandedLakesShareBaseWaterLevel(t *testing.T) {
	p := NewWorldParams()
	p.Seed = 427
	m := landformForTest(p)
	checked := 0
	for i, mask := range m.Lake {
		if mask < 0.85 {
			continue
		}
		if abs32(m.WaterSurface[i]-m.WaterY) > 1e-4 {
			t.Fatalf("lake vertex %d water level %.4f differs from shared lake datum %.4f", i, m.WaterSurface[i], m.WaterY)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no lake interior vertices found")
	}
}

func TestDryRouteRejectsLakesSplitByWaterBarrier(t *testing.T) {
	p := NewWorldParams()
	p.Seed = 427
	l := p.Layout()
	g := l.Stride()
	step := l.Step()
	makeMap := func(barrier bool) *Map {
		m := &Map{
			Params:       p,
			WaterY:       0.75,
			Heights:      make([]float32, g*g),
			WaterSurface: make([]float32, g*g),
			Slope:        make([]float32, g*g),
		}
		for i := range m.Heights {
			x := float32(i%g)*step - l.Half
			m.Heights[i] = 2
			m.WaterSurface[i] = m.WaterY
			if barrier && abs32(x) <= 6 {
				m.Heights[i] = -1
			}
		}
		return m
	}
	main := lakeSpec{Center: Vec2{X: -60}, Radius: 30, StreamDir: Vec2{X: 1}}
	small := lakeSpec{Center: Vec2{X: 60}, Radius: 15, StreamDir: Vec2{X: 1}}
	open := makeMap(false)
	if !open.checkDryRoute(main, small) {
		t.Fatal("flat dry map should connect the two lake shore regions")
	}
	blocked := makeMap(true)
	if blocked.checkDryRoute(main, small) {
		t.Fatal("10m water barrier across the map should block the shore-to-shore route")
	}
}

func TestExpandedWaterSystemShape(t *testing.T) {
	t.Run("ExpandedMapHasTwoLakesAndTwoStreams", testExpandedMapHasTwoLakesAndTwoStreams)
	t.Run("ExpandedWaterFallsBackWhenNoSecondaryCandidateValid", testExpandedWaterFallsBackWhenNoSecondaryCandidateValid)
}

func TestExpandedWaterStability(t *testing.T) {
	t.Run("ExpandedWaterDoesNotMoveAcrossSeasons", testExpandedWaterDoesNotMoveAcrossSeasons)
	t.Run("ExpandedLakesShareBaseWaterLevel", testExpandedLakesShareBaseWaterLevel)
}
