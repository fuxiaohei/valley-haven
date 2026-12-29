// Package kit defines the non-GPU side of a theme: the asset providers and
// material description that the render layer consumes. Themes assemble a
// Bundle; render owns the real GPU objects built from it.
package kit

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/build"
	"valleyhaven/internal/character"
	"valleyhaven/internal/mesh"
	"valleyhaven/internal/theme"
)

// CrownExtent is one broadleaf variant's measured outer canopy, in model
// space before the instance transform. Falling leaves and canopy shade use
// the same numbers the active theme renders.
type CrownExtent struct {
	Top    float32
	Radius float32
}

// NaturalSet holds the complete natural-prop mesh surface for one theme.
// Detail meshes are the near LOD; an asset may reuse the far mesh there.
type NaturalSet struct {
	Broadleaf []*mesh.PropMesh
	// BroadleafDetail / ConiferDetail are the near-camera LOD0 trees;
	// BroadleafFar / ConiferFar are the compact overview LOD2 trees. Both
	// must keep the variant count and crown envelope of their base set.
	BroadleafDetail []*mesh.PropMesh
	BroadleafFar    []*mesh.PropMesh
	Conifer         []*mesh.PropMesh
	ConiferDetail   []*mesh.PropMesh
	ConiferFar      []*mesh.PropMesh
	Bush            []*mesh.PropMesh
	BushDetail      []*mesh.PropMesh
	Rock            []*mesh.PropMesh
	RockDetail      []*mesh.PropMesh
	Grass           *mesh.PropMesh
	GrassDetail     *mesh.PropMesh
	Flower          *mesh.PropMesh
	FlowerDetail    *mesh.PropMesh
	Stalk           *mesh.PropMesh
	Crowns          []CrownExtent
}

// StructureSet owns the building-side geometry. All geometry must keep the
// yard polygon, shared gate, short path and footprint rules from internal/build.
type StructureSet struct {
	// AppendYard appends one yard in world space at the requested LOD.
	AppendYard func(dst *mesh.PropMesh, st *build.Structure, heightAt func(float32, float32) float32, detail bool)
	// FenceMesh builds a closed field fence around poly. Shared-yard gates
	// are part of AppendYard, matching the existing buildmesh API.
	FenceMesh func(poly [][2]float32, heightAt func(float32, float32) float32, detail bool) *mesh.PropMesh
	// FencePosts returns the post centres used for contact feet and shadows.
	FencePosts func(poly [][2]float32, heightAt func(float32, float32) float32, detail bool, gates ...build.YardGateInfo) []math3d.Vec3
	// Wheat returns the clump variants for one crop stage.
	Wheat func(stage build.CropStage) []*mesh.PropMesh
}

// BuildingStageMesh is one procedural stage component of a building asset.
// Part matches a StageTimeline part; Ephemeral parts (blueprint lines,
// scaffolding) are shown only during construction and are not part of the
// finished mesh.
type BuildingStageMesh struct {
	Part      animation.PartID
	Stage     animation.StageID
	Mesh      *mesh.PropMesh
	Ephemeral bool
}

// BuildingMount is a named attachment point on a building stage part for
// later moving components (sails, signs, tarps, hanging lanterns...).
type BuildingMount struct {
	ID     string
	Parent animation.PartID
	Offset animation.Transform
}

// BuildingAsset is the theme-facing description of one building: finished
// LOD0 mesh, construction/upgrade stage meshes with a shared stage timeline,
// and moving-part mounts. It is pure data (no GPU objects).
type BuildingAsset struct {
	ID       string
	Finished *mesh.PropMesh
	Stages   []BuildingStageMesh
	Timeline animation.StageTimeline
	Mounts   []BuildingMount
}

// BuildingSet provides gameplay building assets by stable asset ID.
type BuildingSet struct {
	IDs    []string
	Lookup func(id string) (BuildingAsset, bool)
}

