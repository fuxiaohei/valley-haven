package kit

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/assets"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme"
)

// ValleyNatural assembles the 0.2.5 natural mesh surface from internal/assets.
func ValleyNatural() NaturalSet {
	crowns := assets.BroadleafCrownExtents()
	out := NaturalSet{
		Broadleaf:       assets.BroadleafVariants(),
		BroadleafDetail: assets.BroadleafDetailedVariants(),
		BroadleafFar:    assets.BroadleafFarVariants(),
		Conifer:         assets.ConiferVariants(),
		ConiferDetail:   assets.ConiferDetailedVariants(),
		ConiferFar:      assets.ConiferFarVariants(),
		Bush:            assets.BushVariants(),
		BushDetail:      assets.BushDetailedVariants(),
		Rock:            assets.RockVariants(),
		RockDetail:      assets.RockDetailedVariants(),
		Grass:           assets.GrassTuftMesh(),
		GrassDetail:     assets.GrassTuftDetailedMesh(),
		Flower:          assets.FlowerMesh(),
		FlowerDetail:    assets.FlowerDetailedMesh(),
		Stalk:           assets.StalkMesh(),
		Crowns:          make([]CrownExtent, len(crowns)),
	}
	for i, c := range crowns {
		out.Crowns[i] = CrownExtent{Top: c.Top, Radius: c.Radius}
	}
	return out
}

// ValleyStructures wraps the production building generators. The default
// YardStyle stays inside this provider; render calls it through the Bundle.
func ValleyStructures() StructureSet {
	return ValleyStructuresForStyle(buildmesh.DefaultYardStyle())
}

// ValleyStructuresForStyle exposes the review-only 0.1.8 style switch as an
// explicit provider instead of a global renderer setting.
func ValleyStructuresForStyle(style buildmesh.YardStyle) StructureSet {
	return StructureSet{
		AppendYard: func(dst *mesh.PropMesh, st *build.Structure, heightAt func(float32, float32) float32, detail bool) {
			buildmesh.AppendYardStyled(dst, st, heightAt, detail, style)
		},
		FenceMesh: func(poly [][2]float32, heightAt func(float32, float32) float32, detail bool) *mesh.PropMesh {
			return buildmesh.FenceMeshStyled(poly, heightAt, detail, style.Fence)
		},
		FencePosts: func(poly [][2]float32, heightAt func(float32, float32) float32, detail bool, gates ...build.YardGateInfo) []math3d.Vec3 {
			return buildmesh.FencePostPositionsStyled(poly, heightAt, detail, style.Fence, gates...)
		},
		Wheat: buildmesh.WheatVariants,
	}
}

// ValleyBundle returns a fresh default-theme bundle. It is a function rather
// than a shared package variable so callers own their snapshot.
func ValleyBundle() Bundle {
	b := Bundle{
		ID:         theme.Valley,
		NameKey:    "theme.valley",
		Palette:    theme.ValleyPalette(),
		Natural:    ValleyNatural(),
		Structures: ValleyStructures(),
		Materials: MaterialProfile{
			ID: "valley", Version: 1,
			TerrainWGSL: TerrainWGSL,
			PropsWGSL:   PropsWGSL,
			WaterWGSL:   WaterWGSL,
			PostWGSL:    PostWGSL,
		},
		UI: theme.ValleyUISkin(),
	}
	return b
}
