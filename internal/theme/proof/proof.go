// Package proof is the development-only theme that proves the theme contract.
// It deliberately reuses valley's asset providers and overrides a small,
// inspectable slice: the spring palette, one broadleaf variety, the UI accent
// and (through the material profile) one surface material. It is not a
// proposed production art direction.
package proof

import (
	"math"

	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/kit"
)

// Bundle returns the proof theme. Every slot is explicit: the starting point
// is the complete valley bundle, then the named overrides below are applied.
func Bundle() kit.Bundle {
	b := kit.ValleyBundle()
	b.ID = theme.Proof
	b.NameKey = "theme.proof"

	// Palette proof: a cool blue-grey meadow and grass tufts in every season,
	// so the round-trip and screenshot evidence are visible at any start
	// season. Keeping the five tuft slots makes the RNG draw sequence
	// identical to valley.
	blueTufts := []uint32{0x5e82a0, 0x678ca8, 0x527691, 0x6f96b0, 0x5b809a}
	for season := 1; season <= 6; season++ {
		g := b.Palette.Ground[season]
		g.Dry = [3]float32{0.48, 0.62, 0.68}
		g.Light = [3]float32{0.44, 0.59, 0.66}
		g.Mid = [3]float32{0.39, 0.54, 0.62}
		g.Lush = [3]float32{0.34, 0.49, 0.57}
		g.Deep = [3]float32{0.28, 0.43, 0.52}
		b.Palette.Ground[season] = g
		b.Palette.GrassTufts[season] = append([]uint32(nil), blueTufts...)
	}

	// Foliage proof: every broadleaf class (including pink spring blossoms
	// and warm autumn leaves) is displayed in cool blues/cyans. Falling leaves
	// and ambient-life sources must still follow the generation class.
	blueLeaf := func(source []uint32, cool uint32) []uint32 {
		if len(source) == 0 {
			return nil
		}
		return []uint32{cool, cool}
	}
	for i := range b.Palette.Foliage {
		f := b.Palette.Foliage[i]
		f.Green = blueLeaf(f.Green, 0x3d7f9a)
		f.Blossom = blueLeaf(f.Blossom, 0x274c9c)
		f.Chartreuse = blueLeaf(f.Chartreuse, 0x55b3c9)
		f.Gold = blueLeaf(f.Gold, 0x2f6f8f)
		f.Rust = blueLeaf(f.Rust, 0x1f4a7a)
		f.Sage = blueLeaf(f.Sage, 0x8bb7c9)
		f.Straw = blueLeaf(f.Straw, 0xb7d2df)
		f.FadedRust = blueLeaf(f.FadedRust, 0x4a7fa6)
		f.Snow = blueLeaf(f.Snow, 0xdff3ff)
		f.Copper = blueLeaf(f.Copper, 0x526f9f)
		b.Palette.Foliage[i] = f
		if len(b.Palette.Conifers[i]) > 0 {
			b.Palette.Conifers[i] = []uint32{0x244e68, 0x2b5e7a}
		}
	}

	// Asset proof: redraw the first broadleaf variety by widening its crown
	// and reporting the matching measured extent to the rest of render.
	broadleaf := clonePropMesh(b.Natural.Broadleaf[0])
	broadleafDetail := clonePropMesh(b.Natural.BroadleafDetail[0])
	broadleafFar := clonePropMesh(b.Natural.BroadleafFar[0])
	for _, m := range []*mesh.PropMesh{broadleaf, broadleafDetail, broadleafFar} {
		for i := range m.Vertices {
			m.Vertices[i].Pos.X *= 1.34
			m.Vertices[i].Pos.Z *= 1.26
		}
	}
	b.Natural.Broadleaf[0] = broadleaf
	b.Natural.BroadleafDetail[0] = broadleafDetail
	b.Natural.BroadleafFar[0] = broadleafFar
	b.Natural.Crowns[0] = crownExtent(broadleaf)

	// The title preview diorama gets the same cool proof palette so a theme
	// switch refreshes both the live valley and the isolated preview.
	for i := range b.Palette.Preview {
		v := b.Palette.Preview[i]
		v.BroadleafA, v.BroadleafB = 0x274c9c, 0x2f6f8f
		v.Conifer, v.Bush, v.Grass = 0x244e68, 0x3d7f9a, 0x5e82a0
		v.GroundA, v.GroundB, v.GroundC, v.Dirt = 0x4b6f83, 0x5a7f91, 0x3f6175, 0x6d6348
		b.Palette.Preview[i] = v
	}

	b.UI.Accent = 0x7c5cc4
	b.Materials.ID = "proof"
	b.Materials.Version = 1
	// Material proof: the shared props recipe is unchanged except for the
	// window glass sheen, which becomes a violet specular. This is the
	// explicit material-provider seam, not a palette tint.
	b.Materials.PropsPatches = []kit.SourcePatch{{
		Old: "lit += vec3<f32>(0.040,0.036,0.030) * glint;",
		New: "lit += vec3<f32>(0.095,0.048,0.150) * glint;",
	}}
	return b
}

func clonePropMesh(m *mesh.PropMesh) *mesh.PropMesh {
	out := &mesh.PropMesh{
		Vertices: append([]mesh.PropVertex(nil), m.Vertices...),
		Indices:  append([]uint32(nil), m.Indices...),
	}
	return out
}

func crownExtent(m *mesh.PropMesh) kit.CrownExtent {
	var c kit.CrownExtent
	for _, v := range m.Vertices {
		if v.Pos.Y > c.Top {
			c.Top = v.Pos.Y
		}
		r := float32(math.Hypot(float64(v.Pos.X), float64(v.Pos.Z)))
		if r > c.Radius {
			c.Radius = r
		}
	}
	return c
}
