package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
)

const (
	lifeTestSeed = uint64(427)
	lifeTestUS   = int64(12 * 60 * environment.MicrosecondsPerMinute)
)

// lifeTestMap builds a flat 480 m synthetic valley with a lake and forest mask
// so bird corridors and ground life can be tested without generating a full
// terrain.
func lifeTestMap(season int) *mapgen.Map {
	p := mapgen.NewWorldParams()
	p.Seed = lifeTestSeed
	p.Season = season
	l := p.Layout()
	n := l.Stride() * l.Stride()
	m := &mapgen.Map{
		Params:       p,
		WaterY:       -5,
		Heights:      make([]float32, n),
		Lake:         make([]float32, n),
		Forest:       make([]float32, n),
		WaterSurface: make([]float32, n),
	}
	for i := range m.WaterSurface {
		m.WaterSurface[i] = -20
	}
	step := l.Step()
	for iz := 0; iz <= l.Cells; iz++ {
		for ix := 0; ix <= l.Cells; ix++ {
			x := -l.Half + float32(ix)*step
			z := -l.Half + float32(iz)*step
			i := iz*l.Stride() + ix
			if dx, dz := x-10, z+10; dx*dx+dz*dz < 30*30 {
				m.Lake[i] = 1
			}
			if dx, dz := x+80, z-60; dx*dx+dz*dz < 40*40 {
				m.Forest[i] = 0.8
			}
		}
	}
	return m
}

func lifeTestTuft(kind uint8, x, y, z float32) mapgen.Tuft {
	return mapgen.Tuft{
		Pos:   mapgen.Vec3{X: x, Y: y, Z: z},
		Scale: 1, RotY: 0, Kind: kind,
		Color: [3]float32{0.55, 0.68, 0.35},
	}
}

func lifeTestCamera(tx, tz, dist, yaw, pitch float32) *scene3d.Camera {
	c := camera.NewCamera()
	c.TargetX, c.TargetZ, c.Dist, c.Yaw, c.Pitch = tx, tz, dist, yaw, pitch
	c.Clamp()
	return c.Frame(1440.0/900.0, 1440, 900)
}

type lifeInstance struct {
	kind               float32
	x, y, z, size      float32
	phase, alpha, seed float32
	r, g, b, aux       float32
}

func decodeLifeInstances(dst []byte) []lifeInstance {
	n := len(dst) / lifeInstanceStride
	out := make([]lifeInstance, n)
	f := func(off int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(dst[off:])) }
	for i := 0; i < n; i++ {
		o := i * lifeInstanceStride
		out[i] = lifeInstance{
			kind: f(o + 12), x: f(o), y: f(o + 4), z: f(o + 8),
			size: f(o + 16), phase: f(o + 20), alpha: f(o + 24), seed: f(o + 28),
			r: f(o + 32), g: f(o + 36), b: f(o + 40), aux: f(o + 44),
		}
	}
	return out
}