// Find safely looks up a building asset; a nil Lookup returns not found.
func (s BuildingSet) Find(id string) (BuildingAsset, bool) {
	if s.Lookup == nil {
		return BuildingAsset{}, false
	}
	return s.Lookup(id)
}

// ItemSet provides tool/item asset metadata by stable asset ID. LookupAsset
// is the 0.3.1 metadata query; Lookup preserves the 0.3.0 mesh-only query
// entry used by Find.
type ItemSet struct {
	IDs         []string
	Lookup      func(id string) (*mesh.PropMesh, bool)
	LookupAsset func(id string) (ItemAsset, bool)
}

// Find safely looks up an item mesh. It keeps the 0.3.0 mesh query: a legacy
// Lookup wins, otherwise the metadata asset's mesh is returned.
func (s ItemSet) Find(id string) (*mesh.PropMesh, bool) {
	if s.Lookup != nil {
		return s.Lookup(id)
	}
	if a, ok := s.Asset(id); ok {
		return a.Mesh, true
	}
	return nil, false
}

// CharacterSet provides resident/livestock character models (parts, mounts
// and clips) by stable asset ID.
type CharacterSet struct {
	IDs    []string
	Lookup func(id string) (*character.Model, bool)
}

// Find safely looks up a character model; a nil Lookup returns not found.
func (s CharacterSet) Find(id string) (*character.Model, bool) {
	if s.Lookup == nil {
		return nil, false
	}
	return s.Lookup(id)
}

// MaterialProfile describes how the render layer should shade a theme.
// It intentionally carries no GPU objects: render compiles and owns them.
type MaterialProfile struct {
	ID      string
	Version uint32
	// Base WGSL for each surface family. Valley fills them with the 0.2.5
	// sources moved into the theme layer; a theme can supply a different base.
	TerrainWGSL string
	PropsWGSL   string
	WaterWGSL   string
	PostWGSL    string
	// Patches are WGSL source fragments applied to the base recipe before
	// compilation. Each Old snippet must occur exactly once; the render layer
	// owns compilation and GPU objects. Empty fields fall back to valley only
	// for legacy fixtures, never for a catalog-resolved bundle.
	PropsPatches   []SourcePatch
	TerrainPatches []SourcePatch
	WaterPatches   []SourcePatch
	PostPatches    []SourcePatch
}

// SourcePatch replaces one exact WGSL fragment. Keeping the shared recipe
// and patching the style-owned expression avoids forking the whole shader.
type SourcePatch struct {
	Old string
	New string
}

// Bundle is the complete, immutable description of one visual theme.
type Bundle struct {
	ID         theme.ID
	NameKey    string // app string key; the app localizes it
	Palette    theme.Palette
	Natural    NaturalSet
	Structures StructureSet
	Buildings  BuildingSet
	Items      ItemSet
	Characters CharacterSet
	// Nodes/Stockpiles are 0.3.1 state-asset slots. Nodes is required since
	// step 10 (8 resource nodes + 3 prey habitats); Stockpiles is required
	// since step 12 (8 stockpiles). Both slots must be complete and valid;
	// a zero-value StateSet is still always safe to query.
	Nodes      StateSet
	Stockpiles StateSet
	Materials  MaterialProfile
	UI         theme.UISkin
}

