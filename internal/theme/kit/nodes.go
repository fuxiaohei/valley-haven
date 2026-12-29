package kit

import (
	"math"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/items"
	"valleyhaven/internal/mesh"
)

// Resource-node state anchors. The shared stage timeline runs the initial
// growth (0→0.42, harvestable at the "full" anchor), the harvest fade
// (0.42→0.58, "depleted") and regrowth (0.58→1, reaching a full tree again).
// "grow" and "regrow" sample the directional growth intervals at fixed
// representative progress values; "full" is also reproduced at progress 1
// after regrowth. These floats are the only progress values the preview
// runtime needs to reproduce every state deterministically.
const (
	nodeAnchorGrow     float32 = .20
	nodeAnchorFull     float32 = .42
	nodeAnchorDepleted float32 = .58
	nodeAnchorRegrow   float32 = .86
)

// Resource-node stage labels. Each part is labelled with the state it belongs
// to so the preview can describe its visible layers without reading meshes.
const (
	nodeGrowStage     animation.StageID = "grow"
	nodeFullStage     animation.StageID = "full"
	nodeDepletedStage animation.StageID = "depleted"
	nodeRegrowStage   animation.StageID = "regrow"
)

// Resource-node part IDs. Stable IDs let the shared idle clips target the
// organic parts (mushroom caps, herbs, bobber, bees) without per-frame code.
const (
	nodePartSapling        animation.PartID = "sapling"
	nodePartYoung          animation.PartID = "young"
	nodePartAdult          animation.PartID = "adult"
	nodePartStump          animation.PartID = "stump"
	nodePartStumpGround    animation.PartID = "stump-ground"
	nodePartYoungRegrow    animation.PartID = "young-regrow"
	nodePartAdultRegrow    animation.PartID = "adult-regrow"
	nodePartBush           animation.PartID = "bush"
	nodePartBerriesGrow    animation.PartID = "berries-grow"
	nodePartBerriesRegrow  animation.PartID = "berries-regrow"
	nodePartGrass          animation.PartID = "grass"
	nodePartHabitat        animation.PartID = "habitat"
	nodePartCapsGrow       animation.PartID = "caps-grow"
	nodePartCapsRegrow     animation.PartID = "caps-regrow"
	nodePartHerbsGrow      animation.PartID = "herbs-grow"
	nodePartHerbsRegrow    animation.PartID = "herbs-regrow"
	nodePartBank           animation.PartID = "bank"
	nodePartLineGrow       animation.PartID = "line-grow"
	nodePartLineRegrow     animation.PartID = "line-regrow"
	nodePartBobberGrow     animation.PartID = "bobber-grow"
	nodePartBobberRegrow   animation.PartID = "bobber-regrow"
	nodePartBranchesGrow   animation.PartID = "branches-grow"
	nodePartBranchesRegrow animation.PartID = "branches-regrow"
	nodePartResidue        animation.PartID = "residue"
	nodePartRockGrow       animation.PartID = "rock-grow"
	nodePartRockRegrow     animation.PartID = "rock-regrow"
	nodePartGravelGrow     animation.PartID = "gravel-grow"
	nodePartGravelRegrow   animation.PartID = "gravel-regrow"
	nodePartHive           animation.PartID = "hive"
	nodePartBeesGrow       animation.PartID = "bees-grow"
	nodePartBeesRegrow     animation.PartID = "bees-regrow"
)

func nodeStateAnchors() []StateAnchor {
	return []StateAnchor{
		{State: "grow", Progress: nodeAnchorGrow},
		{State: "full", Progress: nodeAnchorFull},
		{State: "depleted", Progress: nodeAnchorDepleted},
		{State: "regrow", Progress: nodeAnchorRegrow},
	}
}

// nodeStage is the build-time pair of one stage mesh and its timeline window.
// From/To carry the growth/regrowth scale (or the rock's ground offset) so a
// single reused Natural mesh can serve several stages without copying.
type nodeStage struct {
	part       animation.PartID
	stage      animation.StageID
	mesh       *mesh.PropMesh
	surface    StateSurface
	start, end float32
	fadeIn     float32
	fadeOut    float32
	from, to   animation.Transform
}

