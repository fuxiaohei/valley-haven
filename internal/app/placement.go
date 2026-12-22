package app

import (
	"log"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

// ---- placement state helpers ---------------------------------------------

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
	a.placeActive = true
	a.placeKind = kind
	a.paintActive = false
	a.paintCells = nil
	a.paintBlocked = nil
	a.hoverCellActive = false
	a.placeError = ""
	if a.seedFocused != nil && a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
	}
	if a.panel != nil && a.panel.GetUntracked() != panelNone {
		a.panel.Set(panelNone)
	}
	log.Printf("placement tool: %v", kind)
	a.bumpPlace()
}

func (a *valleyApp) cancelPlaceTool() {
	if !a.placeActive && !a.paintActive && !a.hoverCellActive && a.placeError == "" {
		return
	}
	a.placeActive = false
	a.paintActive = false
	a.paintCells = nil
	a.paintBlocked = nil
	a.hoverCellActive = false
	a.placeError = ""
	log.Printf("placement tool: off")
	a.bumpPlace()
}

func (a *valleyApp) cancelPlacementSelection() {
	if a.paintActive || a.placeError != "" {
		a.paintActive = false
		a.paintCells = nil
		a.paintBlocked = nil
		a.placeError = ""
		a.bumpPlace()
	}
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

// ---- shared tile painting for buildings and farms -------------------------

func (a *valleyApp) cellBlocked(c mapgen.GridCell) bool {
	if a.mapData == nil {
		return true
	}
	return !a.mapData.CellPlaceable(c, a.placeKind)
}

func (a *valleyApp) paintCellLimit() int { return a.placeKind.MaxCells() }

func (a *valleyApp) paintErrorTooSmall() string {
	if a.placeKind == mapgen.StructureFarm {
		return a.t("hint.placeFarmTooSmall")
	}
	return a.t("hint.placeBuildingTooSmall")
}

func (a *valleyApp) paintErrorBlocked() string {
	if a.placeKind == mapgen.StructureFarm {
		return a.t("hint.placeFarmBlocked")
	}
	return a.t("hint.placeBuildingBlocked")
}

// updatePlaceHover tracks the single module tile under the cursor (the
// tile cursor in the reference clips) and whether the active tool considers
// that cell buildable/farmable (water, trees, buildings, paths, etc.).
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
	cell := mapgen.BuildingCellAt(p.X, p.Z)
	blocked := a.cellBlocked(cell)
	changed := !a.hoverCellActive || cell != a.hoverCell || blocked != a.hoverCellBlocked
	a.hoverCellActive = true
	a.hoverCell = cell
	a.hoverCellBlocked = blocked
	if changed {
		if a.placeError != "" && !a.paintActive {
			a.placeError = ""
		}
		a.bumpPlace()
	}
}

// rasterCellLine returns the grid cells on the Bresenham path from a to b so a
// quick mouse drag never leaves gaps in the painted region.
func rasterCellLine(a, b mapgen.GridCell) []mapgen.GridCell {
	dx := b.X - a.X
	dz := b.Z - a.Z
	sx, sz := 1, 1
	if dx < 0 {
		sx, dx = -1, -dx
	}
	if dz < 0 {
		sz, dz = -1, -dz
	}
	var out []mapgen.GridCell
	x, z := a.X, a.Z
	err := dx - dz
	for {
		out = append(out, mapgen.GridCell{X: x, Z: z})
		if x == b.X && z == b.Z {
			break
		}
		e2 := err * 2
		if e2 > -dz {
			err -= dz
			x += sx
		}
		if e2 < dx {
			err += dx
			z += sz
		}
	}
	return out
}

func (a *valleyApp) addPaintCell(c mapgen.GridCell) bool {
	if len(a.paintCells) >= a.paintCellLimit() || !mapgen.CellInMap(c) {
		return false
	}
	if _, ok := a.paintCells[c]; ok {
		return false
	}
	a.paintCells[c] = struct{}{}
	if a.paintBlocked == nil {
		a.paintBlocked = make(map[mapgen.GridCell]bool)
	}
	a.paintBlocked[c] = a.cellBlocked(c)
	return true
}

func (a *valleyApp) startPaint(cell mapgen.GridCell) {
	a.paintActive = true
	a.paintCells = make(map[mapgen.GridCell]struct{}, 8)
	a.paintBlocked = make(map[mapgen.GridCell]bool)
	a.paintLastCell = cell
	a.addPaintCell(cell)
	a.placeError = ""
	a.bumpPlace()
}

