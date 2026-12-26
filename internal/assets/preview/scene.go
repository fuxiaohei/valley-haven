package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	oldassets "valleyhaven/internal/assets"
	"valleyhaven/internal/mesh"
)

// Category names accepted by SceneFor. The app exposes them as tabs in the
// title screen's asset preview HUD.
const (
	CategoryMixed     = "mixed"
	CategoryBroadleaf = "broadleaf"
	CategoryConifer   = "conifer"
	CategoryShrub     = "shrub"
	CategoryGrass     = "grass"
	CategoryCompare   = "compare"
)

// Batch is one instanced preview mesh draw. It mirrors the prop pipeline's
// inputs so the renderer can upload it directly without touching map code.
type Batch struct {
	Label      string
	Mesh       *mesh.PropMesh
	Transforms []math3d.Mat4
	Colors     []core.Color
	Materials  []math3d.Vec4
}

type shadowSpec struct {
	x, z                  float32
	rx, rz                float32
	strength, contact     float32
	contactR, dirt, dirtR float32
	cx, cz                float32 // bole / trunk contact centre
}

type specimen struct {
	style, variant int
	x, z, rot      float32
	scale          float32
	shadowR        float32
}

// Scene returns the default mixed overview for a fixed seed.
func Scene() []Batch { return SceneFor(CategoryMixed, 1) }

// SceneFor builds one preview category. Every displayed specimen is generated
// from the same archetype with a different seed, so several individuals of one
// type vary in branch/leaf placement, proportions and tone while keeping the
// style's silhouette. The in-game assets are never consulted.
func SceneFor(category string, seed uint64) []Batch {
	if seed == 0 {
		seed = 1
	}
	switch category {
	case CategoryBroadleaf:
		return broadleafScene(seed)
	case CategoryConifer:
		return coniferScene(seed)
	case CategoryShrub:
		return shrubScene(seed)
	case CategoryGrass:
		return grassScene(seed)
	case CategoryCompare:
		return compareScene(seed)
	default:
		return mixedScene(seed)
	}
}

