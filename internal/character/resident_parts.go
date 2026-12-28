package character

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// residentLook is the palette plus the shared material vocabulary of a 0.3.1
// resident variant. All variant meshes are built from the same low-poly
// primitives and material conventions as resident-base; no external textures
// or theme imports are involved.
type residentLook struct {
	Skin, SkinShade, Cuff     math3d.Vec3
	Tunic, TunicDark, Scarf   math3d.Vec3
	Pants, PantsDark, Boot    math3d.Vec3
	Belt, Buckle              math3d.Vec3
	Hair, HairDark            math3d.Vec3
	Accent, AccentDark, Metal math3d.Vec3
}

// residentLookHex is the compact hex form used by the variant catalog; it is
// converted to linear vertex colours once when a model is built.
type residentLookHex struct {
	Skin, SkinShade, Cuff     uint32
	Tunic, TunicDark, Scarf   uint32
	Pants, PantsDark, Boot    uint32
	Belt, Buckle              uint32
	Hair, HairDark            uint32
	Accent, AccentDark, Metal uint32
}

func (h residentLookHex) linear() residentLook {
	return residentLook{
		Skin: c(h.Skin), SkinShade: c(h.SkinShade), Cuff: c(h.Cuff),
		Tunic: c(h.Tunic), TunicDark: c(h.TunicDark), Scarf: c(h.Scarf),
		Pants: c(h.Pants), PantsDark: c(h.PantsDark), Boot: c(h.Boot),
		Belt: c(h.Belt), Buckle: c(h.Buckle),
		Hair: c(h.Hair), HairDark: c(h.HairDark),
		Accent: c(h.Accent), AccentDark: c(h.AccentDark), Metal: c(h.Metal),
	}
}

type torsoStyle int

const (
	torsoPlain torsoStyle = iota
	torsoScarf
	torsoTrim
	torsoPanel
	torsoRobe
	torsoHerder
	torsoWoodcutter
	torsoButtons
)

type pelvisStyle int

const (
	pelvisTunic pelvisStyle = iota
	pelvisRobe
	pelvisShort
	pelvisLayered
)

type hairStyle int

const (
	hairShort hairStyle = iota
	hairShortCap
	hairBun
	hairCurly
	hairLong
	hairGrey
	hairWrap
	hairWithStrawHat
	hairHood
)

type hatStyle int

const (
	hatStraw hatStyle = iota
	hatClothCap
	hatSoftCap
	hatScholarCap
	hatFurHood
)

type apronStyle int

const (
	apronCloth apronStyle = iota
	apronDyed
	apronLeather
	apronMason
	apronFarmer
)

type mantleStyle int

const (
	mantleShort mantleStyle = iota
	mantleFur
	mantleLong
	mantleTrimmed
	mantleHooded
)

type satchelStyle int

const (
	satchelPouch satchelStyle = iota
	satchelShoulder
	satchelBookBag
	satchelToolPouch
)

type beltStyle int

const (
	beltLeather beltStyle = iota
	beltTool
	beltSash
)

type beardStyle int

const (
	beardShort beardStyle = iota
	beardGrey
)

func pv(x, y, z float32) math3d.Vec3 {
	return math3d.Vec3{X: x, Y: y, Z: z}
}

