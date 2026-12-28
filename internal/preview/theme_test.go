package preview

import (
	"testing"

	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/theme/proof"
)

func testAnimatedSceneWithThemeUsesThemeAndKeepsLayout(t *testing.T) {
	valley := AnimatedSceneWithTheme(7, SeasonSpring, CategoryMixed, kit.ValleyBundle()).Static
	proofScene := AnimatedSceneWithTheme(7, SeasonSpring, CategoryMixed, proof.Bundle()).Static
	if len(valley) != len(proofScene) {
		t.Fatalf("theme changed preview batch count: %d vs %d", len(valley), len(proofScene))
	}
	sameLayout := true
	for i := range valley {
		if valley[i].Label != proofScene[i].Label || len(valley[i].Transforms) != len(proofScene[i].Transforms) {
			sameLayout = false
			break
		}
	}
	if !sameLayout {
		t.Fatal("proof theme changed preview specimen layout")
	}
	changed := false
	for i := range valley {
		if len(valley[i].Colors) != len(proofScene[i].Colors) {
			t.Fatal("theme changed instance color count")
		}
		for j := range valley[i].Colors {
			if valley[i].Colors[j] != proofScene[i].Colors[j] {
				changed = true
				break
			}
		}
		if changed {
			break
		}
	}
	if !changed {
		t.Fatal("proof theme produced the same preview colors as valley")
	}
}

func testAnimatedSceneWithThemeUsesThemeNaturalMesh(t *testing.T) {
	valley := AnimatedSceneWithTheme(7, SeasonSpring, CategorySample, kit.ValleyBundle()).Static
	proofScene := AnimatedSceneWithTheme(7, SeasonSpring, CategorySample, proof.Bundle()).Static
	want := packMesh(proof.Bundle().Natural.Broadleaf[0])
	found := false
	for _, b := range proofScene {
		if b.Label == "tree" && !different(packMesh(b.Mesh), want) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("proof scene does not use the theme's overridden broadleaf mesh")
	}
	for _, b := range valley {
		if b.Label == "tree" && !different(packMesh(b.Mesh), want) {
			t.Fatal("valley scene unexpectedly used the proof broadleaf override")
		}
	}
}

func TestAnimatedSceneWithThemeContracts(t *testing.T) {
	t.Run("AnimatedSceneWithThemeUsesThemeAndKeepsLayout", testAnimatedSceneWithThemeUsesThemeAndKeepsLayout)
	t.Run("AnimatedSceneWithThemeUsesThemeNaturalMesh", testAnimatedSceneWithThemeUsesThemeNaturalMesh)
}