func mixedScene(seed uint64) []Batch {
	white := core.Color(0xffffffff)
	leafMat := math3d.Vec4{X: 1}
	var out []Batch
	var shadows []shadowSpec
	oldBroad := oldassets.BroadleafVariants()
	oldConifer := oldassets.ConiferVariants()
	oldBushes := oldassets.BushVariants()
	centers := []float32{-9.6, 9.6}

	type item struct {
		style, variant    int
		lx, z, rot, scale float32
		shadowR           float32
	}
	bl := []item{
		{style: 0, variant: 0, lx: -4.7, z: -4.2, rot: 0.20, scale: 1.00, shadowR: 3.00},
		{style: 3, variant: 1, lx: 3.7, z: -4.6, rot: -0.30, scale: 0.97, shadowR: 2.95},
	}
	cf := []item{
		{style: 0, variant: 4, lx: -0.4, z: -1.2, rot: 0.00, scale: 0.98, shadowR: 2.10},
		{style: 1, variant: 5, lx: 5.6, z: -1.1, rot: 0.80, scale: 1.00, shadowR: 2.35},
	}
	sh := []item{
		{style: 0, variant: 0, lx: -5.2, z: 2.7, rot: 0.3, scale: 1.05, shadowR: 1.10},
		{style: 1, variant: 1, lx: -0.9, z: 2.9, rot: 1.2, scale: 1.02, shadowR: 1.20},
		{style: 3, variant: 3, lx: 3.3, z: 2.8, rot: 0.8, scale: 1.06, shadowR: 1.05},
	}

	for side := 0; side < 2; side++ {
		old := side == 0
		cx := centers[side]
		prefix := "new-"
		if old {
			prefix = "old-"
		}
		for i, it := range bl {
			s := specimen{style: it.style, variant: it.variant, x: cx + it.lx, z: it.z, rot: it.rot, scale: it.scale, shadowR: it.shadowR}
			var msh *mesh.PropMesh
			col := white
			if old {
				msh = oldBroad[(i*2)%len(oldBroad)]
				col = oldBroadleafColor()
			} else {
				msh = BroadleafMesh(it.style, seed*97+uint64(it.variant)*53)
			}
			out = append(out, singleBatch(prefix+"broadleaf-"+string(rune('a'+i)), msh, s, leafMat, col))
			shadows = append(shadows, treeShadow(s.x, s.z, s.shadowR))
		}
		for i, it := range cf {
			sc := it.scale
			sr := it.shadowR
			var msh *mesh.PropMesh
			col := white
			if old {
				msh = oldConifer[i%len(oldConifer)]
				col = oldConiferColor()
				sc *= 0.82
				sr = 1.85 * sc
			} else {
				msh = ConiferMesh(it.style, seed*193+uint64(it.variant)*41)
			}
			s := specimen{style: it.style, variant: it.variant, x: cx + it.lx, z: it.z, rot: it.rot, scale: sc, shadowR: sr}
			out = append(out, singleBatch(prefix+"conifer-"+string(rune('a'+i)), msh, s, leafMat, col))
			shadows = append(shadows, treeShadow(s.x, s.z, s.shadowR))
		}
		for i, it := range sh {
			sc := it.scale
			if old {
				sc *= 0.86
			}
			s := specimen{style: it.style, variant: it.variant, x: cx + it.lx, z: it.z, rot: it.rot, scale: sc, shadowR: it.shadowR * sc / max(it.scale, 0.001)}
			var msh *mesh.PropMesh
			col := white
			if old {
				msh = oldBushes[i%len(oldBushes)]
				col = oldBushColor()
			} else {
				msh = ShrubMesh(it.style, seed*271+uint64(it.variant)*61)
			}
			out = append(out, singleBatch(prefix+"shrub-"+string(rune('a'+i)), msh, s, leafMat, col))
			shadows = append(shadows, shrubShadow(s.x, s.z, s.shadowR))
		}
		avoid := func(lx, z float32) bool {
			for _, it := range bl {
				if math.Hypot(float64(lx-it.lx), float64(z-it.z)) < float64(1.05*it.scale) {
					return true
				}
			}
			for _, it := range cf {
				if math.Hypot(float64(lx-it.lx), float64(z-it.z)) < float64(1.02*it.scale) {
					return true
				}
			}
			for _, it := range sh {
				if math.Hypot(float64(lx-it.lx), float64(z-it.z)) < float64(0.78*it.scale) {
					return true
				}
			}
			return false
		}
		rng := mesh.Rand{State: seed*0x51e11e + 7}
		scatterComparedGrass(&rng, 52, cx, -10.6, 10.6, -5.8, 6.2, avoid, old, &out, seed+900, 1.10)
	}

	out = append([]Batch{pairedGroundBatch(shadows)}, out...)
	return out
}

func broadleafScene(seed uint64) []Batch {
	white := core.Color(0xffffffff)
	leafMat := math3d.Vec4{X: 1}
	var out []Batch
	var shadows []shadowSpec
	oldBroad := oldassets.BroadleafVariants()
	centers := []float32{-14.2, 14.2}
	baseX := []float32{-9.2, -4.6, 0, 4.6, 9.2}
	spreadEst := []float32{3.20, 2.25, 2.90, 3.25, 1.75}
	for side := 0; side < 2; side++ {
		old := side == 0
		cx := centers[side]
		prefix := "new-"
		if old {
			prefix = "old-"
		}
		for row := 0; row < 2; row++ {
			for style := 0; style < BroadleafStyleCount(); style++ {
				lx := baseX[style]
				if row == 1 {
					lx += 2.3
				}
				z := float32(-4.4)
				if row == 1 {
					z = 3.8
				}
				rot := 0.16 + float32(style)*0.73 + float32(row)*1.10
				sc := 0.92 + 0.08*mesh.Hash(seed+uint64(row*31+style*17+5))
				s := specimen{style: style, variant: row, x: cx + lx, z: z, rot: rot, scale: sc, shadowR: spreadEst[style] * 0.92 * sc}
				var msh *mesh.PropMesh
				col := white
				if old {
					msh = oldBroad[(row*BroadleafStyleCount()+style)%len(oldBroad)]
					col = oldBroadleafColor()
				} else {
					msh = BroadleafMesh(style, seed*331+uint64(row*101+style*47))
				}
				label := prefix + "broadleaf-" + string(rune('a'+row*BroadleafStyleCount()+style))
				out = append(out, singleBatch(label, msh, s, leafMat, col))
				shadows = append(shadows, treeShadow(s.x, s.z, s.shadowR))
			}
		}
	}
	out = append([]Batch{pairedGroundBatch(shadows)}, out...)
	return out
}

