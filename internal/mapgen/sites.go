package mapgen

import (
	"math"
	"sort"
)

// BuildingModule is the side length in world units of one building footprint
// module. The building tool paints/selects any connected set of these grid
// cells and the cottage mesh is assembled to match that irregular footprint.
const (
	BuildingModule   = float32(1.5)
	BuildingMinCells = 2
	BuildingMaxCells = 80

	FarmMinHalfW = float32(1.2)
	FarmMinHalfH = float32(1.0)
	FarmMaxHalfW = float32(12)
	FarmMaxHalfH = float32(10)
)

// GridCell is one module square on the world building grid: cell (X,Z) covers
// [X*M,(X+1)*M] x [Z*M,(Z+1)*M].
type GridCell struct {
	X, Z int
}

// BuildingSite is a player-painted cottage footprint: a connected set of
// module cells normalized in row-major order. Cells are absolute grid coords.
type BuildingSite struct {
	Cells []GridCell
	Seed  uint64
}

// FarmSite is a player-drawn crop field bounds. The generator turns the
// rectangle into an irregular fenced polygon seeded by Seed.
type FarmSite struct {
	X, Z         float32
	HalfW, HalfH float32
	Seed         uint64
}

// Sites holds all user-placed structures. Values are immutable snapshots shared
// through Params.Sites; WithBuilding/WithFarm clone and append so an in-flight
// background generation keeps reading its own snapshot safely. Keeping Sites a
// pointer also preserves Params' comparability.
type Sites struct {
	Buildings []BuildingSite
	Farms     []FarmSite
}

// WithBuilding returns a copy of s with b appended.
func (s *Sites) WithBuilding(b BuildingSite) *Sites {
	var next Sites
	if s != nil {
		next.Buildings = append([]BuildingSite(nil), s.Buildings...)
		next.Farms = append([]FarmSite(nil), s.Farms...)
	}
	next.Buildings = append(next.Buildings, b)
	return &next
}

// WithFarm returns a copy of s with f appended.
func (s *Sites) WithFarm(f FarmSite) *Sites {
	var next Sites
	if s != nil {
		next.Buildings = append([]BuildingSite(nil), s.Buildings...)
		next.Farms = append([]FarmSite(nil), s.Farms...)
	}
	next.Farms = append(next.Farms, f)
	return &next
}

// Building is one resolved cottage in a generated map. Pos is the center of
// the footprint bounding box at ground height; Cells are the absolute grid
// cells making up the irregular footprint; Width/Depth are its bbox extents.
type Building struct {
	Pos          Vec3
	Cells        []GridCell
	Width, Depth float32
	Rot          float32
	Seed         uint64
}

// hashFarmSites folds player-drawn farms into the generation cache key.
// Buildings deliberately do not participate: they are visual overlays added
// incrementally and never alter terrain, props, roads or painted ground.
func hashFarmSites(h uint64, s *Sites) uint64 {
	if s == nil || len(s.Farms) == 0 {
		return h
	}
	h = keyMix(h, 0x51a7e5c3)
	for _, f := range s.Farms {
		h = keyFloat(h, f.X)
		h = keyFloat(h, f.Z)
		h = keyFloat(h, f.HalfW)
		h = keyFloat(h, f.HalfH)
		h = keyMix(h, f.Seed)
	}
	return h
}

func siteHash(x, z float32, seed uint64) uint64 {
	h := uint64(0x9e3779b97f4a7c15) ^ seed
	h = keyFloat(h, x)
	h = keyFloat(h, z)
	return h
}

// BuildingCellAt converts a ground position to the module cell under it.
func BuildingCellAt(x, z float32) GridCell {
	return GridCell{
		X: int(math.Floor(float64(x / BuildingModule))),
		Z: int(math.Floor(float64(z / BuildingModule))),
	}
}

// BuildingCellCenter returns the world XZ center of a module cell.
func BuildingCellCenter(c GridCell) (x, z float32) {
	return (float32(c.X) + 0.5) * BuildingModule, (float32(c.Z) + 0.5) * BuildingModule
}

