package render

import (
	"fmt"
	"strings"
	"sync"

	"valleyhaven/internal/theme/kit"
)

var valleyFallbackOnce = sync.OnceValue(kit.ValleyBundle)

// SetTheme replaces the immutable theme description used by the next asset
// upload/setup. Existing GPU objects are rebuilt by Setup as usual; this call
// never touches a live pipeline or the current map.
func (r *Renderer) SetTheme(bundle kit.Bundle) { r.theme = bundle }

// Theme returns the active theme description for diagnostics and fixtures.
func (r *Renderer) Theme() kit.Bundle { return r.theme }

func (r *Renderer) activeTheme() kit.Bundle {
	if r.theme.ID == "" && len(r.theme.Natural.Broadleaf) == 0 {
		return valleyFallbackOnce()
	}
	return r.theme
}

func (r *Renderer) activeStructures() kit.StructureSet {
	if r.yardStyleSet {
		return kit.ValleyStructuresForStyle(r.yardStyle)
	}
	return r.activeTheme().Structures
}

func (r *Renderer) structureCacheKey() string {
	if r.yardStyleSet {
		return fmt.Sprintf("valley-review:%v", r.yardStyle)
	}
	b := r.activeTheme()
	return fmt.Sprintf("%s:%d", b.ID, b.Materials.Version)
}

func applyMaterialPatches(src string, patches []kit.SourcePatch) (string, error) {
	for i, p := range patches {
		if p.Old == "" {
			return "", fmt.Errorf("material patch %d has empty source", i)
		}
		if n := strings.Count(src, p.Old); n != 1 {
			return "", fmt.Errorf("material patch %d: source occurs %d times, want 1", i, n)
		}
		src = strings.Replace(src, p.Old, p.New, 1)
	}
	return src, nil
}

func (r *Renderer) materialPropsSource(mode int) (string, error) {
	b := r.activeTheme()
	base := b.Materials.PropsWGSL
	if base == "" {
		base = propsWGSL
	}
	src, err := applyMaterialPatches(modeSource(base, propsModeMarker, mode), b.Materials.PropsPatches)
	if err != nil {
		return "", fmt.Errorf("theme %q/%s props: %w", b.ID, b.Materials.ID, err)
	}
	return src, nil
}

func (r *Renderer) materialTerrainSource() (string, error) {
	base := r.activeTheme().Materials.TerrainWGSL
	if base == "" {
		base = terrainWGSL
	}
	return applyMaterialPatches(base, r.activeTheme().Materials.TerrainPatches)
}

func (r *Renderer) materialWaterSource(mode int) (string, error) {
	b := r.activeTheme()
	base := b.Materials.WaterWGSL
	if base == "" {
		base = waterWGSL
	}
	return applyMaterialPatches(modeSource(base, waterModeMarker, mode), b.Materials.WaterPatches)
}

func (r *Renderer) materialPostSource() (string, error) {
	base := r.activeTheme().Materials.PostWGSL
	if base == "" {
		base = postWGSL
	}
	return applyMaterialPatches(base, r.activeTheme().Materials.PostPatches)
}

// Close releases every GPU resource owned by this renderer. Callers must stop
// drawing with it first; a theme switch commits the candidate renderer and
// then closes the old one at a frame boundary.
func (r *Renderer) Close() {
	if r == nil {
		return
	}
	r.closeAll()
	r.ready = false
	r.cx = nil
	r.dev = nil
}
