package mapgen

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"valleyhaven/internal/build"
)

// lakeSpec is one lake basin in world meters. StreamDir points from the lake
// toward its inlet (upstream), matching River.Direction.
type lakeSpec struct {
	Center    Vec2
	Radius    float32 // across-stream semi-axis in meters
	StreamDir Vec2
}

type tracedRiver struct {
	river      River
	lakeRadius float32
}

// terrainPointNew evaluates the pre-river terrain height and its derived
// fields at normalized map coordinates for the expanded layout. The legacy
// single-lake path keeps its original inline arithmetic untouched.
func (m *Map) terrainPointNew(u, v float32, lakes []lakeSpec, seed uint64) (h, rim, lakeMask, lakeBoost, shoreGate float32) {
	p := m.Params
	l := m.layout()
	reach := l.Half / 120.0
	ru, rv := u*reach, v*reach

	floor := 1.25 +
		0.75*(fbm(ru*2.2+5.1, rv*2.2+7.9, seed^0xc33, 4)-0.5)*2 +
		0.28*(fbm(ru*5.6+1.4, rv*5.6+3.3, seed^0xd44, 3)-0.5)*2
	floor = max(floor, m.WaterY+0.20+0.24*(floor-0.55))
	floor = max(floor, m.WaterY+0.12)
	h, rim = m.ridgeAt(u, v, floor)

	x, z := u*l.Half, v*l.Half
	shoreGate = 1
	for _, lk := range lakes {
		dx, dz := x-lk.Center.X, z-lk.Center.Z
		dir := lk.StreamDir
		across := (dx*dir.Z - dz*dir.X) / lk.Radius
		along := (dx*dir.X + dz*dir.Z) / (lk.Radius * 0.77)
		bank := lakeRadiusRatio(across, along, seed)
		if bank < 1.22 {
			bed := m.WaterY + clampRange((bank-1)*2.65, -1.35, 0.45)
			h = lerp(bed, h, smoothstep(1, 1.22, bank))
			lakeMask = max(lakeMask, 1-smoothstep(0.71, 1.10, bank))
		}
		shoreGate *= smoothstep(1.0, 1.22, bank)
		shoreDist := max(0, bank-1) * lk.Radius
		boost := 1 / (1 + (shoreDist/10)*(shoreDist/10))
		if boost > lakeBoost {
			lakeBoost = boost
		}
	}

	hillMin, hillMax := float32(0.60), float32(0.86)
	if reach == 1 {
		hillMin, hillMax = 0.38, 0.62
	}
	if hill := valleyLandform(ru, rv, p.ValleyRelief, seed); hill > 0 {
		interior := (1 - smoothstep(0.05, 0.36, rim)) *
			(1 - smoothstep(hillMin, hillMax, max(abs32(u), abs32(v))))
		h += hill * shoreGate * interior
	}
	return h, rim, lakeMask, lakeBoost, shoreGate
}

func (m *Map) expandedHeightAt(x, z float32, lakes []lakeSpec) float32 {
	l := m.layout()
	u, v := x/l.Half, z/l.Half
	h, _, _, _, _ := m.terrainPointNew(u, v, lakes, m.Params.Seed)
	return h
}