// variantPelvisMesh builds the tunic hem and belt of a variant. The robe and
// layered variants cover the upper legs while keeping the shared thigh/shin
// parts underneath.
func variantPelvisMesh(look residentLook, style pelvisStyle) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	switch style {
	case pelvisRobe:
		// Keep the lower placket on the pelvis so the buckle stays clear
		// while the upper body bends.
		mesh.AppendRoofPanel(m, pv(-.025, -.395, .18), pv(.025, -.395, .18), pv(.025, .072, .182), pv(-.025, .072, .182), .016, look.AccentDark)

		turned(m, 7,
			section{-.40, .267, .198, 0, look.AccentDark},
			section{-.37, .264, .195, 0, look.TunicDark},
			section{-.24, .26, .19, 0, look.Tunic},
			section{-.06, .225, .175, 0, look.Tunic},
			section{.088, .225, .18, 0, look.Belt},
			section{.15, .215, .17, 0, look.Belt},
		)
	case pelvisShort:
		turned(m, 6,
			section{-.08, .235, .172, 0, look.TunicDark},
			section{.02, .245, .178, 0, look.Tunic},
			section{.09, .215, .17, 0, look.Belt},
			section{.145, .215, .17, 0, look.Belt},
		)
	case pelvisLayered:
		turned(m, 7,
			section{-.12, .24, .18, 0, look.TunicDark},
			section{-.04, .25, .185, 0, look.Tunic},
			section{.06, .22, .175, 0, look.Belt},
			section{.13, .22, .175, 0, look.Belt},
			section{.16, .21, .17, 0, look.TunicDark},
		)
	default:
		turned(m, 8,
			section{-.105, .266, .19, 0, look.TunicDark},
			section{-.076, .267, .19, 0, look.Tunic},
			section{-.03, .255, .183, 0, look.Tunic},
			section{.085, .21, .17, 0, look.Belt},
			section{.148, .215, .172, 0, look.Belt},
		)
	}
	mesh.AppendBox(m, pv(-.045, .084, .158), pv(.045, .136, .19), look.Buckle)
	return m
}

// variantTorsoMesh builds the tunic body, collar/neck cloth and the
// silhouette detail that distinguishes a variant's garment (scarf tail,
// front trim, chest patch, robe seam, herder strap/flute, axe holster or
// buttons).
func variantTorsoMesh(look residentLook, style torsoStyle) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 8,
		section{.019, .208, .167, 0, look.Tunic},
		section{.165, .247, .199, .009, look.Tunic},
		section{.354, .262, .18, 0, look.TunicDark},
		section{.423, .174, .136, 0, look.TunicDark},
	)
	collar := look.Cuff
	if style == torsoScarf {
		collar = look.Scarf
	} else if style == torsoButtons {
		collar = look.AccentDark
	}
	turned(m, 7,
		section{.337, .204, .198, .02, collar},
		section{.398, .237, .212, .015, collar},
		section{.469, .147, .155, 0, look.Cuff},
	)
	switch style {
	case torsoScarf:
		// A folded kerchief with an angled tip and brass slide.
		mesh.AppendTaperedPrism(m, pv(-.135, .219, .203), pv(-.063, .402, .195), .025, .071, 4, look.Scarf)
		mesh.AppendTaperedPrism(m, pv(-.09, .332, .202), pv(-.081, .355, .201), .064, .068, 4, look.Buckle)
	case torsoTrim:
		mesh.AppendBox(m, pv(-.028, .03, .18), pv(.028, .34, .205), look.Accent)
	case torsoPanel:
		mesh.AppendBox(m, pv(-.147, .20, .118), pv(-.05, .32, .197), look.Accent)
		mesh.AppendBox(m, pv(-.02, .03, .18), pv(.02, .34, .203), look.AccentDark)
	case torsoRobe:
		mesh.AppendBox(m, pv(-.024, .042, .16), pv(.024, .34, .211), look.AccentDark)
	case torsoHerder:
		mesh.AppendTaperedPrism(m, pv(-.067, .218, .212), pv(.17, .03, .154), .022, .022, 4, look.AccentDark)
		mesh.AppendTaperedPrism(m, pv(.105, -.072, .19), pv(.229, .043, .135), .019, .02, 5, look.Buckle)
	case torsoWoodcutter:
		mesh.AppendBox(m, pv(.131, .241, -.176), pv(.211, .383, -.07), look.AccentDark)
		shoulderStrap(m, look.Accent)
	case torsoButtons:
		mesh.AppendBox(m, pv(-.035, .30, .192), pv(.035, .33, .208), look.Metal)
		mesh.AppendBox(m, pv(-.035, .22, .192), pv(.035, .25, .208), look.Metal)
	}
	return m
}