func testAmbientLifeCacheMergesGrassAndFlowers(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	// Three grass tufts in one 5 m cell -> one firefly home point; a second
	// cell is a separate source; a tall stalk is never a source.
	grasses := []mapgen.Tuft{
		lifeTestTuft(0, 1.0, 0, 1.0),
		lifeTestTuft(0, 2.0, 0, 2.0),
		lifeTestTuft(0, 1.5, 0, 2.5),
		lifeTestTuft(0, 7.0, 0, 7.0),
	}
	m.Tufts = append(m.Tufts, grasses...)
	m.Tufts = append(m.Tufts, lifeTestTuft(2, 3.0, 0, 3.0)) // stalk ignored
	flowers := []mapgen.Tuft{
		lifeTestTuft(1, 10.0, 0, 10.0),
		lifeTestTuft(1, 11.0, 0, 11.0),
		lifeTestTuft(1, 21.0, 0, 21.0),
	}
	m.Tufts = append(m.Tufts, flowers...)

	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	if !c.ready || len(c.fireflies.sources) != 2 {
		t.Fatalf("firefly sources = %d, want 2 merged cells (stalk ignored)", len(c.fireflies.sources))
	}
	if len(c.butterflies.sources) != 2 {
		t.Fatalf("butterfly sources = %d, want 2 merged flower cells", len(c.butterflies.sources))
	}

	// The representative must be the highest stable-priority member of its cell.
	for _, src := range c.fireflies.sources {
		var best uint64
		bestKey := uint64(0)
		found := false
		for i := range grasses {
			if lifeMergeKey(grasses[i].Pos.X, grasses[i].Pos.Z) != src.merge {
				continue
			}
			k := tuftSourceKey(&grasses[i])
			p := lifeHash(m.Params.Seed, k, 0x91)
			if !found || p > best {
				best, bestKey, found = p, k, true
			}
		}
		if !found || src.key != bestKey {
			t.Fatalf("representative key %#x is not the highest-priority member %#x", src.key, bestKey)
		}
		if src.chunk != chunkIndexForHalf(src.x, src.z, m.Params.Layout().Half) {
			t.Fatalf("source chunk %d mismatch for (%.1f,%.1f)", src.chunk, src.x, src.z)
		}
	}
	if len(c.fireflies.byChunk[c.fireflies.sources[0].chunk]) == 0 {
		t.Fatal("firefly source not indexed in its natural chunk")
	}

	// Remove the first cell's representative: the next surviving candidate in
	// that cell is promoted, so the cell and its chunk index stay alive.
	rep := c.fireflies.sources[0]
	removed := lifeRemovedTuft{key: rep.key, x: rep.x, z: rep.z}
	c.removeTufts([]lifeRemovedTuft{removed})
	if len(c.fireflies.sources) != 2 {
		t.Fatalf("after rep removal sources = %d, want 2 (promote neighbour)", len(c.fireflies.sources))
	}
	var promoted lifeSource
	for _, s := range c.fireflies.sources {
		if s.merge == rep.merge {
			promoted = s
		}
	}
	if promoted.key == 0 || promoted.key == rep.key {
		t.Fatalf("no surviving candidate promoted in cell %#x", rep.merge)
	}
	// The promoted source must be the highest-priority one that was not removed.
	var wantPromoted uint64
	var best uint64
	for i := range grasses {
		if lifeMergeKey(grasses[i].Pos.X, grasses[i].Pos.Z) != rep.merge {
			continue
		}
		k := tuftSourceKey(&grasses[i])
		p := lifeHash(m.Params.Seed, k, 0x91)
		if k == rep.key {
			continue
		}
		if p > best {
			best, wantPromoted = p, k
		}
	}
	if promoted.key != wantPromoted {
		t.Fatalf("promoted key %#x, want next-highest %#x", promoted.key, wantPromoted)
	}

	// Removing all remaining members of that cell retires it entirely.
	var all []lifeRemovedTuft
	for i := range grasses {
		if lifeMergeKey(grasses[i].Pos.X, grasses[i].Pos.Z) == rep.merge {
			k := tuftSourceKey(&grasses[i])
			if k != rep.key {
				all = append(all, lifeRemovedTuft{key: k, x: grasses[i].Pos.X, z: grasses[i].Pos.Z})
			}
		}
	}
	c.removeTufts(all)
	if len(c.fireflies.sources) != 1 {
		t.Fatalf("after clearing whole cell sources = %d, want 1", len(c.fireflies.sources))
	}
	// Unknown removal keys are harmless.
	c.removeTufts([]lifeRemovedTuft{{key: 0xdead, x: 99, z: 99}})
	if len(c.fireflies.sources) != 1 || len(c.butterflies.sources) != 2 {
		t.Fatal("unknown removal changed source lists")
	}

	// Structure cells participate in the placement/water checks.
	m.Structures = []build.Structure{{Cells: []build.GridCell{build.BuildingCellAt(7.0, 7.0)}}}
	c.refreshOccupancy(m)
	if !c.blockedAt(7.0, 7.0) {
		t.Fatal("refreshOccupancy did not record the placed structure cell")
	}
}

func testAmbientLifeInstancesCapsAndLowQuality(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	// Many grass and flower cells around the camera focus; 10 grass cells and
	// 6 flower cells inside the merge grid.
	for i := 0; i < 60; i++ {
		m.Tufts = append(m.Tufts, lifeTestTuft(0, -12+float32(i%12)*2.0, 0, -10+float32(i/12)*3.7))
	}
	for i := 0; i < 18; i++ {
		m.Tufts = append(m.Tufts, lifeTestTuft(1, -11+float32(i%6)*3.1, 0, -8+float32(i/6)*2.7))
	}
	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	life := environment.AmbientLife{FireflyActivity: 1, ButterflyActivity: 1, BirdActivity: 0}
	cam := lifeTestCamera(0, 0, 30, 0, 0.8)

	dst, cands, _, counts := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, life, false, &c, nil, 1440, 900)
	if counts.fireflies != 5 || counts.butterflies != 5 {
		t.Fatalf("normal counts = %+v, want 5 fireflies / 5 butterflies", counts)
	}
	if counts.birds != 0 || counts.total() > lifeFireflyMax+lifeButterflyMax+lifeBirdMax {
		t.Fatalf("normal counts = %+v, over budget or unexpected birds", counts)
	}
	if len(dst) != counts.total()*lifeInstanceStride {
		t.Fatalf("packed bytes = %d, want %d", len(dst), counts.total()*lifeInstanceStride)
	}
	if len(cands) != counts.total() {
		t.Fatalf("candidate scratch = %d, want %d", len(cands), counts.total())
	}
	ins := decodeLifeInstances(dst)
	fire, butt := 0, 0
	for _, in := range ins {
		switch in.kind {
		case float32(lifeKindFirefly):
			fire++
			if in.alpha <= 0 || in.alpha > 1 {
				t.Fatalf("firefly alpha %.3f out of range", in.alpha)
			}
			if c.blockedAt(in.x, in.z) {
				t.Fatalf("firefly at (%.1f,%.1f) landed inside a structure cell", in.x, in.z)
			}
		case float32(lifeKindButterfly):
			butt++
			if in.alpha <= 0 || in.alpha > 1 {
				t.Fatalf("butterfly alpha %.3f out of range", in.alpha)
			}
			if in.size < 0.19 || in.size > 0.24 {
				t.Fatalf("butterfly half-size %.3f out of planned range", in.size)
			}
		case float32(lifeKindBird):
			t.Fatal("bird submitted with zero bird activity")
		}
	}
	if fire != counts.fireflies || butt != counts.butterflies {
		t.Fatalf("decoded kinds %d/%d, counts %+v", fire, butt, counts)
	}

	// Same inputs must pack byte-identical output (determinism / pause).
	dst2, _, _, counts2 := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, life, false, &c, nil, 1440, 900)
	if counts2 != counts || !bytes.Equal(dst, dst2) {
		t.Fatal("ambient-life instances are not deterministic for the same frame inputs")
	}

	// Low quality keeps fewer individuals and shorter ranges first.
	lowDst, _, _, lowCounts := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, life, true, &c, nil, 1440, 900)
	if lowCounts.fireflies > lifeFireflyLow || lowCounts.butterflies > lifeButterflyLow || lowCounts.birds > lifeBirdLow {
		t.Fatalf("low counts %+v exceed low caps", lowCounts)
	}
	if lowCounts.fireflies >= counts.fireflies || lowCounts.butterflies >= counts.butterflies {
		t.Fatalf("low quality did not reduce counts: low=%+v normal=%+v", lowCounts, counts)
	}
	_ = lowDst

	// Activity zero produces no instances at all (empty batch -> zero draws).
	empty := environment.AmbientLife{}
	dst3, _, _, zero := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, empty, false, &c, nil, 1440, 900)
	if zero.total() != 0 || len(dst3) != 0 {
		t.Fatalf("zero activity produced %+v / %d bytes, want empty", zero, len(dst3))
	}

	// Clearing every flower removes the butterfly source and its draw.
	var removed []lifeRemovedTuft
	for i := range m.Tufts {
		if m.Tufts[i].Kind == 1 {
			k := tuftSourceKey(&m.Tufts[i])
			removed = append(removed, lifeRemovedTuft{key: k, x: m.Tufts[i].Pos.X, z: m.Tufts[i].Pos.Z})
		}
	}
	c.removeTufts(removed)
	if len(c.butterflies.sources) != 0 {
		t.Fatalf("cleared flowers left %d butterfly sources", len(c.butterflies.sources))
	}
	_, _, _, after := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, life, false, &c, nil, 1440, 900)
	if after.butterflies != 0 || after.fireflies == 0 {
		t.Fatalf("after flower clearing counts = %+v, want no butterflies and surviving fireflies", after)
	}
}

