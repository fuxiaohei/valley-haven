package mapgen

import (
	"math"
	"sort"
	"valleyhaven/internal/build"
)

// paintBaseTile paints the untouched natural ground for [px0,px1) × [py0,py1).
// Full generation and incremental structure placement share this exact routine.
func paintBaseTile(albedo []byte, size int, m *Map, gp *groundStyle, px0, py0, px1, py1 int, aborted func() bool) bool {
	half := m.layout().Half
	for py := py0; py < py1; py++ {
		if aborted != nil && py&15 == 0 && aborted() {
			return false
		}
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * half
		for px := px0; px < px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			col, detailMask := gp.pixel(m, u*half, z)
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
	l := m.layout()
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for ti := range m.Tufts {
		t := &m.Tufts[ti]
		radius := float32(0.24) * t.Scale
		paintSoftShadow(albedo, size, l, t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, gp.shadowTint, px0, py0, px1, py1)
	}
}

// structureAlbedoMargin is the world-space safety margin around a new
// structure's footprint. It covers road reach/fray, yard/farm overlay spill,
// removed tuft contact shadows (max reeds scale 2.3 → ~1m; injected tests can
// use larger scales) and gate seams activated on neighbouring existing roads.
const structureAlbedoMargin = float32(4.5)

// structureAlbedoBounds returns the conservative world XZ bounds whose pixels
// can change when st is appended, including cleared tuft shadows and seams.
func structureAlbedoBounds(st *build.Structure) (minX, minZ, maxX, maxZ float32, ok bool) {
	if st == nil {
		return 0, 0, 0, 0, false
	}
	if st.Kind == build.StructureRoad {
		if len(st.Cells) == 0 {
			return 0, 0, 0, 0, false
		}
		minX, minZ = float32(math.MaxFloat32), float32(math.MaxFloat32)
		maxX, maxZ = float32(-math.MaxFloat32), float32(-math.MaxFloat32)
		half := build.BuildingModule/2 + structureAlbedoMargin
		for _, c := range st.Cells {
			cx := (float32(c.X) + 0.5) * build.BuildingModule
			cz := (float32(c.Z) + 0.5) * build.BuildingModule
			minX = min(minX, cx-half)
			maxX = max(maxX, cx+half)
			minZ = min(minZ, cz-half)
			maxZ = max(maxZ, cz+half)
		}
		return minX, minZ, maxX, maxZ, true
	}
	if len(st.Poly) < 3 {
		return 0, 0, 0, 0, false
	}
	minX, minZ, maxX, maxZ = build.PolyBounds(st.Poly)
	return minX - structureAlbedoMargin, minZ - structureAlbedoMargin,
		maxX + structureAlbedoMargin, maxZ + structureAlbedoMargin, true
}

// structureAlbedoTiles returns every tile that can change when st is appended:
// its own paint, cleared prop shadows (including spill) and nearby overlays.
func structureAlbedoTiles(m *Map, st *build.Structure) []int {
	size := m.AlbedoResolution()
	if size <= 0 || st == nil || len(st.Cells) == 0 {
		return nil
	}
	minX, minZ, maxX, maxZ, ok := structureAlbedoBounds(st)
	if !ok {
		return nil
	}
	grid := 1
	if size%AlbedoTileGrid == 0 {
		grid = AlbedoTileGrid
	}
	if grid == 1 {
		return []int{0}
	}
	l := m.layout()
	tileWorld := l.Span() / float32(grid)
	seen := make(map[int]struct{})
	mark := func(minX, minZ, maxX, maxZ float32) {
		tx0 := int(math.Floor(float64((minX + l.Half) / tileWorld)))
		tx1 := int(math.Floor(float64((maxX + l.Half) / tileWorld)))
		ty0 := int(math.Floor(float64((minZ + l.Half) / tileWorld)))
		ty1 := int(math.Floor(float64((maxZ + l.Half) / tileWorld)))
		for ty := max(0, ty0); ty <= min(grid-1, ty1); ty++ {
			for tx := max(0, tx0); tx <= min(grid-1, tx1); tx++ {
				seen[ty*grid+tx] = struct{}{}
			}
		}
	}
	mark(minX, minZ, maxX, maxZ)
	tiles := make([]int, 0, len(seen))
	for ti := range seen {
		tiles = append(tiles, ti)
	}
	sort.Ints(tiles)
	return tiles
}

// structureDirtyPixelRect converts the conservative world bounds for st into
// a clipped half-open albedo pixel rectangle.
func structureDirtyPixelRect(m *Map, st *build.Structure) (px0, py0, px1, py1 int, ok bool) {
	size := m.AlbedoResolution()
	if size <= 0 {
		return 0, 0, 0, 0, false
	}
	minX, minZ, maxX, maxZ, ok := structureAlbedoBounds(st)
	if !ok {
		return 0, 0, 0, 0, false
	}
	l := m.layout()
	toPx := func(v float32) float32 {
		return (v + l.Half) / l.Span() * float32(size)
	}
	px0 = max(0, int(math.Floor(float64(toPx(minX))))-1)
	px1 = min(size, int(math.Ceil(float64(toPx(maxX))))+1)
	py0 = max(0, int(math.Floor(float64(toPx(minZ))))-1)
	py1 = min(size, int(math.Ceil(float64(toPx(maxZ))))+1)
	if px1 <= px0 || py1 <= py0 {
		return 0, 0, 0, 0, false
	}
	return px0, py0, px1, py1, true
}

// repaintAlbedoRegion rebuilds only the dirty pixel rectangle inside the
// affected tiles, preserving the exact full-tile paint order and pixel values:
// base ground -> yard overlays -> farm overlays -> remaining tuft shadows ->
// roads and gate seams.
func (m *Map) repaintAlbedoRegion(tiles []int, rectX0, rectY0, rectX1, rectY1 int) {
	size := m.AlbedoResolution()
	if size <= 0 || len(m.Albedo) != size*size*4 || len(tiles) == 0 ||
		rectX1 <= rectX0 || rectY1 <= rectY0 {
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
	look := farmLookForSeasonWithPalette(m.Params.Season, m.PaintPalette())
	roads := roadCellSet(m)
	seams := activeGateSeams(m, roads)
	tuftByTile := bucketTuftsByTile(m, grid, m.layout())
	shadowAngle := float32(math.Atan2(float64(SunDir[2]), float64(SunDir[0])))
	for _, ti := range tiles {
		if ti < 0 || ti >= grid*grid {
			continue
		}
		tx, ty := ti%grid, ti/grid
		tileX0, tileY0 := tx*tilePx, ty*tilePx
		tileX1, tileY1 := tileX0+tilePx, tileY0+tilePx
		sx0 := max(tileX0, rectX0)
		sy0 := max(tileY0, rectY0)
		sx1 := min(tileX1, rectX1)
		sy1 := min(tileY1, rectY1)
		if sx1 <= sx0 || sy1 <= sy0 {
			continue
		}
		paintBaseTile(m.Albedo, size, m, gp, sx0, sy0, sx1, sy1, nil)
		paintYardTileRegion(m.Albedo, size, m, yards, tileX0, tileY0, tileX1, tileY1, sx0, sy0, sx1, sy1)
		paintFarmTile(m.Albedo, size, m, fields, look, m.Params.Seed, sx0, sy0, sx1, sy1)
		for _, tIndex := range tuftByTile[ti] {
			t := &m.Tufts[tIndex]
			radius := float32(0.24) * t.Scale
			paintSoftShadow(m.Albedo, size, m.layout(), t.Pos.X-0.07, t.Pos.Z+0.10, radius*1.38, radius, shadowAngle, 0.075, gp.shadowTint, sx0, sy0, sx1, sy1)
		}
		paintRoadTile(m.Albedo, size, m.layout(), roads, seams, sx0, sy0, sx1, sy1, m.PaintPalette().Road)
	}
}

// repaintStructureAlbedo updates only the albedo pixels touched by st (padded
// by structureAlbedoMargin) and returns the affected tile indices for the
// renderer's incremental GPU upload.
func (m *Map) repaintStructureAlbedo(st *build.Structure) []int {
	tiles := structureAlbedoTiles(m, st)
	px0, py0, px1, py1, ok := structureDirtyPixelRect(m, st)
	if ok {
		m.repaintAlbedoRegion(tiles, px0, py0, px1, py1)
	}
	return tiles
}