func variantHeadMesh(look residentLook) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 8,
		section{-.018, .123, .119, .018, look.Skin},
		section{.069, .207, .189, .01, look.Skin},
		section{.226, .218, .204, 0, look.Skin},
		section{.308, .152, .135, 0, look.Skin},
	)
	for _, side := range []float32{-1, 1} {
		// Keep eyes on the centre facet and wrap blush along the cheek.
		x := side * .059
		face := func(cx, y, w, h, slope, depth float32, col math3d.Vec3) {
			point := func(dx, dy float32) math3d.Vec3 {
				return pv(cx+dx, y+dy, .185+.025*(y+dy-.069)+depth-slope*dx)
			}
			mesh.AppendQuad(m, point(-w, 0), point(w, 0), point(w, h), point(-w, h), pv(slope, -.025, 1).Norm(), col)
		}
		face(x, .109, .018, .046, 0, .002, look.HairDark)
		face(x-.005, .136, .006, .011, 0, .0035, look.Cuff)
		face(side*.111, .084, .025, .014, side*.92, -.026, c(0xf18c72))
		mesh.AppendBox(m, pv(side*.204-.022, .083, -.016), pv(side*.204+.022, .156, .048), look.Skin)
		face(x, .17, .021, .007, 0, .002, look.Hair)
	}
	mesh.AppendBox(m, pv(-.018, .083, .18), pv(.018, .11, .207), look.SkinShade)
	return m
}

func variantHairMesh(look residentLook, style hairStyle) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	// The nape stays inside headwear. Uncovered hair uses a separate
	// swept crown so the fringe follows the forehead on both sides.
	turned(m, 7,
		section{.015, .166, .105, -.075, look.HairDark},
		section{.175, .233, .174, -.055, look.Hair},
		section{.255, .221, .158, -.048, look.Hair},
	)
	switch style {
	case hairShortCap:
		return m
	case hairHood:
		appendHood(m, look.Accent, look.AccentDark)
		return m
	case hairCurly:
		turned(m, 7,
			section{.194, .239, .219, -.012, look.HairDark},
			section{.27, .259, .232, -.014, look.Hair},
			section{.374, .168, .162, -.02, look.Hair})
		for _, side := range []float32{-1, 1} {
			mesh.AppendTaperedPrism(m, pv(side*.182, .182, .052), pv(side*.221, .24, .069), .064, .054, 3, look.Hair)
		}
		return m
	case hairWrap:
		turned(m, 8,
			section{.198, .242, .226, -.004, look.AccentDark},
			section{.226, .25, .236, -.004, look.Accent},
			section{.301, .241, .229, -.012, look.Accent},
			section{.384, .152, .149, -.039, look.AccentDark})
		mesh.AppendTaperedPrism(m, pv(-.121, .257, -.181), pv(-.178, .126, -.235), .048, .024, 4, look.AccentDark)
		return m
	case hairWithStrawHat:
		turned(m, 8,
			section{.228, .326, .326, -.015, look.AccentDark},
			section{.248, .35, .35, -.01, look.Accent},
			section{.302, .214, .214, 0, look.AccentDark},
			section{.33, .205, .205, 0, look.Accent},
			section{.41, .165, .165, 0, look.AccentDark},
		)
		return m
	}
	turned(m, 8,
		section{.218, .243, .225, -.009, look.HairDark},
		section{.272, .244, .226, -.015, look.Hair},
		section{.37, .148, .153, -.025, look.Hair})
	switch style {
	case hairShort, hairGrey:
		mesh.AppendTaperedPrism(m, pv(.037, .291, .173), pv(-.133, .194, .164), .066, .013, 4, look.Hair)
	case hairBun:
		turned(m, 5,
			section{.282, .086, .09, -.162, look.AccentDark},
			section{.34, .092, .09, -.169, look.Accent},
			section{.368, .092, .09, -.169, look.Hair},
			section{.426, .109, .106, -.165, look.Hair},
			section{.474, .066, .061, -.153, look.Hair},
		)
	case hairLong:
		turned(m, 6,
			section{-.2, .11, .055, -.09, look.HairDark},
			section{-.02, .16, .075, -.105, look.Hair},
			section{.16, .195, .11, -.075, look.Hair},
		)
	}
	return m
}