func nodeIdentity() animation.Transform { return animation.IdentityTransform() }

func nodeScale(s float32) animation.Transform {
	return animation.Transform{Scale: animation.V(s, s, s)}
}

func nodeDurations(grow, depleted, regrow float32) []StateDuration {
	return []StateDuration{
		{State: "grow", Seconds: grow},
		{State: "depleted", Seconds: depleted},
		{State: "regrow", Seconds: regrow},
	}
}

func nodeStageAsset(id string, durations []StateDuration, stages ...nodeStage) StateAsset {
	a := StateAsset{
		ID:           id,
		NameKey:      "preview.asset." + id,
		PreviewGroup: "resources",
		Anchors:      nodeStateAnchors(),
		Durations:    durations,
	}
	for _, s := range stages {
		a.Parts = append(a.Parts, StateStageMesh{Part: s.part, Stage: s.stage, Mesh: s.mesh, Surface: s.surface})
		a.Timeline.Parts = append(a.Timeline.Parts, animation.StagePart{
			Part: s.part, Stage: s.stage, Start: s.start, End: s.end,
			From: s.from, To: s.to, FadeIn: s.fadeIn, FadeOut: s.fadeOut,
		})
	}
	return a
}

// nodeNaturalMesh picks a stable natural variant and falls back to the first
// available mesh for a custom theme with a shorter list. A nil result is
// caught by Bundle validation with the asset and part context.
func nodeNaturalMesh(list []*mesh.PropMesh, index int) *mesh.PropMesh {
	if len(list) == 0 {
		return nil
	}
	if index >= len(list) {
		index = 0
	}
	return list[index]
}

func nodeIdle(duration float32, tracks ...animation.Track) *animation.Clip {
	return &animation.Clip{ID: "idle", Duration: duration, Loop: true, Tracks: tracks}
}

// nodeBreathTrack is a small symmetric scale pulse around the part origin.
func nodeBreathTrack(part animation.PartID, duration, amplitude float32) animation.Track {
	return animation.Track{Part: part, Keys: []animation.Keyframe{
		{Time: 0, Transform: nodeScale(1)},
		{Time: duration / 2, Transform: nodeScale(1 + amplitude)},
		{Time: duration, Transform: nodeScale(1)},
	}}
}

// nodeSwayTrack leans along X (the shared wind axis) around Z.
func nodeSwayTrack(part animation.PartID, duration, amplitude float32) animation.Track {
	key := func(t, rot float32) animation.Keyframe {
		return animation.Keyframe{Time: t, Transform: animation.Transform{
			Rot: animation.V(0, 0, rot), Scale: animation.V(1, 1, 1),
		}}
	}
	return animation.Track{Part: part, Keys: []animation.Keyframe{
		key(0, 0), key(duration*.25, amplitude), key(duration*.5, 0),
		key(duration*.75, -amplitude), key(duration, 0),
	}}
}

// nodeBobTrack is the fishing float bob, tilt and recover loop.
func nodeBobTrack(part animation.PartID, duration float32) animation.Track {
	key := func(t, y, tilt float32) animation.Keyframe {
		return animation.Keyframe{Time: t, Transform: animation.Transform{
			Pos: animation.V(0, y, 0), Rot: animation.V(0, 0, tilt), Scale: animation.V(1, 1, 1),
		}}
	}
	return animation.Track{Part: part, Keys: []animation.Keyframe{
		key(0, 0, .10), key(duration*.25, -.018, -.06), key(duration*.5, .010, .12),
		key(duration*.75, -.022, -.04), key(duration, 0, .10),
	}}
}

