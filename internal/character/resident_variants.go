package character

import (
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// ResidentVariants builds the 20 0.3.1 resident variants in the frozen
// docs/ASSETS.md §4.2 order: the four opening residents, six era outfits,
// eight profession outfits, then the elder and youth variants. Every variant
// shares the 12-part skeleton, three mounts and the 0.3.0 four-clip set until
// steps 5/6 attach the full 28-clip action table.
func ResidentVariants() []*Model {
	return []*Model{
		residentStartA(), residentStartB(), residentStartC(), residentStartD(),
		residentEraThatch(), residentEraTile(), residentEraBrick(),
		residentEraStone(), residentEraWorkshop(), residentEraTown(),
		residentJobFarmer(), residentJobHerder(), residentJobWoodcutter(),
		residentJobMason(), residentJobSmith(), residentJobMerchant(),
		residentJobScholar(), residentJobPriest(),
		residentElder(), residentYouth(),
	}
}

type residentBuildSpec struct {
	ID            string
	Palette       residentLookHex
	Torso         torsoStyle
	Pelvis        pelvisStyle
	Hair          hairStyle
	BracersLeft   bool
	BracersRight  bool
	KneePads      bool
	RolledSleeves bool
	Scale         float32
	RestRot       map[animation.PartID]animation.Vec3
	Extras        []func(residentLook) Part
}

func buildResidentModel(spec residentBuildSpec) *Model {
	look := spec.Palette.linear()
	parts := map[animation.PartID]*mesh.PropMesh{
		PartPelvis:    variantPelvisMesh(look, spec.Pelvis),
		PartTorso:     variantTorsoMesh(look, spec.Torso),
		PartHead:      variantHeadMesh(look),
		PartHair:      variantHairMesh(look, spec.Hair),
		PartUpperArmL: variantUpperArmMesh(look, -1, spec.RolledSleeves),
		PartUpperArmR: variantUpperArmMesh(look, 1, spec.RolledSleeves),
		PartLowerArmL: variantLowerArmMesh(look, -1, spec.BracersLeft),
		PartLowerArmR: variantLowerArmMesh(look, 1, spec.BracersRight),
		PartThighL:    variantThighMesh(look),
		PartThighR:    variantThighMesh(look),
		PartShinL:     variantShinMesh(look, spec.KneePads),
		PartShinR:     variantShinMesh(look, spec.KneePads),
	}
	extras := make([]Part, 0, len(spec.Extras))
	for _, build := range spec.Extras {
		extras = append(extras, build(look))
	}
	m := NewResident(ResidentVariant{
		ID:           spec.ID,
		NameKey:      "preview.asset." + spec.ID,
		PreviewGroup: "residents",
		PartMeshes:   parts,
		Extras:       extras,
		Scale:        spec.Scale,
		RestRot:      spec.RestRot,
	})
	m.groundBoots = true
	attachResidentActions(m)
	return m
}

func extraHat(style hatStyle) func(residentLook) Part {
	return func(look residentLook) Part { return hatPart(look, style) }
}

func extraApron(style apronStyle) func(residentLook) Part {
	return func(look residentLook) Part { return apronPart(look, style) }
}

func extraMantle(style mantleStyle) func(residentLook) Part {
	return func(look residentLook) Part { return mantlePart(look, style) }
}

func extraBelt(style beltStyle) func(residentLook) Part {
	return func(look residentLook) Part { return beltPart(look, style) }
}

func extraSatchel(style satchelStyle) func(residentLook) Part {
	return func(look residentLook) Part { return satchelPart(look, style) }
}

func extraBeard(style beardStyle) func(residentLook) Part {
	return func(look residentLook) Part { return beardPart(look, style) }
}

func extraEmblem() func(residentLook) Part {
	return func(look residentLook) Part { return emblemPart(look) }
}

func residentStartA() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-start-a",
		Palette: residentLookHex{
			Skin: 0xffd0a4, SkinShade: 0xe0956c, Cuff: 0xf6e3b5,
			Tunic: 0x3f8f8a, TunicDark: 0x2b6562, Scarf: 0xc8452c,
			Pants: 0x6e5a45, PantsDark: 0x473a2d, Boot: 0x7a4b36,
			Belt: 0x3a2b20, Buckle: 0xd0b46a,
			Hair: 0x6b4526, HairDark: 0x4a2e19,
			Accent: 0xe8c66b, AccentDark: 0xb58f3c, Metal: 0xc9a84e,
		},
		Torso: torsoScarf, Pelvis: pelvisTunic, Hair: hairShortCap,
		Extras: []func(residentLook) Part{extraHat(hatStraw)},
	})
}

