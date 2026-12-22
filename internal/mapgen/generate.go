package mapgen

import (
	"math"
	"runtime"
	"sync"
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

// Field is a crop patch painted onto flat valley floor. Natural fields are
// rotated rectangles; player-drawn farms set Poly to an irregular fence loop.
type Field struct {
	Center Vec2
	HalfW  float32
	HalfH  float32
	Rot    float32 // radians
	Kind   int     // 0 wheat, 1 crop, 2 fallow
	Seed   uint64
	Poly   []Vec2 // optional irregular boundary; nil for generated rectangles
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
	Buildings      int
	WaterFraction  float32
	MeadowFraction float32
	ForestFraction float32
	MinHeight      float32
	MaxHeight      float32
	PeakHeight     float32
	Duration       time.Duration
}

// Map is the complete generated map: height grid, derived fields, painted
// textures, and placed props. Generated layers and slices are treated as
// immutable by callers; Buildings is the one overlay slice appended
// incrementally by PlaceBuilding while the map is live.
type Map struct {
	Params       Params
	WaterY       float32   // lake datum
	WaterSurface []float32 // local water level at each height vertex
	River        River
	Passes       []Pass

	// Grids have (GridResolution+1)^2 samples, row-major over Z then X.
	Heights      []float32
	Slope        []float32 // gradient magnitude (rise/run)
	Moisture     []float32
	Forest       []float32
	Rim          []float32
	Lake         []float32
	bankDistance []float32 // unsigned distance to nearest waterline, in meters

	// Albedo stores sRGB paint in RGB, and the linear meadow-detail mask in A.
	Albedo []byte
	// WaterMap is an RGBA image (WaterMapSize x WaterMapSize): R = depth 0..1,
	// G = shore proximity, B = lake mask, A = 255.
	WaterMap []byte
	// Actual texture dimensions. Zero on hand-built test maps falls back to
	// AlbedoSize / WaterMapSize; preview generations store smaller textures.
	AlbedoRes   int
	WaterMapRes int
	// Per-tile input signatures used for incremental albedo repainting.
	AlbedoTileSigs [AlbedoTileGrid * AlbedoTileGrid]uint64
	// Number of albedo tiles copied from the base map instead of repainted.
	AlbedoReusedTiles int

	// cancelled is an optional cooperative cancellation probe used by
	// background interactive generation. It is never part of the output.
	cancelled func() bool
	// propRNG is the main RNG state at the start of placeProps. Re-running
	// properties alone (forest-density changes) starts from this snapshot.
	propRNG rng

	Trees     []Tree
	Rocks     []Rock
	Bushes    []Bush
	Tufts     []Tuft
	Paths     []Path
	Fields    []Field
	Buildings []Building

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

// Detail selects the output texture resolution. Interactive previews use
// smaller albedo/water textures while keeping identical terrain and prop
// placement, so the final full-quality result can replace them in place.
type Detail uint8

const (
	DetailFull Detail = iota
	DetailPreview
)

func (d Detail) albedoSize() int {
	if d == DetailPreview {
		return PreviewAlbedoSize
	}
	return AlbedoSize
}

func (d Detail) waterMapSize() int {
	if d == DetailPreview {
		return PreviewWaterMapSize
	}
	return WaterMapSize
}

func (m *Map) aborted() bool {
	return m.cancelled != nil && m.cancelled()
}

// AlbedoResolution returns the actual albedo texture edge length.
func (m *Map) AlbedoResolution() int {
	if m.AlbedoRes <= 0 {
		return AlbedoSize
	}
	return m.AlbedoRes
}

// WaterMapResolution returns the actual water-map texture edge length.
func (m *Map) WaterMapResolution() int {
	if m.WaterMapRes <= 0 {
		return WaterMapSize
	}
	return m.WaterMapRes
}

// Generate builds a complete full-quality map from params.
func Generate(params Params) *Map {
	m, _ := GenerateCancelable(params, DetailFull, nil)
	return m
}

// GeneratePreview builds the same terrain and props as Generate but paints the
// albedo and water textures at preview resolution for low-latency updates.
func GeneratePreview(params Params) *Map {
	m, _ := GenerateCancelable(params, DetailPreview, nil)
	return m
}

// GenerateCancelable is Generate with a cooperative cancellation probe. It
// returns (nil, false) when cancelled returns true before completion so a
// background worker can abandon superseded slider requests quickly.
func GenerateCancelable(params Params, detail Detail, cancelled func() bool) (*Map, bool) {
	return generate(params, detail, cancelled, nil, nil)
}

// GenerateFromBase is GenerateFromBaseStream without tile streaming.
func GenerateFromBase(base *Map, params Params, detail Detail, cancelled func() bool) (*Map, bool) {
	return generateFromBase(base, params, detail, cancelled, nil)
}

// GenerateFromBaseStream produces the requested map while reusing immutable
// layers/tiles of base when possible. When a new albedo is painted, onTile is
// called as each independently rendered tile finishes so the caller can stream
// finished tiles to the GPU before the whole map is complete. onTile may be
// called concurrently from multiple tile worker goroutines; it must be safe for
// concurrent use (such as writing to a channel).
func GenerateFromBaseStream(base *Map, params Params, detail Detail, cancelled func() bool, onTile func(AlbedoTileUpdate)) (*Map, bool) {
	return generateFromBase(base, params, detail, cancelled, onTile)
}

func generateFromBase(base *Map, params Params, detail Detail, cancelled func() bool, onTile func(AlbedoTileUpdate)) (*Map, bool) {
	p := params.Normalize()
	if base == nil {
		return generate(p, detail, cancelled, nil, onTile)
	}
	baseGeom := base.Params.GeometryKey()
	if baseGeom != p.GeometryKey() || base.Params.Season != p.Season {
		return generate(p, detail, cancelled, base, onTile)
	}
	sameRes := base.AlbedoResolution() == detail.albedoSize() && base.WaterMapResolution() == detail.waterMapSize()
	if base.Params == p {
		if sameRes {
			return base, true
		}
		return generate(p, detail, cancelled, base, onTile)
	}
	// Geometry and season match, so only ForestDensity differs. Terrain,
	// fields, ground cover and textures are all identical; re-run props only.
	if detail == DetailPreview || sameRes {
		start := time.Now()
		m := *base
		m.Params = p
		m.cancelled = cancelled
		m.Trees = nil
		m.Bushes = nil
		m.Rocks = nil
		m.Tufts = nil
		m.Buildings = nil
		m.Stats = Stats{}
		m.applyBuildingSites(p.Sites)
		m.placeProps(p, base.propRNG)
		if m.aborted() {
			return nil, false
		}
		m.computeStats(start)
		return &m, true
	}
	return generate(p, detail, cancelled, base, onTile)
}

// generate is the single deterministic implementation behind Generate and
// GeneratePreview. The same normalized params always produce identical output
// (apart from Stats.Duration, and apart from incremental tile reuse which
// produces the same pixels as a fresh paint).
func generate(params Params, detail Detail, cancelled func() bool, base *Map, onTile func(AlbedoTileUpdate)) (*Map, bool) {
	start := time.Now()
	p := params.Normalize()
	m := &Map{
		Params:      p,
		WaterY:      p.WaterWorldY(),
		AlbedoRes:   detail.albedoSize(),
		WaterMapRes: detail.waterMapSize(),
		cancelled:   cancelled,
	}

	// Structural random choices come from their own stream so tweaking one
	// slider doesn't reshuffle unrelated features.
	structRNG := m.buildLandform()
	if m.aborted() {
		return nil, false
	}
	m.generateFields(p, structRNG)
	m.applySites()
	m.buildBankDistance()
	m.propRNG = structRNG
	m.placeProps(p, structRNG)
	if m.aborted() {
		return nil, false
	}
	m.computeAlbedoTileSigs(p)
	m.renderAlbedo(p, base, onTile)
	if m.aborted() {
		return nil, false
	}
	m.renderWaterMap()
	if m.aborted() {
		return nil, false
	}
	m.computeStats(start)
	return m, true
}

// Select the lake and its tributary before reserving mountain passes.
func (m *Map) buildLandform() rng {
	p := m.Params
	structRNG := newRNG(p.Seed ^ 0x51ed2701b2a9d3c1)
	valleyScale := p.ValleySize
	ang := structRNG.rangeFloat(0, 2*math.Pi)
	// One broad basin, elongated across the incoming stream. The level slider
	// moves this shoreline instead of flooding unrelated valley depressions.
	lakeR := structRNG.rangeFloat(0.134, 0.164) * float32(math.Sqrt(float64(valleyScale))) * (0.86 + 0.28*p.WaterLevel)
	lakeDist := structRNG.rangeFloat(0.05, 0.18) * valleyScale
	lake := Vec2{X: float32(math.Cos(float64(ang))) * lakeDist, Z: float32(math.Sin(float64(ang))) * lakeDist}
	streamAngle := ang + structRNG.rangeFloat(0.7, 1.8)
	streamDir := Vec2{X: float32(math.Cos(float64(streamAngle))), Z: float32(math.Sin(float64(streamAngle)))}

	m.Paths = buildPaths(p, structRNG)
	m.buildPasses(streamDir)
	m.generateHeights(lake, lakeR, streamDir)
	return structRNG
}

func (m *Map) generateHeights(lake Vec2, lakeR float32, streamDir Vec2) {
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

	waterY := m.WaterY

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
				for ix := 0; ix < g; ix++ {
					u := float32(ix)/float32(n)*2 - 1
					i := gridIndex(ix, iz)

					// Gentle rolling valley floor.
					floor := 1.25 +
						0.75*(fbm(u*2.2+5.1, v*2.2+7.9, seed^0xc33, 4)-0.5)*2 +
						0.28*(fbm(u*5.6+1.4, v*5.6+3.3, seed^0xd44, 3)-0.5)*2
					// Preserve relief in low meadows but keep them above the lake datum.
					// Only the basin and the channel may cut through this dry floor.
					floor = max(floor, waterY+0.20+0.24*(floor-0.55))
					h, rim := m.ridgeAt(u, v, floor)

					dx, dz := u-lake.X, v-lake.Z
					across := (dx*streamDir.Z - dz*streamDir.X) / lakeR
					along := (dx*streamDir.X + dz*streamDir.Z) / (lakeR * 0.77)
					bank := lakeRadiusRatio(across, along, seed)
					if bank < 1.22 {
						// A shallow shelf continues onto dry land before blending into the
						// hillside. The signed profile crosses the waterline only at 1.
						bed := waterY + clampRange((bank-1)*2.65, -1.35, 0.45)
						h = lerp(bed, h, smoothstep(1, 1.22, bank))
						m.Lake[i] = 1 - smoothstep(0.71, 1.10, bank)
					}

					m.Heights[i] = h
					m.Rim[i] = rim

					// Moisture: noise, lake proximity, valley floor and altitude.
					m0 := fbm(u*1.55+3.2, v*1.55+7.1, seed^0x1234, 4)
					shoreDist := max(0, bank-1) * lakeR * WorldHalf
					lakeBoost := 1 / (1 + (shoreDist/10)*(shoreDist/10))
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
		}(worker)
	}
	wg.Wait()
	if m.aborted() {
		return
	}

	m.carveRiver(lake, streamDir, lakeR*WorldHalf)

	// Slope from central differences (clamped at borders).
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for iz := worker; iz < g; iz += workers {
				if iz&15 == 0 && m.aborted() {
					return
				}
				ixm := 0
				ixp := 1
				for ix := 0; ix < g; ix++ {
					ixm = max(ix-1, 0)
					ixp = min(ix+1, n)
					izm := max(iz-1, 0)
					izp := min(iz+1, n)
					dx := (m.Heights[gridIndex(ixp, iz)] - m.Heights[gridIndex(ixm, iz)]) / (float32(ixp-ixm) * cellSize)
					dz := (m.Heights[gridIndex(ix, izp)] - m.Heights[gridIndex(ix, izm)]) / (float32(izp-izm) * cellSize)
					m.Slope[gridIndex(ix, iz)] = float32(math.Sqrt(float64(dx*dx + dz*dz)))
				}
			}
		}(worker)
	}
	wg.Wait()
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
		if tries&31 == 0 && m.aborted() {
			return
		}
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
			if h < m.WaterAt(x, z)+0.22 || m.SampleGrid(m.Slope, x, z) > 1.05 || m.SampleGrid(m.Rim, x, z) > 0.34 || m.SampleGrid(m.Lake, x, z) > 0.06 {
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
		if len(f.Poly) > 0 {
			if pointInPoly(x, z, f.Poly) {
				return f
			}
			if margin > 0 && polygonEdgeDistance(x, z, f.Poly) <= margin {
				return f
			}
			continue
		}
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

// placeProps scatters trees, rocks, bushes and grass tufts.
func (m *Map) placeProps(p Params, r rng) {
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
			if m.aborted() {
				return
			}
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.08, 0.92))*step
				z := -half + (float32(gz)+r.rangeFloat(0.08, 0.92))*step
				if len(m.Trees) >= MaxTreeChecks {
					break
				}
				h := m.HeightAt(x, z)
				if h < m.WaterAt(x, z)+0.14 || h > treeline || m.SampleGrid(m.bankDistance, x, z) < 1.3 {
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
				prob *= 0.53 + 0.47*open
				// Low-lying meadows stay open apart from occasional waterside trees.
				prob *= 0.24 + 0.76*smoothstep(0.28, 0.55, h-waterY)
				prob *= clampRange(p.ForestDensity, 0.2, 1.6)
				// Clearings alternate with groups of trees and younger saplings.
				grove := fbm(x*0.075, z*0.075, seed^0x958, 2)
				if !r.chance(prob * (0.07 + 1.12*smoothstep(0.31, 0.61, grove))) {
					continue
				}
				if m.PathDistance(x, z) < canopyClearance(x, z) {
					continue
				}
				if m.FieldAt(x, z, 1.0) != nil {
					continue
				}
				t := Tree{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: r.rangeFloat(0.65, 1.18) * (0.84 + 0.32*grove),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Kind:  TreeBroadleaf,
				}
				// Pines mix into the outer woods and cluster along the lower
				// slopes instead of only appearing on the high rim.
				stand := valueNoise(x*0.095, z*0.095, seed^0x297)
				coniferChance := 0.04 + 0.46*smoothstep(0.56, 0.87, stand) + 0.38*rim
				if r.chance(coniferChance) {
					t.Kind = TreeConifer
					t.Scale = r.rangeFloat(0.78, 1.21)
					t.Color = pickConiferColor(&r, p.Season)
				} else {
					t.Color = foliageColor(&r, p.Season, valueNoise(x*0.12, z*0.12, seed^0x927))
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
			if m.aborted() {
				return
			}
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.1, 0.9))*step
				z := -half + (float32(gz)+r.rangeFloat(0.1, 0.9))*step
				h := m.HeightAt(x, z)
				if h < m.WaterAt(x, z)+1.8 || h > treeline+2.6 || m.SampleGrid(m.bankDistance, x, z) < 2.3 {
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
				if m.PathDistance(x, z) < canopyClearance(x, z) || m.FieldAt(x, z, 1.0) != nil {
					continue
				}
				m.Trees = append(m.Trees, Tree{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: r.rangeFloat(0.88, 1.36),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Kind:  TreeConifer,
					Color: pickConiferColor(&r, p.Season),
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
			if m.aborted() {
				return
			}
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.1, 0.9))*step
				z := -half + (float32(gz)+r.rangeFloat(0.1, 0.9))*step
				h := m.HeightAt(x, z)
				if h < m.WaterAt(x, z)+0.10 || h > treeline || m.SampleGrid(m.bankDistance, x, z) < 1.0 {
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
				if m.PathDistance(x, z) < 0.8+1.1*smoothstep(68, 75, max(abs32(x), abs32(z))) {
					continue
				}
				if f := m.FieldAt(x, z, 0.2); f != nil {
					continue
				}
				forest := m.SampleGrid(m.Forest, x, z)
				thicket := smoothstep(0.34, 0.72, valueNoise(x*0.21, z*0.21, seed^0xb531))
				prob := (0.05 + 0.61*forest*thicket) * p.ForestDensity
				if !r.chance(prob) {
					continue
				}
				bushPalette := []uint32{0x77a934, 0x6d9f31, 0x98b93c, 0x82b540, 0x589637}
				switch p.Season {
				case SeasonEarlyWinter:
					bushPalette = []uint32{0x8a8763, 0x7c7a5a, 0x998a60, 0xa17c56, 0x6e7257}
				case SeasonDeepWinter:
					bushPalette = []uint32{0xe9eef0, 0xdbe4e8, 0xf4f5f2, 0xcfdbdf}
				}
				color := pickColor(&r, bushPalette...)
				m.Bushes = append(m.Bushes, Bush{
					Pos:   Vec3{X: x, Y: h, Z: z},
					Scale: r.rangeFloat(0.64, 1.42),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Color: color,
				})
			}
		}
	}

	m.placeGroundCover(p)

	// Rocks: mostly along the mountain rim and steep rock faces, with a few
	// boulders scattered on the valley floor.
	{
		step := float32(2.15)
		half := float32(WorldHalf * 0.97)
		count := int(2 * half / step)
		for gz := 0; gz <= count; gz++ {
			if m.aborted() {
				return
			}
			for gx := 0; gx <= count; gx++ {
				x := -half + (float32(gx)+r.rangeFloat(0.08, 0.92))*step
				z := -half + (float32(gz)+r.rangeFloat(0.08, 0.92))*step

				h := m.HeightAt(x, z)
				if h < m.WaterAt(x, z)+0.35 {
					continue
				}
				slope := m.SampleGrid(m.Slope, x, z)
				rim := m.SampleGrid(m.Rim, x, z)
				prob := float32(0)
				switch {
				case rim > 0.55:
					prob = 0.09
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
				if m.PathDistance(x, z) < 1.0+1.2*smoothstep(68, 75, max(abs32(x), abs32(z))) || m.FieldAt(x, z, 0.4) != nil {
					continue
				}
				if h < waterY+0.8 && slope > 0.35 {
					continue
				}
				gray := r.rangeFloat(0.63, 0.84)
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

	m.dressBanks()
	m.dressUplands()
	m.placeSiteFarms()
}

func (m *Map) computeStats(start time.Time) {
	s := Stats{Duration: time.Since(start), Fields: len(m.Fields), Buildings: len(m.Buildings)}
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
			if h < m.WaterSurface[i] {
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