func normalizeCells(cells []GridCell) []GridCell {
	if len(cells) == 0 {
		return nil
	}
	out := make([]GridCell, 0, len(cells))
	seen := make(map[GridCell]struct{}, len(cells))
	for _, c := range cells {
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Z != out[j].Z {
			return out[i].Z < out[j].Z
		}
		return out[i].X < out[j].X
	})
	return out
}

func hashCells(cells []GridCell) uint64 {
	h := uint64(0x6d5a56d2c7e1a9f3)
	for _, c := range cells {
		h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
	}
	return keyMix(h, uint64(len(cells)))
}

// NewBuildingSite normalizes a set of module cells into an immutable site and
// derives its deterministic seed. Connectivity/bounds are checked when placing.
func NewBuildingSite(cells []GridCell) (BuildingSite, bool) {
	norm := normalizeCells(cells)
	if len(norm) < BuildingMinCells || len(norm) > BuildingMaxCells {
		return BuildingSite{}, false
	}
	return BuildingSite{Cells: norm, Seed: hashCells(norm)}, true
}

// cellsConnected reports whether the cells form one 4-connected polyomino.
func cellsConnected(cells []GridCell) bool {
	if len(cells) == 0 {
		return false
	}
	set := make(map[GridCell]struct{}, len(cells))
	for _, c := range cells {
		set[c] = struct{}{}
	}
	queue := []GridCell{cells[0]}
	visited := map[GridCell]struct{}{cells[0]: {}}
	dirs := [...]GridCell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			n := GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if _, ok := set[n]; !ok {
				continue
			}
			if _, ok := visited[n]; ok {
				continue
			}
			visited[n] = struct{}{}
			queue = append(queue, n)
		}
	}
	return len(visited) == len(set)
}

func cellFullyInMap(c GridCell) bool {
	const margin = float32(WorldHalf * 0.99)
	x0 := float32(c.X) * BuildingModule
	z0 := float32(c.Z) * BuildingModule
	x1 := x0 + BuildingModule
	z1 := z0 + BuildingModule
	return x0 >= -margin && x1 <= margin && z0 >= -margin && z1 <= margin
}

// MakeFarmSite turns a dragged world-space XZ rectangle into a seeded farm
// bounds. The rectangle is clamped to sensible field sizes.
func MakeFarmSite(x0, z0, x1, z1 float32) (FarmSite, bool) {
	minX, maxX := min32(x0, x1), max32(x0, x1)
	minZ, maxZ := min32(z0, z1), max32(z0, z1)
	if maxX-minX < FarmMinHalfW*2 || maxZ-minZ < FarmMinHalfH*2 {
		return FarmSite{}, false
	}
	hw := clampRange((maxX-minX)*0.5, FarmMinHalfW, FarmMaxHalfW)
	hh := clampRange((maxZ-minZ)*0.5, FarmMinHalfH, FarmMaxHalfH)
	cx := (minX + maxX) * 0.5
	cz := (minZ + maxZ) * 0.5
	// Quantize the seed inputs so the polygon is stable across tiny pointer
	// jitter while a preview is being drawn.
	qx := float32(math.Round(float64(cx)*4)) / 4
	qz := float32(math.Round(float64(cz)*4)) / 4
	qw := float32(math.Round(float64(hw)*4)) / 4
	qh := float32(math.Round(float64(hh)*4)) / 4
	return FarmSite{X: qx, Z: qz, HalfW: qw, HalfH: qh, Seed: siteHash(qx+qw, qz+qh, uint64(math.Float32bits(qw))<<32|uint64(math.Float32bits(qh)))}, true
}