func testAmbientLifeNeverSpawnsInWaterOrBlockedCell(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	for i := 0; i < 40; i++ {
		m.Tufts = append(m.Tufts, lifeTestTuft(0, -10+float32(i%8)*2.4, 0, -9+float32(i/8)*2.7))
	}
	// Block the cell holding the single highest-priority source; its wander
	// area is inside that module cell, so it must be skipped and the next
	// source chosen instead.
	m.Structures = []build.Structure{{Cells: []build.GridCell{build.BuildingCellAt(-10, -9)}}}
	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	life := environment.AmbientLife{FireflyActivity: 1}
	cam := lifeTestCamera(0, 0, 30, 0, 0.8)
	dst, _, _, counts := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, life, false, &c, nil, 1440, 900)
	if counts.fireflies == 0 {
		t.Fatal("all fireflies were skipped; expected promotion to unblocked cells")
	}
	for _, in := range decodeLifeInstances(dst) {
		if c.blockedAt(in.x, in.z) {
			t.Fatalf("firefly spawned inside blocked cell at (%.1f,%.1f)", in.x, in.z)
		}
	}
	// With the entire ground flooded no firefly may spawn.
	for i := range m.WaterSurface {
		m.WaterSurface[i] = 6
	}
	cm := buildLifeCacheWithCrowns(m, testValleyCrowns())
	dstW, _, _, cw := buildLifeInstances(nil, nil, nil, cam, 4.0, lifeTestUS, life, false, &cm, nil, 1440, 900)
	if cw.fireflies != 0 || len(dstW) != 0 {
		t.Fatalf("flooded map spawned %d fireflies", cw.fireflies)
	}
}

func testAmbientLifePositionIsCameraIndependentWhenPaused(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	// One grass clump and one flower clump at the focus: the same source is
	// chosen from either yaw, and its animation position must not depend on
	// where the camera is looking.
	m.Tufts = append(m.Tufts, lifeTestTuft(0, 0, 0, 0), lifeTestTuft(1, 2, 0, 1))
	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	life := environment.AmbientLife{FireflyActivity: 1, ButterflyActivity: 1}
	pos := func(yaw float32) (map[float32][3]float32, map[float32][3]float32) {
		cam := lifeTestCamera(0, 0, 30, yaw, 0.8)
		dst, _, _, counts := buildLifeInstances(nil, nil, nil, cam, 7.25, lifeTestUS, life, false, &c, nil, 1440, 900)
		ff := map[float32][3]float32{}
		bf := map[float32][3]float32{}
		for _, in := range decodeLifeInstances(dst) {
			switch in.kind {
			case float32(lifeKindFirefly):
				ff[in.seed] = [3]float32{in.x, in.y, in.z}
			case float32(lifeKindButterfly):
				bf[in.seed] = [3]float32{in.x, in.y, in.z}
			}
		}
		if counts.total() == 0 {
			t.Fatalf("yaw %.2f: no life submitted", yaw)
		}
		return ff, bf
	}
	baseF, baseB := pos(0)
	for _, yaw := range []float32{-0.45, 0.45} {
		f, b := pos(yaw)
		for seed, p := range baseF {
			if q, ok := f[seed]; ok && (q[0] != p[0] || q[2] != p[2]) {
				t.Fatalf("yaw %.2f moved a paused firefly: %v -> %v", yaw, p, q)
			}
		}
		for seed, p := range baseB {
			if q, ok := b[seed]; ok && (q[0] != p[0] || q[2] != p[2]) {
				t.Fatalf("yaw %.2f moved a paused butterfly: %v -> %v", yaw, p, q)
			}
		}
	}
}

