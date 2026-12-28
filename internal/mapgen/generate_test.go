package mapgen

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math"
	"sync"
	"testing"
	"valleyhaven/internal/build"
)

// readOnlyDefaultMap shares one generated default map across tests that only
// inspect its terrain, stats or prop contents. Tests that place structures,
// modify params or repaint must keep generating their own map.
var (
	readOnlyDefaultMapOnce sync.Once
	readOnlyDefaultMap     *Map
)

func testDefaultReadOnlyMap() *Map {
	readOnlyDefaultMapOnce.Do(func() {
		readOnlyDefaultMap = Generate(DefaultParams())
	})
	return readOnlyDefaultMap
}

func digestMap(m *Map) [32]byte {
	h := sha256.New()
	var buf [8]byte
	writeU64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}
	writeInt := func(v int) { writeU64(uint64(int64(v))) }
	writeBool := func(v bool) {
		if v {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	writeString := func(v string) {
		writeU64(uint64(len(v)))
		h.Write([]byte(v))
	}
	writeBytes := func(v []byte) {
		writeU64(uint64(len(v)))
		h.Write(v)
	}
	writeFloats := func(vs []float32) {
		writeU64(uint64(len(vs)))
		var buf [4]byte
		for _, v := range vs {
			binary.LittleEndian.PutUint32(buf[:], math.Float32bits(v))
			h.Write(buf[:])
		}
	}
	writeVec2 := func(v Vec2) { writeFloats([]float32{v.X, v.Z}) }
	writeVec3 := func(v Vec3) { writeFloats([]float32{v.X, v.Y, v.Z}) }
	writeJSON := func(v any) {
		data, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		writeBytes(data)
	}

	writeJSON(m.Params)
	writeString(string(m.ThemeID))
	writeU64(m.PaletteHash)
	writeJSON(m.Palette)
	writeFloats([]float32{m.WaterY})
	writeInt(m.AlbedoRes)
	writeInt(m.WaterMapRes)
	writeFloats(m.Heights)
	writeFloats(m.WaterSurface)
	writeFloats(m.Slope)
	writeFloats(m.Moisture)
	writeFloats(m.Forest)
	writeFloats(m.Rim)
	writeFloats(m.Lake)
	writeFloats(m.bankDistance)
	writeBytes(m.Albedo)
	writeBytes(m.WaterMap)
	writeString(m.WaterFallback)
	for _, r := range m.Rivers {
		writeVec2(r.Mouth)
		writeVec2(r.Direction)
		writeFloats([]float32{r.Foot, r.Length, r.Rise, r.phase})
	}
	for _, p := range m.Passes {
		writeVec2(p.Exit)
		writeVec2(p.outward)
		writeFloats([]float32{p.phase})
	}
	writeTree := func(t Tree) {
		writeVec3(t.Pos)
		writeFloats([]float32{t.Scale, t.RotY})
		writeFloats(t.Color[:])
		writeFloats(t.SourceColor[:])
		writeInt(int(t.Kind))
		writeInt(int(t.Foliage))
	}
	for _, t := range m.Trees {
		writeTree(t)
	}
	for _, t := range m.NaturalTrees {
		writeTree(t)
	}
	for _, r := range m.Rocks {
		writeVec3(r.Pos)
		writeFloats([]float32{r.Scale, r.RotY})
		writeFloats(r.Color[:])
		writeFloats(r.SourceColor[:])
		writeInt(int(r.Variant))
	}
	for _, b := range m.Bushes {
		writeVec3(b.Pos)
		writeFloats([]float32{b.Scale, b.RotY})
		writeFloats(b.Color[:])
		writeFloats(b.SourceColor[:])
	}
	for _, tu := range m.Tufts {
		writeVec3(tu.Pos)
		writeFloats([]float32{tu.Scale, tu.RotY})
		writeFloats(tu.Color[:])
		writeFloats(tu.SourceColor[:])
		writeInt(int(tu.Kind))
	}
	for _, st := range m.Structures {
		writeInt(int(st.Kind))
		writeVec3(st.Pos)
		for _, c := range st.Cells {
			writeInt(c.X)
			writeInt(c.Z)
		}
		writeFloats([]float32{st.Width, st.Depth, st.Rot})
		writeU64(st.Seed)
		writeBool(st.Boundary.Smooth)
		writeBool(st.Boundary.Organic)
		writeInt(st.Boundary.CornerCuts)
		writeFloats([]float32{st.Boundary.Simplify})
		for _, p := range st.Poly {
			writeVec2(p)
		}
		for _, h := range st.Huts {
			writeVec3(h.Pos)
			writeVec2(h.Right)
			writeFloats([]float32{h.Width, h.Depth})
			writeU64(h.Seed)
		}
	}
	writeInt(m.Stats.Trees)
	writeInt(m.Stats.Broadleaf)
	writeInt(m.Stats.Conifer)
	writeInt(m.Stats.Rocks)
	writeInt(m.Stats.Bushes)
	writeInt(m.Stats.Tufts)
	writeInt(m.Stats.Fields)
	writeInt(m.Stats.Buildings)
	writeInt(m.Stats.Roads)
	writeFloats([]float32{
		m.Stats.WaterFraction, m.Stats.MeadowFraction, m.Stats.ForestFraction,
		m.Stats.MinHeight, m.Stats.MaxHeight, m.Stats.PeakHeight,
	})
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func testGenerateIsDeterministic(t *testing.T) {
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
	m := testDefaultReadOnlyMap()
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

func TestMapHasWaterForestAndProps(t *testing.T) {
	m := testDefaultReadOnlyMap()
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
	if s.Fields != 0 {
		t.Fatalf("initial map should not generate crop fields, got %d", s.Fields)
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

func testBankDistanceFollowsWaterline(t *testing.T) {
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

func testGroundCoverHasAllKinds(t *testing.T) {
	m := testDefaultReadOnlyMap()
	var counts [3]int
	for _, tuft := range m.Tufts {
		counts[tuft.Kind]++
	}
	for kind, n := range counts {
		if n == 0 {
			t.Errorf("missing ground cover kind %d", kind)
		}
	}
}

func testParamsNormalize(t *testing.T) {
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
	for _, season := range []int{SeasonEarlyWinter, SeasonDeepWinter} {
		p.Season = season
		if got := p.Normalize().Season; got != season {
			t.Fatalf("winter season %d normalized to %d", season, got)
		}
	}
}

func meanAlbedoLuma(m *Map) float64 {
	var sum float64
	var n int
	for i := 0; i+2 < len(m.Albedo); i += 4 * 97 {
		sum += 0.2126*float64(m.Albedo[i]) + 0.7152*float64(m.Albedo[i+1]) + 0.0722*float64(m.Albedo[i+2])
		n++
	}
	return sum / float64(n)
}

func TestWinterSeasonsGenerateSnowyValley(t *testing.T) {
	autumn := Generate(DefaultParams())

	earlyP := DefaultParams()
	earlyP.Season = SeasonEarlyWinter
	early := Generate(earlyP)
	deepP := DefaultParams()
	deepP.Season = SeasonDeepWinter
	deep := Generate(deepP)

	if early.Params.Season != SeasonEarlyWinter || deep.Params.Season != SeasonDeepWinter {
		t.Fatalf("winter seasons normalized to %d/%d", early.Params.Season, deep.Params.Season)
	}
	if early.Stats.Trees == 0 || deep.Stats.Trees == 0 {
		t.Fatalf("winter maps missing trees: early=%+v deep=%+v", early.Stats, deep.Stats)
	}
	if digestMap(early) == digestMap(deep) {
		t.Fatal("early and deep winter produced identical maps")
	}

	// Neither winter keeps meadow flowers; deep winter thins the ground cover
	// much further than early winter.
	for name, m := range map[string]*Map{"early": early, "deep": deep} {
		for _, tu := range m.Tufts {
			if tu.Kind == 1 {
				t.Fatalf("%s winter still contains meadow flowers", name)
			}
		}
	}
	if deep.Stats.Tufts >= early.Stats.Tufts || early.Stats.Tufts >= autumn.Stats.Tufts {
		t.Fatalf("winter cover not thinned: autumn=%d early=%d deep=%d", autumn.Stats.Tufts, early.Stats.Tufts, deep.Stats.Tufts)
	}
	if early.Stats.Tufts == 0 {
		t.Fatal("early winter lost all meadow cover")
	}

	// Deep winter broadleaf crowns use the stable snow class; the painted
	// ground is also much brighter than autumn.
	snowy := 0
	broadleaf := 0
	for _, tr := range deep.Trees {
		if tr.Kind != TreeBroadleaf {
			continue
		}
		broadleaf++
		if tr.Foliage == FoliageSnow {
			snowy++
		}
	}
	if broadleaf == 0 || snowy*100 < broadleaf*70 {
		t.Fatalf("deep winter snow crowns too rare: %d of %d", snowy, broadleaf)
	}
	autumnLuma := meanAlbedoLuma(autumn)
	earlyLuma := meanAlbedoLuma(early)
	deepLuma := meanAlbedoLuma(deep)
	t.Logf("mean albedo luma: autumn=%.1f earlyW=%.1f deepW=%.1f", autumnLuma, earlyLuma, deepLuma)
	if deepLuma < autumnLuma+20 {
		t.Fatalf("deep winter albedo is not snow-bright: %.1f vs autumn %.1f", deepLuma, autumnLuma)
	}
	if earlyLuma == autumnLuma {
		t.Fatal("early winter ground palette did not change")
	}
}

func TestPreviewDetailKeepsMapLayoutWithSmallerTextures(t *testing.T) {
	p := DefaultParams()
	full := Generate(p)
	preview := GeneratePreview(p)
	if len(full.Albedo) != AlbedoSize*AlbedoSize*4 || full.AlbedoResolution() != AlbedoSize {
		t.Fatalf("full albedo size = %d", len(full.Albedo))
	}
	if len(preview.Albedo) != PreviewAlbedoSize*PreviewAlbedoSize*4 || preview.AlbedoResolution() != PreviewAlbedoSize {
		t.Fatalf("preview albedo size = %d (%dpx)", len(preview.Albedo), preview.AlbedoResolution())
	}
	if len(preview.WaterMap) != PreviewWaterMapSize*PreviewWaterMapSize*4 || preview.WaterMapResolution() != PreviewWaterMapSize {
		t.Fatalf("preview water map size = %d (%dpx)", len(preview.WaterMap), preview.WaterMapResolution())
	}
	if len(preview.Heights) != len(full.Heights) {
		t.Fatal("preview heightfield size differs")
	}
	for i := range full.Heights {
		if preview.Heights[i] != full.Heights[i] || preview.WaterSurface[i] != full.WaterSurface[i] {
			t.Fatalf("preview terrain differs at %d", i)
		}
	}
	if preview.Stats.Trees != full.Stats.Trees || preview.Stats.Rocks != full.Stats.Rocks ||
		preview.Stats.Fields != full.Stats.Fields || preview.Stats.Tufts != full.Stats.Tufts {
		t.Fatalf("preview prop counts differ: preview=%+v full=%+v", preview.Stats, full.Stats)
	}
	if digestMap(GeneratePreview(p)) != digestMap(preview) {
		t.Fatal("preview generation is not deterministic")
	}
}

func TestGenerateFromBaseReusesLayersExactly(t *testing.T) {
	p1 := DefaultParams()
	base := Generate(p1)
	assertFromBase := func(t *testing.T, from *Map, p Params, label string) *Map {
		t.Helper()
		got, ok := GenerateFromBase(from, p, DetailFull, nil)
		if !ok || got == nil {
			t.Fatalf("%s: GenerateFromBase failed", label)
		}
		if fresh := Generate(p); digestMap(got) != digestMap(fresh) {
			t.Fatalf("%s: GenerateFromBase differs from fresh Generate", label)
		}
		return got
	}

	// Forest-density-only change reuses terrain grids/textures and matches a
	// fresh full generation byte-for-byte.
	p2 := p1
	p2.ForestDensity = 1.45
	fast := assertFromBase(t, base, p2, "forest density")
	if fast.AlbedoResolution() != AlbedoSize || fast.WaterMapResolution() != WaterMapSize {
		t.Fatalf("fast path resolution changed: %d/%d", fast.AlbedoResolution(), fast.WaterMapResolution())
	}
	if &fast.Albedo[0] != &base.Albedo[0] {
		t.Fatal("forest-density path should reuse the immutable albedo slice")
	}

	// Changing terrain params falls back to a full regeneration.
	p3 := p1
	p3.MountainHeight = 35
	assertFromBase(t, base, p3, "terrain fallback")
	if p1.GeometryKey() != p2.GeometryKey() || p1.SurfaceKey() != p2.SurfaceKey() || p1.PropKey() == p2.PropKey() {
		t.Fatal("parameter keys do not separate geometry/surface/props")
	}
	p4 := p1
	p4.ValleyRelief = 2.4
	if p4.GeometryKey() == p1.GeometryKey() || p4.SurfaceKey() == p1.SurfaceKey() || p4.PropKey() == p1.PropKey() {
		t.Fatal("valley relief does not invalidate geometry/surface/prop keys")
	}

	// Site overlays change natural props inside their boundary; adding each
	// kind must invalidate PropKey and match a fresh full generation.
	siteCases := []struct {
		name  string
		site  func(t *testing.T, base *Map) build.StructureSite
		extra func(*Params)
	}{
		{"cottage yard", func(t *testing.T, base *Map) build.StructureSite { return findCottageSite(t, base) }, nil},
		{"farm", func(t *testing.T, base *Map) build.StructureSite { return findFarmSite(t, base) }, nil},
		{"road", func(t *testing.T, base *Map) build.StructureSite { return findRoadSite(t, base) }, nil},
	}
	for _, tc := range siteCases {
		t.Run(tc.name, func(t *testing.T) {
			site := tc.site(t, base)
			p := p1
			p.Sites = (&build.Sites{}).WithStructure(site)
			if p.PropKey() == p1.PropKey() {
				t.Fatalf("%s site did not change PropKey", tc.name)
			}
			withSite := assertFromBase(t, base, p, tc.name)
			if tc.name == "cottage yard" {
				// A density change on top of an existing yard still reuses the
				// yard-overlaid base and matches a fresh generation.
				pDensity := p
				pDensity.ForestDensity = 1.45
				assertFromBase(t, withSite, pDensity, "forest density with cottage yard")
			}
		})
	}
}

func TestIncrementalAlbedoReuseMatchesFresh(t *testing.T) {
	base := Generate(DefaultParams())
	baseDigest := digestMap(base)
	for _, change := range []struct {
		name string
		fn   func(*Params)
	}{
		{"water", func(p *Params) { p.WaterLevel = 0.56 }},
		{"mountain", func(p *Params) { p.MountainHeight = 30 }},
		{"valley", func(p *Params) { p.ValleySize = 1.06 }},
		{"relief", func(p *Params) { p.ValleyRelief = 2.4 }},
	} {
		p := DefaultParams()
		change.fn(&p)
		incremental, ok := GenerateFromBase(base, p, DetailFull, nil)
		if !ok || incremental == nil {
			t.Fatalf("%s: incremental generation failed", change.name)
		}
		fresh := Generate(p)
		if digestMap(incremental) != digestMap(fresh) {
			t.Fatalf("%s: incremental albedo reuse differs from fresh generation (reused=%d)", change.name, incremental.AlbedoReusedTiles)
		}
		t.Logf("%s: reused %d/64 tiles", change.name, incremental.AlbedoReusedTiles)
	}
	if digestMap(base) != baseDigest {
		t.Fatal("incremental generation mutated the shared read-only base map")
	}
	// Streaming callbacks deliver all tiles in tight RGBA form; rebuilding the
	// full image from callbacks must equal the map's final CPU albedo.
	base2 := base
	var count int
	var size int
	reconstructed := make([]byte, AlbedoSize*AlbedoSize*4)
	p2 := DefaultParams()
	p2.WaterLevel = 0.56
	tilePx := AlbedoSize / AlbedoTileGrid
	streamed, ok := GenerateFromBaseStream(base2, p2, DetailFull, nil, func(u AlbedoTileUpdate) {
		count++
		size = u.Size
		if u.Resolution != AlbedoSize || len(u.Pixels) != u.Size*u.Size*4 {
			t.Fatalf("bad tile update: res=%d size=%d bytes=%d", u.Resolution, u.Size, len(u.Pixels))
		}
		if u.Size != tilePx || u.Index < 0 || u.Index >= AlbedoTileGrid*AlbedoTileGrid {
			t.Fatalf("bad tile geometry: size=%d index=%d", u.Size, u.Index)
		}
		tx := u.Index % AlbedoTileGrid
		ty := u.Index / AlbedoTileGrid
		for row := 0; row < tilePx; row++ {
			dst := ((ty*tilePx+row)*AlbedoSize + tx*tilePx) * 4
			src := row * tilePx * 4
			copy(reconstructed[dst:dst+tilePx*4], u.Pixels[src:src+tilePx*4])
		}
	})
	if !ok || streamed == nil {
		t.Fatal("stream generation failed")
	}
	if count != AlbedoTileGrid*AlbedoTileGrid || size != AlbedoSize/AlbedoTileGrid {
		t.Fatalf("tile callbacks=%d size=%d", count, size)
	}
	for i := range reconstructed {
		if reconstructed[i] != streamed.Albedo[i] {
			t.Fatalf("streamed tile pixel differs from final albedo at byte %d", i)
		}
	}
	// Non-divisible texture sizes fall back to a single tile and still fill
	// the entire albedo image.
	odd := *base2
	odd.AlbedoRes = 60
	odd.Albedo = nil
	odd.renderAlbedo(base2.Params, nil, nil)
	if len(odd.Albedo) != 60*60*4 || odd.Albedo[0] == 0 && odd.Albedo[1] == 0 && odd.Albedo[2] == 0 {
		t.Fatalf("non-divisible fallback render invalid: len=%d", len(odd.Albedo))
	}
	// Re-rendering identical inputs onto a fresh output reuses every tile and
	// reproduces the base albedo bytes exactly.
	clone := *base2
	clone.Albedo = nil
	clone.AlbedoReusedTiles = 0
	clone.renderAlbedo(base2.Params, base2, nil)
	if clone.AlbedoReusedTiles != AlbedoTileGrid*AlbedoTileGrid {
		t.Fatalf("identical render reused %d tiles, want all 64", clone.AlbedoReusedTiles)
	}
	for i := range base2.Albedo {
		if clone.Albedo[i] != base2.Albedo[i] {
			t.Fatalf("reused tile pixel differs at byte %d", i)
		}
	}
}

func TestGenerateCancelableAbortsQuickly(t *testing.T) {
	calls := 0
	m, ok := GenerateCancelable(DefaultParams(), DetailFull, func() bool {
		calls++
		return calls > 2
	})
	if ok || m != nil {
		t.Fatalf("cancelled generation returned ok=%v m=%v", ok, m != nil)
	}
	if calls < 3 {
		t.Fatalf("cancellation probe called only %d times", calls)
	}
	// A non-cancelled cancelable generation matches the regular generator.
	full := Generate(DefaultParams())
	again, ok := GenerateCancelable(DefaultParams(), DetailFull, func() bool { return false })
	if !ok || digestMap(again) != digestMap(full) {
		t.Fatal("non-cancelled GenerateCancelable differs from Generate")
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
	// Spring blossoms use the stable blossom class that falling leaves and
	// ambient life key off; themes can recolour them without changing it.
	blossoms := 0
	for _, tr := range m.Trees {
		if tr.Kind == TreeBroadleaf && tr.Foliage == FoliageBlossom {
			blossoms++
		}
	}
	if blossoms < 50 {
		t.Fatalf("spring has only %d blossom trees", blossoms)
	}
}

func TestValleyReliefControlsInteriorHills(t *testing.T) {
	lowP := DefaultParams()
	lowP.Seed = 427
	lowP.ValleyRelief = 0.2
	highP := lowP
	highP.ValleyRelief = 1.6
	low, high := Generate(lowP), Generate(highP)
	if digestMap(low) == digestMap(high) {
		t.Fatal("changing valley relief did not change the generated map")
	}
	stats := func(m *Map) (hills, steep int, maxHeight float32) {
		maxHeight = -1e9
		for iz := 0; iz < gridCount; iz++ {
			z := float32(iz)*cellSize - WorldHalf
			if abs32(z) > 45 {
				continue
			}
			for ix := 0; ix < gridCount; ix++ {
				x := float32(ix)*cellSize - WorldHalf
				if abs32(x) > 45 {
					continue
				}
				i := gridIndex(ix, iz)
				if m.Lake[i] > 0.05 || m.WaterSurface[i] > m.WaterY+0.05 {
					continue
				}
				h := m.Heights[i]
				if h > maxHeight {
					maxHeight = h
				}
				if h > m.WaterY+1.8 {
					hills++
				}
				if m.Slope[i] > 0.58 {
					steep++
				}
			}
		}
		return hills, steep, maxHeight
	}
	lowHills, lowSteep, _ := stats(low)
	highHills, highSteep, highMax := stats(high)
	if highHills <= lowHills*2 {
		t.Fatalf("valley relief did not add enough interior hills: low=%d high=%d cells", lowHills, highHills)
	}
	if highSteep <= lowSteep {
		t.Fatalf("valley relief did not add any cliff-like slopes: low=%d high=%d", lowSteep, highSteep)
	}
	// Even at maximum relief every interior knoll stays a few metres tall,
	// far below the surrounding mountain wall rather than forming a second rim.
	if highMax > high.Params.MountainHeight*0.30 {
		t.Fatalf("maximum valley relief raised an interior hill to %.2f m, too close to %.2f m mountains", highMax, high.Params.MountainHeight)
	}

	var p Params
	if p.Normalize().ValleyRelief != DefaultParams().ValleyRelief {
		t.Fatal("zero valley relief did not normalize to default")
	}
	p.ValleyRelief = 0.01
	if got := p.Normalize().ValleyRelief; got != 0.2 {
		t.Fatalf("valley relief low clamp = %.2f, want 0.2", got)
	}
	p.ValleyRelief = 99
	if got := p.Normalize().ValleyRelief; got != 1.6 {
		t.Fatalf("valley relief high clamp = %.2f, want 1.6", got)
	}
}

func TestGenerationDeterminismAndNormalization(t *testing.T) {
	t.Run("GenerateIsDeterministic", testGenerateIsDeterministic)
	t.Run("ParamsNormalize", testParamsNormalize)
}

func TestMapCoverBaselines(t *testing.T) {
	t.Run("BankDistanceFollowsWaterline", testBankDistanceFollowsWaterline)
	t.Run("GroundCoverHasAllKinds", testGroundCoverHasAllKinds)
}