// The hood follows the head, including when the torso bends independently.
func appendHood(m *mesh.PropMesh, cloth, trim math3d.Vec3) {
	turned(m, 8,
		section{-.018, .258, .198, -.073, cloth},
		section{.185, .28, .219, -.056, cloth},
		section{.278, .268, .217, -.045, cloth},
		section{.39, .183, .169, -.046, cloth})
	turned(m, 8,
		section{.23, .273, .262, -.01, trim},
		section{.286, .273, .26, -.01, cloth},
		section{.39, .186, .178, -.024, cloth},
		section{.418, .114, .119, -.032, cloth})
	for _, side := range []float32{-1, 1} {
		mesh.AppendTaperedPrism(m, pv(side*.214, .005, .062), pv(side*.206, .263, .092), .068, .076, 5, trim)
	}
}

func variantUpperArmMesh(look residentLook, _ float32, rolled bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	cuff := look.Cuff
	if rolled {
		cuff = look.Scarf
	}
	turned(m, 5,
		section{-.278, .088, .091, 0, cuff},
		section{-.235, .106, .105, 0, look.TunicDark},
		section{-.218, .106, .105, 0, cuff},
		section{-.08, .125, .133, 0, look.TunicDark},
		section{.023, .116, .111, 0, look.Tunic},
		section{.065, .081, .078, 0, look.Tunic},
	)
	return m
}

func variantLowerArmMesh(look residentLook, side float32, bracer bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.305, .068, .069, .018, look.Skin},
		section{-.24, .086, .083, .018, look.Skin},
		section{-.14, .075, .073, .008, look.SkinShade},
		section{-.02, .084, .088, 0, look.Skin},
	)
	mesh.AppendTaperedPrism(m,
		pv(-side*.058, -.266, .043), pv(-side*.061, -.192, .051),
		.033, .028, 3, look.SkinShade)
	if bracer {
		turned(m, 5,
			section{-.20, .087, .088, .005, look.AccentDark},
			section{-.06, .094, .097, 0, look.Accent},
		)
	}
	return m
}

func variantThighMesh(look residentLook) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.36, .095, .106, .007, look.PantsDark},
		section{-.18, .12, .135, 0, look.Pants},
		section{.018, .108, .121, 0, look.Pants},
	)
	return m
}

func variantShinMesh(look residentLook, kneePads bool) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 5,
		section{-.37, .117, .184, .066, look.Belt},
		section{-.339, .119, .185, .066, look.Boot},
		section{-.277, .111, .172, .065, look.Boot},
		section{-.224, .096, .108, .003, look.Boot},
		section{-.09, .114, .122, 0, look.Belt},
		section{-.056, .115, .123, 0, look.PantsDark},
		section{.02, .10, .106, 0, look.PantsDark},
	)
	if kneePads {
		mesh.AppendBox(m, pv(-.09, -.03, .085), pv(.09, .045, .125), look.Accent)
	}
	return m
}

func extraPart(id animation.PartID, slot Slot, parent animation.PartID, m *mesh.PropMesh) Part {
	return Part{ID: id, Parent: parent, Slot: slot, Rest: restTransform(0, 0, 0), Mesh: m}
}

func hatPart(look residentLook, style hatStyle) Part {
	m := &mesh.PropMesh{}
	switch style {
	case hatStraw:
		turned(m, 8,
			section{.235, .39, .39, -.005, look.AccentDark},
			section{.25, .40, .40, -.005, look.AccentDark},
			section{.26, .375, .375, -.005, look.Accent},
			section{.3, .215, .215, 0, look.Scarf},
			section{.343, .201, .201, 0, look.Accent},
			section{.388, .184, .184, 0, look.AccentDark},
			section{.401, .155, .155, 0, look.Accent},
		)
	case hatClothCap:
		turned(m, 7,
			section{.217, .245, .235, 0, look.AccentDark},
			section{.285, .24, .23, 0, look.Accent},
			section{.375, .17, .16, 0, look.Accent},
		)
		mesh.AppendBox(m, pv(-.144, .224, .157), pv(.144, .25, .265), look.AccentDark)
	case hatSoftCap:
		turned(m, 7,
			section{.217, .245, .235, 0, look.AccentDark},
			section{.30, .253, .244, .015, look.Accent},
			section{.39, .15, .15, -.02, look.AccentDark},
		)
		mesh.AppendTaperedPrism(m, pv(0, .38, -.02), pv(0, .421, -.02), .049, .036, 6, look.Metal)
	case hatScholarCap:
		turned(m, 7,
			section{.216, .245, .235, 0, look.AccentDark},
			section{.32, .242, .232, 0, look.Accent},
		)
		// Sink the square board slightly into the cap instead of sharing its
		// top plane.
		mesh.AppendBox(m, pv(-.21, .30, -.20), pv(.21, .34, .20), look.Accent)
		mesh.AppendTaperedPrism(m, pv(.245, .175, .16), pv(.246, .106, .16), .013, .025, 5, look.Scarf)
		mesh.AppendTaperedPrism(m, pv(.19, .33, .12), pv(.245, .17, .16), .012, .009, 4, look.Metal)
	case hatFurHood:
		appendHood(m, look.Accent, look.Cuff)
	}
	return extraPart(PartHat, SlotHat, PartHead, m)
}