func residentStartB() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-start-b",
		Palette: residentLookHex{
			Skin: 0xf3c19a, SkinShade: 0xd18d65, Cuff: 0xf8ead2,
			Tunic: 0xeee0c4, TunicDark: 0xbfae8f, Scarf: 0xc9a06b,
			Pants: 0x6a4e3c, PantsDark: 0x463325, Boot: 0x6d4532,
			Belt: 0x4b3021, Buckle: 0xc8a45c,
			Hair: 0xa24d2c, HairDark: 0x70301b,
			Accent: 0xb87333, AccentDark: 0x8a4f22, Metal: 0xcdb173,
		},
		Torso: torsoPlain, Pelvis: pelvisTunic, Hair: hairBun,
		Extras: []func(residentLook) Part{extraApron(apronCloth)},
	})
}

func residentStartC() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-start-c",
		Palette: residentLookHex{
			Skin: 0x9c6640, SkinShade: 0x75482c, Cuff: 0xd7b184,
			Tunic: 0x2f4a3c, TunicDark: 0x1f3229, Scarf: 0xc59a53,
			Pants: 0x4f4638, PantsDark: 0x342d23, Boot: 0x5a3a28,
			Belt: 0x2c2219, Buckle: 0xbe9d55,
			Hair: 0x241a14, HairDark: 0x15100c,
			Accent: 0x2e5a45, AccentDark: 0x1c3d2d, Metal: 0xc2a35c,
		},
		Torso: torsoPlain, Pelvis: pelvisTunic, Hair: hairCurly,
		BracersLeft: true, BracersRight: true,
		Extras: []func(residentLook) Part{extraMantle(mantleShort)},
	})
}

func residentStartD() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-start-d",
		Palette: residentLookHex{
			Skin: 0xf7cfae, SkinShade: 0xd9a279, Cuff: 0xece0c8,
			Tunic: 0x2e4a7a, TunicDark: 0x1f3357, Scarf: 0x8a9cc0,
			Pants: 0x5f5445, PantsDark: 0x3f372c, Boot: 0x6d4a35,
			Belt: 0x8d7b5e, Buckle: 0xb9a16b,
			Hair: 0xd7ad52, HairDark: 0xa88234,
			Accent: 0xb9a27a, AccentDark: 0x8d7752, Metal: 0xc7ae74,
		},
		Torso: torsoTrim, Pelvis: pelvisTunic, Hair: hairShortCap,
		Extras: []func(residentLook) Part{extraHat(hatFurHood)},
	})
}

func residentEraThatch() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-era-thatch",
		Palette: residentLookHex{
			Skin: 0xe8b58b, SkinShade: 0xc38d65, Cuff: 0xd8c49a,
			Tunic: 0x9b8257, TunicDark: 0x6f5b3b, Scarf: 0x886039,
			Pants: 0x6a5641, PantsDark: 0x46392c, Boot: 0x73503a,
			Belt: 0x85603f, Buckle: 0xe4c486,
			Hair: 0x6f5133, HairDark: 0x4d3924,
			Accent: 0xcdb67d, AccentDark: 0x9b8350, Metal: 0xb09a64,
		},
		Torso: torsoPlain, Pelvis: pelvisLayered, Hair: hairShortCap,
		Extras: []func(residentLook) Part{extraHat(hatStraw)},
	})
}

func residentEraTile() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-era-tile",
		Palette: residentLookHex{
			Skin: 0xf1c39d, SkinShade: 0xcc946c, Cuff: 0xe9dcc2,
			Tunic: 0x4d6f8e, TunicDark: 0x344e66, Scarf: 0xb7c5d2,
			Pants: 0x5a4a3c, PantsDark: 0x3b3027, Boot: 0x6a4634,
			Belt: 0x3e2f24, Buckle: 0xbaa26a,
			Hair: 0x4e3624, HairDark: 0x332319,
			Accent: 0x7b8fa3, AccentDark: 0x4c5d6d, Metal: 0xa9b6c2,
		},
		Torso: torsoPlain, Pelvis: pelvisLayered, Hair: hairShortCap,
		BracersLeft: true, BracersRight: true,
		Extras: []func(residentLook) Part{extraHat(hatClothCap), extraApron(apronDyed)},
	})
}

