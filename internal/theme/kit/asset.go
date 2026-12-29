package kit

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mesh"
)

// ItemMount binds an item mesh to one character mount with a local grip or
// carry transform. The first entry of ItemAsset.Mounts is the preview default.
type ItemMount struct {
	Mount character.MountID
	Local animation.Transform
}

// ItemAsset is the theme-facing metadata for one tool or item: display name
// key, mesh, supported mounts with local transforms, use clip/tool tag,
// icon key and preview group. It is pure data; the renderer never reads theme
// or asset IDs to guess a mount or action.
type ItemAsset struct {
	ID           string
	NameKey      string
	Mesh         *mesh.PropMesh
	Mounts       []ItemMount
	UseClip      animation.ClipID
	ToolTag      string
	IconKey      string
	PreviewGroup string
}

// Mount returns the named mount binding, if present.
func (a ItemAsset) Mount(id character.MountID) (ItemMount, bool) {
	for _, m := range a.Mounts {
		if m.Mount == id {
			return m, true
		}
	}
	return ItemMount{}, false
}

// DefaultMount returns the asset's default mount binding (Mounts[0]).
func (a ItemAsset) DefaultMount() (ItemMount, bool) {
	if len(a.Mounts) == 0 {
		return ItemMount{}, false
	}
	return a.Mounts[0], true
}

// Asset returns the item metadata for id. A zero-value ItemSet or one without
// an asset metadata lookup returns not found.
func (s ItemSet) Asset(id string) (ItemAsset, bool) {
	if s.LookupAsset == nil {
		return ItemAsset{}, false
	}
	return s.LookupAsset(id)
}

// StateSurface marks a state stage mesh that reuses one of the theme's
// natural vegetation/rock surfaces. Those meshes carry tint-ready vertex
// colours and rely on the seasonal instance colour plus shader material flags;
// previews resolve both from the theme instead of treating the mesh as
// self-coloured. The zero value is a self-coloured mesh (stumps, berries,
// tools and other built parts).
type StateSurface string

const (
	StateSurfaceLeaf  StateSurface = "leaf"
	StateSurfaceBush  StateSurface = "bush"
	StateSurfaceGrass StateSurface = "grass"
	StateSurfaceRock  StateSurface = "rock"
)

func validStateSurface(s StateSurface) bool {
	switch s {
	case "", StateSurfaceLeaf, StateSurfaceBush, StateSurfaceGrass, StateSurfaceRock:
		return true
	}
	return false
}

// StateStageMesh is one timed component of a state asset (a resource-node
// growth/state part or a stockpile content layer). Part matches a
// StageTimeline part; Ephemeral parts must end before progress 1. Surface is
// set when Mesh reuses a Natural foliage/grass/rock mesh so previews can tint
// it with the theme's seasonal palette.
type StateStageMesh struct {
	Part      animation.PartID
	Stage     animation.StageID
	Mesh      *mesh.PropMesh
	Ephemeral bool
	Surface   StateSurface
}

// StateMount is a named attachment point on a state asset stage part.
type StateMount struct {
	ID     string
	Parent animation.PartID
	Offset animation.Transform
}

// StateAnchor names a stable state and the timeline progress where it is
// reproduced. Progress is in [0,1]; anchors are the stable poses the preview
// and gameplay can jump to deterministically.
type StateAnchor struct {
	State    string
	Progress float32
}

// StateDuration is the authored seconds of one state or transition phase.
// Resource nodes provide grow, depleted (harvest fade) and regrow; stockpiles
// provide add and remove. The timeline progress windows describe the poses;
// these values let the preview runtime pace them without hard-coded asset
// branches.
type StateDuration struct {
	State   string
	Seconds float32
}

// ActorWindow is one progress window in which an embedded state actor is
// visible. FadeIn/FadeOut use the same progress-unit semantics as
// animation.StagePart; overlapping windows combine by maximum alpha.
type ActorWindow struct {
	Start   float32
	End     float32
	FadeIn  float32
	FadeOut float32
}

// StateActor embeds a character.Model in a state asset (the 0.3.1 prey
// habitats). ClipOrder is the canonical preview action order (idle, startle,
// run) and Mounts lists display mounts declared by the model. Clip sampling
// uses its own time source; the node timeline only drives Visible opacity, so
// pausing or switching states never advances or resets the actor clip time.
type StateActor struct {
	Model     *character.Model
	ClipOrder []animation.ClipID
	Mounts    []character.MountID
	Visible   []ActorWindow
}

