package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	oldassets "valleyhaven/internal/assets"
	"valleyhaven/internal/mesh"
)

// Representative spring palette entries from mapgen (sRGB -> linear instance
// color bytes), matching how the valley tints its own props. Shared by every
// side-by-side comparison scene so the old side always carries the in-game
// look and the new side keeps its authored vertex colours.
func oldBroadleafColor() core.Color {
	return mesh.LinearInstanceColor([3]float32{0x5d / 255.0, 0x82 / 255.0, 0x40 / 255.0})
}

func oldConiferColor() core.Color {
	return mesh.LinearInstanceColor([3]float32{0x2f / 255.0, 0x58 / 255.0, 0x46 / 255.0})
}

func oldBushColor() core.Color {
	return mesh.LinearInstanceColor([3]float32{0x55 / 255.0, 0x7a / 255.0, 0x3d / 255.0})
}

func oldGrassColor() core.Color {
	return mesh.LinearInstanceColor([3]float32{0x84 / 255.0, 0x9e / 255.0, 0x52 / 255.0})
}

// scatterComparedGrass scatters identical local positions for the old and new
// sides of a comparison scene. Old uses the single in-game tuft mesh with its
// mapgen spring tint; new distributes the four experimental grass styles.
func scatterComparedGrass(rng *mesh.Rand, count int, centerX, x0, x1, z0, z1 float32,
	avoid func(x, z float32) bool, old bool, batches *[]Batch, seed uint64, oldScaleMul float32) {
	white := core.Color(0xffffffff)
	grassMat := math3d.Vec4{Y: 1}
	if !old {
		parts := make([][]math3d.Mat4, GrassStyleCount())
		for i := 0; i < count; i++ {
			lx := rng.Range(x0, x1)
			z := rng.Range(z0, z1)
			if avoid != nil && avoid(lx, z) {
				continue
			}
			// Keep the same RNG consumption as the old-side loop.
			style := int(rng.Range(0, float32(GrassStyleCount())))
			if style < 0 {
				style = 0
			}
			if style >= GrassStyleCount() {
				style = GrassStyleCount() - 1
			}
			sc := rng.Range(0.75, 1.35)
			rot := rng.Range(0, 2*math.Pi)
			parts[style] = append(parts[style], math3d.TRS(
				math3d.Vec3{X: centerX + lx, Z: z},
				math3d.QuatFromAxisAngle(math3d.Vec3Up(), rot),
				math3d.Vec3{X: sc, Y: sc, Z: sc},
			))
		}
		for style, transforms := range parts {
			if len(transforms) == 0 {
				continue
			}
			colors := make([]core.Color, len(transforms))
			materials := make([]math3d.Vec4, len(transforms))
			for i := range colors {
				colors[i] = white
				materials[i] = grassMat
			}
			*batches = append(*batches, Batch{
				Label:      "new-grass-" + string(rune('a'+style)),
				Mesh:       GrassMesh(style, seed+uint64(style+1)*131),
				Transforms: transforms, Colors: colors, Materials: materials,
			})
		}
		return
	}
	oldGrass := oldassets.GrassTuftMesh()
	col := oldGrassColor()
	var transforms []math3d.Mat4
	var colors []core.Color
	var materials []math3d.Vec4
	for i := 0; i < count; i++ {
		lx := rng.Range(x0, x1)
		z := rng.Range(z0, z1)
		if avoid != nil && avoid(lx, z) {
			continue
		}
		styleDraw := rng.Range(0, float32(GrassStyleCount()))
		_ = styleDraw
		sc := rng.Range(0.75, 1.35) * oldScaleMul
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
			Label: "old-grass", Mesh: oldGrass,
			Transforms: transforms, Colors: colors, Materials: materials,
		})
	}
}

// pairedGroundBatch builds the shared ground pad from both sides' shadows.
func pairedGroundBatch(shadows []shadowSpec) Batch {
	return Batch{
		Label: "ground", Mesh: buildGround(shadows),
		Transforms: []math3d.Mat4{identityTransform()},
		Colors:     []core.Color{core.Color(0xffffffff)}, Materials: []math3d.Vec4{{}},
	}
}
