package app

import (
	"log"
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/ui"
)

func (a *valleyApp) bumpPlace() {
	if a.placeTick != nil {
		a.placeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) togglePlaceTool(kind build.StructureKind) {
	a.closeBuildMenu()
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
	a.closeBuildMenu()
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

func (a *valleyApp) isToolSelected(kind build.StructureKind) func() bool {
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

func (a *valleyApp) groundAt(pos core.Point) (geom.Vec3, bool) {
	if a.mapData == nil || a.viewW <= 0 || a.viewH <= 0 {
		return geom.Vec3{}, false
	}
	return a.cam.GroundPoint(float32(pos.X), float32(pos.Y), a.viewW, a.viewH, a.viewAspect(), a.mapData)
}

func (a *valleyApp) cellBlocked(c build.GridCell) bool {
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
	c := build.PlacementCell(a.placeKind, p.X, p.Z)
	if a.hoverCellActive && c == a.hoverCell && a.placeCheckRev == a.mapRev {
		return
	}
	a.hoverCellActive, a.hoverCell = true, c
	cells := build.StampCells(a.placeKind, c)
	a.brushPoly = build.StructurePolygonForCells(cells, a.placeKind.BrushBoundary(cells))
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

func (a *valleyApp) startPaint(c build.GridCell) {
	a.paintActive = true
	a.paintCells = make(map[build.GridCell]struct{})
	a.paintLastCell = c
	a.placeError = ""
	a.paintToCell(c)
}

func (a *valleyApp) paintToCell(cell build.GridCell) {
	if !a.paintActive || a.placeError != "" {
		return
	}
	before := len(a.paintCells)
	line := build.RasterLine(a.paintLastCell, cell)
	if a.placeKind == build.StructureRoad {
		line = build.RasterRoadLine(a.paintLastCell, cell)
	}
	for _, c := range line {
		for _, v := range build.StampCells(a.placeKind, c) {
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
	if a.placeKind != build.StructureRoad {
		build.FillEnclosed(a.paintCells, a.paintLastCell)
	}
	a.paintLastCell = cell
	if len(a.paintCells) > a.placeKind.MaxCells() {
		a.placeError = a.t("hint.placeTooLarge")
	}
	a.paintBlocked = make(map[build.GridCell]bool)
	for c := range a.paintCells {
		if a.cellBlocked(c) {
			a.paintBlocked[c] = true
		}
	}
	cells := slices.Collect(maps.Keys(a.paintCells))
	a.paintPoly = build.StructurePolygonForCells(cells, a.placeKind.BrushBoundary(cells))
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
	site, ok := build.NewStructureSite(a.placeKind, cells)
	if !ok || !a.placeStructureSite(site) {
		switch a.placeKind {
		case build.StructureFarm:
			a.placeError = a.t("hint.placeFarmBlocked")
		case build.StructureRoad:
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
func (a *valleyApp) placeStructureSite(site build.StructureSite) bool {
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
	a.touchSave()
	if a.seasonPending {
		// A season switch is waiting on a background map built from the
		// pre-placement sites. Cancel that stale job and regenerate the target
		// season with the updated immutable Sites snapshot.
		a.resubmitPendingSeasonGeneration()
	}
	return true
}

func (a *valleyApp) placementHint() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		menuOpen := false
		if a.buildMenu != nil {
			menuOpen = a.buildMenu.Get()
		}
		if !a.placeActive || menuOpen {
			return core.View{}
		}
		key, title := "hint.placeBuilding", "button.build"
		switch a.placeKind {
		case build.StructureFarm:
			key, title = "hint.placeFarm", "button.farm"
		case build.StructureRoad:
			key, title = "hint.placeRoad", "button.road"
		}
		text := a.t(title) + "  ·  " + a.t(key)
		color := uint32(ui.Brown)
		if a.placeError != "" {
			text = a.placeError
			color = 0x9c3b2c
		}
		textColor := uint32(ui.PaperLight)
		if a.placeError != "" {
			textColor = 0xffd9c9
		} else if a.placeKind != build.StructureCottage {
			// Keep the per-tool accent readable on the dark pill.
			_ = color
		}
		st := core.Style{Position: core.Absolute, Bottom: core.Pt(84), Left: core.Pt(0), Right: core.Pt(0), AlignItems: core.AlignCenter}
		card := core.Style{
			Background:   core.RGBA(0x1b3a33, 0.94),
			BorderWidth:  1.5,
			BorderColor:  core.RGBA(0xd8b36a, 0.72),
			CornerRadius: 10,
			Padding:      core.Symmetric(6, 14),
			ShadowColor:  core.RGBA(0x05130f, 0.42),
			ShadowOffset: core.Point{Y: 4},
			ShadowRadius: 10,
		}
		return core.View{PointerEvents: core.PointerEventsNone, Style: st, Children: []core.Node{
			core.View{Style: card, Children: []core.Node{core.Text{TestID: "place-hint", Content: text, Style: core.Style{Color: core.RGB(textColor), FontSize: 12}}}},
		}}
	})
}
