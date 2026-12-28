package render

import (
	"encoding/binary"
	"math"
	"sort"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo-game/pkg/scene3d"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/build"
	"valleyhaven/internal/environment"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
)

const (
	// fallingMaxInstances is the normal per-scene hard cap (the 0.2.4 first
	// round targets 3..8 visible petals/leaves and allows a short gust burst).
	fallingMaxInstances = 32
	// fallingLowInstances is the low-quality cap; wind sway itself is never
	// reduced by quality.
	fallingLowInstances   = 12
	fallingInstanceStride = 48 // pos vec4 + misc vec4 + linear colour/tumble vec4
	// Camera-distance fade keeps falling particles stable across natural-LOD
	// switches; it is orthogonal to the focus radius below. Low quality drops
	// far sources and leaf tumbling first, matching the plan's degradation
	// order.
	fallingFadeStart          = float32(120)
	fallingLowFadeStart       = float32(80)
	fallingFadeEnd            = float32(165)
	fallingLowFadeEnd         = float32(115)
	fallingKindsPetal   uint8 = 0
	fallingKindsLeaf    uint8 = 1
)

// fallingTerrain is the pure ground/water query the falling path needs. It is
// satisfied by *mapgen.Map and lets the particle math be tested with a small
// synthetic surface.
type fallingTerrain interface {
	HeightAt(x, z float32) float32
	WaterAt(x, z float32) float32
}

// fallingSource is one eligible canopy cached with the map, organized by the
// existing natural chunks. Its seed is derived from the map seed and the
// stable tree fields (position/scale/colour/kind), never from its slice index.
type fallingSource struct {
	key         uint64
	kind        uint8
	x, y, z     float32
	crownTop    float32 // trunk base to the variant's measured crown top, world metres
	crownRadius float32 // outermost foliage radius of that crown, world metres
	tint        [3]float32
	seed        uint64
	chunk       int
}

// fallingBroadleafCrown returns the measured outer canopy of the broadleaf mesh
// variant the renderer picks for this tree (same pickVariantHash as
// uploadInstances). Both LOD meshes share the variant order and spec, so the
// extent stays stable when the tree crosses a natural-LOD switch.
func fallingBroadleafCrown(t *mapgen.Tree) kit.CrownExtent {
	return fallingBroadleafCrownWith(t, valleyCrowns())
}

func fallingBroadleafCrownWith(t *mapgen.Tree, crowns []kit.CrownExtent) kit.CrownExtent {
	if len(crowns) == 0 {
		return kit.CrownExtent{Top: 8.5, Radius: 3.5}
	}
	h := pickVariantHash(t.Pos.X, t.Pos.Z)
	v := int((h - math.Floor(h)) * float64(len(crowns)))
	if v >= len(crowns) {
		v = len(crowns) - 1
	}
	if v < 0 {
		v = 0
	}
	return crowns[v]
}

// fallingCache lives with mapResources. previous/current maps keep their own
// seasons, sources and structure occupancy, so a crossfade can never move an
// autumn petal into a winter map.
type fallingCache struct {
	ready    bool
	seed     uint64
	season   int
	terrain  fallingTerrain
	sources  []fallingSource
	byChunk  [naturalChunkGrid * naturalChunkGrid][]int32
	occupied map[build.GridCell]struct{}
}