func testAmbientLifeBirdRoutesAndSchedule(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	if len(c.routes) != lifeRouteCount {
		t.Fatalf("routes = %d, want %d", len(c.routes), lifeRouteCount)
	}
	lakeAnchorX, lakeAnchorZ := float32(10), float32(-10)
	// Route 0 is the main-lake corridor: it must pass within a few metres of
	// the lake centroid computed from the lake mask.
	best := float32(1e9)
	for i := 0; i < lifeRouteSamples; i++ {
		dx, dz := c.routes[0].xs[i]-lakeAnchorX, c.routes[0].zs[i]-lakeAnchorZ
		if d := float32(math.Sqrt(float64(dx*dx + dz*dz))); d < best {
			best = d
		}
	}
	if best > 8 {
		t.Fatalf("lake route 0 passes %.1f m from the lake centroid, want <= 8 m", best)
	}
	for ri := range c.routes {
		if c.routes[ri].durationMin < lifeBirdMinSeconds*lifeGameMinutesPerSecond-0.01 ||
			c.routes[ri].durationMin > lifeBirdMaxSeconds*lifeGameMinutesPerSecond+0.01 {
			t.Fatalf("route %d duration %.2f game min out of 4.5..8.5 real-second range", ri, c.routes[ri].durationMin)
		}
		if c.routes[ri].length <= 0 {
			t.Fatalf("route %d has zero length", ri)
		}
	}

	// Walk a summer day minute by minute and collect the distinct events. The
	// first valid event of the day must use route 0 (lake), starts fit inside
	// the bird window and are spaced about 3 game hours apart.
	type seenEvent struct {
		startMin int
		route    int
		size     int
		dur      float32
	}
	var events []seenEvent
	lastStart := -1
	for minute := 0; minute < 24*60; minute++ {
		ev, ok := activeBirdEvent(c.routes, lifeTestSeed, int64(minute)*environment.MicrosecondsPerMinute, mapgen.SeasonSummer)
		if !ok {
			continue
		}
		if int(ev.startMin+0.5) == lastStart {
			continue
		}
		lastStart = int(ev.startMin + 0.5)
		events = append(events, seenEvent{startMin: int(ev.startMin + 0.5), route: ev.route, size: ev.size, dur: ev.durMin})
	}
	if len(events) < 3 {
		t.Fatalf("summer day produced only %d bird events, want ~4", len(events))
	}
	if events[0].route != 0 {
		t.Fatalf("first event of day uses route %d, want lake route 0", events[0].route)
	}
	sunrise, sunset := environment.DaylightWindow(mapgen.SeasonSummer)
	for i, e := range events {
		if e.startMin < sunrise+30 || float32(e.startMin)+e.dur > float32(sunset-20)+1 {
			t.Fatalf("event %d at %d min outside bird window (%d..%d)", i, e.startMin, sunrise+30, sunset-20)
		}
		if e.size < 3 || e.size > 5 {
			t.Fatalf("flock size %d outside 3..5", e.size)
		}
		if i > 0 {
			gap := e.startMin - events[i-1].startMin
			if gap < 140 || gap > 220 {
				t.Fatalf("event gap %d min, want about 180 (3 game hours)", gap)
			}
		}
	}
	// Same instant resolves the same event; camera state is not an input.
	evA, okA := activeBirdEvent(c.routes, lifeTestSeed, int64(events[0].startMin+5)*environment.MicrosecondsPerMinute, mapgen.SeasonSummer)
	evB, okB := activeBirdEvent(c.routes, lifeTestSeed, int64(events[0].startMin+5)*environment.MicrosecondsPerMinute, mapgen.SeasonSummer)
	if !okA || !okB || evA != evB || evA.route != 0 || evA.size != events[0].size {
		t.Fatalf("bird event not repeatable at fixed world time: %+v/%v vs %+v/%v", evA, okA, evB, okB)
	}
	if _, ok := activeBirdEvent(c.routes, lifeTestSeed, int64(sunrise-20)*environment.MicrosecondsPerMinute, mapgen.SeasonSummer); ok {
		t.Fatal("bird event active before the activity window (paused event leak)")
	}

	// Winter is rarer: count valid scheduled slots for the same day.
	countSlots := func(season int) int {
		n := 0
		for slot := 0; slot < 8; slot++ {
			if _, ok := birdEventAt(lifeTestSeed, 0, slot, season); ok {
				n++
			}
		}
		return n
	}
	if countSlots(mapgen.SeasonDeepWinter) >= countSlots(mapgen.SeasonSummer) {
		t.Fatalf("winter slots %d not rarer than summer %d", countSlots(mapgen.SeasonDeepWinter), countSlots(mapgen.SeasonSummer))
	}
}

