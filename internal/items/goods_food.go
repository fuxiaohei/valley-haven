package items

import "valleyhaven/internal/mesh"

// Flour builds item-flour: a white flour sack with a blue cloth band and
// label patch, standing on Y=0; height about 0.38 m. Origin: bottom.
// Budget: <= 110 triangles.
func Flour() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendSack(m, 0.38, 0.130, 0.170, 0.075, 0.105, 6, colItemSackLight, colItemClothBlue, colItemSackLight)
	// Cloth label patch on the front, proud of the sack belly.
	mesh.AppendBox(m, v(-0.045, 0.095, 0.148), v(0.045, 0.185, 0.180), colItemClothBlue)
	return m
}

// Bread builds item-bread: a round scored loaf with raised ends, about
// 0.32 m long. Origin: centre. Budget: <= 90 triangles.
func Bread() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, v(0.000, -0.015, 0.000), 0.155, 0.072, 0.095, 6, colItemBread)
	appendGem(m, v(0.000, 0.035, 0.000), 0.115, 0.050, 0.080, 5, colItemBreadDark)
	appendGem(m, v(-0.130, -0.015, 0.000), 0.040, 0.055, 0.085, 5, colItemBread)
	appendGem(m, v(0.130, -0.015, 0.000), 0.040, 0.055, 0.085, 5, colItemBread)
	// Three pale scoring cuts across the crust.
	mesh.AppendBox(m, v(-0.085, 0.076, -0.030), v(-0.060, 0.090, 0.048), colItemCrumb)
	mesh.AppendBox(m, v(-0.014, 0.080, -0.038), v(0.014, 0.094, 0.050), colItemCrumb)
	mesh.AppendBox(m, v(0.058, 0.076, -0.030), v(0.085, 0.090, 0.048), colItemCrumb)
	return m
}

// Meal builds item-meal: a terracotta bowl on a plate with stew, vegetables
// and a spoon, about 0.34 m across. Origin: centre. Budget: <= 170.
func Meal() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Ceramic plate and bowl.
	mesh.AppendCylinder(m, v(0, -0.140, 0), v(0, -0.110, 0), 0.170, 6, colItemCloth)
	mesh.AppendTaperedPrism(m, v(0, -0.110, 0), v(0, 0.005, 0), 0.070, 0.135, 6, colItemClay)
	mesh.AppendCylinder(m, v(0, -0.005, 0), v(0, 0.020, 0), 0.145, 5, colItemClayDark)
	// Stew mound, a lighter porridge swirl and three vegetable/meat pieces.
	appendGem(m, v(0.000, 0.032, 0.000), 0.110, 0.040, 0.110, 5, colItemBreadDark)
	appendGem(m, v(-0.030, 0.050, 0.020), 0.065, 0.025, 0.065, 5, colItemCrumb)
	appendGem(m, v(0.045, 0.070, 0.010), 0.028, 0.022, 0.028, 4, colItemGreen)
	appendGem(m, v(-0.060, 0.070, -0.030), 0.026, 0.022, 0.026, 4, colItemOrange)
	appendGem(m, v(0.010, 0.080, -0.055), 0.028, 0.022, 0.028, 4, colItemMeat)
	// Wooden spoon resting on the rim.
	mesh.AppendTaperedPrism(m, v(0.110, 0.020, 0.000), v(0.190, 0.100, 0.020), 0.008, 0.008, 3, colToolWood)
	appendGem(m, v(0.200, 0.110, 0.025), 0.022, 0.012, 0.028, 4, colToolWood)
	// A folded napkin and a small bread piece at the plate edge.
	mesh.AppendBox(m, v(-0.150, 0.010, 0.040), v(-0.095, 0.050, 0.095), colItemClothBlue)
	mesh.AppendBox(m, v(-0.075, 0.055, -0.095), v(0.010, 0.085, -0.050), colItemBread)
	return m
}

// Honey builds item-honey: a small clay honey pot with a cloth cover and a
// golden seal, standing on Y=0; height about 0.25 m. Budget: <= 90.
func Honey() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0.000, 0), v(0, 0.100, 0), 0.070, 0.095, 6, colItemClay)
	mesh.AppendTaperedPrism(m, v(0, 0.100, 0), v(0, 0.180, 0), 0.095, 0.060, 6, colItemClay)
	mesh.AppendCylinder(m, v(0, 0.170, 0), v(0, 0.200, 0), 0.065, 4, colItemClayDark)
	mesh.AppendCylinder(m, v(0, 0.200, 0), v(0, 0.225, 0), 0.075, 4, colItemCloth)
	appendGem(m, v(0.000, 0.235, 0.000), 0.028, 0.018, 0.028, 4, colItemHoney)
	return m
}

// Egg groups three eggs in a shallow straw cradle.
func Egg() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	for i := -1; i <= 1; i++ {
		y, z := float32(-.003), float32(.018)
		if i == 0 {
			y, z = .018, -.037
		}
		appendRoundedItem(m, v(.043*float32(i), y, z), 4, -.021, .022, .041, .032, -.047, .048, colItemEgg, colItemEgg)
	}
	mesh.AppendTaperedPrism(m, v(0, -.064, 0), v(0, -.029, 0), .069, .112, 3, colItemWheat)
	return m
}

