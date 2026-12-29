package preview

import (
	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/theme/kit"
)

// LivestockAssetIDs lists the 0.3.1 livestock rigs exposed by a theme bundle
// in canonical provider order. It falls back to the built-in six models
// when a custom bundle registers none.
func LivestockAssetIDs(bundle kit.Bundle) []string {
	ids := make([]string, 0, 6)
	for _, id := range bundle.Characters.IDs {
		if m, ok := bundle.Characters.Find(id); ok && m != nil && m.PreviewGroup == "livestock" {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		return ids
	}
	for _, m := range character.Livestock() {
		ids = append(ids, m.ID)
	}
	return ids
}

func livestockPreviewModel(bundle kit.Bundle, assetID string) *character.Model {
	if assetID != "" {
		if m, ok := bundle.Characters.Find(assetID); ok && m != nil && m.PreviewGroup == "livestock" {
			return m
		}
	}
	for _, id := range bundle.Characters.IDs {
		if m, ok := bundle.Characters.Find(id); ok && m != nil && m.PreviewGroup == "livestock" {
			return m
		}
	}
	builtin := character.Livestock()
	for _, m := range builtin {
		if m != nil && m.ID == assetID {
			return m
		}
	}
	if len(builtin) > 0 {
		return builtin[0]
	}
	return nil
}

// livestockShadow sizes the neutral ground contact shadow to the animal.
func livestockShadow(id string) shadowSpec {
	rx, rz, contactR := float32(.78), float32(.62), float32(.6)
	switch id {
	case "animal-cow":
		rx, rz, contactR = .98, .70, .82
	case "animal-beef":
		rx, rz, contactR = 1.04, .82, .91
	case "animal-sheep":
		rx, rz, contactR = .62, .52, .48
	case "animal-pig":
		rx, rz, contactR = .56, .50, .44
	case "animal-chicken", "animal-rooster":
		rx, rz, contactR = .28, .24, .22
	}
	return shadowSpec{
		x: 0, z: 0, rx: rx, rz: rz,
		strength: 0.34, contact: 0.24, contactR: contactR,
		dirt: 0, dirtR: 0,
	}
}

// livestockScene builds the isolated "livestock" preview: neutral ground and
// one selected animal rig (default animal-cow) from the theme Bundle. Seed
// does not jitter the specimen; the camera and controls live in the app.
func livestockScene(seed uint64, season int, bundle kit.Bundle, pal seasonPalette, assetID string) AnimatedScene {
	_ = seed
	_ = season
	model := livestockPreviewModel(bundle, assetID)
	if model == nil {
		return AnimatedScene{}
	}
	shadow := livestockShadow(model.ID)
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
	actor := ActorSpec{
		Label:       "livestock",
		AssetID:     model.ID,
		Model:       model,
		DefaultClip: defaultClip,
		Clips:       clips,
		Transform:   samplePlacement(0, 0, 0, 0, 1),
	}
	return AnimatedScene{Static: static, Actors: []ActorSpec{actor}}
}