func apronPart(look residentLook, style apronStyle) Part {
	m := &mesh.PropMesh{}
	// The centre panel hangs away from the knees. Two folded sides
	// return towards the hips instead of leaving a flat board at the waist.
	hem := float32(-.133)
	switch style {
	case apronDyed:
		hem = -.18
	case apronLeather:
		hem = -.258
	case apronMason:
		hem = -.236
	}
	mesh.AppendRoofPanel(m, pv(-.102, hem, .239), pv(.102, hem, .239), pv(.092, .127, .217), pv(-.092, .127, .217), .011, look.Accent)
	for _, side := range []float32{-1, 1} {
		a, b := pv(side*.102, hem, .239), pv(side*.19, hem+.016, .165)
		c, d := pv(side*.167, .127, .16), pv(side*.092, .127, .217)
		if side < 0 {
			a, b, c, d = b, a, d, c
		}
		mesh.AppendRoofPanel(m, a, b, c, d, .011, look.Accent)
	}
	mesh.AppendBox(m, pv(-.105, .094, .205), pv(.105, .144, .23), look.AccentDark)
	switch style {
	case apronMason:
		mesh.AppendRoofPanel(m, pv(-.117, .127, .214), pv(.117, .127, .214), pv(.089, .303, .226), pv(-.089, .303, .226), .015, look.Accent)
		mesh.AppendBox(m, pv(-.076, -.089, .223), pv(.062, .03, .247), look.AccentDark)
	case apronFarmer, apronLeather:
		mesh.AppendBox(m, pv(-.076, -.061, .215), pv(.078, .055, .242), look.AccentDark)
		mesh.AppendBox(m, pv(-.078, .03, .237), pv(.08, .057, .249), look.Belt)
	case apronCloth, apronDyed:
		mesh.AppendBox(m, pv(-.103, hem+.013, .233), pv(.103, hem+.034, .245), look.AccentDark)
	}
	return extraPart(PartApron, SlotApron, PartPelvis, m)
}

func mantlePart(look residentLook, style mantleStyle) Part {
	m := &mesh.PropMesh{}
	// A continuous flared yoke keeps the binding attached at the hem.
	edge := look.AccentDark
	if style == mantleFur {
		edge = look.Cuff
	}
	if style == mantleTrimmed {
		edge = look.Metal
	}
	bottom := float32(.19)
	if style == mantleLong {
		bottom = -.16
	}
	turned(m, 8,
		section{bottom, .326, .298, 0, edge},
		section{bottom + .032, .327, .3, 0, look.Accent},

		section{.412, .219, .197, 0, look.Accent})
	if style != mantleHooded {
		mesh.AppendTaperedPrism(m, pv(0, .31, .21), pv(0, .32, .242), .04, .033, 5, look.Metal)
	}
	return extraPart(PartMantle, SlotOther, PartTorso, m)
}

