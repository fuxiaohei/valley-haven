package items

import "valleyhaven/internal/mesh"

// Stick builds item-stick: three small branches tied into a loose bundle
// along X (about 0.45 m). Origin: centre. Budget: <= 50 triangles.
func Stick() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(-0.225, 0.018, -0.018), v(0.220, 0.030, 0.020), 0.021, 0.014, 3, colToolWood)
	mesh.AppendTaperedPrism(m, v(-0.210, -0.002, -0.030), v(0.215, 0.004, -0.004), 0.017, 0.012, 3, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(-0.190, 0.032, 0.006), v(0.205, 0.018, 0.036), 0.015, 0.012, 3, colToolWoodDark)
	mesh.AppendCylinder(m, v(-.038, .015, 0), v(.016, .015, 0), .054, 3, colToolRope)
	return m
}

// Plank builds item-plank: three slightly misaligned boards with grain
// strips and a rope tie, about 0.8 x 0.16 x 0.16 m overall. Origin: centre.
// Budget: <= 110 triangles.
func Plank() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Three boards, each 0.8 x 0.05 x 0.16 m, shifted to read as a stack.
	mesh.AppendBox(m, v(-0.40, -0.080, -0.060), v(0.40, -0.030, 0.100), colToolWood)
	mesh.AppendBox(m, v(-0.39, -0.025, -0.090), v(0.41, 0.025, 0.070), colToolWoodLight)
	mesh.AppendBox(m, v(-0.40, 0.030, -0.050), v(0.40, 0.080, 0.090), colToolWood)
	// Grain strips on the top board.
	mesh.AppendBox(m, v(-0.30, 0.081, -0.020), v(0.28, 0.088, 0.010), colToolWoodDark)
	mesh.AppendBox(m, v(-0.16, 0.081, 0.028), v(0.25, 0.088, 0.050), colToolWoodDark)
	// Rope tie around the stack.
	mesh.AppendBox(m, v(-0.016, -0.086, -0.094), v(0.016, 0.086, 0.104), colToolRope)
	return m
}

// Stone builds item-stone: an angular faceted rock with two smaller chipped
// lobes, about 0.23 m across. Origin: centre. Budget: <= 60 triangles.
func Stone() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, v(0.00, 0.000, 0.000), 0.115, 0.075, 0.090, 6, colToolStone)
	appendGem(m, v(-0.045, 0.038, 0.032), 0.060, 0.045, 0.055, 5, colToolStoneDark)
	appendGem(m, v(0.070, -0.030, -0.030), 0.045, 0.035, 0.045, 4, colToolStone)
	// A flat chipped facet on the front.
	mesh.AppendBox(m, v(-0.030, -0.045, 0.070), v(0.040, 0.012, 0.082), colToolStoneDark)
	return m
}

// Brick builds item-brick: a red-brown fired brick with a top groove and
// chipped corners, about 0.22 x 0.07 x 0.10 m. Origin: centre. Budget:
// <= 70 triangles.
func Brick() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendBox(m, v(-0.110, -0.035, -0.050), v(0.110, 0.035, 0.050), colItemBrick)
	// Recessed-looking darker top strip and two darker chipped end faces.
	mesh.AppendBox(m, v(-0.085, 0.031, -0.032), v(0.085, 0.037, 0.032), colItemBrickDark)
	mesh.AppendBox(m, v(-0.112, -0.028, -0.046), v(-0.098, 0.030, 0.046), colItemBrickDark)
	mesh.AppendBox(m, v(0.098, -0.030, -0.046), v(0.112, 0.022, 0.046), colItemBrickDark)
	// A small pale corner chip on top.
	mesh.AppendBox(m, v(0.060, 0.038, -0.046), v(0.106, 0.044, -0.018), colItemCrumb)
	return m
}

// Lime builds item-lime: a grey-white sack of lime with a rope-tied neck and
// a pale dust puff, standing on Y=0; height about 0.42 m. Budget: <= 120
// triangles.
func Lime() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendSack(m, 0.42, 0.150, 0.190, 0.085, 0.110, 6, colItemSack, colToolRope, colItemLime)
	// Lower rope band and white lime dust gathered at the mouth.
	mesh.AppendCylinder(m, v(0, 0.300, 0), v(0, 0.325, 0), 0.100, 4, colToolRope)
	appendGem(m, v(0.020, 0.424, 0.015), 0.070, 0.022, 0.060, 5, colItemLime)
	return m
}

// Charcoal builds item-charcoal: a woven basket of black charcoal chunks,
// standing on Y=0; height about 0.30 m. Budget: <= 100 triangles.
func Charcoal() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0, 0), v(0, 0.190, 0), 0.130, 0.160, 6, colToolWoodLight)
	// Woven bands and rim.
	mesh.AppendCylinder(m, v(0, 0.055, 0), v(0, 0.075, 0), 0.143, 4, colToolWoodDark)
	mesh.AppendCylinder(m, v(0, 0.115, 0), v(0, 0.135, 0), 0.153, 4, colToolWoodDark)
	mesh.AppendCylinder(m, v(0, 0.180, 0), v(0, 0.220, 0), 0.170, 4, colToolWood)
	// Charcoal lumps heaped above the rim.
	appendGem(m, v(-0.055, 0.238, 0.020), 0.062, 0.048, 0.055, 4, colItemCharcoal)
	appendGem(m, v(0.050, 0.240, 0.030), 0.055, 0.050, 0.052, 4, colItemCharcoal)
	appendGem(m, v(0.005, 0.250, -0.045), 0.052, 0.044, 0.048, 4, colItemCharcoal)
	return m
}
