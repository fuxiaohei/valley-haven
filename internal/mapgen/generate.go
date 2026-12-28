package mapgen

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"valleyhaven/internal/build"
	"valleyhaven/internal/theme"
)

// TreeKind distinguishes the two tree families.
type TreeKind uint8

const (
	TreeBroadleaf TreeKind = iota
	TreeConifer
)

// FoliageClass is the stable colour family chosen at generation time. Render
// logic (spring blossoms, autumn leaf sources) keys off this class, never off
// the displayed RGB, so themes can recolour trees without changing behaviour.
type FoliageClass uint8

const (
	FoliageUnset FoliageClass = iota
	FoliageGreen
	FoliageBlossom
	FoliageChartreuse
	FoliageGold
	FoliageRust
	FoliageSage
	FoliageStraw
	FoliageFadedRust
	FoliageSnow
	FoliageCopper
)

// Tree is one placed tree. Color is the foliage tint in sRGB 0..1; the mesh's
// baked vertex colors carry the trunk and shading gradient. SourceColor is the
// valley-palette tint for the same colour slot and jitter: stable cache/source
// identity that must not change when a theme displays another colour.
type Tree struct {
	Pos         Vec3
	Scale       float32
	RotY        float32
	Kind        TreeKind
	Color       [3]float32
	SourceColor [3]float32
	Foliage     FoliageClass
}

// Rock is one placed boulder.
type Rock struct {
	Pos         Vec3
	Scale       float32
	RotY        float32
	Variant     uint8
	Color       [3]float32
	SourceColor [3]float32
}

// Bush is one placed shrub.
type Bush struct {
	Pos         Vec3
	Scale       float32
	RotY        float32
	Color       [3]float32
	SourceColor [3]float32
}

// Tuft is one small grass clump or flower.
type Tuft struct {
	Pos         Vec3
	Scale       float32
	RotY        float32
	Kind        uint8 // 0 grass, 1 flower, 2 tall stalk
	Color       [3]float32
	SourceColor [3]float32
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
	Roads          int
	WaterFraction  float32
	MeadowFraction float32
	ForestFraction float32
	MinHeight      float32
	MaxHeight      float32
	PeakHeight     float32
	Duration       time.Duration
}

// Map is the complete generated map: height grid, derived fields, painted
// textures, placed props and player-built structure overlays. Initial maps
// contain no auto-generated fields or roads; farms and dirt paths are
// Structures built incrementally by PlaceStructure while the map is live.
type Map struct {
	Params Params
	// ThemeID, Palette and PaletteHash are presentation data. They are not
	// part of Params, GeometryKey or a save file; geometry never depends on
	// them. PaletteHash is mixed into albedo tile signatures so a different
	// theme can never reuse painted colour tiles.
	ThemeID      theme.ID
	Palette      theme.Palette
	PaletteHash  uint64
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

	Trees []Tree
	// NaturalTrees preserves the generated natural tree placement before
	// structure-related clearing. Read-only framing helpers (operating camera
	// target) use it so player yards/farms cannot move the target.
	NaturalTrees []Tree
	Rocks        []Rock
	Bushes       []Bush
	Tufts        []Tuft
	Structures   []build.Structure
	// Rivers holds every generated tributary (primary first) for expanded
	// maps; River mirrors Rivers[0] for legacy readers.
	Rivers []River
	// WaterFallback records why an expanded map kept only the main lake/stream
	// (empty when the secondary lake and stream were validated).
	WaterFallback string

	Stats Stats
}

// gridCount and cellSize are the legacy 240 m grid helpers retained for
// hand-built legacy test maps. Production paths use the map's Layout.
const (
	gridCount = GridResolution + 1
	cellSize  = WorldSize / GridResolution
)

func gridIndex(ix, iz int) int { return iz*gridCount + ix }

func (m *Map) layout() Layout { return m.Params.Layout() }

