package preview

import (
	"sort"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme/kit"
)

// Node preview groups in ASSETS §4.9. The nodes category shows one asset at a
// time; resources (8 nodes + 3 prey habitats) come first, then stockpiles.
const (
	NodeGroupResources  = "resources"
	NodeGroupStockpiles = "stockpiles"
)

// NodeGroups returns the nodes-category group order.
func NodeGroups() []string {
	return []string{NodeGroupResources, NodeGroupStockpiles}
}

// stateSetForGroup returns the provider that owns a nodes-category group,
// falling back to the built-in valley bundle when a custom bundle lacks it.
func stateSetForGroup(bundle kit.Bundle, group string) kit.StateSet {
	if group == NodeGroupStockpiles {
		if bundle.Stockpiles.Lookup != nil && len(bundle.Stockpiles.IDs) > 0 {
			return bundle.Stockpiles
		}
		return kit.ValleyBundle().Stockpiles
	}
	if bundle.Nodes.Lookup != nil && len(bundle.Nodes.IDs) > 0 {
		return bundle.Nodes
	}
	return kit.ValleyBundle().Nodes
}

// NodeAssetIDs lists the state assets of one nodes-category group in provider
// order. Unknown/empty groups use resources. When a custom bundle registers
// no asset in a group, the built-in valley assets for that group are used so
// the preview always has a deterministic first item.
func NodeAssetIDs(bundle kit.Bundle, group string) []string {
	if group == "" {
		group = NodeGroupResources
	}
	filter := func(set kit.StateSet) []string {
		ids := make([]string, 0, len(set.IDs))
		for _, id := range set.IDs {
			if a, ok := set.Find(id); ok && a.PreviewGroup == group {
				ids = append(ids, id)
			}
		}
		return ids
	}
	if ids := filter(stateSetForGroup(bundle, group)); len(ids) > 0 {
		return ids
	}
	return filter(stateSetForGroup(kit.Bundle{}, group))
}

// NodeGroupAssetIDs is kept as a descriptive alias for NodeAssetIDs.
func NodeGroupAssetIDs(bundle kit.Bundle, group string) []string {
	return NodeAssetIDs(bundle, group)
}

