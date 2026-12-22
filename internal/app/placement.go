package app

import (
	"log"
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

func (a *valleyApp) bumpPlace() {
	if a.placeTick != nil {
		a.placeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) togglePlaceTool(kind mapgen.StructureKind) {
	if a.placeActive && a.placeKind == kind {
		a.cancelPlaceTool()
		return
	}
	a.cancelPlacementSelection()
	a.placeActive, a.placeKind = true, kind
	if a.seedFocused != nil && a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
	}
	if a.panel != nil && a.panel.GetUntracked() != panelNone {
		a.panel.Set(panelNone)
	}
	a.bumpPlace()
}

func (a *valleyApp) cancelPlaceTool() {
	if !a.placeActive {
		return
	}
	a.placeActive = false
	a.cancelPlacementSelection()
}

func (a *valleyApp) cancelPlacementSelection() {
	a.placeCheck = nil
	a.hoverCellActive = false
	a.paintActive = false
	a.paintCells = nil
	a.paintBlocked = nil
	a.paintPoly = nil
	a.placeError = ""
	a.bumpPlace()
}

func (a *valleyApp) isToolSelected(kind mapgen.StructureKind) func() bool {
	return func() bool {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		return a.placeActive && a.placeKind == kind
	}
}

func (a *valleyApp) viewAspect() float32 {
	if a.viewH <= 0 {
		return 1
	}
	return a.viewW / a.viewH
}

func (a *valleyApp) groundAt(pos core.Point) (mapgen.Vec3, bool) {
	if a.mapData == nil || a.viewW <= 0 || a.viewH <= 0 {
		return mapgen.Vec3{}, false
	}
	return a.cam.GroundPoint(float32(pos.X), float32(pos.Y), a.viewW, a.viewH, a.viewAspect(), a.mapData)
}

// Stamps slide by a single module so even a fast diagonal stroke overlaps
// its previous stamp. Cottages and farms center a 2×2 brush on the nearest
// grid intersection; roads paint only the 1×1 cell under the pointer.
func brushCells(c mapgen.GridCell) [4]mapgen.GridCell {
	return [4]mapgen.GridCell{c, {X: c.X + 1, Z: c.Z}, {X: c.X, Z: c.Z + 1}, {X: c.X + 1, Z: c.Z + 1}}
}

func stampCells(kind mapgen.StructureKind, c mapgen.GridCell) []mapgen.GridCell {
	if kind == mapgen.StructureRoad {
		return []mapgen.GridCell{c}
	}
	cells := brushCells(c)
	return cells[:]
}

func placementCell(kind mapgen.StructureKind, x, z float32) mapgen.GridCell {
	if kind == mapgen.StructureRoad {
		return mapgen.BuildingCellAt(x, z)
	}
	half := mapgen.BuildingModule / 2
	return mapgen.BuildingCellAt(x-half, z-half)
}

func (a *valleyApp) cellBlocked(c mapgen.GridCell) bool {
	if a.mapData == nil {
		return true
	}
	if a.placeCheck == nil || a.placeCheckRev != a.mapRev {
		a.placeCheck = a.mapData.PlacementCheck(a.placeKind)
		a.placeCheckRev = a.mapRev
	}
	return !a.placeCheck(c)
}

func (a *valleyApp) updatePlaceHover(pos core.Point) {
	if !a.placeActive || a.mapData == nil {
		return
	}
	p, ok := a.groundAt(pos)
	if !ok {
		if a.hoverCellActive {
			a.hoverCellActive = false
			a.bumpPlace()
		}
		return
	}
	c := placementCell(a.placeKind, p.X, p.Z)
	if a.hoverCellActive && c == a.hoverCell && a.placeCheckRev == a.mapRev {
		return
	}
	a.hoverCellActive, a.hoverCell = true, c
	cells := stampCells(a.placeKind, c)
	a.brushPoly = mapgen.StructurePolygonForCells(cells, a.placeKind.DefaultBoundary())
	a.hoverCellBlocked = false
	for _, v := range cells {
		if a.cellBlocked(v) {
			a.hoverCellBlocked = true
			break
		}
	}
	if !a.paintActive {
		a.placeError = ""
	}
	a.bumpPlace()
}

// rasterRoadLine turns a diagonal Bresenham step into a 4-connected stair of
// 1×1 road cells; roads do not have a 2×2 stamp to hide corner gaps.
func rasterRoadLine(a, b mapgen.GridCell) []mapgen.GridCell {
	line := rasterCellLine(a, b)
	if len(line) < 2 {
		return line
	}
	out := make([]mapgen.GridCell, 0, len(line)*2)
	out = append(out, line[0])
	for _, c := range line[1:] {
		prev := out[len(out)-1]
		if prev.X != c.X && prev.Z != c.Z {
			out = append(out, mapgen.GridCell{X: c.X, Z: prev.Z})
		}
		out = append(out, c)
	}
	return out
}

// Bresenham with overlapping 2×2 stamps, including both endpoints.
func rasterCellLine(a, b mapgen.GridCell) []mapgen.GridCell {
	dx, dz := b.X-a.X, b.Z-a.Z
	sx, sz := 1, 1
	if dx < 0 {
		sx, dx = -1, -dx
	}
	if dz < 0 {
		sz, dz = -1, -dz
	}
	var out []mapgen.GridCell
	err := dx - dz
	for {
		out = append(out, a)
		if a == b {
			return out
		}
		e2 := err * 2
		if e2 > -dz {
			err -= dz
			a.X += sx
		}
		if e2 < dx {
			err += dx
			a.Z += sz
		}
	}
}

// Flood only the outside. Closing a loop selects its interior, including any
// obstacles there; open notches in L/U-shaped strokes remain unselected.
func fillEnclosed(cells map[mapgen.GridCell]struct{}, start mapgen.GridCell) {
	x0, x1, z0, z1 := start.X, start.X, start.Z, start.Z
	for c := range cells {
		x0 = min(x0, c.X-1)
		x1 = max(x1, c.X+1)
		z0 = min(z0, c.Z-1)
		z1 = max(z1, c.Z+1)
	}
	corner := mapgen.GridCell{X: x0, Z: z0}
	queue := []mapgen.GridCell{corner}
	outside := map[mapgen.GridCell]bool{corner: true}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		for _, d := range [...]mapgen.GridCell{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
			p := mapgen.GridCell{X: c.X + d.X, Z: c.Z + d.Z}
			if _, in := cells[p]; in || p.X < x0 || p.X > x1 || p.Z < z0 || p.Z > z1 || outside[p] {
				continue
			}
			outside[p] = true
			queue = append(queue, p)
		}
	}
	for z := z0 + 1; z < z1; z++ {
		for x := x0 + 1; x < x1; x++ {
			c := mapgen.GridCell{X: x, Z: z}
			if !outside[c] {
				cells[c] = struct{}{}
			}
		}
	}
}

