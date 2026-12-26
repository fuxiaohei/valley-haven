// Package placement owns the in-game build tool selection, hover and paint
// state machine, placement hint and world-space selection overlay.
package placement

import (
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/render/camera"
	"valleyhaven/internal/ui"
)

// Host provides app services used by placement interactions.
type Host interface {
	T(key string) string
	CloseBuildMenu()
	PrepareToolSelection()
	BuildMenuSignal() *core.Signal[bool]
	FrameSignal() *core.Signal[uint64]
	Map() *mapgen.Map
	MapRev() uint64
	Cam() *camera.Camera
	ViewW() float32
	ViewH() float32
	ViewAspect() float32
	PlaceStructureSite(build.StructureSite) bool
}

// Controller holds all placement-tool state.
type Controller struct {
	Tick             *core.Signal[uint64]
	Active           bool
	Kind             build.StructureKind
	Error            string
	Check            func(build.GridCell) bool
	CheckRev         uint64
	HoverCell        build.GridCell
	HoverCellActive  bool
	HoverCellBlocked bool
	PaintActive      bool
	PaintCells       map[build.GridCell]struct{}
	PaintLastCell    build.GridCell
	PaintBlocked     map[build.GridCell]bool
	PaintPoly        []geom.Vec2
	BrushPoly        []geom.Vec2

	host Host
}

// NewController creates a placement controller and its tick signal.
func NewController(cx *core.Scope, host Host) *Controller {
	c := &Controller{host: host}
	if cx != nil {
		c.Tick = core.NewSignal(cx, uint64(0))
	}
	return c
}

func (p *Controller) Bump() {
	if p.Tick != nil {
		p.Tick.Update(func(n uint64) uint64 { return n + 1 })
	}
}

func (p *Controller) ToggleTool(kind build.StructureKind) {
	p.host.CloseBuildMenu()
	if p.Active && p.Kind == kind {
		p.CancelTool()
		return
	}
	p.CancelSelection()
	p.Active, p.Kind = true, kind
	p.host.PrepareToolSelection()
	p.Bump()
}

func (p *Controller) CancelTool() {
	p.host.CloseBuildMenu()
	if !p.Active {
		return
	}
	p.Active = false
	p.CancelSelection()
}

func (p *Controller) CancelSelection() {
	p.Check = nil
	p.HoverCellActive = false
	p.PaintActive = false
	p.PaintCells = nil
	p.PaintBlocked = nil
	p.PaintPoly = nil
	p.Error = ""
	p.Bump()
}

func (p *Controller) IsToolSelected(kind build.StructureKind) func() bool {
	return func() bool {
		if p.Tick != nil {
			_ = p.Tick.Get()
		}
		return p.Active && p.Kind == kind
	}
}

func (p *Controller) groundAt(pos core.Point) (geom.Vec3, bool) {
	if p.host.Map() == nil || p.host.ViewW() <= 0 || p.host.ViewH() <= 0 {
		return geom.Vec3{}, false
	}
	return p.host.Cam().GroundPoint(float32(pos.X), float32(pos.Y), p.host.ViewW(), p.host.ViewH(), p.host.ViewAspect(), p.host.Map())
}

func (p *Controller) cellBlocked(c build.GridCell) bool {
	if p.host.Map() == nil {
		return true
	}
	if p.Check == nil || p.CheckRev != p.host.MapRev() {
		p.Check = p.host.Map().PlacementCheck(p.Kind)
		p.CheckRev = p.host.MapRev()
	}
	return !p.Check(c)
}

func (p *Controller) UpdateHover(pos core.Point) {
	if !p.Active || p.host.Map() == nil {
		return
	}
	pt, ok := p.groundAt(pos)
	if !ok {
		if p.HoverCellActive {
			p.HoverCellActive = false
			p.Bump()
		}
		return
	}
	c := build.PlacementCell(p.Kind, pt.X, pt.Z)
	if p.HoverCellActive && c == p.HoverCell && p.CheckRev == p.host.MapRev() {
		return
	}
	p.HoverCellActive, p.HoverCell = true, c
	cells := build.StampCells(p.Kind, c)
	p.BrushPoly = build.StructurePolygonForCells(cells, p.Kind.BrushBoundary(cells))
	p.HoverCellBlocked = false
	for _, v := range cells {
		if p.cellBlocked(v) {
			p.HoverCellBlocked = true
			break
		}
	}
	if !p.PaintActive {
		p.Error = ""
	}
	p.Bump()
}

func (p *Controller) StartPaint(cell build.GridCell) {
	p.PaintActive = true
	p.PaintCells = make(map[build.GridCell]struct{})
	p.PaintLastCell = cell
	p.Error = ""
	p.PaintToCell(cell)
}

func (p *Controller) PaintToCell(cell build.GridCell) {
	if !p.PaintActive || p.Error != "" {
		return
	}
	before := len(p.PaintCells)
	line := build.RasterLine(p.PaintLastCell, cell)
	if p.Kind == build.StructureRoad {
		line = build.RasterRoadLine(p.PaintLastCell, cell)
	}
	for _, c := range line {
		for _, v := range build.StampCells(p.Kind, c) {
			p.PaintCells[v] = struct{}{}
		}
		if len(p.PaintCells) > p.Kind.MaxCells() {
			break
		}
	}
	if before == len(p.PaintCells) {
		p.PaintLastCell = cell
		return
	}
	if p.Kind != build.StructureRoad {
		build.FillEnclosed(p.PaintCells, p.PaintLastCell)
	}
	p.PaintLastCell = cell
	if len(p.PaintCells) > p.Kind.MaxCells() {
		p.Error = p.host.T("hint.placeTooLarge")
	}
	p.PaintBlocked = make(map[build.GridCell]bool)
	for c := range p.PaintCells {
		if p.cellBlocked(c) {
			p.PaintBlocked[c] = true
		}
	}
	cells := slices.Collect(maps.Keys(p.PaintCells))
	p.PaintPoly = build.StructurePolygonForCells(cells, p.Kind.BrushBoundary(cells))
	p.Bump()
}