func coniferScene(seed uint64) []Batch {
	white := core.Color(0xffffffff)
	leafMat := math3d.Vec4{X: 1}
	var out []Batch
	var shadows []shadowSpec
	oldConifer := oldassets.ConiferVariants()
	centers := []float32{-11.4, 11.4}
	xCols := []float32{-5.8, 0, 5.8}
	rowsZ := []float32{-11.2, -3.7, 3.7, 11.2}
	spreadEst := []float32{2.45, 2.95, 3.10, 1.22}
	for side := 0; side < 2; side++ {
		old := side == 0
		cx := centers[side]
		prefix := "new-"
		if old {
			prefix = "old-"
		}
		for style := 0; style < ConiferStyleCount(); style++ {
			for variant := 0; variant < 3; variant++ {
				lx := xCols[variant]
				if style%2 == 1 {
					lx += 1.3
				}
				z := rowsZ[style]
				rot := 0.25 + float32(style)*0.8 + float32(variant)*0.9
				sc := 0.94 + 0.10*mesh.Hash(seed+uint64(style*41+variant*17+3))
				s := specimen{style: style, variant: variant, x: cx + lx, z: z, rot: rot, scale: sc}
				var msh *mesh.PropMesh
				col := white
				if old {
					msh = oldConifer[(style*3+variant)%len(oldConifer)]
					col = oldConiferColor()
					s.scale *= 0.82
					s.shadowR = 1.95 * s.scale
				} else {
					msh = ConiferMesh(style, seed*419+uint64(style*101+variant*37))
					s.shadowR = spreadEst[style] * 0.95 * sc
				}
				label := prefix + "conifer-" + string(rune('a'+style*3+variant))
				out = append(out, singleBatch(label, msh, s, leafMat, col))
				shadows = append(shadows, treeShadow(s.x, s.z, s.shadowR))
			}
		}
	}
	out = append([]Batch{pairedGroundBatch(shadows)}, out...)
	return out
}

func shrubScene(seed uint64) []Batch {
	white := core.Color(0xffffffff)
	leafMat := math3d.Vec4{X: 1}
	var out []Batch
	var shadows []shadowSpec
	oldBushes := oldassets.BushVariants()
	centers := []float32{-6.4, 6.4}
	rowsStyle := []int{2, 1, 0, 3}
	rowsZ := []float32{-3.4, -1.15, 1.15, 3.4}
	spreadEst := []float32{0.78, 1.12, 0.98, 0.92}
	oldScaleByStyle := []float32{0.94, 1.05, 1.30, 0.94}
	newScaleByStyle := []float32{1.20, 1.15, 1.02, 1.22}
	for side := 0; side < 2; side++ {
		old := side == 0
		cx := centers[side]
		prefix := "new-"
		if old {
			prefix = "old-"
		}
		for row, style := range rowsStyle {
			for variant := 0; variant < 3; variant++ {
				lx := (float32(variant) - 1) * 3.2
				if row%2 == 1 {
					lx += 0.9
				}
				z := rowsZ[row]
				rot := 0.3 + float32(row)*0.7 + float32(variant)*1.15
				sc := 0.94 + 0.14*mesh.Hash(seed+uint64(row*29+variant*13+3))
				if old {
					sc *= oldScaleByStyle[style]
				} else {
					sc *= newScaleByStyle[style]
				}
				s := specimen{style: style, variant: variant, x: cx + lx, z: z, rot: rot, scale: sc, shadowR: spreadEst[style] * sc}
				var msh *mesh.PropMesh
				col := white
				if old {
					msh = oldBushes[(row+variant)%len(oldBushes)]
					col = oldBushColor()
				} else {
					msh = ShrubMesh(style, seed*503+uint64(row*101+variant*41))
				}
				label := prefix + "shrub-" + string(rune('a'+row*3+variant))
				out = append(out, singleBatch(label, msh, s, leafMat, col))
				shadows = append(shadows, shrubShadow(s.x, s.z, s.shadowR))
			}
		}
	}
	out = append([]Batch{pairedGroundBatch(shadows)}, out...)
	return out
}

