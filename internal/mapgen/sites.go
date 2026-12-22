package mapgen

import (
	"math"
	"sort"
)

// BuildingModule is the side length in world units of one placement module.
// Both cottages and farms are painted as connected sets of these grid cells.
const (
	BuildingModule  = float32(1.5)
	CottageMinCells = 2
	CottageMaxCells = 80
	FarmMinCells    = 2
	FarmMaxCells    = 120
)

// GridCell is one module square on the world placement grid: cell (X,Z) covers
// [X*M,(X+1)*M] x [Z*M,(Z+1)*M].
type GridCell struct {
	X, Z int
}

// StructureKind identifies which asset/rule set a painted structure uses.
type StructureKind uint8

const (
	StructureCottage StructureKind = iota
	StructureFarm
)

func (k StructureKind) String() string {
	switch k {
	case StructureCottage:
		return "cottage"
	case StructureFarm:
		return "farm"
	default:
		return "structure"
	}
}

// MinCells/MaxCells bound a painted footprint for the kind.
func (k StructureKind) MinCells() int {
	if k == StructureFarm {
		return FarmMinCells
	}
	return CottageMinCells
}

func (k StructureKind) MaxCells() int {
	if k == StructureFarm {
		return FarmMaxCells
	}
	return CottageMaxCells
}

// StructureSite is a player-painted footprint: a kind plus a connected set of
// module cells normalized in row-major order.
type StructureSite struct {
	Kind  StructureKind
	Cells []GridCell
	Seed  uint64
}

// Sites holds all user-placed structures. Values are immutable snapshots shared
// through Params.Sites; WithStructure clones and appends so an in-flight
// background generation keeps reading its own snapshot safely. Keeping Sites a
// pointer also preserves Params' comparability.
type Sites struct {
	Structures []StructureSite
}

// WithStructure returns a copy of s with site appended.
func (s *Sites) WithStructure(site StructureSite) *Sites {
	var next Sites
	if s != nil {
		next.Structures = append([]StructureSite(nil), s.Structures...)
	}
	next.Structures = append(next.Structures, site)
	return &next
}

// Structure is one resolved structure in a generated map. Pos is the center of
// the footprint bounding box at ground height; Width/Depth are bbox extents;
// Poly holds the outer boundary for farms (nil for cottages).
type Structure struct {
	Kind         StructureKind
	Pos          Vec3
	Cells        []GridCell
	Width, Depth float32
	Rot          float32
	Seed         uint64
	Poly         []Vec2
}

