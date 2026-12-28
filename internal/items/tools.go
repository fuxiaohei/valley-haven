package items

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// ToolTier is the 0.3.1 tool tier suffix: crude or upgraded.
type ToolTier string

const (
	ToolTierCrude    ToolTier = "crude"
	ToolTierUpgraded ToolTier = "upgraded"
)

// ToolClass is one of the twelve frozen 0.3.1 tool classes. Each class ships
// a crude and an upgraded asset.
type ToolClass string

const (
	ToolClassAxe              ToolClass = "axe"
	ToolClassPickaxe          ToolClass = "pickaxe"
	ToolClassFishingRod       ToolClass = "fishing-rod"
	ToolClassHoe              ToolClass = "hoe"
	ToolClassScythe           ToolClass = "scythe"
	ToolClassHammer           ToolClass = "hammer"
	ToolClassBlacksmithHammer ToolClass = "blacksmith-hammer"
	ToolClassTongs            ToolClass = "tongs"
	ToolClassShepherdStaff    ToolClass = "shepherd-staff"
	ToolClassHuntingBow       ToolClass = "hunting-bow"
	ToolClassMilkingBucket    ToolClass = "milking-bucket"
	ToolClassShears           ToolClass = "shears"
)

// ToolSpec is one frozen tool asset: stable ID, class/tier, shared icon key,
// per-asset triangle budget and a deterministic mesh builder. The theme kit
// owns the display name, mount, use clip and tool tag metadata.
type ToolSpec struct {
	ID      string
	Class   ToolClass
	Tier    ToolTier
	IconKey string
	Budget  int
	Build   func() *mesh.PropMesh
}

// toolCatalog is the canonical ASSETS §4.5 order: each class crude then
// upgraded, with the forge-tools pair split into blacksmith hammer and tongs
// in table order.
var toolCatalog = []ToolSpec{
	{ID: "item-axe-crude", Class: ToolClassAxe, Tier: ToolTierCrude, IconKey: "icon-item-axe", Budget: 120, Build: Axe},
	{ID: "item-axe-upgraded", Class: ToolClassAxe, Tier: ToolTierUpgraded, IconKey: "icon-item-axe", Budget: 140, Build: axeUpgraded},
	{ID: "item-pickaxe-crude", Class: ToolClassPickaxe, Tier: ToolTierCrude, IconKey: "icon-item-pickaxe", Budget: 140, Build: pickaxeCrude},
	{ID: "item-pickaxe-upgraded", Class: ToolClassPickaxe, Tier: ToolTierUpgraded, IconKey: "icon-item-pickaxe", Budget: 160, Build: pickaxeUpgraded},
	{ID: "item-fishing-rod-crude", Class: ToolClassFishingRod, Tier: ToolTierCrude, IconKey: "icon-item-fishing-rod", Budget: 130, Build: fishingRodCrude},
	{ID: "item-fishing-rod-upgraded", Class: ToolClassFishingRod, Tier: ToolTierUpgraded, IconKey: "icon-item-fishing-rod", Budget: 150, Build: fishingRodUpgraded},
	{ID: "item-hoe-crude", Class: ToolClassHoe, Tier: ToolTierCrude, IconKey: "icon-item-hoe", Budget: 130, Build: hoeCrude},
	{ID: "item-hoe-upgraded", Class: ToolClassHoe, Tier: ToolTierUpgraded, IconKey: "icon-item-hoe", Budget: 150, Build: hoeUpgraded},
	{ID: "item-scythe-crude", Class: ToolClassScythe, Tier: ToolTierCrude, IconKey: "icon-item-scythe", Budget: 140, Build: scytheCrude},
	{ID: "item-scythe-upgraded", Class: ToolClassScythe, Tier: ToolTierUpgraded, IconKey: "icon-item-scythe", Budget: 160, Build: scytheUpgraded},
	{ID: "item-hammer-crude", Class: ToolClassHammer, Tier: ToolTierCrude, IconKey: "icon-item-hammer", Budget: 100, Build: hammerCrude},
	{ID: "item-hammer-upgraded", Class: ToolClassHammer, Tier: ToolTierUpgraded, IconKey: "icon-item-hammer", Budget: 120, Build: hammerUpgraded},
	{ID: "item-blacksmith-hammer-crude", Class: ToolClassBlacksmithHammer, Tier: ToolTierCrude, IconKey: "icon-item-blacksmith-hammer", Budget: 110, Build: blacksmithHammerCrude},
	{ID: "item-blacksmith-hammer-upgraded", Class: ToolClassBlacksmithHammer, Tier: ToolTierUpgraded, IconKey: "icon-item-blacksmith-hammer", Budget: 130, Build: blacksmithHammerUpgraded},
	{ID: "item-tongs-crude", Class: ToolClassTongs, Tier: ToolTierCrude, IconKey: "icon-item-tongs", Budget: 90, Build: tongsCrude},
	{ID: "item-tongs-upgraded", Class: ToolClassTongs, Tier: ToolTierUpgraded, IconKey: "icon-item-tongs", Budget: 110, Build: tongsUpgraded},
	{ID: "item-shepherd-staff-crude", Class: ToolClassShepherdStaff, Tier: ToolTierCrude, IconKey: "icon-item-shepherd-staff", Budget: 90, Build: shepherdStaffCrude},
	{ID: "item-shepherd-staff-upgraded", Class: ToolClassShepherdStaff, Tier: ToolTierUpgraded, IconKey: "icon-item-shepherd-staff", Budget: 110, Build: shepherdStaffUpgraded},
	{ID: "item-hunting-bow-crude", Class: ToolClassHuntingBow, Tier: ToolTierCrude, IconKey: "icon-item-hunting-bow", Budget: 120, Build: huntingBowCrude},
	{ID: "item-hunting-bow-upgraded", Class: ToolClassHuntingBow, Tier: ToolTierUpgraded, IconKey: "icon-item-hunting-bow", Budget: 140, Build: huntingBowUpgraded},
	{ID: "item-milking-bucket-crude", Class: ToolClassMilkingBucket, Tier: ToolTierCrude, IconKey: "icon-item-milking-bucket", Budget: 90, Build: milkingBucketCrude},
	{ID: "item-milking-bucket-upgraded", Class: ToolClassMilkingBucket, Tier: ToolTierUpgraded, IconKey: "icon-item-milking-bucket", Budget: 110, Build: milkingBucketUpgraded},
	{ID: "item-shears-crude", Class: ToolClassShears, Tier: ToolTierCrude, IconKey: "icon-item-shears", Budget: 100, Build: shearsCrude},
	{ID: "item-shears-upgraded", Class: ToolClassShears, Tier: ToolTierUpgraded, IconKey: "icon-item-shears", Budget: 120, Build: shearsUpgraded},
}

