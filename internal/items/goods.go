package items

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// ItemGroup is one of the four frozen 0.3.1 item groups in ASSETS §4.6.
type ItemGroup string

const (
	ItemGroupRaw     ItemGroup = "raw"
	ItemGroupFarm    ItemGroup = "farm"
	ItemGroupFood    ItemGroup = "food"
	ItemGroupTextile ItemGroup = "textile"
)

// ItemOrigin records the mesh origin convention so theme metadata can place
// hand/back mounts consistently. Center items have their geometry centred on
// the origin; bottom items stand on Y=0; the legacy log keeps its ground
// centre origin.
type ItemOrigin string

const (
	ItemOriginCenter       ItemOrigin = "center"
	ItemOriginBottom       ItemOrigin = "bottom"
	ItemOriginGroundCenter ItemOrigin = "ground-center"
)

// ItemSpec is one frozen 0.3.1 item asset: stable ID, group, shared icon key,
// triangle budget, origin convention, optionally the standing height used for
// grip offsets, and a deterministic mesh builder. The theme kit owns display
// names, mounts, use clips and preview grouping.
type ItemSpec struct {
	ID      string
	Group   ItemGroup
	IconKey string
	Budget  int
	Origin  ItemOrigin
	// Height is the mesh height above the origin for OriginBottom items
	// (sack/jar/bucket body). It is 0 for the other origin conventions.
	Height float32
	Build  func() *mesh.PropMesh
}

// itemCatalog is the canonical ASSETS §4.6 order: raw/build materials (7),
// gathered/farm produce (9), processed/food (9), textile/clothing (4).
var itemCatalog = []ItemSpec{
	{ID: "item-stick", Group: ItemGroupRaw, IconKey: "icon-item-stick", Budget: 50, Origin: ItemOriginCenter, Build: Stick},
	{ID: "item-log", Group: ItemGroupRaw, IconKey: "icon-item-log", Budget: 160, Origin: ItemOriginGroundCenter, Build: Log},
	{ID: "item-plank", Group: ItemGroupRaw, IconKey: "icon-item-plank", Budget: 110, Origin: ItemOriginCenter, Build: Plank},
	{ID: "item-stone", Group: ItemGroupRaw, IconKey: "icon-item-stone", Budget: 60, Origin: ItemOriginCenter, Build: Stone},
	{ID: "item-brick", Group: ItemGroupRaw, IconKey: "icon-item-brick", Budget: 70, Origin: ItemOriginCenter, Build: Brick},
	{ID: "item-lime", Group: ItemGroupRaw, IconKey: "icon-item-lime", Budget: 120, Origin: ItemOriginBottom, Height: 0.42, Build: Lime},
	{ID: "item-charcoal", Group: ItemGroupRaw, IconKey: "icon-item-charcoal", Budget: 100, Origin: ItemOriginBottom, Height: 0.30, Build: Charcoal},

	{ID: "item-berries", Group: ItemGroupFarm, IconKey: "icon-item-berries", Budget: 80, Origin: ItemOriginCenter, Build: Berries},
	{ID: "item-mushroom", Group: ItemGroupFarm, IconKey: "icon-item-mushroom", Budget: 70, Origin: ItemOriginCenter, Build: Mushroom},
	{ID: "item-herb", Group: ItemGroupFarm, IconKey: "icon-item-herb", Budget: 80, Origin: ItemOriginCenter, Build: Herb},
	{ID: "item-fish", Group: ItemGroupFarm, IconKey: "icon-item-fish", Budget: 110, Origin: ItemOriginCenter, Build: Fish},
	{ID: "item-game", Group: ItemGroupFarm, IconKey: "icon-item-game", Budget: 150, Origin: ItemOriginCenter, Build: Game},
	{ID: "item-wheat", Group: ItemGroupFarm, IconKey: "icon-item-wheat", Budget: 90, Origin: ItemOriginCenter, Build: Wheat},
	{ID: "item-vegetable", Group: ItemGroupFarm, IconKey: "icon-item-vegetable", Budget: 100, Origin: ItemOriginCenter, Build: Vegetable},
	{ID: "item-fruit", Group: ItemGroupFarm, IconKey: "icon-item-fruit", Budget: 100, Origin: ItemOriginCenter, Build: Fruit},
	{ID: "item-grapes", Group: ItemGroupFarm, IconKey: "icon-item-grapes", Budget: 100, Origin: ItemOriginCenter, Build: Grapes},

	{ID: "item-flour", Group: ItemGroupFood, IconKey: "icon-item-flour", Budget: 110, Origin: ItemOriginBottom, Height: 0.38, Build: Flour},
	{ID: "item-bread", Group: ItemGroupFood, IconKey: "icon-item-bread", Budget: 90, Origin: ItemOriginCenter, Build: Bread},
	{ID: "item-meal", Group: ItemGroupFood, IconKey: "icon-item-meal", Budget: 170, Origin: ItemOriginCenter, Build: Meal},
	{ID: "item-honey", Group: ItemGroupFood, IconKey: "icon-item-honey", Budget: 90, Origin: ItemOriginBottom, Height: 0.24, Build: Honey},
	{ID: "item-egg", Group: ItemGroupFood, IconKey: "icon-item-egg", Budget: 60, Origin: ItemOriginCenter, Build: Egg},
	{ID: "item-milk", Group: ItemGroupFood, IconKey: "icon-item-milk", Budget: 110, Origin: ItemOriginBottom, Height: 0.28, Build: Milk},
	{ID: "item-meat", Group: ItemGroupFood, IconKey: "icon-item-meat", Budget: 110, Origin: ItemOriginCenter, Build: Meat},
	{ID: "item-ale", Group: ItemGroupFood, IconKey: "icon-item-ale", Budget: 110, Origin: ItemOriginBottom, Height: 0.22, Build: Ale},
	{ID: "item-wine", Group: ItemGroupFood, IconKey: "icon-item-wine", Budget: 130, Origin: ItemOriginBottom, Height: 0.34, Build: Wine},

	{ID: "item-wool", Group: ItemGroupTextile, IconKey: "icon-item-wool", Budget: 90, Origin: ItemOriginCenter, Build: Wool},
	{ID: "item-leather", Group: ItemGroupTextile, IconKey: "icon-item-leather", Budget: 100, Origin: ItemOriginCenter, Build: Leather},
	{ID: "item-cloth", Group: ItemGroupTextile, IconKey: "icon-item-cloth", Budget: 110, Origin: ItemOriginCenter, Build: Cloth},
	{ID: "item-clothes", Group: ItemGroupTextile, IconKey: "icon-item-clothes", Budget: 140, Origin: ItemOriginCenter, Build: Clothes},
}

