package mapgen

import (
	"testing"
)

func TestGenerateProgressReportsMonotonicStages(t *testing.T) {
	var stages [4]bool
	last := float32(-1)
	events := 0
	m, ok := GenerateFullWithProgress(DefaultParams(), nil, func(p Progress) {
		events++
		if p.Fraction < last {
			t.Fatalf("progress went backwards: %v after %v", p.Fraction, last)
		}
		last = p.Fraction
		if p.Stage <= ProgressSurface {
			stages[p.Stage] = true
		}
	}, nil)
	if !ok || m == nil {
		t.Fatal("GenerateFullWithProgress failed")
	}
	for i, seen := range stages {
		if !seen {
			t.Fatalf("progress stage %d was never reported (events=%d)", i, events)
		}
	}
	if last < 0.9 || last > 1 {
		t.Fatalf("final progress = %v, want ~0.93", last)
	}
	if events < 10 {
		t.Fatalf("too few progress events: %d", events)
	}
	// Callbacks must not alter deterministic output.
	plain := Generate(DefaultParams())
	if len(m.Trees) != len(plain.Trees) || len(m.Albedo) != len(plain.Albedo) {
		t.Fatalf("progress build differs from Generate: trees %d/%d albedo %d/%d",
			len(m.Trees), len(plain.Trees), len(m.Albedo), len(plain.Albedo))
	}
}