func grassScene(seed uint64) []Batch {
	white := core.Color(0xffffffff)
	grassMat := math3d.Vec4{Y: 1}
	var out []Batch
	centers := []float32{-6.8, 6.8}
	colX := []float32{-3.35, -1.12, 1.12, 3.35}
	rowZ := []float32{-1.45, 0, 1.45}
	oldGrass := oldassets.GrassTuftMesh()
	oldCol := oldGrassColor()
	var oldT []math3d.Mat4
	var oldC []core.Color
	var oldM []math3d.Vec4
	for side := 0; side < 2; side++ {
		old := side == 0
		cx := centers[side]
		for style := 0; style < GrassStyleCount(); style++ {
			for variant := 0; variant < 3; variant++ {
				lx := colX[style] + 0.16*float32((variant+style)%2-1)
				z := rowZ[variant]
				rot := 0.2 + float32(style)*0.9 + float32(variant)*1.3
				sc := 1.02 + 0.16*mesh.Hash(seed+uint64(style*31+variant*17+3))
				if old {
					oldSc := sc * 1.25
					tf := math3d.TRS(math3d.Vec3{X: cx + lx, Z: z},
						math3d.QuatFromAxisAngle(math3d.Vec3Up(), rot),
						math3d.Vec3{X: oldSc, Y: oldSc, Z: oldSc})
					oldT = append(oldT, tf)
					oldC = append(oldC, oldCol)
					oldM = append(oldM, grassMat)
					continue
				}
				msh := GrassMesh(style, seed*617+uint64(style*101+variant*43))
				newSc := sc * 1.05
				tf := math3d.TRS(math3d.Vec3{X: cx + lx, Z: z},
					math3d.QuatFromAxisAngle(math3d.Vec3Up(), rot),
					math3d.Vec3{X: newSc, Y: newSc, Z: newSc})
				out = append(out, Batch{
					Label:      "new-grass-" + string(rune('a'+style*3+variant)),
					Mesh:       msh,
					Transforms: []math3d.Mat4{tf},
					Colors:     []core.Color{white},
					Materials:  []math3d.Vec4{grassMat},
				})
			}
		}
	}
	out = append(out, Batch{
		Label: "old-grass", Mesh: oldGrass,
		Transforms: oldT, Colors: oldC, Materials: oldM,
	})
	out = append([]Batch{pairedGroundBatch(nil)}, out...)
	return out
}