// pickSmallLakeCandidate draws one deterministic candidate for the secondary
// lake and rejects basins that overlap the main lake/build zone, sit on steep
// mountain slopes, or crowd the map's fogged edge.
func (m *Map) pickSmallLakeCandidate(r *rng, main lakeSpec) (lakeSpec, bool) {
	p := m.Params
	l := m.layout()
	half := l.Half
	waterY := m.WaterY

	angle := r.rangeFloat(0, 2*math.Pi)
	ringScale := 0.78 + 0.22*p.ValleySize
	ring := r.rangeFloat(92, 148) * ringScale
	smallR := r.rangeFloat(10, 20) * (0.78 + 0.44*p.WaterLevel)
	cx, cz := float32(math.Cos(float64(angle)))*ring, float32(math.Sin(float64(angle)))*ring
	// Small stream runs outward from the valley centre toward the side forest
	// slope and mountain foot, with a seeded direction jitter.
	baseAng := float32(math.Atan2(float64(cz), float64(cx))) + r.rangeFloat(-0.95, 0.95)
	dir := Vec2{X: float32(math.Cos(float64(baseAng))), Z: float32(math.Sin(float64(baseAng)))}

	edgeDist := half - max(abs32(cx), abs32(cz))
	if edgeDist < smallR*1.8+38 {
		return lakeSpec{}, false
	}
	dMain := float32(math.Hypot(float64(cx-main.Center.X), float64(cz-main.Center.Z)))
	if dMain < main.Radius*1.8+smallR*1.8+22 {
		return lakeSpec{}, false
	}
	// Base terrain at the candidate centre must be dry, low valley floor.
	baseLakes := []lakeSpec{main}
	h0, rim0, _, _, _ := m.terrainPointNew(cx/half, cz/half, baseLakes, p.Seed)
	if rim0 > 0.22 || h0 > waterY+4.6 || h0 < waterY+0.05 {
		return lakeSpec{}, false
	}
	// A ring beyond the irregular shoreline must stay off steep mountain foot.
	for i := 0; i < 12; i++ {
		a := float64(i) * math.Pi / 6
		rr := smallR * 1.9
		sx, sz := cx+float32(math.Cos(a))*rr, cz+float32(math.Sin(a))*rr
		if max(abs32(sx), abs32(sz)) > half-18 {
			return lakeSpec{}, false
		}
		h, rim, _, _, _ := m.terrainPointNew(sx/half, sz/half, baseLakes, p.Seed)
		if rim > 0.42 || h > waterY+8.5 {
			return lakeSpec{}, false
		}
	}
	return lakeSpec{Center: Vec2{X: cx, Z: cz}, Radius: smallR, StreamDir: dir}, true
}

// riversConflict rejects a secondary system whose traced streams cross each
// other or cut through the other lake's basin footprint.
func (m *Map) riversConflict(main lakeSpec, mainRiver River, small lakeSpec, smallRiver River) bool {
	mainReach := main.Radius*1.9 + 6
	smallReach := small.Radius*1.9 + 6
	for s := float32(0); s <= mainRiver.Length; s += 1.0 {
		p := mainRiver.Point(s)
		if float32(math.Hypot(float64(p.X-small.Center.X), float64(p.Z-small.Center.Z))) < smallReach {
			return true
		}
	}
	for s := float32(0); s <= smallRiver.Length; s += 1.0 {
		p := smallRiver.Point(s)
		if float32(math.Hypot(float64(p.X-main.Center.X), float64(p.Z-main.Center.Z))) < mainReach {
			return true
		}
	}
	for s := float32(0); s <= mainRiver.Length; s += 1.5 {
		a := mainRiver.Point(s)
		for t := float32(0); t <= smallRiver.Length; t += 1.5 {
			b := smallRiver.Point(t)
			if float32(math.Hypot(float64(a.X-b.X), float64(a.Z-b.Z))) < 6.0 {
				return true
			}
		}
	}
	return false
}

