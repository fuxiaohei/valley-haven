// Package preview builds the isolated title-screen asset preview dioramas: the
// valley's in-game natural vegetation and built cottage yards. Nothing here is
// used by the live map render or its caches.
package preview

import (
	"math"

	"sync"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/kit"
)

const (
	CategoryMixed   = "mixed"
	CategoryCottage = "cottage"
	CategorySample  = "sample"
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
	x, z, rot, scale float32
	shadowR          float32
}

// Season values match internal/mapgen so render can pass its season directly
// without this asset package depending on mapgen.
const (
	SeasonSummer      = 1
	SeasonEarly       = 2
	SeasonLate        = 3
	SeasonSpring      = 4
	SeasonEarlyWinter = 5
	SeasonDeepWinter  = 6
)

type seasonPalette struct {
	broadleaf                       [2]core.Color
	conifer, bush, grass            core.Color
	groundA, groundB, groundC, dirt math3d.Vec3
}

func instanceColor(hex uint32) core.Color {
	return mesh.LinearInstanceColor([3]float32{
		float32(hex>>16&0xff) / 255.0,
		float32(hex>>8&0xff) / 255.0,
		float32(hex&0xff) / 255.0,
	})
}

// previewPaletteFor expands a theme preview palette into the linear/instance
// colours this diorama renderer already expects.
func previewPaletteFor(p theme.PreviewPalette) seasonPalette {
	return seasonPalette{
		broadleaf: [2]core.Color{instanceColor(p.BroadleafA), instanceColor(p.BroadleafB)},
		conifer:   instanceColor(p.Conifer), bush: instanceColor(p.Bush), grass: instanceColor(p.Grass),
		groundA: srgbHex(p.GroundA), groundB: srgbHex(p.GroundB), groundC: srgbHex(p.GroundC), dirt: srgbHex(p.Dirt),
	}
}

var valleyPreviewOnce = sync.OnceValue(kit.ValleyBundle)

func defaultPreviewBundle() kit.Bundle { return valleyPreviewOnce() }

// Scene builds the default (valley) preview diorama. Existing tests and
// callers that do not need a theme use this entry.
func Scene(seed uint64, season int, category string) []Batch {
	return SceneWithTheme(seed, season, category, defaultPreviewBundle())
}

// normalizePreviewInputs applies the shared seed/theme/season fallbacks used
// by both static and animated preview builders.
func normalizePreviewInputs(seed uint64, season int, bundle kit.Bundle) (uint64, int, kit.Bundle, seasonPalette) {
	if seed == 0 {
		seed = 1
	}
	if bundle.ID == "" {
		bundle = defaultPreviewBundle()
	}
	if season < 0 || season >= len(bundle.Palette.Preview) {
		season = 4
	}
	pp := bundle.Palette.Preview[season]
	if pp == (theme.PreviewPalette{}) {
		pp = bundle.Palette.Preview[4]
	}
	return seed, season, bundle, previewPaletteFor(pp)
}

// SceneWithTheme builds one preview diorama from the supplied theme: palette,
// natural meshes, yard/fence providers all come from the same snapshot. For
// CategorySample this returns only the static batches; use
// AnimatedSceneWithTheme to obtain actors and building animation descriptors.
func SceneWithTheme(seed uint64, season int, category string, bundle kit.Bundle) []Batch {
	seed, season, bundle, pal := normalizePreviewInputs(seed, season, bundle)
	if category == CategorySample {
		return sampleScene(seed, season, bundle, pal).Static
	}
	return staticSceneWithPalette(seed, season, category, bundle, pal)
}

func staticSceneWithPalette(seed uint64, season int, category string, bundle kit.Bundle, pal seasonPalette) []Batch {
	switch category {
	case CategoryCottage:
		return cottageScene(seed, pal, bundle.Structures)
	default:
		return mixedScene(seed, pal, bundle.Natural)
	}
}