func testWindowLightUniformAndShaderGuards(t *testing.T) {
	l := environment.AmbientLife{WindowDusk: 0.25, WindowDawn: 0.5, RainWarm: 0.75, Starlight: 0.4}
	if got := packSceneNight(l); got != ([4]float32{0.25, 0.5, 0.75, 0.4}) {
		t.Fatalf("packSceneNight = %v, want dusk/dawn/rain/star order", got)
	}
	if got := packSceneNight(environment.AmbientLife{WindowDusk: 3, WindowDawn: -1, RainWarm: 9, Starlight: -2}); got != ([4]float32{1, 0, 1, 0}) {
		t.Fatalf("clamped packSceneNight = %v", got)
	}

	// FrameTime override semantics: night=off removes only window light/stars;
	// the fauna filter only removes classes. r02 rule: HideLife (active build
	// preview) hides butterflies + fireflies only, keeping birds and window
	// light; HidePrecip (title/loading) turns off the whole 0.2.5 set.
	noon := lifeTestUS
	clear := environment.WeatherLocked(environment.WeatherClear)
	base := FrameTime{WorldUS: noon, Seed: lifeTestSeed}
	if got := base.ambientLifeAt(mapgen.SeasonSpring, clear); got.WindowDusk != 0 || got.WindowDawn != 1 || got.ButterflyActivity <= 0 {
		t.Fatalf("base daylight life = %+v, want day window/active butterflies", got)
	}
	night := FrameTime{WorldUS: 23 * 60 * environment.MicrosecondsPerMinute, Seed: lifeTestSeed, NightMode: environment.NightModeOff}
	got := night.ambientLifeAt(mapgen.SeasonSummer, clear)
	if got.WindowDusk != 0 || got.WindowDawn != 0 || got.RainWarm != 0 || got.Starlight != 0 {
		t.Fatalf("night=off left window/starlight: %+v", got)
	}
	if got.FireflyActivity <= 0 {
		t.Fatalf("night=off suppressed fauna: %+v", got)
	}
	faunaNight := FrameTime{WorldUS: 23 * 60 * environment.MicrosecondsPerMinute, Seed: lifeTestSeed, FaunaMode: environment.FaunaModeBirds}
	got = faunaNight.ambientLifeAt(mapgen.SeasonSummer, clear)
	if got.FireflyActivity != 0 || got.ButterflyActivity != 0 || got.WindowDusk <= 0 {
		t.Fatalf("fauna=birds did not filter only fauna or lost window light: %+v", got)
	}
	// Build preview (HideLife): birds keep flying, butterflies + fireflies are
	// hidden, and window light survives so dusk previews still read lit houses.
	// r02 P2-2: the bird flock must NOT vanish when the build tool opens.
	hidden := FrameTime{WorldUS: noon, Seed: lifeTestSeed, HideLife: true}
	got = hidden.ambientLifeAt(mapgen.SeasonSummer, clear)
	if got.ButterflyActivity != 0 || got.FireflyActivity != 0 {
		t.Fatalf("HideLife did not hide butterflies/fireflies: %+v", got)
	}
	if got.BirdActivity <= 0 {
		t.Fatalf("HideLife hid the sky bird flock too (r02 P2-2 regression): %+v", got)
	}
	if got.WindowDusk != 0 || got.WindowDawn != 1 {
		t.Fatalf("HideLife changed the daylight window state: %+v", got)
	}
	// Spring noon is the strict case: normal life has bird + butterfly active.
	springHidden := FrameTime{WorldUS: noon, Seed: lifeTestSeed, HideLife: true}
	springGot := springHidden.ambientLifeAt(mapgen.SeasonSpring, clear)
	if springGot.BirdActivity <= 0 || springGot.ButterflyActivity != 0 {
		t.Fatalf("spring HideLife = birds %.2f butterflies %.2f, want birds on / butterflies off", springGot.BirdActivity, springGot.ButterflyActivity)
	}
	litNight := FrameTime{WorldUS: 23 * 60 * environment.MicrosecondsPerMinute, Seed: lifeTestSeed, HideLife: true}
	got = litNight.ambientLifeAt(mapgen.SeasonSummer, clear)
	if got.WindowDusk != 1 || got.FireflyActivity != 0 {
		t.Fatalf("HideLife semantics changed unexpectedly: %+v", got)
	}
	// Title/loading reuse HidePrecip for the whole 0.2.5 effect set.
	loading := FrameTime{WorldUS: 23 * 60 * environment.MicrosecondsPerMinute, Seed: lifeTestSeed, HidePrecip: true}
	if got = loading.ambientLifeAt(mapgen.SeasonSummer, clear); got != (environment.AmbientLife{}) {
		t.Fatalf("HidePrecip left 0.2.5 effects on title/loading: %+v", got)
	}
	preview := previewSceneState(0.42, mapgen.SeasonSpring)
	if preview.night != ([4]float32{}) || preview.life != (environment.AmbientLife{}) {
		t.Fatalf("preview got new 0.2.5 effects: %+v/%+v", preview.night, preview.life)
	}
	r := &Renderer{}
	st := r.sceneStateAt(FrameTime{WorldUS: 12 * 60 * environment.MicrosecondsPerMinute, Seed: lifeTestSeed, NightMode: environment.NightModeOff}, mapgen.SeasonSpring, clear, environment.SurfaceState{}, environment.LightingAt(0.5, mapgen.SeasonSpring))
	if st.life.WindowDusk != 0 || st.life.Starlight != 0 {
		t.Fatalf("scene state did not apply night=off: %+v", st.life)
	}

	for _, need := range []string{
		"fn window_lamp_weight(house_offset: f32) -> f32 {",
		"let dusk = smoothstep(start, start + 0.25, clamp(scene.night.x, 0.0, 1.0));",
		"let dawn = smoothstep(start, start + 0.25, clamp(scene.night.y, 0.0, 1.0));",
		"return dusk * (1.0 - dawn);",
	} {
		if !strings.Contains(commonWGSL, need) {
			t.Fatalf("common WGSL missing window lamp behavior: %s", need)
		}
	}
	for _, need := range []string{
		"let is_glass = yardMat >= 0.345;",
		"let lamp_index = round(select((yardMat - 0.33) * 1000.0, (yardMat - 0.36) * 1000.0, is_glass));",
		"lamp_strength = select(0.20, 1.0, is_glass);",
		"let lamp = window_lamp_weight(lamp_offset);",
		"let glow = amber * (lamp * lamp_strength * 0.62 * (1.0 - 0.12 * warm));",
		"lit += glow;",
	} {
		if !strings.Contains(propsWGSL, need) {
			t.Fatalf("props WGSL missing 0.2.5 window light: %s", need)
		}
	}
	if strings.Index(propsWGSL, "lit += glow;") > strings.Index(propsWGSL, "lit = sky_distance_fog(lit, in.world_pos);") {
		t.Fatal("window emission must be added before distance fog")
	}
	// The lamp material tags must be pasted from the same narrow-band constants
	// the buildmesh writer uses.
	if !strings.Contains(propsWGSL, "0.33") || !strings.Contains(propsWGSL, "0.36") {
		t.Fatal("shader lamp tags lost the 0.33/0.36 base bands")
	}
	drawSrc, err := os.ReadFile("draw.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, need := range []string{
		"put4(208, st.night[0], st.night[1], st.night[2], st.night[3])",
		"life: currentState.life, worldUS: worldUS",
	} {
		if !strings.Contains(string(drawSrc), need) {
			t.Fatalf("draw.go missing 0.2.5 wiring: %s", need)
		}
	}
	// r02 P2-2: the batch must not be suppressed wholesale by the build tool;
	// only title/loading (p.hide = HidePrecip) and the resolved life weights
	// decide what is drawn. HideLife no longer exists as a draw-stage flag.
	if strings.Contains(string(drawSrc), "hideLife") {
		t.Fatal("draw.go still carries the r01 hideLife batch suppression flag")
	}
	// Ambient life draws after falling leaves and before precipitation.
	if strings.Index(string(drawSrc), "r.drawFalling(pass, sceneGroup, res, precip)") > strings.Index(string(drawSrc), "r.drawAmbientLife(pass, sceneGroup, res, precip)") {
		t.Fatal("ambient life must draw after falling")
	}
	if strings.Index(string(drawSrc), "r.drawAmbientLife(pass, sceneGroup, res, precip)") > strings.Index(string(drawSrc), "r.drawPrecipitation(pass, sceneGroup, res, precip)") {
		t.Fatal("ambient life must draw before precipitation")
	}
	shaderSrc, err := os.ReadFile("shaders.go")
	if err != nil {
		t.Fatal(err)
	}
	_ = shaderSrc
	lifeSrc, err := os.ReadFile("ambient_life.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, need := range []string{
		"struct LifeIn {",
		"let flap = 0.42 + 0.58 * abs(cos(t * (8.5 + 4.0 * seed) + phase * 6.2831853));",
		"let wing = (1.0 - smoothstep(0.62, 1.0, wingX)) * (1.0 - smoothstep(0.84, 1.0, ax));",
		"let head = 1.0 - smoothstep(0.60, 1.0, length(vec2<f32>((in.uv.x - 0.50) / 0.11, in.uv.y / 0.085)));",
		"rgb = sky_distance_fog(clamp(rgb, vec3<f32>(0.0), vec3<f32>(1.25)), in.world_pos);",
		// r02 P2-1: 3x3 sprite grid, wing tips move about a fixed fuselage row.
		"var corners = array<vec2<f32>, 24>(",
		"let wingRow = abs(corner.y);",
		"let tip = 0.34 * flapAmt * flap * wingRow;",
		"pass.DrawInstanced(24, uint32(n), 0, 0)",
		"r.countDraw(n*8, n)",
	} {
		if !strings.Contains(string(lifeSrc), need) {
			t.Fatalf("ambient-life shader missing guarded behavior: %s", need)
		}
	}
	// The old always-1 squared corner term must be gone: it moved the whole
	// silhouette instead of the wing tips (r02 P2-1).
	if strings.Contains(string(lifeSrc), "corner.y * corner.y") {
		t.Fatal("bird shader still uses the always-1 corner.y * corner.y bobbing term")
	}
	// Build-preview rule: the batch early-out must NOT include a hideLife flag.
	if strings.Contains(string(lifeSrc), "p.hideLife") {
		t.Fatal("drawAmbientLife still returns early for build previews")
	}
	if !strings.Contains(string(lifeSrc), "if pass == nil || res == nil || p.cam == nil || p.hide || r.lifePipe == nil") {
		t.Fatal("drawAmbientLife lost the title/loading (p.hide) early-out")
	}
}