// HeightAt samples the height grid bilinearly at world coordinates.
func (m *Map) HeightAt(x, z float32) float32 {
	l := m.layout()
	step := l.Step()
	n := float32(l.Cells)
	stride := l.Stride()
	fx := (x + l.Half) / step
	fz := (z + l.Half) / step
	if fx < 0 {
		fx = 0
	}
	if fz < 0 {
		fz = 0
	}
	if fx > n {
		fx = n
	}
	if fz > n {
		fz = n
	}
	ix := int(fx)
	iz := int(fz)
	if ix >= l.Cells {
		ix = l.Cells - 1
	}
	if iz >= l.Cells {
		iz = l.Cells - 1
	}
	tx := fx - float32(ix)
	tz := fz - float32(iz)
	i00 := iz*stride + ix
	i10 := i00 + 1
	i01 := i00 + stride
	i11 := i01 + 1
	a := lerp(m.Heights[i00], m.Heights[i10], tx)
	b := lerp(m.Heights[i01], m.Heights[i11], tx)
	return lerp(a, b, tz)
}

// SlopeAt samples the terrain slope grid at world coordinates.
func (m *Map) SlopeAt(x, z float32) float32 {
	return m.SampleGrid(m.Slope, x, z)
}

// SampleGrid bilinearly samples a grid field at world coordinates.
func (m *Map) SampleGrid(g []float32, x, z float32) float32 {
	l := m.layout()
	step := l.Step()
	n := float32(l.Cells)
	stride := l.Stride()
	fx := (x + l.Half) / step
	fz := (z + l.Half) / step
	if fx < 0 {
		fx = 0
	}
	if fz < 0 {
		fz = 0
	}
	if fx > n {
		fx = n
	}
	if fz > n {
		fz = n
	}
	ix := int(fx)
	iz := int(fz)
	if ix >= l.Cells {
		ix = l.Cells - 1
	}
	if iz >= l.Cells {
		iz = l.Cells - 1
	}
	tx := fx - float32(ix)
	tz := fz - float32(iz)
	i00 := iz*stride + ix
	a := lerp(g[i00], g[i00+1], tx)
	b := lerp(g[i00+stride], g[i00+stride+1], tx)
	return lerp(a, b, tz)
}

