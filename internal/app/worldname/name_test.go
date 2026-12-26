package worldname

import (
	"strings"
	"testing"
)

func TestWorldNameValidationAndFallback(t *testing.T) {
	if got, errKey := ValidateText("  晨雾小筑  "); errKey != "" || got != "晨雾小筑" {
		t.Fatalf("trimmed name = %q err=%q", got, errKey)
	}
	if _, errKey := ValidateText("   "); errKey != "newGame.nameEmpty" {
		t.Fatalf("blank name error = %q, want newGame.nameEmpty", errKey)
	}
	if got, errKey := ValidateText(strings.Repeat("谷", MaxRunes)); errKey != "" || got == "" {
		t.Fatalf("20-character name rejected: err=%q", errKey)
	}
	if _, errKey := ValidateText(strings.Repeat("谷", MaxRunes+1)); errKey != "newGame.nameTooLong" {
		t.Fatalf("21-character name error = %q, want newGame.nameTooLong", errKey)
	}
	for _, raw := range []string{"bad\nname", "bad\tname", "bad\x00name"} {
		if _, errKey := ValidateText(raw); errKey != "newGame.nameInvalid" {
			t.Fatalf("control name %q error = %q, want newGame.nameInvalid", raw, errKey)
		}
	}

	// Lock representative seed fallbacks so old saves and CLI worlds keep
	// their names if the ordered preset pool is ever edited.
	for _, tc := range []struct {
		seed uint64
		want string
	}{
		{0, "morningmist"},
		{27, "autumnleaf"},
		{39, "farview"},
		{40, "morningmist"},
		{427, "autumnleaf"},
	} {
		got := Fallback(tc.seed)
		if got.Key != tc.want || got.Custom != "" || !IsPresetKey(got.Key) {
			t.Fatalf("Fallback(%d) = %+v, want preset %q", tc.seed, got, tc.want)
		}
	}
	if Fallback(427) != Fallback(427) {
		t.Fatal("fallback world name is not deterministic")
	}

	// Pick uses only the supplied seed and skips excludeKey deterministically,
	// including wrap-around and the all-except-one fallback path.
	for _, tc := range []struct {
		seed   uint64
		excl   string
		expect string
	}{
		{0, "", "morningmist"},
		{0, "morningmist", "pinewatch"},
		{0, "pinewatch", "morningmist"},
		{5, "", "windbell"},
		{39, "farview", "morningmist"},
		{39, "morningmist", "farview"},
	} {
		if got := Pick(tc.seed, tc.excl); got.Key != tc.expect {
			t.Fatalf("Pick(%d, %q) = %+v, want %q", tc.seed, tc.excl, got, tc.expect)
		}
	}
}

func TestNormalizedNameAndZero(t *testing.T) {
	if got := (Name{Key: "morningmist", Custom: "ignored"}).Normalized(); got != (Name{Key: "morningmist"}) {
		t.Fatalf("preset normalized = %+v", got)
	}
	if got := (Name{Key: "not-a-preset", Custom: "  云间小筑 "}).Normalized(); got != (Name{Custom: "云间小筑"}) {
		t.Fatalf("custom normalized = %+v", got)
	}
	if got := (Name{Custom: "bad\nname"}).Normalized(); got != (Name{}) {
		t.Fatalf("invalid custom normalized = %+v, want zero", got)
	}
	if !(Name{}).IsZero() || !(Name{Custom: "   "}).IsZero() || (Name{Key: "morningmist"}).IsZero() {
		t.Fatal("IsZero mismatch")
	}
}

func TestWorldNamePoolKeys(t *testing.T) {
	keys := Keys()
	if len(keys) != 40 {
		t.Fatalf("world name pool has %d entries, want 40", len(keys))
	}
	seen := map[string]bool{}
	for _, key := range keys {
		if key == "" || seen[key] {
			t.Fatalf("duplicate or empty world name key %q", key)
		}
		seen[key] = true
	}
	// Keys returns a copy; mutating it must not alter the package pool.
	keys[0] = "mutated"
	if Keys()[0] != "morningmist" {
		t.Fatal("Keys exposed mutable package preset pool")
	}
}
