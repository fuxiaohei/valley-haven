package kit

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/assets"
	"valleyhaven/internal/build"
	"valleyhaven/internal/buildmesh"
	"valleyhaven/internal/character"
	"valleyhaven/internal/items"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme"
)

// Stable 0.3.0 sample asset IDs exposed by the default theme.
const (
	valleyAxeItemID      = "item-axe-crude"
	valleyLogItemID      = "item-log"
	valleyResidentBaseID = "resident-base"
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

// ValleyBuildings exposes the 0.3.0 sample buildings (main hall, lumber camp,
// stockpile yard) through the theme's BuildingSet. Each lookup builds a fresh
// deterministic asset snapshot; no theme ID branching is involved.
func ValleyBuildings() BuildingSet {
	ids := []string{
		buildmesh.MainHallSampleID,
		buildmesh.LumberCampSampleID,
		buildmesh.StockpileSampleID,
	}
	toAsset := func(sb *buildmesh.SampleBuilding) BuildingAsset {
		out := BuildingAsset{
			ID:       sb.ID,
			Finished: sb.Finished,
			Stages:   make([]BuildingStageMesh, len(sb.StageMeshes)),
			Mounts:   make([]BuildingMount, len(sb.Mounts)),
		}
		out.Timeline = animation.StageTimeline{
			Parts:  append([]animation.StagePart(nil), sb.Timeline.Parts...),
			Moving: append([]animation.MovingPart(nil), sb.Timeline.Moving...),
		}
		for i, sm := range sb.StageMeshes {
			out.Stages[i] = BuildingStageMesh{
				Part: sm.Part, Stage: sm.Stage, Mesh: sm.Mesh, Ephemeral: sm.Ephemeral,
			}
		}
		for i, mt := range sb.Mounts {
			out.Mounts[i] = BuildingMount{ID: mt.ID, Parent: mt.Parent, Offset: mt.Offset}
		}
		return out
	}
	lookup := func(id string) (BuildingAsset, bool) {
		switch id {
		case buildmesh.MainHallSampleID:
			return toAsset(buildmesh.MainHallSample()), true
		case buildmesh.LumberCampSampleID:
			return toAsset(buildmesh.LumberCampSample()), true
		case buildmesh.StockpileSampleID:
			return toAsset(buildmesh.StockpileSample()), true
		default:
			return BuildingAsset{}, false
		}
	}
	return BuildingSet{IDs: ids, Lookup: lookup}
}

// ValleyItems exposes the 0.3.0 tool/item meshes (crude axe, raw log).
func ValleyItems() ItemSet {
	ids := []string{valleyAxeItemID, valleyLogItemID}
	lookup := func(id string) (*mesh.PropMesh, bool) {
		switch id {
		case valleyAxeItemID:
			return items.Axe(), true
		case valleyLogItemID:
			return items.Log(), true
		default:
			return nil, false
		}
	}
	return ItemSet{IDs: ids, Lookup: lookup}
}

// ValleyCharacters exposes the 0.3.0 segmented resident model with its four
// animation clips (idle, walk, carry-walk, chop) and mount points.
func ValleyCharacters() CharacterSet {
	ids := []string{valleyResidentBaseID}
	lookup := func(id string) (*character.Model, bool) {
		if id != valleyResidentBaseID {
			return nil, false
		}
		return character.DefaultModel(), true
	}
	return CharacterSet{IDs: ids, Lookup: lookup}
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
		Buildings:  ValleyBuildings(),
		Items:      ValleyItems(),
		Characters: ValleyCharacters(),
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