// checkDryRoute verifies that roadable dry cells near the main lake can reach
// roadable dry cells near the secondary lake using the live construction rule.
func (m *Map) checkDryRoute(main, small lakeSpec) bool {
	l := m.layout()
	mod := build.BuildingModule
	lim := l.Half * 0.99
	minC := int(math.Ceil(float64(-lim / mod)))
	maxC := int(math.Floor(float64(lim/mod))) - 1
	w := build.World{Field: m, HalfExtent: l.Half}
	seed := m.Params.Seed

	shoreCells := func(lk lakeSpec) map[build.GridCell]struct{} {
		out := make(map[build.GridCell]struct{})
		// Only the actual lake outline counts as this lake's shore: use the
		// same irregular basin formula as terrain generation and keep dry cells
		// roughly 2–12 m outside its bank. Radius-only boxes made two nearby
		// lakes' candidate regions overlap and could bypass blocked water.
		span := lk.Radius*2.6 + 18
		dir := lk.StreamDir
		if dir.X == 0 && dir.Z == 0 {
			dir = Vec2{X: 1}
		}
		x0 := max(minC, int(math.Floor(float64((lk.Center.X-span)/mod))))
		x1 := min(maxC, int(math.Ceil(float64((lk.Center.X+span)/mod))))
		z0 := max(minC, int(math.Floor(float64((lk.Center.Z-span)/mod))))
		z1 := min(maxC, int(math.Ceil(float64((lk.Center.Z+span)/mod))))
		for z := z0; z <= z1; z++ {
			for x := x0; x <= x1; x++ {
				c := build.GridCell{X: x, Z: z}
				cx := (float32(x) + 0.5) * mod
				cz := (float32(z) + 0.5) * mod
				dx, dz := cx-lk.Center.X, cz-lk.Center.Z
				across := (dx*dir.Z - dz*dir.X) / lk.Radius
				along := (dx*dir.X + dz*dir.Z) / (lk.Radius * 0.77)
				bank := lakeRadiusRatio(across, along, seed)
				shoreDist := (bank - 1) * lk.Radius
				if shoreDist < 2 || shoreDist > 12 {
					continue
				}
				if w.CellRoadable(c) {
					out[c] = struct{}{}
				}
			}
		}
		return out
	}
	start := shoreCells(main)
	goal := shoreCells(small)
	if len(start) == 0 || len(goal) == 0 {
		return false
	}
	visited := make(map[build.GridCell]struct{}, 4096)
	queue := make([]build.GridCell, 0, 4096)
	for c := range start {
		if _, ok := goal[c]; ok {
			return true
		}
		visited[c] = struct{}{}
		queue = append(queue, c)
	}
	for head := 0; head < len(queue); head++ {
		c := queue[head]
		for _, d := range [...]build.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			n := build.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if n.X < minC || n.X > maxC || n.Z < minC || n.Z > maxC {
				continue
			}
			if _, seen := visited[n]; seen {
				continue
			}
			if !w.CellRoadable(n) {
				continue
			}
			if _, ok := goal[n]; ok {
				return true
			}
			visited[n] = struct{}{}
			queue = append(queue, n)
		}
	}
	return false
}

// buildExpandedWater selects the secondary lake/stream system deterministically,
// validates it with the construction rule, and fills the expanded map grids.
// If no valid secondary system is found within the bounded attempts the map
// falls back to the main lake and its single tributary.
func (m *Map) buildExpandedWater(main lakeSpec) {
	p := m.Params
	l := m.layout()
	half := l.Half
	seed := p.Seed
	waterY := m.WaterY
	mainGoal := clampRange(p.MountainHeight*0.39, 6, 12)
	mainMaxLen := 3 * l.Span()
	mainPhase := float32(seed % 17)

	smallRNG := newRNG(seed ^ 0x9e3779b97f4a7c15)
	const attempts = 24
	for attempt := 0; attempt < attempts; attempt++ {
		if m.aborted() {
			return
		}
		small, ok := m.pickSmallLakeCandidate(&smallRNG, main)
		if !ok {
			continue
		}
		lakes := []lakeSpec{main, small}
		field := func(x, z float32) float32 { return m.expandedHeightAt(x, z, lakes) }
		mainRiver := traceRiverWithHeight(field, half, waterY, main.Center, main.StreamDir, mainPhase, mainGoal, mainMaxLen, 8)
		smallGoal := clampRange(p.MountainHeight*0.16, 3, 4.5)
		smallPhase := smallRNG.rangeFloat(0, 2*math.Pi)
		smallRiver := traceRiverWithHeight(field, half, waterY, small.Center, small.StreamDir, smallPhase, smallGoal, 96, 18)
		if smallRiver.Length < 22 || smallRiver.Foot >= smallRiver.Length {
			continue
		}
		if m.riversConflict(main, mainRiver, small, smallRiver) {
			continue
		}
		if !m.generateHeightsExpanded(lakes, []tracedRiver{
			{river: mainRiver, lakeRadius: main.Radius},
			{river: smallRiver, lakeRadius: small.Radius},
		}) {
			return
		}
		if !m.checkDryRoute(main, small) {
			continue
		}
		m.WaterFallback = ""
		return
	}

	// Fallback: keep the main lake and stream only.
	mainOnly := []lakeSpec{main}
	field := func(x, z float32) float32 { return m.expandedHeightAt(x, z, mainOnly) }
	mainRiver := traceRiverWithHeight(field, half, waterY, main.Center, main.StreamDir, mainPhase, mainGoal, mainMaxLen, 8)
	if !m.generateHeightsExpanded(mainOnly, []tracedRiver{{river: mainRiver, lakeRadius: main.Radius}}) {
		return
	}
	m.WaterFallback = fmt.Sprintf("seed %d: no validated secondary lake/stream after %d attempts; kept main lake and stream", seed, attempts)
}

