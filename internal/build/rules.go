package build

import "valleyhaven/internal/geom"

// Field is the terrain query surface construction rules need. A generated map
// implements it; pure rule tests can substitute a flat field.
type Field interface {
	HeightAt(x, z float32) float32
	WaterAt(x, z float32) float32
	SlopeAt(x, z float32) float32
}

// World is the placement view over a terrain field and its already-built
// structures. It has no mutable map state of its own.
type World struct {
	Field      Field
	Structures []Structure
	HalfExtent float32
}

func cellFullyInMap(c GridCell, half float32) bool {
	margin := half * 0.99
	x0 := float32(c.X) * BuildingModule
	z0 := float32(c.Z) * BuildingModule
	x1 := x0 + BuildingModule
	z1 := z0 + BuildingModule
	return x0 >= -margin && x1 <= margin && z0 >= -margin && z1 <= margin
}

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

// CellDry reports whether the whole module cell is safely above the local
// water surface (sampled at the center and four inset corners).
func CellDry(field Field, c GridCell) bool {
	const clearance = float32(0.10)
	for _, p := range cellSamplePoints(c) {
		if field.HeightAt(p[0], p[1]) < field.WaterAt(p[0], p[1])+clearance {
			return false
		}
	}
	return true
}

func (w World) cellDry(c GridCell) bool { return CellDry(w.Field, c) }

func (w World) cellInMap(c GridCell) bool { return cellFullyInMap(c, w.HalfExtent) }

