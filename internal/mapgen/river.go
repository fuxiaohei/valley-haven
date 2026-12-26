package mapgen

import "math"

// lakeRadiusRatio is 1 on the shore. Varying the radius by direction only
// gives coves and headlands without introducing a second basin along any ray.
func lakeRadiusRatio(x, z float32, seed uint64) float32 {
	r := float32(math.Hypot(float64(x), float64(z)))
	if r == 0 {
		return 0
	}
	u, v := x/r, z/r
	coves := valueNoise(u*1.7+5, v*1.7+3, seed^0x7ec) - 0.5
	edge := valueNoise(u*4.3, v*4.3, seed^0x72a) - 0.5
	return r / (1 + 0.43*coves + 0.11*edge + 0.16*u*v)
}

// River distances increase upstream from the lake. The surface is level on
// the valley floor, then climbs in a sequence of runs and steeper cascades.
type River struct {
	Mouth, Direction   Vec2
	Foot, Length, Rise float32
	phase              float32
}

func (r River) bend(s float32) float32 {
	return (3*float32(math.Sin(float64(s)*0.09+float64(r.phase))) + 0.72*float32(math.Sin(float64(s)*0.29))) * smoothstep(0, 14, s)
}

func (r River) Point(s float32) Vec2 {
	b := r.bend(s)
	return Vec2{X: r.Mouth.X + s*r.Direction.X + b*r.Direction.Z, Z: r.Mouth.Z + s*r.Direction.Z - b*r.Direction.X}
}

func (r River) lift(s float32) float32 {
	t := clamp01((s - r.Foot) / (r.Length - r.Foot))
	return r.Rise * (0.32*t + 0.22*smoothstep(0.10, 0.24, t) + 0.27*smoothstep(0.42, 0.56, t) + 0.19*smoothstep(0.77, 0.89, t))
}

// WaterAt is the local level, not the lake datum. The same height samples
// drive bank placement, the water mesh, the depth map and dry-land checks.
func (m *Map) WaterAt(x, z float32) float32 {
	if m.WaterSurface == nil {
		return m.WaterY
	}
	return m.SampleGrid(m.WaterSurface, x, z)
}

// traceRiver walks an undisturbed height field from a lake mouth upstream
// until the spring reaches goal above the lake (or the map boundary). It does
// not touch any grid: callers can validate a candidate stream on temporary
// terrain before committing it.
func traceRiver(m *Map, mouth, dir Vec2, phase, goal, maxLen, minLen float32) River {
	l := m.layout()
	return traceRiverWithHeight(m.HeightAt, l.Half, m.WaterY, mouth, dir, phase, goal, maxLen, minLen)
}

// traceRiverWithHeight is traceRiver over an arbitrary undisturbed height
// field, letting candidate systems be validated before the full grids commit.
func traceRiverWithHeight(height func(x, z float32) float32, half, waterY float32, mouth, dir Vec2, phase, goal, maxLen, minLen float32) River {
	r := River{Mouth: mouth, Direction: dir, phase: phase}
	for s := float32(8); s < maxLen; s += 0.5 {
		p := r.Point(s)
		if max(abs32(p.X), abs32(p.Z)) > half-7 {
			break
		}
		r.Length = s
		r.Rise = height(p.X, p.Z) - waterY
		if s >= minLen && r.Rise >= goal {
			break
		}
	}
	r.Rise = clampRange(r.Rise, 3, goal)
	r.Foot = r.Length - 1
	for r.Foot > 9 {
		p := r.Point(r.Foot)
		if height(p.X, p.Z) < waterY+1.35 {
			break
		}
		r.Foot--
	}
	r.Foot = max(5, min(r.Foot, r.Length-16))
	return r
}

// initWaterSurface resets the level surface grid to the shared lake datum.
func (m *Map) initWaterSurface() {
	m.WaterSurface = make([]float32, len(m.Heights))
	for i := range m.WaterSurface {
		m.WaterSurface[i] = m.WaterY
	}
}

