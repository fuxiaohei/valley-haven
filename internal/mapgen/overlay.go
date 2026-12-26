package mapgen

import "valleyhaven/internal/build"

// This file applies the construction domain (internal/build) to a live Map:
// resolving painted sites into footprints, clearing/marking natural props and
// repainting the affected albedo tiles. Construction rules and geometry live in
// internal/build; mapgen only owns world mutation and terrain painting.

// buildWorld snapshots the placement view over this map.
func (m *Map) buildWorld() build.World {
	return build.World{Field: m, Structures: m.Structures, HalfExtent: m.layout().Half}
}

func (m *Map) cellDry(c build.GridCell) bool { return build.CellDry(m, c) }

// CellBuildable reports whether a cell may be painted for a cottage.
func (m *Map) CellBuildable(c build.GridCell) bool { return m.buildWorld().CellBuildable(c) }

// CellFarmable reports whether one cell can be painted as farmland.
func (m *Map) CellFarmable(c build.GridCell) bool { return m.buildWorld().CellFarmable(c) }

// CellRoadable reports whether one cell can be painted as a dirt path.
func (m *Map) CellRoadable(c build.GridCell) bool { return m.buildWorld().CellRoadable(c) }

// CellPlaceable reports whether a single cell can be painted for kind.
func (m *Map) CellPlaceable(c build.GridCell, kind build.StructureKind) bool {
	return m.buildWorld().CellPlaceable(c, kind)
}

// PlacementCheck snapshots the obstacle index once per map revision.
func (m *Map) PlacementCheck(kind build.StructureKind) func(build.GridCell) bool {
	return m.buildWorld().PlacementCheck(kind)
}

// CanPlaceStructure dispatches placement validation by structure kind.
func (m *Map) CanPlaceStructure(site build.StructureSite) bool {
	return m.buildWorld().CanPlaceStructure(site)
}

// applySites resolves player-placed structures for a full generation.
func (m *Map) applySites() {
	m.applyStructureSites(m.Params.Sites)
}

func (m *Map) applyStructureSites(s *build.Sites) {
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

func (m *Map) resolveStructure(ss build.StructureSite) build.Structure {
	return build.ResolveStructure(m, m.Structures, ss)
}

func countStructures(structures []build.Structure, kind build.StructureKind) int {
	n := 0
	for i := range structures {
		if structures[i].Kind == kind {
			n++
		}
	}
	return n
}

// PlaceStructure appends one building, farm or road overlay to the live map
// without regenerating terrain. A cottage yard clears trees, bushes, rocks and
// flowers inside its fence and thins non-flower weeds to about half; a farm
// clears every natural prop inside its polygon and paints wheat in its place;
// a road clears props in its path and paints a ragged dirt track. All three
// return the affected albedo tile indices so the renderer can upload just those
// tiles, and props outside the new area keep their order and position.
func (m *Map) PlaceStructure(site build.StructureSite) (build.Structure, []int, bool) {
	if !m.CanPlaceStructure(site) {
		return build.Structure{}, nil, false
	}
	site.Cells = build.NormalizeCells(site.Cells)
	st := m.resolveStructure(site)
	m.Structures = append(m.Structures, st)
	var dirty []int
	switch site.Kind {
	case build.StructureCottage:
		newYard := &m.Structures[len(m.Structures)-1]
		m.clearYardProps(newYard)
		m.refreshPropStats()
		m.Stats.Buildings = countStructures(m.Structures, build.StructureCottage)
		dirty = m.repaintStructureAlbedo(newYard)
	case build.StructureFarm:
		newFarm := &m.Structures[len(m.Structures)-1]
		m.clearFarmProps(newFarm)
		m.refreshPropStats()
		m.Stats.Fields = countStructures(m.Structures, build.StructureFarm)
		dirty = m.repaintStructureAlbedo(newFarm)
	case build.StructureRoad:
		newRoad := &m.Structures[len(m.Structures)-1]
		m.clearRoadProps(newRoad)
		m.refreshPropStats()
		m.Stats.Roads = countStructures(m.Structures, build.StructureRoad)
		dirty = m.repaintStructureAlbedo(newRoad)
	}
	st = m.Structures[len(m.Structures)-1]
	return st, dirty, true
}

// StructureKey hashes overlays of one kind so renderers can rebuild only the
// matching asset batch. Farm keys include the season for seasonal wheat colors.
func (m *Map) StructureKey(kind build.StructureKind) uint64 {
	h := uint64(0xb1d1a9c3e5f7) ^ uint64(kind)*0x9d3f
	if kind == build.StructureFarm {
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
		h = build.HashBoundaryOptions(h, st.Boundary)
		h = keyMix(h, uint64(len(st.Cells)))
		for _, c := range st.Cells {
			h = keyMix(h, uint64(uint32(c.X))<<32|uint64(uint32(c.Z)))
		}
		if st.Kind == build.StructureCottage {
			for _, hut := range st.Huts {
				h = keyFloat(h, hut.Pos.X)
				h = keyFloat(h, hut.Pos.Y)
				h = keyFloat(h, hut.Pos.Z)
				h = keyFloat(h, hut.Right.X)
				h = keyFloat(h, hut.Right.Z)
				h = keyFloat(h, hut.Width)
				h = keyFloat(h, hut.Depth)
				h = keyMix(h, hut.Seed)
			}
		}
	}
	return h
}