// CellBuildable reports whether a cell may be painted for a cottage: inside
// the map, dry, and not occupied by another cottage or a road.
func (w World) CellBuildable(c GridCell) bool {
	if !w.cellInMap(c) || !w.cellDry(c) {
		return false
	}
	for i := range w.Structures {
		st := &w.Structures[i]
		if st.Kind != StructureCottage && st.Kind != StructureRoad {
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

func (w World) farmObstacleMaps() (buildings, farms map[GridCell]struct{}) {
	buildings = make(map[GridCell]struct{}, 16)
	farms = make(map[GridCell]struct{}, 16)
	for i := range w.Structures {
		st := &w.Structures[i]
		switch st.Kind {
		case StructureCottage:
			for _, c := range st.Cells {
				buildings[c] = struct{}{}
			}
		case StructureFarm:
			for _, c := range st.Cells {
				farms[c] = struct{}{}
			}
		case StructureRoad:
			for _, c := range st.Cells {
				buildings[c] = struct{}{}
			}
		}
	}
	return
}

func (w World) cellFarmBlocked(c GridCell, buildings, farms map[GridCell]struct{}) bool {
	if !w.cellInMap(c) || !w.cellDry(c) {
		return true
	}
	if _, ok := buildings[c]; ok {
		return true
	}
	if _, ok := farms[c]; ok {
		return true
	}
	x, z := BuildingCellCenter(c)
	if w.Field.SlopeAt(x, z) > 1.25 {
		return true
	}
	return false
}

// CellFarmable reports whether one cell can be painted as farmland: dry, in
// bounds, not overlapping a cottage or existing farm, and not too steep.
// Natural trees, bushes, rocks and ground cover no longer block farmland; they
// are cleared and replaced by crops when the farm is placed.
func (w World) CellFarmable(c GridCell) bool {
	buildings, farms := w.farmObstacleMaps()
	return !w.cellFarmBlocked(c, buildings, farms)
}

func (w World) roadObstacleMaps() map[GridCell]struct{} {
	out := make(map[GridCell]struct{}, 32)
	for i := range w.Structures {
		st := &w.Structures[i]
		if st.Kind != StructureCottage && st.Kind != StructureFarm {
			continue
		}
		for _, c := range st.Cells {
			out[c] = struct{}{}
		}
	}
	return out
}

func (w World) cellRoadBlocked(c GridCell, occupied map[GridCell]struct{}) bool {
	if !w.cellInMap(c) || !w.cellDry(c) {
		return true
	}
	_, blocked := occupied[c]
	return blocked
}

// CellRoadable reports whether one 1×1 cell can be painted as a dirt path:
// inside the map, dry, and outside cottages/farms. Natural props, slopes and
// existing roads do not block it; natural props inside the path are cleared.
func (w World) CellRoadable(c GridCell) bool {
	return !w.cellRoadBlocked(c, w.roadObstacleMaps())
}

// PlacementCheck snapshots the costly farm/road obstacle index once per map
// revision, rather than rebuilding it for every cell under a moving brush.
func (w World) PlacementCheck(kind StructureKind) func(GridCell) bool {
	switch kind {
	case StructureFarm:
		buildings, farms := w.farmObstacleMaps()
		return func(c GridCell) bool { return !w.cellFarmBlocked(c, buildings, farms) }
	case StructureRoad:
		occupied := w.roadObstacleMaps()
		return func(c GridCell) bool { return !w.cellRoadBlocked(c, occupied) }
	default:
		return w.CellBuildable
	}
}

// CellPlaceable reports whether a single cell can be painted for kind.
func (w World) CellPlaceable(c GridCell, kind StructureKind) bool {
	switch kind {
	case StructureFarm:
		return w.CellFarmable(c)
	case StructureRoad:
		return w.CellRoadable(c)
	default:
		return w.CellBuildable(c)
	}
}

func (w World) canPlaceCottage(cells []GridCell) bool {
	if len(cells) < CottageMinCells || len(cells) > CottageMaxCells || !CellsConnected(cells) {
		return false
	}
	for _, c := range cells {
		if !w.CellBuildable(c) {
			return false
		}
	}
	return true
}

func (w World) canPlaceFarm(cells []GridCell) bool {
	if len(cells) < FarmMinCells || len(cells) > FarmMaxCells || !CellsConnected(cells) {
		return false
	}
	buildings, farms := w.farmObstacleMaps()
	for _, c := range cells {
		if w.cellFarmBlocked(c, buildings, farms) {
			return false
		}
	}
	return true
}

func (w World) canPlaceRoad(cells []GridCell) bool {
	if len(cells) < RoadMinCells || len(cells) > RoadMaxCells || !CellsConnected(cells) {
		return false
	}
	occupied := w.roadObstacleMaps()
	for _, c := range cells {
		if w.cellRoadBlocked(c, occupied) {
			return false
		}
	}
	return true
}

// CanPlaceStructure dispatches placement validation by structure kind.
func (w World) CanPlaceStructure(site StructureSite) bool {
	cells := NormalizeCells(site.Cells)
	switch site.Kind {
	case StructureFarm:
		return w.canPlaceFarm(cells)
	case StructureRoad:
		return w.canPlaceRoad(cells)
	default:
		return w.canPlaceCottage(cells)
	}
}

// ResolveStructure turns one painted site into its world-space footprint,
// boundary polygon and (for cottages) laid-out roofs oriented toward existing
// roads. The caller appends the result to its structure list afterwards.
func ResolveStructure(field Field, existing []Structure, site StructureSite) Structure {
	cells := NormalizeCells(site.Cells)
	if len(cells) == 0 {
		return Structure{}
	}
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
	opts := site.Boundary
	if opts.Smooth {
		opts = opts.normalized()
	} else {
		opts = BoundaryOptions{}
	}
	st := Structure{
		Kind:     site.Kind,
		Pos:      geom.Vec3{X: cx, Y: field.HeightAt(cx, cz), Z: cz},
		Cells:    cells,
		Width:    w,
		Depth:    d,
		Seed:     site.Seed,
		Boundary: opts,
		Poly:     StructurePolygonForCells(cells, opts),
	}
	if st.Kind == StructureCottage {
		st.Huts = layoutYard(field, &st)
		OrientCottageToRoads(&st, existing)
	}
	return st
}
