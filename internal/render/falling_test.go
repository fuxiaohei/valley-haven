package render

import (
	"bytes"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/assets"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
)

// flatFallingTerrain is a simple pure surface for particle-path tests: land
// everywhere unless water is raised above it.
type flatFallingTerrain struct {
	height float32
	water  float32
}

func (f flatFallingTerrain) HeightAt(x, z float32) float32 { return f.height }
func (f flatFallingTerrain) WaterAt(x, z float32) float32  { return f.water }

func syntheticFallingCache(season, n int, span float32) *fallingCache {
	c := &fallingCache{
		ready:    true,
		seed:     427,
		season:   season,
		terrain:  flatFallingTerrain{height: 1.0, water: -10},
		occupied: map[build.GridCell]struct{}{},
	}
	kind := fallingKindsPetal
	tint := [3]float32{0.95, 0.82, 0.85}
	if season != mapgen.SeasonSpring {
		kind = fallingKindsLeaf
		tint = [3]float32{0.86, 0.62, 0.24}
	}
	for i := 0; i < n; i++ {
		// Deterministic, stable positions (not relying on the slice index for
		// any random property). Spread across the focus area.
		a := float32(i) * 2.399963
		r := float32(math.Sqrt(float64(float32(i+1)/float32(n+1)))) * span
		x := float32(math.Cos(float64(a))) * r
		z := float32(math.Sin(float64(a))) * r * 0.65
		c.sources = append(c.sources, fallingSource{
			key:         uint64(0x1000 + i),
			kind:        kind,
			x:           x,
			y:           1.0,
			z:           z,
			crownTop:    7.0,
			crownRadius: 3.0,
			tint:        tint,
			seed:        fallingHash(427, uint64(0x1000+i), 0x77),
			chunk:       chunkIndexForHalf(x, z, 240),
		})
	}
	c.reindex()
	return c
}

func fallingTestWind() environment.Wind {
	return environment.Wind{AxisX: 1, AxisZ: 0, Strength: 0.72, GustSeed: 0}
}

func maxFallingCountForTest(c *fallingCache, lowSpec bool, maxSeconds float32) (int, float32, []fallingCandidate) {
	cam := precipTestCam(0, 35, 55)
	wind := fallingTestWind()
	bestN, bestElapsed := 0, float32(0)
	var bestCands []fallingCandidate
	scratch := make([]byte, 0, fallingMaxInstances*fallingInstanceStride)
	cands := make([]fallingCandidate, 0, 128)
	for ti := 0; ti <= int(maxSeconds*4); ti++ {
		el := float32(ti) * 0.25
		dst, out, n := buildFallingInstances(scratch, cands, cam, el, wind, [4]float32{}, lowSpec, c, nil, 1440, 900)
		scratch = dst
		cands = out
		if n > bestN {
			bestN = n
			bestElapsed = el
			bestCands = append(bestCands[:0], cands...)
		}
	}
	return bestN, bestElapsed, bestCands
}