// Tools returns the 24 frozen 0.3.1 tool specs in ASSETS order. The returned
// slice is a copy; each Build call returns a fresh mesh.
func Tools() []ToolSpec {
	return append([]ToolSpec(nil), toolCatalog...)
}

// LookupTool finds a tool spec by stable asset ID.
func LookupTool(id string) (ToolSpec, bool) {
	for _, spec := range toolCatalog {
		if spec.ID == id {
			return spec, true
		}
	}
	return ToolSpec{}, false
}

// 0.3.1 tool palette. Crude tools keep the warm wood and dark iron of the
// 0.3.0 axe; upgraded tools use lighter wood, brighter steel and brass trim.
// All colours are baked vertex colours (no material alpha tags).
var (
	colToolWood      = mesh.HexLinear(0x8c5a32)
	colToolWoodLight = mesh.HexLinear(0x9b6538)
	colToolWoodDark  = mesh.HexLinear(0x5a3b22)
	colToolLeather   = mesh.HexLinear(0x4e3220)
	colToolRope      = mesh.HexLinear(0xc9b381)
	colToolIron      = mesh.HexLinear(0x555b63)
	colToolIronDark  = mesh.HexLinear(0x3f454c)
	colToolSteel     = mesh.HexLinear(0x7d8792)
	colToolSteelEdge = mesh.HexLinear(0xc6cdd3)
	colToolBrass     = mesh.HexLinear(0xc19a4c)
	colToolStone     = mesh.HexLinear(0x8d8f89)
	colToolStoneDark = mesh.HexLinear(0x666963)
	colToolMilk      = mesh.HexLinear(0xf1ead7)
	colToolRed       = mesh.HexLinear(0xb5483b)
	colToolFeather   = mesh.HexLinear(0xe6dfcb)
)

// ---------------------------------------------------------------------------
// axe upgraded

func axeUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Slightly longer, lighter haft with a leather grip and brass butt cap.
	mesh.AppendTaperedPrism(m, v(0, -0.26, 0), v(0, 0.46, 0), 0.023, 0.031, 6, colToolWoodLight)
	mesh.AppendCylinder(m, v(0, -0.12, 0), v(0, 0.05, 0), 0.033, 6, colToolLeather)
	mesh.AppendCylinder(m, v(0, -0.265, 0), v(0, -0.235, 0), 0.029, 4, colToolBrass)
	// Forged poll and brass lashing collar.
	mesh.AppendBox(m, v(-0.050, 0.31, -0.034), v(0.065, 0.435, 0.034), colToolSteel)
	mesh.AppendCylinder(m, v(0, 0.382, 0), v(0, 0.425, 0), 0.037, 5, colToolBrass)
	// Wide bearded blade.
	mesh.AppendRoofPanel(m,
		v(0.050, 0.268, 0.020),
		v(0.238, 0.192, 0.020),
		v(0.238, 0.542, 0.020),
		v(0.050, 0.448, 0.020),
		0.036, colToolSteel)
	mesh.AppendBox(m, v(0.232, 0.188, -0.021), v(0.248, 0.546, 0.021), colToolSteelEdge)
	// Brass pin through the poll.
	mesh.AppendBox(m, v(-0.020, 0.352, 0.032), v(0.028, 0.398, 0.044), colToolBrass)
	return m
}

// ---------------------------------------------------------------------------
// pickaxes

func pickaxeCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.28, 0), v(0, 0.50, 0), 0.024, 0.030, 6, colToolWood)
	// Rough iron socket with a single +X pick and a blunt -X poll.
	mesh.AppendBox(m, v(-0.060, 0.400, -0.043), v(0.060, 0.500, 0.043), colToolIron)
	mesh.AppendTaperedPrism(m, v(0.060, 0.450, 0), v(0.320, 0.390, 0), 0.046, 0, 4, colToolIron)
	mesh.AppendBox(m, v(-0.120, 0.415, -0.032), v(-0.060, 0.485, 0.032), colToolIronDark)
	mesh.AppendCylinder(m, v(0, -0.12, 0), v(0, 0.04, 0), 0.034, 5, colToolRope)
	mesh.AppendCylinder(m, v(0, 0.365, 0), v(0, 0.405, 0), 0.037, 4, colToolIronDark)
	mesh.AppendCylinder(m, v(0, -0.30, 0), v(0, -0.27, 0), 0.031, 4, colToolIronDark)
	return m
}

func pickaxeUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.28, 0), v(0, 0.52, 0), 0.024, 0.032, 6, colToolWoodLight)
	// Forged steel socket with two long pointed picks.
	mesh.AppendBox(m, v(-0.075, 0.400, -0.050), v(0.075, 0.510, 0.050), colToolSteel)
	mesh.AppendTaperedPrism(m, v(0.060, 0.455, 0), v(0.340, 0.368, 0), 0.055, 0, 5, colToolSteel)
	mesh.AppendTaperedPrism(m, v(-0.060, 0.455, 0), v(-0.340, 0.368, 0), 0.055, 0, 5, colToolSteel)
	mesh.AppendCylinder(m, v(0, -0.13, 0), v(0, 0.05, 0), 0.035, 5, colToolLeather)
	// Two brass-bound bands around the haft.
	mesh.AppendCylinder(m, v(0, 0.280, 0), v(0, 0.320, 0), 0.039, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, 0.335, 0), v(0, 0.370, 0), 0.039, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, 0.490, 0), v(0, 0.525, 0), 0.041, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, -0.30, 0), v(0, -0.27, 0), 0.031, 4, colToolIronDark)
	return m
}

// ---------------------------------------------------------------------------
// fishing rods

func fishingRodCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Two-piece tapered wooden rod, ~1.8 m from butt to tip.
	mesh.AppendTaperedPrism(m, v(0, -0.62, 0), v(0, 0.18, 0), 0.022, 0.016, 5, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, 0.18, 0), v(0, 1.18, 0), 0.016, 0.007, 5, colToolWoodDark)
	mesh.AppendCylinder(m, v(0, -0.16, 0), v(0, 0.06, 0), 0.029, 5, colToolLeather)
	mesh.AppendCylinder(m, v(0, -0.64, 0), v(0, -0.61, 0), 0.026, 4, colToolIronDark)
	// Hemp line runs from the tip down-forward (+X).
	mesh.AppendTaperedPrism(m, v(0, 1.17, 0), v(0.39, 0.92, 0), 0.006, 0.004, 3, colToolRope)
	// Feather float: pale body, red cap and a small vane.
	mesh.AppendTaperedPrism(m, v(0.39, 0.91, 0), v(0.39, 0.82, 0), 0.022, 0.009, 4, colToolFeather)
	mesh.AppendTaperedPrism(m, v(0.39, 0.91, 0), v(0.39, 0.96, 0), 0.031, 0, 4, colToolRed)
	mesh.AppendRoofPanel(m,
		v(0.393, 0.928, 0.006),
		v(0.442, 0.910, 0.006),
		v(0.474, 0.851, 0.006),
		v(0.418, 0.881, 0.006),
		0.006, colToolFeather)
	return m
}

func fishingRodUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Slim two-section rod with a brass reel seat and reel.
	mesh.AppendTaperedPrism(m, v(0, -0.62, 0), v(0, 0.12, 0), 0.022, 0.016, 5, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0, 0.12, 0), v(0, 1.18, 0), 0.016, 0.006, 5, colToolSteel)
	mesh.AppendCylinder(m, v(0, -0.14, 0), v(0, 0.04, 0), 0.030, 4, colToolLeather)
	mesh.AppendCylinder(m, v(0, 0.04, 0), v(0, 0.11, 0), 0.034, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0.02, 0.135, 0.008), v(0.02, 0.135, 0.065), 0.045, 4, colToolBrass)
	mesh.AppendBox(m, v(0.038, 0.125, 0.060), v(0.105, 0.149, 0.081), colToolSteelEdge)
	mesh.AppendTaperedPrism(m, v(0, 1.17, 0), v(0.42, 0.89, 0), 0.006, 0.004, 3, colToolRope)
	// Bright float with a red cap and a feather streamer.
	mesh.AppendTaperedPrism(m, v(0.42, 0.90, 0), v(0.42, 0.80, 0), 0.025, 0.010, 4, colToolSteelEdge)
	mesh.AppendTaperedPrism(m, v(0.42, 0.90, 0), v(0.42, 0.96, 0), 0.035, 0, 4, colToolRed)
	mesh.AppendRoofPanel(m,
		v(0.425, 0.921, 0.006),
		v(0.479, 0.908, 0.006),
		v(0.509, 0.834, 0.006),
		v(0.451, 0.871, 0.006),
		0.006, colToolFeather)
	return m
}

// ---------------------------------------------------------------------------
// hoes

func hoeCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.32, 0), v(0, 0.64, 0), 0.026, 0.032, 6, colToolWood)
	// Rough stone blade lashed to the haft with rope.
	mesh.AppendRoofPanel(m,
		v(0.020, 0.500, 0.022),
		v(0.275, 0.455, 0.022),
		v(0.275, 0.635, 0.022),
		v(0.020, 0.685, 0.022),
		0.040, colToolStone)
	mesh.AppendBox(m, v(0.270, 0.452, -0.020), v(0.292, 0.638, 0.024), colToolStoneDark)
	mesh.AppendCylinder(m, v(0, 0.500, 0), v(0, 0.545, 0), 0.043, 5, colToolRope)
	mesh.AppendCylinder(m, v(0, 0.585, 0), v(0, 0.630, 0), 0.041, 5, colToolRope)
	mesh.AppendBox(m, v(0.018, 0.540, 0.012), v(0.065, 0.590, 0.046), colToolRope)
	return m
}

func hoeUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.32, 0), v(0, 0.64, 0), 0.026, 0.031, 6, colToolWoodLight)
	// Iron blade with a socket and brass band.
	mesh.AppendBox(m, v(-0.040, 0.565, -0.040), v(0.060, 0.665, 0.040), colToolSteel)
	mesh.AppendRoofPanel(m,
		v(0.020, 0.500, 0.020),
		v(0.300, 0.440, 0.020),
		v(0.300, 0.660, 0.020),
		v(0.020, 0.690, 0.020),
		0.036, colToolSteel)
	mesh.AppendBox(m, v(0.295, 0.438, -0.020), v(0.315, 0.662, 0.022), colToolSteelEdge)
	mesh.AppendCylinder(m, v(0, 0.490, 0), v(0, 0.530, 0), 0.039, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, -0.13, 0), v(0, 0.05, 0), 0.036, 5, colToolLeather)
	mesh.AppendCylinder(m, v(0, -0.34, 0), v(0, -0.31, 0), 0.032, 4, colToolIronDark)
	return m
}

// ---------------------------------------------------------------------------
// scythes

func scytheCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Bent wooden snath about 1.2 m long.
	mesh.AppendTaperedPrism(m, v(0, -0.58, 0), v(0, 0.08, 0), 0.028, 0.032, 6, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, 0.08, 0), v(0.055, 0.63, 0), 0.032, 0.027, 6, colToolWood)
	// Rough iron blade curving down toward +X (three connected panels).
	mesh.AppendRoofPanel(m,
		v(0.040, 0.700, 0.020),
		v(0.260, 0.640, 0.020),
		v(0.260, 0.570, 0.020),
		v(0.040, 0.620, 0.020),
		0.018, colToolIron)
	mesh.AppendRoofPanel(m,
		v(0.260, 0.640, 0.020),
		v(0.460, 0.550, 0.020),
		v(0.440, 0.480, 0.020),
		v(0.260, 0.570, 0.020),
		0.018, colToolIron)
	mesh.AppendRoofPanel(m,
		v(0.460, 0.550, 0.020),
		v(0.640, 0.366, 0.020),
		v(0.624, 0.355, 0.020),
		v(0.440, 0.480, 0.020),
		0.018, colToolIron)
	mesh.AppendBox(m, v(-0.030, 0.575, -0.038), v(0.070, 0.675, 0.038), colToolIron)
	mesh.AppendCylinder(m, v(.046, 0.540, 0), v(.05, 0.580, 0), 0.040, 4, colToolIronDark)
	mesh.AppendCylinder(m, v(0, -0.13, 0), v(0, 0.04, 0), 0.036, 5, colToolRope)
	return m
}

func scytheUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.58, 0), v(0, 0.08, 0), 0.028, 0.032, 6, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0, 0.08, 0), v(0.055, 0.64, 0), 0.032, 0.027, 6, colToolWoodLight)
	// Long steel blade.
	mesh.AppendRoofPanel(m,
		v(0.040, 0.710, 0.020),
		v(0.280, 0.645, 0.020),
		v(0.275, 0.570, 0.020),
		v(0.040, 0.620, 0.020),
		0.018, colToolSteel)
	mesh.AppendRoofPanel(m,
		v(0.280, 0.645, 0.020),
		v(0.500, 0.550, 0.020),
		v(0.475, 0.470, 0.020),
		v(0.275, 0.570, 0.020),
		0.018, colToolSteel)
	mesh.AppendRoofPanel(m,
		v(0.500, 0.550, 0.020),
		v(0.740, 0.338, 0.020),
		v(0.722, 0.325, 0.020),
		v(0.475, 0.470, 0.020),
		0.018, colToolSteel)
	mesh.AppendBox(m, v(-0.030, 0.580, -0.038), v(0.070, 0.680, 0.038), colToolSteel)
	mesh.AppendCylinder(m, v(.046, 0.540, 0), v(.051, 0.590, 0), 0.040, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, -0.15, 0), v(0, 0.03, 0), 0.036, 5, colToolLeather)
	// Second grip peg near the head.
	mesh.AppendTaperedPrism(m, v(0, 0.30, 0), v(0.13, 0.30, 0), 0.022, 0.022, 4, colToolWoodLight)
	return m
}

// ---------------------------------------------------------------------------
// hammers

func hammerCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.24, 0), v(0, 0.40, 0), 0.024, 0.030, 5, colToolWood)
	// Wooden mallet head with rough iron faces.
	mesh.AppendBox(m, v(-0.100, 0.330, -0.060), v(0.105, 0.460, 0.060), colToolWoodDark)
	mesh.AppendBox(m, v(0.105, 0.320, -0.065), v(0.135, 0.470, 0.065), colToolIron)
	mesh.AppendBox(m, v(-0.125, 0.325, -0.060), v(-0.100, 0.465, 0.060), colToolIron)
	mesh.AppendCylinder(m, v(0, 0.280, 0), v(0, 0.330, 0), 0.035, 4, colToolIronDark)
	mesh.AppendCylinder(m, v(0, -0.12, 0), v(0, 0.02, 0), 0.033, 4, colToolRope)
	return m
}

func hammerUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.24, 0), v(0, 0.40, 0), 0.024, 0.030, 5, colToolWoodLight)
	// Steel head with a polished face at +X and a split claw at -X.
	mesh.AppendBox(m, v(-0.085, 0.320, -0.055), v(0.105, 0.460, 0.055), colToolSteel)
	mesh.AppendCylinder(m, v(0.105, 0.390, 0), v(0.140, 0.390, 0), 0.052, 5, colToolSteelEdge)
	mesh.AppendTaperedPrism(m, v(-0.080, 0.405, 0.036), v(-0.200, 0.360, 0.070), 0.024, 0.006, 4, colToolSteel)
	mesh.AppendTaperedPrism(m, v(-0.080, 0.405, -0.036), v(-0.200, 0.360, -0.070), 0.024, 0.006, 4, colToolSteel)
	mesh.AppendCylinder(m, v(0, 0.275, 0), v(0, 0.315, 0), 0.036, 4, colToolIronDark)
	mesh.AppendCylinder(m, v(0, -0.13, 0), v(0, 0.03, 0), 0.034, 4, colToolLeather)
	return m
}

func blacksmithHammerCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.22, 0), v(0, 0.34, 0), 0.025, 0.032, 5, colToolWood)
	// Coarse cast square head: flat face at +X, short peen at -X.
	mesh.AppendBox(m, v(-0.080, 0.265, -0.066), v(0.085, 0.400, 0.066), colToolIron)
	mesh.AppendCylinder(m, v(0.085, 0.3325, 0), v(0.115, 0.3325, 0), 0.052, 4, colToolIron)
	mesh.AppendTaperedPrism(m, v(-0.080, 0.3325, 0), v(-0.160, 0.3325, 0), 0.048, 0, 4, colToolIronDark)
	mesh.AppendCylinder(m, v(0, 0.225, 0), v(0, 0.270, 0), 0.038, 4, colToolIronDark)
	mesh.AppendCylinder(m, v(0, -0.11, 0), v(0, 0.03, 0), 0.035, 4, colToolRope)
	mesh.AppendCylinder(m, v(0, 0.045, 0), v(0, 0.075, 0), 0.036, 4, colToolIronDark)
	return m
}

func blacksmithHammerUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.23, 0), v(0, 0.36, 0), 0.025, 0.031, 5, colToolWoodLight)
	// Balanced steel head: polished face, heavy balance tail and brass trim.
	mesh.AppendBox(m, v(-0.080, 0.265, -0.060), v(0.085, 0.405, 0.060), colToolSteel)
	mesh.AppendCylinder(m, v(0.085, 0.335, 0), v(0.118, 0.335, 0), 0.052, 5, colToolSteelEdge)
	mesh.AppendBox(m, v(-0.190, 0.290, -0.032), v(-0.080, 0.380, 0.032), colToolSteel)
	mesh.AppendCylinder(m, v(0, 0.225, 0), v(0, 0.270, 0), 0.040, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, -0.13, 0), v(0, 0.03, 0), 0.036, 5, colToolLeather)
	mesh.AppendCylinder(m, v(0, -0.25, 0), v(0, -0.22, 0), 0.033, 4, colToolBrass)
	return m
}

// ---------------------------------------------------------------------------
// tongs

func tongsCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Two crossed arms: wooden handles below the pivot, rough iron jaws above.
	mesh.AppendTaperedPrism(m, v(-0.090, -0.22, 0.012), v(0, 0.06, 0.012), 0.021, 0.018, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(0.090, -0.22, -0.012), v(0, 0.06, -0.012), 0.021, 0.018, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, 0.06, 0.012), v(0.046, 0.28, 0.012), 0.022, 0.010, 4, colToolIron)
	mesh.AppendTaperedPrism(m, v(0, 0.06, -0.012), v(-0.046, 0.28, -0.012), 0.022, 0.010, 4, colToolIron)
	mesh.AppendCylinder(m, v(0, 0.06, -0.032), v(0, 0.06, 0.032), 0.026, 4, colToolIronDark)
	return m
}

func tongsUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Leather-wrapped handles and steel jaws joined by a brass rivet.
	mesh.AppendTaperedPrism(m, v(-0.095, -0.22, 0.012), v(0, 0.06, 0.012), 0.021, 0.018, 4, colToolLeather)
	mesh.AppendTaperedPrism(m, v(0.095, -0.22, -0.012), v(0, 0.06, -0.012), 0.021, 0.018, 4, colToolLeather)
	mesh.AppendTaperedPrism(m, v(0, 0.06, 0.012), v(0.049, 0.285, 0.012), 0.022, 0.012, 4, colToolSteel)
	mesh.AppendTaperedPrism(m, v(0, 0.06, -0.012), v(-0.049, 0.285, -0.012), 0.022, 0.012, 4, colToolSteel)
	mesh.AppendCylinder(m, v(0, 0.06, -0.034), v(0, 0.06, 0.034), 0.027, 5, colToolBrass)
	// Squared jaw pads.
	mesh.AppendBox(m, v(0.017, 0.265, 0.002), v(0.064, 0.300, 0.030), colToolSteel)
	mesh.AppendBox(m, v(-0.064, 0.265, -0.030), v(-0.017, 0.300, -0.002), colToolSteel)
	return m
}

// ---------------------------------------------------------------------------
// shepherd's staffs

func shepherdStaffCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.76, 0), v(0, 0.08, 0), 0.026, 0.030, 5, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, 0.08, 0), v(0, 0.70, 0), 0.030, 0.025, 5, colToolWood)
	// Three-segment crook curling toward +X.
	mesh.AppendTaperedPrism(m, v(0, 0.70, 0), v(0.10, 0.80, 0), 0.026, 0.022, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(0.10, 0.80, 0), v(0.22, 0.78, 0), 0.022, 0.016, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(0.22, 0.78, 0), v(0.27, 0.69, 0), 0.016, 0.010, 4, colToolWood)
	return m
}

func shepherdStaffUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, v(0, -0.76, 0), v(0, 0.08, 0), 0.027, 0.030, 4, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0, 0.08, 0), v(0, 0.70, 0), 0.030, 0.025, 4, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0, 0.70, 0), v(0.10, 0.80, 0), 0.026, 0.022, 4, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0.10, 0.80, 0), v(0.22, 0.78, 0), 0.022, 0.016, 4, colToolWoodLight)
	mesh.AppendTaperedPrism(m, v(0.22, 0.78, 0), v(0.27, 0.69, 0), 0.016, 0.010, 4, colToolWoodLight)
	mesh.AppendCylinder(m, v(0, 0.020, 0), v(0, 0.070, 0), 0.036, 4, colToolBrass)
	// Red-gold tassel hanging from the crook.
	mesh.AppendTaperedPrism(m, v(0.235, 0.752, 0.004), v(0.245, 0.616, 0.004), 0.013, 0.027, 3, colToolRed)
	return m
}

// ---------------------------------------------------------------------------
// hunting bows

func huntingBowCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Short wooden bow: upper/lower limbs curve back (-X) while the +X back
	// faces the target; the string spans the tips on the archer side.
	mesh.AppendTaperedPrism(m, v(0, 0.03, 0), v(-0.055, 0.28, 0), 0.026, 0.020, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(-0.055, 0.28, 0), v(-0.14, 0.55, 0), 0.020, 0.010, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(0, -0.03, 0), v(-0.055, -0.28, 0), 0.026, 0.020, 4, colToolWood)
	mesh.AppendTaperedPrism(m, v(-0.055, -0.28, 0), v(-0.14, -0.55, 0), 0.020, 0.010, 4, colToolWood)
	mesh.AppendCylinder(m, v(0, -0.065, 0), v(0, 0.065, 0), 0.033, 4, colToolLeather)
	// Hemp string and centre serving.
	mesh.AppendTaperedPrism(m, v(-0.14, 0.55, 0), v(-0.14, -0.55, 0), 0.006, 0.006, 3, colToolRope)
	mesh.AppendCylinder(m, v(-0.14, -0.04, 0), v(-0.14, 0.04, 0), 0.010, 4, colToolRope)
	return m
}

func huntingBowUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Composite bow with smoother 5-sided limbs and recurved horn tips.
	mesh.AppendTaperedPrism(m, v(0, 0.03, 0), v(-0.060, 0.28, 0), 0.026, 0.020, 5, colToolWoodDark)
	mesh.AppendTaperedPrism(m, v(-0.060, 0.28, 0), v(-0.191, 0.52, 0), 0.020, 0.011, 5, colToolWoodDark)
	mesh.AppendTaperedPrism(m, v(0, -0.03, 0), v(-0.060, -0.28, 0), 0.026, 0.020, 5, colToolWoodDark)
	mesh.AppendTaperedPrism(m, v(-0.060, -0.28, 0), v(-0.191, -0.52, 0), 0.020, 0.011, 5, colToolWoodDark)
	// Horn tips bend back toward +X.
	mesh.AppendTaperedPrism(m, v(-0.191, 0.52, 0), v(-0.169, 0.60, 0), 0.015, 0, 4, colToolBrass)
	mesh.AppendTaperedPrism(m, v(-0.191, -0.52, 0), v(-0.169, -0.60, 0), 0.015, 0, 4, colToolBrass)
	mesh.AppendCylinder(m, v(0, -0.075, 0), v(0, 0.075, 0), 0.034, 4, colToolLeather)
	mesh.AppendTaperedPrism(m, v(-0.191, 0.52, 0), v(-0.191, -0.52, 0), 0.006, 0.006, 3, colToolRope)
	// Colourful feather knot at the centre of the string.
	mesh.AppendRoofPanel(m,
		v(-0.194, 0.049, 0.004),
		v(-0.116, 0.087, 0.004),
		v(-0.129, 0.023, 0.004),
		v(-0.194, -0.015, 0.004),
		0.006, colToolRed)
	return m
}

// ---------------------------------------------------------------------------
// milking buckets

func milkingBucketCrude() *mesh.PropMesh {
	return milkingBucket(5, colToolWood, colToolWoodDark, colToolRope)
}

func milkingBucketUpgraded() *mesh.PropMesh {
	return milkingBucket(6, colToolWoodLight, colToolBrass, colToolWoodDark)
}

