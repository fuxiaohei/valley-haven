package items

// 0.3.1 step 10: procedural resource-node parts. The theme kit reuses the
// existing Natural meshes for full trees, bushes, rocks and ground grass; the
// builders in this file supply only the new state pieces (stumps, fruit,
// fungi, herbs, fishing tackle, fallen twigs, gravel, hives and bees). All
// meshes use the same warm flat-shaded low-poly language as the tools and
// items, sit on the Y=0 ground plane with +Z as the preview front, and are
// deterministic.

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// Resource-node palette. Reuses the item/tool colours where the material is
// shared (berries, leaves, bark, stone, rope) and adds only the missing
// materials so the nodes stay in the 0.3.x warm palette family.
var (
	colNodeBark      = mesh.HexLinear(0x8c5a32)
	colNodeBarkDark  = mesh.HexLinear(0x5a3b22)
	colNodeCut       = mesh.HexLinear(0xd8b17a)
	colNodeCutDark   = mesh.HexLinear(0xb48750)
	colNodeSoil      = mesh.HexLinear(0x4e3d2c)
	colNodeMush      = mesh.HexLinear(0xc4663a)
	colNodeMushDark  = mesh.HexLinear(0x964326)
	colNodeMushGold  = mesh.HexLinear(0xc98a3e)
	colNodeStem      = mesh.HexLinear(0xe8d6b2)
	colNodeGill      = mesh.HexLinear(0xd9c199)
	colNodeHerb      = mesh.HexLinear(0x7f9f4a)
	colNodeHerbDark  = mesh.HexLinear(0x48633a)
	colNodeHerbLight = mesh.HexLinear(0x9bb95c)
	colNodeGold      = mesh.HexLinear(0xd6ae4e)
	colNodeStone     = mesh.HexLinear(0x8b8d86)
	colNodeStoneDark = mesh.HexLinear(0x676a63)
	colNodeTwig      = mesh.HexLinear(0x7d5c3c)
	colNodeTwigDark  = mesh.HexLinear(0x5d442d)
	colNodeHive      = mesh.HexLinear(0xc99a50)
	colNodeHiveDark  = mesh.HexLinear(0xa57a3c)
	colNodeHiveLight = mesh.HexLinear(0xdfb66a)
	colNodeBee       = mesh.HexLinear(0xe2b142)
	colNodeLine      = mesh.HexLinear(0xd7c9a8)
)

// appendFlatDisc adds a single-sided horizontal fan at center.Y. up selects
// the +Y face (soil, cut wood); otherwise the fan faces -Y (mushroom gills).
func appendFlatDisc(m *mesh.PropMesh, center math3d.Vec3, radius float32, sides int, color math3d.Vec3, up bool) {
	if sides < 3 || radius <= 0 {
		return
	}
	for i := 0; i < sides; i++ {
		a := 2 * math.Pi * float64(i) / float64(sides)
		b := 2 * math.Pi * float64(i+1) / float64(sides)
		sinSign := float32(-1)
		if !up {
			sinSign = 1
		}
		p := math3d.Vec3{X: center.X + radius*float32(math.Cos(a)), Y: center.Y, Z: center.Z + sinSign*radius*float32(math.Sin(a))}
		q := math3d.Vec3{X: center.X + radius*float32(math.Cos(b)), Y: center.Y, Z: center.Z + sinSign*radius*float32(math.Sin(b))}
		appendTri(m, center, p, q, color)
	}
}

// TreeStump builds the harvested broadleaf stump: a faceted trunk with a pale
// cut face, three root flares and one broken side stub. Ground origin, height
// about 0.33 m. Budget: <= 80 triangles (measured 77).
func TreeStump() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0, 0), v(0, .30, 0), .235, .185, 5, colNodeBark)
	appendFlatDisc(m, v(0, .302, 0), .18, 5, colNodeCut, true)
	appendFlatDisc(m, v(0, .305, 0), .075, 4, colNodeCutDark, true)
	for i := 0; i < 3; i++ {
		a := 0.55 + float64(i)*2.1
		dx, dz := float32(math.Cos(a)), float32(math.Sin(a))
		mesh.AppendTaperedPrism(m, v(dx*.16, .10, dz*.16), v(dx*.35, .012, dz*.35), .075, .028, 3, colNodeBarkDark)
	}
	// Broken side branch leaves a readable stump silhouette from the side.
	mesh.AppendTaperedPrism(m, v(.15, .20, .02), v(.30, .30, .08), .045, .028, 3, colNodeBarkDark)
	return m
}