func mixedScene(seed uint64, pal seasonPalette, natural kit.NaturalSet) []Batch {
	leafMat := math3d.Vec4{X: 1}
	var out []Batch
	var shadows []shadowSpec
	oldBroad := natural.Broadleaf
	oldConifer := natural.Conifer
	oldBushes := natural.Bush

	rng := mesh.Rand{State: seed*0x51e11e + 7}
	pickVariant := func(count int) int {
		if count <= 1 {
			return 0
		}
		return int(rng.Range(0, float32(count))) % count
	}
	distinctPair := func(count int) (int, int) {
		if count <= 1 {
			return 0, 0
		}
		first := pickVariant(count)
		second := (first + 1 + int(rng.Range(0, float32(count-1)))) % count
		return first, second
	}

	broadVariants := make([]int, 2)
	broadVariants[0], broadVariants[1] = distinctPair(len(oldBroad))
	broad := []specimen{
		{x: -5.4 + rng.Range(-0.6, 0.6), z: -3.2 + rng.Range(-0.5, 0.5), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(0.90, 1.06)},
		{x: 5.2 + rng.Range(-0.6, 0.6), z: -3.6 + rng.Range(-0.5, 0.5), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(0.88, 1.04)},
	}
	for i := range broad {
		broad[i].shadowR = 2.9 * broad[i].scale
	}
	for i, s := range broad {
		msh := oldBroad[broadVariants[i]]
		out = append(out, singleBatch("broadleaf-"+string(rune('a'+i)), msh, s, leafMat, pal.broadleaf[i%2]))
		shadows = append(shadows, treeShadow(s.x, s.z, s.shadowR))
	}

	confVariants := make([]int, 2)
	confVariants[0], confVariants[1] = distinctPair(len(oldConifer))
	conf := []specimen{
		{x: -0.4 + rng.Range(-0.4, 0.4), z: -4.4 + rng.Range(-0.4, 0.4), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(0.62, 0.78)},
		{x: 2.6 + rng.Range(-0.4, 0.4), z: -4.8 + rng.Range(-0.4, 0.4), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(0.56, 0.72)},
	}
	for i := range conf {
		conf[i].shadowR = 1.9 * conf[i].scale
	}
	for i, s := range conf {
		msh := oldConifer[confVariants[i]]
		out = append(out, singleBatch("conifer-"+string(rune('a'+i)), msh, s, leafMat, pal.conifer))
		shadows = append(shadows, treeShadow(s.x, s.z, s.shadowR))
	}

	bushVariants := []int{pickVariant(len(oldBushes)), pickVariant(len(oldBushes)), pickVariant(len(oldBushes))}
	shrubs := []specimen{
		{x: -4.6 + rng.Range(-0.4, 0.4), z: 1.9 + rng.Range(-0.35, 0.35), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(1.00, 1.20)},
		{x: 0.4 + rng.Range(-0.4, 0.4), z: 2.4 + rng.Range(-0.35, 0.35), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(0.98, 1.16)},
		{x: 4.6 + rng.Range(-0.4, 0.4), z: 1.6 + rng.Range(-0.35, 0.35), rot: rng.Range(0, 2*math.Pi), scale: rng.Range(1.02, 1.22)},
	}
	for i := range shrubs {
		shrubs[i].shadowR = 1.05 * shrubs[i].scale
	}
	for i, s := range shrubs {
		msh := oldBushes[bushVariants[i]]
		out = append(out, singleBatch("shrub-"+string(rune('a'+i)), msh, s, leafMat, pal.bush))
		shadows = append(shadows, shrubShadow(s.x, s.z, s.shadowR))
	}

	avoid := func(lx, z float32) bool {
		for _, s := range broad {
			if math.Hypot(float64(lx-s.x), float64(z-s.z)) < float64(1.05*s.scale) {
				return true
			}
		}
		for _, s := range conf {
			if math.Hypot(float64(lx-s.x), float64(z-s.z)) < float64(1.0*s.scale) {
				return true
			}
		}
		for _, s := range shrubs {
			if math.Hypot(float64(lx-s.x), float64(z-s.z)) < float64(0.78*s.scale) {
				return true
			}
		}
		return false
	}
	scatterGrass(&rng, 56, 0, -7.8, 7.8, -5.8, 4.6, avoid, &out, 1.10, pal.grass, natural.Grass)

	out = append([]Batch{pairedGroundBatch(shadows, pal)}, out...)
	return out
}