// hashStructureSites fingerprints one structure kind for cache checks.
// Structures are overlays and do not alter terrain or natural prop placement.
func hashStructureSites(h uint64, kind StructureKind, s *Sites) uint64 {
	if s == nil {
		return h
	}
	found := false
	for _, st := range s.Structures {
		if st.Kind != kind {
			continue
		}
		if !found {
			h = keyMix(h, 0x51a7e5c3^uint64(kind)*0x9e37)
			found = true
		}
		h = keyMix(h, st.Seed)
		h = keyMix(h, uint64(len(st.Cells)))
		for _, c := range st.Cells {
			h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
		}
	}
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

// NewStructureSite normalizes a painted cell set for kind and derives its
// deterministic seed. Connectivity/bounds are checked when placing.
func NewStructureSite(kind StructureKind, cells []GridCell) (StructureSite, bool) {
	norm := normalizeCells(cells)
	if len(norm) < kind.MinCells() || len(norm) > kind.MaxCells() {
		return StructureSite{}, false
	}
	seed := hashCells(norm) ^ (0x51a7 + uint64(kind)*0x9e3779b1)
	return StructureSite{Kind: kind, Cells: norm, Seed: seed}, true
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

// cellBoundaryLoops traces the outer (and hole) boundary loops of a cell set as
// ordered grid vertex coordinates. The largest-area loop is the outer rim.
func cellBoundaryLoops(cells []GridCell) [][][2]int {
	if len(cells) == 0 {
		return nil
	}
	outgoing := make(map[[2]int][][2]int, len(cells)*2)
	add := func(x, z, dx, dz int) {
		from := [2]int{x, z}
		outgoing[from] = append(outgoing[from], [2]int{x + dx, z + dz})
	}
	set := make(map[GridCell]struct{}, len(cells))
	for _, c := range cells {
		set[c] = struct{}{}
	}
	sorted := normalizeCells(cells)
	for _, c := range sorted {
		if _, ok := set[GridCell{X: c.X, Z: c.Z - 1}]; !ok {
			add(c.X, c.Z, 1, 0)
		}
		if _, ok := set[GridCell{X: c.X + 1, Z: c.Z}]; !ok {
			add(c.X+1, c.Z, 0, 1)
		}
		if _, ok := set[GridCell{X: c.X, Z: c.Z + 1}]; !ok {
			add(c.X+1, c.Z+1, -1, 0)
		}
		if _, ok := set[GridCell{X: c.X - 1, Z: c.Z}]; !ok {
			add(c.X, c.Z+1, 0, -1)
		}
	}
	var loops [][][2]int
	for len(outgoing) > 0 {
		// Start from the lexicographically smallest remaining vertex so the
		// returned polygon start/orientation is deterministic across runs.
		var start [2]int
		first := true
		for v := range outgoing {
			if first || v[0] < start[0] || (v[0] == start[0] && v[1] < start[1]) {
				start, first = v, false
			}
		}
		loop := [][2]int{start}
		cur := start
		for {
			outs := outgoing[cur]
			if len(outs) == 0 {
				break
			}
			next := outs[0]
			if len(outs) == 1 {
				delete(outgoing, cur)
			} else {
				outgoing[cur] = outs[1:]
			}
			if next == start {
				break
			}
			loop = append(loop, next)
			cur = next
		}
		if len(loop) >= 3 {
			loops = append(loops, loop)
		}
	}
	return loops
}

func polygonSignedAreaAbs(loop [][2]int) float64 {
	var sum float64
	for i := range loop {
		j := (i + 1) % len(loop)
		sum += float64(loop[i][0]*loop[j][1] - loop[j][0]*loop[i][1])
	}
	if sum < 0 {
		sum = -sum
	}
	return sum
}

// FarmPolygonForCells returns the outer boundary of a painted farm footprint
// in world XZ; the fence exactly follows the painted module region.
func FarmPolygonForCells(cells []GridCell) []Vec2 {
	loops := cellBoundaryLoops(cells)
	if len(loops) == 0 {
		return nil
	}
	best := loops[0]
	bestArea := polygonSignedAreaAbs(best)
	for _, l := range loops[1:] {
		if a := polygonSignedAreaAbs(l); a > bestArea {
			best, bestArea = l, a
		}
	}
	poly := make([]Vec2, len(best))
	for i, v := range best {
		poly[i] = Vec2{
			X: float32(v[0]) * BuildingModule,
			Z: float32(v[1]) * BuildingModule,
		}
	}
	return poly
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

// applySites resolves player-placed structures for a full generation.
func (m *Map) applySites() {
	m.applyStructureSites(m.Params.Sites)
}

func (m *Map) applyStructureSites(s *Sites) {
	if s == nil {
		return
	}
	for _, ss := range s.Structures {
		if len(ss.Cells) == 0 {
			continue
		}
		m.Structures = append(m.Structures, m.resolveStructure(ss))
	}
}

func (m *Map) resolveStructure(ss StructureSite) Structure {
	cells := normalizeCells(ss.Cells)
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
	st := Structure{
		Kind:  ss.Kind,
		Pos:   Vec3{X: cx, Y: m.HeightAt(cx, cz), Z: cz},
		Cells: cells,
		Width: w,
		Depth: d,
		Seed:  ss.Seed,
	}
	if ss.Kind == StructureFarm {
		st.Poly = FarmPolygonForCells(cells)
	}
	return st
}

func countStructures(structures []Structure, kind StructureKind) int {
	n := 0
	for i := range structures {
		if structures[i].Kind == kind {
			n++
		}
	}
	return n
}

// PlaceStructure appends one building or farm overlay to the live map without
// touching any other generated layer. For farms it also paints wheat stripes
// into the existing albedo pixels and returns the affected albedo tile indices
// so the renderer can upload just those tiles. Natural props never reshuffle.
func (m *Map) PlaceStructure(site StructureSite) (Structure, []int, bool) {
	if !m.CanPlaceStructure(site) {
		return Structure{}, nil, false
	}
	site.Cells = normalizeCells(site.Cells)
	st := m.resolveStructure(site)
	m.Structures = append(m.Structures, st)
	var dirty []int
	switch site.Kind {
	case StructureCottage:
		m.Stats.Buildings = countStructures(m.Structures, StructureCottage)
	case StructureFarm:
		m.Stats.Fields = len(m.Fields) + countStructures(m.Structures, StructureFarm)
		dirty = m.paintFarmAlbedo(&m.Structures[len(m.Structures)-1])
	}
	return st, dirty, true
}

// StructureKey hashes overlays of one kind so renderers can rebuild only the
// matching asset batch. Farm keys include the season for seasonal wheat colors.
func (m *Map) StructureKey(kind StructureKind) uint64 {
	h := uint64(0xb1d1a9c3e5f7) ^ uint64(kind)*0x9d3f
	if kind == StructureFarm {
		h = keyMix(h, uint64(m.Params.Season))
	}
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != kind {
			continue
		}
		h = keyFloat(h, st.Pos.X)
		h = keyFloat(h, st.Pos.Y)
		h = keyFloat(h, st.Pos.Z)
		h = keyFloat(h, st.Width)
		h = keyFloat(h, st.Depth)
		h = keyMix(h, st.Seed)
		h = keyMix(h, uint64(len(st.Cells)))
		for _, c := range st.Cells {
			h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
		}
	}
	return h
}

// CellInMap reports whether a module cell lies completely inside the map.
func CellInMap(c GridCell) bool { return cellFullyInMap(c) }

func cellSamplePoints(c GridCell) [5][2]float32 {
	x0 := float32(c.X) * BuildingModule
	z0 := float32(c.Z) * BuildingModule
	const inset = float32(0.12)
	const m = BuildingModule
	lo, hi := inset*m, (1-inset)*m
	mid := m * 0.5
	return [5][2]float32{
		{x0 + mid, z0 + mid},
		{x0 + lo, z0 + lo},
		{x0 + hi, z0 + lo},
		{x0 + hi, z0 + hi},
		{x0 + lo, z0 + hi},
	}
}

// cellDry reports whether the whole module cell is safely above the local
// water surface (sampled at the center and four inset corners).
func (m *Map) cellDry(c GridCell) bool {
	const clearance = float32(0.10)
	for _, p := range cellSamplePoints(c) {
		if m.HeightAt(p[0], p[1]) < m.WaterAt(p[0], p[1])+clearance {
			return false
		}
	}
	return true
}

func (m *Map) cottageCells() map[GridCell]struct{} {
	out := make(map[GridCell]struct{})
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != StructureCottage {
			continue
		}
		for _, c := range st.Cells {
			out[c] = struct{}{}
		}
	}
	return out
}

func (m *Map) farmCells() map[GridCell]struct{} {
	out := make(map[GridCell]struct{})
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != StructureFarm {
			continue
		}
		for _, c := range st.Cells {
			out[c] = struct{}{}
		}
	}
	return out
}