func identityTransform() math3d.Mat4 {
	return math3d.TRS(math3d.Vec3{}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
}

func singleBatch(label string, msh *mesh.PropMesh, s specimen, material math3d.Vec4, color core.Color) Batch {
	q := math3d.QuatFromAxisAngle(math3d.Vec3Up(), s.rot)
	tf := math3d.TRS(math3d.Vec3{X: s.x, Z: s.z}, q, math3d.Vec3{X: s.scale, Y: s.scale, Z: s.scale})
	return Batch{
		Label: label, Mesh: msh,
		Transforms: []math3d.Mat4{tf},
		Colors:     []core.Color{color},
		Materials:  []math3d.Vec4{material},
	}
}

func treeShadow(x, z, r float32) shadowSpec {
	if r <= 0 {
		r = 2.5
	}
	return shadowSpec{
		x: x - r*0.44, z: z + r*0.46, rx: r * 1.24, rz: r * 0.94,
		strength: 0.44, contact: 0.28, contactR: 0.95, dirt: 0.22, dirtR: 1.15,
		cx: x, cz: z,
	}
}

func shrubShadow(x, z, r float32) shadowSpec {
	if r <= 0 {
		r = 1.0
	}
	return shadowSpec{
		x: x - r*0.36, z: z + r*0.38, rx: r * 1.12, rz: r * 0.88,
		strength: 0.36, contact: 0.22, contactR: r * 0.58, dirt: 0.0, dirtR: 0,
	}
}

// buildGround creates a large meadow pad with a non-uniform grid: vertices
// are dense near the specimens (so baked contact shadows stay soft) and
// stretch out to the fogged horizon. Lightning shadows are baked directly into
// vertex colours — this preview does not use the game's 2D shadow layers.
func buildGround(shadows []shadowSpec) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	const grid = 64
	const halfSize = 120.0
	meadowA := srgbHex(0x5d794f)
	meadowB := srgbHex(0x708a59)
	meadowC := srgbHex(0x506e45)
	dirt := srgbHex(0x6d6348)

	n := grid + 1
	base := uint32(len(m.Vertices))
	for iz := 0; iz < n; iz++ {
		for ix := 0; ix < n; ix++ {
			p, c := groundSample(ix, iz, grid, halfSize, meadowA, meadowB, meadowC, dirt, shadows)
			m.Vertices = append(m.Vertices, mesh.PropVertex{
				Pos: p, Normal: up(),
				Color: math3d.Vec4{X: c.X, Y: c.Y, Z: c.Z, W: 0},
			})
		}
	}
	for iz := 0; iz < grid; iz++ {
		for ix := 0; ix < grid; ix++ {
			a := base + uint32(iz*n+ix)
			b := a + 1
			c := a + uint32(n)
			d := c + 1
			m.Indices = append(m.Indices, a, c, b, b, c, d)
		}
	}
	return m
}

func groundSample(ix, iz, grid int, halfSize float32, meadowA, meadowB, meadowC, dirt math3d.Vec3, shadows []shadowSpec) (math3d.Vec3, math3d.Vec3) {
	gridF := float32(grid)
	u := float32(ix)/gridF*2 - 1
	v := float32(iz)/gridF*2 - 1
	warp := func(t float32) float32 {
		sign := float32(1)
		if t < 0 {
			sign = -1
		}
		return sign * float32(math.Pow(math.Abs(float64(t)), 2.1)) * halfSize
	}
	x, z := warp(u), warp(v)
	low := float32(math.Sin(float64(x*0.16+z*0.09+1.3))) * 0.5
	mid := float32(math.Sin(float64(x*0.52-z*0.34+float32(math.Sin(float64(z*0.23)))))) * 0.5
	fine := mesh.Hash(uint64(ix*131+iz*977+7)) - 0.5
	c := lerp3(meadowA, meadowB, clamp01(0.48+low*0.34))
	c = lerp3(c, meadowC, clamp01(0.24+mid*0.30))
	c = c.Scale(0.92 + 0.13*fine + 0.06*low)
	shade := float32(0)
	for _, s := range shadows {
		// Soft elliptical canopy shadow plus a tighter contact disc on the bole.
		dx := (x - s.x) / max(s.rx, 0.001)
		dz := (z - s.z) / max(s.rz, 0.001)
		d := float32(math.Hypot(float64(dx), float64(dz)))
		if d < 1 {
			shade += s.strength * smooth01(1-d)
		}
		if s.contact > 0 && s.contactR > 0 {
			dc := float32(math.Hypot(float64(x-s.cx), float64(z-s.cz))) / s.contactR
			if dc < 1 {
				shade += s.contact * smooth01(1-dc)
			}
		}
		if s.dirt > 0 && s.dirtR > 0 {
			dd := float32(math.Hypot(float64(x-s.cx), float64(z-s.cz))) / s.dirtR
			if dd < 1 {
				c = lerp3(c, dirt, s.dirt*smooth01(1-dd))
			}
		}
	}
	shade = clamp01(shade)
	c = c.Scale(1 - shade*0.86)
	return math3d.Vec3{X: x, Y: 0, Z: z}, c
}