// AlphaAt returns the embedded actor opacity at timeline progress. Windows
// outside the progress range contribute zero; NaN progress clamps to the
// first window boundary behaviour at 0.
func (a StateActor) AlphaAt(progress float32) float32 {
	if math.IsNaN(float64(progress)) {
		progress = 0
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	out := float32(0)
	for _, w := range a.Visible {
		if progress < w.Start || progress > w.End {
			continue
		}
		alpha := float32(1)
		if w.FadeIn > 0 && progress-w.Start < w.FadeIn {
			alpha *= (progress - w.Start) / w.FadeIn
		}
		if w.FadeOut > 0 && w.End-progress < w.FadeOut {
			alpha *= (w.End - progress) / w.FadeOut
		}
		if alpha > out {
			out = alpha
		}
	}
	if out < 0 {
		return 0
	}
	if out > 1 {
		return 1
	}
	return out
}

// StateAsset is the theme-facing description shared by resource nodes, prey
// habitats and stockpiles: stage meshes + a StageTimeline, optional mounts,
// an optional looping idle clip over the stage parts, stable state anchors,
// optional state timing metadata, an optional embedded actor and optional
// content item references (stockpile contents). Pure data.
type StateAsset struct {
	ID           string
	NameKey      string
	PreviewGroup string
	Parts        []StateStageMesh
	Timeline     animation.StageTimeline
	Mounts       []StateMount
	Idle         *animation.Clip
	Anchors      []StateAnchor
	Durations    []StateDuration
	Actor        *StateActor
	Contents     []string
}

// Anchor returns the named state anchor, if present.
func (a StateAsset) Anchor(state string) (StateAnchor, bool) {
	for _, an := range a.Anchors {
		if an.State == state {
			return an, true
		}
	}
	return StateAnchor{}, false
}

// Duration returns the authored seconds for the named state phase, if present.
func (a StateAsset) Duration(state string) (float32, bool) {
	for _, d := range a.Durations {
		if d.State == state {
			return d.Seconds, true
		}
	}
	return 0, false
}

// AnchorForState returns the named state anchor, falling back to the stable
// "full" anchor for an empty or unknown state, then to the first anchor. It
// returns not found only for an asset with no anchors at all.
func (a StateAsset) AnchorForState(state string) (StateAnchor, bool) {
	if an, ok := a.Anchor(state); ok {
		return an, true
	}
	if an, ok := a.Anchor("full"); ok {
		return an, true
	}
	if len(a.Anchors) > 0 {
		return a.Anchors[0], true
	}
	return StateAnchor{}, false
}

// StateSet provides state assets (resource nodes or stockpiles) by stable
// asset ID. A zero-value StateSet is safe: Find returns not found.
type StateSet struct {
	IDs    []string
	Lookup func(id string) (StateAsset, bool)
}

// Find safely looks up a state asset; a nil Lookup returns not found.
func (s StateSet) Find(id string) (StateAsset, bool) {
	if s.Lookup == nil {
		return StateAsset{}, false
	}
	return s.Lookup(id)
}

func validateItemAsset(a ItemAsset, knownMounts map[character.MountID]bool, knownClips map[animation.ClipID]bool) error {
	if a.ID == "" {
		return errors.New("empty asset ID")
	}
	if strings.TrimSpace(a.NameKey) == "" {
		return errors.New("empty name key")
	}
	if strings.TrimSpace(a.PreviewGroup) == "" {
		return errors.New("empty preview group")
	}
	if strings.TrimSpace(a.IconKey) == "" {
		return errors.New("empty icon key")
	}
	if err := validateMesh(a.Mesh); err != nil {
		return fmt.Errorf("mesh: %w", err)
	}
	if len(a.Mounts) == 0 {
		return errors.New("no mounts")
	}
	seen := make(map[character.MountID]bool, len(a.Mounts))
	for i, m := range a.Mounts {
		if m.Mount == "" {
			return fmt.Errorf("mount %d has empty ID", i)
		}
		if seen[m.Mount] {
			return fmt.Errorf("duplicate mount %q", m.Mount)
		}
		seen[m.Mount] = true
		if !knownMounts[m.Mount] {
			return fmt.Errorf("unknown mount %q", m.Mount)
		}
		if !m.Local.IsFinite() {
			return fmt.Errorf("mount %q has non-finite local transform", m.Mount)
		}
	}
	if a.UseClip != "" && !knownClips[a.UseClip] {
		return fmt.Errorf("unknown use clip %q", a.UseClip)
	}
	return nil
}

func validateStateActor(actor *StateActor) error {
	if actor == nil {
		return nil
	}
	if actor.Model == nil {
		return errors.New("actor: nil model")
	}
	if err := actor.Model.Validate(); err != nil {
		return fmt.Errorf("actor model: %w", err)
	}
	if len(actor.ClipOrder) == 0 {
		return errors.New("actor: no clips")
	}
	seenClips := make(map[animation.ClipID]bool, len(actor.ClipOrder))
	for _, cid := range actor.ClipOrder {
		if cid == "" {
			return errors.New("actor: empty clip ID")
		}
		if seenClips[cid] {
			return fmt.Errorf("actor: duplicate clip %q", cid)
		}
		seenClips[cid] = true
		if _, ok := actor.Model.Clips[cid]; !ok {
			return fmt.Errorf("actor: unknown clip %q", cid)
		}
	}
	seenMounts := make(map[character.MountID]bool, len(actor.Mounts))
	for _, mid := range actor.Mounts {
		if mid == "" {
			return errors.New("actor: empty mount ID")
		}
		if seenMounts[mid] {
			return fmt.Errorf("actor: duplicate mount %q", mid)
		}
		seenMounts[mid] = true
		if _, ok := actor.Model.Mount(mid); !ok {
			return fmt.Errorf("actor: unknown mount %q", mid)
		}
	}
	if len(actor.Visible) == 0 {
		return errors.New("actor: no visible windows")
	}
	for i, w := range actor.Visible {
		if !isFinite(w.Start) || !isFinite(w.End) || w.Start < 0 || w.Start >= w.End || w.End > 1 {
			return fmt.Errorf("actor: window %d has invalid range [%v,%v]", i, w.Start, w.End)
		}
		if !isFinite(w.FadeIn) || !isFinite(w.FadeOut) || w.FadeIn < 0 || w.FadeOut < 0 {
			return fmt.Errorf("actor: window %d has invalid fade (%v,%v)", i, w.FadeIn, w.FadeOut)
		}
	}
	return nil
}

func validateStateAsset(a StateAsset) error {
	if a.ID == "" {
		return errors.New("empty asset ID")
	}
	if strings.TrimSpace(a.NameKey) == "" {
		return errors.New("empty name key")
	}
	if strings.TrimSpace(a.PreviewGroup) == "" {
		return errors.New("empty preview group")
	}
	if len(a.Parts) == 0 {
		return errors.New("no stage meshes")
	}
	if err := a.Timeline.Validate(); err != nil {
		return fmt.Errorf("timeline: %w", err)
	}
	if len(a.Timeline.Parts) != len(a.Parts) {
		return fmt.Errorf("%d stage meshes vs %d timeline parts", len(a.Parts), len(a.Timeline.Parts))
	}
	parts := make(map[animation.PartID]StateStageMesh, len(a.Parts))
	for i, sm := range a.Parts {
		if sm.Part == "" {
			return fmt.Errorf("stage mesh %d has empty part ID", i)
		}
		if sm.Stage == "" {
			return fmt.Errorf("stage mesh %q has empty stage", sm.Part)
		}
		if _, dup := parts[sm.Part]; dup {
			return fmt.Errorf("duplicate stage mesh part %q", sm.Part)
		}
		if err := validateMesh(sm.Mesh); err != nil {
			return fmt.Errorf("stage mesh %q: %w", sm.Part, err)
		}
		if sm.Ephemeral && !stageEndsBeforeDone(a.Timeline, sm.Part) {
			return fmt.Errorf("ephemeral stage part %q must end before progress 1", sm.Part)
		}
		if !validStateSurface(sm.Surface) {
			return fmt.Errorf("stage mesh %q has unknown surface %q", sm.Part, sm.Surface)
		}
		parts[sm.Part] = sm
	}
	for _, tp := range a.Timeline.Parts {
		if _, ok := parts[tp.Part]; !ok {
			return fmt.Errorf("timeline part %q has no stage mesh", tp.Part)
		}
	}
	mounts := make(map[string]bool, len(a.Mounts))
	for i, mt := range a.Mounts {
		if mt.ID == "" {
			return fmt.Errorf("mount %d has empty ID", i)
		}
		if mounts[mt.ID] {
			return fmt.Errorf("duplicate mount %q", mt.ID)
		}
		mounts[mt.ID] = true
		if _, ok := parts[mt.Parent]; !ok {
			return fmt.Errorf("mount %q has unknown parent %q", mt.ID, mt.Parent)
		}
		if !mt.Offset.IsFinite() {
			return fmt.Errorf("mount %q has non-finite offset", mt.ID)
		}
	}
	if a.Idle != nil {
		if err := a.Idle.Validate(); err != nil {
			return fmt.Errorf("idle: %w", err)
		}
		for _, tr := range a.Idle.Tracks {
			if _, ok := parts[tr.Part]; !ok {
				return fmt.Errorf("idle clip %q targets undeclared part %q", a.Idle.ID, tr.Part)
			}
		}
	}
	if len(a.Anchors) == 0 {
		return errors.New("no state anchors")
	}
	states := make(map[string]bool, len(a.Anchors))
	for i, an := range a.Anchors {
		if strings.TrimSpace(an.State) == "" {
			return fmt.Errorf("state anchor %d has empty state", i)
		}
		if states[an.State] {
			return fmt.Errorf("duplicate state anchor %q", an.State)
		}
		states[an.State] = true
		if !isFinite(an.Progress) || an.Progress < 0 || an.Progress > 1 {
			return fmt.Errorf("state anchor %q has invalid progress %v", an.State, an.Progress)
		}
	}
	durations := make(map[string]bool, len(a.Durations))
	for i, d := range a.Durations {
		if strings.TrimSpace(d.State) == "" {
			return fmt.Errorf("state duration %d has empty state", i)
		}
		if durations[d.State] {
			return fmt.Errorf("duplicate state duration %q", d.State)
		}
		durations[d.State] = true
		if !isFinite(d.Seconds) || d.Seconds <= 0 {
			return fmt.Errorf("state duration %q has invalid seconds %v", d.State, d.Seconds)
		}
	}
	for i, ref := range a.Contents {
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("content reference %d is empty", i)
		}
	}
	if err := validateStateActor(a.Actor); err != nil {
		return err
	}
	return nil
}
