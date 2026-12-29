package kit

import (
	"math"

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

// ValleyItems exposes the 0.3.0 tool/item meshes through both the legacy mesh
// lookup (Find) and the 0.3.1 asset metadata lookup (Asset). The provider
// lists the 24 frozen tools first, then the 29 frozen items (including the
// preserved item-log), both in ASSETS order.
func ValleyItems() ItemSet {
	tools := items.Tools()
	goods := items.Items()
	ids := make([]string, 0, len(tools)+len(goods))
	assets := make(map[string]ItemAsset, len(tools)+len(goods))
	for _, spec := range tools {
		asset, ok := valleyToolItemAsset(spec)
		if !ok {
			continue
		}
		ids = append(ids, spec.ID)
		assets[spec.ID] = asset
	}
	for _, spec := range goods {
		asset, ok := valleyItemAsset(spec)
		if !ok {
			continue
		}
		ids = append(ids, spec.ID)
		assets[spec.ID] = asset
	}
	lookupAsset := func(id string) (ItemAsset, bool) {
		asset, ok := assets[id]
		return asset, ok
	}
	lookupMesh := func(id string) (*mesh.PropMesh, bool) {
		a, ok := lookupAsset(id)
		if !ok {
			return nil, false
		}
		return a.Mesh, true
	}
	return ItemSet{IDs: ids, Lookup: lookupMesh, LookupAsset: lookupAsset}
}

// valleyToolUseMeta maps each frozen tool class to its use clip, tool tag and
// preset hand mount(s). The forge-tools class is split across two assets:
// the hammer sits in the right hand and the tongs in the left. The remaining
// classes use a single grip mount from ASSETS §4.3.
func valleyToolUseMeta(class items.ToolClass) (animation.ClipID, string, []character.MountID, bool) {
	switch class {
	case items.ToolClassAxe:
		return character.ClipChop, string(character.ToolAxe), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassPickaxe:
		return character.ClipMine, string(character.ToolPickaxe), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassFishingRod:
		return character.ClipFish, string(character.ToolFishingRod), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassHoe:
		return character.ClipFarmHoe, string(character.ToolHoe), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassScythe:
		return character.ClipFarmHarvest, string(character.ToolScythe), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassHammer:
		return character.ClipBuildHammer, string(character.ToolHammer), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassBlacksmithHammer:
		return character.ClipBlacksmith, string(character.ToolForgeTools), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassTongs:
		return character.ClipBlacksmith, string(character.ToolForgeTools), []character.MountID{character.MountHandLTool}, true
	case items.ToolClassShepherdStaff:
		return character.ClipPasture, string(character.ToolShepherdStaff), []character.MountID{character.MountHandRTool}, true
	case items.ToolClassHuntingBow:
		return character.ClipHuntBow, string(character.ToolHuntingBow), []character.MountID{character.MountHandLTool}, true
	case items.ToolClassMilkingBucket:
		return character.ClipMilk, string(character.ToolMilkingBucket), []character.MountID{character.MountHandLTool}, true
	case items.ToolClassShears:
		return character.ClipShear, string(character.ToolShears), []character.MountID{character.MountHandRTool}, true
	default:
		return "", "", nil, false
	}
}

// toolGripLocal is the shared hand-grip transform for every 0.3.1 tool and
// both hand mounts: the tool origin sits on the mount, handle +Y maps to
// mount +Z and working-face +X maps to mount -Y. The left hand uses the same
// rotation because the 0.3.1 clip poses mirror the arm, not the tool mesh
// (for example hunt-bow raises the left hand so the bow's +X back points at
// the target and the bucket's -Y hangs down).
func toolGripLocal() animation.Transform {
	return animation.NewTransform(
		animation.V(0, 0, 0),
		animation.V(math.Pi/2, 0, -math.Pi/2),
		animation.V(1, 1, 1),
	)
}

// valleyToolItemAsset adapts one items.ToolSpec into the theme's ItemAsset
// metadata. Name keys follow the frozen preview.asset.<asset-id> pattern.
func valleyToolItemAsset(spec items.ToolSpec) (ItemAsset, bool) {
	clip, tag, mountIDs, ok := valleyToolUseMeta(spec.Class)
	if !ok || len(mountIDs) == 0 {
		return ItemAsset{}, false
	}
	mounts := make([]ItemMount, len(mountIDs))
	for i, id := range mountIDs {
		mounts[i] = ItemMount{Mount: id, Local: toolGripLocal()}
	}
	return ItemAsset{
		ID:           spec.ID,
		NameKey:      "preview.asset." + spec.ID,
		Mesh:         spec.Build(),
		Mounts:       mounts,
		UseClip:      clip,
		ToolTag:      tag,
		IconKey:      spec.IconKey,
		PreviewGroup: "items",
	}, true
}

// valleyLogItemAsset is the metadata for the 0.3.0 raw log. Its default
// mount is the back carry point (ASSETS §4.6); the hand mount is also
// available for single-carry display. The log has no dedicated use clip.
func valleyLogItemAsset() ItemAsset {
	return ItemAsset{
		ID:      valleyLogItemID,
		NameKey: "preview.asset.item-log",
		Mesh:    items.Log(),
		Mounts: []ItemMount{
			{
				Mount: character.MountBackCarry,
				Local: animation.NewTransform(
					animation.V(0, -0.105, -0.06),
					animation.V(0, 0, 0),
					animation.V(1, 1, 1),
				),
			},
			{
				Mount: character.MountHandRTool,
				Local: animation.NewTransform(
					animation.V(0, -0.105, 0),
					animation.V(0, 0, 0),
					animation.V(1, 1, 1),
				),
			},
		},
		IconKey:      "icon-item-log",
		PreviewGroup: "items",
	}
}

// valleyItemUseClip maps the frozen item IDs to their use clip. Berries,
// mushrooms, fish, vegetables, fruit, grapes, bread, meals, honey, eggs,
// milk, meat, ale and wine use the shared eat action; herbs heal and flour
// feeds the bake action. All other items have no dedicated use clip and are
// displayed with idle/carry-walk by the future items preview.
func valleyItemUseClip(id string) animation.ClipID {
	switch id {
	case "item-berries", "item-mushroom", "item-fish", "item-vegetable",
		"item-fruit", "item-grapes", "item-bread", "item-meal", "item-honey",
		"item-egg", "item-milk", "item-meat", "item-ale", "item-wine":
		return character.ClipEat
	case "item-herb":
		return character.ClipHeal
	case "item-flour":
		return character.ClipBake
	default:
		return ""
	}
}

// valleyItemBackDefault reports whether the frozen item table makes the back
// carry mount the default choice. item-meal is the only hand-only item.
func valleyItemBackDefault(id string) bool {
	switch id {
	case "item-log", "item-lime", "item-charcoal", "item-game":
		return true
	default:
		return false
	}
}

// Carry sizes are visual proportions, independent of the ground meshes.
// Bundles stay close to their physical size. Small food needs enough area
// above the palm for its silhouette to survive the gameplay camera.
func valleyCarryScale(id string) float32 {
	switch id {
	case "item-egg":
		return 1.8
	case "item-mushroom":
		return 1.65
	case "item-fruit", "item-berries":
		return 1.55
	case "item-grapes", "item-brick", "item-stone":
		return 1.35
	case "item-honey", "item-herb":
		return 1.25
	case "item-bread", "item-vegetable", "item-wheat", "item-stick":
		return 1.16
	case "item-milk", "item-ale", "item-fish", "item-meat":
		return 1.1
	case "item-lime", "item-flour", "item-game":
		return .9
	default:
		return 1
	}
}

func valleyItemHandLocal(spec items.ItemSpec) animation.Transform {
	scale := valleyCarryScale(spec.ID)
	// Rest food on the palm. Keep taller vessels gripped at the middle
	// and suspended loads at the neck, with clearance from the thigh.
	x, y, z := float32(.039), float32(.1), float32(.054)
	switch spec.ID {
	case "item-lime", "item-charcoal", "item-flour":
		x, y, z = .078, -.79*spec.Height*scale, .13
	case "item-milk", "item-wine", "item-ale", "item-honey":
		y, z = -.46*spec.Height*scale, .121
	case "item-meal":
		y, z = .162, .11
	case "item-game":
		x, y, z = .07, -.164, .132
	case "item-wheat":
		x, y, z = .051, .095, .055
	case "item-herb":
		x, y, z = .035, .044, .043
	case "item-stick":
		x, y, z = .04, -.033, .075
	case "item-brick", "item-stone", "item-leather":
		x, y, z = .06, -.028, .104
	case "item-plank", "item-clothes", "item-cloth", "item-wool":
		x, y, z = .06, -.028, .116
	case "item-grapes", "item-vegetable":
		y, z = .058, .075
	}
	return animation.NewTransform(animation.V(x, y, z), animation.V(0, 0, 0), animation.V(scale, scale, scale))
}

// Centre the load on the torso. The contact depth follows the thickness
// of the bundle, so thin sprigs stay close and a sack clears the tunic.
func valleyItemBackLocal(spec items.ItemSpec) animation.Transform {
	scale := valleyCarryScale(spec.ID)
	y, depth := float32(-.035), float32(.08)
	switch spec.ID {
	case "item-wool", "item-lime", "item-flour", "item-charcoal":
		depth = .15
	case "item-game", "item-fish", "item-clothes", "item-cloth":
		depth = .112
	case "item-vegetable", "item-ale", "item-milk", "item-plank":
		depth = .095
	case "item-herb", "item-stick":
		depth = .028
	case "item-egg", "item-grapes", "item-brick":
		depth = .046
	}
	if spec.Origin == items.ItemOriginBottom {
		y -= spec.Height * scale * .5
	}
	return animation.NewTransform(animation.V(0, y, -depth*scale), animation.V(0, 0, 0), animation.V(scale, scale, scale))
}

// valleyItemAsset adapts a frozen item spec into theme metadata: name key,
// mesh, hand/back mounts with local carry transforms, use clip, empty tool
// tag, icon key and the items preview group. The legacy log keeps its 0.3.0
// mesh and mount transforms.
func valleyItemAsset(spec items.ItemSpec) (ItemAsset, bool) {
	if spec.ID == valleyLogItemID {
		return valleyLogItemAsset(), true
	}
	hand := ItemMount{Mount: character.MountHandRTool, Local: valleyItemHandLocal(spec)}
	back := ItemMount{Mount: character.MountBackCarry, Local: valleyItemBackLocal(spec)}
	mounts := make([]ItemMount, 0, 2)
	if valleyItemBackDefault(spec.ID) {
		mounts = append(mounts, back, hand)
	} else {
		mounts = append(mounts, hand)
		if spec.ID != "item-meal" {
			mounts = append(mounts, back)
		}
	}
	return ItemAsset{
		ID:           spec.ID,
		NameKey:      "preview.asset." + spec.ID,
		Mesh:         spec.Build(),
		Mounts:       mounts,
		UseClip:      valleyItemUseClip(spec.ID),
		IconKey:      spec.IconKey,
		PreviewGroup: "items",
	}, true
}

// ValleyCharacters exposes the 0.3.0 resident-base model, the 20 frozen 0.3.1
// resident variants in ASSETS §4.2 order, then the six 0.3.1
// livestock rigs (dairy, beef, sheep, pig, hen, rooster) in ASSETS §4.4 order. Residents
// carry 28 clips and three mounts; livestock use their own five-clip tables
// and no mounts. Horse, donkey and sheepdog remain reserved for later.
func ValleyCharacters() CharacterSet {
	variants := character.ResidentVariants()
	livestock := character.Livestock()
	ids := make([]string, 0, 1+len(variants)+len(livestock))
	ids = append(ids, valleyResidentBaseID)
	byID := make(map[string]*character.Model, len(variants)+len(livestock))
	for _, m := range variants {
		ids = append(ids, m.ID)
		byID[m.ID] = m
	}
	for _, m := range livestock {
		ids = append(ids, m.ID)
		byID[m.ID] = m
	}
	lookup := func(id string) (*character.Model, bool) {
		if id == valleyResidentBaseID {
			return character.DefaultModel(), true
		}
		m, ok := byID[id]
		return m, ok
	}
	return CharacterSet{IDs: ids, Lookup: lookup}
}

// ValleyBundle returns a fresh default-theme bundle. It is a function rather
// than a shared package variable so callers own their snapshot.
func ValleyBundle() Bundle {
	natural := ValleyNatural()
	b := Bundle{
		ID:         theme.Valley,
		NameKey:    "theme.valley",
		Palette:    theme.ValleyPalette(),
		Natural:    natural,
		Structures: ValleyStructures(),
		Buildings:  ValleyBuildings(),
		Items:      ValleyItems(),
		Characters: ValleyCharacters(),
		Nodes:      ValleyNodes(natural),
		Stockpiles: ValleyStockpiles(),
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
