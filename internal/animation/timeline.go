package animation

import (
	"fmt"
	"math"
)

// StageID labels a construction/upgrade stage (blueprint, frame, partial,
// done...) or a work/state layer.
type StageID string

// Shared construction stage IDs used by building assets across 0.3.x.
const (
	StageBlueprint StageID = "blueprint"
	StageFrame     StageID = "frame"
	StagePartial   StageID = "partial"
	StageDone      StageID = "done"
)

// StagePart describes one visible stage part across a progress window. The
// part is hidden outside [Start, End]; inside the window its transform moves
// From→To and its alpha ramps in/out over FadeIn/FadeOut progress units.
// FadeIn/FadeOut of 0 mean fully opaque at that boundary.
type StagePart struct {
	Part    PartID
	Stage   StageID
	Start   float32
	End     float32
	From    Transform
	To      Transform
	FadeIn  float32
	FadeOut float32
}

// MovingPart describes a reusable moving component (windmill sail, water
// wheel, furnace flame, flag, hanging sign...) activated during a progress
// window. Angle is continuous: Phase + seconds*TurnsPerSecond*2π.
type MovingPart struct {
	Part           PartID
	Stage          StageID
	Start          float32
	End            float32
	Axis           Vec3
	TurnsPerSecond float32
	Phase          float32
}

// StageTimeline is the deterministic construction/upgrade/work animation
// description for a building asset.
type StageTimeline struct {
	Parts  []StagePart
	Moving []MovingPart
}

// PartState is the sampled state of one StagePart.
type PartState struct {
	Part      PartID
	Stage     StageID
	Transform Transform
	Alpha     float32
	Visible   bool
}

// MovingState is the sampled state of one MovingPart.
type MovingState struct {
	Part    PartID
	Stage   StageID
	Axis    Vec3
	Angle   float32
	Visible bool
}

// StageState is the complete sampled timeline at a progress/time pair.
type StageState struct {
	Progress float32
	Parts    map[PartID]PartState
	Moving   map[PartID]MovingState
}

// Validate checks timeline invariants: at least one stage part, unique part
// IDs, finite transforms, windows inside [0,1] with End>Start, non-negative
// finite fades, and moving parts referencing a declared part with a non-zero
// finite axis and finite motion parameters.
func (t StageTimeline) Validate() error {
	if len(t.Parts) == 0 {
		return fmt.Errorf("animation: timeline has no stage parts")
	}
	parts := make(map[PartID]StageID, len(t.Parts))
	for i, p := range t.Parts {
		if p.Part == "" {
			return fmt.Errorf("animation: timeline part %d has empty ID", i)
		}
		if p.Stage == "" {
			return fmt.Errorf("animation: timeline part %q has empty stage", p.Part)
		}
		if _, exists := parts[p.Part]; exists {
			return fmt.Errorf("animation: timeline has duplicate part %q", p.Part)
		}
		if !isFinite32(p.Start) || !isFinite32(p.End) || p.Start < 0 || p.Start >= p.End || p.End > 1 {
			return fmt.Errorf("animation: timeline part %q has invalid window [%v,%v]", p.Part, p.Start, p.End)
		}
		if !isFinite32(p.FadeIn) || !isFinite32(p.FadeOut) || p.FadeIn < 0 || p.FadeOut < 0 {
			return fmt.Errorf("animation: timeline part %q has invalid fade (%v,%v)", p.Part, p.FadeIn, p.FadeOut)
		}
		if !p.From.IsFinite() || !p.To.IsFinite() {
			return fmt.Errorf("animation: timeline part %q has non-finite transform", p.Part)
		}
		parts[p.Part] = p.Stage
	}
	seenMoving := make(map[PartID]bool, len(t.Moving))
	for i, m := range t.Moving {
		if m.Part == "" {
			return fmt.Errorf("animation: timeline moving part %d has empty ID", i)
		}
		if m.Stage == "" {
			return fmt.Errorf("animation: timeline moving part %q has empty stage", m.Part)
		}
		if _, ok := parts[m.Part]; !ok {
			return fmt.Errorf("animation: timeline moving part %q is not declared in Parts", m.Part)
		}
		if seenMoving[m.Part] {
			return fmt.Errorf("animation: timeline has duplicate moving part %q", m.Part)
		}
		seenMoving[m.Part] = true
		if !isFinite32(m.Start) || !isFinite32(m.End) || m.Start < 0 || m.Start >= m.End || m.End > 1 {
			return fmt.Errorf("animation: timeline moving part %q has invalid window [%v,%v]", m.Part, m.Start, m.End)
		}
		if !m.Axis.IsFinite() || m.Axis.Normalize().IsZero() {
			return fmt.Errorf("animation: timeline moving part %q has invalid axis", m.Part)
		}
		if !isFinite32(m.TurnsPerSecond) || !isFinite32(m.Phase) {
			return fmt.Errorf("animation: timeline moving part %q has non-finite motion", m.Part)
		}
	}
	return nil
}

// Sample evaluates the timeline at progress clamped to [0,1] and seconds
// (elapsed animation time for moving parts). NaN progress becomes 0; NaN
// seconds becomes 0. The returned maps always include every declared part.
func (t StageTimeline) Sample(progress, seconds float32) StageState {
	progress = clamp01(progress)
	if float32IsNaN(seconds) {
		seconds = 0
	}
	state := StageState{
		Progress: progress,
		Parts:    make(map[PartID]PartState, len(t.Parts)),
		Moving:   make(map[PartID]MovingState, len(t.Moving)),
	}
	for _, p := range t.Parts {
		ps := sampleStagePart(p, progress)
		state.Parts[p.Part] = ps
	}
	for _, m := range t.Moving {
		state.Moving[m.Part] = sampleMovingPart(m, progress, seconds)
	}
	return state
}

func sampleStagePart(p StagePart, progress float32) PartState {
	ps := PartState{Part: p.Part, Stage: p.Stage}
	if progress < p.Start {
		ps.Transform = normalizeTransform(p.From)
		return ps
	}
	if progress > p.End {
		ps.Transform = normalizeTransform(p.To)
		return ps
	}
	span := p.End - p.Start
	u := float32(0)
	if span > 0 {
		u = clamp01((progress - p.Start) / span)
	}
	ps.Transform = InterpolateTransform(p.From, p.To, u)
	alpha := float32(1)
	if p.FadeIn > 0 && progress-p.Start < p.FadeIn {
		alpha *= clamp01((progress - p.Start) / p.FadeIn)
	}
	if p.FadeOut > 0 && p.End-progress < p.FadeOut {
		alpha *= clamp01((p.End - progress) / p.FadeOut)
	}
	ps.Alpha = clamp01(alpha)
	ps.Visible = ps.Alpha > 1e-6
	return ps
}

func sampleMovingPart(m MovingPart, progress, seconds float32) MovingState {
	axis := m.Axis.Normalize()
	ms := MovingState{Part: m.Part, Stage: m.Stage, Axis: axis}
	if progress < m.Start || progress > m.End {
		return ms
	}
	ms.Visible = true
	ms.Angle = m.Phase + seconds*m.TurnsPerSecond*2*math.Pi
	if !isFinite32(ms.Angle) {
		ms.Angle = 0
	}
	return ms
}