// TestFallingSpawnsUseMeasuredBroadleafCrown guards the P2-2 rework: each
// source carries the measured model-space crown top and outer foliage radius of
// the exact broadleaf variant the renderer picks for that tree, scaled by the
// same instance transform. The old guess (instance height scale × 1.9–3.5) put
// spawns down at the trunk, behind the real-depth canopy.
func testFallingSpawnsUseMeasuredBroadleafCrown(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := &mapgen.Map{Params: p}
	m.Trees = []mapgen.Tree{{
		Pos: mapgen.Vec3{X: 1.5, Y: 1.0, Z: 33.5}, Scale: 1.0, RotY: 0.3,
		Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.96, 0.84, 0.85},
	}}
	c := buildFallingCacheWithCrowns(m, testValleyCrowns())
	if len(c.sources) != 1 {
		t.Fatalf("blossom tree made %d falling sources, want 1", len(c.sources))
	}
	src := c.sources[0]
	ts := treeInstanceScale(&m.Trees[0])
	want := fallingBroadleafCrownWith(&m.Trees[0], testValleyCrowns())
	if src.crownTop != want.Top*ts.Y || src.crownRadius != want.Radius*(ts.X+ts.Z)*0.5 {
		t.Fatalf("source crown = (%.3f, %.3f), want measured (%.3f, %.3f) scaled by the instance",
			src.crownTop, src.crownRadius, want.Top*ts.Y, want.Radius*(ts.X+ts.Z)*0.5)
	}
	// Measured broadleaf crowns: tops 7.19–9.86 m, outer radii 3.18–4.56 m in
	// model space (assets.BroadleafCrownExtents), scaled by a ~0.8–1.2 instance.
	if src.crownTop < 6.0 || src.crownTop > 11.5 || src.crownRadius < 2.8 || src.crownRadius > 5.2 {
		t.Fatalf("crown extents out of the measured broadleaf range: top=%.2f radius=%.2f", src.crownTop, src.crownRadius)
	}
	if n := len(assets.BroadleafCrownExtents()); n != len(assets.BroadleafVariants()) {
		t.Fatalf("crown extents cover %d variants, BroadleafVariants has %d", n, len(assets.BroadleafVariants()))
	}
}

func testFallingSeasonSourceFiltersAreNamed(t *testing.T) {
	trees := []mapgen.Tree{
		{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.96, 0.84, 0.85}}, // blossom
		{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.55, 0.68, 0.35}}, // green
		{Kind: mapgen.TreeConifer, Color: [3]float32{0.96, 0.84, 0.85}},   // conifer never emits
		{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.88, 0.66, 0.24}}, // gold
		{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.85, 0.44, 0.20}}, // rust
		{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.50, 0.56, 0.30}}, // green autumn
	}
	for _, tc := range []struct {
		season int
		want   int
	}{
		{mapgen.SeasonSpring, 1}, {mapgen.SeasonSummer, 0}, {mapgen.SeasonEarly, 2},
		{mapgen.SeasonLate, 2}, {mapgen.SeasonEarlyWinter, 0}, {mapgen.SeasonDeepWinter, 0},
	} {
		src := collectFallingSourcesWithCrowns(427, tc.season, trees, 240, testValleyCrowns())
		if len(src) != tc.want {
			t.Fatalf("season %d: %d falling sources, want %d", tc.season, len(src), tc.want)
		}
		for _, s := range src {
			wantKind := fallingKindsLeaf
			if tc.season == mapgen.SeasonSpring {
				wantKind = fallingKindsPetal
			}
			if s.kind != wantKind {
				t.Fatalf("season %d source kind = %d, want %d", tc.season, s.kind, wantKind)
			}
		}
	}
	// The spring helper is the single home for the pale blossom rule copied
	// from mapgen's blossom test; the threshold stays exact.
	blossom := mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.91, 0.84, 0.71}}
	if !isSpringBlossomTree(&blossom) {
		t.Fatal("pale pink/cream broadleaf tree was not accepted as a blossom source")
	}
	for _, tint := range [][3]float32{{0.9, 0.84, 0.70}, {0.95, 0.84, 0.69}, {0.80, 0.84, 0.85}} {
		tr := mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: tint}
		if isSpringBlossomTree(&tr) {
			t.Fatalf("tint %v should not pass the exact blossom predicate", tint)
		}
	}
	conifer := mapgen.Tree{Kind: mapgen.TreeConifer, Color: [3]float32{0.96, 0.84, 0.85}}
	if isSpringBlossomTree(&conifer) {
		t.Fatal("conifer must never be a blossom falling source")
	}
}

