package mapgen

import (
	"math"
	"sort"
	"valleyhaven/internal/build"
)

// paintBaseTile paints the untouched natural ground for [px0,px1) × [py0,py1).
// Full generation and incremental structure placement share this exact routine.
func paintBaseTile(albedo []byte, size int, m *Map, gp *groundStyle, px0, py0, px1, py1 int, aborted func() bool) bool {
	for py := py0; py < py1; py++ {
		if aborted != nil && py&15 == 0 && aborted() {
			return false
		}
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * WorldHalf
		for px := px0; px < px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			col, detailMask := gp.pixel(m, u*WorldHalf, z)
			i := (py*size + px) * 4
			albedo[i+0] = colorByte(col.r)
			albedo[i+1] = colorByte(col.g)
			albedo[i+2] = colorByte(col.b)
			albedo[i+3] = colorByte(detailMask)
		}
	}
	return true
}

// paintTuftShadowsTile applies remaining tuft contact shadows in asc order,
// clipped to the inclusive-exclusive tile rectangle [px0,px1) × [py0,py1).
func paintTuftShadowsTile(albedo []byte, size int, m *Map, gp *groundStyle, px0, py0, px1, py1 int) {
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		radius := float32(0.24) * t.Scale
		paintSoftShadow(albedo, size, t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, gp.shadowTint, px0, py0, px1, py1)
	}
}

// paintFreshTile rebuilds one complete albedo tile from current map state:
// natural ground, yard/farm overlays, remaining tuft shadows and dirt roads.
// Full generation and incremental repaints share this exact order.
func paintFreshTile(albedo []byte, size int, m *Map, gp *groundStyle, fields []tileField, yards []yardField, look farmLook, seed uint64, roads map[build.GridCell]struct{}, seams []gateSeam, tx, ty, tilePx int) {
	px0, py0 := tx*tilePx, ty*tilePx
	px1, py1 := px0+tilePx, py0+tilePx
	paintBaseTile(albedo, size, m, gp, px0, py0, px1, py1, nil)
	paintYardTile(albedo, size, m, yards, px0, py0, px1, py1)
	paintFarmTile(albedo, size, m, fields, look, seed, px0, py0, px1, py1)
	paintTuftShadowsTile(albedo, size, m, gp, px0, py0, px1, py1)
	paintRoadTile(albedo, size, roads, seams, px0, py0, px1, py1)
}

func (m *Map) repaintTilesFresh(tiles []int) {
	size := m.AlbedoResolution()
	if size <= 0 || len(m.Albedo) != size*size*4 || len(tiles) == 0 {
		return
	}
	grid := 1
	tilePx := size
	if size%AlbedoTileGrid == 0 {
		grid = AlbedoTileGrid
		tilePx = size / grid
	}
	gp := m.newGroundStyle()
	fields := farmFields(m, size)
	yards := yardFields(m, size)
	look := farmLookForSeason(m.Params.Season)
	roads := roadCellSet(m)
	seams := activeGateSeams(m, roads)
	for _, ti := range tiles {
		if ti < 0 || ti >= grid*grid {
			continue
		}
		paintFreshTile(m.Albedo, size, m, gp, fields, yards, look, m.Params.Seed, roads, seams, ti%grid, ti/grid, tilePx)
	}
}

// structureAlbedoTiles returns every tile that can change when st is appended:
// its own paint, cleared prop shadows (including spill) and nearby overlays.
func structureAlbedoTiles(m *Map, st *build.Structure) []int {
	size := m.AlbedoResolution()
	if size <= 0 || st == nil || len(st.Cells) == 0 {
		return nil
	}
	grid := 1
	if size%AlbedoTileGrid == 0 {
		grid = AlbedoTileGrid
	}
	if grid == 1 {
		return []int{0}
	}
	tileWorld := float32(WorldSize) / float32(grid)
	seen := make(map[int]struct{})
	mark := func(minX, minZ, maxX, maxZ float32) {
		tx0 := int(math.Floor(float64((minX + WorldHalf) / tileWorld)))
		tx1 := int(math.Floor(float64((maxX + WorldHalf) / tileWorld)))
		ty0 := int(math.Floor(float64((minZ + WorldHalf) / tileWorld)))
		ty1 := int(math.Floor(float64((maxZ + WorldHalf) / tileWorld)))
		for ty := max(0, ty0); ty <= min(grid-1, ty1); ty++ {
			for tx := max(0, tx0); tx <= min(grid-1, tx1); tx++ {
				seen[ty*grid+tx] = struct{}{}
			}
		}
	}
	const margin = float32(3.0)
	if st.Kind == build.StructureRoad {
		half := build.BuildingModule / 2
		for _, c := range st.Cells {
			cx := (float32(c.X) + 0.5) * build.BuildingModule
			cz := (float32(c.Z) + 0.5) * build.BuildingModule
			mark(cx-half-margin, cz-half-margin, cx+half+margin, cz+half+margin)
		}
	} else if len(st.Poly) >= 3 {
		minX, minZ, maxX, maxZ := build.PolyBounds(st.Poly)
		mark(minX-margin, minZ-margin, maxX+margin, maxZ+margin)
	}
	tiles := make([]int, 0, len(seen))
	for ti := range seen {
		tiles = append(tiles, ti)
	}
	sort.Ints(tiles)
	return tiles
}

// repaintStructureAlbedo updates the existing albedo tiles touched by st and
// returns their indices for incremental GPU upload.
func (m *Map) repaintStructureAlbedo(st *build.Structure) []int {
	tiles := structureAlbedoTiles(m, st)
	m.repaintTilesFresh(tiles)
	return tiles
}