// Items returns the 29 frozen 0.3.1 item specs in ASSETS order, including the
// preserved 0.3.0 item-log. The returned slice is a copy; each Build call
// returns a fresh mesh.
func Items() []ItemSpec {
	return append([]ItemSpec(nil), itemCatalog...)
}

// LookupItem finds an item spec by stable asset ID.
func LookupItem(id string) (ItemSpec, bool) {
	for _, spec := range itemCatalog {
		if spec.ID == id {
			return spec, true
		}
	}
	return ItemSpec{}, false
}

// 0.3.1 item palette: warm low-poly baked vertex colours matching the tools
// and residents. No material alpha tags are introduced by items.
var (
	colItemSack      = mesh.HexLinear(0xcdbb96)
	colItemSackLight = mesh.HexLinear(0xe6dcc3)
	colItemLeaf      = mesh.HexLinear(0x80a449)
	colItemLeafDark  = mesh.HexLinear(0x3c5a2e)
	colItemBerry     = mesh.HexLinear(0xcd4153)
	colItemBerryDark = mesh.HexLinear(0x81283e)
	colItemGrape     = mesh.HexLinear(0x9160ae)
	colItemGrapeDark = mesh.HexLinear(0x583675)
	colItemFish      = mesh.HexLinear(0x7f9aaa)
	colItemFishDark  = mesh.HexLinear(0x536b7d)
	colItemFur       = mesh.HexLinear(0x7b5638)
	colItemFurDark   = mesh.HexLinear(0x5a3d28)
	colItemBread     = mesh.HexLinear(0xb67a3e)
	colItemBreadDark = mesh.HexLinear(0x8c5a2c)
	colItemCrumb     = mesh.HexLinear(0xe2c08a)
	colItemMeat      = mesh.HexLinear(0xa9574c)
	colItemMeatDark  = mesh.HexLinear(0x7a3a35)
	colItemFat       = mesh.HexLinear(0xe6d4b4)
	colItemHoney     = mesh.HexLinear(0xd39b34)
	colItemAle       = mesh.HexLinear(0xb47d3c)
	colItemFoam      = mesh.HexLinear(0xf0e6cc)
	colItemClay      = mesh.HexLinear(0xa9663f)
	colItemClayDark  = mesh.HexLinear(0x7d472c)
	colItemEgg       = mesh.HexLinear(0xeedfbe)
	colItemCharcoal  = mesh.HexLinear(0x2c2b2d)
	colItemWool      = mesh.HexLinear(0xe4dcc7)
	colItemWoolDark  = mesh.HexLinear(0xbdb296)
	colItemCloth     = mesh.HexLinear(0xd3c19a)
	colItemClothBlue = mesh.HexLinear(0x4e7485)
	colItemClothRed  = mesh.HexLinear(0x9b4a3f)
	colItemGreen     = mesh.HexLinear(0x99ba57)
	colItemOrange    = mesh.HexLinear(0xc87b3d)
	colItemYellow    = mesh.HexLinear(0xd4a33d)
	colItemBrick     = mesh.HexLinear(0xa9533c)
	colItemBrickDark = mesh.HexLinear(0x7d3a2b)
	colItemMushroom  = mesh.HexLinear(0xcc6436)
	colItemMushroomD = mesh.HexLinear(0x974226)
	colItemLime      = mesh.HexLinear(0xeae2d1)
	colItemWheat     = mesh.HexLinear(0xd6b15a)
	colItemWheatDark = mesh.HexLinear(0xa8853b)
)

