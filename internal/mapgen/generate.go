package mapgen

import (
	"math"
	"time"
)

// TreeKind distinguishes the two tree families.
type TreeKind uint8

const (
	TreeBroadleaf TreeKind = iota
	TreeConifer
)

// Vec2 is a ground-plane point (X east, Z south).
type Vec2 struct {
	X, Z float32
}

// Vec3 is a point in world space (Y up).
type Vec3 struct {
	X, Y, Z float32
}

// Tree is one placed tree. Color is the foliage tint in sRGB 0..1; the mesh's
// baked vertex colors carry the trunk and shading gradient.
type Tree struct {
	Pos   Vec3
	Scale float32
	RotY  float32
	Kind  TreeKind
	Color [3]float32
}

// Rock is one placed boulder.
type Rock struct {
	Pos     Vec3
	Scale   float32
	RotY    float32
	Variant uint8
	Color   [3]float32
}

// Bush is one placed shrub.
type Bush struct {
	Pos   Vec3
	Scale float32
	RotY  float32
	Color [3]float32
}

// Tuft is one small grass clump or flower.
type Tuft struct {
	Pos   Vec3
	Scale float32
	RotY  float32
	Kind  uint8 // 0 grass, 1 flower, 2 tall stalk
	Color [3]float32
}

// Path is a packed dirt trail drawn onto the terrain.
type Path struct {
	Points []Vec2
	Width  float32 // half width in world units
}

// Field is a roughly rectangular crop patch painted onto flat valley floor.
type Field struct {
	Center Vec2
	HalfW  float32
	HalfH  float32
	Rot    float32 // radians
	Kind   int     // 0 wheat, 1 crop, 2 fallow
	Seed   uint64
}

// Stats summarizes a generated map for HUD readouts and tests.
type Stats struct {
	Trees          int
	Broadleaf      int
	Conifer        int
	Rocks          int
	Bushes         int
	Tufts          int
	Fields         int
	WaterFraction  float32
	MeadowFraction float32
	ForestFraction float32
	MinHeight      float32
	MaxHeight      float32
	PeakHeight     float32
	Duration       time.Duration
}

// Map is the complete generated map: height grid, derived fields, painted
// textures, and placed props. All slices are immutable after Generate.
type Map struct {
	Params Params
	WaterY float32

	// Grids have (GridResolution+1)^2 samples, row-major over Z then X.
	Heights  []float32
	Slope    []float32 // gradient magnitude (rise/run)
	Moisture []float32
	Forest   []float32
	Rim      []float32
	Lake     []float32

	// Albedo is an RGBA image (AlbedoSize x AlbedoSize, sRGB bytes).
	Albedo []byte
	// WaterMap is an RGBA image (WaterMapSize x WaterMapSize): R = depth 0..1,
	// G = shore/foam 0..1, B = flow mask 0..1, A = 255.
	WaterMap []byte

	Trees  []Tree
	Rocks  []Rock
	Bushes []Bush
	Tufts  []Tuft
	Paths  []Path
	Fields []Field

	Stats Stats
}

const (
	gridCount = GridResolution + 1
	cellSize  = WorldSize / GridResolution
)

func gridIndex(ix, iz int) int { return iz*gridCount + ix }

// HeightAt samples the height grid bilinearly at world coordinates.
func (m *Map) HeightAt(x, z float32) float32 {
	fx := (x + WorldHalf) / cellSize
	fz := (z + WorldHalf) / cellSize
	if fx < 0 {
		fx = 0
	}
	if fz < 0 {
		fz = 0
	}
	if fx > GridResolution {
		fx = GridResolution
	}
	if fz > GridResolution {
		fz = GridResolution
	}
	ix := int(fx)
	iz := int(fz)
	if ix >= GridResolution {
		ix = GridResolution - 1
	}
	if iz >= GridResolution {
		iz = GridResolution - 1
	}
	tx := fx - float32(ix)
	tz := fz - float32(iz)
	i00 := gridIndex(ix, iz)
	i10 := i00 + 1
	i01 := i00 + gridCount
	i11 := i01 + 1
	a := lerp(m.Heights[i00], m.Heights[i10], tx)
	b := lerp(m.Heights[i01], m.Heights[i11], tx)
	return lerp(a, b, tz)
}