func testFallingIsDeterministicAndCameraTurnDoesNotReseed(t *testing.T) {
	c := syntheticFallingCache(mapgen.SeasonLate, 80, 20)
	bestN, bestElapsed, _ := maxFallingCountForTest(c, false, 80)
	if bestN == 0 {
		t.Fatal("synthetic falling sources produced no particles in the search window")
	}
	camA := precipTestCam(0, 35, 55)
	wind := fallingTestWind()
	scratchA := make([]byte, 0, fallingMaxInstances*fallingInstanceStride)
	a1, _, n1 := buildFallingInstances(scratchA, nil, camA, bestElapsed, wind, [4]float32{}, false, c, nil, 1440, 900)
	a2, _, n2 := buildFallingInstances(scratchA, nil, camA, bestElapsed, wind, [4]float32{}, false, c, nil, 1440, 900)
	if n1 != n2 || !bytes.Equal(a1[:n1*fallingInstanceStride], a2[:n2*fallingInstanceStride]) {
		t.Fatalf("same paused frame not byte-identical: counts %d/%d", n1, n2)
	}
	// Turn the camera at the same eye position while paused. The world
	// particles keep their deterministic source/cycle/age sample: no fresh
	// random roll and no aging from the camera move.
	camB := *camA
	camB.LookAt(math3d.Vec3{X: 2.0, Y: 1.5, Z: 4.0}, math3d.Vec3Up())
	b, _, nB := buildFallingInstances(nil, nil, &camB, bestElapsed, wind, [4]float32{}, false, c, nil, 1440, 900)
	if nB != n1 {
		t.Fatalf("paused camera turn changed falling count: %d -> %d", n1, nB)
	}
	if !bytes.Equal(a1[:n1*fallingInstanceStride], b[:nB*fallingInstanceStride]) {
		t.Fatal("paused camera turn reseeded the falling instances")
	}
}

func TestFallingCapsLowQualityAndRainThinning(t *testing.T) {
	c := syntheticFallingCache(mapgen.SeasonLate, 400, 38)
	normalMax, normalElapsed, _ := maxFallingCountForTest(c, false, 80)
	if normalMax != fallingMaxInstances {
		t.Fatalf("dense synthetic scene max = %d, want hard cap %d", normalMax, fallingMaxInstances)
	}
	lowMax, _, lowCands := maxFallingCountForTest(c, true, 80)
	if lowMax == 0 || lowMax > fallingLowInstances {
		t.Fatalf("low quality max = %d, want 1..%d", lowMax, fallingLowInstances)
	}
	if lowMax >= normalMax {
		t.Fatalf("low quality did not reduce falling: %d >= %d", lowMax, normalMax)
	}
	for i := range lowCands {
		if lowCands[i].tumble != 1 {
			t.Fatalf("low quality candidate %d tumble = %v, want the flat/no-flip fallback", i, lowCands[i].tumble)
		}
	}
	// A heavy-rain frame keeps at most a small share of the normal budget.
	cam := precipTestCam(0, 35, 55)
	wind := fallingTestWind()
	_, _, clearN := buildFallingInstances(nil, nil, cam, normalElapsed, wind, [4]float32{}, false, c, nil, 1440, 900)
	_, _, rainN := buildFallingInstances(nil, nil, cam, normalElapsed, wind, [4]float32{0.90, 0, 0.8, 0}, false, c, nil, 1440, 900)
	if clearN == 0 || rainN == 0 || rainN*2 > clearN {
		t.Fatalf("heavy rain did not significantly thin falling: clear=%d rain=%d", clearN, rainN)
	}
}

