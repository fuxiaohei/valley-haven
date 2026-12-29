package preview

import (
	"valleyhaven/internal/animation"
	"valleyhaven/internal/theme/kit"
)

// Preview state selection values (ASSETS §4.9). StateAuto cycles a state
// asset through its transitions; an explicit state name uses that asset's
// anchor progress. Empty/unknown state names fall back to the stable "full"
// anchor.
const (
	StateAuto = "auto"
)

// Preview motion values for actors with a registered movement loop.
const (
	MotionInPlace = "inplace"
	MotionMove    = "move"
)

const (
	// previewStateHold is the idle dwell at a full anchor during state auto;
	// previewDepletedHold is the short dwell at the empty/depleted pose.
	previewStateHold    = float32(1.2)
	previewDepletedHold = float32(.35)
)

type previewStateSegment struct {
	seconds, from, to float32
}

// StateProgress returns the StateAsset timeline progress for a selected state
// at animTime. Explicit states use their anchor progress; "add"/"remove" step
// forward/backward through the asset's transition duration; "auto" cycles:
//   - stockpiles: 0→1 over add, then 1→0 over remove (half is crossed en route)
//   - prey habitats: full hold → harvest → depleted hold → regrow → full hold
//   - resource nodes: grow → full hold → harvest → depleted hold → regrow →
//     full hold, then the cycle restarts.
//
// Unknown or empty states resolve through AnchorForState (stable full); an
// asset without anchors/full uses progress 1. All results are finite in [0,1].
func StateProgress(asset kit.StateAsset, state string, animTime float32) float32 {
	switch state {
	case StateAuto:
		return autoStateProgress(asset, animTime)
	case "add":
		if d, ok := asset.Duration("add"); ok && d > 0 {
			return animation.LoopPhase(animTime, d)
		}
	case "remove":
		if d, ok := asset.Duration("remove"); ok && d > 0 {
			return 1 - animation.LoopPhase(animTime, d)
		}
	}
	if an, ok := asset.Anchor(state); ok {
		return clampPreview01(an.Progress)
	}
	if an, ok := asset.AnchorForState(state); ok {
		return clampPreview01(an.Progress)
	}
	return 1
}

func clampPreview01(v float32) float32 {
	if v != v || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func autoStateProgress(asset kit.StateAsset, animTime float32) float32 {
	if add, ok := asset.Duration("add"); ok && add > 0 {
		if remove, ok := asset.Duration("remove"); ok && remove > 0 {
			total := add + remove
			t := animation.LoopPhase(animTime, total) * total
			if t < add {
				return clampPreview01(t / add)
			}
			return clampPreview01(1 - (t-add)/remove)
		}
	}
	full, hasFull := asset.Anchor("full")
	depleted, hasDepleted := asset.Anchor("depleted")
	if !hasFull {
		full = kit.StateAnchor{State: "full", Progress: 1}
	}
	if !hasDepleted || !hasFull {
		return clampPreview01(full.Progress)
	}
	depletedDuration, hasDepletedDuration := asset.Duration("depleted")
	regrow, hasRegrow := asset.Duration("regrow")
	if !hasDepletedDuration || depletedDuration <= 0 || !hasRegrow || regrow <= 0 {
		return clampPreview01(full.Progress)
	}
	grow, hasGrow := asset.Duration("grow")
	segments := make([]previewStateSegment, 0, 8)
	if hasGrow && grow > 0 {
		segments = append(segments, previewStateSegment{grow, 0, full.Progress})
	}
	segments = append(segments,
		previewStateSegment{previewStateHold, full.Progress, full.Progress},
		previewStateSegment{depletedDuration, full.Progress, depleted.Progress},
		previewStateSegment{previewDepletedHold, depleted.Progress, depleted.Progress},
		previewStateSegment{regrow, depleted.Progress, 1},
		previewStateSegment{previewStateHold, 1, 1},
	)
	total := float32(0)
	for _, seg := range segments {
		total += seg.seconds
	}
	if total <= 0 {
		return clampPreview01(full.Progress)
	}
	t := animation.LoopPhase(animTime, total) * total
	for i, seg := range segments {
		if t < seg.seconds || i == len(segments)-1 {
			u := float32(0)
			if seg.seconds > 0 {
				u = clampPreview01(t / seg.seconds)
			}
			return clampPreview01(seg.from + (seg.to-seg.from)*u)
		}
		t -= seg.seconds
	}
	return 1
}

// SampleStateParts samples a StateAsset's stage timeline at progress and
// composes the optional idle clip on top with the shared
// animation.ComposeTransform helper. Stage transforms (growth, layer slides,
// getting-started fades) stay intact; the idle clip contributes only its local
// loops (breathing, sway, bob, orbiting bees). Hidden parts may carry an idle
// transform too but remain invisible until the timeline shows them.
func SampleStateParts(asset kit.StateAsset, progress, animTime float32) animation.StageState {
	sampled := asset.Timeline.Sample(progress, animTime)
	if asset.Idle == nil {
		return sampled
	}
	idle := asset.Idle.Sample(animTime)
	for part, ps := range sampled.Parts {
		if extra, ok := idle[part]; ok {
			ps.Transform = animation.ComposeTransform(ps.Transform, extra)
			sampled.Parts[part] = ps
		}
	}
	return sampled
}

// StateActorAlpha returns the embedded actor opacity at timeline progress. A
// state asset without an actor has opacity 0.
func StateActorAlpha(asset kit.StateAsset, progress float32) float32 {
	if asset.Actor == nil {
		return 0
	}
	return asset.Actor.AlphaAt(progress)
}