func fallingHash(seed uint64, a uint64, salt uint64) uint64 {
	x := seed ^ 0x9e3779b97f4a7c15
	x ^= a * 0xbf58476d1ce4e5b9
	x ^= salt * 0x94d049bb133111eb
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func fallingUnit(h uint64) float32 {
	return float32(h>>40) / float32(uint64(1)<<24)
}

func fallingHashUnit(seed, a, salt uint64) float32 {
	return fallingUnit(fallingHash(seed, a, salt))
}

// isSpringBlossomTree is the one named home for the 0.2.4 spring source rule,
// matching mapgen's TestSpringAddsBlossomsAndMoreFlowers: pale pink/cream
// broadleaf trees only. Conifers and green spring broadleaf trees never emit.
func isSpringBlossomTree(t *mapgen.Tree) bool {
	if t.Kind != mapgen.TreeBroadleaf {
		return false
	}
	if t.Foliage != mapgen.FoliageUnset {
		return t.Foliage == mapgen.FoliageBlossom
	}
	// Hand-built test fixtures may predate the stable class field.
	return t.Color[0] > 0.9 && t.Color[2] > 0.7
}

// isWarmAutumnTree keeps early/deep autumn leaf sources to broadleaf trees
// whose mother tint is already gold, orange or rust rather than green. The
// leaf colour is then taken from that mother tint.
func isWarmAutumnTree(t *mapgen.Tree) bool {
	if t.Kind != mapgen.TreeBroadleaf {
		return false
	}
	if t.Foliage != mapgen.FoliageUnset {
		return t.Foliage == mapgen.FoliageGold || t.Foliage == mapgen.FoliageRust
	}
	// Hand-built test fixtures may predate the stable class field.
	r, g, b := t.Color[0], t.Color[1], t.Color[2]
	// Gold/orange/rust have a green channel clearly above blue; pale pink
	// blossom tints (r and g both near the top) must never become autumn
	// leaves if a fixture happens to hand them to an autumn season.
	return r > 0.60 && r > g*0.92 && g > b*1.10
}

// fallingKindForTree applies the season's source filter. Spring emits petals
// only from blossom broadleaf trees; early autumn emits a smaller number of
// warm leaves, deep autumn more orange-brown leaves; summer and winter emit
// none (winter keeps only wind and the existing snow).
func fallingKindForTree(season int, t *mapgen.Tree) (uint8, bool) {
	switch season {
	case mapgen.SeasonSpring:
		return fallingKindsPetal, isSpringBlossomTree(t)
	case mapgen.SeasonEarly, mapgen.SeasonLate:
		return fallingKindsLeaf, isWarmAutumnTree(t)
	default:
		return 0, false
	}
}

// collectFallingSources builds the stable source list for one map. It is only
// run on a full prop upload or when trees actually changed, never per frame.
func collectFallingSources(seed uint64, season int, trees []mapgen.Tree, half float32) []fallingSource {
	return collectFallingSourcesWithCrowns(seed, season, trees, half, valleyCrowns())
}

func collectFallingSourcesWithCrowns(seed uint64, season int, trees []mapgen.Tree, half float32, crowns []kit.CrownExtent) []fallingSource {
	if season != mapgen.SeasonSpring && season != mapgen.SeasonEarly && season != mapgen.SeasonLate {
		return nil
	}
	sources := make([]fallingSource, 0, len(trees)/8+1)
	for i := range trees {
		t := &trees[i]
		kind, ok := fallingKindForTree(season, t)
		if !ok {
			continue
		}
		ts := treeInstanceScale(t)
		crown := fallingBroadleafCrownWith(t, crowns)
		key := treeSourceKey(t)
		srcSeed := fallingHash(seed, key, 0x51)
		sources = append(sources, fallingSource{
			key:         key,
			kind:        kind,
			x:           t.Pos.X,
			y:           t.Pos.Y,
			z:           t.Pos.Z,
			crownTop:    crown.Top * ts.Y,
			crownRadius: crown.Radius * (ts.X + ts.Z) * 0.5,
			tint:        t.Color,
			seed:        srcSeed,
			chunk:       chunkIndexForHalf(t.Pos.X, t.Pos.Z, half),
		})
	}
	return sources
}

func (c *fallingCache) reindex() {
	for i := range c.byChunk {
		c.byChunk[i] = c.byChunk[i][:0]
	}
	for i := range c.sources {
		src := &c.sources[i]
		if src.chunk < 0 || src.chunk >= len(c.byChunk) {
			src.chunk = 0
		}
		c.byChunk[src.chunk] = append(c.byChunk[src.chunk], int32(i))
	}
}

// refreshOccupancy caches structure cells (cottages, farms and roads) so the
// per-frame falling path never walks building polygons. It is rebuilt with
// every incremental placement, even when no tree was removed, because a new
// yard or road can still intercept a previously open landing.
func (c *fallingCache) refreshOccupancy(m *mapgen.Map) {
	if m == nil {
		c.occupied = nil
		return
	}
	occ := make(map[build.GridCell]struct{})
	for i := range m.Structures {
		for _, cell := range m.Structures[i].Cells {
			occ[cell] = struct{}{}
		}
	}
	c.occupied = occ
	c.terrain = m
}

// buildFallingCache constructs the map-lifetime source and collision caches.
func buildFallingCache(m *mapgen.Map) fallingCache {
	return buildFallingCacheWithCrowns(m, valleyCrowns())
}

func buildFallingCacheWithCrowns(m *mapgen.Map, crowns []kit.CrownExtent) fallingCache {
	if m == nil {
		return fallingCache{}
	}
	c := fallingCache{
		ready:   true,
		seed:    m.Params.Seed,
		season:  m.Params.Season,
		terrain: m,
		sources: collectFallingSourcesWithCrowns(m.Params.Seed, m.Params.Season, m.Trees, m.Params.Layout().Half, crowns),
	}
	c.reindex()
	c.refreshOccupancy(m)
	return c
}

// retainSources removes sources whose tree was cleared by an incremental
// placement. Every source past its key is dropped, so the very next frame
// rebuilds particles without the missing canopy (no orphaned in-flight leaf
// remains). Surviving source seeds and chunk membership stay unchanged.
func (c *fallingCache) retainSources(m *mapgen.Map) {
	if !c.ready || m == nil {
		return
	}
	alive := make(map[uint64]struct{}, len(m.Trees))
	for i := range m.Trees {
		alive[treeSourceKey(&m.Trees[i])] = struct{}{}
	}
	kept := c.sources[:0]
	for i := range c.sources {
		if _, ok := alive[c.sources[i].key]; ok {
			kept = append(kept, c.sources[i])
		}
	}
	c.sources = kept
	c.reindex()
}

func (c *fallingCache) blockedAt(x, z float32) bool {
	if c == nil || len(c.occupied) == 0 {
		return false
	}
	_, ok := c.occupied[build.BuildingCellAt(x, z)]
	return ok
}

func fallingSurfaceY(t fallingTerrain, x, z float32) float32 {
	if t == nil {
		return 0
	}
	g := t.HeightAt(x, z)
	w := t.WaterAt(x, z)
	if w > g {
		return w
	}
	return g
}

// fallingBurstVariants is the small number of petals/leaves one canopy
// releases as a gust front reaches it. Spring blossom and early autumn release
// 3..4 candidates from each eligible warm broadleaf (some stay hidden behind
// the crown at true scene depth); deep autumn releases 1..2 from each warm
// broadleaf, so it reads denser mainly because it has far more eligible trees
// rather than a bigger burst per tree.
func fallingBurstVariants(season int, u float32) int {
	// P2-2 rework: with true scene depth some leaves are naturally hidden by
	// the crown, so spring and early autumn release a small extra candidate
	// per crown (3–4). Deep autumn already has many warm source trees and
	// keeps its lighter 1–2. The 32-instance budget still hard-caps the frame.
	if season == mapgen.SeasonSpring || season == mapgen.SeasonEarly {
		return 3 + int(u*2.0)
	}
	return 1 + int(u*2.0)
}

// fallingFocusRadius keeps the source scan local while respecting the season's
// source density: blossom trees are sparse and need a wider nearby crown
// search; deep autumn has many warm broadleaf sources and stays tighter so a
// gust does not carpet the frame. Low quality uses a nearer radius first.
func fallingFocusRadius(season int, lowSpec bool) float32 {
	if lowSpec {
		switch season {
		case mapgen.SeasonSpring:
			return 52
		case mapgen.SeasonEarly:
			return 50
		default:
			return 32
		}
	}
	switch season {
	case mapgen.SeasonSpring:
		return 78
	case mapgen.SeasonEarly:
		return 80
	default:
		return 46
	}
}

// fallingCandidate is reusable scratch for one frame's active petals/leaves.
// It is filled only from visible chunks within the focus radius and sorted by
// a stable hash priority before the hard cap is applied.
type fallingCandidate struct {
	src      *fallingSource
	cycle    int64
	priority uint64
	x, y, z  float32
	size     float32
	rot      float32
	tumble   float32
	alpha    float32
	seed     float32
	kind     uint8
	r, g, b  float32
}

// buildFallingInstances is pure CPU work: it emits up to 32 (12 on low
// quality) deterministic petals/leaves from eligible visible tree crowns,
// pre-checks the landing and mid-path against ground, water and cached
// structure cells, and fades them out before contact. The candidate slice is
// reused by the renderer across frames; the returned count is the instance
// count and dst holds count*fallingInstanceStride bytes.
// fallingClipPath finds where the trajectory meets the ground/water surface or
// a structure cell. It returns the clipped final height and fraction of the
// path reached, mirroring the original sampling order.
func fallingClipPath(c *fallingCache, horizontal func(float32) (float32, float32), sy float32) (endY, endFrac float32) {
	endX, endZ := horizontal(1)
	endY = fallingSurfaceY(c.terrain, endX, endZ)
	endFrac = 1
	blocked := false
	const samples = 5
	for si := 1; si <= samples; si++ {
		sf := float32(si) / float32(samples)
		px, pz := horizontal(sf)
		if c.blockedAt(px, pz) {
			endFrac = sf
			blocked = true
			break
		}
		if si == samples {
			break
		}
		py := sy + (endY-sy)*float32(math.Pow(float64(sf), 1.32))
		if py <= fallingSurfaceY(c.terrain, px, pz)+0.06 {
			endFrac = sf
			endY = fallingSurfaceY(c.terrain, px, pz)
			break
		}
	}
	if blocked {
		baseEndY := fallingSurfaceY(c.terrain, endX, endZ)
		endY = sy + (baseEndY-sy)*float32(math.Pow(float64(endFrac), 1.32))
	}
	return endY, endFrac
}

type fallingRand struct {
	seed, key uint64
}

func (h fallingRand) unit(salt uint64) float32 {
	return fallingHashUnit(h.seed, h.key, salt)
}

type fallingBuild struct {
	c         *fallingCache
	cam       *scene3d.Camera
	elapsed   float32
	wind      environment.Wind
	lowSpec   bool
	dirX      float32
	dirZ      float32
	perpX     float32
	perpZ     float32
	windTheta float64
	focusX    float32
	focusZ    float32
	focusR2   float32
	camX      float32
	camY      float32
	camZ      float32
	fadeStart float32
	fadeEnd   float32
	viewW     float32
	viewH     float32
	marginX   float32
	marginY   float32
	budget    int
}

func (b *fallingBuild) sourceVisible(src *fallingSource, visibleChunks []bool) bool {
	if len(visibleChunks) > 0 && (src.chunk < 0 || src.chunk >= len(visibleChunks) || !visibleChunks[src.chunk]) {
		return false
	}
	dxF, dzF := src.x-b.focusX, src.z-b.focusZ
	return dxF*dxF+dzF*dzF <= b.focusR2
}

// appendSource emits the cycles released by one canopy within the gust window
// and keeps only candidates that survive landing, occlusion and screen tests.
func (b *fallingBuild) appendSource(dst []fallingCandidate, src *fallingSource) []fallingCandidate {
	period := environment.WindGustPeriodSeconds
	// Each canopy releases its small flurry as the gust front reaches its
	// own trunk: the event phase is aligned to the shared travelling
	// envelope on the fixed main axis. This is what makes falling appear
	// in short gusts rather than as an even per-tree trickle, and it stays
	// deterministic and paused-safe because the phase depends only on the
	// frozen wind state and the stable tree position.
	along := src.x*b.wind.AxisX + src.z*b.wind.AxisZ
	// The flurry starts a beat before the front's peak reaches the trunk:
	// petals need that head start to fall clear of the canopy and be
	// readable at the gust peak itself.
	offset := (0.5-b.wind.GustSeed)*period + along/environment.WindGustSpeed - 1.0
	offset -= float32(math.Floor(float64(offset/period))) * period
	variants := fallingBurstVariants(b.c.season, fallingHashUnit(src.seed, 0x12, 0x3b))
	cur := int64(math.Floor(float64((b.elapsed - offset) / period)))
	for k := cur - 1; k <= cur+1; k++ {
		if k < 0 {
			continue
		}
		for vi := 0; vi < variants; vi++ {
			key := uint64(k)*8 + uint64(vi)
			// Variants are staggered by up to +/-1.2 s around the front so
			// a single crown contributes a natural handful of petals or
			// leaves instead of one lone sprite.
			delay := (fallingHashUnit(src.seed, key, 0x29) - 0.5) * 2.4
			birth := offset + float32(k)*period + delay
			if birth < 0 || birth > b.elapsed {
				continue
			}
			age := b.elapsed - birth
			if age < 0 || age > 6.5 {
				continue
			}
			envBirth := environment.WindEnvelopeAt(b.wind, birth, src.x, src.z)
			h := fallingRand{seed: src.seed, key: key}
			life := 3.2 + 2.4*h.unit(0x53)
			if src.kind == fallingKindsLeaf {
				life = 3.5 + 2.5*h.unit(0x53)
			}
			if age >= life {
				continue
			}
			if cand, ok := b.candidate(src, key, age, envBirth, life, h); ok {
				dst = append(dst, cand)
			}
		}
	}
	return dst
}

// candidate builds the spawn point, trajectory, landing/occupancy clip and
// screen-budget checks for one petal or leaf. It returns false when the
// particle is not visible in this frame.
func (b *fallingBuild) candidate(src *fallingSource, key uint64, age, envBirth, life float32, h fallingRand) (fallingCandidate, bool) {
	// Spawn on the measured outer crown shell of this tree's actual broadleaf
	// variant (top height + outer foliage radius, scaled with the instance).
	// Most petals/leaves start on the downwind side so the gust carries them
	// off the branch tips; the rest spread around the whole crown. Real scene
	// depth is kept, so at any instant some are naturally hidden behind foliage.
	theta := b.windTheta + (float64(h.unit(0x61))-0.5)*2*math.Pi
	if h.unit(0x65) < 0.64 {
		theta = b.windTheta + (float64(h.unit(0x67))-0.5)*2.0
	}
	radius := src.crownRadius * (0.72 + 0.36*h.unit(0x69))
	sx := src.x + float32(math.Cos(theta))*radius
	sz := src.z + float32(math.Sin(theta))*radius
	sy := src.y + src.crownTop*(0.50+0.46*h.unit(0x6d))
	// Horizontal displacement is 1..4 m at normal wind and shrinks to a small
	// swirl in calm; petals are a little lighter/slower than leaves.
	driftBase := float32(0.95) + 1.65*h.unit(0x71)
	if src.kind == fallingKindsLeaf {
		driftBase = 1.35 + 2.55*h.unit(0x71)
	}
	drift := driftBase * (0.22 + 0.78*envBirth)
	swirlAmp := (0.10 + 0.24*h.unit(0x79)) * (0.35 + 0.65*envBirth)
	if src.kind == fallingKindsLeaf {
		swirlAmp = (0.14 + 0.34*h.unit(0x79)) * (0.35 + 0.65*envBirth)
	}
	spinFreq := float32(0.8) + 1.4*h.unit(0x83)
	spinPhase := float32(math.Pi*2) * h.unit(0x89)
	if src.kind == fallingKindsLeaf {
		spinFreq = 1.2 + 2.0*h.unit(0x83)
	}
	horizontal := func(s float32) (float32, float32) {
		ang := spinPhase + spinFreq*(s*life)
		sw := swirlAmp * float32(math.Sin(float64(ang)))
		return sx + b.dirX*drift*s + b.perpX*sw, sz + b.dirZ*drift*s + b.perpZ*sw
	}
	// Sample landing and mid-path occupancy. The final height is the max of
	// ground and water at the endpoint; a structure cell ends the path early
	// (fade in air), so the leaf never crosses a wall.
	endY, endFrac := fallingClipPath(b.c, horizontal, sy)
	// A particle that only appears partway through its fade-in or is already
	// beyond its shortened path is skipped.
	nowFrac := age / life
	if nowFrac >= endFrac {
		return fallingCandidate{}, false
	}
	px, pz := horizontal(nowFrac)
	ease := nowFrac / endFrac
	py := sy + (endY-sy)*float32(math.Pow(float64(ease), 1.32))
	fadeIn := smoothstepF32(0, 0.22, age)
	endTime := endFrac * life
	remain := endTime - age
	fadeWin := float32(0.62)
	if endTime*0.62 < fadeWin {
		fadeWin = endTime * 0.62
	}
	if fadeWin < 0.12 {
		fadeWin = 0.12
	}
	fadeOut := smoothstepF32(0, fadeWin, remain)
	dist := float32(math.Sqrt(float64((px-b.camX)*(px-b.camX) + (py-b.camY)*(py-b.camY) + (pz-b.camZ)*(pz-b.camZ))))
	farFade := 1 - smoothstepF32(b.fadeStart, b.fadeEnd, dist)
	alpha := fadeIn * fadeOut * farFade
	if alpha <= 0.012 {
		return fallingCandidate{}, false
	}
	// Keep the hard budget for particles actually inside the frame;
	// off-screen candidates must not steal instances from visible ones.
	sp, _, inView := b.cam.WorldToScreen(math3d.Vec3{X: px, Y: py, Z: pz}, b.viewW, b.viewH)
	if !inView || sp.X < b.marginX || sp.X > b.viewW-b.marginX ||
		sp.Y < b.marginY || sp.Y > b.viewH-b.marginY {
		return fallingCandidate{}, false
	}
	baseAlpha := float32(0.82) + 0.12*h.unit(0x9b)
	alpha *= baseAlpha
	if alpha <= 0.012 {
		return fallingCandidate{}, false
	}
	size := float32(0.12) + 0.06*h.unit(0xa1)
	if src.kind == fallingKindsLeaf {
		size = 0.19 + 0.10*h.unit(0xa1)
	}
	rot := float32(math.Pi*2)*h.unit(0xa7) + (0.8+0.8*h.unit(0xad))*age
	tumbleRate := 1.1 + 0.7*h.unit(0xb3)
	if src.kind == fallingKindsLeaf {
		tumbleRate = 2.3 + 2.2*h.unit(0xb3)
	}
	tumble := float32(math.Cos(float64(float32(math.Pi*2)*h.unit(0xb9) + tumbleRate*age)))
	if b.lowSpec {
		// Low quality drops far sources and leaf tumble detail first.
		tumble = 1
	}
	col := mesh.SRGBLinear(src.tint)
	r, g, bl := col.X, col.Y, col.Z
	if src.kind == fallingKindsPetal {
		// Pale petals keep the blossom family but read a little brighter than
		// the canopy mass.
		r = r*0.82 + 0.18
		g = g*0.82 + 0.16
		bl = bl*0.82 + 0.14
	} else {
		jitter := 0.86 + 0.26*h.unit(0xc1)
		r, g, bl = r*jitter, g*jitter, bl*jitter
	}
	return fallingCandidate{
		src:      src,
		cycle:    int64(key),
		priority: fallingHash(src.seed, key, 0xd1),
		x:        px,
		y:        py,
		z:        pz,
		size:     size,
		rot:      rot,
		tumble:   tumble,
		alpha:    alpha,
		seed:     h.unit(0xd7),
		kind:     src.kind,
		r:        r,
		g:        g,
		b:        bl,
	}, true
}

func buildFallingInstances(dst []byte, candBuf []fallingCandidate, cam *scene3d.Camera, elapsed float32, wind environment.Wind, precip [4]float32, lowSpec bool, c *fallingCache, visibleChunks []bool, viewW, viewH int) ([]byte, []fallingCandidate, int) {
	dst = dst[:0]
	candBuf = candBuf[:0]
	if cam == nil || c == nil || !c.ready || c.terrain == nil || len(c.sources) == 0 {
		return dst, candBuf, 0
	}
	if c.season != mapgen.SeasonSpring && c.season != mapgen.SeasonEarly && c.season != mapgen.SeasonLate {
		return dst, candBuf, 0
	}
	if viewW <= 0 || viewH <= 0 {
		viewW, viewH = 1440, 900
	}
	viewMarginX := float32(viewW) * 0.015
	viewMarginY := float32(viewH) * 0.015
	maxCount := fallingMaxInstances
	focusRadius := fallingFocusRadius(c.season, false)
	fadeStart, fadeEnd := fallingFadeStart, fallingFadeEnd
	if lowSpec {
		maxCount = fallingLowInstances
		focusRadius = fallingFocusRadius(c.season, true)
		fadeStart, fadeEnd = fallingLowFadeStart, fallingLowFadeEnd
	}
	// Heavy rain/snow thins the leaf/petal drift so it never competes with the
	// precipitation layer. A single leaf still survives a downpour.
	rain := clamp01F32(precip[0])
	snow := clamp01F32(precip[1])
	density := 1.0 - 0.85*rain - 0.65*snow
	if density < 0.12 {
		density = 0.12
	}
	budget := int(float32(maxCount)*density + 0.5)
	if budget > maxCount {
		budget = maxCount
	}
	if budget < 1 && (rain > 0.02 || snow > 0.02) {
		budget = 1
	}
	if budget <= 0 {
		return dst, candBuf, 0
	}

	focusX, focusZ, _ := precipViewFocus(cam)
	dirX, dirZ := wind.LocalDir()
	b := fallingBuild{
		c: c, cam: cam, elapsed: elapsed, wind: wind, lowSpec: lowSpec,
		dirX: dirX, dirZ: dirZ, perpX: -dirZ, perpZ: dirX,
		windTheta: float64(math.Atan2(float64(dirZ), float64(dirX))),
		focusX:    focusX, focusZ: focusZ, focusR2: focusRadius * focusRadius,
		camX: cam.Pos.X, camY: cam.Pos.Y, camZ: cam.Pos.Z,
		fadeStart: fadeStart, fadeEnd: fadeEnd,
		viewW: float32(viewW), viewH: float32(viewH),
		marginX: viewMarginX, marginY: viewMarginY,
		budget: budget,
	}
	for i := range c.sources {
		src := &c.sources[i]
		if !b.sourceVisible(src, visibleChunks) {
			continue
		}
		candBuf = b.appendSource(candBuf, src)
	}
	if len(candBuf) == 0 {
		return dst, candBuf, 0
	}
	sort.Slice(candBuf, func(i, j int) bool {
		if candBuf[i].priority != candBuf[j].priority {
			return candBuf[i].priority < candBuf[j].priority
		}
		if candBuf[i].src.key != candBuf[j].src.key {
			return candBuf[i].src.key < candBuf[j].src.key
		}
		return candBuf[i].cycle < candBuf[j].cycle
	})
	if len(candBuf) > budget {
		candBuf = candBuf[:budget]
	}
	n := len(candBuf)
	if cap(dst) < n*fallingInstanceStride {
		dst = make([]byte, n*fallingInstanceStride)
	} else {
		dst = dst[:n*fallingInstanceStride]
	}
	put4 := func(off int, a, b, c, d float32) {
		binary.LittleEndian.PutUint32(dst[off+0:], math.Float32bits(a))
		binary.LittleEndian.PutUint32(dst[off+4:], math.Float32bits(b))
		binary.LittleEndian.PutUint32(dst[off+8:], math.Float32bits(c))
		binary.LittleEndian.PutUint32(dst[off+12:], math.Float32bits(d))
	}
	for i := range candBuf {
		c := &candBuf[i]
		off := i * fallingInstanceStride
		put4(off, c.x, c.y, c.z, float32(c.kind))
		put4(off+16, c.size, c.rot, c.alpha, c.seed)
		put4(off+32, c.r, c.g, c.b, c.tumble)
	}
	return dst, candBuf, n
}

func fallingInstanceLayout() gpu.VertexBufferLayout {
	return gpu.VertexBufferLayout{
		Stride:   fallingInstanceStride,
		StepMode: gpu.StepInstance,
		Attributes: []gpu.VertexAttribute{
			{Format: gpu.VertexFloat32x4, Offset: 0, Location: 0},
			{Format: gpu.VertexFloat32x4, Offset: 16, Location: 1},
			{Format: gpu.VertexFloat32x4, Offset: 32, Location: 2},
		},
	}
}

// drawFalling submits the single falling batch after opaque vegetation and
// before precipitation. Loading/title/preview and VALLEYHAVEN_FALLING=off
// never reach this path because the per-pass falling flag is false there.
func (r *Renderer) drawFalling(pass *gpu.RenderPass, sceneGroup *gpu.BindGroup, res *mapResources, p precipDraw) {
	if r == nil {
		return
	}
	r.fallingLastCount = 0
	if pass == nil || res == nil || !p.falling || p.hide || r.fallingPipe == nil || !r.fallingPipe.Valid() {
		return
	}
	if p.cam == nil || p.slot < 0 || p.slot >= len(r.fallingBufs) {
		return
	}
	buf := r.fallingBufs[p.slot]
	if buf == nil || !buf.Valid() || !res.falling.ready {
		return
	}
	var count int
	r.fallingScratch, r.fallingCandidates, count = buildFallingInstances(
		r.fallingScratch, r.fallingCandidates, p.cam, p.elapsed, p.wind, p.surface,
		p.lowSpec, &res.falling, res.natural.chunkVisible, r.width, r.height)
	if count == 0 {
		return
	}
	r.fallingLastCount = count
	r.recordFalling(count)
	r.dev.WriteBuffer(buf, 0, r.fallingScratch[:count*fallingInstanceStride])
	pass.SetPipeline(r.fallingPipe)
	pass.SetBindGroup(0, r.camBuf.BindGroup())
	if sceneGroup != nil {
		pass.SetBindGroup(1, sceneGroup)
	}
	pass.SetVertexBuffer(0, buf, 0)
	pass.DrawInstanced(6, uint32(count), 0, 0)
	r.countDraw(count*2, count)
}

// LastFallingCount reports the number of petals/leaves submitted by the most
// recent falling draw (0 when skipped). It is a read-only evidence helper for
// art-review fixtures; production logic does not depend on it.
func (r *Renderer) LastFallingCount() int {
	if r == nil {
		return 0
	}
	return r.fallingLastCount
}

// fallingWGSL expands one instanced petal/leaf into a camera-facing soft quad.
// Leaves fold sharply as they tumble; petals stay mostly open and small.
const fallingWGSL = `
struct FallingIn {
	@location(0) pos: vec4<f32>,   // xyz, kind (0 petal, 1 leaf)
	@location(1) misc: vec4<f32>,  // half-size, rotation, alpha, seed
	@location(2) color: vec4<f32>, // linear rgb, tumble (-1..1)
}

struct FallingOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) uv: vec2<f32>,
	@location(1) color: vec4<f32>,
	@location(2) kind: f32,
	@location(3) world_pos: vec3<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32, in: FallingIn) -> FallingOut {
	var corners = array<vec2<f32>, 6>(
		vec2<f32>(-1.0, -1.0), vec2<f32>(1.0, -1.0), vec2<f32>(-1.0, 1.0),
		vec2<f32>(-1.0, 1.0), vec2<f32>(1.0, -1.0), vec2<f32>(1.0, 1.0)
	);
	let corner = corners[vid];
	let kind = in.pos.w;
	let size = in.misc.x;
	let rot = in.misc.y;
	let alpha = in.misc.z;
	let tumble = in.color.w;
	// Edge-on leaves become a thin sliver; petals only narrow a little.
	let fold = select(0.74 + 0.26*abs(tumble), 0.30 + 0.70*abs(tumble), kind > 0.5);
	let aspect = select(0.74, 0.52, kind > 0.5);
	let c = cos(rot);
	let s = sin(rot);
	let local = vec2<f32>(corner.x * aspect * fold, corner.y);
	let rotated = vec2<f32>(local.x*c - local.y*s, local.x*s + local.y*c);
	// True scene depth: the card is tested against foliage, roofs and terrain
	// exactly like opaque geometry. Spawn placement at the real crown shell is
	// what makes leaves readable; no view-space depth offset is applied.
	var view_pos = camera.view * vec4<f32>(in.pos.xyz, 1.0);
	let billboard = rotated * size;
	view_pos.x += billboard.x;
	view_pos.y += billboard.y;
	var out: FallingOut;
	out.clip = camera.proj * view_pos;
	out.uv = corner;
	out.kind = kind;
	out.world_pos = in.pos.xyz;
	// Soft, slightly sky-lifted light so a pale petal reads against dark
	// foliage and an autumn leaf remains in the mother tree's colour family.
	let light = clamp(scene.ambient.rgb * 1.06 + scene.sun_color.rgb * 0.50, vec3<f32>(0.32), vec3<f32>(1.42));
	out.color = vec4<f32>(in.color.rgb * light, alpha);
	return out;
}

@fragment
fn fs_main(in: FallingOut) -> @location(0) vec4<f32> {
	let uv = in.uv;
	var a = in.color.a;
	var rgb = in.color.rgb;
	if (in.kind > 0.5) {
		// Pointed leaf: a tapered ellipse with a subtle central vein.
		let ay = abs(uv.y);
		let taper = max(1.0 - ay*ay, 0.0);
		let halfw = 0.58 * pow(taper, 0.70);
		let w = max(halfw, 0.001);
		let edge = 1.0 - smoothstep(0.62, 1.0, abs(uv.x)/w);
		let ends = 1.0 - smoothstep(0.86, 1.0, ay);
		a *= edge * ends;
		let vein = 1.0 - smoothstep(0.04, 0.24, abs(uv.x)/w);
		rgb *= 1.0 + 0.16*vein - 0.10*smoothstep(0.30, 0.90, abs(uv.x)/w);
	} else {
		// Soft petal with a slight pointed tip and no hard border.
		let py = uv.y * 0.86;
		let tip = smoothstep(0.62, 1.0, abs(uv.y));
		let r = length(vec2<f32>(uv.x/(0.80 - 0.16*tip), py));
		a *= 1.0 - smoothstep(0.56, 1.0, r);
		rgb *= 0.94 + 0.12*(1.0 - smoothstep(0.0, 0.8, r));
	}
	if (a <= 0.012) {
		discard;
	}
	rgb = sky_distance_fog(rgb, in.world_pos);
	return vec4<f32>(linear_to_srgb(rgb), clamp(a, 0.0, 1.0));
}
`