// Validate reports the first incomplete slot with enough context to locate the
// bad theme. It checks descriptions only: no GPU work and no mesh building.
func (b Bundle) Validate() error {
	if strings.TrimSpace(string(b.ID)) == "" {
		return errors.New("theme: empty ID")
	}
	if b.Palette.IsZero() {
		return fmt.Errorf("theme %q: empty palette", b.ID)
	}
	for season := 1; season <= 6; season++ {
		if b.Palette.Ground[season] == (theme.GroundPalette{}) {
			return fmt.Errorf("theme %q: season %d has no ground palette", b.ID, season)
		}
		if len(b.Palette.GrassTufts[season]) == 0 {
			return fmt.Errorf("theme %q: season %d has no grass tuft palette", b.ID, season)
		}
		if len(b.Palette.FlowerGroups[season]) == 0 || len(b.Palette.StalkColors[season]) == 0 || len(b.Palette.BushColors[season]) == 0 || len(b.Palette.Conifers[season]) == 0 || len(b.Palette.Reeds[season]) == 0 {
			return fmt.Errorf("theme %q: season %d has an incomplete vegetation palette", b.ID, season)
		}
		if missing := missingFoliageSlot(b.Palette.Foliage[season], season); missing != "" {
			return fmt.Errorf("theme %q: season %d has no %s foliage palette", b.ID, season, missing)
		}
		for i, group := range b.Palette.FlowerGroups[season] {
			if len(group) == 0 {
				return fmt.Errorf("theme %q: season %d flower group %d is empty", b.ID, season, i)
			}
		}
		if b.Palette.Preview[season] == (theme.PreviewPalette{}) || b.Palette.Farm[season] == (theme.FarmPalette{}) {
			return fmt.Errorf("theme %q: season %d has no preview or farm palette", b.ID, season)
		}
	}
	if len(b.Palette.UplandRocks) == 0 || len(b.Palette.BankRocks) == 0 || b.Palette.RockGain == (theme.Ramp{}) {
		return fmt.Errorf("theme %q: incomplete rock palette", b.ID)
	}
	for _, slot := range []struct {
		name string
		mesh []*mesh.PropMesh
	}{
		{"broadleaf", b.Natural.Broadleaf},
		{"broadleaf detail", b.Natural.BroadleafDetail},
		{"broadleaf far", b.Natural.BroadleafFar},
		{"conifer", b.Natural.Conifer},
		{"conifer detail", b.Natural.ConiferDetail},
		{"conifer far", b.Natural.ConiferFar},
		{"bush", b.Natural.Bush},
		{"bush detail", b.Natural.BushDetail},
		{"rock", b.Natural.Rock},
		{"rock detail", b.Natural.RockDetail},
	} {
		if len(slot.mesh) == 0 {
			return fmt.Errorf("theme %q: missing %s mesh", b.ID, slot.name)
		}
		for i, m := range slot.mesh {
			if err := validateMesh(m); err != nil {
				return fmt.Errorf("theme %q: %s[%d]: %w", b.ID, slot.name, i, err)
			}
		}
	}
	if len(b.Natural.BroadleafDetail) != len(b.Natural.Broadleaf) {
		return fmt.Errorf("theme %q: broadleaf detail variants %d != base variants %d", b.ID, len(b.Natural.BroadleafDetail), len(b.Natural.Broadleaf))
	}
	if len(b.Natural.BroadleafFar) != len(b.Natural.Broadleaf) {
		return fmt.Errorf("theme %q: broadleaf far variants %d != base variants %d", b.ID, len(b.Natural.BroadleafFar), len(b.Natural.Broadleaf))
	}
	if len(b.Natural.ConiferDetail) != len(b.Natural.Conifer) {
		return fmt.Errorf("theme %q: conifer detail variants %d != base variants %d", b.ID, len(b.Natural.ConiferDetail), len(b.Natural.Conifer))
	}
	if len(b.Natural.ConiferFar) != len(b.Natural.Conifer) {
		return fmt.Errorf("theme %q: conifer far variants %d != base variants %d", b.ID, len(b.Natural.ConiferFar), len(b.Natural.Conifer))
	}
	if len(b.Natural.Crowns) != len(b.Natural.Broadleaf) {
		return fmt.Errorf("theme %q: crown extents %d != broadleaf variants %d", b.ID, len(b.Natural.Crowns), len(b.Natural.Broadleaf))
	}
	for i, c := range b.Natural.Crowns {
		if c.Top <= 0 || c.Radius <= 0 {
			return fmt.Errorf("theme %q: broadleaf crown[%d] has non-positive extent", b.ID, i)
		}
	}
	for _, slot := range []struct {
		name string
		m    *mesh.PropMesh
	}{
		{"grass", b.Natural.Grass},
		{"grass detail", b.Natural.GrassDetail},
		{"flower", b.Natural.Flower},
		{"flower detail", b.Natural.FlowerDetail},
		{"stalk", b.Natural.Stalk},
	} {
		if err := validateMesh(slot.m); err != nil {
			return fmt.Errorf("theme %q: %s: %w", b.ID, slot.name, err)
		}
	}
	if b.Structures.AppendYard == nil || b.Structures.FenceMesh == nil || b.Structures.FencePosts == nil || b.Structures.Wheat == nil {
		return fmt.Errorf("theme %q: incomplete structure provider", b.ID)
	}
	for _, stage := range []build.CropStage{build.CropGrowing, build.CropFull, build.CropHarvest, build.CropWithered} {
		meshes := b.Structures.Wheat(stage)
		if len(meshes) == 0 {
			return fmt.Errorf("theme %q: wheat stage %d has no variants", b.ID, stage)
		}
		for i, m := range meshes {
			if err := validateMesh(m); err != nil {
				return fmt.Errorf("theme %q: wheat stage %d variant %d: %w", b.ID, stage, i, err)
			}
		}
	}
	if err := validateAssetProviders(b); err != nil {
		return err
	}
	if b.Materials.ID == "" {
		return fmt.Errorf("theme %q: missing material profile ID", b.ID)
	}
	if b.Materials.Version == 0 {
		return fmt.Errorf("theme %q: material profile has no version", b.ID)
	}
	if b.Materials.TerrainWGSL == "" || b.Materials.PropsWGSL == "" || b.Materials.WaterWGSL == "" || b.Materials.PostWGSL == "" {
		return fmt.Errorf("theme %q: incomplete material profile WGSL", b.ID)
	}
	if !b.UI.Complete {
		return fmt.Errorf("theme %q: incomplete UI skin (Complete marker is false)", b.ID)
	}
	for name, patches := range map[string][]SourcePatch{
		"props": b.Materials.PropsPatches, "terrain": b.Materials.TerrainPatches,
		"water": b.Materials.WaterPatches, "post": b.Materials.PostPatches,
	} {
		for i, p := range patches {
			if p.Old == "" {
				return fmt.Errorf("theme %q: %s material patch %d has empty source", b.ID, name, i)
			}
		}
	}
	return nil
}