// NodeGroupDefault returns the first selectable asset of a group.
func NodeGroupDefault(bundle kit.Bundle, group string) string {
	if ids := NodeAssetIDs(bundle, group); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// NodeAssetGroup returns the preview group of a state asset ID. Unknown IDs
// report the empty string.
func NodeAssetGroup(bundle kit.Bundle, assetID string) string {
	for _, group := range NodeGroups() {
		if a, ok := stateSetForGroup(bundle, group).Find(assetID); ok {
			return a.PreviewGroup
		}
		if a, ok := stateSetForGroup(kit.Bundle{}, group).Find(assetID); ok {
			return a.PreviewGroup
		}
	}
	return ""
}

// nodePreviewAsset resolves the selected node/stockpile asset. Empty or
// unknown IDs fall back to the first resource-group asset
// (resource-tree-broadleaf), matching ASSETS §4.9.
func nodePreviewAsset(bundle kit.Bundle, assetID string) kit.StateAsset {
	if assetID != "" {
		for _, group := range NodeGroups() {
			if a, ok := stateSetForGroup(bundle, group).Find(assetID); ok && a.ID != "" {
				return a
			}
			if a, ok := stateSetForGroup(kit.Bundle{}, group).Find(assetID); ok && a.ID != "" {
				return a
			}
		}
	}
	if id := NodeGroupDefault(bundle, NodeGroupResources); id != "" {
		if a, ok := stateSetForGroup(bundle, NodeGroupResources).Find(id); ok && a.ID != "" {
			return a
		}
		if a, ok := kit.ValleyBundle().Nodes.Find(id); ok && a.ID != "" {
			return a
		}
	}
	for _, group := range NodeGroups() {
		set := stateSetForGroup(bundle, group)
		for _, id := range set.IDs {
			if a, ok := set.Find(id); ok && a.ID != "" {
				return a
			}
		}
	}
	if a, ok := kit.ValleyBundle().Nodes.Find("resource-tree-broadleaf"); ok {
		return a
	}
	return kit.StateAsset{}
}

// NodeAsset returns the exact state asset for an ID from either nodes group,
// without applying the unknown-ID fallback. The app uses it for labels and
// framing after it has resolved the selected ID from NodeAssetIDs.
func NodeAsset(bundle kit.Bundle, assetID string) (kit.StateAsset, bool) {
	if assetID == "" {
		return kit.StateAsset{}, false
	}
	for _, group := range NodeGroups() {
		if a, ok := stateSetForGroup(bundle, group).Find(assetID); ok && a.ID != "" {
			return a, true
		}
	}
	for _, group := range NodeGroups() {
		if a, ok := stateSetForGroup(kit.Bundle{}, group).Find(assetID); ok && a.ID != "" {
			return a, true
		}
	}
	return kit.StateAsset{}, false
}

// NodeAssetExtent returns the axis-aligned rest extent of a state asset's
// stage meshes plus its embedded prey actor in metres (width X, height Y,
// depth Z). It is used for bounds-based preview camera framing and stays
// independent of animation state, so switching states never changes framing.
func NodeAssetExtent(bundle kit.Bundle, assetID string) (width, height, depth float32) {
	asset, ok := NodeAsset(bundle, assetID)
	if !ok {
		return 0, 0, 0
	}
	lo := math3d.Vec3{X: 1e9, Y: 1e9, Z: 1e9}
	hi := math3d.Vec3{X: -1e9, Y: -1e9, Z: -1e9}
	seen := false
	include := func(pos math3d.Vec3) {
		seen = true
		lo.X, lo.Y, lo.Z = min(lo.X, pos.X), min(lo.Y, pos.Y), min(lo.Z, pos.Z)
		hi.X, hi.Y, hi.Z = max(hi.X, pos.X), max(hi.Y, pos.Y), max(hi.Z, pos.Z)
	}
	for _, part := range asset.Parts {
		if part.Mesh == nil {
			continue
		}
		for _, v := range part.Mesh.Vertices {
			include(v.Pos)
		}
	}
	if asset.Actor != nil && asset.Actor.Model != nil {
		model := asset.Actor.Model
		for _, part := range model.Parts {
			if part.Mesh == nil {
				continue
			}
			base := math3d.Vec3{}
			for cur := part.ID; cur != ""; {
				p, ok := model.Part(cur)
				if !ok {
					break
				}
				base = base.Add(math3d.Vec3{X: p.Rest.Pos.X, Y: p.Rest.Pos.Y, Z: p.Rest.Pos.Z})
				cur = p.Parent
			}
			for _, v := range part.Mesh.Vertices {
				include(base.Add(v.Pos))
			}
		}
	}
	if !seen {
		return 0, 0, 0
	}
	return max(0, hi.X-lo.X), max(0, hi.Y-lo.Y), max(0, hi.Z-lo.Z)
}

// orderedPreviewClips returns preferred clip IDs that exist on the model,
// followed by any remaining model order entries and finally sorted extras.
func orderedPreviewClips(m *character.Model, preferred []animation.ClipID) []animation.ClipID {
	if m == nil {
		return nil
	}
	out := make([]animation.ClipID, 0, len(m.Clips))
	seen := make(map[animation.ClipID]bool, len(m.Clips))
	add := func(id animation.ClipID) {
		if _, ok := m.Clips[id]; ok && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	for _, id := range preferred {
		add(id)
	}
	for _, id := range m.ClipOrder {
		add(id)
	}
	extra := make([]animation.ClipID, 0)
	for id := range m.Clips {
		if !seen[id] {
			extra = append(extra, id)
		}
	}
	sort.Slice(extra, func(i, j int) bool { return string(extra[i]) < string(extra[j]) })
	return append(out, extra...)
}

// nodeShadow returns the neutral contact shadow used by the isolated node
// preview. The sizes are authored per asset family and stay deterministic;
// seed never changes the specimen.
func nodeShadow(assetID string) shadowSpec {
	rx, rz, contactR := float32(.62), float32(.46), float32(.45)
	switch assetID {
	case "resource-tree-broadleaf":
		rx, rz, contactR = 1.30, 1.10, 1.00
	case "resource-berry-bush":
		rx, rz, contactR = .58, .50, .42
	case "resource-mushroom-patch", "resource-herb-patch":
		rx, rz, contactR = .38, .33, .30
	case "resource-fishing-spot":
		rx, rz, contactR = .46, .36, .34
	case "resource-ground-branches", "resource-rubble-pile":
		rx, rz, contactR = .42, .34, .30
	case "resource-beehive":
		rx, rz, contactR = .30, .26, .24
	case "resource-game-rabbit":
		rx, rz, contactR = .30, .24, .22
	case "resource-game-deer":
		rx, rz, contactR = .78, .52, .55
	case "resource-game-boar":
		rx, rz, contactR = .52, .42, .42
	case "stock-log-pile", "stock-plank-pile":
		rx, rz, contactR = .62, .46, .48
	case "stock-stone-pile":
		rx, rz, contactR = .58, .44, .45
	case "stock-grain-sacks", "stock-fodder-pile":
		rx, rz, contactR = .58, .44, .45
	case "stock-wool-cloth":
		rx, rz, contactR = .60, .44, .45
	case "stock-tool-rack":
		rx, rz, contactR = .68, .38, .50
	case "stock-barrel":
		rx, rz, contactR = .46, .40, .40
	}
	return shadowSpec{
		x: 0, z: 0, rx: rx, rz: rz,
		strength: 0.34, contact: 0.24, contactR: contactR,
		dirt: 0, dirtR: 0,
	}
}

// nodePartTints resolves the seasonal instance colours and natural-shader
// material flags for stage parts that reuse Natural foliage/grass/rock meshes.
// Self-coloured built parts are omitted so the renderer keeps the opaque
// white general preview path. Rocks mirror the map generator's neutral grey
// source colour multiplied by the theme's RockGain.
func nodePartTints(asset kit.StateAsset, pal seasonPalette, rockGain [3]float32) map[animation.PartID]StatePartTint {
	rockColor := func() core.Color {
		source := [3]float32{.58, .60, .62}
		for i := range source {
			gain := float32(1)
			if rockGain[i] > 0 {
				gain = rockGain[i]
			}
			source[i] = clampPreview01(source[i] * gain)
		}
		return mesh.LinearInstanceColor(source)
	}
	var tints map[animation.PartID]StatePartTint
	for _, part := range asset.Parts {
		var tint StatePartTint
		switch part.Surface {
		case kit.StateSurfaceLeaf:
			tint = StatePartTint{Color: pal.broadleaf[0], Material: math3d.Vec4{X: 1}}
		case kit.StateSurfaceBush:
			tint = StatePartTint{Color: pal.bush, Material: math3d.Vec4{X: 1}}
		case kit.StateSurfaceGrass:
			tint = StatePartTint{Color: pal.grass, Material: math3d.Vec4{Y: 1}}
		case kit.StateSurfaceRock:
			tint = StatePartTint{Color: rockColor(), Material: math3d.Vec4{Z: 1}}
		default:
			continue
		}
		if tints == nil {
			tints = make(map[animation.PartID]StatePartTint)
		}
		tints[part.Part] = tint
	}
	return tints
}

// nodeScene builds the isolated nodes preview: neutral ground plus exactly one
// selected state asset from the theme Bundle. State selection is applied by
// the renderer; the scene always uploads the asset's full stage/timeline data
// so switching state never regenerates geometry. Prey habitats also carry
// their embedded actor model and clip order; its clip time is independent of
// the node's state progress.
func nodeScene(seed uint64, season int, bundle kit.Bundle, pal seasonPalette, assetID string) AnimatedScene {
	_ = seed
	_ = season
	asset := nodePreviewAsset(bundle, assetID)
	if asset.ID == "" {
		return AnimatedScene{}
	}
	static := []Batch{groundBatch(meadowGrid([]shadowSpec{nodeShadow(asset.ID)}, pal, 24, nil))}
	state := StateSpec{
		Label:     "state",
		AssetID:   asset.ID,
		Asset:     asset,
		Transform: samplePlacement(0, 0, 0, 0, 1),
		PartTints: nodePartTints(asset, pal, bundle.Palette.RockGain),
	}
	if asset.Actor != nil && asset.Actor.Model != nil {
		model := asset.Actor.Model
		clips := orderedPreviewClips(model, asset.Actor.ClipOrder)
		defaultClip := animation.ClipID(character.ClipIdle)
		if _, ok := model.Clips[defaultClip]; !ok {
			if len(clips) > 0 {
				defaultClip = clips[0]
			} else {
				defaultClip = ""
			}
		}
		state.Actor = &ActorSpec{
			Label:       "node-actor",
			AssetID:     model.ID,
			Model:       model,
			DefaultClip: defaultClip,
			Clips:       clips,
			Transform:   samplePlacement(0, 0, 0, 0, 1),
		}
	}
	return AnimatedScene{Static: static, States: []StateSpec{state}}
}
