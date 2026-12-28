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
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/theme/kit"
)

// 0.2.5 ambient life: fireflies, butterflies and a single loose bird flock,
// all submitted through one transparent instanced batch between opaque
// vegetation and precipitation. All three are atmosphere only: no hitbox, no
// population state, no save data and no interaction.
const (
	lifeKindFirefly uint8 = iota
	lifeKindButterfly
	lifeKindBird

	lifeInstanceStride = 48 // pos vec4 + misc vec4 + tint vec4

	// Per-scene hard caps (normal / low quality). Typical visible counts are
	// lower: 2..5 fireflies, 1..2 butterflies per flower cluster, one flock of
	// 3..5 birds.
	lifeFireflyMax   = 12
	lifeFireflyLow   = 5
	lifeButterflyMax = 5
	lifeButterflyLow = 2
	lifeBirdMax      = 6
	lifeBirdLow      = 3

	// Camera distance windows. Low quality shortens the visible range first,
	// matching the plan's degradation order (fewer and nearer before omitting
	// optional effects).
	lifeFireflyFocus        = float32(60)
	lifeFireflyLowFocus     = float32(36)
	lifeFireflyFadeStart    = float32(72)
	lifeFireflyFadeEnd      = float32(104)
	lifeFireflyLowFadeStart = float32(40)
	lifeFireflyLowFadeEnd   = float32(66)

	lifeButterflyFocus        = float32(30)
	lifeButterflyLowFocus     = float32(18)
	lifeButterflyFadeStart    = float32(24)
	lifeButterflyFadeEnd      = float32(40)
	lifeButterflyLowFadeStart = float32(15)
	lifeButterflyLowFadeEnd   = float32(28)

	lifeBirdFadeStart    = float32(200)
	lifeBirdFadeEnd      = float32(290)
	lifeBirdLowFadeStart = float32(125)
	lifeBirdLowFadeEnd   = float32(190)

	// Bird routes. A route runs through a fixed world corridor (main lake,
	// forest or meadow) and is independent of the camera. Speed is calibrated
	// from the sampled route length so a normal crossing stays visible for
	// about 4.5..8.5 real seconds at 1x.
	lifeBirdSpeed         = float32(16) // real metres per second at 1x
	lifeBirdMinSeconds    = float32(4.5)
	lifeBirdMaxSeconds    = float32(8.5)
	lifeBirdNominalDurMin = float32(34)
	lifeRouteSamples      = 32
	lifeRouteCount        = 4

	// Merge grid for near-ground life sources: ordinary grass and flower tufts
	// are grouped into ~5 m cells and one representative (highest stable hash)
	// per cell becomes the agent's home point.
	lifeMergeSize       = float32(5.0)
	lifeGroupCandidates = 4
	// Near-ground life avoids tree-trunk bases: a representative directly
	// under a canopy is hidden from the operating camera anyway, so open
	// flowers/grass win the cell's representative slot.
	lifeTreeClearance = float32(2.6)
	lifeTreeGridSize  = float32(4.0)
)

// lifeGameMinutesPerSecond converts real seconds at the 1x clock into game
// minutes (1 real second = 4 game minutes at the 360 s day).
const lifeGameMinutesPerSecond = float32(environment.MinutesPerDay) / float32(environment.DayLengthSeconds)