// missingFoliageSlot names the first display slot a generated tree can pick
// in this season. Only slots the generator actually reaches are required;
// unused palette fields are allowed to stay empty.
// Season numbers mirror mapgen.Season*; theme/kit cannot import mapgen because
// mapgen tests validate against proof/kit.
func missingFoliageSlot(f theme.FoliagePalette, season int) string {
	check := func(name string, colors []uint32) string {
		if len(colors) == 0 {
			return name
		}
		return ""
	}
	switch season {
	case 4: // SeasonSpring (keep in sync with mapgen; importing mapgen here would cycle)
		for _, slot := range []struct {
			name string
			c    []uint32
		}{{"green", f.Green}, {"blossom", f.Blossom}, {"chartreuse", f.Chartreuse}} {
			if name := check(slot.name, slot.c); name != "" {
				return name
			}
		}
	case 1: // SeasonSummer
		if name := check("green", f.Green); name != "" {
			return name
		}
		return check("gold", f.Gold)
	case 2, 3: // SeasonEarly, SeasonLate
		for _, slot := range []struct {
			name string
			c    []uint32
		}{{"green", f.Green}, {"gold", f.Gold}, {"rust", f.Rust}} {
			if name := check(slot.name, slot.c); name != "" {
				return name
			}
		}
	case 5: // SeasonEarlyWinter
		for _, slot := range []struct {
			name string
			c    []uint32
		}{{"sage", f.Sage}, {"straw", f.Straw}, {"faded rust", f.FadedRust}} {
			if name := check(slot.name, slot.c); name != "" {
				return name
			}
		}
	case 6: // SeasonDeepWinter
		if name := check("snow", f.Snow); name != "" {
			return name
		}
		return check("copper", f.Copper)
	}
	return ""
}