func residentEraBrick() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-era-brick",
		Palette: residentLookHex{
			Skin: 0xf0bd96, SkinShade: 0xcf9168, Cuff: 0xe4d6b8,
			Tunic: 0x8a4a3b, TunicDark: 0x5f3128, Scarf: 0xd1b277,
			Pants: 0x5c4837, PantsDark: 0x3d3026, Boot: 0x593725,
			Belt: 0x36261c, Buckle: 0xc7aa6a,
			Hair: 0x55351f, HairDark: 0x392214,
			Accent: 0x8a3e2f, AccentDark: 0x5c261d, Metal: 0xc9a257,
		},
		Torso: torsoTrim, Pelvis: pelvisLayered, Hair: hairShort,
		Extras: []func(residentLook) Part{extraMantle(mantleShort), extraBelt(beltLeather)},
	})
}

func residentEraStone() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-era-stone",
		Palette: residentLookHex{
			Skin: 0xeec4a2, SkinShade: 0xc99a79, Cuff: 0xdcd2bb,
			Tunic: 0x9a9990, TunicDark: 0x6b6a63, Scarf: 0xc2bca9,
			Pants: 0x69645b, PantsDark: 0x47433c, Boot: 0x5a4f43,
			Belt: 0x4a4034, Buckle: 0xa8a08e,
			Hair: 0x5e4c3a, HairDark: 0x3f3227,
			Accent: 0x837665, AccentDark: 0x5a5044, Metal: 0xb9b3a2,
		},
		Torso: torsoPlain, Pelvis: pelvisLayered, Hair: hairShort,
		KneePads: true,
		Extras:   []func(residentLook) Part{extraSatchel(satchelShoulder), extraApron(apronMason)},
	})
}

func residentEraWorkshop() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-era-workshop",
		Palette: residentLookHex{
			Skin: 0xf0c29e, SkinShade: 0xcb936b, Cuff: 0xd9c7a9,
			Tunic: 0x5b3d2a, TunicDark: 0x3a271b, Scarf: 0xb47a3e,
			Pants: 0x4d3d30, PantsDark: 0x30261d, Boot: 0x60402b,
			Belt: 0x38281c, Buckle: 0xb8863f,
			Hair: 0x4f3622, HairDark: 0x332214,
			Accent: 0x8a5a2e, AccentDark: 0x5b3a1d, Metal: 0xb97b38,
		},
		Torso: torsoPanel, Pelvis: pelvisLayered, Hair: hairShort,
		BracersLeft: true, BracersRight: true,
		Extras: []func(residentLook) Part{
			extraApron(apronLeather), extraBelt(beltTool), extraSatchel(satchelToolPouch),
		},
	})
}

func residentEraTown() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-era-town",
		Palette: residentLookHex{
			Skin: 0xf4c9a6, SkinShade: 0xd09a74, Cuff: 0xf0e2c2,
			Tunic: 0x7a2e3a, TunicDark: 0x511d27, Scarf: 0xd8b46a,
			Pants: 0x54443a, PantsDark: 0x372d27, Boot: 0x5d3c2c,
			Belt: 0x37261d, Buckle: 0xd8b46a,
			Hair: 0x6b4a2d, HairDark: 0x48311e,
			Accent: 0xb88b3d, AccentDark: 0x7d5b24, Metal: 0xd9b25e,
		},
		Torso: torsoTrim, Pelvis: pelvisLayered, Hair: hairShortCap,
		Extras: []func(residentLook) Part{
			extraHat(hatSoftCap), extraMantle(mantleTrimmed), extraBelt(beltSash),
		},
	})
}

