package items

import "valleyhaven/internal/mesh"

// Berries builds item-berries: a handful of red and dark berries with two
// leaves, about 0.18 m. Origin: centre. Budget: <= 80 triangles.
func Berries() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendRoundedItem(m, v(-.043, .023, .01), 4, -.025, .025, .05, .047, -.052, .054, colItemBerry, colItemBerryDark)
	appendRoundedItem(m, v(.043, .024, -.008), 4, -.025, .025, .052, .048, -.051, .053, colItemBerryDark, colItemBerryDark)
	appendRoundedItem(m, v(.006, -.034, .036), 5, -.026, .025, .052, .05, -.053, .055, colItemBerry, colItemBerryDark)
	// The leaf bases meet across the two upper berries.
	mesh.AppendRoofPanel(m,
		v(-0.020, 0.070, 0.000),
		v(0.080, 0.130, 0.000),
		v(0.130, 0.090, 0.000),
		v(0.030, 0.060, 0.000),
		0.006, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(0.006, 0.069, -0.010),
		v(-0.100, 0.110, -0.020),
		v(-0.140, 0.060, -0.020),
		v(-0.050, 0.040, -0.010),
		0.006, colItemLeafDark)
	return m
}

// Mushroom pairs a broad russet cap and a shorter golden one. Both
// stems converge at the grip and the pale undersides separate the tiers.
func Mushroom() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(-.014, -.078, 0), v(-.043, .035, 0), .031, .023, 3, colToolFeather)
	appendRoundedItem(m, v(-.043, 0, 0), 6, .026, .076, .087, .055, .02, .091, colItemMushroom, colItemCrumb)
	mesh.AppendTaperedPrism(m, v(.014, -.076, .01), v(.064, -.003, .024), .025, .018, 3, colToolFeather)
	appendRoundedItem(m, v(.064, 0, .024), 5, -.016, .019, .061, .037, -.022, .031, colItemBread, colItemCrumb)
	return m
}

// Herb builds item-herb: a tied bundle of leafy sprigs about 0.30 m long.
// Origin: centre. Budget: <= 80 triangles.
func Herb() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(-0.030, -0.150, 0.000), v(-0.050, 0.150, 0.000), 0.009, 0.006, 3, colItemLeafDark)
	mesh.AppendTaperedPrism(m, v(0.030, -0.150, 0.010), v(0.050, 0.140, 0.010), 0.009, 0.006, 3, colItemLeafDark)
	mesh.AppendRoofPanel(m,
		v(-0.050, 0.100, 0.000),
		v(-0.160, 0.140, 0.010),
		v(-0.120, 0.040, 0.010),
		v(-0.050, 0.020, 0.000),
		0.004, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(0.050, 0.060, 0.010),
		v(0.160, 0.100, 0.020),
		v(0.140, 0.000, 0.020),
		v(0.050, -0.020, 0.010),
		0.004, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(-0.040, -0.040, 0.000),
		v(-0.140, -0.020, 0.010),
		v(-0.110, -0.100, 0.010),
		v(-0.030, -0.100, 0.000),
		0.004, colItemLeafDark)
	// Twine binding and a small yellow flower head.
	mesh.AppendCylinder(m, v(0.000, -0.055, 0.005), v(0.000, -0.025, 0.005), 0.030, 3, colToolRope)
	appendGem(m, v(0.060, 0.155, 0.010), 0.022, 0.030, 0.022, 4, colItemYellow)
	return m
}

// Fish builds item-fish: a silver-blue fish with a forked tail, dorsal fin
// and eyes, about 0.42 m long along X. Origin: centre. Budget: <= 110.
func Fish() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Tapered body: tail root -> deep mid-body -> head -> nose.
	mesh.AppendTaperedPrism(m, v(-0.125, 0, 0), v(-0.015, 0, 0), 0.038, 0.070, 6, colItemFish)
	mesh.AppendTaperedPrism(m, v(-0.015, 0, 0), v(0.100, 0, 0), 0.070, 0.055, 6, colItemFish)
	mesh.AppendTaperedPrism(m, v(0.100, 0, 0), v(0.175, 0, 0), 0.055, 0, 5, colItemFish)
	// Forked tail fan.
	mesh.AppendRoofPanel(m,
		v(-0.120, 0.020, 0.000),
		v(-0.235, 0.095, 0.000),
		v(-0.235, -0.095, 0.000),
		v(-0.120, -0.020, 0.000),
		0.008, colItemFishDark)
	// Dorsal fin and a small pectoral fin.
	mesh.AppendRoofPanel(m,
		v(-0.070, 0.062, 0.000),
		v(-0.010, 0.125, 0.000),
		v(0.040, 0.075, 0.000),
		v(-0.015, 0.055, 0.000),
		0.006, colItemFishDark)
	mesh.AppendRoofPanel(m,
		v(-0.005, -0.010, 0.055),
		v(0.070, 0.010, 0.120),
		v(0.050, -0.020, 0.130),
		v(0.000, -0.025, 0.070),
		0.006, colItemFishDark)
	// Eyes.
	appendGem(m, v(0.075, 0.025, 0.052), 0.012, 0.012, 0.010, 3, colToolIronDark)
	appendGem(m, v(0.075, 0.025, -0.052), 0.012, 0.012, 0.010, 3, colToolIronDark)
	return m
}