// FarmPolygon returns the irregular fenced boundary of f in world XZ. The
// polygon stays inside the drawn bounds, cuts the corners at varying lengths
// and pulls each vertex slightly inward for a hand-fenced parcel silhouette.
func FarmPolygon(f FarmSite) []Vec2 {
	hw, hh := f.HalfW, f.HalfH
	if hw < FarmMinHalfW {
		hw = FarmMinHalfW
	}
	if hh < FarmMinHalfH {
		hh = FarmMinHalfH
	}
	if hw > FarmMaxHalfW {
		hw = FarmMaxHalfW
	}
	if hh > FarmMaxHalfH {
		hh = FarmMaxHalfH
	}
	r := newRNG(f.Seed ^ 0x6f726d73)
	cut := func(span float32) float32 { return r.rangeFloat(0.09, 0.27) * span }
	tl, tr := cut(2*hw), cut(2*hw)
	rt, rb := cut(2*hh), cut(2*hh)
	br, bl := cut(2*hw), cut(2*hw)
	lb, lt := cut(2*hh), cut(2*hh)
	pts := []Vec2{
		{X: -hw + tl, Z: -hh},
		{X: hw - tr, Z: -hh},
		{X: hw, Z: -hh + rt},
		{X: hw, Z: hh - rb},
		{X: hw - br, Z: hh},
		{X: -hw + bl, Z: hh},
		{X: -hw, Z: hh - lb},
		{X: -hw, Z: -hh + lt},
	}
	for i := range pts {
		// Pull vertices toward the center by an irregular amount so edges are
		// not parallel to the dragged box and no vertex leaves the bounds.
		j := r.rangeFloat(0, 0.065)
		pts[i].X -= pts[i].X * j
		pts[i].Z -= pts[i].Z * j
		pts[i].X += f.X
		pts[i].Z += f.Z
	}
	return pts
}

// pointInPoly reports whether (x,z) lies inside the XZ polygon.
func pointInPoly(x, z float32, poly []Vec2) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		xi, zi := poly[i].X, poly[i].Z
		xj, zj := poly[j].X, poly[j].Z
		if (zi > z) != (zj > z) && x < (xj-xi)*(z-zi)/(zj-zi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}

// polygonEdgeDistance returns the distance from (x,z) to the nearest polygon
// edge, in world units.
func polygonEdgeDistance(x, z float32, poly []Vec2) float32 {
	best := float32(1e9)
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		d := pointSegmentDistance(x, z, poly[j].X, poly[j].Z, poly[i].X, poly[i].Z)
		if d < best {
			best = d
		}
		j = i
	}
	return best
}

func (f *Field) bounds() (minX, minZ, maxX, maxZ float32) {
	if len(f.Poly) > 0 {
		minX, minZ = f.Poly[0].X, f.Poly[0].Z
		maxX, maxZ = minX, minZ
		for _, p := range f.Poly[1:] {
			minX = min32(minX, p.X)
			minZ = min32(minZ, p.Z)
			maxX = max32(maxX, p.X)
			maxZ = max32(maxZ, p.Z)
		}
		return
	}
	cs := float32(math.Cos(float64(f.Rot)))
	sn := float32(math.Sin(float64(f.Rot)))
	ex := abs32(cs)*f.HalfW + abs32(sn)*f.HalfH
	ez := abs32(sn)*f.HalfW + abs32(cs)*f.HalfH
	return f.Center.X - ex, f.Center.Z - ez, f.Center.X + ex, f.Center.Z + ez
}

// applySites resolves player-placed structures for a full generation. Site
// farms are appended after the natural fields so natural generation stays
// untouched and deterministic; buildings are pure overlays and do not clear
// trees, roads, rocks or ground cover.
func (m *Map) applySites() {
	s := m.Params.Sites
	if s == nil {
		return
	}
	m.applyBuildingSites(s)
	for _, fs := range s.Farms {
		hw := clampRange(fs.HalfW, FarmMinHalfW, FarmMaxHalfW)
		hh := clampRange(fs.HalfH, FarmMinHalfH, FarmMaxHalfH)
		fs.HalfW, fs.HalfH = hw, hh
		m.Fields = append(m.Fields, Field{
			Center: Vec2{X: fs.X, Z: fs.Z},
			HalfW:  hw,
			HalfH:  hh,
			Kind:   0,
			Seed:   fs.Seed,
			Poly:   FarmPolygon(fs),
		})
	}
}

func (m *Map) applyBuildingSites(s *Sites) {
	if s == nil {
		return
	}
	for _, bs := range s.Buildings {
		if len(bs.Cells) == 0 {
			continue
		}
		m.Buildings = append(m.Buildings, m.resolveBuilding(bs))
	}
}