// CellBuildable reports whether a cell may be painted for a cottage: inside
// the map, dry, and not occupied by another cottage.
func (m *Map) CellBuildable(c GridCell) bool {
	if !cellFullyInMap(c) || !m.cellDry(c) {
		return false
	}
	for i := range m.Structures {
		st := &m.Structures[i]
		if st.Kind != StructureCottage {
			continue
		}
		for _, bc := range st.Cells {
			if bc == c {
				return false
			}
		}
	}
	return true
}

func (m *Map) farmObstacleMaps() (natural, buildings, farms map[GridCell]struct{}) {
	natural = make(map[GridCell]struct{}, len(m.Trees)+len(m.Bushes)+len(m.Rocks))
	for i := range m.Trees {
		t := &m.Trees[i]
		natural[BuildingCellAt(t.Pos.X, t.Pos.Z)] = struct{}{}
	}
	for i := range m.Bushes {
		b := &m.Bushes[i]
		natural[BuildingCellAt(b.Pos.X, b.Pos.Z)] = struct{}{}
	}
	for i := range m.Rocks {
		rk := &m.Rocks[i]
		natural[BuildingCellAt(rk.Pos.X, rk.Pos.Z)] = struct{}{}
	}
	buildings = make(map[GridCell]struct{}, 16)
	farms = make(map[GridCell]struct{}, 16)
	for i := range m.Structures {
		st := &m.Structures[i]
		switch st.Kind {
		case StructureCottage:
			for _, c := range st.Cells {
				buildings[c] = struct{}{}
			}
		case StructureFarm:
			for _, c := range st.Cells {
				farms[c] = struct{}{}
			}
		}
	}
	return
}