func (a *valleyApp) paintToCell(cell mapgen.GridCell) {
	if !a.paintActive {
		return
	}
	changed := false
	for _, c := range rasterCellLine(a.paintLastCell, cell) {
		if a.addPaintCell(c) {
			changed = true
		}
	}
	a.paintLastCell = cell
	if changed {
		a.bumpPlace()
	}
}

func (a *valleyApp) finishPaint() {
	if !a.paintActive {
		return
	}
	kind := a.placeKind
	a.paintActive = false
	cells := make([]mapgen.GridCell, 0, len(a.paintCells))
	for c := range a.paintCells {
		cells = append(cells, c)
	}
	a.paintCells = nil
	a.paintBlocked = nil
	defer a.bumpPlace()
	if len(cells) < kind.MinCells() {
		if kind == mapgen.StructureFarm {
			a.placeError = a.t("hint.placeFarmTooSmall")
		} else {
			a.placeError = a.t("hint.placeBuildingTooSmall")
		}
		return
	}
	site, ok := mapgen.NewStructureSite(kind, cells)
	if !ok || !a.placeStructureSite(site) {
		if kind == mapgen.StructureFarm {
			a.placeError = a.t("hint.placeFarmBlocked")
		} else {
			a.placeError = a.t("hint.placeBuildingBlocked")
		}
		log.Printf("placement rejected: %v cells=%d", kind, len(cells))
		return
	}
	a.placeError = ""
}

// placeStructureSite is the single incremental placement path for every
// structure kind. It appends the painted overlay to the live map, updates the
// Sites snapshot, uploads changed albedo tiles when the kind paints ground and
// bumps mapRev so the renderer rebuilds only that kind's asset batch.
func (a *valleyApp) placeStructureSite(site mapgen.StructureSite) bool {
	if a.mapData == nil {
		return false
	}
	st, dirty, ok := a.mapData.PlaceStructure(site)
	if !ok {
		return false
	}
	a.params.Sites = a.params.Sites.WithStructure(site)
	// Keep the live map's parameter snapshot in sync so later season switches
	// and forest-density updates retain the incremental overlay.
	a.mapData.Params.Sites = a.params.Sites
	if site.Kind == mapgen.StructureFarm && len(dirty) > 0 {
		a.render.UpdateAlbedoTiles(a.mapData, dirty)
	}
	a.mapRev++
	if site.Kind == mapgen.StructureFarm {
		log.Printf("site placed: farm cells=%d bbox=%.1fx%.1f incremental (no regenerate, tiles=%d)",
			len(site.Cells), st.Width, st.Depth, len(dirty))
	} else {
		log.Printf("site placed: building cells=%d bbox=%.1fx%.1f center=(%.1f,%.1f) incremental (no regenerate)",
			len(site.Cells), st.Width, st.Depth, st.Pos.X, st.Pos.Z)
	}
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	return true
}

// ---- overlay drawing --------------------------------------------------------

// placementOverlay draws the live selection over the GPU view. Both building
// and farm tools use the same rounded coverage overlay with a single rounded
// tile cursor before dragging.
func (a *valleyApp) placementOverlay() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		show := a.paintActive || (a.placeActive && a.hoverCellActive)
		if !show {
			return core.View{}
		}
		if a.frame != nil {
			_ = a.frame.Get()
		}
		if a.mapData == nil || a.viewW <= 0 || a.viewH <= 0 {
			return core.View{}
		}
		return core.View{
			PointerEvents: core.PointerEventsNone,
			Style:         ui.Fill(),
			Children: []core.Node{core.Canvas{
				TestID: "place-overlay",
				Style:  ui.Fill(),
				Draw:   a.drawPlacementOverlay,
			}},
		}
	})
}

func (a *valleyApp) drawPlacementOverlay(d *core.Drawing, _ core.Size) {
	if a.mapData == nil || a.viewW <= 0 || a.viewH <= 0 {
		return
	}
	cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
	project := func(x, z float32) (core.Point, bool) {
		y := a.mapData.HeightAt(x, z) + 0.12
		s, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, a.viewW, a.viewH)
		if !vis {
			return core.Point{}, false
		}
		return core.Point{X: core.Points(s.X), Y: core.Points(s.Y)}, true
	}
	a.drawPaintedTiles(d, project)
}

