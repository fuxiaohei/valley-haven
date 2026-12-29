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
// A stockRing specifies the axial coordinate, two radii and the colour
// leading to the next ring. Shared rims keep bindings flush with the load.
type stockRing struct {
	h, rx, rz float32
	col       math3d.Vec3
}

func stockProfile(m *mesh.PropMesh, center math3d.Vec3, horizontal bool, n int, rings ...stockRing) {
	point := func(r stockRing, j int) math3d.Vec3 {
		a := (float64(j%n) + .5) * 2 * math.Pi / float64(n)
		x, z := r.rx*float32(math.Sin(a)), r.rz*float32(math.Cos(a))
		if horizontal {
			return center.Add(v(r.h, -x, z))
		}
		return center.Add(v(x, r.h, z))
	}
	for i, r := range rings[:len(rings)-1] {
		next := rings[i+1]
		for j := 0; j < n; j++ {
			a, b, c, d := point(r, j), point(r, j+1), point(next, j+1), point(next, j)
			mesh.AppendQuad(m, a, b, c, d, b.Sub(a).Cross(d.Sub(a)).Norm(), r.col)
		}
	}
	lo, hi := rings[0], rings[len(rings)-1]
	for j := 1; j < n-1; j++ {
		appendTri(m, point(lo, 0), point(lo, j+1), point(lo, j), lo.col)
		appendTri(m, point(hi, 0), point(hi, j), point(hi, j+1), hi.col)
	}
}

func appendStockLog(m *mesh.PropMesh, x, y, z float32) {
	bark := mesh.HexLinear(0x885032)
	if z < 0 {
		bark = colToolWood
	}
	stockProfile(m, v(x, y, z), true, 8,
		stockRing{-.425, .079, .079, colNodeCut}, stockRing{-.417, .098, .098, bark},
		stockRing{.417, .098, .098, colToolWoodDark}, stockRing{.425, .079, .079, colNodeCut})
	for _, side := range []float32{-1, 1} {
		mesh.AppendCylinder(m, v(x+side*.424, y+.006, z), v(x+side*.427, y+.006, z), .047, 5, colItemBread)
	}
	mesh.AppendTaperedPrism(m, v(x-.30, y+.036, z+.085), v(x+.19, y+.036, z+.085), .007, .002, 3, colToolWoodDark)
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
	stockProfile(m, v(x, y, z), true, 8, stockRing{-.40, .04, .088, col}, stockRing{.40, .04, .088, colNodeCut})
	for _, side := range []float32{1} {
		mesh.AppendTaperedPrism(m, v(x-.31, y+.038, z+.019*side), v(x+.24+side*.07, y+.038, z+.015*side), .003, .001, 3, colToolWoodDark)
	}
}
func plankPileLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	shift := float32(layer%2)*.01 - .005
	for j := 0; j < 3; j++ {
		col := colToolWood
		if (layer+j)%2 == 1 {
			col = colToolWoodLight
		}
		appendStockPlank(m, shift*3+.014*float32((j+layer)%3), .037+float32(layer)*.074, float32(j-1)*.17+shift*.5, col)
	}
	return m
}

// ---------------------------------------------------------------------------
// Stone pile: three layers (4 / 3 / 2).

func stonePileLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Broad, flat bearing faces with offset joints between courses.
	courses := [][][2]float32{{{-.196, -.156}, {.194, -.151}, {-.198, .145}, {.185, .15}}, {{-.19, -.076}, {.186, -.071}, {0, .14}}, {{-.13, .01}, {.143, -.02}}}
	colors := []math3d.Vec3{mesh.HexLinear(0x918a77), mesh.HexLinear(0xaaa18b), mesh.HexLinear(0x868578), mesh.HexLinear(0xb6af99)}
	for j, pt := range courses[layer] {
		r := float32(.212) - float32(layer)*.024
		col := colors[(j+layer)%4]
		stockProfile(m, v(pt[0], float32(layer)*.18, pt[1]), false, 7,
			stockRing{0, r * .79, .12, col.Scale(.76)}, stockRing{.039, r, .157, col},
			stockRing{.139, r * .94, .15, col.Scale(1.12)}, stockRing{.18, r * .76, .125, col.Scale(1.17)})
	}
	return m
}

// ---------------------------------------------------------------------------
// Grain sacks: three layers (3 / 2 / 2), simplified tied sacks.

func appendStockSack(m *mesh.PropMesh, x, y, z, sc float32, col, tie math3d.Vec3) {
	stockProfile(m, v(x, y, z), false, 7,
		stockRing{0, .112 * sc, .123, col.Scale(.76)}, stockRing{.038, .137 * sc, .148, col},
		stockRing{.145, .145 * sc, .162, col}, stockRing{.205, .108 * sc, .124, col},
		stockRing{.238, .05, .052, tie}, stockRing{.261, .045, .05, col},
		stockRing{.294, .072, .077, colItemBreadDark})
}
func grainSackLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch layer {
	case 0:
		appendStockSack(m, -.24, 0, .01, 1.0, colItemSackLight, colItemClothBlue)
		appendStockSack(m, .00, 0, -.02, 1.0, colItemSack, colToolRope)
		appendStockSack(m, .24, 0, .01, 1.0, colItemSackLight, colItemClothBlue)
	case 1:
		appendStockSack(m, -.12, .2, .00, .95, colItemSackLight, colToolRope)
		appendStockSack(m, .13, .2, .00, .95, colItemSack, colItemClothBlue)
	case 2:
		appendStockSack(m, -.10, .4, .00, .88, colItemSackLight, colItemClothBlue)
		appendStockSack(m, .11, .4, .01, .88, colItemSack, colToolRope)
	}
	return m
}

