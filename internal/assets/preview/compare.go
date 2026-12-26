package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	oldassets "valleyhaven/internal/assets"
	"valleyhaven/internal/mesh"
)

// compareScene places the existing in-game natural assets on the left and the
// experimental designs on the right under identical light/camera so their
// character and detail level can be compared directly. Original meshes come
// straight from internal/assets (LOD1, exactly what the valley uses at normal
// distance) with representative spring instance tints.
func compareScene(seed uint64) []Batch {
	var out []Batch
	var shadows []shadowSpec
	white := core.Color(0xffffffff)
	leafMat := math3d.Vec4{X: 1}
	grassMat := math3d.Vec4{Y: 1}

	oldBroad := oldassets.BroadleafVariants()
	oldConifer := oldassets.ConiferVariants()
	oldBushes := oldassets.BushVariants()
	oldGrass := oldassets.GrassTuftMesh()

	// Representative spring palette entries from mapgen (sRGB -> linear
	// instance color bytes, matching how the valley tints its own props).
	oldBroadCol := mesh.LinearInstanceColor([3]float32{0x5d / 255.0, 0x82 / 255.0, 0x40 / 255.0})
	oldConiferCol := mesh.LinearInstanceColor([3]float32{0x2f / 255.0, 0x58 / 255.0, 0x46 / 255.0})
	oldBushCol := mesh.LinearInstanceColor([3]float32{0x55 / 255.0, 0x7a / 255.0, 0x3d / 255.0})
	oldGrassCol := mesh.LinearInstanceColor([3]float32{0x84 / 255.0, 0x9e / 255.0, 0x52 / 255.0})

	// ---- left: original assets -------------------------------------------
	oldTreeA := specimen{style: 0, x: -11.2, z: -1.5, rot: 0.20, scale: 1.00, shadowR: 2.9}
	oldTreeB := specimen{style: 0, x: -6.5, z: -2.0, rot: 1.15, scale: 0.90, shadowR: 2.2}
	out = append(out,
		singleBatch("old-broadleaf-a", oldBroad[0], oldTreeA, leafMat, oldBroadCol),
		singleBatch("old-conifer-a", oldConifer[0], oldTreeB, leafMat, oldConiferCol),
	)
	shadows = append(shadows, treeShadow(oldTreeA.x, oldTreeA.z, oldTreeA.shadowR), treeShadow(oldTreeB.x, oldTreeB.z, oldTreeB.shadowR))
	oldBushA := specimen{style: 0, x: -10.6, z: 1.8, rot: 0.4, scale: 1.10, shadowR: 1.05}
	oldBushB := specimen{style: 1, x: -6.2, z: 1.5, rot: 2.0, scale: 1.10, shadowR: 1.00}
	out = append(out,
		singleBatch("old-bush-a", oldBushes[0], oldBushA, leafMat, oldBushCol),
		singleBatch("old-bush-b", oldBushes[1], oldBushB, leafMat, oldBushCol),
	)
	shadows = append(shadows, shrubShadow(oldBushA.x, oldBushA.z, oldBushA.shadowR), shrubShadow(oldBushB.x, oldBushB.z, oldBushB.shadowR))

	// Original grass clump scattered around the left group; the mesh is shared
	// exactly like the valley's instanced ground cover.
	rng := mesh.Rand{State: seed*0x1234 + 17}
	var oldGrassT []math3d.Mat4
	var oldGrassC []core.Color
	var oldGrassM []math3d.Vec4
	for i := 0; i < 26; i++ {
		x := rng.Range(-13.2, -4.8)
		z := rng.Range(-0.2, 4.4)
		if math.Hypot(float64(x-oldBushA.x), float64(z-oldBushA.z)) < 0.9 || math.Hypot(float64(x-oldBushB.x), float64(z-oldBushB.z)) < 0.9 {
			continue
		}
		sc := rng.Range(1.05, 1.62)
		rot := rng.Range(0, 2*math.Pi)
		oldGrassT = append(oldGrassT, math3d.TRS(
			math3d.Vec3{X: x, Z: z},
			math3d.QuatFromAxisAngle(math3d.Vec3Up(), rot),
			math3d.Vec3{X: sc, Y: sc, Z: sc},
		))
		oldGrassC = append(oldGrassC, oldGrassCol)
		oldGrassM = append(oldGrassM, grassMat)
	}
	out = append(out, Batch{Label: "old-grass", Mesh: oldGrass, Transforms: oldGrassT, Colors: oldGrassC, Materials: oldGrassM})

	// ---- right: experimental assets --------------------------------------
	newTreeA := specimen{style: 0, x: 11.2, z: -1.5, rot: 0.20, scale: 1.00, shadowR: 3.0}
	newTreeB := specimen{style: 0, x: 6.5, z: -2.0, rot: 1.15, scale: 1.02, shadowR: 2.3}
	out = append(out,
		singleBatch("new-broadleaf-a", BroadleafMesh(0, seed*211+1), newTreeA, leafMat, white),
		singleBatch("new-conifer-a", ConiferMesh(0, seed*223+2), newTreeB, leafMat, white),
	)
	shadows = append(shadows, treeShadow(newTreeA.x, newTreeA.z, newTreeA.shadowR), treeShadow(newTreeB.x, newTreeB.z, newTreeB.shadowR))
	newBushA := specimen{style: 0, x: 10.6, z: 1.8, rot: 0.4, scale: 1.18, shadowR: 1.05}
	newBushB := specimen{style: 3, x: 6.2, z: 1.5, rot: 2.0, scale: 1.18, shadowR: 1.00}
	out = append(out,
		singleBatch("new-bush-a", ShrubMesh(0, seed*227+3), newBushA, leafMat, white),
		singleBatch("new-bush-b", ShrubMesh(3, seed*229+4), newBushB, leafMat, white),
	)
	shadows = append(shadows, shrubShadow(newBushA.x, newBushA.z, newBushA.shadowR), shrubShadow(newBushB.x, newBushB.z, newBushB.shadowR))

	// New grass on the right, using the same scatter shape as the left group.
	grassParts := make([][]math3d.Mat4, GrassStyleCount())
	for i := 0; i < 26; i++ {
		x := rng.Range(4.8, 13.2)
		z := rng.Range(-0.2, 4.4)
		if math.Hypot(float64(x-newBushA.x), float64(z-newBushA.z)) < 0.9 || math.Hypot(float64(x-newBushB.x), float64(z-newBushB.z)) < 0.9 {
			continue
		}
		style := i % GrassStyleCount()
		sc := rng.Range(1.05, 1.62)
		rot := rng.Range(0, 2*math.Pi)
		grassParts[style] = append(grassParts[style], math3d.TRS(
			math3d.Vec3{X: x, Z: z},
			math3d.QuatFromAxisAngle(math3d.Vec3Up(), rot),
			math3d.Vec3{X: sc, Y: sc, Z: sc},
		))
	}
	for style, transforms := range grassParts {
		if len(transforms) == 0 {
			continue
		}
		cols := make([]core.Color, len(transforms))
		mats := make([]math3d.Vec4, len(transforms))
		for i := range cols {
			cols[i] = white
			mats[i] = grassMat
		}
		out = append(out, Batch{
			Label:      "new-grass-" + string(rune('a'+style)),
			Mesh:       GrassMesh(style, seed*233+uint64(style+1)*41),
			Transforms: transforms, Colors: cols, Materials: mats,
		})
	}

	ground := Batch{
		Label: "ground", Mesh: buildGround(shadows),
		Transforms: []math3d.Mat4{identityTransform()},
		Colors:     []core.Color{white}, Materials: []math3d.Vec4{{}},
	}
	return append([]Batch{ground}, out...)
}