// NormalAt returns a smooth surface normal from the height grid gradient.
func (m *Map) NormalAt(x, z float32) Vec3 {
	e := m.layout().Step() * 0.5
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

// ProgressStage names the generation phase reported through ProgressFunc.
type ProgressStage uint8

const (
	ProgressTerrain ProgressStage = iota
	ProgressWater
	ProgressVegetation
	ProgressSurface
)

// Progress is one generation milestone. Fraction is an overall 0..1 estimate
// that callers can drive a loading bar with; progress callbacks are serialized
// and strictly non-decreasing.
type Progress struct {
	Stage    ProgressStage
	Fraction float32
}

// ProgressFunc receives generation milestones. It may be called from worker
// goroutines during tile painting, so it must be safe for concurrent use;
// generate serializes the calls it makes to this function.
type ProgressFunc func(Progress)

func (d Detail) albedoSize(l Layout) int { return l.AlbedoTextureSize(d) }

func (d Detail) waterMapSize(l Layout) int { return l.WaterTextureSize(d) }

func (m *Map) aborted() bool {
	return m.cancelled != nil && m.cancelled()
}

// AlbedoResolution returns the actual albedo texture edge length.
func (m *Map) AlbedoResolution() int {
	if m.AlbedoRes <= 0 {
		return m.layout().AlbedoSize
	}
	return m.AlbedoRes
}

// WaterMapResolution returns the actual water-map texture edge length.
func (m *Map) WaterMapResolution() int {
	if m.WaterMapRes <= 0 {
		return m.layout().WaterMapSize
	}
	return m.WaterMapRes
}

// Generate builds a complete full-quality map from params.
func Generate(params Params, paint ...PaintOptions) *Map {
	m, _ := GenerateCancelable(params, DetailFull, nil, paint...)
	return m
}

// GeneratePreview builds the same terrain and props as Generate but paints the
// albedo and water textures at preview resolution for low-latency updates.
func GeneratePreview(params Params, paint ...PaintOptions) *Map {
	m, _ := GenerateCancelable(params, DetailPreview, nil, paint...)
	return m
}

// GenerateCancelable is Generate with a cooperative cancellation probe. It
// returns (nil, false) when cancelled returns true before completion so a
// background worker can abandon superseded slider requests quickly.
func GenerateCancelable(params Params, detail Detail, cancelled func() bool, paint ...PaintOptions) (*Map, bool) {
	return generate(params, detail, cancelled, nil, nil, nil, resolvePaint(paint))
}

// GenerateFullWithProgress builds a complete full-quality map while reporting
// coarse stage progress for a loading screen. It is the same deterministic
// generation as Generate; callbacks never alter its output.
func GenerateFullWithProgress(params Params, cancelled func() bool, onProgress ProgressFunc, onTile func(AlbedoTileUpdate), paint ...PaintOptions) (*Map, bool) {
	return generate(params, DetailFull, cancelled, nil, onTile, onProgress, resolvePaint(paint))
}

// GenerateFromBase is GenerateFromBaseStream without tile streaming.
func GenerateFromBase(base *Map, params Params, detail Detail, cancelled func() bool, paint ...PaintOptions) (*Map, bool) {
	return generateFromBase(base, params, detail, cancelled, nil, resolvePaint(paint))
}

// GenerateFromBaseStream produces the requested map while reusing immutable
// layers/tiles of base when possible. When a new albedo is painted, onTile is
// called as each independently rendered tile finishes so the caller can stream
// finished tiles to the GPU before the whole map is complete. onTile may be
// called concurrently from multiple tile worker goroutines; it must be safe for
// concurrent use (such as writing to a channel).
func GenerateFromBaseStream(base *Map, params Params, detail Detail, cancelled func() bool, onTile func(AlbedoTileUpdate), paint ...PaintOptions) (*Map, bool) {
	return generateFromBase(base, params, detail, cancelled, onTile, resolvePaint(paint))
}

func generateFromBase(base *Map, params Params, detail Detail, cancelled func() bool, onTile func(AlbedoTileUpdate), paint PaintOptions) (*Map, bool) {
	p := params.Normalize()
	paintHash := paint.Palette.Hash()
	if base != nil && (base.paintThemeID() != paint.ThemeID || base.paletteHash() != paintHash) {
		// Colour/asset configuration changed: never read old tiles or reuse
		// the early "same params" return. Falling through to a fresh paint is
		// cheaper than proving every cached layer is theme independent.
		base = nil
	}
	if base == nil {
		return generate(p, detail, cancelled, nil, onTile, nil, paint)
	}
	baseGeom := base.Params.GeometryKey()
	if baseGeom != p.GeometryKey() || base.Params.Season != p.Season ||
		build.HashStructureSites(0x51a7, build.StructureFarm, base.Params.Sites) !=
			build.HashStructureSites(0x51a7, build.StructureFarm, p.Sites) ||
		build.HashStructureSites(0x51a7, build.StructureCottage, base.Params.Sites) !=
			build.HashStructureSites(0x51a7, build.StructureCottage, p.Sites) ||
		build.HashStructureSites(0x51a7, build.StructureRoad, base.Params.Sites) !=
			build.HashStructureSites(0x51a7, build.StructureRoad, p.Sites) {
		return generate(p, detail, cancelled, base, onTile, nil, paint)
	}
	sameRes := base.AlbedoResolution() == detail.albedoSize(p.Layout()) && base.WaterMapResolution() == detail.waterMapSize(p.Layout())
	if base.Params == p {
		if sameRes {
			return base, true
		}
		return generate(p, detail, cancelled, base, onTile, nil, paint)
	}
	// Geometry and season match, so only ForestDensity differs. Terrain,
	// fields, ground cover and textures are all identical; re-run props only.
	if detail == DetailPreview || sameRes {
		start := time.Now()
		m := *base
		m.Params = p
		m.ThemeID = paint.ThemeID
		m.Palette = paint.Palette
		m.PaletteHash = paintHash
		m.cancelled = cancelled
		m.Trees = nil
		m.Bushes = nil
		m.Rocks = nil
		m.Tufts = nil
		m.Structures = nil
		m.Stats = Stats{}
		m.applyStructureSites(p.Sites)
		m.placeProps(p, base.propRNG)
		m.NaturalTrees = append(m.NaturalTrees[:0], m.Trees...)
		m.clearYardPropsAll()
		m.clearFarmPropsAll()
		m.clearRoadPropsAll()
		if m.aborted() {
			return nil, false
		}
		m.computeStats(start)
		return &m, true
	}
	return generate(p, detail, cancelled, base, onTile, nil, paint)
}

// generate is the single deterministic implementation behind Generate and
// GeneratePreview. The same normalized params always produce identical output
// (apart from Stats.Duration, and apart from incremental tile reuse which
// produces the same pixels as a fresh paint).
func generate(params Params, detail Detail, cancelled func() bool, base *Map, onTile func(AlbedoTileUpdate), onProgress ProgressFunc, paint PaintOptions) (*Map, bool) {
	start := time.Now()
	p := params.Normalize()
	l := p.Layout()
	m := &Map{
		Params:      p,
		ThemeID:     paint.ThemeID,
		Palette:     paint.Palette,
		PaletteHash: paint.Palette.Hash(),
		WaterY:      p.WaterWorldY(),
		AlbedoRes:   detail.albedoSize(l),
		WaterMapRes: detail.waterMapSize(l),
		cancelled:   cancelled,
	}

	// Serialize progress reports and keep them monotonic even when tile
	// workers finish out of order.
	var progressMu sync.Mutex
	lastStage := ProgressTerrain
	lastFraction := float32(0)
	reportProgress := func(stage ProgressStage, fraction float32) {
		if onProgress == nil {
			return
		}
		progressMu.Lock()
		defer progressMu.Unlock()
		if stage < lastStage {
			stage = lastStage
		}
		if fraction < lastFraction {
			fraction = lastFraction
		}
		lastStage, lastFraction = stage, fraction
		onProgress(Progress{Stage: stage, Fraction: fraction})
	}
	reportProgress(ProgressTerrain, 0.01)

	// Structural random choices come from their own stream so tweaking one
	// slider doesn't reshuffle unrelated features.
	structRNG := m.buildLandform()
	if m.aborted() {
		return nil, false
	}
	reportProgress(ProgressTerrain, 0.16)
	m.applySites()
	m.buildBankDistance()
	reportProgress(ProgressWater, 0.18)
	// Water map only depends on landform/bank distance, so build it before
	// props to match the loading-stage order without changing its output.
	m.renderWaterMap()
	if m.aborted() {
		return nil, false
	}
	reportProgress(ProgressWater, 0.30)
	reportProgress(ProgressVegetation, 0.31)
	m.propRNG = structRNG
	m.placeProps(p, structRNG)
	m.NaturalTrees = append(m.NaturalTrees[:0], m.Trees...)
	m.clearYardPropsAll()
	m.clearFarmPropsAll()
	m.clearRoadPropsAll()
	if m.aborted() {
		return nil, false
	}
	reportProgress(ProgressVegetation, 0.52)
	m.computeAlbedoTileSigs(p)
	reportProgress(ProgressSurface, 0.53)
	tileGrid := AlbedoTileGrid
	if m.AlbedoResolution()%tileGrid != 0 {
		tileGrid = 1
	}
	tileTotal := int64(tileGrid * tileGrid)
	var tilesDone atomic.Int64
	streamTile := func(u AlbedoTileUpdate) {
		if onTile != nil {
			onTile(u)
		}
		if onProgress != nil {
			done := tilesDone.Add(1)
			reportProgress(ProgressSurface, 0.53+0.38*float32(done)/float32(tileTotal))
		}
	}
	m.renderAlbedo(p, base, streamTile)
	if m.aborted() {
		return nil, false
	}
	reportProgress(ProgressSurface, 0.92)
	m.computeStats(start)
	reportProgress(ProgressSurface, 0.93)
	return m, true
}

// Select the lake(s) and tributary stream(s) before reserving mountain passes.
func (m *Map) buildLandform() rng {
	p := m.Params
	l := m.layout()
	structRNG := newRNG(p.Seed ^ 0x51ed2701b2a9d3c1)
	valleyScale := p.ValleySize
	ang := structRNG.rangeFloat(0, 2*math.Pi)
	if l.Version == Layout480 {
		// Main lake: a 55–85 m basin elongated across the incoming stream,
		// converted to the layout's normalized semi-axis. The level slider
		// moves the shoreline instead of flooding unrelated depressions.
		mainRadius := structRNG.rangeFloat(27.5, 42.5) * float32(math.Sqrt(float64(valleyScale))) * (0.86 + 0.28*p.WaterLevel)
		lakeDist := structRNG.rangeFloat(0.05, 0.18) * valleyScale
		mainCenter := Vec2{
			X: float32(math.Cos(float64(ang))) * lakeDist * l.Half,
			Z: float32(math.Sin(float64(ang))) * lakeDist * l.Half,
		}
		streamAngle := ang + structRNG.rangeFloat(0.7, 1.8)
		streamDir := Vec2{X: float32(math.Cos(float64(streamAngle))), Z: float32(math.Sin(float64(streamAngle)))}
		m.buildPasses(streamDir)
		m.buildExpandedWater(lakeSpec{Center: mainCenter, Radius: mainRadius, StreamDir: streamDir})
		return structRNG
	}
	// Legacy 240 m layout: one broad basin and one tributary.
	lakeR := structRNG.rangeFloat(0.134, 0.164) * float32(math.Sqrt(float64(valleyScale))) * (0.86 + 0.28*p.WaterLevel)
	lakeDist := structRNG.rangeFloat(0.05, 0.18) * valleyScale
	lake := Vec2{X: float32(math.Cos(float64(ang))) * lakeDist, Z: float32(math.Sin(float64(ang))) * lakeDist}
	streamAngle := ang + structRNG.rangeFloat(0.7, 1.8)
	streamDir := Vec2{X: float32(math.Cos(float64(streamAngle))), Z: float32(math.Sin(float64(streamAngle)))}

	m.buildPasses(streamDir)
	m.generateHeights(lake, lakeR, streamDir)
	return structRNG
}

func (m *Map) generateHeights(lake Vec2, lakeR float32, streamDir Vec2) {
	p := m.Params
	seed := p.Seed
	l := m.layout()
	n := l.Cells
	g := l.Stride()
	step := l.Step()
	// Fixed-scale noise coordinates (same metric wavelength as the legacy map).
	reach := l.Half / 120.0
	hillMin, hillMax := float32(0.60), float32(0.86)
	if reach == 1 {
		hillMin, hillMax = 0.38, 0.62
	}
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
				rv := v * reach
				for ix := 0; ix < g; ix++ {
					u := float32(ix)/float32(n)*2 - 1
					ru := u * reach
					i := iz*g + ix

					// Gentle rolling valley floor.
					floor := 1.25 +
						0.75*(fbm(ru*2.2+5.1, rv*2.2+7.9, seed^0xc33, 4)-0.5)*2 +
						0.28*(fbm(ru*5.6+1.4, rv*5.6+3.3, seed^0xd44, 3)-0.5)*2
					// Preserve relief in low meadows but keep them above the lake datum.
					// Only the basin and the channel may cut through this dry floor.
					floor = max(floor, waterY+0.20+0.24*(floor-0.55))
					floor = max(floor, waterY+0.12)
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
					// Interior knolls and tiered little hills/cliffs; density follows
					// ValleyRelief while each landform stays modest in height. Keep them
					// off the lake apron, mountain rim and map-edge passes.
					if hill := valleyLandform(ru, rv, p.ValleyRelief, seed); hill > 0 {
						shore := smoothstep(1.0, 1.22, bank)
						interior := (1 - smoothstep(0.05, 0.36, rim)) *
							(1 - smoothstep(hillMin, hillMax, max(abs32(u), abs32(v))))
						h += hill * shore * interior
					}

					m.Heights[i] = h
					m.Rim[i] = rim

					// Moisture: noise, lake proximity, valley floor and altitude.
					m0 := fbm(ru*1.55+3.2, rv*1.55+7.1, seed^0x1234, 4)
					shoreDist := max(0, bank-1) * lakeR * l.Half
					lakeBoost := 1 / (1 + (shoreDist/10)*(shoreDist/10))
					alt := clamp01((h - 3) / max32(p.MountainHeight*0.6, 1))
					moist := 0.22 + 0.58*m0 + 0.28*lakeBoost + 0.18*(1-rim) - 0.24*alt
					moist = clamp01(moist)
					m.Moisture[i] = moist

					// Forest potential: clustered patches that like moisture and the
					// lower slopes, thinning out above the treeline.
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
		return
	}

	m.carveRiver(lake, streamDir, lakeR*l.Half)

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
					dx := (m.Heights[iz*g+ixp] - m.Heights[iz*g+ixm]) / (float32(ixp-ixm) * step)
					dz := (m.Heights[izp*g+ix] - m.Heights[izm*g+ix]) / (float32(izp-izm) * step)
					m.Slope[iz*g+ix] = float32(math.Sqrt(float64(dx*dx + dz*dz)))
				}
			}
		}(worker)
	}
	wg.Wait()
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