// Game builds item-game: a plucked wild-game carcass hung by its feet,
// about 0.55 m long vertically. Origin: centre. Budget: <= 150 triangles.
func Game() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Torso and head hanging downward.
	mesh.AppendTaperedPrism(m, v(0, 0.160, 0), v(0, -0.060, 0), 0.085, 0.095, 6, colItemFur)
	mesh.AppendTaperedPrism(m, v(0, -0.050, 0), v(0, -0.160, 0), 0.065, 0.040, 5, colItemFur)
	mesh.AppendTaperedPrism(m, v(0, -0.160, 0), v(0, -0.210, 0), 0.040, 0, 4, colItemFurDark)
	// Two long ears hanging beside the head.
	mesh.AppendRoofPanel(m,
		v(0.030, -0.120, 0.030),
		v(0.075, -0.145, 0.030),
		v(0.065, -0.260, 0.030),
		v(0.025, -0.240, 0.030),
		0.012, colItemFurDark)
	mesh.AppendRoofPanel(m,
		v(-0.030, -0.120, 0.030),
		v(-0.075, -0.145, 0.030),
		v(-0.065, -0.260, 0.030),
		v(-0.025, -0.240, 0.030),
		0.012, colItemFurDark)
	// Hind legs and feet at the top, tied together with a rope.
	mesh.AppendTaperedPrism(m, v(-0.050, 0.150, 0), v(-0.055, 0.285, 0), 0.030, 0.022, 3, colItemFur)
	mesh.AppendTaperedPrism(m, v(0.050, 0.150, 0), v(0.055, 0.285, 0), 0.030, 0.022, 3, colItemFur)
	mesh.AppendBox(m, v(-0.085, 0.278, -0.030), v(-0.025, 0.302, 0.035), colItemFurDark)
	mesh.AppendBox(m, v(0.025, 0.278, -0.030), v(0.085, 0.302, 0.035), colItemFurDark)
	mesh.AppendCylinder(m, v(0, 0.225, 0), v(0, 0.255, 0), 0.078, 4, colToolRope)
	// Small tail.
	appendGem(m, v(0, 0.170, 0.100), 0.040, 0.035, 0.040, 4, colItemFurDark)
	return m
}

// Wheat builds item-wheat: a sheaf of three golden stalks with full heads
// and a twine tie, about 0.45 m long. Origin: centre. Budget: <= 90.
func Wheat() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Three full stems meet at the binding and fan out into grain heads.
	for i := -1; i <= 1; i++ {
		x := float32(i) * .073
		y := float32(.149)
		if i == 0 {
			y = .188
		}
		mesh.AppendTaperedPrism(m, v(-x*.46, -.207, 0), v(x, y, 0), .018, .014, 3, colItemWheatDark)
		appendGem(m, v(x, y, 0), .035, .071, .033, 6, colItemWheat)
	}
	mesh.AppendCylinder(m, v(0, -.115, 0), v(0, -.074, 0), .051, 4, colToolRope)
	return m
}