// TestAmbientLifeBuildPreviewKeepsBirdsInFlight is the r02 P2-2 regression:
// with the build tool active, butterflies/fireflies are hidden but the same
// bird flock keeps being submitted in the same frame.
func testAmbientLifeBuildPreviewKeepsBirdsInFlight(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	// Build the routes first so the flower bed can sit under the first event's
	// midpoint (the lake corridor anchor), putting birds and butterflies in the
	// same operating framing.
	routes := buildBirdRoutesWithCrowns(m, testValleyCrowns())
	if len(routes) == 0 {
		t.Fatal("no bird routes built")
	}
	var ev birdEvent
	found := false
	for minute := 0; minute < 24*60; minute++ {
		e, ok := activeBirdEvent(routes, lifeTestSeed, int64(minute)*environment.MicrosecondsPerMinute, mapgen.SeasonSummer)
		if ok && e.route == 0 {
			ev, found = e, true
			break
		}
	}
	if !found {
		t.Fatal("no lake-route bird event found on day 0")
	}
	worldUS := int64(ev.startMin+ev.durMin*0.5) * environment.MicrosecondsPerMinute
	px, _, pz, _, _ := routes[0].sample(0.5)
	for i := 0; i < 60; i++ {
		m.Tufts = append(m.Tufts, lifeTestTuft(0, px-12+float32(i%12)*2.0, 0, pz-10+float32(i/12)*3.7))
	}
	for i := 0; i < 18; i++ {
		m.Tufts = append(m.Tufts, lifeTestTuft(1, px-11+float32(i%6)*3.1, 0, pz-8+float32(i/6)*2.7))
	}
	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	cam := lifeTestCamera(px, pz, 32, 0, 0.72)

	clear := environment.WeatherLocked(environment.WeatherClear)
	normal := FrameTime{WorldUS: worldUS, Seed: lifeTestSeed}.ambientLifeAt(mapgen.SeasonSummer, clear)
	preview := FrameTime{WorldUS: worldUS, Seed: lifeTestSeed, HideLife: true}.ambientLifeAt(mapgen.SeasonSummer, clear)
	if normal.BirdActivity <= 0 || normal.ButterflyActivity <= 0 {
		t.Fatalf("normal mid-morning frame = birds %.2f butterflies %.2f, want both active", normal.BirdActivity, normal.ButterflyActivity)
	}
	if preview.BirdActivity != normal.BirdActivity || preview.ButterflyActivity != 0 || preview.FireflyActivity != 0 {
		t.Fatalf("build preview life = %+v, want same bird weight %.2f and no butterflies/fireflies", preview, normal.BirdActivity)
	}

	_, _, _, nCounts := buildLifeInstances(nil, nil, nil, cam, 6.0, worldUS, normal, false, &c, nil, 1440, 900)
	_, _, _, pCounts := buildLifeInstances(nil, nil, nil, cam, 6.0, worldUS, preview, false, &c, nil, 1440, 900)
	if nCounts.birds == 0 {
		t.Fatal("normal frame submitted no birds; fixture cannot prove the build-preview rule")
	}
	if pCounts.birds == 0 || pCounts.birds != nCounts.birds {
		t.Fatalf("build preview birds = %d, want same %d as normal (the flock must keep flying)", pCounts.birds, nCounts.birds)
	}
	if pCounts.butterflies != 0 || pCounts.fireflies != 0 {
		t.Fatalf("build preview still submitted ground fauna: %+v", pCounts)
	}
	if nCounts.butterflies == 0 {
		t.Fatalf("normal frame submitted no butterflies (%+v); fixture cannot show the difference", nCounts)
	}
	// A paused build preview is identical to a paused normal frame for birds:
	// both use the same world time and animation seconds (only the weights differ).
	lifeAgain := FrameTime{WorldUS: worldUS, Seed: lifeTestSeed, HideLife: true}.ambientLifeAt(mapgen.SeasonSummer, clear)
	if lifeAgain != preview {
		t.Fatal("build-preview life is not deterministic at the paused instant")
	}
}

