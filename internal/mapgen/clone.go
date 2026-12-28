package mapgen

import (
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
)

// Clone returns a deep copy of m suitable for callers that will mutate the map
// (incremental placement, painting, stats refresh). Immutable Sites snapshots
// are copied structurally so later site overlays cannot alias the source.
func (m *Map) Clone() *Map {
	if m == nil {
		return nil
	}
	out := *m
	out.Palette = m.Palette.Clone()
	out.Params.Sites = cloneSites(m.Params.Sites)
	out.WaterSurface = cloneFloats(m.WaterSurface)
	out.Passes = append([]Pass(nil), m.Passes...)
	out.Rivers = append([]River(nil), m.Rivers...)
	out.Heights = cloneFloats(m.Heights)
	out.Slope = cloneFloats(m.Slope)
	out.Moisture = cloneFloats(m.Moisture)
	out.Forest = cloneFloats(m.Forest)
	out.Rim = cloneFloats(m.Rim)
	out.Lake = cloneFloats(m.Lake)
	out.bankDistance = cloneFloats(m.bankDistance)
	out.Albedo = append([]byte(nil), m.Albedo...)
	out.WaterMap = append([]byte(nil), m.WaterMap...)
	out.Trees = append([]Tree(nil), m.Trees...)
	out.NaturalTrees = append([]Tree(nil), m.NaturalTrees...)
	out.Rocks = append([]Rock(nil), m.Rocks...)
	out.Bushes = append([]Bush(nil), m.Bushes...)
	out.Tufts = append([]Tuft(nil), m.Tufts...)
	out.Structures = make([]build.Structure, len(m.Structures))
	for i, st := range m.Structures {
		st.Cells = append([]build.GridCell(nil), st.Cells...)
		st.Poly = append([]geom.Vec2(nil), st.Poly...)
		st.Huts = append([]build.Cottage(nil), st.Huts...)
		out.Structures[i] = st
	}
	out.cancelled = nil
	return &out
}

func cloneFloats(s []float32) []float32 {
	if s == nil {
		return nil
	}
	return append([]float32(nil), s...)
}

func cloneSites(s *build.Sites) *build.Sites {
	if s == nil {
		return nil
	}
	out := &build.Sites{Structures: make([]build.StructureSite, len(s.Structures))}
	for i, site := range s.Structures {
		site.Cells = append([]build.GridCell(nil), site.Cells...)
		out.Structures[i] = site
	}
	return out
}