// TreeStumpGround adds the stump's soil mark and pale wood chips, shown from
// harvested through regrowth. Budget: <= 40 triangles (measured 20).
func TreeStumpGround() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendFlatDisc(m, v(0, .006, 0), .38, 6, colNodeSoil, true)
	for i := 0; i < 7; i++ {
		a := 0.35 + float64(i)*2*math.Pi/7
		d := v(float32(math.Cos(a)), 0, float32(math.Sin(a)))
		t := v(-d.Z, 0, d.X)
		inner := float32(.24)
		outer := float32(.39) + float32(i%2)*.03
		p0 := v(0, .012, 0).Add(d.Scale(inner)).Add(t.Scale(.035))
		p1 := v(0, .012, 0).Add(d.Scale(inner)).Sub(t.Scale(.035))
		p2 := v(0, .012, 0).Add(d.Scale(outer)).Sub(t.Scale(.014))
		p3 := v(0, .012, 0).Add(d.Scale(outer)).Add(t.Scale(.014))
		appendTri(m, p0, p1, p2, colNodeCut)
		appendTri(m, p0, p2, p3, colNodeCut)
	}
	return m
}

// BerryClusters builds the fruiting layer of resource-berry-bush: five small
// clusters of three berries, each with one leaf, positioned on a bush about
// 1.8 m wide. Budget: <= 180 triangles (measured 180).
func BerryClusters() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	clusters := []struct{ x, y, z float32 }{
		{-.65, .65, .45}, {.48, .54, .69}, {.04, .87, .43}, {-.26, .54, -.69}, {.66, .73, -.24},
	}
	berry := [2]math3d.Vec3{colItemBerry, colItemBerryDark}
	for ci, c := range clusters {
		for bi, off := range []math3d.Vec3{{X: -.040, Y: .004, Z: 0}, {X: .038, Y: -.008, Z: .020}, {X: .004, Y: -.052, Z: -.022}} {
			appendGem(m, v(c.x+off.X, c.y+off.Y, c.z+off.Z), .065, .068, .065, 4, berry[(ci+bi)%2])
		}
		// One solid leaf bridges the cluster into the bush foliage.
		leaf := v(c.x+.010, c.y+.085, c.z-.010)
		mesh.AppendRoofPanel(m,
			leaf,
			leaf.Add(v(.12, .045, .025)),
			leaf.Add(v(.17, .000, .065)),
			leaf.Add(v(.05, -.030, .010)),
			.003, colItemLeaf)
	}
	return m
}

// Mushrooms builds the four mushroom caps of resource-mushroom-patch at
// different heights and hues. The kit adds a reused grass tuft under them.
// Ground origin, highest tip about 0.22 m. Budget: <= 160 triangles
// (measured 148).
func Mushrooms() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	specs := []struct {
		x, z, stemH, capR, leanX, leanZ float32
		capCol                          math3d.Vec3
	}{
		{-.18, .06, .100, .115, .016, .004, colNodeMush},
		{.16, .14, .076, .086, .004, .014, colNodeMushGold},
		{.26, -.14, .056, .066, -.010, .004, colNodeMush},
		{.00, -.22, .046, .056, .008, .006, colNodeMushDark},
	}
	for _, s := range specs {
		base := v(s.x, 0, s.z)
		top := v(s.x+s.leanX, s.stemH, s.z+s.leanZ)
		mesh.AppendTaperedPrism(m, base, top, s.capR*.27, s.capR*.20, 4, colNodeStem)
		center := v(top.X, s.stemH+s.capR*.28, top.Z)
		appendGem(m, center, s.capR, s.capR*.48, s.capR, 5, s.capCol)
		// Pale gills face down and only show from low angles.
		appendFlatDisc(m, v(center.X, s.stemH+s.capR*.06, center.Z), s.capR*.86, 5, colNodeGill, false)
		appendGem(m, v(center.X-s.capR*.34, center.Y+s.capR*.24, center.Z+s.capR*.10), s.capR*.15, s.capR*.045, s.capR*.15, 3, colItemCrumb)
	}
	return m
}