func testAmbientLifeBirdInstancesRenderAndFade(t *testing.T) {
	m := lifeTestMap(mapgen.SeasonSummer)
	c := buildLifeCacheWithCrowns(m, testValleyCrowns())
	// Find a day-0 summer event on the lake route and sample its midpoint.
	var ev birdEvent
	found := false
	for minute := 0; minute < 24*60; minute++ {
		e, ok := activeBirdEvent(c.routes, lifeTestSeed, int64(minute)*environment.MicrosecondsPerMinute, mapgen.SeasonSummer)
		if ok && e.route == 0 {
			ev, found = e, true
			break
		}
	}
	if !found {
		t.Fatal("no lake-route bird event found on day 0")
	}
	worldUS := int64(ev.startMin+ev.durMin*0.5) * environment.MicrosecondsPerMinute
	// Point the game camera at the route midpoint (the flock's world position
	// is camera independent; this only frames it for the in-view filter).
	px, py, pz, _, _ := c.routes[0].sample(0.5)
	cam := lifeTestCamera(px, pz, 46, 0, 0.8)
	life := environment.AmbientLife{BirdActivity: 1}
	dst, _, _, counts := buildLifeInstances(nil, nil, nil, cam, 1.0, worldUS, life, false, &c, nil, 1440, 900)
	if counts.birds == 0 {
		t.Fatalf("mid-flight lake event produced no in-view birds (pos %.1f,%.1f,%.1f)", px, py, pz)
	}
	if counts.birds > lifeBirdMax {
		t.Fatalf("bird count %d exceeds hard cap %d", counts.birds, lifeBirdMax)
	}
	ins := decodeLifeInstances(dst)
	head := float32(-99)
	for _, in := range ins {
		if in.kind == float32(lifeKindBird) && in.aux != head {
			head = in.aux
		}
	}
	if head == -99 {
		t.Fatal("no bird instance decoded")
	}
	// Low quality keeps at most three birds and never increases count.
	_, _, _, low := buildLifeInstances(nil, nil, nil, cam, 1.0, worldUS, life, true, &c, nil, 1440, 900)
	if low.birds > lifeBirdLow || low.birds > counts.birds {
		t.Fatalf("low-quality birds = %d, want <=3 and <= normal %d", low.birds, counts.birds)
	}
	// Weather suppression reaches the instances as reduced alpha, not a
	// boolean switch.
	dstDim, _, _, dim := buildLifeInstances(nil, nil, nil, cam, 1.0, worldUS, environment.AmbientLife{BirdActivity: 0.25}, false, &c, nil, 1440, 900)
	if dim.birds != counts.birds {
		t.Fatalf("weather weight changed count %d -> %d, want continuous alpha fade", counts.birds, dim.birds)
	}
	maxA, maxADim := float32(0), float32(0)
	for _, in := range decodeLifeInstances(dst) {
		if in.kind == float32(lifeKindBird) && in.alpha > maxA {
			maxA = in.alpha
		}
	}
	for _, in := range decodeLifeInstances(dstDim) {
		if in.kind == float32(lifeKindBird) && in.alpha > maxADim {
			maxADim = in.alpha
		}
	}
	if maxADim >= maxA*0.9 {
		t.Fatalf("weather suppression did not dim bird alpha: %.3f vs %.3f", maxADim, maxA)
	}
}