func (m *Map) resolveBuilding(bs BuildingSite) Building {
	cells := normalizeCells(bs.Cells)
	minX, maxX := cells[0].X, cells[0].X
	minZ, maxZ := cells[0].Z, cells[0].Z
	for _, c := range cells[1:] {
		if c.X < minX {
			minX = c.X
		}
		if c.X > maxX {
			maxX = c.X
		}
		if c.Z < minZ {
			minZ = c.Z
		}
		if c.Z > maxZ {
			maxZ = c.Z
		}
	}
	w := float32(maxX-minX+1) * BuildingModule
	d := float32(maxZ-minZ+1) * BuildingModule
	cx := (float32(minX) + float32(maxX+1)) * 0.5 * BuildingModule
	cz := (float32(minZ) + float32(maxZ+1)) * 0.5 * BuildingModule
	return Building{
		Pos:   Vec3{X: cx, Y: m.HeightAt(cx, cz), Z: cz},
		Cells: cells,
		Width: w,
		Depth: d,
		Seed:  bs.Seed,
	}
}

// PlaceBuilding appends one cottage overlay to the live map without touching
// any other layer. It only rejects footprints that overlap existing buildings,
// are disconnected, or leave the map bounds; trees, trails, water and fields
// may be covered.
func (m *Map) PlaceBuilding(site BuildingSite) (Building, bool) {
	if !m.CanPlaceBuilding(site) {
		return Building{}, false
	}
	b := m.resolveBuilding(site)
	m.Buildings = append(m.Buildings, b)
	m.Stats.Buildings = len(m.Buildings)
	return b, true
}

// BuildingKey hashes the placed building overlays (not Params.Sites) so the
// renderer can refresh only cottage meshes/instances when a building is added.
func (m *Map) BuildingKey() uint64 {
	if len(m.Buildings) == 0 {
		return 0
	}
	h := uint64(0xb1d1a9c3e5f7)
	h = keyMix(h, uint64(len(m.Buildings)))
	for i := range m.Buildings {
		b := &m.Buildings[i]
		h = keyFloat(h, b.Pos.X)
		h = keyFloat(h, b.Pos.Y)
		h = keyFloat(h, b.Pos.Z)
		h = keyFloat(h, b.Width)
		h = keyFloat(h, b.Depth)
		h = keyFloat(h, b.Rot)
		h = keyMix(h, b.Seed)
		h = keyMix(h, uint64(len(b.Cells)))
		for _, c := range b.Cells {
			h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
		}
	}
	return h
}

// BuildingAt returns the placed building whose bounding box contains (x,z)
// with the given margin in world units, or nil.
func (m *Map) BuildingAt(x, z, margin float32) *Building {
	for i := range m.Buildings {
		b := &m.Buildings[i]
		dx, dz := x-b.Pos.X, z-b.Pos.Z
		c := float32(math.Cos(float64(b.Rot)))
		s := float32(math.Sin(float64(b.Rot)))
		lx := dx*c + dz*s
		lz := -dx*s + dz*c
		if abs32(lx) <= b.Width*0.5+margin && abs32(lz) <= b.Depth*0.5+margin {
			return b
		}
	}
	return nil
}

// CellInMap reports whether a module cell lies completely inside the map.
func CellInMap(c GridCell) bool { return cellFullyInMap(c) }

// CellOccupied reports whether any placed building already uses cell c.
func (m *Map) CellOccupied(c GridCell) bool {
	for i := range m.Buildings {
		for _, bc := range m.Buildings[i].Cells {
			if bc == c {
				return true
			}
		}
	}
	return false
}

// CanPlaceBuilding reports whether the painted module cells form a connected
// footprint inside the map without overlapping an existing building. Trees,
// trails, water, rocks and fields do not block a cottage.
func (m *Map) CanPlaceBuilding(site BuildingSite) bool {
	cells := normalizeCells(site.Cells)
	if len(cells) < BuildingMinCells || len(cells) > BuildingMaxCells || !cellsConnected(cells) {
		return false
	}
	for _, c := range cells {
		if !cellFullyInMap(c) {
			return false
		}
	}
	if len(m.Buildings) == 0 {
		return true
	}
	occupied := make(map[GridCell]struct{})
	for i := range m.Buildings {
		for _, c := range m.Buildings[i].Cells {
			occupied[c] = struct{}{}
		}
	}
	for _, c := range cells {
		if _, used := occupied[c]; used {
			return false
		}
	}
	return true
}