// Milk builds item-milk: a pale milk churn with a side handle and a blue
// band, standing on Y=0; height about 0.28 m. Budget: <= 110 triangles.
func Milk() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0.000, 0), v(0, 0.150, 0), 0.085, 0.115, 6, colItemEgg)
	mesh.AppendTaperedPrism(m, v(0, 0.150, 0), v(0, 0.220, 0), 0.115, 0.055, 6, colItemEgg)
	mesh.AppendCylinder(m, v(0, 0.210, 0), v(0, 0.280, 0), 0.055, 4, colToolSteelEdge)
	mesh.AppendTaperedPrism(m, v(0.095, 0.170, 0), v(0.140, 0.190, 0), 0.012, 0.012, 3, colItemClothBlue)
	mesh.AppendTaperedPrism(m, v(0.140, 0.190, 0), v(0.070, 0.260, 0), 0.012, 0.012, 3, colItemClothBlue)
	mesh.AppendCylinder(m, v(0, 0.075, 0), v(0, 0.105, 0), 0.105, 4, colItemClothBlue)
	return m
}

// Meat builds item-meat: a cooked or smoked cut with a fat cap, bone, twine
// and score marks, about 0.28 m. Origin: centre. Budget: <= 110.
func Meat() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	appendGem(m, v(0.000, 0.000, 0.000), 0.130, 0.075, 0.085, 6, colItemMeat)
	appendGem(m, v(0.050, 0.010, 0.000), 0.085, 0.065, 0.070, 5, colItemMeatDark)
	appendGem(m, v(-0.020, 0.058, 0.000), 0.100, 0.035, 0.075, 5, colItemFat)
	mesh.AppendTaperedPrism(m, v(0.120, 0.000, 0.000), v(0.210, 0.010, 0.000), 0.024, 0.020, 4, colItemFat)
	appendGem(m, v(0.230, 0.012, 0.000), 0.025, 0.028, 0.025, 4, colItemFat)
	mesh.AppendCylinder(m, v(-0.040, 0.000, 0.000), v(-0.015, 0.000, 0.000), 0.090, 4, colToolRope)
	mesh.AppendBox(m, v(-0.075, 0.086, -0.035), v(-0.050, 0.100, 0.045), colItemMeatDark)
	mesh.AppendBox(m, v(0.000, 0.090, -0.040), v(0.026, 0.104, 0.045), colItemMeatDark)
	return m
}

// Ale builds item-ale: a wooden tankard with a handle, band and foam head,
// standing on Y=0; height about 0.23 m. Budget: <= 110 triangles.
func Ale() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0.000, 0), v(0, 0.180, 0), 0.085, 0.105, 6, colItemAle)
	mesh.AppendCylinder(m, v(0, 0.160, 0), v(0, 0.200, 0), 0.110, 4, colToolWoodDark)
	appendGem(m, v(0.000, 0.200, 0.000), 0.105, 0.035, 0.105, 5, colItemFoam)
	// Arc handle at +X.
	mesh.AppendTaperedPrism(m, v(0.100, 0.050, 0), v(0.160, 0.070, 0), 0.012, 0.012, 3, colToolWoodDark)
	mesh.AppendTaperedPrism(m, v(0.160, 0.070, 0), v(0.100, 0.150, 0), 0.012, 0.012, 3, colToolWoodDark)
	mesh.AppendCylinder(m, v(0, 0.060, 0), v(0, 0.090, 0), 0.097, 4, colItemClothRed)
	// Foam drips over the rim.
	appendGem(m, v(0.075, 0.190, 0.050), 0.025, 0.018, 0.025, 4, colItemFoam)
	appendGem(m, v(-0.050, 0.190, 0.070), 0.023, 0.018, 0.023, 4, colItemFoam)
	return m
}

// Wine builds item-wine: a slender clay wine bottle with a cloth label, a
// rope neck tie and a red wax seal, standing on Y=0; height about 0.35 m.
// Budget: <= 130 triangles.
func Wine() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, 0.000, 0), v(0, 0.150, 0), 0.070, 0.085, 6, colItemClay)
	mesh.AppendTaperedPrism(m, v(0, 0.150, 0), v(0, 0.230, 0), 0.085, 0.028, 6, colItemClay)
	mesh.AppendCylinder(m, v(0, 0.220, 0), v(0, 0.310, 0), 0.026, 4, colItemClay)
	mesh.AppendCylinder(m, v(0, 0.300, 0), v(0, 0.330, 0), 0.036, 4, colItemClayDark)
	appendGem(m, v(0.000, 0.335, 0.000), 0.028, 0.018, 0.028, 4, colItemClothRed)
	mesh.AppendCylinder(m, v(0, 0.060, 0), v(0, 0.110, 0), 0.085, 4, colItemCloth)
	mesh.AppendCylinder(m, v(0, 0.270, 0), v(0, 0.290, 0), 0.031, 4, colToolRope)
	return m
}