func testWindowLampWeightFormula(t *testing.T) {
	// Mirror of the shader window_lamp_weight to lock the intended timing:
	// first house (offset 0) fades over the first 15 minutes of the hour;
	// last house (offset 1) starts at 45 minutes and finishes at 60.
	weight := func(offset, dusk, dawn float32) float32 {
		start := offset * 0.75
		ss := func(x float32) float32 {
			if x <= start {
				return 0
			}
			if x >= start+0.25 {
				return 1
			}
			u := (x - start) / 0.25
			return u * u * (3 - 2*u)
		}
		return ss(dusk) * (1 - ss(dawn))
	}
	if got := weight(0, 0, 0); got != 0 {
		t.Fatalf("noon/offset0 weight = %v, want 0", got)
	}
	if got := weight(0, 0.125, 0); math.Abs(float64(got-0.5)) > 1e-5 {
		t.Fatalf("offset0 at sunset+15min weight = %v, want 0.5", got)
	}
	if got := weight(0, 0.25, 0); got != 1 {
		t.Fatalf("offset0 at sunset+30min weight = %v, want 1", got)
	}
	if got := weight(1, 0.5, 0); got != 0 {
		t.Fatalf("offset1 at sunset weight = %v, want 0 (starts at 45 min)", got)
	}
	if got := weight(1, 1, 0); got != 1 {
		t.Fatalf("offset1 at sunset+60min weight = %v, want 1", got)
	}
	// In the dawn window the first house (offset 0) fades out over
	// sunrise-30..sunrise-15 and the last house over sunrise+15..sunrise+30.
	if got := weight(0, 1, 1); got != 0 {
		t.Fatalf("offset0 at sunrise+30min weight = %v, want 0", got)
	}
	if got := weight(0, 1, 0.125); math.Abs(float64(got-0.5)) > 1e-5 {
		t.Fatalf("offset0 at sunrise-15min weight = %v, want 0.5", got)
	}
	if got := weight(0, 1, 0.5); got != 0 {
		t.Fatalf("offset0 at sunrise weight = %v, want 0 (faded first)", got)
	}
	if got := weight(1, 1, 0.5); got != 1 {
		t.Fatalf("offset1 at sunrise weight = %v, want 1 (fades last)", got)
	}
	if got := weight(1, 1, 0.875); math.Abs(float64(got-0.5)) > 1e-5 {
		t.Fatalf("offset1 at sunrise+15min weight = %v, want 0.5", got)
	}
	if got := weight(1, 1, 1); got != 0 {
		t.Fatalf("offset1 at sunrise+30min weight = %v, want 0", got)
	}
}

func TestAmbientLifeSourceCaches(t *testing.T) {
	t.Run("AmbientLifeCacheMergesGrassAndFlowers", testAmbientLifeCacheMergesGrassAndFlowers)
	t.Run("AmbientLifeInstancesCapsAndLowQuality", testAmbientLifeInstancesCapsAndLowQuality)
	t.Run("AmbientLifeNeverSpawnsInWaterOrBlockedCell", testAmbientLifeNeverSpawnsInWaterOrBlockedCell)
	t.Run("AmbientLifePositionIsCameraIndependentWhenPaused", testAmbientLifePositionIsCameraIndependentWhenPaused)
}

func TestAmbientLifeBirdsAndPreview(t *testing.T) {
	t.Run("AmbientLifeBirdRoutesAndSchedule", testAmbientLifeBirdRoutesAndSchedule)
	t.Run("AmbientLifeBuildPreviewKeepsBirdsInFlight", testAmbientLifeBuildPreviewKeepsBirdsInFlight)
	t.Run("AmbientLifeBirdInstancesRenderAndFade", testAmbientLifeBirdInstancesRenderAndFade)
}

func TestWindowLightUniformAndFormula(t *testing.T) {
	t.Run("WindowLightUniformAndShaderGuards", testWindowLightUniformAndShaderGuards)
	t.Run("WindowLampWeightFormula", testWindowLampWeightFormula)
}
