package kit

import (
	"fmt"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/items"
)

// Stockpile transition timing (ASSETS §4.8 targets, per content layer). The
// StateAsset stores the full transition time: layers × 0.6 s for add and
// layers × 0.5 s for remove.
const (
	stockpileAddPerLayer    = float32(.6)
	stockpileRemovePerLayer = float32(.5)
	stockpileLayerFade      = float32(.08)
)

const stockpilePartStructure animation.PartID = "structure"

func stockpileLayerPart(layer int) animation.PartID {
	return animation.PartID(fmt.Sprintf("layer-%d", layer+1))
}

// ValleyStockpiles returns the eight stockpile StateAssets in ASSETS §4.8
// order. Content layers are bottom-to-top: layer i's part becomes visible from
// progress i/layers and stays visible to 1, so the empty anchor (progress 0)
// shows only the persistent structure, the half anchor shows the lower half
// of the layers and the full anchor shows every layer. Add is forward progress
// and remove is reverse progress; the timeline is identical for both.
func ValleyStockpiles() StateSet {
	specs := items.Stockpiles()
	assets := make([]StateAsset, 0, len(specs))
	for _, spec := range specs {
		a := StateAsset{
			ID:           spec.ID,
			NameKey:      "preview.asset." + spec.ID,
			PreviewGroup: "stockpiles",
			Anchors: []StateAnchor{
				{State: "empty", Progress: 0},
				{State: "half", Progress: .5},
				{State: "full", Progress: 1},
			},
			Durations: []StateDuration{
				{State: "add", Seconds: float32(spec.Layers) * stockpileAddPerLayer},
				{State: "remove", Seconds: float32(spec.Layers) * stockpileRemovePerLayer},
			},
			Contents: append([]string(nil), spec.Contents...),
		}
		if spec.Structure != nil {
			a.Parts = append(a.Parts, StateStageMesh{Part: stockpilePartStructure, Stage: nodeFullStage, Mesh: spec.Structure()})
			a.Timeline.Parts = append(a.Timeline.Parts, animation.StagePart{
				Part: stockpilePartStructure, Stage: nodeFullStage,
				Start: 0, End: 1, From: nodeIdentity(), To: nodeIdentity(),
			})
		}
		if spec.Layers <= 0 || spec.Layer == nil {
			assets = append(assets, a)
			continue
		}
		for i := 0; i < spec.Layers; i++ {
			part := stockpileLayerPart(i)
			start := float32(i) / float32(spec.Layers)
			a.Parts = append(a.Parts, StateStageMesh{Part: part, Stage: nodeFullStage, Mesh: spec.Layer(i)})
			a.Timeline.Parts = append(a.Timeline.Parts, animation.StagePart{
				Part: part, Stage: nodeFullStage,
				Start: start, End: 1, FadeIn: stockpileLayerFade,
				From: animation.Transform{Pos: animation.V(0, .04, 0), Scale: animation.V(.96, .96, .96)},
				To:   nodeIdentity(),
			})
		}
		assets = append(assets, a)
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