// generateHeightsExpanded builds the pre-river height grids for one or more
// lake basins, then carves every traced stream into one shared water surface
// and finally computes slope.
func (m *Map) generateHeightsExpanded(lakes []lakeSpec, rivers []tracedRiver) bool {
	p := m.Params
	seed := p.Seed
	l := m.layout()
	n := l.Cells
	g := l.Stride()
	step := l.Step()
	reach := l.Half / 120.0

	m.Heights = make([]float32, g*g)
	m.Moisture = make([]float32, g*g)
	m.Forest = make([]float32, g*g)
	m.Rim = make([]float32, g*g)
	m.Lake = make([]float32, g*g)
	m.Slope = make([]float32, g*g)

	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for iz := worker; iz < g; iz += workers {
				if iz&15 == 0 && m.aborted() {
					return
				}
				v := float32(iz)/float32(n)*2 - 1
				rv := v * reach
				for ix := 0; ix < g; ix++ {
					u := float32(ix)/float32(n)*2 - 1
					ru := u * reach
					i := iz*g + ix
					h, rim, mask, boost, _ := m.terrainPointNew(u, v, lakes, seed)
					m.Heights[i] = h
					m.Rim[i] = rim
					m.Lake[i] = mask

					m0 := fbm(ru*1.55+3.2, rv*1.55+7.1, seed^0x1234, 4)
					alt := clamp01((h - 3) / max32(p.MountainHeight*0.6, 1))
					moist := 0.22 + 0.58*m0 + 0.28*boost + 0.18*(1-rim) - 0.24*alt
					moist = clamp01(moist)
					m.Moisture[i] = moist

					f0 := fbm(ru*2.5+11.4, rv*2.5+4.3, seed^0x5678, 4)
					f1 := fbm(ru*5.1+1.7, rv*5.1+8.9, seed^0x9abc, 3)
					forest := 0.58*f0 + 0.42*f1
					forest = forest*0.75 + 0.25*moist
					forest -= 0.35 * smoothstep(0.55, 0.95, rim)
					m.Forest[i] = clamp01(forest)
				}
			}
		}(worker)
	}
	wg.Wait()
	if m.aborted() {
		return false
	}

	m.initWaterSurface()
	m.Rivers = nil
	for _, tr := range rivers {
		m.applyRiver(tr.river, tr.lakeRadius)
		m.Rivers = append(m.Rivers, tr.river)
	}
	if len(m.Rivers) > 0 {
		m.River = m.Rivers[0]
	}

	// Slope from central differences (clamped at borders).
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for iz := worker; iz < g; iz += workers {
				if iz&15 == 0 && m.aborted() {
					return
				}
				for ix := 0; ix < g; ix++ {
					ixm := max(ix-1, 0)
					ixp := min(ix+1, n)
					izm := max(iz-1, 0)
					izp := min(iz+1, n)
					dx := (m.Heights[iz*g+ixp] - m.Heights[iz*g+ixm]) / (float32(ixp-ixm) * step)
					dz := (m.Heights[izp*g+ix] - m.Heights[izm*g+ix]) / (float32(izp-izm) * step)
					m.Slope[iz*g+ix] = float32(math.Sqrt(float64(dx*dx + dz*dz)))
				}
			}
		}(worker)
	}
	wg.Wait()
	return true
}