// ---------------------------------------------------------------------------
// Fodder pile: three layers of two tied hay bundles plus loose straw.

// Each bundle narrows under a single binding and fans out into uneven
// cut ends. Vary the rim and straw lengths without randomising layer rebuilds.
func appendStockBale(m *mesh.PropMesh, x, y, z float32) {
	seed := int(y*100) + int(z*50) + 10
	shades := [...]math3d.Vec3{colItemWheat, mesh.HexLinear(0xe6bf60), mesh.HexLinear(0xbc913e), mesh.HexLinear(0xd9aa46)}
	point := func(i int, axial, r float32) math3d.Vec3 {
		a := (float64(i%8) + .5) * math.Pi / 4
		return v(x+axial, y-r*float32(math.Sin(a)), z+1.14*r*float32(math.Cos(a)))
	}
	for i := 0; i < 8; i++ {
		a, b := point(i, -.023, .107), point(i+1, -.023, .107)
		c, d := point(i+1, .023, .107), point(i, .023, .107)
		appendTri(m, a, b, c, colItemBreadDark)
		appendTri(m, a, c, d, colItemBreadDark)
		for _, side := range []int{-1, 1} {
			sign := float32(side)
			rim := func(j int) math3d.Vec3 {
				k := (j%8*5 + seed + side) % 7
				return point(j, sign*(.245+.011*float32(k)), .128+.003*float32(k%4))
			}
			u, w := point(i, sign*.023, .107), point(i+1, sign*.023, .107)
			l, r := rim(i), rim(i+1)
			tri := func(a, b, c, col math3d.Vec3) {
				if side < 0 {
					b, c = c, b
				}
				appendTri(m, a, b, c, col)
			}
			k := seed + i*3 + side
			tri(u, w, r, shades[k%4])
			tri(u, r, l, shades[(k+1)%4])
			tri(v(x+sign*.257, y, z), l, r, shades[(k+2)%4])
			// Long, tapered strands break the silhouette beyond the rim.
			tip := point(i, sign*(.321+.011*float32(k%5)), .147+.007*float32(k%4))
			root := point(i, sign*.027, .109)
			tri(root, l.Add(r.Sub(l).Scale(.19)), tip, colItemCrumb)
			if i%4 != 1 {
				start := point(i, sign*.254, .045)
				tri(start, start.Add(point(i+1, sign*.254, .047).Sub(start).Scale(.55)), point(i, sign*(.31+.012*float32(k%4)), .072), shades[k%4])
			}
		}
	}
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
		appendStockBale(m, 0, .125, -.13)
		appendStockBale(m, 0, .125, .13)
		appendStockLooseHay(m)
	case 1:
		appendStockBale(m, -.02, .37, -.11)
		appendStockBale(m, -.02, .37, .11)
	case 2:
		appendStockBale(m, .012, .614, -.12)
		appendStockBale(m, .012, .614, .12)
	}
	return m
}

// ---------------------------------------------------------------------------
// Wool & cloth: two layers, each with two wool bundles and three cloth rolls.

func appendStockWool(m *mesh.PropMesh, x, y, z float32) {
	stockProfile(m, v(x, y, z), false, 7,
		stockRing{-.115, .146, .164, colItemWoolDark}, stockRing{-.046, .182, .201, colItemWool},
		stockRing{.062, .182, .195, colItemWool}, stockRing{.115, .146, .161, colItemWool})
	mesh.AppendBox(m, v(x-.014, y-.087, z-.197), v(x+.014, y+.119, z+.197), colToolRope)
}

func appendStockClothRoll(m *mesh.PropMesh, x, y, z float32, band math3d.Vec3) {
	stockProfile(m, v(x, y, z), true, 7, stockRing{-.38, .076, .077, band}, stockRing{-.06, .076, .077, colItemCloth}, stockRing{-.015, .076, .077, band}, stockRing{.38, .076, .077, colItemCloth})
	mesh.AppendCylinder(m, v(x+.379, y, z), v(x+.383, y, z), .034, 5, band)
}
func woolClothLayer(layer int) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	base := float32(layer) * .38
	bands := []math3d.Vec3{colItemClothBlue, colItemClothRed, colItemClothBlue}
	for j, z := range []float32{.18, .02, -.14} {
		appendStockClothRoll(m, 0, base+.075, z, bands[(j+layer)%len(bands)])
	}
	appendStockWool(m, -.18, base+.26, -.02)
	appendStockWool(m, .18, base+.26, -.01)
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
	for _, x := range []float32{-.58, .58} {
		mesh.AppendBox(m, v(x-.077, 0, -.26), v(x+.077, .115, .26), colToolWood)
		mesh.AppendBox(m, v(x-.05, 1.565, -.08), v(x+.05, 1.617, .08), colToolRope)
		mesh.AppendTaperedPrism(m, v(x, 1.31, -.04), v(x*.46, 1.68, -.04), .052, .048, 4, colToolWood)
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
	stockProfile(m, v(0, 0, 0), false, 8,
		stockRing{0, .264, .264, colToolWoodDark}, stockRing{.078, .298, .298, colToolIronDark},
		stockRing{.115, .307, .307, colToolWood}, stockRing{.296, .343, .343, colToolWood},
		stockRing{.466, .309, .309, colToolIronDark}, stockRing{.504, .302, .302, colToolWood},
		stockRing{.59, .278, .278, colToolWoodLight}, stockRing{.59, .240, .240, colToolWoodDark},
		stockRing{.55, .234, .234, colToolWoodDark})
	mesh.AppendCylinder(m, v(.52, 0, -.12), v(.52, .032, -.12), .22, 6, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0, .173, .267), v(0, .173, .41), .038, .03, 4, colToolWoodDark)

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