// nodeOrbitTrack circles a part around the hive's vertical axis once per
// duration with a small vertical bob. The final key is a full turn so the
// loop is seamless.
func nodeOrbitTrack(part animation.PartID, duration float32) animation.Track {
	key := func(t, turn, y float32) animation.Keyframe {
		return animation.Keyframe{Time: t, Transform: animation.Transform{
			Pos: animation.V(0, y, 0), Rot: animation.V(0, turn*2*math.Pi, 0), Scale: animation.V(1, 1, 1),
		}}
	}
	return animation.Track{Part: part, Keys: []animation.Keyframe{
		key(0, 0, 0), key(duration*.25, .25, .015), key(duration*.5, .5, 0),
		key(duration*.75, .75, .015), key(duration, 1, 0),
	}}
}

// valleyPreyAsset embeds one prey actor in a habitat StateAsset. The actor's
// idle/startle/run clips keep their own time source; the node timeline only
// fades the actor over full (0→.54) and regrow (.64→1) while the grass and
// habitat parts stay visible in the depleted state.
func valleyPreyAsset(model *character.Model, grass *mesh.PropMesh, grassScale float32, habitat *mesh.PropMesh) StateAsset {
	if model == nil {
		return StateAsset{}
	}
	a := nodeStageAsset(model.ID, []StateDuration{
		{State: "depleted", Seconds: .4},
		{State: "regrow", Seconds: 1.6},
	},
		nodeStage{part: nodePartGrass, stage: nodeFullStage, mesh: grass, surface: StateSurfaceGrass,
			start: 0, end: 1, from: nodeScale(grassScale), to: nodeScale(grassScale)},
		nodeStage{part: nodePartHabitat, stage: nodeFullStage, mesh: habitat,
			start: 0, end: 1, from: nodeIdentity(), to: nodeIdentity()},
	)
	a.Anchors = []StateAnchor{
		{State: "full", Progress: nodeAnchorFull},
		{State: "depleted", Progress: nodeAnchorDepleted},
		{State: "regrow", Progress: nodeAnchorRegrow},
	}
	a.Actor = &StateActor{
		Model:     model,
		ClipOrder: append([]animation.ClipID(nil), model.ClipOrder...),
		Visible: []ActorWindow{
			{Start: 0, End: .54, FadeOut: .12},
			{Start: .64, End: 1, FadeIn: .22},
		},
	}
	return a
}