func residentJobFarmer() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-farmer",
		Palette: residentLookHex{
			Skin: 0xecb98f, SkinShade: 0xc99268, Cuff: 0xe6d3a8,
			Tunic: 0x9a7b45, TunicDark: 0x6f5630, Scarf: 0xd0bb88,
			Pants: 0x6b5842, PantsDark: 0x483a2b, Boot: 0x7a5238,
			Belt: 0x4a3523, Buckle: 0xb89f62,
			Hair: 0x6a4a2b, HairDark: 0x483019,
			Accent: 0xcdb27a, AccentDark: 0x977c4b, Metal: 0xb9a266,
		},
		Torso: torsoPlain, Pelvis: pelvisTunic, Hair: hairWithStrawHat,
		RolledSleeves: true,
		Extras:        []func(residentLook) Part{extraApron(apronFarmer)},
	})
}

func residentJobHerder() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-herder",
		Palette: residentLookHex{
			Skin: 0xefc19c, SkinShade: 0xcb946e, Cuff: 0xd9c8a8,
			Tunic: 0x6f654d, TunicDark: 0x4c4435, Scarf: 0xc7b48a,
			Pants: 0x5d4e3f, PantsDark: 0x3e3429, Boot: 0x66503c,
			Belt: 0x3e2f21, Buckle: 0xb79e62,
			Hair: 0x5e452e, HairDark: 0x3e2d1e,
			Accent: 0xb7a27f, AccentDark: 0x7e6e52, Metal: 0xb8a06a,
		},
		Torso: torsoHerder, Pelvis: pelvisTunic, Hair: hairShort,
		Extras: []func(residentLook) Part{extraMantle(mantleFur)},
	})
}

func residentJobWoodcutter() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-woodcutter",
		Palette: residentLookHex{
			Skin: 0xedbc94, SkinShade: 0xc9926b, Cuff: 0xd7c19d,
			Tunic: 0x5f6a3f, TunicDark: 0x3e4629, Scarf: 0xa3a071,
			Pants: 0x5a4736, PantsDark: 0x3a2f24, Boot: 0x5d3b28,
			Belt: 0x3b2a1c, Buckle: 0xbd9c5b,
			Hair: 0x4f3520, HairDark: 0x332113,
			Accent: 0x7a4a2c, AccentDark: 0x4f2e1a, Metal: 0xb9995c,
		},
		Torso: torsoWoodcutter, Pelvis: pelvisTunic, Hair: hairShort,
		BracersLeft: true, BracersRight: true,
		Extras: []func(residentLook) Part{extraApron(apronLeather)},
	})
}

func residentJobMason() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-mason",
		Palette: residentLookHex{
			Skin: 0xf0c5a1, SkinShade: 0xca9873, Cuff: 0xd7ceb9,
			Tunic: 0x8d8a80, TunicDark: 0x5f5d55, Scarf: 0xc9c1ac,
			Pants: 0x605a50, PantsDark: 0x403c34, Boot: 0x5b4c3e,
			Belt: 0x463b2e, Buckle: 0xa8a08e,
			Hair: 0x5b4632, HairDark: 0x3c2e20,
			Accent: 0xbfb59c, AccentDark: 0x857c67, Metal: 0xb5ad9a,
		},
		Torso: torsoPlain, Pelvis: pelvisTunic, Hair: hairWrap,
		KneePads: true,
		Extras:   []func(residentLook) Part{extraApron(apronMason)},
	})
}

func residentJobSmith() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-smith",
		Palette: residentLookHex{
			Skin: 0xe6b18a, SkinShade: 0xbd8762, Cuff: 0xd0b996,
			Tunic: 0x4a403d, TunicDark: 0x2e2826, Scarf: 0x9b8167,
			Pants: 0x4d4137, PantsDark: 0x312923, Boot: 0x4e3729,
			Belt: 0x2f2219, Buckle: 0xb27d3c,
			Hair: 0x3f2e21, HairDark: 0x261b14,
			Accent: 0x5f3824, AccentDark: 0x3d2215, Metal: 0xb07a3a,
		},
		Torso: torsoPlain, Pelvis: pelvisTunic, Hair: hairShort,
		BracersRight: true,
		Extras:       []func(residentLook) Part{extraApron(apronLeather), extraBeard(beardShort)},
	})
}