func beltPart(look residentLook, style beltStyle) Part {
	m := &mesh.PropMesh{}
	switch style {
	case beltLeather:
		turned(m, 7,
			section{.085, .228, .184, 0, look.Belt},
			section{.155, .232, .186, 0, look.Belt},
		)
		mesh.AppendBox(m, pv(-.05, .085, .178), pv(.05, .145, .205), look.Buckle)
	case beltTool:
		turned(m, 7,
			section{.075, .232, .188, 0, look.Belt},
			section{.155, .235, .19, 0, look.Belt},
		)
		mesh.AppendBox(m, pv(-.05, .075, .18), pv(.05, .14, .208), look.Metal)
		mesh.AppendBox(m, pv(.14, .02, .15), pv(.24, .14, .23), look.AccentDark)
		mesh.AppendBox(m, pv(-.24, .02, .10), pv(-.16, .16, .18), look.Accent)
	case beltSash:
		turned(m, 7,
			section{.07, .235, .19, 0, look.Accent},
			section{.16, .24, .195, 0, look.Accent},
		)
		mesh.AppendBox(m, pv(.14, .03, .17), pv(.24, .17, .22), look.AccentDark)
	}
	return extraPart(PartBelt, SlotOther, PartPelvis, m)
}

// Split at the chest so the strap sits on the tunic across its widest point.
func shoulderStrap(m *mesh.PropMesh, color math3d.Vec3) {
	points := []math3d.Vec3{pv(-.173, .041, .167), pv(-.056, .167, .213), pv(.073, .299, .195), pv(.153, .39, .134)}
	d := pv(.018, -.015, 0)
	for i, b := range points[1:] {
		a := points[i]
		mesh.AppendRoofPanel(m, a.Sub(d), a.Add(d), b.Add(d), b.Sub(d), 0, color)
	}
}

func satchelPart(look residentLook, style satchelStyle) Part {
	m := &mesh.PropMesh{}
	parent := PartTorso
	switch style {
	case satchelPouch:
		parent = PartPelvis
		mesh.AppendBox(m, pv(.12, 0, .15), pv(.25, .11, .225), look.AccentDark)
		mesh.AppendBox(m, pv(.116, .069, .15), pv(.254, .125, .23), look.Accent)
		mesh.AppendBox(m, pv(.169, .051, .219), pv(.201, .087, .241), look.Metal)
	case satchelShoulder:
		shoulderStrap(m, look.Belt)
		mesh.AppendBox(m, pv(-.28, -.08, .02), pv(-.14, .08, .18), look.AccentDark)
		mesh.AppendBox(m, pv(-.285, .04, .03), pv(-.135, .10, .19), look.Accent)
	case satchelBookBag:
		shoulderStrap(m, look.Accent)
		mesh.AppendBox(m, pv(-.29, -.066, 0), pv(-.13, .094, .19), look.AccentDark)
		mesh.AppendBox(m, pv(-.292, .063, .18), pv(-.128, .095, .201), look.Accent)
		mesh.AppendBox(m, pv(-.232, .043, .193), pv(-.193, .081, .211), look.Metal)
		mesh.AppendBox(m, pv(-.263, .027, .11), pv(-.161, .149, .175), look.Cuff)
	case satchelToolPouch:
		parent = PartPelvis
		mesh.AppendBox(m, pv(-.29, -.08, 0), pv(-.15, .08, .14), look.AccentDark)
		mesh.AppendBox(m, pv(-.285, .04, .01), pv(-.155, .09, .15), look.Accent)
	}
	return extraPart(PartSatchel, SlotOther, parent, m)
}

func beardPart(look residentLook, _ beardStyle) Part {
	m := &mesh.PropMesh{}
	mesh.AppendTaperedPrism(m, pv(0, .068, .145), pv(0, -.048, .138), .104, .053, 6, look.Accent)
	mesh.AppendBox(m, pv(-.078, .047, .153), pv(-.004, .077, .205), look.AccentDark)
	mesh.AppendBox(m, pv(.004, .047, .153), pv(.078, .077, .205), look.AccentDark)
	return extraPart(PartBeard, SlotBeard, PartHead, m)
}

func emblemPart(look residentLook) Part {
	m := &mesh.PropMesh{}
	// Raised gold lozenge and inset stone follow the sloped mantle front.
	mesh.AppendTaperedPrism(m, pv(0, .278, .22), pv(0, .294, .258), .069, .065, 4, look.Metal)
	mesh.AppendTaperedPrism(m, pv(0, .293, .255), pv(0, .299, .27), .037, .029, 4, look.AccentDark)
	return extraPart(PartEmblem, SlotOther, PartTorso, m)
}