// SampleGrid bilinearly samples a grid field at world coordinates.
func (m *Map) SampleGrid(g []float32, x, z float32) float32 {
	fx := (x + WorldHalf) / cellSize
	fz := (z + WorldHalf) / cellSize
	if fx < 0 {
		fx = 0
	}
	if fz < 0 {
		fz = 0
	}
	if fx > GridResolution {
		fx = GridResolution
	}
	if fz > GridResolution {
		fz = GridResolution
	}
	ix := int(fx)
	iz := int(fz)
	if ix >= GridResolution {
		ix = GridResolution - 1
	}
	if iz >= GridResolution {
		iz = GridResolution - 1
	}
	tx := fx - float32(ix)
	tz := fz - float32(iz)
	i00 := gridIndex(ix, iz)
	a := lerp(g[i00], g[i00+1], tx)
	b := lerp(g[i00+gridCount], g[i00+gridCount+1], tx)
	return lerp(a, b, tz)
}

// NormalAt returns a smooth surface normal from the height grid gradient.
func (m *Map) NormalAt(x, z float32) Vec3 {
	const e = cellSize * 0.5
	hx1 := m.HeightAt(x+e, z)
	hx0 := m.HeightAt(x-e, z)
	hz1 := m.HeightAt(x, z+e)
	hz0 := m.HeightAt(x, z-e)
	nx := -(hx1 - hx0) / (2 * e)
	nz := -(hz1 - hz0) / (2 * e)
	ny := float32(1)
	inv := 1 / float32(math.Sqrt(float64(nx*nx+ny*ny+nz*nz)))
	return Vec3{X: nx * inv, Y: ny * inv, Z: nz * inv}
}

// Generate builds a complete map from params. The same normalized params
// always produce byte-identical output (apart from Stats.Duration).
func Generate(params Params) *Map {
	start := time.Now()
	p := params.Normalize()
	m := &Map{Params: p, WaterY: p.WaterWorldY()}

	// Structural random choices come from their own stream so tweaking one
	// slider doesn't reshuffle unrelated features.
	structRNG := newRNG(p.Seed ^ 0x51ed2701b2a9d3c1)

	// Lake sits somewhere on the valley floor, with a winding outflow stream
	// running toward the nearest rim.
	valleyScale := p.ValleySize
	ang := structRNG.rangeFloat(0, 2*math.Pi)
	// The lake keeps a roughly fixed world size (~10-15 m radius) as the map
	// grows, so it stays a feature inside the valley instead of swallowing it.
	lakeR := structRNG.rangeFloat(0.055, 0.085) * float32(math.Sqrt(float64(valleyScale)))
	lakeDist := structRNG.rangeFloat(0.05, 0.18) * valleyScale
	lake := Vec2{X: float32(math.Cos(float64(ang))) * lakeDist, Z: float32(math.Sin(float64(ang))) * lakeDist}
	streamAngle := ang + structRNG.rangeFloat(0.7, 1.8)
	streamDir := Vec2{X: float32(math.Cos(float64(streamAngle))), Z: float32(math.Sin(float64(streamAngle)))}

	m.Paths = buildPaths(p, structRNG)
	m.generateHeights(structRNG, lake, lakeR, streamDir)
	m.generateFields(p, structRNG)
	m.placeProps(p, structRNG, lake, lakeR)
	m.renderAlbedo(p, lake, lakeR)
	m.renderWaterMap()
	m.computeStats(start)
	return m
}

