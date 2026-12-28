package catalog

import (
	"testing"

	"valleyhaven/internal/theme"
)

func TestSelectableListHidesProofByDefault(t *testing.T) {
	if len(Selectable(false)) != 1 || Selectable(false)[0].ID != theme.Valley {
		t.Fatalf("player list = %+v", Selectable(false))
	}
	if len(Selectable(true)) != 2 {
		t.Fatalf("development list = %+v", Selectable(true))
	}
}

func TestResolve(t *testing.T) {
	b, err := Resolve(theme.Valley)
	if err != nil || b.ID != theme.Valley {
		t.Fatalf("Resolve(valley) = %+v, %v", b.ID, err)
	}
	b, err = Resolve(theme.Proof)
	if err != nil || b.ID != theme.Proof || len(b.Materials.PropsPatches) == 0 {
		t.Fatalf("Resolve(proof) = %+v, %v", b.ID, err)
	}
	if _, err := Resolve("no-such-theme"); err == nil {
		t.Fatal("unknown theme resolved")
	}
}
