package app

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/build"
	"valleyhaven/internal/geom"
	"valleyhaven/internal/ui"
)

func (a *valleyApp) placementOverlay() core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		if a.placeTick != nil {
			_ = a.placeTick.Get()
		}
		if !a.paintActive && !(a.placeActive && a.hoverCellActive) {
			return core.View{}
		}
		if a.frame != nil {
			_ = a.frame.Get()
		}
		return core.View{PointerEvents: core.PointerEventsNone, Style: ui.Fill(), Children: []core.Node{
			core.Canvas{TestID: "place-overlay", Style: ui.Fill(), Draw: a.drawPlacementOverlay},
		}}
	})
}

// Project the same world-space rim the fence will follow. Do not round the
// path in screen space or discard the whole selection when a vertex is offscreen.
func (a *valleyApp) drawPlacementOverlay(d *core.Drawing, _ core.Size) {
	if a.mapData == nil || a.viewW <= 0 || a.viewH <= 0 {
		return
	}
	cam := a.cam.Frame(a.viewAspect(), a.viewW, a.viewH)
	points := make([]math3d.Vec2, 0, max(len(a.paintPoly), len(a.brushPoly)))
	path := func() {
		d.BeginPath().MoveTo(points[0].X, points[0].Y)
		for _, p := range points[1:] {
			d.LineTo(p.X, p.Y)
		}
		d.ClosePath()
	}
	draw := func(poly []geom.Vec2, blocked, brush bool) {
		if len(poly) < 3 {
			return
		}
		points = points[:0]
		for _, p := range poly {
			y := max(a.mapData.HeightAt(p.X, p.Z), a.mapData.WaterAt(p.X, p.Z))
			s, depth, _ := cam.WorldToScreen(math3d.Vec3{X: p.X, Y: y + 0.05, Z: p.Z}, a.viewW, a.viewH)
			if depth <= 0 {
				return
			}
			points = append(points, s)
		}
		col, edge := uint32(0xffdc53), uint32(0xfff3b4)
		switch a.placeKind {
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
	if a.paintActive {
		draw(a.paintPoly, a.placeError != "", false)
		for c := range a.paintBlocked {
			bounds := build.BoundaryOptions{Smooth: true}
			if a.placeKind == build.StructureRoad {
				bounds = build.BoundaryOptions{}
			}
			draw(build.StructurePolygonForCells([]build.GridCell{c}, bounds), true, false)
		}
	}
	if a.hoverCellActive {
		draw(a.brushPoly, a.hoverCellBlocked || a.placeError != "", true)
	}
}
