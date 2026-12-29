package items

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// StockpileSpec is one frozen 0.3.1 stockpile asset: stable ID, full-state
// triangle budget, optional always-visible structure, the number of content
// layers and a bottom-to-top layer builder. Contents lists the item IDs whose
// prototypes the layers reuse (validated against the theme's Items provider).
type StockpileSpec struct {
	ID        string
	Budget    int
	Structure func() *mesh.PropMesh
	Layers    int
	Layer     func(layer int) *mesh.PropMesh
	Contents  []string
}

// stockpileCatalog is the canonical ASSETS §4.8 order.
var stockpileCatalog = []StockpileSpec{
	{ID: "stock-log-pile", Budget: 700, Layers: 3, Layer: logPileLayer, Contents: []string{"item-log"}},
	{ID: "stock-plank-pile", Budget: 600, Layers: 4, Layer: plankPileLayer, Contents: []string{"item-plank"}},
	{ID: "stock-stone-pile", Budget: 560, Layers: 3, Layer: stonePileLayer, Contents: []string{"item-stone"}},
	{ID: "stock-grain-sacks", Budget: 700, Layers: 3, Layer: grainSackLayer, Contents: []string{"item-flour"}},
	{ID: "stock-fodder-pile", Budget: 600, Layers: 3, Layer: fodderPileLayer},
	{ID: "stock-wool-cloth", Budget: 700, Layers: 2, Layer: woolClothLayer, Contents: []string{"item-wool", "item-cloth"}},
	{
		ID: "stock-tool-rack", Budget: 1000, Structure: toolRackStructure, Layers: 3, Layer: toolRackLayer,
		Contents: []string{"item-axe-crude", "item-hammer-crude", "item-hoe-crude", "item-shears-crude", "item-tongs-crude"},
	},
	{
		ID: "stock-barrel", Budget: 480, Structure: aleBarrelStructure, Layers: 2, Layer: aleBarrelLayer,
		Contents: []string{"item-ale", "item-wine"},
	},
}

// Stockpiles returns the eight frozen stockpile specs in ASSETS §4.8 order.
// The returned slice and its Contents slices are copies; builders create fresh
// meshes on every call.
func Stockpiles() []StockpileSpec {
	out := append([]StockpileSpec(nil), stockpileCatalog...)
	for i := range out {
		out[i].Contents = append([]string(nil), out[i].Contents...)
	}
	return out
}

// LookupStockpile finds a stockpile spec by stable asset ID.
func LookupStockpile(id string) (StockpileSpec, bool) {
	for _, spec := range stockpileCatalog {
		if spec.ID == id {
			return spec, true
		}
	}
	return StockpileSpec{}, false
}

func stockBounds(m *mesh.PropMesh) (lo, hi math3d.Vec3) {
	lo = math3d.Vec3{X: 1e9, Y: 1e9, Z: 1e9}
	hi = math3d.Vec3{X: -1e9, Y: -1e9, Z: -1e9}
	for _, vtx := range m.Vertices {
		p := vtx.Pos
		lo.X, lo.Y, lo.Z = min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)
		hi.X, hi.Y, hi.Z = max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)
	}
	return lo, hi
}

func appendStockTranslated(dst, src *mesh.PropMesh, dx, dy, dz float32) {
	base := uint32(len(dst.Vertices))
	for _, vtx := range src.Vertices {
		vtx.Pos.X += dx
		vtx.Pos.Y += dy
		vtx.Pos.Z += dz
		dst.Vertices = append(dst.Vertices, vtx)
	}
	for _, idx := range src.Indices {
		dst.Indices = append(dst.Indices, base+idx)
	}
}

// appendStockTool reuses a tool mesh and places it hanging from a rack peg:
// targetX centres its bounds horizontally, topY is its highest point and
// frontZ centres it on the backboard.
func appendStockTool(dst, src *mesh.PropMesh, targetX, topY, frontZ float32) {
	lo, hi := stockBounds(src)
	cx, cz := (lo.X+hi.X)/2, (lo.Z+hi.Z)/2
	appendStockTranslated(dst, src, targetX-cx, topY-hi.Y, frontZ-cz)
}

// ---------------------------------------------------------------------------
// Log pile: three hex-packed layers (3 / 2 / 1 logs).

