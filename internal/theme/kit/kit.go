// Package kit defines the non-GPU side of a theme: the asset providers and
// material description that the render layer consumes. Themes assemble a
// Bundle; render owns the real GPU objects built from it.
package kit

import (
	"errors"
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/build"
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
	return nil
}