// Herbs builds the five leafy herb clumps of resource-herb-patch. Each clump
// has a short stem, six folded leaves and a golden flower head on every
// other clump. Ground origin, about 0.36 m tall. Budget: <= 200 triangles
// (measured 200).
func Herbs() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	clusters := []struct {
		x, z, h float32
	}{
		{-.34, .06, .26}, {.10, .28, .31}, {.32, -.08, .29}, {-.10, -.30, .34}, {.04, -.04, .38},
	}
	leaf := [3]math3d.Vec3{colNodeHerb, colNodeHerbDark, colNodeHerbLight}
	for ci, c := range clusters {
		mesh.AppendTaperedPrism(m, v(c.x, 0, c.z), v(c.x, c.h, c.z), .012, .006, 3, colNodeHerbDark)
		for j := 0; j < 6; j++ {
			a := float64(j)*2*math.Pi/6 + float64(ci)*.7
			dx, dz := float32(math.Cos(a)), float32(math.Sin(a))
			base := v(c.x+dx*.014, .015, c.z+dz*.014)
			reach := .15 + float32(j%2)*.035
			tip := v(c.x+dx*reach, c.h*(.66+.08*float32((j+ci)%3)), c.z+dz*reach)
			mid := base.Add(tip).Scale(.5)
			edge := v(-dz*.047, .028, dx*.047)
			fold := v(0, .048, 0)
			left, right := mid.Add(edge), mid.Sub(edge).Add(fold)
			ridge := mid.Add(fold)
			col := leaf[(ci+j)%3]
			appendTri(m, base, left, ridge, col)
			appendTri(m, left, tip, ridge, col)
			appendTri(m, tip, right, ridge, col.Scale(1.24))
			appendTri(m, right, base, ridge, col.Scale(1.24))
		}
		if ci == 0 || ci == 2 {
			appendGem(m, v(c.x, c.h+.010, c.z), .044, .038, .044, 5, colNodeGold)
		}
	}
	return m
}

// FishingBank builds the shore side of resource-fishing-spot: two stones, a
// short wooden post, a leaning rod and reed blades. Ground origin; the rod tip
// is the line attachment around 0.62 m high. Bank + line + bobber budget:
// <= 140 triangles.
func FishingBank() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, v(0, .050, 0), .30, .065, .24, 6, colNodeStone)
	appendGem(m, v(.26, .030, .13), .15, .045, .12, 5, colNodeStoneDark)
	mesh.AppendTaperedPrism(m, v(-.08, 0, -.06), v(-.08, .20, -.06), .042, .035, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(-.06, .16, -.04), v(.14, .62, .20), .018, .009, 4, colToolWoodLight)
	for i, r := range []struct{ x, z, h float32 }{{.25, -.16, .50}, {.31, -.10, .42}, {-.18, .16, .34}} {
		mesh.AppendTaperedPrism(m, v(r.x, 0, r.z), v(r.x+.045*float32(i-1), r.h, r.z-.025), .018, 0, 3, colNodeHerb)
	}
	return m
}

// FishingLine builds the sagging line from the rod tip to the bobber. The
// separate fishing-bobber part is the idle-animated piece. Budget: part of
// the fishing spot's <= 140 triangle bank + line + bobber target.
func FishingLine() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	tip := v(.14, .62, .20)
	mid := v(.205, .46, .30)
	top := v(.28, .195, .40)
	mesh.AppendTaperedPrism(m, tip, mid, .006, .005, 3, colNodeLine)
	mesh.AppendTaperedPrism(m, mid, top, .005, .006, 3, colNodeLine)
	return m
}

// FishingBobber builds the cream float with a red cap. Its origin is the
// float centre in world coordinates (the idle clip moves this part). Budget:
// part of the fishing spot's <= 140 triangle bank + line + bobber target.
func FishingBobber() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	c := v(.28, .070, .40)
	appendGem(m, c, .050, .050, .050, 5, colItemEgg)
	mesh.AppendTaperedPrism(m, v(c.X, c.Y+.035, c.Z), v(c.X, c.Y+.13, c.Z), .026, .010, 5, colToolRed)
	return m
}