func validateAssetProviders(b Bundle) error {
	if b.Buildings.Lookup == nil {
		return fmt.Errorf("theme %q: missing building provider", b.ID)
	}
	if len(b.Buildings.IDs) == 0 {
		return fmt.Errorf("theme %q: building provider has no assets", b.ID)
	}
	seenBuildings := make(map[string]bool, len(b.Buildings.IDs))
	for _, id := range b.Buildings.IDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("theme %q: building provider has empty asset ID", b.ID)
		}
		if seenBuildings[id] {
			return fmt.Errorf("theme %q: building %q listed twice", b.ID, id)
		}
		seenBuildings[id] = true
		asset, ok := b.Buildings.Find(id)
		if !ok {
			return fmt.Errorf("theme %q: building %q missing from provider", b.ID, id)
		}
		if asset.ID != id {
			return fmt.Errorf("theme %q: building %q provider returned ID %q", b.ID, id, asset.ID)
		}
		if err := validateBuildingAsset(asset); err != nil {
			return fmt.Errorf("theme %q: building %q: %w", b.ID, id, err)
		}
	}
	if b.Characters.Lookup == nil {
		return fmt.Errorf("theme %q: missing character provider", b.ID)
	}
	if len(b.Characters.IDs) == 0 {
		return fmt.Errorf("theme %q: character provider has no assets", b.ID)
	}
	seenCharacters := make(map[string]bool, len(b.Characters.IDs))
	knownMounts := make(map[character.MountID]bool)
	knownClips := make(map[animation.ClipID]bool)
	for _, id := range b.Characters.IDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("theme %q: character provider has empty asset ID", b.ID)
		}
		if seenCharacters[id] {
			return fmt.Errorf("theme %q: character %q listed twice", b.ID, id)
		}
		seenCharacters[id] = true
		model, ok := b.Characters.Find(id)
		if !ok {
			return fmt.Errorf("theme %q: character %q missing from provider", b.ID, id)
		}
		if model == nil {
			return fmt.Errorf("theme %q: character %q returned nil model", b.ID, id)
		}
		if model.ID != id {
			return fmt.Errorf("theme %q: character %q provider returned model ID %q", b.ID, id, model.ID)
		}
		if err := model.Validate(); err != nil {
			return fmt.Errorf("theme %q: character %q: %w", b.ID, id, err)
		}
		if len(model.Clips) < 4 {
			return fmt.Errorf("theme %q: character %q has %d clips, want at least 4", b.ID, id, len(model.Clips))
		}
		for cid, c := range model.Clips {
			if !isFinite(c.Duration) || c.Duration <= 0 {
				return fmt.Errorf("theme %q: character %q clip %q has invalid duration %v", b.ID, id, cid, c.Duration)
			}
			knownClips[cid] = true
		}
		for _, mt := range model.Mounts {
			knownMounts[mt.ID] = true
		}
	}
	if b.Items.LookupAsset == nil {
		return fmt.Errorf("theme %q: missing item provider", b.ID)
	}
	if len(b.Items.IDs) == 0 {
		return fmt.Errorf("theme %q: item provider has no assets", b.ID)
	}
	seenItems := make(map[string]bool, len(b.Items.IDs))
	for _, id := range b.Items.IDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("theme %q: item provider has empty asset ID", b.ID)
		}
		if seenItems[id] {
			return fmt.Errorf("theme %q: item %q listed twice", b.ID, id)
		}
		seenItems[id] = true
		asset, ok := b.Items.Asset(id)
		if !ok {
			return fmt.Errorf("theme %q: item %q missing from provider", b.ID, id)
		}
		if asset.ID != id {
			return fmt.Errorf("theme %q: item %q provider returned ID %q", b.ID, id, asset.ID)
		}
		if err := validateItemAsset(asset, knownMounts, knownClips); err != nil {
			return fmt.Errorf("theme %q: item %q: %w", b.ID, id, err)
		}
	}
	if err := validateStateSet(b, "node", b.Nodes, seenItems, true); err != nil {
		return err
	}
	if err := validateStateSet(b, "stockpile", b.Stockpiles, seenItems, true); err != nil {
		return err
	}
	return nil
}