// lifeHash is the stable 0.2.5 hash used for source priority, phases and the
// day/slot bird schedule. It never consumes the map or weather RNG.
func lifeHash(seed, a, salt uint64) uint64 {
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

func lifeUnit(h uint64) float32 {
	return float32(h>>40) / float32(uint64(1)<<24)
}

func lifeHashUnit(seed, a, salt uint64) float32 {
	return lifeUnit(lifeHash(seed, a, salt))
}

func lifeCellKey(x, z, size float32) int64 {
	cx := int64(math.Floor(float64(x / size)))
	cz := int64(math.Floor(float64(z / size)))
	return int64(int32(cx))<<32 | int64(uint32(cz))
}

func lifeMergeKey(x, z float32) int64 { return lifeCellKey(x, z, lifeMergeSize) }

// lifeTreeGrid indexes trunk positions in 4 m cells so the source builder can
// reject tufts hidden directly under a canopy without scanning every tree.
func lifeTreeGrid(trees []mapgen.Tree) map[int64][]float32 {
	g := make(map[int64][]float32, len(trees))
	for i := range trees {
		t := &trees[i]
		k := lifeCellKey(t.Pos.X, t.Pos.Z, lifeTreeGridSize)
		g[k] = append(g[k], t.Pos.X, t.Pos.Z)
	}
	return g
}

func lifeNearTree(grid map[int64][]float32, x, z float32) bool {
	if len(grid) == 0 {
		return false
	}
	cx := int64(math.Floor(float64(x / lifeTreeGridSize)))
	cz := int64(math.Floor(float64(z / lifeTreeGridSize)))
	r2 := lifeTreeClearance * lifeTreeClearance
	for dz := int64(-1); dz <= 1; dz++ {
		for dx := int64(-1); dx <= 1; dx++ {
			k := int64(int32(cx+dx))<<32 | int64(uint32(int32(cz+dz)))
			pts := grid[k]
			for i := 0; i+1 < len(pts); i += 2 {
				ddx, ddz := pts[i]-x, pts[i+1]-z
				if ddx*ddx+ddz*ddz < r2 {
					return true
				}
			}
		}
	}
	return false
}

// lifeMember is one candidate tuft inside a merge cell. Keeping the top few
// candidates lets a placement that clears the current representative promote
// a surviving neighbour without rescanning the whole map or losing the cell.
type lifeMember struct {
	key      uint64
	x, y, z  float32
	priority uint64
	chunk    int
}

// lifeSource is one merged near-ground home point (grass for fireflies,
// flowers for butterflies), indexed by the existing natural chunk grid.
type lifeSource struct {
	key      uint64
	merge    int64
	x, y, z  float32
	seed     uint64
	priority uint64
	chunk    int
}

type lifeGroup struct {
	members []lifeMember // sorted by priority descending, at most lifeGroupCandidates
}

// lifeKindCache holds one species' merged home points. groups is keyed by the
// 5 m merge cell; sources/byChunk are rebuilt deterministically (merge-key
// order) after any change so surviving ids and chunk membership stay stable.
type lifeKindCache struct {
	groups  map[int64]*lifeGroup
	sources []lifeSource
	byChunk [naturalChunkGrid * naturalChunkGrid][]int32
}

func (kc *lifeKindCache) addMember(mkey int64, m lifeMember) {
	if kc.groups == nil {
		kc.groups = make(map[int64]*lifeGroup)
	}
	g := kc.groups[mkey]
	if g == nil {
		g = &lifeGroup{}
		kc.groups[mkey] = g
	}
	if len(g.members) == lifeGroupCandidates && m.priority <= g.members[len(g.members)-1].priority {
		return
	}
	pos := len(g.members)
	for pos > 0 && g.members[pos-1].priority < m.priority {
		pos--
	}
	if pos >= lifeGroupCandidates {
		return
	}
	g.members = append(g.members, lifeMember{})
	copy(g.members[pos+1:], g.members[pos:])
	g.members[pos] = m
	if len(g.members) > lifeGroupCandidates {
		g.members = g.members[:lifeGroupCandidates]
	}
}

func (kc *lifeKindCache) build(tufts []mapgen.Tuft, kind uint8, seed uint64, half float32, treeGrid map[int64][]float32) {
	kc.groups = make(map[int64]*lifeGroup, len(tufts)/16+1)
	salt := uint64(0x91)
	if kind == 1 {
		salt = 0xb3
	}
	for i := range tufts {
		t := &tufts[i]
		if t.Kind != kind {
			continue
		}
		if lifeNearTree(treeGrid, t.Pos.X, t.Pos.Z) {
			continue
		}
		key := tuftSourceKey(t)
		kc.addMember(lifeMergeKey(t.Pos.X, t.Pos.Z), lifeMember{
			key:      key,
			x:        t.Pos.X,
			y:        t.Pos.Y,
			z:        t.Pos.Z,
			priority: lifeHash(seed, key, salt),
			chunk:    chunkIndexForHalf(t.Pos.X, t.Pos.Z, half),
		})
	}
	kc.reindex(seed)
}

func (kc *lifeKindCache) reindex(seed uint64) {
	keys := make([]int64, 0, len(kc.groups))
	for k, g := range kc.groups {
		if len(g.members) > 0 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	kc.sources = kc.sources[:0]
	for _, k := range keys {
		best := kc.groups[k].members[0]
		kc.sources = append(kc.sources, lifeSource{
			key:      best.key,
			merge:    k,
			x:        best.x,
			y:        best.y,
			z:        best.z,
			priority: best.priority,
			seed:     lifeHash(seed, best.key, 0x57),
			chunk:    best.chunk,
		})
	}
	for i := range kc.byChunk {
		kc.byChunk[i] = kc.byChunk[i][:0]
	}
	for i := range kc.sources {
		src := &kc.sources[i]
		if src.chunk < 0 || src.chunk >= len(kc.byChunk) {
			src.chunk = 0
		}
		kc.byChunk[src.chunk] = append(kc.byChunk[src.chunk], int32(i))
	}
}

// removeMembers drops cleared tuft keys from the affected merge cells. When a
// current representative is cleared the next surviving candidate is promoted
// on reindex; a cell with no survivors disappears. It reports whether anything
// changed so the caller can rebuild the chunk index.
func (kc *lifeKindCache) removeMembers(removed map[uint64]struct{}) bool {
	if len(removed) == 0 || len(kc.groups) == 0 {
		return false
	}
	changed := false
	for mk, g := range kc.groups {
		keep := g.members[:0]
		for _, m := range g.members {
			if _, gone := removed[m.key]; gone {
				changed = true
				continue
			}
			keep = append(keep, m)
		}
		g.members = keep
		if len(g.members) == 0 {
			delete(kc.groups, mk)
		}
	}
	return changed
}

// lifeRemovedTuft records one cleared tuft's identity and old position so the
// life caches can retire it without a full map scan.
type lifeRemovedTuft struct {
	key uint64
	x   float32
	z   float32
}

// lifeCache lives with mapResources next to fallingCache. previous/current
// maps keep independent caches across a season crossfade, so a summer firefly
// never leaks into a winter side.
type lifeCache struct {
	ready       bool
	seed        uint64
	season      int
	terrain     fallingTerrain
	fireflies   lifeKindCache
	butterflies lifeKindCache
	occupied    map[build.GridCell]struct{}
	routes      []birdRoute
}

func buildLifeCache(m *mapgen.Map) lifeCache {
	return buildLifeCacheWithCrowns(m, valleyCrowns())
}

func buildLifeCacheWithCrowns(m *mapgen.Map, crowns []kit.CrownExtent) lifeCache {
	if m == nil {
		return lifeCache{}
	}
	half := m.Params.Layout().Half
	c := lifeCache{
		ready:   true,
		seed:    m.Params.Seed,
		season:  m.Params.Season,
		terrain: m,
	}
	treeGrid := lifeTreeGrid(m.Trees)
	c.fireflies.build(m.Tufts, 0, c.seed, half, treeGrid)
	c.butterflies.build(m.Tufts, 1, c.seed, half, treeGrid)
	c.refreshOccupancy(m)
	c.routes = buildBirdRoutesWithCrowns(m, crowns)
	return c
}

func (c *lifeCache) refreshOccupancy(m *mapgen.Map) {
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

func (c *lifeCache) blockedAt(x, z float32) bool {
	if c == nil || len(c.occupied) == 0 {
		return false
	}
	_, ok := c.occupied[build.BuildingCellAt(x, z)]
	return ok
}

// removeTufts retires cleared sources after an incremental placement and
// promotes a surviving candidate in the same merge cell where possible.
func (c *lifeCache) removeTufts(removed []lifeRemovedTuft) {
	if c == nil || !c.ready || len(removed) == 0 {
		return
	}
	ids := make(map[uint64]struct{}, len(removed))
	for _, r := range removed {
		ids[r.key] = struct{}{}
	}
	fireChanged := c.fireflies.removeMembers(ids)
	butterChanged := c.butterflies.removeMembers(ids)
	if fireChanged {
		c.fireflies.reindex(c.seed)
	}
	if butterChanged {
		c.butterflies.reindex(c.seed)
	}
}

// ---------------------------------------------------------------------------
// Bird routes and the day/slot schedule
// ---------------------------------------------------------------------------

// birdRoute is one fixed world corridor, sampled at 32 points with a smoothed
// altitude that clears terrain, water and nearby tree crowns.
type birdRoute struct {
	xs, ys, zs  [lifeRouteSamples]float32
	length      float32
	durationMin float32
}

func (r *birdRoute) sample(u float32) (x, y, z, tx, tz float32) {
	if u < 0 {
		u = 0
	} else if u > 1 {
		u = 1
	}
	f := u * float32(lifeRouteSamples-1)
	i := int(f)
	if i >= lifeRouteSamples-1 {
		i = lifeRouteSamples - 2
	}
	t := f - float32(i)
	x = r.xs[i] + (r.xs[i+1]-r.xs[i])*t
	y = r.ys[i] + (r.ys[i+1]-r.ys[i])*t
	z = r.zs[i] + (r.zs[i+1]-r.zs[i])*t
	a, b := i-1, i+2
	if a < 0 {
		a = 0
	}
	if b > lifeRouteSamples-1 {
		b = lifeRouteSamples - 1
	}
	tx = r.xs[b] - r.xs[a]
	tz = r.zs[b] - r.zs[a]
	l := float32(math.Sqrt(float64(tx*tx + tz*tz)))
	if l > 1e-4 {
		tx, tz = tx/l, tz/l
	} else {
		tx, tz = 1, 0
	}
	return
}

// birdTreeTop estimates a tree's absolute crown top so a route never flies
// through a canopy. It uses the same measured broadleaf extents as falling
// leaves and the tallest conifer spec for conifers.
func birdTreeTop(t *mapgen.Tree) float32 {
	return birdTreeTopWith(t, valleyCrowns())
}

func birdTreeTopWith(t *mapgen.Tree, crowns []kit.CrownExtent) float32 {
	ts := treeInstanceScale(t)
	if t.Kind == mapgen.TreeConifer {
		return t.Pos.Y + 14.6*ts.Y
	}
	crown := fallingBroadleafCrownWith(t, crowns)
	return t.Pos.Y + crown.Top*ts.Y
}

// birdRayBoundary returns how far a ray from (x,z) along (dx,dz) can travel
// before leaving the safe square [-limit, limit].
func birdRayBoundary(x, z, dx, dz, limit float32) float32 {
	t := float32(1e9)
	if dx > 1e-4 {
		t = min(t, (limit-x)/dx)
	} else if dx < -1e-4 {
		t = min(t, (-limit-x)/dx)
	}
	if dz > 1e-4 {
		t = min(t, (limit-z)/dz)
	} else if dz < -1e-4 {
		t = min(t, (-limit-z)/dz)
	}
	if t < 0 {
		t = 0
	}
	return t
}

// birdRouteAnchors picks three fixed world anchors from the map masks: the
// main lake centroid, the forest centroid and the low open valley/meadow
// centroid. Missing masks fall back to the map centre.
func birdRouteAnchors(m *mapgen.Map) [3][2]float32 {
	var out [3][2]float32
	layout := m.Params.Layout()
	half, cells := layout.Half, layout.Cells
	stride := cells + 1
	step := 2 * half / float32(cells)
	var lakeX, lakeZ, lakeN float32
	var forestX, forestZ, forestN float32
	var meadowX, meadowZ, meadowN float32
	if len(m.Lake) == stride*stride {
		for iz := 0; iz <= cells; iz += 2 {
			for ix := 0; ix <= cells; ix += 2 {
				i := iz*stride + ix
				x := -half + float32(ix)*step
				z := -half + float32(iz)*step
				if m.Lake[i] > 0.5 {
					lakeX += x
					lakeZ += z
					lakeN++
				}
			}
		}
	}
	if len(m.Forest) == stride*stride {
		for iz := 0; iz <= cells; iz += 2 {
			for ix := 0; ix <= cells; ix += 2 {
				i := iz*stride + ix
				x := -half + float32(ix)*step
				z := -half + float32(iz)*step
				if m.Forest[i] > 0.55 {
					forestX += x
					forestZ += z
					forestN++
				}
				if m.Forest[i] < 0.25 && len(m.Heights) == stride*stride &&
					m.Heights[i] > m.WaterY+0.4 && m.Heights[i] < m.WaterY+11 {
					meadowX += x
					meadowZ += z
					meadowN++
				}
			}
		}
	}
	center := [2]float32{0, 0}
	// The lake route is calibrated for the review seed's main lake; if a map
	// has no lake mask, use a point slightly off centre so corridors still
	// cross the valley rather than sitting on one spot.
	if lakeN > 0 {
		out[0] = [2]float32{lakeX / lakeN, lakeZ / lakeN}
	} else {
		out[0] = center
	}
	if forestN > 0 {
		out[1] = [2]float32{forestX / forestN, forestZ / forestN}
	} else {
		out[1] = center
	}
	if meadowN > 0 {
		out[2] = [2]float32{meadowX / meadowN, meadowZ / meadowN}
	} else {
		out[2] = center
	}
	return out
}

// buildBirdRoutes builds the fixed 4-corridor catalog. Route 0 always crosses
// the main lake; 1 crosses the forest; 2 crosses the open valley; 3 is a
// second lake crossing from another seed-derived direction.
func buildBirdRoutes(m *mapgen.Map) []birdRoute {
	return buildBirdRoutesWithCrowns(m, valleyCrowns())
}

func buildBirdRoutesWithCrowns(m *mapgen.Map, crowns []kit.CrownExtent) []birdRoute {
	if m == nil {
		return nil
	}
	anchors := birdRouteAnchors(m)
	half := m.Params.Layout().Half
	limit := half * 0.90
	seed := m.Params.Seed
	routes := make([]birdRoute, lifeRouteCount)
	for ri := range routes {
		anchor := anchors[ri%3]
		ang := 2 * math.Pi * float64(lifeHashUnit(seed, uint64(ri+1), 0x2d))
		dirX, dirZ := float32(math.Cos(ang)), float32(math.Sin(ang))
		perpX, perpZ := -dirZ, dirX
		tPlus := birdRayBoundary(anchor[0], anchor[1], dirX, dirZ, limit)
		tMinus := birdRayBoundary(anchor[0], anchor[1], -dirX, -dirZ, limit)
		// Corridors are ~110 m long: long enough to cross the lake/forest/valley
		// anchor and its near shore, short enough that at 16 m/s a full crossing
		// lasts 6-8 real seconds (within the plan's 4..8 s visible window).
		l := min(tPlus, tMinus, float32(56))
		if l < 40 {
			l = 40
		}
		bend := float32(0)
		if ri != 0 {
			bend = (lifeHashUnit(seed, uint64(ri+1), 0x43) - 0.5) * 0.55 * l
		}
		var raw [lifeRouteSamples]float32
		for i := 0; i < lifeRouteSamples; i++ {
			u := float32(i) / float32(lifeRouteSamples-1)
			off := float32(math.Sin(math.Pi*float64(u))) * bend
			x := anchor[0] + dirX*(u-0.5)*2*l + perpX*off
			z := anchor[1] + dirZ*(u-0.5)*2*l + perpZ*off
			if x < -limit {
				x = -limit
			} else if x > limit {
				x = limit
			}
			if z < -limit {
				z = -limit
			} else if z > limit {
				z = limit
			}
			routes[ri].xs[i], routes[ri].zs[i] = x, z
			alt := fallingSurfaceY(m, x, z) + 9
			if alt < m.WaterY+9 {
				alt = m.WaterY + 9
			}
			for ti := range m.Trees {
				t := &m.Trees[ti]
				dx, dz := t.Pos.X-x, t.Pos.Z-z
				if dx*dx+dz*dz > 20.25 { // 4.5 m safety radius around each sample
					continue
				}
				if top := birdTreeTopWith(t, crowns) + 5; top > alt {
					alt = top
				}
			}
			raw[i] = alt
		}
		// Smooth the terrain/tree clearance profile while never dropping below
		// the raw required altitude, so the trajectory stays fluid and safe.
		for i := 0; i < lifeRouteSamples; i++ {
			a, b := i-1, i+1
			if a < 0 {
				a = 0
			}
			if b >= lifeRouteSamples {
				b = lifeRouteSamples - 1
			}
			avg := (raw[a] + 2*raw[i] + raw[b]) / 4
			if avg < raw[i] {
				avg = raw[i]
			}
			routes[ri].ys[i] = avg
		}
		length := float32(0)
		for i := 1; i < lifeRouteSamples; i++ {
			dx := routes[ri].xs[i] - routes[ri].xs[i-1]
			dy := routes[ri].ys[i] - routes[ri].ys[i-1]
			dz := routes[ri].zs[i] - routes[ri].zs[i-1]
			length += float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
		}
		routes[ri].length = length
		secs := length / lifeBirdSpeed
		if secs < lifeBirdMinSeconds {
			secs = lifeBirdMinSeconds
		}
		if secs > lifeBirdMaxSeconds {
			secs = lifeBirdMaxSeconds
		}
		routes[ri].durationMin = secs * lifeGameMinutesPerSecond
	}
	return routes
}

// birdEventChance is the per-3-hour-slot chance of a flock crossing. Spring,
// summer and early autumn always get a chance (the player may still miss it);
// late autumn thins; winters are deliberately rare.
func birdEventChance(season int) float32 {
	switch season {
	case mapgen.SeasonLate:
		return 0.80
	case mapgen.SeasonEarlyWinter:
		return 0.35
	case mapgen.SeasonDeepWinter:
		return 0.22
	default:
		return 1.0
	}
}

// birdEventAt returns the day/slot event start (game minutes) and whether the
// slot actually schedules a crossing. Starts are staggered 30..60 minutes into
// each 3-hour (45 real-second at 1x) slot and must fit inside the bird
// activity window (sunrise+30 .. sunset-20).
func birdEventAt(seed uint64, day int64, slot, season int) (startMin float32, ok bool) {
	idx := uint64(day)*8 + uint64(slot)
	u := lifeHashUnit(seed, idx, 0x21)
	start := float32(slot*180) + 30 + 30*u
	sunrise, sunset := environment.DaylightWindow(season)
	if start < float32(sunrise+30) || start+lifeBirdNominalDurMin > float32(sunset-20) {
		return 0, false
	}
	if lifeHashUnit(seed, idx, 0x37) >= birdEventChance(season) {
		return 0, false
	}
	return start, true
}

// birdEvent is the single active flock crossing resolved for one frame.
type birdEvent struct {
	startMin float32
	durMin   float32
	route    int
	size     int
	slot     int
	day      int64
}

// activeBirdEvent finds the at-most-one flock crossing covering worldUS. The
// route of the first valid event of each day is route 0 (the main-lake
// corridor); later events cycle through the fixed corridor catalog. Nothing
// here reads the camera, so turning or pausing never re-rolls the schedule.
func activeBirdEvent(routes []birdRoute, seed uint64, worldUS int64, season int) (birdEvent, bool) {
	if len(routes) == 0 || worldUS < 0 {
		return birdEvent{}, false
	}
	day := worldUS / environment.MicrosecondsPerDay
	minute := float32(worldUS%environment.MicrosecondsPerDay) / float32(environment.MicrosecondsPerMinute)
	validBefore := 0
	for slot := 0; slot < 8; slot++ {
		start, ok := birdEventAt(seed, day, slot, season)
		if !ok {
			continue
		}
		if minute < start {
			break
		}
		route := validBefore % len(routes)
		validBefore++
		dur := routes[route].durationMin
		if minute < start+dur {
			size := 3 + int(lifeHashUnit(seed, uint64(day)*8+uint64(slot), 0x59)*3.0)
			if size > 5 {
				size = 5
			}
			return birdEvent{startMin: start, durMin: dur, route: route, size: size, slot: slot, day: day}, true
		}
	}
	return birdEvent{}, false
}

// ---------------------------------------------------------------------------
// Per-frame instance construction
// ---------------------------------------------------------------------------

// lifeCandidate is reusable scratch for one frame's ambient-life sprites.
type lifeCandidate struct {
	kind     uint8
	priority uint64
	x, y, z  float32
	size     float32
	phase    float32
	alpha    float32
	seed     float32
	r, g, b  float32
	aux      float32 // bird heading in radians; unused by the other kinds
}

// lifeCounts is the per-kind submitted count for one pass.
type lifeCounts struct {
	fireflies, butterflies, birds int
}

func (c lifeCounts) total() int { return c.fireflies + c.butterflies + c.birds }

func lifeSmooth(lo, hi, v float32) float32 {
	if hi <= lo {
		return 0
	}
	t := (v - lo) / (hi - lo)
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

// lifePxPerMetre returns how many pixels one world metre spans at dist for
// the vertical FOV used by the gameplay camera.
func lifePxPerMetre(viewH, dist float32) float32 {
	if dist < 0.5 {
		dist = 0.5
	}
	return float32(viewH) / (2 * float32(math.Tan(float64(camera.FOV)*0.5)) * dist)
}

// lifeViewEdgeFade softly fades a sprite near the screen border so a pan never
// pops a whole group at the frame edge.
func lifeViewEdgeFade(sx, sy, viewW, viewH float32) float32 {
	mx := viewW * 0.055
	my := viewH * 0.055
	if mx < 1 {
		mx = 1
	}
	if my < 1 {
		my = 1
	}
	return lifeSmooth(0, mx, sx) * lifeSmooth(0, mx, viewW-sx) *
		lifeSmooth(0, my, sy) * lifeSmooth(0, my, viewH-sy)
}

// lifeEligible is one candidate home point that passed the visible-chunk and
// focus-radius filters, sorted by stable priority before taking the cap.
type lifeEligible struct {
	src *lifeSource
}

// lifeChooseEligible filters one kind's sources to the visible chunk set and
// focus radius, then returns the highest-priority `want` entries. Callers
// must not retain the returned slice beyond the frame.
func lifeChooseEligible(dst []lifeEligible, kc *lifeKindCache, visibleChunks []bool, focusX, focusZ, focusR float32, want int) []lifeEligible {
	dst = dst[:0]
	if want <= 0 || kc == nil || len(kc.sources) == 0 {
		return dst
	}
	r2 := focusR * focusR
	for ci := range kc.byChunk {
		if len(visibleChunks) > 0 && (ci < 0 || ci >= len(visibleChunks) || !visibleChunks[ci]) {
			continue
		}
		for _, si := range kc.byChunk[ci] {
			src := &kc.sources[si]
			dx, dz := src.x-focusX, src.z-focusZ
			if dx*dx+dz*dz > r2 {
				continue
			}
			dst = append(dst, lifeEligible{src: src})
		}
	}
	if len(dst) == 0 {
		return dst
	}
	sort.Slice(dst, func(i, j int) bool {
		if dst[i].src.priority != dst[j].src.priority {
			return dst[i].src.priority < dst[j].src.priority
		}
		return dst[i].src.key < dst[j].src.key
	})
	if len(dst) > want {
		dst = dst[:want]
	}
	return dst
}

// buildLifeInstances is pure CPU work: it builds the firefly, butterfly and
// (at most one) bird instances for one season side. All motion and phases are
// deterministic from seed, world time / animation seconds and the cached
// sources; nothing depends on the previous frame, so pausing or moving the
// camera cannot reshuffle the group. dst holds count*lifeInstanceStride bytes.
func buildLifeInstances(dst []byte, candBuf []lifeCandidate, eligible []lifeEligible, cam *scene3d.Camera, elapsed float32, worldUS int64, life environment.AmbientLife, lowSpec bool, c *lifeCache, visibleChunks []bool, viewW, viewH int) ([]byte, []lifeCandidate, []lifeEligible, lifeCounts) {
	dst = dst[:0]
	candBuf = candBuf[:0]
	var counts lifeCounts
	if cam == nil || c == nil || !c.ready || c.terrain == nil {
		return dst, candBuf, eligible, counts
	}
	if viewW <= 0 || viewH <= 0 {
		viewW, viewH = 1440, 900
	}
	seed := c.seed
	focusX, focusZ, _ := precipViewFocus(cam)
	camX, camY, camZ := cam.Pos.X, cam.Pos.Y, cam.Pos.Z

	addCandidate := func(cd lifeCandidate) { candBuf = append(candBuf, cd) }

	// ---- Fireflies: summer nights, grass home points. --------------------
	if life.FireflyActivity > 0.02 {
		focusR := lifeFireflyFocus
		fadeStart, fadeEnd := lifeFireflyFadeStart, lifeFireflyFadeEnd
		want := 2 + int(life.FireflyActivity*3.0)
		if lowSpec {
			focusR = lifeFireflyLowFocus
			fadeStart, fadeEnd = lifeFireflyLowFadeStart, lifeFireflyLowFadeEnd
			want = 1 + int(life.FireflyActivity*2.0)
			if want > lifeFireflyLow {
				want = lifeFireflyLow
			}
		} else if want > lifeFireflyMax {
			want = lifeFireflyMax
		}
		eligible = lifeChooseEligible(eligible, &c.fireflies, visibleChunks, focusX, focusZ, focusR, 96)
		for _, el := range eligible {
			if counts.fireflies >= want {
				break
			}
			src := el.src
			h := func(salt uint64) float32 { return lifeHashUnit(src.seed, 0xd1, salt) }
			phase := 2 * math.Pi * float64(h(0x11))
			// Slow wander around the grass clump; the current point is always
			// re-checked against water and structure cells so a drifting light
			// never crosses a wall, yard, crop field or open water.
			ang := float64(elapsed)*0.42 + phase
			rad := 0.70 + 0.80*float64(h(0x17))
			x := src.x + float32(math.Cos(ang)*rad+math.Sin(ang*1.9+phase)*0.22)
			z := src.z + float32(math.Sin(ang*0.86+phase*1.3)*rad*0.72)
			if c.blockedAt(x, z) || c.terrain.WaterAt(x, z) > c.terrain.HeightAt(x, z)+0.02 {
				continue
			}
			ground := c.terrain.HeightAt(x, z)
			lift := 0.38 + 0.62*(0.5+0.5*float32(math.Sin(float64(elapsed)*0.33+phase*1.7))) +
				0.10*float32(math.Sin(float64(elapsed)*0.93+phase*2.3))
			y := ground + lift
			sp, _, inView := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, float32(viewW), float32(viewH))
			if !inView {
				continue
			}
			dx, dy, dz := x-camX, y-camY, z-camZ
			dist := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
			fade := (1 - lifeSmooth(fadeStart, fadeEnd, dist)) * lifeViewEdgeFade(sp.X, sp.Y, float32(viewW), float32(viewH))
			if fade <= 0.02 {
				continue
			}
			// 2..5 animation-second breathing, staggered per source.
			period := 2.0 + 3.0*float64(h(0x1d))
			breath := 0.14 + 0.86*math.Pow(0.5+0.5*math.Sin(float64(elapsed)*2*math.Pi/period+phase*1.3), 1.7)
			alpha := life.FireflyActivity * float32(breath) * fade * 0.92
			if alpha <= 0.015 {
				continue
			}
			size := 0.16 + 0.09*h(0x23)
			addCandidate(lifeCandidate{
				kind:     lifeKindFirefly,
				priority: src.priority,
				x:        x, y: y, z: z,
				size:  size,
				phase: float32(phase),
				alpha: alpha,
				seed:  h(0x29),
				// Warm yellow-green light core (linear light).
				r: 0.82, g: 0.95, b: 0.38,
			})
			counts.fireflies++
		}
	}

	// ---- Butterflies: spring/summer days, flower home points. ------------
	if life.ButterflyActivity > 0.02 {
		focusR := lifeButterflyFocus
		fadeStart, fadeEnd := lifeButterflyFadeStart, lifeButterflyFadeEnd
		want := 2 + int(life.ButterflyActivity*3.0)
		if lowSpec {
			focusR = lifeButterflyLowFocus
			fadeStart, fadeEnd = lifeButterflyLowFadeStart, lifeButterflyLowFadeEnd
			want = 1 + int(life.ButterflyActivity)
			if want > lifeButterflyLow {
				want = lifeButterflyLow
			}
		} else if want > lifeButterflyMax {
			want = lifeButterflyMax
		}
		eligible = lifeChooseEligible(eligible, &c.butterflies, visibleChunks, focusX, focusZ, focusR, 48)
		for _, el := range eligible {
			if counts.butterflies >= want {
				break
			}
			src := el.src
			h := func(salt uint64) float32 { return lifeHashUnit(src.seed, 0xe3, salt) }
			perCluster := 1
			if h(0x31) < 0.45 && counts.butterflies+1 < want {
				perCluster = 2
			}
			phase := 2 * math.Pi * float64(h(0x11))
			for sub := 0; sub < perCluster && counts.butterflies < want; sub++ {
				// 1-2 butterflies hover 0.2..0.8 m above one flower cluster.
				subPhase := phase + float64(sub)*2.1
				ang := float64(elapsed)*(0.65+0.35*float64(h(0x17))) + subPhase
				flight := 0.5 + 0.5*math.Sin(float64(elapsed)*(0.55+0.25*float64(h(0x1b)))+subPhase*1.4)
				rad := 0.28 + 0.42*flight
				x := src.x + float32(math.Cos(ang)*rad) + float32(sub)*0.32 - 0.16
				z := src.z + float32(math.Sin(ang*0.9)*rad*0.8) + float32(h(0x1f)-0.5)*0.5
				lift := float32(0.20+0.58*flight*flight) + 0.08*float32(math.Sin(float64(elapsed)*1.7+subPhase*2.1))
				if c.blockedAt(x, z) || c.terrain.WaterAt(x, z) > c.terrain.HeightAt(x, z)+0.02 {
					continue
				}
				ground := c.terrain.HeightAt(x, z)
				if src.y > ground+2.0 {
					ground = src.y // keep the flower bed's own height on slopes
				}
				y := ground + float32(lift)
				sp, _, inView := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, float32(viewW), float32(viewH))
				if !inView {
					continue
				}
				dx, dy, dz := x-camX, y-camY, z-camZ
				dist := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
				pPM := lifePxPerMetre(float32(viewH), dist)
				// Wing span ~0.42 m half-size 0.21; fade when it projects to
				// only a few pixels so close-ups show wings and mid shots do not
				// turn them into constant-size icons.
				projFade := lifeSmooth(2.2, 4.5, pPM*0.44)
				fade := projFade * (1 - lifeSmooth(fadeStart, fadeEnd, dist)) * lifeViewEdgeFade(sp.X, sp.Y, float32(viewW), float32(viewH))
				if fade <= 0.02 {
					continue
				}
				alpha := life.ButterflyActivity * fade * 0.95
				if alpha <= 0.015 {
					continue
				}
				size := 0.19 + 0.05*h(0x23)
				// Cream or pale yellow: distinct from the pink/white petals
				// that drift downwind in spring.
				var r, g, b float32
				if h(0x29) < 0.55 {
					c0 := mesh.SRGBLinear([3]float32{0.98, 0.94, 0.80})
					r, g, b = c0.X, c0.Y, c0.Z
				} else {
					c0 := mesh.SRGBLinear([3]float32{0.99, 0.90, 0.58})
					r, g, b = c0.X, c0.Y, c0.Z
				}
				addCandidate(lifeCandidate{
					kind:     lifeKindButterfly,
					priority: src.priority,
					x:        x, y: y, z: z,
					size:  size,
					phase: float32(subPhase),
					alpha: alpha,
					seed:  h(0x2f),
					r:     r, g: g, b: b,
				})
				counts.butterflies++
			}
		}
	}

	// ---- Birds: one loose flock on the fixed day/slot corridor. ----------
	if ev, ok := activeBirdEvent(c.routes, seed, worldUS, c.season); ok && life.BirdActivity > 0.02 {
		route := &c.routes[ev.route]
		minute := float32(worldUS%environment.MicrosecondsPerDay) / float32(environment.MicrosecondsPerMinute)
		u := (minute - ev.startMin) / ev.durMin
		if u >= 0 && u <= 1 {
			edge := lifeSmooth(0, 0.07, u) * lifeSmooth(0, 0.09, 1-u)
			px, py, pz, tx, tz := route.sample(u)
			heading := float32(math.Atan2(float64(tz), float64(tx)))
			perpX, perpZ := -tz, tx
			n := ev.size
			if lowSpec && n > lifeBirdLow {
				n = lifeBirdLow
			}
			if n > lifeBirdMax {
				n = lifeBirdMax
			}
			idx := uint64(ev.day)*8 + uint64(ev.slot)
			for i := 0; i < n; i++ {
				bi := uint64(i)
				back := 1.35*float32(i) + lifeHashUnit(seed, idx*17+bi, 0x61)*1.2
				side := float32(0)
				if i > 0 {
					sign := float32(1)
					if i%2 == 0 {
						sign = -1
					}
					side = sign*(1.05+0.55*float32((i+1)/2)) + (lifeHashUnit(seed, idx*17+bi, 0x63)-0.5)*0.7
				}
				vert := (lifeHashUnit(seed, idx*17+bi, 0x67) - 0.5) * 1.1
				x := px - tx*back + perpX*side
				z := pz - tz*back + perpZ*side
				y := py + vert + 0.22*float32(math.Sin(float64(elapsed)*1.6+float64(i)*1.7))
				sp, _, inView := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, float32(viewW), float32(viewH))
				if !inView {
					continue
				}
				dx, dy, dz := x-camX, y-camY, z-camZ
				dist := float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
				pPM := lifePxPerMetre(float32(viewH), dist)
				fadeStart, fadeEnd := lifeBirdFadeStart, lifeBirdFadeEnd
				if lowSpec {
					fadeStart, fadeEnd = lifeBirdLowFadeStart, lifeBirdLowFadeEnd
				}
				halfSpan := 0.62 + 0.12*lifeHashUnit(seed, idx*17+bi, 0x6b)
				projFade := lifeSmooth(3.5, 7.0, pPM*2*halfSpan)
				fade := projFade * (1 - lifeSmooth(fadeStart, fadeEnd, dist)) * lifeViewEdgeFade(sp.X, sp.Y, float32(viewW), float32(viewH))
				if fade <= 0.02 {
					continue
				}
				alpha := life.BirdActivity * edge * fade * 0.94
				if alpha <= 0.015 {
					continue
				}
				// Dark slate-blue; a small per-bird brightness spread keeps the
				// flock from reading as clones.
				bright := 0.86 + 0.28*lifeHashUnit(seed, idx*17+bi, 0x6d)
				c0 := mesh.SRGBLinear([3]float32{0.24, 0.29, 0.37})
				addCandidate(lifeCandidate{
					kind:     lifeKindBird,
					priority: lifeHash(seed, idx*17+bi, 0x6f),
					x:        x, y: y, z: z,
					size:  halfSpan,
					phase: lifeHashUnit(seed, idx*17+bi, 0x71),
					alpha: alpha,
					seed:  lifeHashUnit(seed, idx*17+bi, 0x73),
					r:     c0.X * bright, g: c0.Y * bright, b: c0.Z * bright,
					aux: heading,
				})
				counts.birds++
			}
		}
	}

	if len(candBuf) == 0 {
		return dst, candBuf, eligible, counts
	}
	// Stable priority order; kind as a tiebreak keeps the draw order identical
	// for equal hashes and independent of scan order.
	sort.Slice(candBuf, func(i, j int) bool {
		if candBuf[i].priority != candBuf[j].priority {
			return candBuf[i].priority < candBuf[j].priority
		}
		if candBuf[i].kind != candBuf[j].kind {
			return candBuf[i].kind < candBuf[j].kind
		}
		return candBuf[i].x < candBuf[j].x
	})
	if len(candBuf) > lifeFireflyMax+lifeButterflyMax+lifeBirdMax {
		candBuf = candBuf[:lifeFireflyMax+lifeButterflyMax+lifeBirdMax]
	}
	n := len(candBuf)
	if cap(dst) < n*lifeInstanceStride {
		dst = make([]byte, n*lifeInstanceStride)
	} else {
		dst = dst[:n*lifeInstanceStride]
	}
	put4 := func(off int, a, b, c, d float32) {
		binary.LittleEndian.PutUint32(dst[off+0:], math.Float32bits(a))
		binary.LittleEndian.PutUint32(dst[off+4:], math.Float32bits(b))
		binary.LittleEndian.PutUint32(dst[off+8:], math.Float32bits(c))
		binary.LittleEndian.PutUint32(dst[off+12:], math.Float32bits(d))
	}
	for i := range candBuf {
		cd := &candBuf[i]
		off := i * lifeInstanceStride
		put4(off, cd.x, cd.y, cd.z, float32(cd.kind))
		put4(off+16, cd.size, cd.phase, cd.alpha, cd.seed)
		put4(off+32, cd.r, cd.g, cd.b, cd.aux)
	}
	return dst, candBuf, eligible, counts
}

func lifeInstanceLayout() gpu.VertexBufferLayout {
	return gpu.VertexBufferLayout{
		Stride:   lifeInstanceStride,
		StepMode: gpu.StepInstance,
		Attributes: []gpu.VertexAttribute{
			{Format: gpu.VertexFloat32x4, Offset: 0, Location: 0},
			{Format: gpu.VertexFloat32x4, Offset: 16, Location: 1},
			{Format: gpu.VertexFloat32x4, Offset: 32, Location: 2},
		},
	}
}

// drawAmbientLife submits the single ambient-life batch after falling leaves
// and before precipitation. Title/loading (HidePrecip), an active build
// preview (HideLife), and empty collections skip the draw entirely; a scene
// with life therefore adds at most one draw call.
func (r *Renderer) drawAmbientLife(pass *gpu.RenderPass, sceneGroup *gpu.BindGroup, res *mapResources, p precipDraw) {
	if r == nil {
		return
	}
	r.lifeLast = lifeCounts{}
	// Title/loading (p.hide) suppress the whole batch; an active build preview
	// arrives here with only butterflies/fireflies zeroed in p.life, so the sky
	// bird flock keeps flying while the near-ground fauna fades out.
	if pass == nil || res == nil || p.cam == nil || p.hide || r.lifePipe == nil || !r.lifePipe.Valid() {
		return
	}
	if p.slot < 0 || p.slot >= len(r.lifeBufs) {
		return
	}
	buf := r.lifeBufs[p.slot]
	if buf == nil || !buf.Valid() || !res.life.ready {
		return
	}
	var counts lifeCounts
	r.lifeScratch, r.lifeCandidates, r.lifeEligible, counts = buildLifeInstances(
		r.lifeScratch, r.lifeCandidates, r.lifeEligible, p.cam, p.elapsed, p.worldUS,
		p.life, p.lowSpec, &res.life, res.natural.chunkVisible, r.width, r.height)
	r.lifeLast = counts
	n := counts.total()
	if n == 0 {
		return
	}
	r.recordLife(counts)
	r.dev.WriteBuffer(buf, 0, r.lifeScratch[:n*lifeInstanceStride])
	pass.SetPipeline(r.lifePipe)
	pass.SetBindGroup(0, r.camBuf.BindGroup())
	if sceneGroup != nil {
		pass.SetBindGroup(1, sceneGroup)
	}
	pass.SetVertexBuffer(0, buf, 0)
	// 24 vertices = the 3x3 sprite grid (8 triangles); one draw batch as before.
	pass.DrawInstanced(24, uint32(n), 0, 0)
	r.countDraw(n*8, n)
}

// LastLifeCounts reports the firefly/butterfly/bird counts submitted by the
// most recent ambient-life draw. Evidence helper only; production logic never
// depends on it.
func (r *Renderer) LastLifeCounts() (fireflies, butterflies, birds int) {
	if r == nil {
		return 0, 0, 0
	}
	return r.lifeLast.fireflies, r.lifeLast.butterflies, r.lifeLast.birds
}

// lifeWGSL expands one instanced sprite into a camera-facing quad: a soft
// yellow-green firefly light, paired flapping butterfly wings, or a dark
// slate-blue bird silhouette with glide/flap cycle. True scene depth is kept
// (depth test on, depth write off); no view-space depth bias is applied.
const lifeWGSL = `
struct LifeIn {
	@location(0) pos: vec4<f32>,   // xyz, kind (0 firefly, 1 butterfly, 2 bird)
	@location(1) misc: vec4<f32>,  // half-size, phase, alpha, seed
	@location(2) tint: vec4<f32>,  // linear rgb, aux (bird heading radians)
}

struct LifeOut {
	@builtin(position) clip: vec4<f32>,
	@location(0) uv: vec2<f32>,
	@location(1) color: vec4<f32>,
	@location(2) kind: f32,
	@location(3) world_pos: vec3<f32>,
}

@vertex
fn vs_main(@builtin(vertex_index) vid: u32, in: LifeIn) -> LifeOut {
	// 3x3 vertex grid (4 cells -> 8 triangles). The extra centre row lets the
	// bird's body axis stay fixed (corner.y == 0) while the two wing-tip rows
	// (|corner.y| == 1) lift and fall independently. Fireflies and butterflies
	// still read the interpolated corner as their [-1,1] uv, so their look is
	// unchanged by the added row. r02 P2-1: the old 6-vertex quad squared
	// corner.y (always 1), bobbing the whole silhouette instead of the wings.
	var corners = array<vec2<f32>, 24>(
		// bottom-left cell  x[-1,0] y[-1,0]
		vec2<f32>(-1.0, -1.0), vec2<f32>(0.0, -1.0), vec2<f32>(-1.0, 0.0),
		vec2<f32>(0.0, -1.0), vec2<f32>(0.0, 0.0), vec2<f32>(-1.0, 0.0),
		// bottom-right cell x[0,1] y[-1,0]
		vec2<f32>(0.0, -1.0), vec2<f32>(1.0, -1.0), vec2<f32>(0.0, 0.0),
		vec2<f32>(1.0, -1.0), vec2<f32>(1.0, 0.0), vec2<f32>(0.0, 0.0),
		// top-left cell     x[-1,0] y[0,1]
		vec2<f32>(-1.0, 0.0), vec2<f32>(0.0, 0.0), vec2<f32>(-1.0, 1.0),
		vec2<f32>(0.0, 0.0), vec2<f32>(0.0, 1.0), vec2<f32>(-1.0, 1.0),
		// top-right cell    x[0,1] y[0,1]
		vec2<f32>(0.0, 0.0), vec2<f32>(1.0, 0.0), vec2<f32>(0.0, 1.0),
		vec2<f32>(1.0, 0.0), vec2<f32>(1.0, 1.0), vec2<f32>(0.0, 1.0)
	);
	let corner = corners[vid];
	let kind = in.pos.w;
	let size = in.misc.x;
	let phase = in.misc.y;
	let alpha = in.misc.z;
	let seed = in.misc.w;
	let t = scene.misc.x;
	var view_pos = camera.view * vec4<f32>(in.pos.xyz, 1.0);
	var out: LifeOut;
	out.uv = corner;
	out.kind = kind;
	out.world_pos = in.pos.xyz;
	var rgb = in.tint.rgb;
	if (kind < 0.5) {
		// Firefly: camera-facing soft glow around a small bright core.
		view_pos.x += corner.x * size;
		view_pos.y += corner.y * size;
	} else if (kind < 1.5) {
		// Butterfly: paired wings opening and closing; the body stays centred.
		let flap = 0.42 + 0.58 * abs(cos(t * (8.5 + 4.0 * seed) + phase * 6.2831853));
		view_pos.x += corner.x * size * flap;
		view_pos.y += corner.y * size;
		let light = clamp(scene.ambient.rgb * 2.0 + scene.sun_color.rgb * 0.65, vec3<f32>(0.42), vec3<f32>(1.15));
		rgb = in.tint.rgb * light;
	} else {
		// Bird: billboard whose local x runs along the projected flight
		// direction; wings extend along local y. A slow glide/flap envelope
		// alternates steady glides with short bursts of wing beats.
		let dir3 = vec3<f32>(cos(in.tint.w), 0.0, sin(in.tint.w));
		let hv = camera.view * vec4<f32>(dir3, 0.0);
		let hl = length(hv.xy);
		let dir = select(vec2<f32>(1.0, 0.0), hv.xy / max(hl, 0.0001), hl > 0.001);
		let side = vec2<f32>(-dir.y, dir.x);
		let glide = 0.5 + 0.5 * sin(t * 0.9 + phase * 6.2831853 * 1.7);
		let flapAmt = smoothstep(0.15, 0.65, glide);
		let flap = sin(t * (5.5 + 3.0 * seed) + phase * 6.2831853);
		let span = 1.0 - 0.26 * flapAmt * (0.5 + 0.5 * flap);
		// Wing tip weight: 0 on the fixed fuselage row, 1 at both tip rows.
		// Only the tips move in view-up, so the body centre never bobs; span
		// contraction and tip lift together read as a flap rather than a whole
		// silhouette sliding up and down.
		let wingRow = abs(corner.y);
		let tip = 0.34 * flapAmt * flap * wingRow;
		let along = corner.x * size * 0.55;
		let lateral = corner.y * size * span;
		view_pos.x += dir.x * along + side.x * lateral;
		view_pos.y += dir.y * along + side.y * lateral + tip * size;
		let light = clamp(scene.ambient.rgb * 1.75 + scene.sun_color.rgb * 0.62, vec3<f32>(0.30), vec3<f32>(1.25));
		rgb = in.tint.rgb * light;
	}
	out.color = vec4<f32>(rgb, alpha);
	out.clip = camera.proj * view_pos;
	return out;
}

@fragment
fn fs_main(in: LifeOut) -> @location(0) vec4<f32> {
	var a = in.color.a;
	var rgb = in.color.rgb;
	if (in.kind < 0.5) {
		// Soft yellow-green light: a restrained halo and a small warm core, no
		// outline, beam or ground shadow.
		let r = length(in.uv);
		let core = exp(-r * r * 42.0);
		let halo = 1.0 - smoothstep(0.10, 1.0, r);
		a *= clamp(core * 0.95 + halo * halo * 0.42, 0.0, 1.0);
		rgb *= 0.86 + 0.22 * core;
	} else if (in.kind < 1.5) {
		// Butterfly: two wing lobes per side and a slim dark body.
		let ax = abs(in.uv.x);
		let fore = length(vec2<f32>((ax - 0.52) / 0.48, (in.uv.y - 0.16) / 0.62));
		let hind = length(vec2<f32>((ax - 0.40) / 0.40, (in.uv.y + 0.46) / 0.42));
		let wing = 1.0 - smoothstep(0.78, 1.0, min(fore, hind));
		let body = 1.0 - smoothstep(0.72, 1.0, length(vec2<f32>(in.uv.x / 0.065, in.uv.y / 0.60)));
		a *= max(wing, body);
		rgb = mix(rgb, rgb * vec3<f32>(0.34, 0.28, 0.24), body * (1.0 - wing));
		rgb *= 0.92 + 0.12 * (1.0 - smoothstep(0.0, 0.8, ax));
	} else {
		// Bird: a slim fuselage with a pointed head and a small forked tail,
		// plus two swept wings that start behind the head and taper to a
		// swept-back tip. The wing shoulder sits slightly behind the head so
		// the silhouette reads as a gliding bird, not a flat arrowhead.
		let ax = abs(in.uv.y);
		let wingCenter = 0.12 - 0.38 * ax;
		let wingHalf = 0.22 * (1.0 - 0.78 * ax);
		let wingX = abs(in.uv.x - wingCenter) / max(wingHalf, 0.001);
		let wing = (1.0 - smoothstep(0.62, 1.0, wingX)) * (1.0 - smoothstep(0.84, 1.0, ax));
		// Long tapered fuselage with a small rounded head: the rear taper is
		// the tail, so wing, body and head stay one connected silhouette.
		let body = 1.0 - smoothstep(0.62, 1.0, length(vec2<f32>(in.uv.x / 0.58, in.uv.y / 0.085)));
		let head = 1.0 - smoothstep(0.60, 1.0, length(vec2<f32>((in.uv.x - 0.50) / 0.11, in.uv.y / 0.085)));
		a *= max(max(wing, body), head);
		rgb *= 0.86 + 0.24 * smoothstep(0.0, 0.75, ax) * (1.0 - smoothstep(0.80, 1.0, ax));
	}
	if (a <= 0.012) {
		discard;
	}
	rgb = sky_distance_fog(clamp(rgb, vec3<f32>(0.0), vec3<f32>(1.25)), in.world_pos);
	return vec4<f32>(linear_to_srgb(rgb), clamp(a, 0.0, 1.0));
}
`