func (m *Map) cellFarmBlocked(c GridCell, natural, buildings, farms map[GridCell]struct{}) bool {
	if !cellFullyInMap(c) || !m.cellDry(c) {
		return true
	}
	if _, ok := natural[c]; ok {
		return true
	}
	if _, ok := buildings[c]; ok {
		return true
	}
	if _, ok := farms[c]; ok {
		return true
	}
	x, z := BuildingCellCenter(c)
	if m.SampleGrid(m.Slope, x, z) > 1.25 {
		return true
	}
	for _, p := range cellSamplePoints(c) {
		if m.PathDistance(p[0], p[1]) < 0.85 {
			return true
		}
		if m.FieldAt(p[0], p[1], 0.06) != nil {
			return true
		}
	}
	return false
}

// CellFarmable reports whether one cell can be painted as farmland: dry, clear
// of trees/bushes/rocks, cottages, existing fields/farms, and off trails.
func (m *Map) CellFarmable(c GridCell) bool {
	natural, buildings, farms := m.farmObstacleMaps()
	return !m.cellFarmBlocked(c, natural, buildings, farms)
}

// CellPlaceable reports whether a single cell can be painted for kind.
func (m *Map) CellPlaceable(c GridCell, kind StructureKind) bool {
	if kind == StructureFarm {
		return m.CellFarmable(c)
	}
	return m.CellBuildable(c)
}

func (m *Map) canPlaceCottage(cells []GridCell) bool {
	if len(cells) < CottageMinCells || len(cells) > CottageMaxCells || !cellsConnected(cells) {
		return false
	}
	for _, c := range cells {
		if !m.CellBuildable(c) {
			return false
		}
	}
	return true
}

func (m *Map) canPlaceFarm(cells []GridCell) bool {
	if len(cells) < FarmMinCells || len(cells) > FarmMaxCells || !cellsConnected(cells) {
		return false
	}
	natural, buildings, farms := m.farmObstacleMaps()
	for _, c := range cells {
		if m.cellFarmBlocked(c, natural, buildings, farms) {
			return false
		}
	}
	return true
}

// CanPlaceStructure dispatches placement validation by structure kind.
func (m *Map) CanPlaceStructure(site StructureSite) bool {
	cells := normalizeCells(site.Cells)
	switch site.Kind {
	case StructureFarm:
		return m.canPlaceFarm(cells)
	default:
		return m.canPlaceCottage(cells)
	}
}