// placeProps scatters trees, rocks, bushes and grass tufts.
func (m *Map) placeProps(p Params, r rng) {
	seed := p.Seed
	waterY := m.WaterY
	treeline := waterY + p.MountainHeight*0.52
	worldHalf := m.layout().Half
	paint := m.PaintPalette()
	basePaint := theme.ValleyPalette()

	// Broadleaf trees: jittered grid with forest-mask probability. The grid is
	// fixed so ForestDensity changes tree cover linearly rather than cubically.
	{
		const step = float32(1.72)
		half := float32(worldHalf * 0.93)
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
				clearing := clearingField(x, z, seed)
				prob *= 1 - 0.80*clearing
				if !r.chance(prob * (0.07 + 1.12*smoothstep(0.31, 0.61, grove))) {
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
					t.Color, t.SourceColor = pickConiferColor(&r, paint.Conifers[p.Season], basePaint.Conifers[p.Season])
				} else {
					t.Color, t.SourceColor, t.Foliage = foliageColor(&r, p.Season, valueNoise(x*0.12, z*0.12, seed^0x927), paint.Foliage[p.Season], basePaint.Foliage[p.Season])
				}
				m.Trees = append(m.Trees, t)
			}
		}
	}

	// Conifers on the mountain foothills and cooler slopes.
	{
		const step = float32(2.05)
		half := float32(worldHalf * 0.97)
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
				prob *= 1 - 0.50*clearingField(x, z, seed)
				if !r.chance(prob) {
					continue
				}
				color, source := pickConiferColor(&r, paint.Conifers[p.Season], basePaint.Conifers[p.Season])
				m.Trees = append(m.Trees, Tree{
					Pos:         Vec3{X: x, Y: h, Z: z},
					Scale:       r.rangeFloat(0.88, 1.36),
					RotY:        r.rangeFloat(0, 2*math.Pi),
					Kind:        TreeConifer,
					Color:       color,
					SourceColor: source,
				})
			}
		}
	}

	// Bushes: low shrubs along forest edges and meadows.
	{
		step := float32(1.95)
		half := float32(worldHalf * 0.9)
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
				forest := m.SampleGrid(m.Forest, x, z)
				// Shrubs gather in a thick understory band along forest edges,
				// with some interior thickets and only occasional meadow dots.
				grad := abs32(m.SampleGrid(m.Forest, x+2.6, z)-forest) + abs32(m.SampleGrid(m.Forest, x, z+2.6)-forest)
				edge := smoothstep(0.008, 0.09, grad) * (1 - smoothstep(0.58, 0.86, forest))
				interior := smoothstep(0.45, 0.78, forest)
				thicket := smoothstep(0.28, 0.64, valueNoise(x*0.17, z*0.17, seed^0xb531))
				prob := (0.04 + (0.85*edge+0.30*interior)*thicket) * p.ForestDensity
				prob *= 1 - 0.55*clearingField(x, z, seed)
				if !r.chance(prob) {
					continue
				}
				bushPalette := m.PaintPalette().BushColors[p.Season]
				if len(bushPalette) == 0 {
					bushPalette = theme.ValleyPalette().BushColors[p.Season]
				}
				color, sourceColor := pickThemedColor(&r, basePaint.BushColors[p.Season], bushPalette)
				if p.Season == SeasonSpring {
					shade := 1 - 0.16*interior
					color[0] *= shade
					color[1] *= shade
					color[2] *= shade
				}
				m.Bushes = append(m.Bushes, Bush{
					Pos:         Vec3{X: x, Y: h, Z: z},
					Scale:       r.rangeFloat(0.64, 1.42),
					RotY:        r.rangeFloat(0, 2*math.Pi),
					Color:       color,
					SourceColor: sourceColor,
				})
			}
		}
	}

	m.placeGroundCover(p)

	// Rocks: mostly along the mountain rim and steep rock faces, with a few
	// boulders scattered on the valley floor.
	{
		step := float32(2.15)
		half := float32(worldHalf * 0.97)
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
				if h < waterY+0.8 && slope > 0.35 {
					continue
				}
				gray := r.rangeFloat(0.52, 0.68)
				cool := r.rangeFloat(-0.008, 0.020)
				sourceColor := [3]float32{clamp01(gray - 0.012 + cool*0.3), clamp01(gray), clamp01(gray + 0.014 + cool)}
				gain := m.PaintPalette().RockGain
				rockColor := [3]float32{clamp01(sourceColor[0] * gain[0]), clamp01(sourceColor[1] * gain[1]), clamp01(sourceColor[2] * gain[2])}
				m.Rocks = append(m.Rocks, Rock{
					Pos:         Vec3{X: x, Y: h, Z: z},
					Scale:       r.rangeFloat(0.42, 1.42),
					RotY:        r.rangeFloat(0, 2*math.Pi),
					Variant:     uint8(r.intn(4)),
					Color:       rockColor,
					SourceColor: sourceColor,
				})
			}
		}
	}

	m.dressBanks()
	m.dressUplands()
}

func (m *Map) computeStats(start time.Time) {
	s := Stats{
		Duration:  time.Since(start),
		Fields:    countStructures(m.Structures, build.StructureFarm),
		Buildings: countStructures(m.Structures, build.StructureCottage),
		Roads:     countStructures(m.Structures, build.StructureRoad),
	}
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

	l := m.layout()
	g := l.Stride()
	stride := g
	water, meadow, forest := 0, 0, 0
	s.MinHeight = float32(math.MaxFloat32)
	s.MaxHeight = float32(-math.MaxFloat32)
	for iz := 0; iz < g; iz++ {
		for ix := 0; ix < g; ix++ {
			i := iz*stride + ix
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
			i := iz*stride + ix
			if m.Rim[i] > 0.75 && m.Heights[i] > peak {
				peak = m.Heights[i]
			}
		}
	}
	s.PeakHeight = peak
	m.Stats = s
}