func TestFallingSourceRemovalAndStructureOccupancyRefresh(t *testing.T) {
	p := mapgen.NewWorldParams()
	p.Seed = 427
	p.Season = mapgen.SeasonSpring
	m := &mapgen.Map{Params: p}
	for i := 0; i < 16; i++ {
		a := float32(i) * 2.399963
		r := float32(math.Sqrt(float64(float32(i+1)/16))) * 16
		m.Trees = append(m.Trees, mapgen.Tree{
			Pos:   mapgen.Vec3{X: float32(math.Cos(float64(a))) * r, Y: 1.0, Z: float32(math.Sin(float64(a))) * r * 0.65},
			Scale: 1.0, RotY: a, Kind: mapgen.TreeBroadleaf,
			Color: [3]float32{0.96, 0.84, 0.85},
		})
	}
	c := buildFallingCacheWithCrowns(m, testValleyCrowns())
	if c.season != p.Season || !c.ready || len(c.sources) != len(m.Trees) {
		t.Fatalf("falling cache not built for map: season=%d ready=%v sources=%d trees=%d", c.season, c.ready, len(c.sources), len(m.Trees))
	}
	// Use the flat test surface rather than the map's (absent) height grid.
	c.terrain = flatFallingTerrain{height: 1.0, water: -10}
	cam := precipTestCam(0, 35, 55)
	wind := fallingTestWind()
	_, _, srcCands := maxFallingCountForTest(&c, false, 80)
	if len(srcCands) == 0 {
		t.Fatal("source-removal fixture produced no live particle to remove")
	}
	// Recover the best elapsed by scanning for the same first candidate seed.
	removedKey := srcCands[0].src.key
	var removedIdx = -1
	for i := range m.Trees {
		if treeSourceKey(&m.Trees[i]) == removedKey {
			removedIdx = i
			break
		}
	}
	if removedIdx < 0 {
		t.Fatal("could not map live falling source back to its tree")
	}
	// Find a time where the chosen source has a live particle.
	liveAt := float32(-1)
	for ti := 0; ti <= 320 && liveAt < 0; ti++ {
		el := float32(ti) * 0.25
		dst, cands, n := buildFallingInstances(make([]byte, 0, fallingMaxInstances*fallingInstanceStride), nil, cam, el, wind, [4]float32{}, false, &c, nil, 1440, 900)
		_ = dst
		for i := 0; i < n; i++ {
			if cands[i].src.key == removedKey {
				liveAt = el
				break
			}
		}
	}
	if liveAt < 0 {
		t.Fatal("removed-source candidate never appeared in the search window")
	}
	// Simulate the tree being cleared by a placement: update the map's tree
	// list, then run the incremental source retention path.
	m.Trees = append(m.Trees[:removedIdx], m.Trees[removedIdx+1:]...)
	before := len(c.sources)
	c.retainSources(m)
	if len(c.sources) != before-1 {
		t.Fatalf("retainSources kept %d sources, want %d", len(c.sources), before-1)
	}
	_, after, afterN := buildFallingInstances(make([]byte, 0, fallingMaxInstances*fallingInstanceStride), nil, cam, liveAt, wind, [4]float32{}, false, &c, nil, 1440, 900)
	for i := 0; i < afterN; i++ {
		if after[i].src.key == removedKey {
			t.Fatal("an in-flight particle survived its cleared tree source")
		}
	}
	// A new structure refreshes collision occupancy even though no tree was
	// removed. This is the same cache the builder consults for every sampled
	// path point (landing and mid-path) before it emits or ends a particle.
	if c.blockedAt(0.5, 0.5) {
		t.Fatal("fixture already treated (0.5,0.5) as blocked")
	}
	m.Structures = []build.Structure{{Kind: build.StructureRoad, Cells: []build.GridCell{{X: 0, Z: 0}}}}
	c.refreshOccupancy(m)
	if !c.blockedAt(0.5, 0.5) {
		t.Fatal("new road cell did not enter falling occupancy cache")
	}
	if c.blockedAt(4.5, 0.5) {
		t.Fatal("occupancy refresh marked an unrelated cell blocked")
	}
	// Restore the flat surface for any caller and verify sources were not
	// rebuilt/changed by the structure-only refresh.
	c.terrain = flatFallingTerrain{height: 1.0, water: -10}
	if len(c.sources) != before-1 {
		t.Fatalf("structure refresh changed sources: %d -> %d", before-1, len(c.sources))
	}
}

func TestFallingSourcesAndSpawns(t *testing.T) {
	t.Run("FallingSpawnsUseMeasuredBroadleafCrown", testFallingSpawnsUseMeasuredBroadleafCrown)
	t.Run("FallingSeasonSourceFiltersAreNamed", testFallingSeasonSourceFiltersAreNamed)
	t.Run("FallingIsDeterministicAndCameraTurnDoesNotReseed", testFallingIsDeterministicAndCameraTurnDoesNotReseed)
}