// paintFarmAlbedo overlays wheat stripes for farm st onto the existing albedo
// pixels inside its polygon, returning affected tile indices.
func (m *Map) paintFarmAlbedo(st *Structure) []int {
	size := m.AlbedoResolution()
	if size <= 0 || len(m.Albedo) != size*size*4 || len(st.Poly) < 3 {
		return nil
	}
	seed := m.Params.Seed
	cWheat, cWheat2 := fieldWheatColors(m.Params.Season)
	minX, minZ, maxX, maxZ := polyBounds(st.Poly)
	px0 := int((minX+WorldHalf)/WorldSize*float32(size)) - 1
	px1 := int((maxX+WorldHalf)/WorldSize*float32(size)) + 1
	pz0 := int((minZ+WorldHalf)/WorldSize*float32(size)) - 1
	pz1 := int((maxZ+WorldHalf)/WorldSize*float32(size)) + 1
	if px0 < 0 {
		px0 = 0
	}
	if pz0 < 0 {
		pz0 = 0
	}
	if px1 >= size {
		px1 = size - 1
	}
	if pz1 >= size {
		pz1 = size - 1
	}
	grid := AlbedoTileGrid
	if size%grid != 0 {
		grid = 1
	}
	tilePx := size / grid
	if tilePx < 1 {
		tilePx = 1
	}
	dirty := make(map[int]struct{})
	for py := pz0; py <= pz1; py++ {
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * WorldHalf
		for px := px0; px <= px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			x := u * WorldHalf
			if !pointInPoly(x, z, st.Poly) {
				continue
			}
			dist := polygonEdgeDistance(x, z, st.Poly)
			fade := 0.52 + 0.48*smoothstep(0, 0.32, dist)
			lx, lz := x-st.Pos.X, z-st.Pos.Z
			nFine := valueNoise(x*0.55+3.3, z*0.55+8.1, seed^0x303)
			s := 0.5 + 0.5*float32(math.Sin(float64((lx*1.1+lz*0.35)*3.4)))
			fc := mixRGB(cWheat, cWheat2, s*0.8+0.1*(nFine-0.5))
			furrow := float32(math.Abs(math.Sin(float64((lx*1.1 + lz*0.35) * 5.2))))
			if furrow < 0.22 {
				fc = rgb{r: fc.r * 0.88, g: fc.g * 0.86, b: fc.b * 0.80}
			}
			i := (py*size + px) * 4
			baseCol := rgb{float32(m.Albedo[i]) / 255, float32(m.Albedo[i+1]) / 255, float32(m.Albedo[i+2]) / 255}
			out := mixRGB(baseCol, fc, fade*0.93)
			m.Albedo[i] = colorByte(out.r)
			m.Albedo[i+1] = colorByte(out.g)
			m.Albedo[i+2] = colorByte(out.b)
			m.Albedo[i+3] = 0
			tx, ty := px/tilePx, py/tilePx
			if tx >= grid {
				tx = grid - 1
			}
			if ty >= grid {
				ty = grid - 1
			}
			dirty[ty*grid+tx] = struct{}{}
		}
	}
	tiles := make([]int, 0, len(dirty))
	for ti := range dirty {
		tiles = append(tiles, ti)
	}
	sort.Ints(tiles)
	return tiles
}

func polyBounds(poly []Vec2) (minX, minZ, maxX, maxZ float32) {
	minX, minZ = poly[0].X, poly[0].Z
	maxX, maxZ = minX, minZ
	for _, p := range poly[1:] {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Z < minZ {
			minZ = p.Z
		}
		if p.Z > maxZ {
			maxZ = p.Z
		}
	}
	return
}

// FarmWheat returns deterministic golden wheat-stalk instances inside a farm
// structure. The renderer draws them as a separate instanced batch.
func (m *Map) FarmWheat(st *Structure) []Tuft {
	if st == nil || st.Kind != StructureFarm || len(st.Poly) < 3 {
		return nil
	}
	colors := []uint32{0xe8b94f, 0xf2cb68, 0xd9a94b, 0xedc25b, 0xdca843}
	switch m.Params.Season {
	case SeasonEarlyWinter:
		colors = []uint32{0xc9b27a, 0xb8a36e, 0xd6c08a, 0xc2ad76}
	case SeasonDeepWinter:
		colors = []uint32{0xe8e4d5, 0xdcd7c6, 0xf0ece0, 0xe2ddcc}
	}
	var out []Tuft
	const step = float32(0.68)
	r := newRNG(st.Seed ^ 0x57841c)
	minX, minZ, maxX, maxZ := polyBounds(st.Poly)
	for gz := minZ + 0.28; gz <= maxZ-0.24; gz += step {
		for gx := minX + 0.28; gx <= maxX-0.24; gx += step {
			x := gx + r.rangeFloat(-step*0.34, step*0.34)
			z := gz + r.rangeFloat(-step*0.34, step*0.34)
			if !pointInPoly(x, z, st.Poly) || polygonEdgeDistance(x, z, st.Poly) < 0.34 {
				continue
			}
			if m.PathDistance(x, z) < 0.6 {
				continue
			}
			y := m.HeightAt(x, z)
			if y < m.WaterAt(x, z)+0.05 {
				continue
			}
			out = append(out, Tuft{
				Pos:   Vec3{X: x, Y: y, Z: z},
				Scale: r.rangeFloat(0.72, 1.08),
				RotY:  r.rangeFloat(0, 2*math.Pi),
				Kind:  2,
				Color: pickColor(&r, colors...),
			})
		}
	}
	return out
}
