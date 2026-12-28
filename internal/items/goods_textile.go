package items

import "valleyhaven/internal/mesh"

// Wool builds item-wool: a fluffy tied bundle of pale wool with several
// rounded tufts, about 0.36 m. Origin: centre. Budget: <= 90 triangles.
func Wool() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, v(0.000, 0.000, 0.000), 0.160, 0.115, 0.140, 6, colItemWool)
	appendGem(m, v(0.110, 0.070, 0.030), 0.075, 0.070, 0.075, 5, colItemWoolDark)
	appendGem(m, v(-0.100, 0.060, -0.040), 0.075, 0.070, 0.075, 5, colItemWool)
	appendGem(m, v(0.020, 0.120, 0.060), 0.070, 0.060, 0.070, 5, colItemWool)
	appendGem(m, v(-0.020, 0.080, -0.100), 0.070, 0.065, 0.070, 5, colItemWoolDark)
	appendGem(m, v(0.050, -0.080, 0.080), 0.060, 0.055, 0.060, 4, colItemWool)
	appendGem(m, v(-0.085, -0.050, 0.070), 0.055, 0.050, 0.055, 4, colItemWoolDark)
	// Twine band around the bundle.
	mesh.AppendCylinder(m, v(0, -0.055, 0), v(0, -0.025, 0), 0.162, 4, colToolRope)
	return m
}

// Leather builds item-leather: a rolled hide with pale end faces, two cord
// ties and a loose flap, about 0.38 m long along X. Origin: centre.
// Budget: <= 100 triangles.
func Leather() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(-0.180, 0, 0), v(0.180, 0, 0), 0.070, 0.065, 6, colItemFur)
	// Pale flesh-side end coils.
	mesh.AppendCylinder(m, v(0.180, 0, 0), v(0.195, 0, 0), 0.058, 4, colItemFat)
	mesh.AppendCylinder(m, v(-0.195, 0, 0), v(-0.180, 0, 0), 0.058, 4, colItemFat)
	// Two leather cord ties.
	mesh.AppendCylinder(m, v(-0.070, 0, 0), v(-0.030, 0, 0), 0.074, 4, colToolLeather)
	mesh.AppendCylinder(m, v(0.040, 0, 0), v(0.080, 0, 0), 0.074, 4, colToolLeather)
	// A loose flap of hide sticking out near one end.
	mesh.AppendRoofPanel(m,
		v(0.100, 0.020, 0.060),
		v(0.100, 0.100, 0.100),
		v(0.100, 0.110, -0.060),
		v(0.100, 0.030, -0.070),
		0.010, colItemFurDark)
	return m
}

// Cloth builds item-cloth: a bolt of cream cloth with blue and red edge
// bands, a pale end face and a loose end, about 0.41 m long along X.
// Origin: centre. Budget: <= 110 triangles.
func Cloth() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(-0.190, 0, 0), v(0.190, 0, 0), 0.075, 0.070, 6, colItemCloth)
	// Rolled end faces.
	mesh.AppendCylinder(m, v(0.190, 0, 0), v(0.205, 0, 0), 0.062, 4, colItemSackLight)
	mesh.AppendCylinder(m, v(-0.205, 0, 0), v(-0.190, 0, 0), 0.062, 4, colItemSackLight)
	// Coloured edge bands.
	mesh.AppendCylinder(m, v(-0.090, 0, 0), v(-0.050, 0, 0), 0.080, 4, colItemClothBlue)
	mesh.AppendCylinder(m, v(0.050, 0, 0), v(0.090, 0, 0), 0.080, 4, colItemClothRed)
	// Loose end of cloth lifted from the roll.
	mesh.AppendRoofPanel(m,
		v(0.140, 0.020, 0.060),
		v(0.140, 0.090, 0.120),
		v(0.140, 0.110, -0.040),
		v(0.140, 0.035, -0.070),
		0.008, colItemClothBlue)
	return m
}

// Clothes builds item-clothes: three folded garments with sleeves, a leather
// belt and buckle and a pale collar, about 0.36 m. Origin: centre. Budget:
// <= 140 triangles.
func Clothes() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Three folded layers.
	mesh.AppendBox(m, v(-0.140, -0.080, -0.120), v(0.140, -0.030, 0.120), colItemClothBlue)
	mesh.AppendBox(m, v(-0.135, -0.025, -0.110), v(0.135, 0.030, 0.110), colItemCloth)
	mesh.AppendBox(m, v(-0.130, 0.035, -0.100), v(0.130, 0.085, 0.100), colItemGreen)
	// Folded sleeves sticking out at both sides.
	mesh.AppendBox(m, v(-0.185, -0.060, -0.070), v(-0.140, -0.010, 0.080), colItemClothBlue)
	mesh.AppendBox(m, v(0.140, -0.060, -0.060), v(0.185, -0.010, 0.090), colItemClothBlue)
	// Belt across the middle layer, with a brass buckle.
	mesh.AppendBox(m, v(-0.145, -0.006, 0.111), v(0.145, 0.016, 0.128), colToolLeather)
	mesh.AppendBox(m, v(-0.026, -0.008, 0.129), v(0.026, 0.020, 0.143), colToolBrass)
	// Pale collar pieces and a red trim stripe on the top garment.
	mesh.AppendBox(m, v(-0.060, 0.086, -0.020), v(-0.020, 0.102, 0.060), colItemSackLight)
	mesh.AppendBox(m, v(0.020, 0.086, -0.020), v(0.060, 0.102, 0.060), colItemSackLight)
	mesh.AppendBox(m, v(-0.100, 0.086, 0.084), v(0.100, 0.096, 0.104), colItemClothRed)
	return m
}