// Vegetable builds item-vegetable: a leafy cabbage with a short stem and
// root, about 0.24 m tall. Origin: centre. Budget: <= 100 triangles.
func Vegetable() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, v(0.000, 0.040, 0.000), 0.138, 0.144, 0.123, 6, colItemGreen)
	// Four outer leaves cupping the head and one pale inner leaf.
	mesh.AppendRoofPanel(m,
		v(-0.060, -0.020, -0.050),
		v(-0.160, 0.030, -0.100),
		v(-0.100, 0.160, -0.080),
		v(-0.030, 0.100, -0.030),
		0.008, colItemLeafDark)
	mesh.AppendRoofPanel(m,
		v(-0.060, -0.020, 0.050),
		v(-0.170, 0.040, 0.100),
		v(-0.110, 0.170, 0.080),
		v(-0.030, 0.100, 0.040),
		0.008, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(0.060, -0.020, 0.050),
		v(0.170, 0.040, 0.100),
		v(0.110, 0.170, 0.080),
		v(0.030, 0.100, 0.040),
		0.008, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(0.060, -0.020, -0.050),
		v(0.160, 0.030, -0.100),
		v(0.100, 0.160, -0.080),
		v(0.030, 0.100, -0.030),
		0.008, colItemLeafDark)
	mesh.AppendRoofPanel(m,
		v(-0.040, 0.070, -0.030),
		v(0.050, 0.070, -0.030),
		v(0.060, 0.155, 0.020),
		v(-0.050, 0.155, 0.020),
		0.008, colItemGreen)
	// Base stem and root tip.
	mesh.AppendCylinder(m, v(0, -0.070, 0), v(0, -0.100, 0), 0.030, 4, colItemLeafDark)
	mesh.AppendTaperedPrism(m, v(0, -0.100, 0), v(0, -0.130, 0), 0.030, 0, 4, colItemCrumb)
	return m
}

// Fruit builds item-fruit: three warm-coloured fruits with stems and two
// leaves, about 0.20 m across. Origin: centre. Budget: <= 100 triangles.
func Fruit() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendRoundedItem(m, v(-.05, 0, 0), 4, -.032, .032, .054, .061, -.062, .058, colToolRed, colToolRed)
	appendRoundedItem(m, v(.055, -.005, .02), 4, -.029, .031, .049, .057, -.059, .057, colItemYellow, colItemOrange)
	appendRoundedItem(m, v(0, -.025, -.055), 4, -.029, .031, .053, .057, -.058, .057, colItemOrange, colItemOrange)
	mesh.AppendTaperedPrism(m, v(-0.050, 0.045, 0.000), v(-0.045, 0.110, 0.010), 0.008, 0.005, 3, colToolWoodDark)
	mesh.AppendTaperedPrism(m, v(0.055, 0.038, 0.020), v(0.065, 0.105, 0.020), 0.008, 0.005, 3, colToolWoodDark)

	mesh.AppendRoofPanel(m,
		v(-0.020, 0.090, 0.000),
		v(0.060, 0.140, 0.000),
		v(0.100, 0.095, 0.000),
		v(0.025, 0.070, 0.000),
		0.006, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(0.000, 0.080, -0.050),
		v(-0.060, 0.120, -0.060),
		v(-0.100, 0.080, -0.070),
		v(-0.035, 0.060, -0.050),
		0.006, colItemLeafDark)
	return m
}

// Grapes builds item-grapes: a tapered bunch of purple grapes with a stem
// and two leaves, about 0.22 m. Origin: centre. Budget: <= 100 triangles.
func Grapes() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Top row.
	appendGem(m, v(-0.050, 0.075, 0.000), 0.036, 0.038, 0.036, 4, colItemGrape)
	appendGem(m, v(0.000, 0.085, 0.020), 0.036, 0.040, 0.036, 4, colItemGrapeDark)
	appendGem(m, v(0.050, 0.075, 0.000), 0.036, 0.038, 0.036, 4, colItemGrape)
	// Middle row.
	appendGem(m, v(-0.035, 0.015, 0.010), 0.034, 0.036, 0.034, 4, colItemGrapeDark)
	appendGem(m, v(0.035, 0.015, 0.010), 0.034, 0.036, 0.034, 4, colItemGrape)
	// Lower row and bottom tip.
	appendGem(m, v(0.000, -0.040, 0.000), 0.033, 0.035, 0.033, 4, colItemGrapeDark)
	appendGem(m, v(0.000, -0.085, 0.000), 0.030, 0.032, 0.030, 4, colItemGrape)
	// Stem.
	mesh.AppendTaperedPrism(m, v(0.000, 0.035, 0.000), v(0.000, 0.140, 0.000), 0.009, 0.005, 3, colToolWoodDark)
	// Leaves.
	mesh.AppendRoofPanel(m,
		v(-0.010, 0.100, 0.000),
		v(-0.100, 0.150, 0.000),
		v(-0.140, 0.100, 0.000),
		v(-0.050, 0.075, 0.000),
		0.006, colItemLeaf)
	mesh.AppendRoofPanel(m,
		v(0.010, 0.100, 0.000),
		v(0.090, 0.150, 0.010),
		v(0.130, 0.105, 0.010),
		v(0.045, 0.080, 0.000),
		0.006, colItemLeafDark)
	return m
}