// appendTri adds one flat-shaded triangle. Procedural mesh primitives emit
// model-space front faces with geometric winding opposite to the outward
// storage normal, so this helper reverses the natural outward winding while
// keeping the outward shading normal. Callers pass vertices in outward order.
func appendTri(m *mesh.PropMesh, a, b, c, color math3d.Vec3) {
	if m == nil {
		return
	}
	geo := b.Sub(a).Cross(c.Sub(a))
	if geo.Dot(geo) < 1e-12 {
		return
	}
	n := geo.Norm()
	col := math3d.Vec4{X: color.X, Y: color.Y, Z: color.Z, W: 0}
	base := uint32(len(m.Vertices))
	m.Vertices = append(m.Vertices,
		mesh.PropVertex{Pos: a, Normal: n, Color: col},
		mesh.PropVertex{Pos: c, Normal: n, Color: col},
		mesh.PropVertex{Pos: b, Normal: n, Color: col},
	)
	m.Indices = append(m.Indices, base, base+1, base+2)
}

// appendGem appends a low-poly double-pointed blob (an equator ring with a
// top and bottom point), useful for fruit, berries, stones, egg shapes and
// wool tufts. sides=4 gives 8 triangles, sides=5 gives 10 and sides=6 gives
// 12. The origin is the centre; ry is the half-height.
func appendGem(m *mesh.PropMesh, center math3d.Vec3, rx, ry, rz float32, sides int, color math3d.Vec3) {
	if m == nil || sides < 3 || rx <= 0 || ry <= 0 || rz <= 0 {
		return
	}
	ring := make([]math3d.Vec3, sides)
	for i := 0; i < sides; i++ {
		a := float64(i) / float64(sides) * 2 * math.Pi
		ring[i] = v(center.X+rx*float32(math.Cos(a)), center.Y, center.Z+rz*float32(math.Sin(a)))
	}
	bottom := v(center.X, center.Y-ry, center.Z)
	top := v(center.X, center.Y+ry, center.Z)
	for i := 0; i < sides; i++ {
		j := (i + 1) % sides
		appendTri(m, ring[i], ring[j], bottom, color)
		appendTri(m, ring[i], top, ring[j], color)
	}
}

// appendSack appends a tied cloth sack standing on Y=0: two faceted body
// sections, a rope tie and a gathered top. Sides=6 gives 84 triangles.
func appendSack(m *mesh.PropMesh, height, rBottom, rBelly, rNeck, rTop float32, sides int, bag, tie, top math3d.Vec3) {
	if m == nil || height <= 0 {
		return
	}
	mesh.AppendTaperedPrism(m, v(0, 0, 0), v(0, height*0.34, 0), rBottom, rBelly, sides, bag)
	mesh.AppendTaperedPrism(m, v(0, height*0.34, 0), v(0, height*0.80, 0), rBelly, rNeck, sides, bag)
	mesh.AppendCylinder(m, v(0, height*0.78, 0), v(0, height*0.835, 0), rNeck*1.18, 4, tie)
	mesh.AppendTaperedPrism(m, v(0, height*0.815, 0), v(0, height, 0), rNeck, rTop, 5, top)
}

// appendRoundedItem joins two rings between shallow end caps. Separate
// shoulder and belly widths keep small food readable with just 4n triangles.
func appendRoundedItem(m *mesh.PropMesh, center math3d.Vec3, n int, lowerY, upperY, lowerR, upperR, bottom, top float32, body, base math3d.Vec3) {
	point := func(i int, y, r float32) math3d.Vec3 {
		a := 2 * math.Pi * float64(i%n) / float64(n)
		return center.Add(v(r*float32(math.Cos(a)), y, -r*float32(math.Sin(a))))
	}
	for i := 0; i < n; i++ {
		a, b := point(i, lowerY, lowerR), point(i+1, lowerY, lowerR)
		c, d := point(i+1, upperY, upperR), point(i, upperY, upperR)
		appendTri(m, b, a, center.Add(v(0, bottom, 0)), base)
		mesh.AppendQuad(m, a, b, c, d, b.Sub(a).Cross(d.Sub(a)).Norm(), body)
		appendTri(m, d, c, center.Add(v(0, top, 0)), body)
	}
}