func (m *Map) generateHeights(r rng, lake Vec2, lakeR float32, streamDir Vec2) {
	p := m.Params
	seed := p.Seed
	n := GridResolution
	g := gridCount
	m.Heights = make([]float32, g*g)
	m.Moisture = make([]float32, g*g)
	m.Forest = make([]float32, g*g)
	m.Rim = make([]float32, g*g)
	m.Lake = make([]float32, g*g)
	m.Slope = make([]float32, g*g)

	inner := clampRange(0.44*p.ValleySize, 0.24, 0.62)
	waterY := m.WaterY
	lakeLen := float32(math.Sqrt(float64(lake.X*lake.X + lake.Z*lake.Z)))

	for iz := 0; iz < g; iz++ {
		v := float32(iz)/float32(n)*2 - 1
		for ix := 0; ix < g; ix++ {
			u := float32(ix)/float32(n)*2 - 1
			i := gridIndex(ix, iz)

			// Combined square/radial metric: 0 at the center, about 0.9 at the
			// middle of each border and 1 at the corners.
			radial := float32(math.Sqrt(float64(u*u+v*v))) / 1.41421356
			square := max32(abs32(u), abs32(v))
			metric := 0.65*square + 0.35*radial

			// Warp the rim line so the valley outline is organic rather than a
			// perfect circle/rhombus.
			warp := (fbm(u*1.9+11.3, v*1.9+3.7, seed^0xa11, 3) - 0.5) * 0.24
			warp += (fbm(u*4.1+2.1, v*4.1+9.2, seed^0xb22, 2) - 0.5) * 0.07
			metric = clamp01(metric + warp*(0.35+0.65*metric))

			rim := smoothstep(inner, 0.74, metric)
			rim = float32(math.Pow(float64(rim), 1.10))

			// Gentle rolling valley floor.
			floor := 1.25 +
				0.75*(fbm(u*2.2+5.1, v*2.2+7.9, seed^0xc33, 4)-0.5)*2 +
				0.28*(fbm(u*5.6+1.4, v*5.6+3.3, seed^0xd44, 3)-0.5)*2
			floor = max32(floor, 0.55)

			// Mountain wall with ridges and gullies.
			ridge := ridgedFbm(u*2.9+3.3, v*2.9+8.1, seed^0xe55, 4)
			detail := fbm(u*6.2+7.7, v*6.2+1.2, seed^0xf66, 3)
			peak := 0.48 + 0.58*ridge + 0.22*(detail-0.5)
			peak = clampRange(peak, 0.32, 1.15)
			edgeBoost := smoothstep(0.82, 1.0, metric) * 0.14
			h := floor + rim*p.MountainHeight*(peak+edgeBoost) + rim*rim*1.2

			// Lake basin: a smooth bowl carved down to waterY - depth.
			dx := (u - lake.X) / lakeR
			dz := (v - lake.Z) / lakeR
			dl := float32(math.Sqrt(float64(dx*dx + dz*dz)))
			lakeMask := 1 - smoothstep(0.45, 1.05, dl)
			if lakeMask > 0 {
				bed := waterY - (0.35 + 0.95*(1-clamp01(dl*dl)))
				h = lerp(h, min32(h, bed), lakeMask)
			}
			m.Lake[i] = lakeMask

			// Outflow stream from the lake toward the rim: a narrow meandering
			// channel only carved where the valley floor is still low.
			if rim < 0.42 && lakeLen > 1e-4 {
				worldX := u * WorldHalf
				worldZ := v * WorldHalf
				lx := lake.X * WorldHalf
				lz := lake.Z * WorldHalf
				px := worldX - lx
				pz := worldZ - lz
				along := px*streamDir.X + pz*streamDir.Z
				if along > 0 {
					perp := px*streamDir.Z - pz*streamDir.X
					// Bend the channel gently so it looks like a stream, not a canal.
					wave := float32(math.Sin(float64(along)*0.09+float64(p.Seed%17))) * 3.0
					perp -= wave * smoothstep(0, 14, along)
					d := abs32(perp)
					streamMask := 1 - smoothstep(1.1, 3.2, d)
					if streamMask > 0 {
						bed := waterY - 0.72
						h = lerp(h, min32(h, bed), streamMask*0.98)
					}
				}
			}

			m.Heights[i] = h
			m.Rim[i] = rim

			// Moisture: noise, lake proximity, valley floor and altitude.
			m0 := fbm(u*1.55+3.2, v*1.55+7.1, seed^0x1234, 4)
			dlWorld := dl * lakeR * WorldHalf
			lakeBoost := 1 / (1 + (dlWorld/12)*(dlWorld/12))
			alt := clamp01((h - 3) / max32(p.MountainHeight*0.6, 1))
			moist := 0.22 + 0.58*m0 + 0.28*lakeBoost + 0.18*(1-rim) - 0.24*alt
			moist = clamp01(moist)
			m.Moisture[i] = moist

			// Forest potential: clustered patches that like moisture and the
			// lower slopes, thinning out above the treeline.
			f0 := fbm(u*2.5+11.4, v*2.5+4.3, seed^0x5678, 4)
			f1 := fbm(u*5.1+1.7, v*5.1+8.9, seed^0x9abc, 3)
			forest := 0.58*f0 + 0.42*f1
			forest = forest*0.75 + 0.25*moist
			forest -= 0.35 * smoothstep(0.55, 0.95, rim)
			m.Forest[i] = clamp01(forest)
		}
	}

	// Slope from central differences (clamped at borders).
	for iz := 0; iz < g; iz++ {
		for ix := 0; ix < g; ix++ {
			ixm := max(ix-1, 0)
			ixp := min(ix+1, n)
			izm := max(iz-1, 0)
			izp := min(iz+1, n)
			dx := (m.Heights[gridIndex(ixp, iz)] - m.Heights[gridIndex(ixm, iz)]) / (float32(ixp-ixm) * cellSize)
			dz := (m.Heights[gridIndex(ix, izp)] - m.Heights[gridIndex(ix, izm)]) / (float32(izp-izm) * cellSize)
			m.Slope[gridIndex(ix, iz)] = float32(math.Sqrt(float64(dx*dx + dz*dz)))
		}
	}
	_ = r
}

