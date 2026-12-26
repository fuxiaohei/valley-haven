// Package build owns Valleyhaven's construction domain: player-painted sites,
// structure footprints and boundaries, placement rules, yard layout, road
// orientation and grid brush helpers. It is pure Go and does not depend on
// mapgen, rendering, assets or NSGo.
package build

import (
	"math"
	"sort"

	"valleyhaven/internal/geom"
)

// BuildingModule is the side length in world units of one placement module.
// Both cottages and farms are painted as connected sets of these grid cells.
const (
	BuildingModule  = float32(1.5)
	CottageMinCells = 2
	CottageMaxCells = 80
	FarmMinCells    = 2
	FarmMaxCells    = 120
	RoadMinCells    = 1
	RoadMaxCells    = 600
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
	StructureRoad
)

func (k StructureKind) String() string {
	switch k {
	case StructureCottage:
		return "cottage"
	case StructureFarm:
		return "farm"
	case StructureRoad:
		return "road"
	default:
		return "structure"
	}
}

// MinCells/MaxCells bound a painted footprint for the kind.
func (k StructureKind) MinCells() int {
	switch k {
	case StructureFarm:
		return FarmMinCells
	case StructureRoad:
		return RoadMinCells
	default:
		return CottageMinCells
	}
}

func (k StructureKind) MaxCells() int {
	switch k {
	case StructureFarm:
		return FarmMaxCells
	case StructureRoad:
		return RoadMaxCells
	default:
		return CottageMaxCells
	}
}

// BoundaryOptions controls how painted module cells become a structure's final
// outline. Kinds can opt in/out; Smooth turns the staircase cell union into the
// shared rounded/organic polygon used by preview, mesh walls, fences and crops.
type BoundaryOptions struct {
	Smooth     bool
	Organic    bool
	CornerCuts int     // Chaikin passes; 0 uses the default (2)
	Simplify   float32 // RDP tolerance in meters; 0 uses the default (0.075)
}

func (o BoundaryOptions) normalized() BoundaryOptions {
	if o.CornerCuts <= 0 {
		o.CornerCuts = 2
	}
	if o.CornerCuts > 4 {
		o.CornerCuts = 4
	}
	if o.Simplify <= 0 {
		o.Simplify = 0.075
	}
	return o
}

// DefaultBoundary is the per-kind switch: cottages and farms use smooth organic
// outlines, roads keep their exact 1×1 module cells, and explicit sites can
// pass Smooth:false to keep strict 90-degree grid edges.
func (k StructureKind) DefaultBoundary() BoundaryOptions {
	switch k {
	case StructureCottage, StructureFarm:
		return BoundaryOptions{Smooth: true, Organic: true, CornerCuts: 3, Simplify: 0.015}
	default:
		return BoundaryOptions{}
	}
}

// StructureSite is a player-painted footprint: a kind plus a connected set of
// module cells normalized in row-major order.
type StructureSite struct {
	Kind     StructureKind
	Cells    []GridCell
	Seed     uint64
	Boundary BoundaryOptions
}

// Sites holds all user-placed structures. Values are immutable snapshots shared
// through map parameters; WithStructure clones and appends so an in-flight
// background generation keeps reading its own snapshot safely.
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
// Poly is the world-space rim shared by preview, fences and crops.
type Structure struct {
	Kind         StructureKind
	Pos          geom.Vec3
	Cells        []GridCell
	Width, Depth float32
	Rot          float32
	Seed         uint64
	Boundary     BoundaryOptions
	Poly         []geom.Vec2
	Huts         []Cottage // roof footprints inside a fenced residential plot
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

// NormalizeCells removes duplicates and sorts cells in row-major order.
func NormalizeCells(cells []GridCell) []GridCell {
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

// NewStructureSite normalizes a painted cell set for kind and derives its
// deterministic seed. Connectivity/bounds are checked when placing.
func NewStructureSite(kind StructureKind, cells []GridCell) (StructureSite, bool) {
	return NewStructureSiteWithBoundary(kind, cells, kind.BrushBoundary(cells))
}

// NewStructureSiteWithBoundary creates a site with explicit boundary options
// (e.g. Smooth:false for a future grid-locked building type).
func NewStructureSiteWithBoundary(kind StructureKind, cells []GridCell, boundary BoundaryOptions) (StructureSite, bool) {
	norm := NormalizeCells(cells)
	if len(norm) < kind.MinCells() || len(norm) > kind.MaxCells() {
		return StructureSite{}, false
	}
	if boundary.Smooth {
		boundary = boundary.normalized()
	} else {
		boundary = BoundaryOptions{}
	}
	seed := hashCells(norm) ^ (0x51a7 + uint64(kind)*0x9e3779b1)
	return StructureSite{Kind: kind, Cells: norm, Seed: seed, Boundary: boundary}, true
}

// CellsConnected reports whether the cells form one 4-connected polyomino.
func CellsConnected(cells []GridCell) bool {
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

// BrushBoundary keeps small cottage plots close to their grid rim so
// a 4.2 m roof has clearance on a 4.5 m plot.
func (k StructureKind) BrushBoundary(cells []GridCell) BoundaryOptions {
	opts := k.DefaultBoundary()
	if k == StructureCottage && len(NormalizeCells(cells)) <= 16 {
		opts.Organic = false
		opts.CornerCuts = 1
	}
	return opts
}
