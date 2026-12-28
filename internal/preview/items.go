package preview

import (
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/items"
	"valleyhaven/internal/theme/kit"
)

// Item preview mount modes (ASSETS §4.9). A tool has a single preset mount;
// items with two mounts offer the hand/back switch.
const (
	ItemMountHand = "hand"
	ItemMountBack = "back"

	// ItemKindTools / ItemKindItems are the two quick-jump groups in the
	// items preview list (the frozen asset order still puts tools first,
	// followed by items).
	ItemKindTools = "tools"
	ItemKindItems = "items"
)

// ItemAssetKind classifies a frozen tool/item asset for the preview's quick
// group switch. Built-in tool IDs are "tools"; every other registered item
// ID is "items".
func ItemAssetKind(id string) string {
	if _, ok := items.LookupTool(id); ok {
		return ItemKindTools
	}
	return ItemKindItems
}

// ItemAssetIDs lists the tools and items exposed by the theme's Items
// provider in Valley order: the 24 tools, then the 29 items including the
// preserved crude axe and raw log. It falls back to the
// built-in catalogs when a custom bundle has no item assets.
func ItemAssetIDs(bundle kit.Bundle) []string {
	ids := make([]string, 0, len(bundle.Items.IDs))
	for _, id := range bundle.Items.IDs {
		if asset, ok := bundle.Items.Asset(id); ok && asset.PreviewGroup == "items" {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		return ids
	}
	for _, spec := range items.Tools() {
		ids = append(ids, spec.ID)
	}
	for _, spec := range items.Items() {
		ids = append(ids, spec.ID)
	}
	return ids
}

// ItemMountMode maps a character mount to the preview's hand/back mode. An
// unknown mount has no mode and is treated as the asset's default.
func ItemMountMode(mount character.MountID) string {
	switch mount {
	case character.MountHandRTool, character.MountHandLTool:
		return ItemMountHand
	case character.MountBackCarry:
		return ItemMountBack
	default:
		return ""
	}
}

// ItemMountFor returns the asset mount for a preview mode, falling back to
// the asset's default mount for an empty, unknown or unavailable mode.
func ItemMountFor(asset kit.ItemAsset, mode string) (kit.ItemMount, bool) {
	if mode != "" {
		for _, mount := range asset.Mounts {
			if ItemMountMode(mount.Mount) == mode {
				return mount, true
			}
		}
	}
	return asset.DefaultMount()
}

// ItemHasMountChoice reports whether an asset can be shown both in hand and
// on the back; only then does the preview show preview-mount-hand/back.
func ItemHasMountChoice(asset kit.ItemAsset) bool {
	hand, back := false, false
	for _, mount := range asset.Mounts {
		switch ItemMountMode(mount.Mount) {
		case ItemMountHand:
			hand = true
		case ItemMountBack:
			back = true
		}
	}
	return hand && back
}

// ItemClipFor resolves the clip the items preview shows for an asset and
// mount. Tools use their registered use clip. Items with a use clip play it
// while held in hand; back-carried items and items without a use clip fall
// back to idle. Unknown or mismatched action mounts also fall back to idle.
func ItemClipFor(asset kit.ItemAsset, mount kit.ItemMount) animation.ClipID {
	if asset.UseClip == "" || ItemMountMode(mount.Mount) != ItemMountHand {
		return character.ClipIdle
	}
	info, ok := character.ActionInfoFor(asset.UseClip)
	if !ok {
		return character.ClipIdle
	}
	if info.PrimaryMount != "" && info.PrimaryMount != mount.Mount && info.SecondaryMount != mount.Mount {
		return character.ClipIdle
	}
	return asset.UseClip
}

// itemPreviewAsset resolves the selected item asset, falling back to the
// first valid tool/item for an empty or unknown ID.
func itemPreviewAsset(bundle kit.Bundle, assetID string) (kit.ItemAsset, bool) {
	if assetID != "" {
		if asset, ok := bundle.Items.Asset(assetID); ok && asset.PreviewGroup == "items" {
			return asset, true
		}
	}
	for _, id := range ItemAssetIDs(bundle) {
		if asset, ok := bundle.Items.Asset(id); ok && asset.PreviewGroup == "items" {
			return asset, true
		}
	}
	return kit.ItemAsset{}, false
}

// itemScene builds the isolated "items" preview: neutral ground, one fixed
// resident (resident-start-a) and the selected tool or item on its chosen
// hand/back mount. Actor clips contains exactly the resolved use/display clip
// so the renderer's "auto" mode loops that clip (including once clips such as
// hunt-bow). The app displays the corresponding action name itself.
func itemScene(seed uint64, season int, bundle kit.Bundle, pal seasonPalette, assetID, mountMode string) AnimatedScene {
	_ = seed
	_ = season
	model := residentPreviewModel(bundle, "resident-start-a")
	if model == nil {
		return AnimatedScene{}
	}
	shadow := shadowSpec{
		x: 0, z: 0, rx: 0.72, rz: 0.62,
		strength: 0.34, contact: 0.24, contactR: 0.58,
		dirt: 0, dirtR: 0,
	}
	static := []Batch{groundBatch(meadowGrid([]shadowSpec{shadow}, pal, 24, nil))}

	clip := animation.ClipID(character.ClipIdle)
	attachments := make([]ActorAttachment, 0, 1)
	if asset, ok := itemPreviewAsset(bundle, assetID); ok && asset.Mesh != nil {
		if mount, ok := ItemMountFor(asset, mountMode); ok {
			clip = ItemClipFor(asset, mount)
			attachments = append(attachments, ActorAttachment{
				ItemID:  asset.ID,
				Mount:   mount.Mount,
				Mesh:    asset.Mesh,
				Local:   mount.Local,
				ToolTag: character.ToolTag(asset.ToolTag),
			})
		}
	}
	if _, ok := model.Clips[clip]; !ok {
		clip = ""
		if _, idleOK := model.Clips[character.ClipIdle]; idleOK {
			clip = character.ClipIdle
		}
	}
	clips := make([]animation.ClipID, 0, 1)
	if clip != "" {
		if _, ok := model.Clips[clip]; ok {
			clips = append(clips, clip)
		}
	}
	actor := ActorSpec{
		Label:       "item",
		AssetID:     model.ID,
		Model:       model,
		DefaultClip: clip,
		Clips:       clips,
		Attachments: attachments,
		Transform:   samplePlacement(0, 0, 0, 0, 1),
	}
	// Turn ordinary goods broadside to the shared tool camera. This also
	// shows the loaded side when switching to back carry without resetting orbit.
	if len(attachments) > 0 && attachments[0].ToolTag == "" {
		if attachments[0].Mount == character.MountBackCarry {
			actor.Transform = samplePlacement(0, 0, 0, -1.33, 1)
		} else {
			actor.Transform = samplePlacement(0, 0, 0, .69, 1)
			actor.LevelMount = attachments[0].Mount
		}
	}
	return AnimatedScene{Static: static, Actors: []ActorSpec{actor}}
}