// cellUnionLoops traces the outer boundary loops of a set of module cells.
func cellUnionLoops(cells map[mapgen.GridCell]struct{}) [][][2]int {
	outgoing := make(map[[2]int][][2]int, len(cells)*2)
	add := func(x, z, dx, dz int) {
		from := [2]int{x, z}
		outgoing[from] = append(outgoing[from], [2]int{x + dx, z + dz})
	}
	for c := range cells {
		if _, ok := cells[mapgen.GridCell{X: c.X, Z: c.Z - 1}]; !ok {
			add(c.X, c.Z, 1, 0)
		}
		if _, ok := cells[mapgen.GridCell{X: c.X + 1, Z: c.Z}]; !ok {
			add(c.X+1, c.Z, 0, 1)
		}
		if _, ok := cells[mapgen.GridCell{X: c.X, Z: c.Z + 1}]; !ok {
			add(c.X+1, c.Z+1, -1, 0)
		}
		if _, ok := cells[mapgen.GridCell{X: c.X - 1, Z: c.Z}]; !ok {
			add(c.X, c.Z+1, 0, -1)
		}
	}
	var loops [][][2]int
	for len(outgoing) > 0 {
		var start [2]int
		for v := range outgoing {
			start = v
			break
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

type roundedScreenCorner struct {
	startX, startY float32
	ctrlX, ctrlY   float32
	endX, endY     float32
}

func roundedScreenPath(pts []core.Point, maxRadius float32) []roundedScreenCorner {
	n := len(pts)
	if n < 3 {
		return nil
	}
	corners := make([]roundedScreenCorner, n)
	for i := 0; i < n; i++ {
		prev := pts[(i+n-1)%n]
		cur := pts[i]
		next := pts[(i+1)%n]
		dxIn, dyIn := float32(cur.X-prev.X), float32(cur.Y-prev.Y)
		dxOut, dyOut := float32(next.X-cur.X), float32(next.Y-cur.Y)
		lenIn := float32(math.Hypot(float64(dxIn), float64(dyIn)))
		lenOut := float32(math.Hypot(float64(dxOut), float64(dyOut)))
		if lenIn < 1e-3 || lenOut < 1e-3 {
			corners[i] = roundedScreenCorner{
				startX: float32(cur.X), startY: float32(cur.Y),
				ctrlX: float32(cur.X), ctrlY: float32(cur.Y),
				endX: float32(cur.X), endY: float32(cur.Y),
			}
			continue
		}
		r := lenIn * 0.30
		if lenOut*0.30 < r {
			r = lenOut * 0.30
		}
		if r > maxRadius {
			r = maxRadius
		}
		if r < 2 {
			r = 2
		}
		inX, inY := dxIn/lenIn, dyIn/lenIn
		outX, outY := dxOut/lenOut, dyOut/lenOut
		corners[i] = roundedScreenCorner{
			startX: float32(cur.X) - inX*r, startY: float32(cur.Y) - inY*r,
			ctrlX: float32(cur.X), ctrlY: float32(cur.Y),
			endX: float32(cur.X) + outX*r, endY: float32(cur.Y) + outY*r,
		}
	}
	return corners
}

func traceRoundedScreenPath(d *core.Drawing, corners []roundedScreenCorner) {
	if len(corners) == 0 {
		return
	}
	d.BeginPath().MoveTo(corners[0].startX, corners[0].startY)
	for i := range corners {
		c := corners[i]
		if i > 0 {
			d.LineTo(c.startX, c.startY)
		}
		d.QuadTo(c.ctrlX, c.ctrlY, c.endX, c.endY)
	}
	d.ClosePath()
}

func drawOverlayPolygon(d *core.Drawing, pts []core.Point, fill, stroke, glow core.Color, glowWidth, edgeWidth float32) {
	corners := roundedScreenPath(pts, 18)
	if len(corners) == 0 {
		return
	}
	traceRoundedScreenPath(d, corners)
	d.SetStrokeColor(glow).SetLineWidth(glowWidth)
	d.Stroke()
	traceRoundedScreenPath(d, corners)
	d.SetFillColor(fill)
	d.Fill()
	traceRoundedScreenPath(d, corners)
	d.SetStrokeColor(stroke).SetLineWidth(edgeWidth)
	d.Stroke()
}

func (a *valleyApp) projectCellCorners(c mapgen.GridCell, project func(x, z float32) (core.Point, bool)) ([4]core.Point, bool) {
	var pts [4]core.Point
	x0 := float32(c.X) * mapgen.BuildingModule
	z0 := float32(c.Z) * mapgen.BuildingModule
	x1 := x0 + mapgen.BuildingModule
	z1 := z0 + mapgen.BuildingModule
	for i, w := range [][2]float32{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}} {
		p, ok := project(w[0], w[1])
		if !ok {
			return pts, false
		}
		pts[i] = p
	}
	return pts, true
}

// drawPaintedTiles renders the painted polyomino as one continuous rounded
// coverage overlay (soft halo, translucent fill, thin warm rim and faint
// internal module seams). A single rounded tile cursor is shown when hovering,
// and a lighter rounded ghost previews the next cell while dragging. Both
// building and farm tools share this overlay with slightly different tints.
func (a *valleyApp) drawPaintedTiles(d *core.Drawing, project func(x, z float32) (core.Point, bool)) {
	fillColor := uint32(0xecd56d) // building: warm gold
	edgeColor := uint32(0xfff6d2)
	glowColor := uint32(ui.Gold)
	fillAlpha := float32(0.34)
	if a.placeKind == mapgen.StructureFarm {
		fillColor = 0xd9de72 // farm: wheat green-gold
		edgeColor = 0xfff9d0
		glowColor = 0xcfd86a
		fillAlpha = 0.36
	}
	goldFill := core.RGBA(fillColor, fillAlpha)
	goldEdge := core.RGBA(edgeColor, 0.94)
	goldGlow := core.RGBA(glowColor, 0.18)
	redFill := core.RGBA(0xd85a46, 0.36)
	redEdge := core.RGBA(0xffd9d0, 0.92)
	redGlow := core.RGBA(0xd85a46, 0.18)

	if !a.paintActive {
		if !a.hoverCellActive {
			return
		}
		pts, ok := a.projectCellCorners(a.hoverCell, project)
		if !ok {
			return
		}
		fill, edge, glow := goldFill, goldEdge, goldGlow
		if a.hoverCellBlocked {
			fill, edge, glow = redFill, redEdge, redGlow
		}
		drawOverlayPolygon(d, pts[:], fill, edge, glow, 9, 2.0)
		return
	}
	if len(a.paintCells) == 0 {
		return
	}
	drawBlockedAndGhost := func() {
		// Blocked cells (water, trees, buildings, fields, trails) tint red.
		for c := range a.paintCells {
			if !a.paintBlocked[c] {
				continue
			}
			if pts, ok := a.projectCellCorners(c, project); ok {
				drawOverlayPolygon(d, pts[:], redFill, redEdge, redGlow, 8, 1.8)
			}
		}
		// Lighter rounded ghost tile under the cursor for the next cell to paint.
		if a.hoverCellActive {
			if _, selected := a.paintCells[a.hoverCell]; !selected {
				pts, ok := a.projectCellCorners(a.hoverCell, project)
				if ok {
					fill, edge, glow := core.RGBA(fillColor, 0.14), core.RGBA(edgeColor, 0.58), core.RGBA(glowColor, 0.10)
					if a.hoverCellBlocked {
						fill, edge, glow = core.RGBA(0xd85a46, 0.16), core.RGBA(0xffd9d0, 0.58), core.RGBA(0xd85a46, 0.10)
					}
					drawOverlayPolygon(d, pts[:], fill, edge, glow, 7, 1.5)
				}
			}
		}
	}
	boundaryOpts := a.placeKind.DefaultBoundary()
	if boundaryOpts.Smooth {
		// Preview the exact shared structure polygon (walls/fence/crops use the
		// same smoothing pipeline) so curved boundaries appear while painting.
		cells := make([]mapgen.GridCell, 0, len(a.paintCells))
		for c := range a.paintCells {
			cells = append(cells, c)
		}
		poly := mapgen.StructurePolygonForCells(cells, boundaryOpts)
		if len(poly) >= 3 {
			pts := make([]core.Point, 0, len(poly))
			valid := true
			for _, v := range poly {
				p, ok := project(v.X, v.Z)
				if !ok {
					valid = false
					break
				}
				pts = append(pts, p)
			}
			if valid {
				drawOverlayPolygon(d, pts, goldFill, goldEdge, goldGlow, 11, 2.2)
			}
		}
		if a.placeKind == mapgen.StructureCottage {
			// Faint module seams keep the painted cell mask readable under the
			// smooth cottage outline preview.
			d.SetStrokeColor(core.RGBA(0xfff4c8, 0.20)).SetLineWidth(1.1)
			const m = mapgen.BuildingModule
			edgeLine := func(ax, az, bx, bz float32) {
				p0, ok0 := project(ax, az)
				if !ok0 {
					return
				}
				p1, ok1 := project(bx, bz)
				if !ok1 {
					return
				}
				d.BeginPath().MoveTo(float32(p0.X), float32(p0.Y)).LineTo(float32(p1.X), float32(p1.Y)).Stroke()
			}
			for c := range a.paintCells {
				x0, z0 := float32(c.X)*m, float32(c.Z)*m
				x1, z1 := x0+m, z0+m
				if _, ok := a.paintCells[mapgen.GridCell{X: c.X + 1, Z: c.Z}]; ok {
					edgeLine(x1, z0, x1, z1)
				}
				if _, ok := a.paintCells[mapgen.GridCell{X: c.X, Z: c.Z + 1}]; ok {
					edgeLine(x0, z1, x1, z1)
				}
			}
		}
		drawBlockedAndGhost()
		return
	}
	loops := cellUnionLoops(a.paintCells)
	for _, loop := range loops {
		pts := make([]core.Point, 0, len(loop))
		valid := true
		for _, v := range loop {
			x := float32(v[0]) * mapgen.BuildingModule
			z := float32(v[1]) * mapgen.BuildingModule
			p, ok := project(x, z)
			if !ok {
				valid = false
				break
			}
			pts = append(pts, p)
		}
		if !valid || len(pts) < 3 {
			continue
		}
		drawOverlayPolygon(d, pts, goldFill, goldEdge, goldGlow, 11, 2.2)
	}
	// Faint internal module seams between adjacent selected cells.
	d.SetStrokeColor(core.RGBA(0xfff4c8, 0.20)).SetLineWidth(1.1)
	edgeLine := func(ax, az, bx, bz float32) {
		p0, ok0 := project(ax, az)
		if !ok0 {
			return
		}
		p1, ok1 := project(bx, bz)
		if !ok1 {
			return
		}
		d.BeginPath().MoveTo(float32(p0.X), float32(p0.Y)).LineTo(float32(p1.X), float32(p1.Y)).Stroke()
	}
	const m = mapgen.BuildingModule
	for c := range a.paintCells {
		x0, z0 := float32(c.X)*m, float32(c.Z)*m
		x1, z1 := x0+m, z0+m
		if _, ok := a.paintCells[mapgen.GridCell{X: c.X + 1, Z: c.Z}]; ok {
			edgeLine(x1, z0, x1, z1)
		}
		if _, ok := a.paintCells[mapgen.GridCell{X: c.X, Z: c.Z + 1}]; ok {
			edgeLine(x0, z1, x1, z1)
		}
	}
	drawBlockedAndGhost()
}

// placementHint is the small paper strip above the dock explaining the active
// placement tool and any rejection message.
func (a *valleyApp) placementHint() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		if !a.placeActive {
			return core.View{}
		}
		key := "hint.placeBuilding"
		title := "button.build"
		if a.placeKind == mapgen.StructureFarm {
			key = "hint.placeFarm"
			title = "button.farm"
		}
		text := a.t(title) + "  ·  " + a.t(key)
		color := uint32(ui.Brown)
		if a.placeError != "" {
			text = a.placeError
			color = 0x9c3b2c
		}
		st := core.Style{
			Position:   core.Absolute,
			Bottom:     core.Pt(84),
			Left:       core.Pt(0),
			Right:      core.Pt(0),
			AlignItems: core.AlignCenter,
		}
		card := core.Style{
			Background:   core.RGBA(0xf7f1e1, 0.94),
			BorderWidth:  1,
			BorderColor:  core.RGBA(ui.Brass, 0.7),
			CornerRadius: 10,
			Padding:      core.Symmetric(5, 12),
		}
		return core.View{PointerEvents: core.PointerEventsNone, Style: st, Children: []core.Node{
			core.View{Style: card, Children: []core.Node{
				core.Text{TestID: "place-hint", Content: text, Style: core.Style{Color: core.RGB(color), FontSize: 12, FontWeight: core.FontWeightSemibold}},
			}},
		}}
	})
}