func (p *Controller) FinishPaint() {
	if !p.PaintActive {
		return
	}
	p.PaintActive = false
	cells := slices.Collect(maps.Keys(p.PaintCells))
	p.PaintCells = nil
	p.PaintBlocked = nil
	p.PaintPoly = nil
	defer p.Bump()
	if p.Error != "" {
		return
	}
	site, ok := build.NewStructureSite(p.Kind, cells)
	if !ok || !p.host.PlaceStructureSite(site) {
		switch p.Kind {
		case build.StructureFarm:
			p.Error = p.host.T("hint.placeFarmBlocked")
		case build.StructureRoad:
			p.Error = p.host.T("hint.placeRoadBlocked")
		default:
			p.Error = p.host.T("hint.placeBuildingBlocked")
		}
		return
	}
	p.HoverCellBlocked = true
}

func (p *Controller) Hint() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if p.Tick != nil {
			_ = p.Tick.Get()
		}
		menuOpen := false
		if p.host.BuildMenuSignal() != nil {
			menuOpen = p.host.BuildMenuSignal().Get()
		}
		if !p.Active || menuOpen {
			return core.View{}
		}
		key, title := "hint.placeBuilding", "button.build"
		switch p.Kind {
		case build.StructureFarm:
			key, title = "hint.placeFarm", "button.farm"
		case build.StructureRoad:
			key, title = "hint.placeRoad", "button.road"
		}
		text := p.host.T(title) + "  ·  " + p.host.T(key)
		color := uint32(ui.Brown)
		if p.Error != "" {
			text = p.Error
			color = 0x9c3b2c
		}
		textColor := uint32(ui.PaperLight)
		if p.Error != "" {
			textColor = 0xffd9c9
		} else if p.Kind != build.StructureCottage {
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

func (p *Controller) Overlay() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if p.Tick != nil {
			_ = p.Tick.Get()
		}
		if !p.PaintActive && !(p.Active && p.HoverCellActive) {
			return core.View{}
		}
		if p.host.FrameSignal() != nil {
			_ = p.host.FrameSignal().Get()
		}
		return core.View{PointerEvents: core.PointerEventsNone, Style: ui.Fill(), Children: []core.Node{
			core.Canvas{TestID: "place-overlay", Style: ui.Fill(), Draw: p.DrawOverlay},
		}}
	})
}

// Project the same world-space rim the fence will follow. Do not round the
// path in screen space or discard the whole selection when a vertex is offscreen.
func (p *Controller) DrawOverlay(d *core.Drawing, _ core.Size) {
	if p.host.Map() == nil || p.host.ViewW() <= 0 || p.host.ViewH() <= 0 {
		return
	}
	cam := p.host.Cam().Frame(p.host.ViewAspect(), p.host.ViewW(), p.host.ViewH())
	points := make([]math3d.Vec2, 0, max(len(p.PaintPoly), len(p.BrushPoly)))
	path := func() {
		d.BeginPath().MoveTo(points[0].X, points[0].Y)
		for _, pt := range points[1:] {
			d.LineTo(pt.X, pt.Y)
		}
		d.ClosePath()
	}
	draw := func(poly []geom.Vec2, blocked, brush bool) {
		if len(poly) < 3 {
			return
		}
		points = points[:0]
		for _, pt := range poly {
			y := max(p.host.Map().HeightAt(pt.X, pt.Z), p.host.Map().WaterAt(pt.X, pt.Z))
			s, depth, _ := cam.WorldToScreen(math3d.Vec3{X: pt.X, Y: y + 0.05, Z: pt.Z}, p.host.ViewW(), p.host.ViewH())
			if depth <= 0 {
				return
			}
			points = append(points, s)
		}
		col, edge := uint32(0xffdc53), uint32(0xfff3b4)
		switch p.Kind {
		case build.StructureFarm:
			col = 0xecf063
		case build.StructureRoad:
			col, edge = 0xd7a45e, 0xffe5b0
		}
		if blocked {
			col, edge = 0xe65236, 0xffdbbf
		}
		alpha, width := float32(0.46), float32(1.45)
		if brush {
			alpha, width = 0.24, 2.6
		}
		path()
		d.SetStrokeColor(core.RGBA(col, 0.23)).SetLineWidth(width + 5).Stroke()
		path()
		d.SetFillColor(core.RGBA(col, alpha)).Fill()
		path()
		d.SetStrokeColor(core.RGBA(edge, 0.95)).SetLineWidth(width).Stroke()
	}
	if p.PaintActive {
		draw(p.PaintPoly, p.Error != "", false)
		for c := range p.PaintBlocked {
			bounds := build.BoundaryOptions{Smooth: true}
			if p.Kind == build.StructureRoad {
				bounds = build.BoundaryOptions{}
			}
			draw(build.StructurePolygonForCells([]build.GridCell{c}, bounds), true, false)
		}
	}
	if p.HoverCellActive {
		draw(p.BrushPoly, p.HoverCellBlocked || p.Error != "", true)
	}
}