func appendStockLog(m *mesh.PropMesh, x, y, z float32) {
	const half, radius = float32(.40), float32(.09)
	mesh.AppendCylinder(m, v(x-half, y, z), v(x+half, y, z), radius, 6, colToolWoodDark)
	mesh.AppendCylinder(m, v(x-half-.025, y, z), v(x-half-.005, y, z), radius*.9, 5, colNodeCut)
	mesh.AppendCylinder(m, v(x+half+.005, y, z), v(x+half+.025, y, z), radius*.9, 5, colNodeCut)
}

func logPileLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch layer {
	case 0:
		appendStockLog(m, -.01, .09, -.19)
		appendStockLog(m, .02, .09, 0)
		appendStockLog(m, -.01, .09, .19)
	case 1:
		appendStockLog(m, .02, .245, -.095)
		appendStockLog(m, -.02, .245, .095)
	case 2:
		appendStockLog(m, 0, .40, 0)
	}
	return m
}

// ---------------------------------------------------------------------------
// Plank pile: four staggered layers of three planks.

func appendStockPlank(m *mesh.PropMesh, x, y, z float32, col math3d.Vec3) {
	mesh.AppendBox(m, v(x-.40, y, z-.080), v(x+.40, y+.060, z+.080), col)
	mesh.AppendBox(m, v(x-.32, y+.060, z-.040), v(x+.29, y+.067, z-.010), colToolWoodDark)
}

func plankPileLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	shift := float32(layer%2)*.01 - .005
	for j := 0; j < 3; j++ {
		col := colToolWood
		if (layer+j)%2 == 1 {
			col = colToolWoodLight
		}
		appendStockPlank(m, shift, float32(layer)*.075, float32(j-1)*.17+shift*.5, col)
	}
	return m
}

// ---------------------------------------------------------------------------
// Stone pile: three layers (4 / 3 / 2).

func appendStockStone(m *mesh.PropMesh, center math3d.Vec3, rx, ry, rz float32, sides int, col math3d.Vec3) {
	appendGem(m, center, rx, ry, rz, sides, col)
	appendGem(m, v(center.X+rx*.36, center.Y+ry*.50, center.Z+rz*.24), rx*.34, ry*.24, rz*.34, 3, colToolStoneDark)
}

func stonePileLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch layer {
	case 0:
		appendStockStone(m, v(-.24, .125, -.18), .170, .125, .150, 5, colToolStone)
		appendStockStone(m, v(.25, .120, -.15), .160, .120, .140, 5, colToolStoneDark)
		appendStockStone(m, v(-.23, .125, .21), .150, .120, .160, 5, colToolStoneDark)
		appendStockStone(m, v(.24, .120, .22), .170, .120, .150, 5, colToolStone)
	case 1:
		appendStockStone(m, v(-.22, .335, -.01), .145, .110, .140, 5, colToolStone)
		appendStockStone(m, v(.23, .330, .01), .150, .115, .135, 5, colToolStoneDark)
		appendStockStone(m, v(.00, .335, .19), .140, .110, .135, 5, colToolStone)
	case 2:
		appendStockStone(m, v(-.10, .540, .03), .125, .100, .120, 5, colToolStoneDark)
		appendStockStone(m, v(.11, .535, -.03), .120, .100, .120, 5, colToolStone)
	}
	return m
}

// ---------------------------------------------------------------------------
// Grain sacks: three layers (3 / 2 / 2), simplified tied sacks.

func appendStockSack(m *mesh.PropMesh, x, y, z, sc float32, col, tie math3d.Vec3) {
	mesh.AppendTaperedPrism(m, v(x, y, z), v(x, y+.16*sc, z), .12*sc, .15*sc, 4, col)
	mesh.AppendTaperedPrism(m, v(x, y+.16*sc, z), v(x, y+.29*sc, z), .15*sc, .06*sc, 4, col)
	mesh.AppendCylinder(m, v(x, y+.278*sc, z), v(x, y+.305*sc, z), .078*sc, 3, tie)
}

func grainSackLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch layer {
	case 0:
		appendStockSack(m, -.24, 0, .01, 1.0, colItemSackLight, colItemClothBlue)
		appendStockSack(m, .00, 0, -.02, 1.0, colItemSack, colToolRope)
		appendStockSack(m, .24, 0, .01, 1.0, colItemSackLight, colItemClothBlue)
	case 1:
		appendStockSack(m, -.12, .31, .00, .95, colItemSackLight, colToolRope)
		appendStockSack(m, .13, .31, .00, .95, colItemSack, colItemClothBlue)
	case 2:
		appendStockSack(m, -.10, .60, .00, .88, colItemSackLight, colItemClothBlue)
		appendStockSack(m, .11, .60, .01, .88, colItemSack, colToolRope)
	}
	return m
}

