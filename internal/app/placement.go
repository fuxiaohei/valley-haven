package app

import (
	"log"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/ui"
)

// placeTool is the active bottom-toolbar placement mode.
type placeTool uint8

const (
	placeNone placeTool = iota
	placeBuilding
	placeFarm
)

// ---- placement state helpers ---------------------------------------------

func (a *valleyApp) bumpPlace() {
	if a.placeTick != nil {
		a.placeTick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (a *valleyApp) togglePlaceTool(t placeTool) {
	if a.placeTool == t {
		a.cancelPlaceTool()
		return
	}
	a.placeTool = t
	a.selectionActive = false
	a.paintActive = false
	a.paintCells = nil
	a.hoverCellActive = false
	a.placeError = ""
	if a.seedFocused != nil && a.seedFocused.GetUntracked() {
		a.seedFocused.Set(false)
	}
	if a.panel != nil && a.panel.GetUntracked() != panelNone {
		a.panel.Set(panelNone)
	}
	log.Printf("placement tool: %v", t)
	a.bumpPlace()
}

func (a *valleyApp) cancelPlaceTool() {
	if a.placeTool == placeNone && !a.selectionActive && !a.paintActive && !a.hoverCellActive && a.placeError == "" {
		return
	}
	a.placeTool = placeNone
	a.selectionActive = false
	a.paintActive = false
	a.paintCells = nil
	a.hoverCellActive = false
	a.placeError = ""
	log.Printf("placement tool: off")
	a.bumpPlace()
}

func (a *valleyApp) cancelPlacementSelection() {
	if a.selectionActive || a.paintActive || a.placeError != "" {
		a.selectionActive = false
		a.paintActive = false
		a.paintCells = nil
		a.placeError = ""
		a.bumpPlace()
	}
}

func (a *valleyApp) isToolSelected(t placeTool) func() bool {
	return func() bool {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		return a.placeTool == t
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

// ---- building: paint any connected set of module tiles -------------------

func (a *valleyApp) cellBlocked(c mapgen.GridCell) bool {
	if a.mapData == nil || !mapgen.CellInMap(c) {
		return true
	}
	return a.mapData.CellOccupied(c)
}

// updateBuildingHover tracks the single module tile under the cursor (the
// white tile cursor in the reference clips). Holding and dragging paints more
// connected tiles into an irregular selection.
func (a *valleyApp) updateBuildingHover(pos core.Point) {
	if a.placeTool != placeBuilding || a.mapData == nil {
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

// rasterCellLine returns the grid cells on the 4-connected-ish Bresenham path
// from a to b so a quick mouse drag never leaves gaps in the painted region.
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
	if len(a.paintCells) >= mapgen.BuildingMaxCells {
		return false
	}
	if !mapgen.CellInMap(c) {
		return false
	}
	if _, ok := a.paintCells[c]; ok {
		return false
	}
	a.paintCells[c] = struct{}{}
	return true
}

func (a *valleyApp) startBuildingPaint(cell mapgen.GridCell) {
	a.paintActive = true
	a.paintCells = make(map[mapgen.GridCell]struct{}, 8)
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

func (a *valleyApp) finishBuildingPaint() {
	if !a.paintActive {
		return
	}
	a.paintActive = false
	cells := make([]mapgen.GridCell, 0, len(a.paintCells))
	for c := range a.paintCells {
		cells = append(cells, c)
	}
	a.paintCells = nil
	defer a.bumpPlace()
	if len(cells) < mapgen.BuildingMinCells {
		a.placeError = a.t("hint.placeBuildingTooSmall")
		return
	}
	site, ok := mapgen.NewBuildingSite(cells)
	if !ok || !a.placeBuildingSite(site) {
		a.placeError = a.t("hint.placeBuildingBlocked")
		log.Printf("placement rejected: building cells=%d overlap a building or invalid", len(cells))
		return
	}
	a.placeError = ""
}

// placeBuildingSite appends one cottage overlay straight onto the live map:
// no terrain, prop, road, farm or texture regeneration happens. Only another
// building blocks placement; trees, trails, water and fields can be covered.
func (a *valleyApp) placeBuildingSite(site mapgen.BuildingSite) bool {
	if a.mapData == nil || !a.mapData.CanPlaceBuilding(site) {
		return false
	}
	b, ok := a.mapData.PlaceBuilding(site)
	if !ok {
		return false
	}
	a.params.Sites = a.params.Sites.WithBuilding(site)
	// Keep the live map's parameter snapshot in sync so later season switches
	// and forest-density updates retain the incremental building overlay.
	a.mapData.Params.Sites = a.params.Sites
	a.mapRev++
	log.Printf("site placed: building cells=%d bbox=%.1fx%.1f center=(%.1f,%.1f) incremental (no regenerate)",
		len(site.Cells), b.Width, b.Depth, b.Pos.X, b.Pos.Z)
	if a.mapTick != nil {
		a.mapTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	return true
}

// ---- farm: dragged rectangle ----------------------------------------------

func (a *valleyApp) beginPlacement(pos core.Point) bool {
	if a.placeTool != placeFarm {
		return false
	}
	p, ok := a.groundAt(pos)
	if !ok {
		return false
	}
	a.selectionActive = true
	a.selStart = mapgen.Vec2{X: p.X, Z: p.Z}
	a.selCur = a.selStart
	a.placeError = ""
	a.bumpPlace()
	return true
}

func (a *valleyApp) updatePlacement(pos core.Point) {
	if !a.selectionActive {
		return
	}
	if p, ok := a.groundAt(pos); ok {
		a.selCur = mapgen.Vec2{X: p.X, Z: p.Z}
		a.bumpPlace()
	}
}

func (a *valleyApp) previewFarm(siteOut *mapgen.FarmSite) bool {
	if !a.selectionActive {
		return false
	}
	site, ok := mapgen.MakeFarmSite(a.selStart.X, a.selStart.Z, a.selCur.X, a.selCur.Z)
	if siteOut != nil {
		*siteOut = site
	}
	return ok
}

func buildingSiteBox(b mapgen.BuildingSite) (minX, minZ, maxX, maxZ float32) {
	if len(b.Cells) == 0 {
		return 0, 0, 0, 0
	}
	minX = float32(b.Cells[0].X) * mapgen.BuildingModule
	minZ = float32(b.Cells[0].Z) * mapgen.BuildingModule
	maxX = minX + mapgen.BuildingModule
	maxZ = minZ + mapgen.BuildingModule
	for _, c := range b.Cells[1:] {
		x0, z0 := float32(c.X)*mapgen.BuildingModule, float32(c.Z)*mapgen.BuildingModule
		if x0 < minX {
			minX = x0
		}
		if z0 < minZ {
			minZ = z0
		}
		if x0+mapgen.BuildingModule > maxX {
			maxX = x0 + mapgen.BuildingModule
		}
		if z0+mapgen.BuildingModule > maxZ {
			maxZ = z0 + mapgen.BuildingModule
		}
	}
	return
}

func farmSiteBox(f mapgen.FarmSite) (minX, minZ, maxX, maxZ float32) {
	return f.X - f.HalfW, f.Z - f.HalfH, f.X + f.HalfW, f.Z + f.HalfH
}

func boxesOverlap(ax0, az0, ax1, az1, bx0, bz0, bx1, bz1, margin float32) bool {
	return ax0 < bx1+margin && ax1 > bx0-margin && az0 < bz1+margin && az1 > bz0-margin
}

// overlapsPlacedSites supplements the current map validation with farm sites
// queued in Params.Sites while a background farm rebuild is still in flight.
func (a *valleyApp) overlapsPlacedSites(x0, z0, x1, z1 float32) bool {
	if a.params.Sites == nil {
		return false
	}
	const margin = float32(0.5)
	for _, b := range a.params.Sites.Buildings {
		bx0, bz0, bx1, bz1 := buildingSiteBox(b)
		if boxesOverlap(x0, z0, x1, z1, bx0, bz0, bx1, bz1, margin) {
			return true
		}
	}
	for _, f := range a.params.Sites.Farms {
		fx0, fz0, fx1, fz1 := farmSiteBox(f)
		if boxesOverlap(x0, z0, x1, z1, fx0, fz0, fx1, fz1, margin) {
			return true
		}
	}
	return false
}

// commitPlacement validates the dragged farm range against the current map
// and queues the normal map generation (farm fields paint albedo and fences).
func (a *valleyApp) commitPlacement() {
	a.selectionActive = false
	defer a.bumpPlace()
	if a.placeTool != placeFarm || a.mapData == nil {
		return
	}
	dx, dz := a.selCur.X-a.selStart.X, a.selCur.Z-a.selStart.Z
	if dx < 0 {
		dx = -dx
	}
	if dz < 0 {
		dz = -dz
	}
	if dx < 0.5 || dz < 0.5 {
		return
	}
	site, ok := mapgen.MakeFarmSite(a.selStart.X, a.selStart.Z, a.selCur.X, a.selCur.Z)
	x0, z0, x1, z1 := farmSiteBox(site)
	if !ok || !a.mapData.CanPlaceFarm(site) || a.overlapsPlacedSites(x0, z0, x1, z1) {
		a.placeError = a.t("hint.placeInvalid")
		log.Printf("placement rejected: farm at (%.1f,%.1f)", a.selStart.X+(a.selCur.X-a.selStart.X)*0.5, a.selStart.Z+(a.selCur.Z-a.selStart.Z)*0.5)
		return
	}
	a.placeError = ""
	a.params.Sites = a.params.Sites.WithFarm(site)
	log.Printf("site placed: farm center=(%.1f,%.1f) size=%.1fx%.1f", site.X, site.Z, site.HalfW*2, site.HalfH*2)
	if a.paramsTick != nil {
		a.paramsTick.Update(func(n uint64) uint64 { return n + 1 })
	}
	if a.genQueue != nil {
		a.enqueueGeneration(mapgen.DetailFull)
	} else {
		a.regenerate()
	}
}

// ---- overlay drawing --------------------------------------------------------

// placementOverlay draws the live selection over the GPU view. Building mode
// shows a single tile cursor before dragging and every painted tile while
// dragging; farm mode shows the irregular field polygon.
func (a *valleyApp) placementOverlay() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		show := a.selectionActive || a.paintActive || (a.placeTool == placeBuilding && a.hoverCellActive)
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
	if a.placeTool == placeBuilding {
		a.drawBuildingTiles(d, project)
		return
	}
	if a.placeTool != placeFarm || !a.selectionActive {
		return
	}
	var site mapgen.FarmSite
	if !a.previewFarm(&site) {
		return
	}
	poly := mapgen.FarmPolygon(site)
	pts := make([]core.Point, 0, len(poly))
	for _, v := range poly {
		p, ok := project(v.X, v.Z)
		if !ok {
			return
		}
		pts = append(pts, p)
	}
	if len(pts) < 3 {
		return
	}
	d.SetFillColor(core.RGBA(0xf2c964, 0.30)).BeginPath().MoveTo(float32(pts[0].X), float32(pts[0].Y))
	for _, p := range pts[1:] {
		d.LineTo(float32(p.X), float32(p.Y))
	}
	d.ClosePath().Fill()
	d.SetStrokeColor(core.RGBA(0x3b2a16, 0.55)).SetLineWidth(4.0)
	d.BeginPath().MoveTo(float32(pts[0].X), float32(pts[0].Y))
	for _, p := range pts[1:] {
		d.LineTo(float32(p.X), float32(p.Y))
	}
	d.ClosePath().Stroke()
	d.SetStrokeColor(core.RGB(0xfff2c0)).SetLineWidth(2.0)
	d.BeginPath().MoveTo(float32(pts[0].X), float32(pts[0].Y))
	for _, p := range pts[1:] {
		d.LineTo(float32(p.X), float32(p.Y))
	}
	d.ClosePath().Stroke()
}

// cellUnionLoops traces the outer boundary loops of a set of module cells.
// Each returned loop is an ordered list of grid vertices (cell-corner coords).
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

// roundedScreenPolygon precomputes the start/end tangent points of every
// corner of a screen-space polygon so it can be traced with quadratic curves.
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

// drawOverlayPolygon fills and strokes a soft, rounded coverage shape: a wide
// low-alpha halo, a translucent fill and a thin warm edge (no hard dark box).
func drawOverlayPolygon(d *core.Drawing, pts []core.Point, fill, stroke, glow core.Color, glowWidth, edgeWidth float32) {
	corners := roundedScreenPath(pts, 18)
	if len(corners) == 0 {
		return
	}
	// Soft outer halo behind the fill.
	traceRoundedScreenPath(d, corners)
	d.SetStrokeColor(glow).SetLineWidth(glowWidth)
	d.Stroke()
	// Translucent coverage fill.
	traceRoundedScreenPath(d, corners)
	d.SetFillColor(fill)
	d.Fill()
	// Thin bright rim.
	traceRoundedScreenPath(d, corners)
	d.SetStrokeColor(stroke).SetLineWidth(edgeWidth)
	d.Stroke()
}

// projectCellCorners projects one module tile's four corners into screen space.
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

// drawBuildingTiles renders the painted polyomino as one continuous rounded
// coverage overlay (like the soft highlight in the reference videos) with
// faint internal module lines, instead of sharp separate square boxes. A
// single rounded tile cursor is shown when hovering before dragging, and a
// lighter ghost tile previews the next cell while painting.
func (a *valleyApp) drawBuildingTiles(d *core.Drawing, project func(x, z float32) (core.Point, bool)) {
	goldFill := core.RGBA(0xecd56d, 0.34)
	goldEdge := core.RGBA(0xfff6d2, 0.94)
	goldGlow := core.RGBA(ui.Gold, 0.18)
	redFill := core.RGBA(0xd85a46, 0.36)
	redEdge := core.RGBA(0xffd9d0, 0.92)
	redGlow := core.RGBA(0xd85a46, 0.18)

	if !a.paintActive {
		// Single rounded tile cursor.
		if !a.hoverCellActive {
			return
		}
		pts, ok := a.projectCellCorners(a.hoverCell, project)
		if !ok {
			return
		}
		fill, edge, glow := goldFill, goldEdge, goldGlow
		if a.cellBlocked(a.hoverCell) {
			fill, edge, glow = redFill, redEdge, redGlow
		}
		drawOverlayPolygon(d, pts[:], fill, edge, glow, 9, 2.0)
		return
	}
	if len(a.paintCells) == 0 {
		return
	}
	// Continuous rounded coverage over the union of selected cells.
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
	// Faint internal grid seams between adjacent selected modules.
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
	// Blocked cells tint red individually on top of the coverage overlay.
	for c := range a.paintCells {
		if !a.cellBlocked(c) {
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
				fill, edge, glow := core.RGBA(ui.Gold, 0.14), core.RGBA(0xfff6d2, 0.58), core.RGBA(ui.Gold, 0.10)
				if a.cellBlocked(a.hoverCell) {
					fill, edge, glow = core.RGBA(0xd85a46, 0.16), core.RGBA(0xffd9d0, 0.58), core.RGBA(0xd85a46, 0.10)
				}
				drawOverlayPolygon(d, pts[:], fill, edge, glow, 7, 1.5)
			}
		}
	}
}

// placementHint is the small paper strip above the dock explaining the active
// placement tool and any rejection message.
func (a *valleyApp) placementHint() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		if a.placeTool == placeNone {
			return core.View{}
		}
		key := "hint.placeBuilding"
		title := "button.build"
		if a.placeTool == placeFarm {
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