// buildPaths creates two meandering dirt trails across the valley floor.
func buildPaths(p Params, r rng) []Path {
	seed := p.Seed
	var paths []Path
	scale := clampRange(p.ValleySize, 0.75, 1.15)

	// Trail 1: west-to-east with rolling curves, offset north or south.
	baseZ := r.rangeFloat(-0.16, 0.16) * WorldHalf
	phase := r.rangeFloat(0, 6.28)
	pts1 := make([]Vec2, 0, 17)
	for i := 0; i <= 16; i++ {
		t := float32(i) / 16
		x := lerp(-0.62*WorldHalf*scale, 0.62*WorldHalf*scale, t)
		u := x / WorldHalf
		curvy := float32(math.Sin(float64(t*8.5+phase)))*5.5 + (fbm(u*2.4+6.2, 1.7, seed^0x77aa, 3)-0.5)*18
		z := baseZ + curvy
		z = clampRange(z, -0.46*WorldHalf*scale, 0.46*WorldHalf*scale)
		pts1 = append(pts1, Vec2{X: x, Z: z})
	}
	paths = append(paths, Path{Points: pts1, Width: 1.25})

	// Trail 2: a diagonal branch crossing the first near the middle.
	dir := r.rangeFloat(0, 1)
	startSide := float32(1)
	if dir < 0.5 {
		startSide = -1
	}
	phase2 := r.rangeFloat(0, 6.28)
	pts2 := make([]Vec2, 0, 13)
	for i := 0; i <= 12; i++ {
		t := float32(i) / 12
		x := lerp(-0.46*WorldHalf*scale*startSide, 0.46*WorldHalf*scale*startSide, t)
		u := x / WorldHalf
		z := lerp(-0.40*WorldHalf*scale, 0.40*WorldHalf*scale, t) + float32(math.Sin(float64(t*6.5+phase2)))*4.0 + (fbm(u*2.8+3.1, t*3.0+2.2, seed^0x88bb, 3)-0.5)*14
		z = clampRange(z, -0.46*WorldHalf*scale, 0.46*WorldHalf*scale)
		pts2 = append(pts2, Vec2{X: x, Z: z})
	}
	paths = append(paths, Path{Points: pts2, Width: 1.05})
	return paths
}

// PathDistance returns the distance in world units to the nearest trail center.
func (m *Map) PathDistance(x, z float32) float32 {
	best := float32(1e9)
	for _, path := range m.Paths {
		for i := 0; i+1 < len(path.Points); i++ {
			d := pointSegmentDistance(x, z, path.Points[i].X, path.Points[i].Z, path.Points[i+1].X, path.Points[i+1].Z)
			if d < best {
				best = d
			}
		}
	}
	return best
}

func pointSegmentDistance(px, pz, ax, az, bx, bz float32) float32 {
	vx := bx - ax
	vz := bz - az
	wx := px - ax
	wz := pz - az
	denom := vx*vx + vz*vz
	t := float32(0)
	if denom > 1e-8 {
		t = clamp01((wx*vx + wz*vz) / denom)
	}
	dx := px - (ax + vx*t)
	dz := pz - (az + vz*t)
	return float32(math.Sqrt(float64(dx*dx + dz*dz)))
}