// scatterGrass scatters the in-game grass tuft mesh with the season tint.
func scatterGrass(rng *mesh.Rand, count int, centerX, x0, x1, z0, z1 float32,
	avoid func(x, z float32) bool, batches *[]Batch, scaleMul float32, col core.Color, oldGrass *mesh.PropMesh) {
	grassMat := math3d.Vec4{Y: 1}
	var transforms []math3d.Mat4
	var colors []core.Color
	var materials []math3d.Vec4
	for i := 0; i < count; i++ {
		lx := rng.Range(x0, x1)
		z := rng.Range(z0, z1)
		if avoid != nil && avoid(lx, z) {
			continue
		}
		sc := rng.Range(0.75, 1.35) * scaleMul
		rot := rng.Range(0, 2*math.Pi)
		transforms = append(transforms, math3d.TRS(
			math3d.Vec3{X: centerX + lx, Z: z},
			math3d.QuatFromAxisAngle(math3d.Vec3Up(), rot),
			math3d.Vec3{X: sc, Y: sc, Z: sc},
		))
		colors = append(colors, col)
		materials = append(materials, grassMat)
	}
	if len(transforms) > 0 {
		*batches = append(*batches, Batch{
			Label: "grass", Mesh: oldGrass,
			Transforms: transforms, Colors: colors, Materials: materials,
		})
	}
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

// pairedGroundBatch builds the shared meadow pad from the scene's shadows.
func pairedGroundBatch(shadows []shadowSpec, pal seasonPalette) Batch {
	return groundBatch(buildGround(shadows, pal))
}
func groundBatch(m *mesh.PropMesh) Batch {
	return Batch{Label: "ground", Mesh: m,
		Transforms: []math3d.Mat4{identityTransform()},
		Colors:     []core.Color{core.Color(0xffffffff)}, Materials: []math3d.Vec4{{}},
	}
}

// buildGround creates a large meadow pad with a non-uniform grid: vertices
// are dense near the specimens (so baked contact shadows stay soft) and
// stretch out to the fogged horizon. Lightning shadows are baked directly into
// vertex colours — this preview does not use the game's 2D shadow layers.
func buildGround(shadows []shadowSpec, pal seasonPalette) *mesh.PropMesh {
	return meadowGrid(shadows, pal, 64, nil)
}
func meadowGrid(shadows []shadowSpec, pal seasonPalette, grid int, paint func(x, z float32, c math3d.Vec3) math3d.Vec3) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	const halfSize = 120.0
	meadowA := pal.groundA
	meadowB := pal.groundB
	meadowC := pal.groundC
	dirt := pal.dirt

	n := grid + 1
	base := uint32(len(m.Vertices))
	for iz := 0; iz < n; iz++ {
		for ix := 0; ix < n; ix++ {
			p, c := groundSample(ix, iz, grid, halfSize, meadowA, meadowB, meadowC, dirt, shadows)
			if paint != nil {
				c = paint(p.X, p.Z, c)
			}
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

func up() math3d.Vec3 { return math3d.Vec3{Y: 1} }

func srgbHex(hex uint32) math3d.Vec3 { return mesh.HexLinear(hex) }

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smooth01(v float32) float32 {
	v = clamp01(v)
	return v * v * (3 - 2*v)
}

func lerp3(a, b math3d.Vec3, t float32) math3d.Vec3 {
	return math3d.Vec3{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: a.Z + (b.Z-a.Z)*t,
	}
}
