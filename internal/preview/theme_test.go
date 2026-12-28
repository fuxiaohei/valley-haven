package preview

import (
	"testing"

	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/theme/proof"
)

func TestSceneWithThemeUsesThemeAndKeepsLayout(t *testing.T) {
	valley := SceneWithTheme(7, SeasonSpring, CategoryMixed, kit.ValleyBundle())
	proofScene := SceneWithTheme(7, SeasonSpring, CategoryMixed, proof.Bundle())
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