// applyRiver carves one traced stream into the existing height/water grids.
// It preserves any higher water level already written by another stream, so
// several rivers can share one WaterSurface without fighting over cells.
func (m *Map) applyRiver(r River, lakeRadius float32) {
	l := m.layout()
	stride := l.Stride()
	step := l.Step()
	dir := r.Direction
	for i := range m.Heights {
		h := m.Heights[i]
		x, z := float32(i%stride)*step-l.Half, float32(i/stride)*step-l.Half
		dx, dz := x-r.Mouth.X, z-r.Mouth.Z
		s := dx*dir.X + dz*dir.Z
		if s < 0 || s > r.Length+6 {
			continue
		}
		cross := dx*dir.Z - dz*dir.X - r.bend(s)
		if abs32(cross) > 8 {
			continue
		}
		d := float32(math.Hypot(float64(cross), float64(max(0, s-r.Length))))
		lift := r.lift(s)
		up := smoothstep(r.Foot-4, r.Length, s)
		pool := smoothstep(r.Length-4, r.Length-1, s)
		// A ~2.3 m stream narrows over the falls and widens into a spring.
		radius := 1.08 + 0.25*valueNoise(s*0.22, 0, m.Params.Seed^0x675) - 0.17*up + 0.76*pool
		// Flare the last few meters into a shallow inlet rather than meeting
		// the lake at two right angles. Do not widen the upstream reach.
		mouth := 1 - smoothstep(0.58*lakeRadius, 0.98*lakeRadius, s)
		radius += mouth * mouth * 2.4
		level := m.WaterY + lift
		bed := level + clampRange((d-radius)*0.78, -0.53, 0.49)
		if lift == 0 && m.Lake[i] > 0 {
			bed = min(h, bed)
		}
		// Round the banks back onto the hillside over several cells. Keep
		// the dry apron above the local water until the elevated sheet ends.
		blend := 1 - smoothstep(radius+0.5, radius+2.0+3.1*up, d)
		m.Heights[i] = lerp(h, bed, blend)
		ws := m.WaterY + lift*(1-smoothstep(radius+0.18, radius+1.45, d))
		if ws > m.WaterSurface[i] {
			m.WaterSurface[i] = ws
		}
	}
}

// carveRiver is the legacy single-lake path: trace the main tributary, reset
// the water surface and carve it into the height grid.
func (m *Map) carveRiver(lake, dir Vec2, lakeRadius float32) {
	l := m.layout()
	mouth := Vec2{X: lake.X * l.Half, Z: lake.Z * l.Half}
	phase := float32(m.Params.Seed % 17)
	goal := clampRange(m.Params.MountainHeight*0.39, 6, 12)
	r := traceRiver(m, mouth, dir, phase, goal, 3*l.Span(), 8)
	m.River = r
	m.Rivers = []River{r}
	m.initWaterSurface()
	m.applyRiver(r, lakeRadius)
}

// AllRivers returns every generated tributary; legacy maps hold just the
// primary river. The first entry always matches Map.River.
func (m *Map) AllRivers() []River {
	if len(m.Rivers) > 0 {
		return m.Rivers
	}
	if m.River.Direction != (Vec2{}) {
		return []River{m.River}
	}
	return nil
}

// WaterFlowAt returns the upstream flow direction used by the water shader at
// world (x,z). Expanded maps carry one direction per stream and return zero
// on open lake surface (the shader falls back to the primary stream there for
// legacy ripples); the legacy layout keeps the original global direction.
func (m *Map) WaterFlowAt(x, z float32) Vec2 {
	if m.Params.LayoutVersion != Layout480 {
		return m.River.Direction
	}
	best := float32(1e9)
	var dir Vec2
	for _, r := range m.AllRivers() {
		dx, dz := x-r.Mouth.X, z-r.Mouth.Z
		s := dx*r.Direction.X + dz*r.Direction.Z
		if s < 0 || s > r.Length+6 {
			continue
		}
		cross := dx*r.Direction.Z - dz*r.Direction.X - r.bend(s)
		if abs32(cross) > 8 {
			continue
		}
		d := float32(math.Hypot(float64(cross), float64(max(0, s-r.Length))))
		if d < best {
			best = d
			dir = r.Direction
		}
	}
	if best > 8 {
		return Vec2{}
	}
	return dir
}