// ---------------------------------------------------------------------------
// Fodder pile: three layers of two tied hay bundles plus loose straw.

func appendStockBale(m *mesh.PropMesh, x, y, z float32) {
	mesh.AppendTaperedPrism(m, v(x-.30, y, z), v(x+.30, y, z), .105, .105, 4, colItemWheatDark)
	mesh.AppendCylinder(m, v(x-.13, y, z), v(x-.10, y, z), .115, 4, colToolRope)
	mesh.AppendCylinder(m, v(x+.09, y, z), v(x+.12, y, z), .115, 4, colToolRope)
}

func appendStockLooseHay(m *mesh.PropMesh) {
	for k := 0; k < 7; k++ {
		a := float64(k)*.897 + .25
		dx, dz := float32(math.Cos(a)), float32(math.Sin(a))
		base := v(dx*.20, .018, dz*.20)
		tip := v(dx*(.42+float32(k%2)*.05), .030, dz*(.42+float32(k%2)*.05))
		mesh.AppendTaperedPrism(m, base, tip, .014, 0, 3, colItemWheat)
	}
}

func fodderPileLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch layer {
	case 0:
		appendStockBale(m, 0, .13, -.15)
		appendStockBale(m, 0, .13, .15)
		appendStockLooseHay(m)
	case 1:
		appendStockBale(m, 0, .39, -.11)
		appendStockBale(m, 0, .39, .11)
	case 2:
		appendStockBale(m, 0, .64, -.06)
		appendStockBale(m, 0, .64, .06)
	}
	return m
}

// ---------------------------------------------------------------------------
// Wool & cloth: two layers, each with two wool bundles and three cloth rolls.

func appendStockWool(m *mesh.PropMesh, x, y, z float32) {
	appendGem(m, v(x, y, z), .155, .110, .140, 5, colItemWool)
	appendGem(m, v(x+.10, y+.06, z+.03), .075, .070, .075, 4, colItemWoolDark)
	appendGem(m, v(x-.10, y+.05, z-.04), .075, .070, .075, 4, colItemWool)
	mesh.AppendCylinder(m, v(x, y-.055, z), v(x, y-.025, z), .158, 4, colToolRope)
}

func appendStockClothRoll(m *mesh.PropMesh, x, y, z float32, band math3d.Vec3) {
	mesh.AppendCylinder(m, v(x-.19, y, z), v(x+.19, y, z), .062, 5, colItemCloth)
	mesh.AppendCylinder(m, v(x-.06, y, z), v(x-.02, y, z), .068, 4, band)
}

func woolClothLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	base := float32(layer) * .38
	bands := []math3d.Vec3{colItemClothBlue, colItemClothRed, colItemClothBlue}
	for j, z := range []float32{.18, .02, -.14} {
		appendStockClothRoll(m, -.04, base+.075, z, bands[(j+layer)%len(bands)])
	}
	appendStockWool(m, -.22, base+.26, -.02)
	appendStockWool(m, .21, base+.26, -.01)
	return m
}

// ---------------------------------------------------------------------------
// Tool rack: always-visible wooden frame with five reused crude tools hung by
// rows. Layer 0: shears + tongs, layer 1: axe + hammer, layer 2: hoe.

func toolRackStructure() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendBox(m, v(-.62, 0, -.06), v(-.54, 1.74, .06), colToolWoodDark)
	mesh.AppendBox(m, v(.54, 0, -.06), v(.62, 1.74, .06), colToolWoodDark)
	mesh.AppendBox(m, v(-.62, 1.66, -.07), v(.62, 1.74, .07), colToolWood)
	mesh.AppendBox(m, v(-.62, .01, -.14), v(.62, .10, .14), colToolWoodDark)
	for _, y := range []float32{.55, 1.06, 1.59} {
		mesh.AppendBox(m, v(-.54, y-.035, -.04), v(.54, y+.035, .02), colToolWoodLight)
	}
	for _, peg := range []struct{ x, y float32 }{
		{-.32, .55}, {.30, .55}, {-.26, 1.06}, {.27, 1.06}, {0, 1.59},
	} {
		mesh.AppendTaperedPrism(m, v(peg.x, peg.y, .02), v(peg.x, peg.y, .14), .022, .018, 3, colToolWood)
	}
	return m
}

func toolRackLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	type hangingTool struct {
		id  string
		x   float32
		top float32
	}
	var hanging []hangingTool
	switch layer {
	case 0:
		hanging = []hangingTool{{"item-shears-crude", -.32, .565}, {"item-tongs-crude", .30, .565}}
	case 1:
		hanging = []hangingTool{{"item-axe-crude", -.26, 1.075}, {"item-hammer-crude", .27, 1.075}}
	case 2:
		hanging = []hangingTool{{"item-hoe-crude", 0, 1.605}}
	}
	for _, h := range hanging {
		spec, ok := LookupTool(h.id)
		if !ok {
			continue
		}
		appendStockTool(m, spec.Build(), h.x, h.top, .12)
	}
	return m
}

// ---------------------------------------------------------------------------
// Ale barrel: always-visible open barrel with hoops, lid and spigot. The two
// layers hold simplified ale tankards and wine bottles (item-ale/item-wine
// prototypes, kept small to respect the 480-triangle full-state budget).

func aleBarrelStructure() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0, 0), v(0, .04, 0), .285, .285, 6, colToolWoodDark)
	mesh.AppendTaperedPrism(m, v(0, .04, 0), v(0, .30, 0), .27, .34, 8, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, .30, 0), v(0, .60, 0), .34, .30, 8, colToolWoodLight)
	mesh.AppendCylinder(m, v(0, .10, 0), v(0, .14, 0), .315, 6, colToolIronDark)
	mesh.AppendCylinder(m, v(0, .46, 0), v(0, .50, 0), .35, 6, colToolIronDark)
	appendFlatDisc(m, v(0, .605, 0), .27, 8, colToolWoodDark, true)
	// The removed lid lies flat on the ground beside the barrel (5-sided,
	// 16 triangles), tucked close enough to stay in the right-shifted preview
	// frame. An upright narrow panel read as a detached slab; the flat round
	// lid reads as part of the open barrel and keeps the structure at 180
	// triangles, inside the 180-tri target.
	mesh.AppendTaperedPrism(m, v(.50, .012, -.12), v(.50, .046, -.12), .205, .190, 5, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0, .16, .30), v(0, .16, .40), .032, .026, 4, colToolWoodDark)
	return m
}

func appendStockAle(m *mesh.PropMesh, x, y, z, sc float32) {
	mesh.AppendTaperedPrism(m, v(x, y, z), v(x, y+.15*sc, z), .070*sc, .085*sc, 5, colItemAle)
	mesh.AppendCylinder(m, v(x, y+.14*sc, z), v(x, y+.165*sc, z), .092*sc, 4, colToolWoodDark)
	appendGem(m, v(x, y+.170*sc, z), .085*sc, .028*sc, .085*sc, 4, colItemFoam)
	mesh.AppendTaperedPrism(m, v(x+.075*sc, y+.04*sc, z), v(x+.125*sc, y+.14*sc, z), .012*sc, .012*sc, 3, colToolWoodDark)
}

func appendStockWine(m *mesh.PropMesh, x, y, z, sc float32) {
	mesh.AppendTaperedPrism(m, v(x, y, z), v(x, y+.16*sc, z), .055*sc, .065*sc, 5, colItemClay)
	mesh.AppendTaperedPrism(m, v(x, y+.16*sc, z), v(x, y+.23*sc, z), .065*sc, .025*sc, 5, colItemClay)
	mesh.AppendCylinder(m, v(x, y+.23*sc, z), v(x, y+.29*sc, z), .022*sc, 3, colItemClayDark)
	appendGem(m, v(x, y+.30*sc, z), .024*sc, .015*sc, .024*sc, 3, colItemClothRed)
}

func aleBarrelLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch layer {
	case 0:
		appendStockAle(m, -.12, .55, .00, .95)
		appendStockWine(m, .13, .55, -.03, .90)
	case 1:
		appendStockAle(m, -.01, .55, .12, .95)
		appendStockWine(m, .02, .55, -.13, .90)
	}
	return m
}