// ValleyNodes returns the eight resource-node StateAssets in ASSETS §4.7
// order followed by the three prey habitat StateAssets (rabbit, deer, boar).
// Full trees, bushes, rocks and grass are the theme's existing Natural meshes
// with timeline scale/offset transforms; only the new state pieces come from
// internal/items. Tree and berry-bush wind sway stays in the shared shader
// wind field, so those assets have no artificial idle clip. Prey habitats
// embed a character.Prey actor; their idle/startle/run clips are sampled from
// the actor's own time source.
func ValleyNodes(n NaturalSet) StateSet {
	treeFar := nodeNaturalMesh(n.BroadleafFar, 3)
	treeAdult := nodeNaturalMesh(n.Broadleaf, 3)
	bush := nodeNaturalMesh(n.Bush, 0)
	rock := nodeNaturalMesh(n.Rock, 0)
	grass := n.Grass

	berries := items.BerryClusters()
	mushrooms := items.Mushrooms()
	herbs := items.Herbs()
	line := items.FishingLine()
	bobber := items.FishingBobber()
	branches := items.FallenBranches()
	gravel := items.RubbleGravel()
	bees := items.BeeSwarm()

	tree := nodeStageAsset("resource-tree-broadleaf", nodeDurations(4.0, .4, 8.0),
		nodeStage{part: nodePartSapling, stage: nodeGrowStage, mesh: treeFar, surface: StateSurfaceLeaf,
			start: .02, end: .28, fadeIn: .06, fadeOut: .10, from: nodeScale(.16), to: nodeScale(.22)},
		nodeStage{part: nodePartYoung, stage: nodeGrowStage, mesh: treeFar, surface: StateSurfaceLeaf,
			start: .12, end: .40, fadeIn: .10, fadeOut: .12, from: nodeScale(.34), to: nodeScale(.46)},
		nodeStage{part: nodePartAdult, stage: nodeFullStage, mesh: treeAdult, surface: StateSurfaceLeaf,
			start: .30, end: .54, fadeIn: .10, fadeOut: .10, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartStump, stage: nodeDepletedStage, mesh: items.TreeStump(),
			start: .48, end: .84, fadeIn: .08, fadeOut: .10, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartStumpGround, stage: nodeDepletedStage, mesh: items.TreeStumpGround(),
			start: .48, end: .88, fadeIn: .08, fadeOut: .08, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartYoungRegrow, stage: nodeRegrowStage, mesh: treeFar, surface: StateSurfaceLeaf,
			start: .62, end: .92, fadeIn: .10, fadeOut: .10, from: nodeScale(.38), to: nodeScale(.52)},
		nodeStage{part: nodePartAdultRegrow, stage: nodeRegrowStage, mesh: treeAdult, surface: StateSurfaceLeaf,
			start: .80, end: 1, fadeIn: .14, from: nodeScale(.90), to: nodeScale(1)},
	)
	berryBush := nodeStageAsset("resource-berry-bush", nodeDurations(2.0, .3, 4.0),
		nodeStage{part: nodePartBush, stage: nodeFullStage, mesh: bush, surface: StateSurfaceBush,
			start: 0, end: 1, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartBerriesGrow, stage: nodeGrowStage, mesh: berries,
			start: .10, end: .54, fadeIn: .20, fadeOut: .10, from: nodeScale(.85), to: nodeScale(1)},
		nodeStage{part: nodePartBerriesRegrow, stage: nodeRegrowStage, mesh: berries,
			start: .62, end: 1, fadeIn: .12, from: nodeScale(.55), to: nodeScale(1)},
	)
	mushroomPatch := nodeStageAsset("resource-mushroom-patch", nodeDurations(1.6, .3, 3.0),
		nodeStage{part: nodePartGrass, stage: nodeFullStage, mesh: grass, surface: StateSurfaceGrass,
			start: 0, end: 1, from: nodeScale(.85), to: nodeScale(.85)},
		nodeStage{part: nodePartCapsGrow, stage: nodeGrowStage, mesh: mushrooms,
			start: .08, end: .54, fadeIn: .20, fadeOut: .10, from: nodeScale(.70), to: nodeScale(1)},
		nodeStage{part: nodePartCapsRegrow, stage: nodeRegrowStage, mesh: mushrooms,
			start: .62, end: 1, fadeIn: .12, from: nodeScale(.50), to: nodeScale(1)},
	)
	mushroomPatch.Idle = nodeIdle(1.6,
		nodeBreathTrack(nodePartCapsGrow, 1.6, .04),
		nodeBreathTrack(nodePartCapsRegrow, 1.6, .04),
	)
	herbPatch := nodeStageAsset("resource-herb-patch", nodeDurations(1.8, .3, 3.2),
		nodeStage{part: nodePartHerbsGrow, stage: nodeGrowStage, mesh: herbs,
			start: .08, end: .54, fadeIn: .16, fadeOut: .10, from: nodeScale(.72), to: nodeScale(1)},
		nodeStage{part: nodePartHerbsRegrow, stage: nodeRegrowStage, mesh: herbs,
			start: .62, end: 1, fadeIn: .12, from: nodeScale(.55), to: nodeScale(1)},
	)
	herbPatch.Idle = nodeIdle(1.8,
		nodeSwayTrack(nodePartHerbsGrow, 1.8, .05),
		nodeSwayTrack(nodePartHerbsRegrow, 1.8, .05),
	)
	fishingSpot := nodeStageAsset("resource-fishing-spot", nodeDurations(1.2, .3, 2.4),
		nodeStage{part: nodePartBank, stage: nodeFullStage, mesh: items.FishingBank(),
			start: 0, end: 1, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartLineGrow, stage: nodeGrowStage, mesh: line,
			start: .12, end: .54, fadeIn: .20, fadeOut: .10, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartBobberGrow, stage: nodeGrowStage, mesh: bobber,
			start: .12, end: .54, fadeIn: .20, fadeOut: .10, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartLineRegrow, stage: nodeRegrowStage, mesh: line,
			start: .62, end: 1, fadeIn: .14, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartBobberRegrow, stage: nodeRegrowStage, mesh: bobber,
			start: .62, end: 1, fadeIn: .14, from: nodeScale(.70), to: nodeScale(1)},
	)
	fishingSpot.Idle = nodeIdle(2.4,
		nodeBobTrack(nodePartBobberGrow, 2.4),
		nodeBobTrack(nodePartBobberRegrow, 2.4),
	)
	groundBranches := nodeStageAsset("resource-ground-branches", nodeDurations(.8, .2, 1.6),
		nodeStage{part: nodePartBranchesGrow, stage: nodeGrowStage, mesh: branches,
			start: .04, end: .54, fadeIn: .14, fadeOut: .12, from: nodeScale(.60), to: nodeScale(1)},
		nodeStage{part: nodePartBranchesRegrow, stage: nodeRegrowStage, mesh: branches,
			start: .60, end: 1, fadeIn: .12, from: nodeScale(.55), to: nodeScale(1)},
	)
	rockTransform := animation.Transform{Pos: animation.V(0, .18, 0), Scale: animation.V(.55, .55, .55)}
	rubblePile := nodeStageAsset("resource-rubble-pile", nodeDurations(1.0, .3, 2.0),
		nodeStage{part: nodePartResidue, stage: nodeDepletedStage, mesh: gravel,
			start: 0, end: 1, from: nodeScale(.55), to: nodeScale(.55)},
		nodeStage{part: nodePartRockGrow, stage: nodeGrowStage, mesh: rock, surface: StateSurfaceRock,
			start: .12, end: .54, fadeIn: .20, fadeOut: .10, from: rockTransform, to: rockTransform},
		nodeStage{part: nodePartGravelGrow, stage: nodeGrowStage, mesh: gravel,
			start: .12, end: .54, fadeIn: .20, fadeOut: .10, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartRockRegrow, stage: nodeRegrowStage, mesh: rock, surface: StateSurfaceRock,
			start: .62, end: 1, fadeIn: .12, from: rockTransform, to: rockTransform},
		nodeStage{part: nodePartGravelRegrow, stage: nodeRegrowStage, mesh: gravel,
			start: .62, end: 1, fadeIn: .12, from: nodeIdentity(), to: nodeIdentity()},
	)
	beehive := nodeStageAsset("resource-beehive", nodeDurations(2.0, .3, 4.0),
		nodeStage{part: nodePartHive, stage: nodeFullStage, mesh: items.Beehive(),
			start: 0, end: 1, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartBeesGrow, stage: nodeGrowStage, mesh: bees,
			start: .08, end: .54, fadeIn: .16, fadeOut: .10, from: nodeIdentity(), to: nodeIdentity()},
		nodeStage{part: nodePartBeesRegrow, stage: nodeRegrowStage, mesh: bees,
			start: .62, end: 1, fadeIn: .12, from: nodeIdentity(), to: nodeIdentity()},
	)
	beehive.Idle = nodeIdle(2.0,
		nodeOrbitTrack(nodePartBeesGrow, 2.0),
		nodeOrbitTrack(nodePartBeesRegrow, 2.0),
	)

	assets := []StateAsset{tree, berryBush, mushroomPatch, herbPatch, fishingSpot, groundBranches, rubblePile, beehive}
	if prey := character.Prey(); len(prey) >= 3 {
		for i, spec := range []struct {
			grassScale float32
			habitat    *mesh.PropMesh
		}{
			{.45, items.RabbitHabitat()},
			{.90, items.DeerHabitat()},
			{.65, items.BoarHabitat()},
		} {
			assets = append(assets, valleyPreyAsset(prey[i], grass, spec.grassScale, spec.habitat))
		}
	}
	ids := make([]string, len(assets))
	lookup := make(map[string]StateAsset, len(assets))
	for i, a := range assets {
		ids[i] = a.ID
		lookup[a.ID] = a
	}
	return StateSet{
		IDs: ids,
		Lookup: func(id string) (StateAsset, bool) {
			a, ok := lookup[id]
			return a, ok
		},
	}
}