// CanPlaceFarm reports whether the farm polygon fits on dry, gentle ground of
// m without overlapping existing fields, buildings or trails.
func (m *Map) CanPlaceFarm(site FarmSite) bool {
	if site.HalfW < FarmMinHalfW || site.HalfH < FarmMinHalfH ||
		site.HalfW > FarmMaxHalfW || site.HalfH > FarmMaxHalfH {
		return false
	}
	poly := FarmPolygon(site)
	limit := float32(WorldHalf * 0.90)
	minX, minZ, maxX, maxZ := site.X-site.HalfW, site.Z-site.HalfH, site.X+site.HalfW, site.Z+site.HalfH
	if minX < -limit || maxX > limit || minZ < -limit || maxZ > limit {
		return false
	}
	check := func(x, z float32) bool {
		h := m.HeightAt(x, z)
		if h < m.WaterAt(x, z)+0.16 {
			return false
		}
		if m.SampleGrid(m.Slope, x, z) > 1.12 {
			return false
		}
		if m.BuildingAt(x, z, 0.45) != nil {
			return false
		}
		if m.FieldAt(x, z, 0.28) != nil {
			return false
		}
		if m.PathDistance(x, z) < 0.85 {
			return false
		}
		return true
	}
	j := len(poly) - 1
	for i := range poly {
		if !check(poly[i].X, poly[i].Z) {
			return false
		}
		mx, mz := (poly[i].X+poly[j].X)*0.5, (poly[i].Z+poly[j].Z)*0.5
		if !check(mx, mz) {
			return false
		}
		j = i
	}
	// Coarse interior grid catches trails/fields/buildings inside the polygon
	// that do not touch a vertex or edge midpoint.
	const step = float32(1.6)
	for gz := minZ + step*0.5; gz < maxZ; gz += step {
		for gx := minX + step*0.5; gx < maxX; gx += step {
			if !pointInPoly(gx, gz, poly) {
				continue
			}
			if !check(gx, gz) {
				return false
			}
		}
	}
	// Reject any building whose center sits inside the polygon (covered by the
	// interior grid only at larger footprints).
	for i := range m.Buildings {
		if pointInPoly(m.Buildings[i].Pos.X, m.Buildings[i].Pos.Z, poly) {
			return false
		}
	}
	return true
}

// placeSiteFarms adds golden wheat-stalk instances inside player-drawn farms.
// The ground albedo is painted by renderAlbedo; these stalks give the field
// silhouette and wind motion when seen from the side.
func (m *Map) placeSiteFarms() {
	p := m.Params
	colors := []uint32{0xe8b94f, 0xf2cb68, 0xd9a94b, 0xedc25b, 0xdca843}
	switch p.Season {
	case SeasonEarlyWinter:
		colors = []uint32{0xc9b27a, 0xb8a36e, 0xd6c08a, 0xc2ad76}
	case SeasonDeepWinter:
		colors = []uint32{0xe8e4d5, 0xdcd7c6, 0xf0ece0, 0xe2ddcc}
	}
	const step = float32(0.68)
	for fi := range m.Fields {
		f := &m.Fields[fi]
		if len(f.Poly) == 0 || f.Kind != 0 {
			continue
		}
		r := newRNG(f.Seed ^ 0x57841c)
		minX, minZ, maxX, maxZ := f.bounds()
		for gz := minZ + 0.28; gz <= maxZ-0.24; gz += step {
			if m.aborted() {
				return
			}
			for gx := minX + 0.28; gx <= maxX-0.24; gx += step {
				x := gx + r.rangeFloat(-step*0.34, step*0.34)
				z := gz + r.rangeFloat(-step*0.34, step*0.34)
				if !pointInPoly(x, z, f.Poly) || polygonEdgeDistance(x, z, f.Poly) < 0.34 {
					continue
				}
				if m.PathDistance(x, z) < 0.6 {
					continue
				}
				y := m.HeightAt(x, z)
				if y < m.WaterAt(x, z)+0.05 {
					continue
				}
				m.Tufts = append(m.Tufts, Tuft{
					Pos:   Vec3{X: x, Y: y, Z: z},
					Scale: r.rangeFloat(0.72, 1.08),
					RotY:  r.rangeFloat(0, 2*math.Pi),
					Kind:  2,
					Color: pickColor(&r, colors...),
				})
			}
		}
	}
}
