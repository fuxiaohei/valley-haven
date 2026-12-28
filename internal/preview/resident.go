package preview

import (
	"sort"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/theme/kit"
)

// ResidentAssetIDs lists the resident variant IDs exposed by a theme bundle
// in canonical provider order. It falls back to the built-in 0.3.1 variants
// when a custom bundle does not register any residents.
func ResidentAssetIDs(bundle kit.Bundle) []string {
	ids := make([]string, 0, 20)
	for _, id := range bundle.Characters.IDs {
		if m, ok := bundle.Characters.Find(id); ok && m != nil && m.PreviewGroup == "residents" {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		return ids
	}
	for _, m := range character.ResidentVariants() {
		ids = append(ids, m.ID)
	}
	return ids
}

// residentClipList returns a model's clips in canonical order, filtering
// missing IDs and appending any unordered extras deterministically.
func residentClipList(m *character.Model) []animation.ClipID {
	if m == nil {
		return nil
	}
	out := make([]animation.ClipID, 0, len(m.Clips))
	seen := make(map[animation.ClipID]bool, len(m.Clips))
	for _, id := range m.ClipOrder {
		if _, ok := m.Clips[id]; ok && !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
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

func residentPreviewModel(bundle kit.Bundle, assetID string) *character.Model {
	if assetID != "" {
		if m, ok := bundle.Characters.Find(assetID); ok && m != nil && m.PreviewGroup == "residents" {
			return m
		}
	}
	for _, id := range bundle.Characters.IDs {
		if m, ok := bundle.Characters.Find(id); ok && m != nil && m.PreviewGroup == "residents" {
			return m
		}
	}
	variants := character.ResidentVariants()
	for _, m := range variants {
		if m != nil && m.ID == assetID {
			return m
		}
	}
	if len(variants) > 0 {
		return variants[0]
	}
	return nil
}

// residentScene builds the isolated "residents" preview: neutral ground and
// one resident variant (default resident-start-a) from the theme Bundle. Seed
// does not jitter the specimen; the camera and controls live in the app.
func residentScene(seed uint64, season int, bundle kit.Bundle, pal seasonPalette, assetID string) AnimatedScene {
	_ = seed
	_ = season
	model := residentPreviewModel(bundle, assetID)
	if model == nil {
		return AnimatedScene{}
	}
	shadow := shadowSpec{
		x: 0, z: 0, rx: 0.72, rz: 0.62,
		strength: 0.34, contact: 0.24, contactR: 0.58,
		dirt: 0, dirtR: 0,
	}
	static := []Batch{groundBatch(meadowGrid([]shadowSpec{shadow}, pal, 24, nil))}
	clips := residentClipList(model)
	defaultClip := animation.ClipID(character.ClipIdle)
	if _, ok := model.Clips[defaultClip]; !ok {
		if len(clips) > 0 {
			defaultClip = clips[0]
		} else {
			defaultClip = ""
		}
	}
	// Attach one themed tool per (tool tag, grip mount); the renderer shows an
	// attachment only while the sampled clip's tool tag matches. The theme's
	// Items order is the frozen catalog order, so the crude tier wins over the
	// upgraded tier here; the dedicated items preview (step 13) chooses tiers
	// explicitly. Forge tools need both hands, so the right-hand hammer and
	// left-hand tongs are both kept because their mounts differ.
	attachments := make([]ActorAttachment, 0)
	seenGrip := make(map[string]bool)
	for _, id := range bundle.Items.IDs {
		asset, ok := bundle.Items.Asset(id)
		if !ok || asset.ToolTag == "" || asset.Mesh == nil {
			continue
		}
		mount, ok := asset.DefaultMount()
		if !ok || mount.Mount == "" {
			continue
		}
		info, ok := character.ActionInfoFor(asset.UseClip)
		if !ok || string(info.ToolTag) != asset.ToolTag {
			continue
		}
		if mount.Mount != info.PrimaryMount && mount.Mount != info.SecondaryMount {
			continue
		}
		key := asset.ToolTag + ":" + string(mount.Mount)
		if seenGrip[key] {
			continue
		}
		seenGrip[key] = true
		attachments = append(attachments, ActorAttachment{
			ItemID:  id,
			Mount:   mount.Mount,
			Mesh:    asset.Mesh,
			Local:   mount.Local,
			ToolTag: character.ToolTag(asset.ToolTag),
		})
	}
	actor := ActorSpec{
		Label:       "resident",
		AssetID:     model.ID,
		Model:       model,
		DefaultClip: defaultClip,
		Clips:       clips,
		Attachments: attachments,
		Transform:   samplePlacement(0, 0, 0, 0, 1),
	}
	return AnimatedScene{Static: static, Actors: []ActorSpec{actor}}
}