// generateFields scatters rectangular crop patches across flat valley floor.
func (m *Map) generateFields(p Params, r rng) {
	scale := p.ValleySize
	tryLimit := 2600
	for tries := 0; tries < tryLimit && len(m.Fields) < 22; tries++ {
		ang := r.rangeFloat(0, 2*math.Pi)
		rad := r.rangeFloat(0.05, 0.40) * scale
		cx := float32(math.Cos(float64(ang))) * rad * WorldHalf
		cz := float32(math.Sin(float64(ang))) * rad * WorldHalf
		halfW := r.rangeFloat(3.0, 6.0) * clampRange(scale, 0.8, 1.15)
		halfH := r.rangeFloat(2.6, 5.0) * clampRange(scale, 0.8, 1.15)
		rot := r.rangeFloat(-0.55, 0.55)
		if r.intn(3) == 0 {
			rot += math.Pi / 2
		}
		// Validate corners: above water, gentle slope, not in the lake, inside valley.
		ok := true
		for _, c := range [][2]float32{{-halfW, -halfH}, {halfW, -halfH}, {halfW, halfH}, {-halfW, halfH}, {0, 0}} {
			x := cx + c[0]*float32(math.Cos(float64(rot))) - c[1]*float32(math.Sin(float64(rot)))
			z := cz + c[0]*float32(math.Sin(float64(rot))) + c[1]*float32(math.Cos(float64(rot)))
			h := m.HeightAt(x, z)
			if h < m.WaterY+0.22 || m.SampleGrid(m.Slope, x, z) > 1.05 || m.SampleGrid(m.Rim, x, z) > 0.34 || m.SampleGrid(m.Lake, x, z) > 0.06 {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		// Do not overlap existing fields.
		for _, f := range m.Fields {
			dx := f.Center.X - cx
			dz := f.Center.Z - cz
			if float32(math.Sqrt(float64(dx*dx+dz*dz))) < (halfW+halfH)*0.40 {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		kind := 0
		switch r.intn(5) {
		case 0, 1:
			kind = 0 // wheat
		case 2, 3:
			kind = 1 // green crop
		default:
			kind = 2 // fallow
		}
		m.Fields = append(m.Fields, Field{
			Center: Vec2{X: cx, Z: cz},
			HalfW:  halfW,
			HalfH:  halfH,
			Rot:    rot,
			Kind:   kind,
			Seed:   r.nextUint64(),
		})
	}
}

// FieldAt returns the field containing (x,z) with the given margin (world units),
// or nil when the point is outside every field.
func (m *Map) FieldAt(x, z, margin float32) *Field {
	for i := range m.Fields {
		f := &m.Fields[i]
		dx := x - f.Center.X
		dz := z - f.Center.Z
		c := float32(math.Cos(float64(f.Rot)))
		s := float32(math.Sin(float64(f.Rot)))
		lx := dx*c + dz*s
		lz := -dx*s + dz*c
		if abs32(lx) <= f.HalfW+margin && abs32(lz) <= f.HalfH+margin {
			return f
		}
	}
	return nil
}

// seasonWeights returns probabilities of green / golden / orange-red foliage.
func seasonWeights(season int) (green, gold, red float32) {
	switch season {
	case SeasonSummer:
		return 0.95, 0.04, 0.01
	case SeasonLate:
		return 0.50, 0.34, 0.16
	default:
		return 0.76, 0.18, 0.06
	}
}

func pickBroadleafColor(r *rng, season int, moist float32) [3]float32 {
	green, gold, _ := seasonWeights(season)
	x := r.float()
	switch {
	case x < green:
		return pickRGB(r, [][3]float32{
			{0.345, 0.553, 0.239}, // #588d3d
			{0.392, 0.596, 0.259}, // #649842
			{0.443, 0.643, 0.290}, // #71a44a
			{0.502, 0.694, 0.322}, // #80b152
			{0.557, 0.737, 0.353}, // #8ebc5a
			{0.620, 0.765, 0.384}, // #9ec362
		}, moist)
	case x < green+gold:
		return pickRGB(r, [][3]float32{
			{0.851, 0.722, 0.259}, // #d9b842
			{0.886, 0.769, 0.318}, // #e2c451
			{0.808, 0.647, 0.243}, // #cea53e
			{0.765, 0.584, 0.231}, // #c3953b
			{0.902, 0.808, 0.369}, // #e6ce5e
		}, 0.5)
	default:
		return pickRGB(r, [][3]float32{
			{0.812, 0.490, 0.220}, // #cf7d38
			{0.765, 0.430, 0.204}, // #c36e34
			{0.702, 0.369, 0.196}, // #b35e32
			{0.839, 0.573, 0.259}, // #d69242
			{0.663, 0.345, 0.200}, // #a95833
		}, 0.5)
	}
}

func pickConiferColor(r *rng) [3]float32 {
	return pickRGB(r, [][3]float32{
		{0.286, 0.525, 0.420}, // #49866b
		{0.247, 0.467, 0.384}, // #3f7762
		{0.341, 0.580, 0.459}, // #579475
		{0.224, 0.431, 0.361}, // #396e5c
		{0.373, 0.608, 0.475}, // #5f9b79
	}, 0.5)
}

func pickRGB(r *rng, palette [][3]float32, _ float32) [3]float32 {
	c := palette[r.intn(len(palette))]
	jitter := r.rangeFloat(-0.045, 0.045)
	return [3]float32{clamp01(c[0] + jitter), clamp01(c[1] + jitter), clamp01(c[2] + jitter)}
}

// placeProps scatters trees, rocks, bushes and grass tufts.
func (m *Map) placeProps(p Params, r rng, lake Vec2, lakeR float32) {
	seed := p.Seed
	waterY := m.WaterY
	treeline := waterY + p.MountainHeight*0.52

	// Broadleaf trees: jittered grid with forest-mask probability.
	{
		step := float32(1.35) / max32(p.ForestDensity, 0.35)
		if step < 0.85 {
			step = 0.85
		}
		half := float32(WorldHalf * 0.93)
		count := int(2 * half / step)
		for gz := 0; gz <= count; gz++ {
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.08, 0.92))*step
				z := -half + (float32(gz)+r.rangeFloat(0.08, 0.92))*step
				if len(m.Trees) >= MaxTreeChecks {
					break
				}
				h := m.HeightAt(x, z)
				if h < waterY+0.45 || h > treeline {
					continue
				}
				slope := m.SampleGrid(m.Slope, x, z)
				if slope > 0.95 {
					continue
				}
				rim := m.SampleGrid(m.Rim, x, z)
				if rim > 0.58 {
					continue
				}
				forest := m.SampleGrid(m.Forest, x, z)
				moist := m.SampleGrid(m.Moisture, x, z)
				// Dense wooded patches with clearings; forests prefer the valley
				// floor and lower slopes.
				cluster := smoothstep(0.32, 0.60, forest+0.12*(moist-0.5))
				prob := (0.28 + 0.72*cluster) * (0.55 + 0.30*moist)
				// Keep the valley floor slightly more open than the slopes, but
				// still scatter groves across the meadows.
				open := smoothstep(0.015, 0.30, rim)
				prob *= 0.60 + 0.40*open
				prob *= clampRange(p.ForestDensity, 0.2, 1.6)
				if !r.chance(prob * 0.88) {
					continue
				}
				if m.PathDistance(x, z) < 1.15 {
					continue
				}
				if m.FieldAt(x, z, 1.0) != nil {
					continue
				}
				t := Tree{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: r.rangeFloat(0.76, 1.28),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Kind:  TreeBroadleaf,
				}
				// Pines mix into the outer woods and cluster along the lower
				// slopes instead of only appearing on the high rim.
				coniferChance := float32(0.05) + 0.30*clamp01((rim-0.12)/0.46)
				if rim > 0.12 && r.chance(coniferChance) {
					t.Kind = TreeConifer
					t.Scale = r.rangeFloat(0.88, 1.34)
					t.Color = pickConiferColor(&r)
				} else {
					t.Color = pickBroadleafColor(&r, p.Season, moist)
				}
				m.Trees = append(m.Trees, t)
			}
		}
	}

	// Conifers on the mountain foothills and cooler slopes.
	{
		step := float32(1.65) / max32(p.ForestDensity, 0.4)
		if step < 1.05 {
			step = 1.05
		}
		half := float32(WorldHalf * 0.97)
		count := int(2 * half / step)
		for gz := 0; gz <= count; gz++ {
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.1, 0.9))*step
				z := -half + (float32(gz)+r.rangeFloat(0.1, 0.9))*step
				h := m.HeightAt(x, z)
				if h < waterY+1.8 || h > treeline+2.6 {
					continue
				}
				slope := m.SampleGrid(m.Slope, x, z)
				if slope > 1.35 {
					continue
				}
				rim := m.SampleGrid(m.Rim, x, z)
				if rim < 0.24 || rim > 0.82 {
					continue
				}
				forest := m.SampleGrid(m.Forest, x, z)
				prob := (0.32 + 0.55*forest) * clampRange(p.ForestDensity, 0.2, 1.6) * 0.60
				if !r.chance(prob) {
					continue
				}
				if m.PathDistance(x, z) < 1.0 || m.FieldAt(x, z, 1.0) != nil {
					continue
				}
				m.Trees = append(m.Trees, Tree{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: r.rangeFloat(0.88, 1.36),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Kind:  TreeConifer,
					Color: pickConiferColor(&r),
				})
			}
		}
	}

	// Bushes: low shrubs along forest edges and meadows.
	{
		step := float32(1.75)
		half := float32(WorldHalf * 0.9)
		count := int(2 * half / step)
		for gz := 0; gz <= count; gz++ {
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.1, 0.9))*step
				z := -half + (float32(gz)+r.rangeFloat(0.1, 0.9))*step
				if len(m.Bushes) >= 1800 {
					break
				}
				h := m.HeightAt(x, z)
				if h < waterY+0.35 || h > treeline {
					continue
				}
				slope := m.SampleGrid(m.Slope, x, z)
				if slope > 0.7 {
					continue
				}
				rim := m.SampleGrid(m.Rim, x, z)
				if rim > 0.5 {
					continue
				}
				if m.PathDistance(x, z) < 0.8 {
					continue
				}
				if f := m.FieldAt(x, z, 0.2); f != nil {
					continue
				}
				forest := m.SampleGrid(m.Forest, x, z)
				prob := (0.04 + 0.36*forest) * clampRange(p.ForestDensity, 0.2, 1.6)
				if !r.chance(prob) {
					continue
				}
				color := pickBroadleafColor(&r, p.Season, m.SampleGrid(m.Moisture, x, z))
				m.Bushes = append(m.Bushes, Bush{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: r.rangeFloat(0.65, 1.15),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Color: color,
				})
			}
		}
	}

	// Grass tufts and small wildflowers across the meadows.
	{
		step := float32(0.95)
		half := float32(WorldHalf * 0.88)
		count := int(2 * half / step)
		for gz := 0; gz <= count; gz++ {
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.1, 0.9))*step
				z := -half + (float32(gz)+r.rangeFloat(0.1, 0.9))*step
				if len(m.Tufts) >= 9000 {
					break
				}
				h := m.HeightAt(x, z)
				if h < waterY+0.3 || h > waterY+5.2 {
					continue
				}
				slope := m.SampleGrid(m.Slope, x, z)
				if slope > 0.55 {
					continue
				}
				rim := m.SampleGrid(m.Rim, x, z)
				if rim > 0.42 {
					continue
				}
				if m.PathDistance(x, z) < 0.75 {
					continue
				}
				if m.FieldAt(x, z, 0.0) != nil {
					continue
				}
				if !r.chance(0.34) {
					continue
				}
				color := pickRGB(&r, [][3]float32{
					{0.529, 0.706, 0.310},
					{0.616, 0.765, 0.380},
					{0.706, 0.808, 0.408},
					{0.478, 0.651, 0.294},
					{0.749, 0.788, 0.412},
				}, 0.5)
				kind := uint8(0)
				scale := r.rangeFloat(0.58, 1.18)
				if r.chance(0.055) {
					kind = 1
					scale = r.rangeFloat(0.82, 1.30)
					color = pickRGB(&r, [][3]float32{
						{0.969, 0.918, 0.612}, // pale yellow
						{0.980, 0.965, 0.886}, // cream white
						{0.941, 0.776, 0.322}, // golden
						{0.918, 0.620, 0.690}, // soft pink
						{0.886, 0.420, 0.369}, // coral red
						{0.455, 0.596, 0.851}, // cornflower blue
					}, 0.5)
				} else if r.chance(0.060) {
					kind = 2
					scale = r.rangeFloat(0.85, 1.38)
					color = pickRGB(&r, [][3]float32{
						{0.824, 0.741, 0.361}, // straw gold
						{0.906, 0.824, 0.420}, // bright grain
						{0.753, 0.671, 0.322}, // dry ochre
						{0.863, 0.796, 0.459}, // pale wheat
					}, 0.5)
				}
				m.Tufts = append(m.Tufts, Tuft{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: scale,
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Kind:  kind,
					Color: color,
				})
			}
		}
	}

	// Rocks: mostly along the mountain rim and steep rock faces, with a few
	// boulders scattered on the valley floor.
	{
		step := float32(2.15)
		half := float32(WorldHalf * 0.97)
		count := int(2 * half / step)
		for gz := 0; gz <= count; gz++ {
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.08, 0.92))*step
				z := -half + (float32(gz)+r.rangeFloat(0.08, 0.92))*step
				if len(m.Rocks) >= 700 {
					break
				}
				h := m.HeightAt(x, z)
				if h < waterY+0.35 {
					continue
				}
				slope := m.SampleGrid(m.Slope, x, z)
				rim := m.SampleGrid(m.Rim, x, z)
				prob := float32(0)
				switch {
				case rim > 0.55:
					prob = 0.16
				case slope > 0.9:
					prob = 0.17
				case rim > 0.3:
					prob = 0.075
				case rim < 0.3 && slope < 0.25:
					prob = 0.022
				}
				if !r.chance(prob) {
					continue
				}
				if m.PathDistance(x, z) < 1.0 || m.FieldAt(x, z, 0.4) != nil {
					continue
				}
				if h < waterY+0.8 && slope > 0.35 {
					continue
				}
				gray := r.rangeFloat(0.80, 0.94)
				warm := r.rangeFloat(-0.022, 0.030)
				m.Rocks = append(m.Rocks, Rock{
					Pos:     Vec3{X: x, Y: h, Z: z},
					Scale:   r.rangeFloat(0.42, 1.42),
					RotY:    r.rangeFloat(0, 2*math.Pi),
					Variant: uint8(r.intn(4)),
					Color:   [3]float32{clamp01(gray + warm), clamp01(gray + warm*0.35), clamp01(gray - 0.025)},
				})
			}
		}
	}

	_ = seed
	_ = lake
	_ = lakeR
}