// validateStateSet validates one state-asset slot. While no provider is
// registered (both IDs and Lookup empty) an optional slot may stay empty;
// once a provider exists its IDs, assets, anchors and content references must
// be complete. require makes the empty slot an error (Nodes from 0.3.1 step
// 10; Stockpiles from step 12). Node assets must expose the stable "full"
// and "depleted" anchors (so unknown states have a deterministic fallback) and
// depleted/regrow durations. Resource-only nodes additionally require the grow
// duration; prey habitat nodes carry an Actor with idle/startle/run clips and
// a regrow anchor instead. Stockpiles must expose empty(0)/half(.5)/full(1)
// anchors and add/remove durations; their content references are checked
// against the item provider below.
func validateStateSet(b Bundle, kind string, set StateSet, itemIDs map[string]bool, require bool) error {
	if set.Lookup == nil {
		if len(set.IDs) != 0 || require {
			return fmt.Errorf("theme %q: missing %s provider", b.ID, kind)
		}
		return nil
	}
	if len(set.IDs) == 0 {
		return fmt.Errorf("theme %q: %s provider has no assets", b.ID, kind)
	}
	seen := make(map[string]bool, len(set.IDs))
	for _, id := range set.IDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("theme %q: %s provider has empty asset ID", b.ID, kind)
		}
		if seen[id] {
			return fmt.Errorf("theme %q: %s %q listed twice", b.ID, kind, id)
		}
		seen[id] = true
		asset, ok := set.Find(id)
		if !ok {
			return fmt.Errorf("theme %q: %s %q missing from provider", b.ID, kind, id)
		}
		if asset.ID != id {
			return fmt.Errorf("theme %q: %s %q provider returned ID %q", b.ID, kind, id, asset.ID)
		}
		if err := validateStateAsset(asset); err != nil {
			return fmt.Errorf("theme %q: %s %q: %w", b.ID, kind, id, err)
		}
		if kind == "node" {
			for _, state := range []string{"full", "depleted"} {
				if _, ok := asset.Anchor(state); !ok {
					return fmt.Errorf("theme %q: %s %q: missing %q state anchor", b.ID, kind, id, state)
				}
			}
			for _, state := range []string{"depleted", "regrow"} {
				if _, ok := asset.Duration(state); !ok {
					return fmt.Errorf("theme %q: %s %q: missing %q state duration", b.ID, kind, id, state)
				}
			}
			if asset.Actor == nil {
				if _, ok := asset.Duration("grow"); !ok {
					return fmt.Errorf("theme %q: %s %q: missing %q state duration", b.ID, kind, id, "grow")
				}
			} else {
				if _, ok := asset.Anchor("regrow"); !ok {
					return fmt.Errorf("theme %q: %s %q: missing %q state anchor", b.ID, kind, id, "regrow")
				}
				for _, need := range []animation.ClipID{"idle", "startle", "run"} {
					found := false
					for _, got := range asset.Actor.ClipOrder {
						if got == need {
							found = true
							break
						}
					}
					if !found {
						return fmt.Errorf("theme %q: %s %q: actor missing %q clip", b.ID, kind, id, need)
					}
				}
			}
		}
		if kind == "stockpile" {
			for _, want := range []StateAnchor{
				{State: "empty", Progress: 0},
				{State: "half", Progress: .5},
				{State: "full", Progress: 1},
			} {
				got, ok := asset.Anchor(want.State)
				if !ok {
					return fmt.Errorf("theme %q: %s %q: missing %q state anchor", b.ID, kind, id, want.State)
				}
				if got.Progress != want.Progress {
					return fmt.Errorf("theme %q: %s %q: %s anchor progress = %v, want %v", b.ID, kind, id, want.State, got.Progress, want.Progress)
				}
			}
			for _, state := range []string{"add", "remove"} {
				if _, ok := asset.Duration(state); !ok {
					return fmt.Errorf("theme %q: %s %q: missing %q state duration", b.ID, kind, id, state)
				}
			}
		}
		for _, ref := range asset.Contents {
			if !itemIDs[ref] {
				return fmt.Errorf("theme %q: %s %q: content item %q missing from item provider", b.ID, kind, id, ref)
			}
		}
	}
	return nil
}

