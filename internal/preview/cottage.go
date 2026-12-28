package preview

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/build"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
)

// flatField is the level showcase pad the cottage preview stands on.
type flatField struct{}

func (flatField) HeightAt(x, z float32) float32 { return 0 }
func (flatField) WaterAt(x, z float32) float32  { return -1 }
func (flatField) SlopeAt(x, z float32) float32  { return 0 }

// previewCottageStructure randomly picks a fenced yard footprint and a
// component seed each shuffle. The footprint drives the fence polygon, gate
// and post placement; the seed drives the hut layout, door count, porch,
// chimney and board/thatch variation.
func previewCottageStructure(seed uint64) build.Structure {
	rng := mesh.Rand{State: seed*0x9e3779b1 + 0x7a11}
	presets := [...]struct{ w, d int }{
		{4, 5}, {5, 4}, {5, 5}, {6, 5}, {6, 6}, {7, 5}, {7, 6}, {8, 6},
	}
	dim := presets[int(rng.Range(0, float32(len(presets))))%len(presets)]
	minX, maxX := -(dim.w / 2), dim.w-dim.w/2-1
	minZ, maxZ := -(dim.d / 2), dim.d-dim.d/2-1
	corners := [][2]int{{minX, minZ}, {maxX, minZ}, {maxX, maxZ}, {minX, maxZ}}
	// Drop zero to two corners so the fence outline varies as well as its size.
	cuts := int(rng.Range(0, 3)) % 3
	if cuts > len(corners) {
		cuts = len(corners)
	}
	cut := map[[2]int]bool{}
	if cuts > 0 {
		start := int(rng.Range(0, float32(len(corners)))) % len(corners)
		step := 1
		if cuts == 2 && rng.Range(0, 1) < 0.5 {
			step = 2
		}
		for i := 0; i < cuts; i++ {
			cut[corners[(start+i*step)%len(corners)]] = true
		}
	}
	cells := make([]build.GridCell, 0, dim.w*dim.d)
	for z := minZ; z <= maxZ; z++ {
		for x := minX; x <= maxX; x++ {
			if cut[[2]int{x, z}] {
				continue
			}
			cells = append(cells, build.GridCell{X: x, Z: z})
		}
	}
	site, ok := build.NewStructureSite(build.StructureCottage, cells)
	if !ok {
		site, _ = build.NewStructureSite(build.StructureCottage, []build.GridCell{
			{X: -1, Z: -2}, {X: 0, Z: -2}, {X: 1, Z: -2},
			{X: -1, Z: -1}, {X: 0, Z: -1}, {X: 1, Z: -1},
			{X: -1, Z: 0}, {X: 0, Z: 0}, {X: 1, Z: 0},
			{X: -1, Z: 1}, {X: 0, Z: 1}, {X: 1, Z: 1},
			{X: -1, Z: 2}, {X: 0, Z: 2}, {X: 1, Z: 2},
		})
	}
	componentSeed := (rng.Next() ^ seed*0xbf58476d) + 1
	var st build.Structure
	for attempt := uint64(0); attempt < 8; attempt++ {
		site.Seed = componentSeed + attempt*137
		st = build.ResolveStructure(flatField{}, nil, site)
		if len(st.Huts) > 0 {
			break
		}
	}
	return st
}

func cottageYardMesh(seed uint64, structures kit.StructureSet) *mesh.PropMesh {
	st := previewCottageStructure(seed)
	yardMesh := &mesh.PropMesh{}
	structures.AppendYard(yardMesh, &st, func(x, z float32) float32 { return 0 }, true)
	// Center the whole yard at the preview origin regardless of cell parity.
	for i := range yardMesh.Vertices {
		yardMesh.Vertices[i].Pos.X -= st.Pos.X
		yardMesh.Vertices[i].Pos.Z -= st.Pos.Z
	}
	return yardMesh
}

func cottageScene(seed uint64, pal seasonPalette, structures kit.StructureSet) []Batch {
	yardMesh := cottageYardMesh(seed, structures)
	white := mesh.LinearInstanceColor([3]float32{1, 1, 1})
	structureMat := math3d.Vec4{Z: 1, W: 1}
	identity := identityTransform()
	ground := pairedGroundBatch(nil, pal)
	return []Batch{
		ground,
		{
			Label:      "cottage",
			Mesh:       yardMesh,
			Transforms: []math3d.Mat4{identity},
			Colors:     []core.Color{white},
			Materials:  []math3d.Vec4{structureMat},
		},
	}
}