// Build the staves, hoops and inner lip from shared rims. A capped cylinder
// over the opening would hide the milk and cut through the tapered staves.
func milkingBucket(n int, wood, hoop, bail math3d.Vec3) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	type rim struct {
		y, r  float32
		color math3d.Vec3
	}
	rings := []rim{
		{-.34, .111, wood}, {-.313, .116, hoop}, {-.29, .12, wood},
		{-.14, .143, hoop}, {-.109, .147, colToolWoodDark},
		{-.109, .122, colToolWoodDark}, {-.145, .117, colToolMilk},
	}
	point := func(j, k int) math3d.Vec3 {
		r := rings[k]
		// Pull both edges of the lip forward into a pouring spout.
		if j%n == 0 && (k == 4 || k == 5) {
			r.r += .05
		}
		theta := 2 * math.Pi * float64(j%n) / float64(n)
		return v(r.r*float32(math.Cos(theta)), r.y, -r.r*float32(math.Sin(theta)))
	}
	for j := 0; j < n; j++ {
		for k, r := range rings[:len(rings)-1] {
			a, b, c, d := point(j, k), point(j+1, k), point(j+1, k+1), point(j, k+1)
			col := r.color
			if k == 2 && j%2 == 1 {
				col = col.Scale(.79)
			}
			mesh.AppendQuad(m, a, b, c, d, b.Sub(a).Cross(d.Sub(a)).Norm(), col)
		}
		if j > 0 && j < n-1 {
			appendTri(m, point(0, 0), point(j+1, 0), point(j, 0), colToolWoodDark)
			surface := len(rings) - 1
			appendTri(m, point(0, surface), point(j, surface), point(j+1, surface), rings[surface].color)
		}
	}
	for _, side := range []float32{-1, 1} {
		mesh.AppendTaperedPrism(m, v(0, -.125, side*.123), v(0, 0, 0), .014, .012, 3, bail)
	}
	return m
}

// ---------------------------------------------------------------------------
// shears

func shearsCrude() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Two crossing arms: handles below the pivot, blades above it.
	mesh.AppendTaperedPrism(m, v(-0.075, -0.20, 0.010), v(0, 0.05, 0.010), 0.020, 0.018, 4, colToolIronDark)
	mesh.AppendTaperedPrism(m, v(0, 0.05, 0.010), v(0.086, 0.32, 0.010), 0.022, 0.004, 4, colToolIron)
	mesh.AppendTaperedPrism(m, v(0.075, -0.20, -0.010), v(0, 0.05, -0.010), 0.020, 0.018, 4, colToolIronDark)
	mesh.AppendTaperedPrism(m, v(0, 0.05, -0.010), v(-0.086, 0.32, -0.010), 0.022, 0.004, 4, colToolIron)
	mesh.AppendCylinder(m, v(0, 0.05, -0.032), v(0, 0.05, 0.032), 0.024, 4, colToolIronDark)
	return m
}

func shearsUpgraded() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// Spring shears: steel blades, leather-wrapped loop handles and a spring.
	mesh.AppendTaperedPrism(m, v(-0.075, -0.20, 0.010), v(0, 0.05, 0.010), 0.020, 0.018, 4, colToolLeather)
	mesh.AppendTaperedPrism(m, v(0, 0.05, 0.010), v(0.095, 0.34, 0.010), 0.022, 0.004, 4, colToolSteel)
	mesh.AppendTaperedPrism(m, v(0.075, -0.20, -0.010), v(0, 0.05, -0.010), 0.020, 0.018, 4, colToolLeather)
	mesh.AppendTaperedPrism(m, v(0, 0.05, -0.010), v(-0.095, 0.34, -0.010), 0.022, 0.004, 4, colToolSteel)
	mesh.AppendCylinder(m, v(0, 0.05, -0.032), v(0, 0.05, 0.032), 0.025, 5, colToolBrass)
	// Open leather finger loops, each cut from six flat facets.
	for _, side := range []float32{-1, 1} {
		point := func(i int, r float32) math3d.Vec3 {
			angle := float64(i%6) * math.Pi / 3
			return v(side*.084+r*float32(math.Sin(angle)), -.237+r*float32(math.Cos(angle)), -side*.01)
		}
		for i := 0; i < 6; i++ {
			a, b, c, d := point(i, .046), point(i+1, .046), point(i+1, .024), point(i, .024)
			mesh.AppendQuad(m, a, b, c, d, v(0, 0, -1), colToolLeather)
		}
	}
	// Leaf spring between the handles.
	mesh.AppendTaperedPrism(m, v(-0.060, -0.145, 0.012), v(0.060, -0.145, -0.012), 0.008, 0.008, 3, colToolSteel)
	return m
}