func validateBuildingAsset(a BuildingAsset) error {
	if a.ID == "" {
		return errors.New("empty asset ID")
	}
	if err := validateMesh(a.Finished); err != nil {
		return fmt.Errorf("finished mesh: %w", err)
	}
	if len(a.Stages) == 0 {
		return errors.New("no stage meshes")
	}
	if err := a.Timeline.Validate(); err != nil {
		return fmt.Errorf("timeline: %w", err)
	}
	if len(a.Timeline.Parts) != len(a.Stages) {
		return fmt.Errorf("%d stage meshes vs %d timeline parts", len(a.Stages), len(a.Timeline.Parts))
	}
	stages := make(map[animation.PartID]BuildingStageMesh, len(a.Stages))
	for i, sm := range a.Stages {
		if sm.Part == "" {
			return fmt.Errorf("stage mesh %d has empty part ID", i)
		}
		if sm.Stage == "" {
			return fmt.Errorf("stage mesh %q has empty stage", sm.Part)
		}
		if _, dup := stages[sm.Part]; dup {
			return fmt.Errorf("duplicate stage mesh part %q", sm.Part)
		}
		if err := validateMesh(sm.Mesh); err != nil {
			return fmt.Errorf("stage mesh %q: %w", sm.Part, err)
		}
		if sm.Ephemeral && !stageEndsBeforeDone(a.Timeline, sm.Part) {
			return fmt.Errorf("ephemeral stage part %q must end before progress 1", sm.Part)
		}
		stages[sm.Part] = sm
	}
	for _, tp := range a.Timeline.Parts {
		if _, ok := stages[tp.Part]; !ok {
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
		if _, ok := stages[mt.Parent]; !ok {
			return fmt.Errorf("mount %q has unknown parent %q", mt.ID, mt.Parent)
		}
		if !mt.Offset.IsFinite() {
			return fmt.Errorf("mount %q has non-finite offset", mt.ID)
		}
	}
	return nil
}

func stageEndsBeforeDone(tl animation.StageTimeline, part animation.PartID) bool {
	for _, tp := range tl.Parts {
		if tp.Part == part {
			return tp.End < 1
		}
	}
	return false
}

func isFinite(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func validateMesh(m *mesh.PropMesh) error {
	if m == nil {
		return errors.New("nil mesh")
	}
	if len(m.Vertices) == 0 || len(m.Indices) == 0 {
		return errors.New("empty mesh")
	}
	if len(m.Indices)%3 != 0 {
		return fmt.Errorf("index count %d is not a triangle list", len(m.Indices))
	}
	for _, idx := range m.Indices {
		if int(idx) >= len(m.Vertices) {
			return fmt.Errorf("index %d out of %d vertices", idx, len(m.Vertices))
		}
	}
	for i, v := range m.Vertices {
		for _, f := range []float32{
			v.Pos.X, v.Pos.Y, v.Pos.Z,
			v.Normal.X, v.Normal.Y, v.Normal.Z,
			v.Color.X, v.Color.Y, v.Color.Z, v.Color.W,
		} {
			if !isFinite(f) {
				return fmt.Errorf("vertex %d has non-finite component", i)
			}
		}
	}
	return nil
}