// FallenBranches builds resource-ground-branches: three loose twigs, one
// upturned stub and two small leaves on the ground. Budget: <= 90 triangles
// (measured 80).
func FallenBranches() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(-.40, .040, .04), v(.36, .055, -.02), .034, .022, 4, colNodeTwig)
	mesh.AppendTaperedPrism(m, v(-.22, .035, -.26), v(.30, .045, .20), .028, .018, 4, colNodeTwigDark)
	mesh.AppendTaperedPrism(m, v(-.08, .030, .16), v(.24, .040, .34), .022, .014, 3, colNodeTwig)
	mesh.AppendTaperedPrism(m, v(.08, .050, .00), v(.18, .20, .06), .022, .010, 3, colNodeTwigDark)
	mesh.AppendRoofPanel(m,
		v(-.30, .050, .12), v(-.18, .055, .16), v(-.12, .045, .27), v(-.24, .040, .23),
		.003, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(.24, .055, -.18), v(.34, .060, -.14), v(.39, .050, -.05), v(.29, .045, -.09),
		.003, colNodeHerb)
	return m
}

// RubbleGravel builds the loose chips around the reused Natural rock in
// resource-rubble-pile. The kit also reuses this mesh at a smaller scale as
// the residual pebbles left after harvesting. Budget: <= 120 triangles
// (measured 56).
func RubbleGravel() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	stones := []struct {
		x, y, z, rx, ry, rz float32
		sides               int
		col                 math3d.Vec3
	}{
		{.38, .040, .10, .110, .075, .100, 5, colNodeStone},
		{-.42, .035, .16, .095, .060, .085, 4, colNodeStoneDark},
		{.10, .030, -.42, .085, .055, .075, 4, colNodeStone},
		{-.12, .025, -.30, .060, .045, .060, 3, colNodeStoneDark},
		{.48, .020, -.20, .050, .035, .050, 3, colNodeStone},
		{-.30, .020, -.10, .045, .030, .040, 3, colNodeStone},
		{.16, .020, .42, .050, .032, .055, 3, colNodeStoneDark},
		{-.50, .018, -.08, .040, .028, .045, 3, colNodeStoneDark},
	}
	for _, s := range stones {
		appendGem(m, v(s.x, s.y, s.z), s.rx, s.ry, s.rz, s.sides, s.col)
	}
	return m
}

// Beehive builds resource-beehive: a stacked straw skep on a low wooden
// stand with a dark entrance slot. Ground origin, about 0.74 m tall; the
// empty hive stays visible when the swarm is depleted. Budget: <= 180
// triangles (measured 176).
func Beehive() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	for _, x := range []float32{-.19, .19} {
		mesh.AppendTaperedPrism(m, v(x, 0, -.02), v(x, .31, -.02), .038, .045, 3, colToolWoodDark)
	}
	mesh.AppendBox(m, v(-.22, .13, -.05), v(.22, .17, .05), colToolWood)
	mesh.AppendTaperedPrism(m, v(0, .30, 0), v(0, .345, 0), .25, .27, 6, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, .345, 0), v(0, .46, 0), .235, .25, 8, colNodeHive)
	mesh.AppendTaperedPrism(m, v(0, .46, 0), v(0, .57, 0), .245, .205, 8, colNodeHiveLight)
	mesh.AppendTaperedPrism(m, v(0, .57, 0), v(0, .66, 0), .20, .13, 7, colNodeHive)
	appendGem(m, v(0, .665, 0), .125, .075, .125, 6, colNodeHiveLight)
	mesh.AppendBox(m, v(-.055, .385, .225), v(.055, .43, .265), colNodeHiveDark)
	return m
}

// BeeSwarm builds the five small bees that orbit the hive in the shared idle
// clip. Positions are around the hive centre so a single Y rotation reads as
// circling flight. Budget: <= 60 triangles (measured 40).
func BeeSwarm() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	for _, b := range []struct{ x, y, z float32 }{
		{.38, .56, .10}, {-.34, .63, .18}, {.10, .73, -.36}, {-.22, .46, -.32}, {.28, .42, -.22},
	} {
		c := v(b.x, b.y, b.z)
		appendGem(m, c, .040, .032, .034, 3, colNodeBee)
		appendTri(m, c.Add(v(0, .03, 0)), c.Add(v(.07, .10, .02)), c.Add(v(.02, .05, .06)), colToolFeather)
		appendTri(m, c.Add(v(0, .03, 0)), c.Add(v(-.06, .11, .03)), c.Add(v(-.015, .05, .06)), colToolFeather)
	}
	return m
}