func (a *valleyApp) startPaint(c mapgen.GridCell) {
	a.paintActive = true
	a.paintCells = make(map[mapgen.GridCell]struct{})
	a.paintLastCell = c
	a.placeError = ""
	a.paintToCell(c)
}

func (a *valleyApp) paintToCell(cell mapgen.GridCell) {
	if !a.paintActive || a.placeError != "" {
		return
	}
	before := len(a.paintCells)
	line := rasterCellLine(a.paintLastCell, cell)
	if a.placeKind == mapgen.StructureRoad {
		line = rasterRoadLine(a.paintLastCell, cell)
	}
	for _, c := range line {
		for _, v := range stampCells(a.placeKind, c) {
			a.paintCells[v] = struct{}{}
		}
		if len(a.paintCells) > a.placeKind.MaxCells() {
			break
		}
	}
	if before == len(a.paintCells) {
		a.paintLastCell = cell
		return
	}
	if a.placeKind != mapgen.StructureRoad {
		fillEnclosed(a.paintCells, a.paintLastCell)
	}
	a.paintLastCell = cell
	if len(a.paintCells) > a.placeKind.MaxCells() {
		a.placeError = a.t("hint.placeTooLarge")
	}
	a.paintBlocked = make(map[mapgen.GridCell]bool)
	for c := range a.paintCells {
		if a.cellBlocked(c) {
			a.paintBlocked[c] = true
		}
	}
	a.paintPoly = mapgen.StructurePolygonForCells(slices.Collect(maps.Keys(a.paintCells)), a.placeKind.DefaultBoundary())
	a.bumpPlace()
}

func (a *valleyApp) finishPaint() {
	if !a.paintActive {
		return
	}
	a.paintActive = false
	cells := slices.Collect(maps.Keys(a.paintCells))
	a.paintCells = nil
	a.paintBlocked = nil
	a.paintPoly = nil
	defer a.bumpPlace()
	if a.placeError != "" {
		return
	}
	site, ok := mapgen.NewStructureSite(a.placeKind, cells)
	if !ok || !a.placeStructureSite(site) {
		switch a.placeKind {
		case mapgen.StructureFarm:
			a.placeError = a.t("hint.placeFarmBlocked")
		case mapgen.StructureRoad:
			a.placeError = a.t("hint.placeRoadBlocked")
		default:
			a.placeError = a.t("hint.placeBuildingBlocked")
		}
		return
	}
	a.hoverCellBlocked = true
}

// Keep the immutable snapshot and live overlay in sync without regenerating
// the map, moving natural props or uploading unaffected ground tiles.
func (a *valleyApp) placeStructureSite(site mapgen.StructureSite) bool {
	if a.mapData == nil {
		return false
	}
	st, dirty, ok := a.mapData.PlaceStructure(site)
	if !ok {
		return false
	}
	a.params.Sites = a.params.Sites.WithStructure(site)
	a.mapData.Params.Sites = a.params.Sites
	if len(dirty) > 0 {
		a.render.UpdateAlbedoTiles(a.mapData, dirty)
	}
	a.mapRev++
	log.Printf("site placed: %v cells=%d bbox=%.1fx%.1f incremental (no regenerate, tiles=%d)", site.Kind, len(site.Cells), st.Width, st.Depth, len(dirty))
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	return true
}

func (a *valleyApp) placementHint() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		if !a.placeActive {
			return core.View{}
		}
		key, title := "hint.placeBuilding", "button.build"
		switch a.placeKind {
		case mapgen.StructureFarm:
			key, title = "hint.placeFarm", "button.farm"
		case mapgen.StructureRoad:
			key, title = "hint.placeRoad", "button.road"
		}
		text := a.t(title) + "  ·  " + a.t(key)
		color := uint32(ui.Brown)
		if a.placeError != "" {
			text = a.placeError
			color = 0x9c3b2c
		}
		st := core.Style{Position: core.Absolute, Bottom: core.Pt(84), Left: core.Pt(0), Right: core.Pt(0), AlignItems: core.AlignCenter}
		card := core.Style{Background: core.RGBA(0xf7f1e1, 0.94), BorderWidth: 1, BorderColor: core.RGBA(ui.Brass, 0.7), CornerRadius: 10, Padding: core.Symmetric(5, 12)}
		return core.View{PointerEvents: core.PointerEventsNone, Style: st, Children: []core.Node{
			core.View{Style: card, Children: []core.Node{core.Text{TestID: "place-hint", Content: text, Style: core.Style{Color: core.RGB(color), FontSize: 12, FontWeight: core.FontWeightSemibold}}}},
		}}
	})
}
