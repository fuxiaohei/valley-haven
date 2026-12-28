package render

import (
	"testing"

	"valleyhaven/internal/mapgen"
	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/theme/proof"
)

func TestThemeFoliageClassIgnoresDisplayColour(t *testing.T) {
	blueBlossom := &mapgen.Tree{
		Kind:    mapgen.TreeBroadleaf,
		Color:   [3]float32{0.10, 0.20, 0.85},
		Foliage: mapgen.FoliageBlossom,
	}
	if !isSpringBlossomTree(blueBlossom) {
		t.Fatal("blue-recoloured blossom tree lost its spring petals")
	}
	if !isWarmAutumnTree(&mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.1, 0.2, 0.9}, Foliage: mapgen.FoliageGold}) {
		t.Fatal("cyan-recoloured autumn tree lost its leaf source")
	}
	if isWarmAutumnTree(&mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.95, 0.55, 0.15}, Foliage: mapgen.FoliageGreen}) {
		t.Fatal("orange-displayed green tree became an autumn source")
	}
	// Legacy fixtures without a class still use the original colour rule.
	if !isSpringBlossomTree(&mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.96, 0.84, 0.85}}) {
		t.Fatal("legacy blossom fixture was rejected")
	}
}

func TestThemeSourceKeyUsesStableTint(t *testing.T) {
	a := &mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.1, 0.2, 0.9}, SourceColor: [3]float32{0.9, 0.8, 0.7}}
	b := &mapgen.Tree{Kind: mapgen.TreeBroadleaf, Color: [3]float32{0.9, 0.1, 0.1}, SourceColor: [3]float32{0.9, 0.8, 0.7}}
	if treeSourceKey(a) != treeSourceKey(b) {
		t.Fatal("display colour changed the stable tree source key")
	}
	b.SourceColor[0] = 0.8
	if treeSourceKey(a) == treeSourceKey(b) {
		t.Fatal("different source tints share a source key")
	}
}

func TestMaterialPatchesFailClosed(t *testing.T) {
	got, err := applyMaterialPatches("a b a", []kit.SourcePatch{{Old: "b", New: "c"}})
	if err != nil || got != "a c a" {
		t.Fatalf("single patch = %q, %v", got, err)
	}
	if _, err := applyMaterialPatches("a b a", []kit.SourcePatch{{Old: "a", New: "x"}}); err == nil {
		t.Fatal("duplicate source snippet did not fail")
	}
	if _, err := applyMaterialPatches("a b", []kit.SourcePatch{{Old: "missing", New: "x"}}); err == nil {
		t.Fatal("missing source snippet did not fail")
	}
	// The proof profile's glass patch must apply to the real valley shader
	// exactly once; other proof profiles must not alter the default source.
	proofRenderer := &Renderer{}
	proofRenderer.SetTheme(proof.Bundle())
	if _, err := proofRenderer.materialPropsSource(propModeGeneral); err != nil {
		t.Fatalf("proof theme material source failed: %v", err)
	}
	valleyRenderer := &Renderer{}
	if got, err := valleyRenderer.materialPropsSource(propModeGeneral); err != nil || got != propsWGSL {
		t.Fatal("valley material changed without patches")
	}
}