func (m *Map) computeStats(start time.Time) {
	s := Stats{Duration: time.Since(start), Fields: len(m.Fields)}
	s.Trees = len(m.Trees)
	for _, t := range m.Trees {
		if t.Kind == TreeConifer {
			s.Conifer++
		} else {
			s.Broadleaf++
		}
	}
	s.Rocks = len(m.Rocks)
	s.Bushes = len(m.Bushes)
	s.Tufts = len(m.Tufts)

	g := gridCount
	water, meadow, forest := 0, 0, 0
	s.MinHeight = float32(math.MaxFloat32)
	s.MaxHeight = float32(-math.MaxFloat32)
	for iz := 0; iz < g; iz++ {
		for ix := 0; ix < g; ix++ {
			i := gridIndex(ix, iz)
			h := m.Heights[i]
			if h < s.MinHeight {
				s.MinHeight = h
			}
			if h > s.MaxHeight {
				s.MaxHeight = h
			}
			if h < m.WaterY {
				water++
				continue
			}
			rim := m.Rim[i]
			if rim > 0.5 {
				continue
			}
			if m.Forest[i] > 0.52 && m.Moisture[i] > 0.42 {
				forest++
			} else {
				meadow++
			}
		}
	}
	total := float32(g * g)
	s.WaterFraction = float32(water) / total
	s.MeadowFraction = float32(meadow) / total
	s.ForestFraction = float32(forest) / total
	// Peak height is the highest rim sample (away from the outer border).
	peak := float32(0)
	for iz := 8; iz < g-8; iz++ {
		for ix := 8; ix < g-8; ix++ {
			i := gridIndex(ix, iz)
			if m.Rim[i] > 0.75 && m.Heights[i] > peak {
				peak = m.Heights[i]
			}
		}
	}
	s.PeakHeight = peak
	m.Stats = s
}
