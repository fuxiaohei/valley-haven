package character

import "valleyhaven/internal/animation"

// poseKey is a compact authored local keyframe: an additive position delta
// from the part's rest pose plus an additive local Euler rotation delta.
type poseKey struct {
	at  float32
	pos animation.Vec3
	rot animation.Vec3
}

func rotKey(at, x, y, z float32) poseKey {
	return poseKey{at: at, rot: animation.V(x, y, z)}
}

func posRotKey(at, px, py, pz, rx, ry, rz float32) poseKey {
	return poseKey{at: at, pos: animation.V(px, py, pz), rot: animation.V(rx, ry, rz)}
}

func makeTrack(m *Model, part animation.PartID, keys ...poseKey) animation.Track {
	ks := make([]animation.Keyframe, len(keys))
	for i, k := range keys {
		ks[i] = key(k.at, localKey(m, part, k.pos, k.rot))
	}
	return animation.Track{Part: part, Keys: ks}
}

// productionClips builds the 13 production/tool action clips for one model.
// Each loop clip's first and last keys are identical; hunt-bow is a once clip
// that recovers to its ready pose.
func productionClips(m *Model) map[animation.ClipID]animation.Clip {
	return map[animation.ClipID]animation.Clip{
		ClipMine:        mineClip(m),
		ClipFarmHoe:     farmHoeClip(m),
		ClipFarmSow:     farmSowClip(m),
		ClipFarmHarvest: farmHarvestClip(m),
		ClipGather:      gatherClip(m),
		ClipFish:        fishClip(m),
		ClipHuntBow:     huntBowClip(m),
		ClipBuildHammer: buildHammerClip(m),
		ClipBlacksmith:  blacksmithClip(m),
		ClipBake:        bakeClip(m),
		ClipPasture:     pastureClip(m),
		ClipShear:       shearClip(m),
		ClipMilk:        milkClip(m),
	}
}

// attachResidentActions adds the 13 production clips and 11 life/social clips
// to a new 0.3.1 resident variant and sets its canonical 28-clip order.
// DefaultModel/resident-base keeps its original four-clip table.
func attachResidentActions(m *Model) {
	if m == nil {
		return
	}
	if m.Clips == nil {
		m.Clips = map[animation.ClipID]animation.Clip{}
	}
	for id, clip := range productionClips(m) {
		m.Clips[id] = clip
	}
	for id, clip := range lifeClips(m) {
		m.Clips[id] = clip
	}
	m.ClipOrder = ResidentClipIDs()
}