func residentJobMerchant() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-merchant",
		Palette: residentLookHex{
			Skin: 0xf3c7a4, SkinShade: 0xd29a72, Cuff: 0xead9ba,
			Tunic: 0x6b3f5a, TunicDark: 0x47283b, Scarf: 0xd0a85f,
			Pants: 0x53453b, PantsDark: 0x352c25, Boot: 0x5e3f2e,
			Belt: 0x36251a, Buckle: 0xd1aa5f,
			Hair: 0x5a3d27, HairDark: 0x382417,
			Accent: 0x8f4c68, AccentDark: 0x5d2f43, Metal: 0xd0aa5f,
		},
		Torso: torsoButtons, Pelvis: pelvisTunic, Hair: hairShortCap,
		Extras: []func(residentLook) Part{extraHat(hatSoftCap), extraSatchel(satchelPouch)},
	})
}

func residentJobScholar() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-scholar",
		Palette: residentLookHex{
			Skin: 0xf2c7a5, SkinShade: 0xd09a73, Cuff: 0xe1d4ba,
			Tunic: 0x3b4a6b, TunicDark: 0x26324a, Scarf: 0xc9b07b,
			Pants: 0x4a463f, PantsDark: 0x302e29, Boot: 0x4d3b2d,
			Belt: 0x32281f, Buckle: 0xb9a15f,
			Hair: 0x4a3626, HairDark: 0x2e2117,
			Accent: 0x5a4a33, AccentDark: 0x3a2f20, Metal: 0xc0a05a,
		},
		Torso: torsoRobe, Pelvis: pelvisRobe, Hair: hairShortCap,
		Extras: []func(residentLook) Part{extraHat(hatScholarCap), extraSatchel(satchelBookBag)},
	})
}

func residentJobPriest() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-job-priest",
		Palette: residentLookHex{
			Skin: 0xf3caa8, SkinShade: 0xd09c77, Cuff: 0xe6dcc4,
			Tunic: 0x4b3d57, TunicDark: 0x302638, Scarf: 0xd0bb8c,
			Pants: 0x433c3d, PantsDark: 0x2c2728, Boot: 0x4b3a2d,
			Belt: 0x342a22, Buckle: 0xd0b16b,
			Hair: 0x5a4532, HairDark: 0x3a2c1f,
			Accent: 0x8a7b9c, AccentDark: 0x5d5170, Metal: 0xd3b66a,
		},
		Torso: torsoRobe, Pelvis: pelvisRobe, Hair: hairHood,
		Extras: []func(residentLook) Part{extraMantle(mantleHooded), extraEmblem()},
	})
}

func residentElder() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-elder",
		Palette: residentLookHex{
			Skin: 0xeac1a1, SkinShade: 0xc69573, Cuff: 0xdcd0b8,
			Tunic: 0x7a6a55, TunicDark: 0x544838, Scarf: 0xb7a88d,
			Pants: 0x625546, PantsDark: 0x42382d, Boot: 0x5e4938,
			Belt: 0x3c2f24, Buckle: 0xae9a6e,
			Hair: 0xb8b3a8, HairDark: 0x878279,
			Accent: 0xcfcbc0, AccentDark: 0x9a958a, Metal: 0xb3a887,
		},
		Torso: torsoPlain, Pelvis: pelvisTunic, Hair: hairGrey,
		Scale: 0.96,
		RestRot: map[animation.PartID]animation.Vec3{
			PartTorso: animation.V(0.07, 0, 0),
			PartHead:  animation.V(0.03, 0, 0),
		},
		Extras: []func(residentLook) Part{extraBeard(beardGrey)},
	})
}

func residentYouth() *Model {
	return buildResidentModel(residentBuildSpec{
		ID: "resident-youth",
		Palette: residentLookHex{
			Skin: 0xf5cbaa, SkinShade: 0xd5a17b, Cuff: 0xeadfc7,
			Tunic: 0x6f9a66, TunicDark: 0x4b6d46, Scarf: 0xd9c48c,
			Pants: 0x6a5b4a, PantsDark: 0x463c30, Boot: 0x6c4c36,
			Belt: 0x4c3927, Buckle: 0xc0a569,
			Hair: 0x9a6b39, HairDark: 0x6c4926,
			Accent: 0xb6c98d, AccentDark: 0x7d915c, Metal: 0xc2ad72,
		},
		Torso: torsoScarf, Pelvis: pelvisShort, Hair: hairShort,
		Scale: 0.88,
	})
}
