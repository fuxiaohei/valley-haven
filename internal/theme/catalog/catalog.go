// Package catalog maps stable theme IDs to assembled theme bundles. It is the
// only place that knows which built-in providers exist.
package catalog

import (
	"fmt"
	"sync"

	"valleyhaven/internal/theme"
	"valleyhaven/internal/theme/kit"
	"valleyhaven/internal/theme/proof"
)

// Descriptor is the cheap list entry settings can show without building meshes
// or compiling shaders.
type Descriptor struct {
	ID          theme.ID
	NameKey     string
	Development bool // not offered in player-facing settings unless dev mode is on
}

var descriptors = []Descriptor{
	{ID: theme.Valley, NameKey: "theme.valley"},
	{ID: theme.Proof, NameKey: "theme.proof", Development: true},
}

// List returns a copy of the registered descriptors.
func List() []Descriptor { return append([]Descriptor(nil), descriptors...) }

// Selectable returns descriptors the settings UI may offer. Development
// themes are only included when dev is true (the development/review build).
func Selectable(dev bool) []Descriptor {
	out := make([]Descriptor, 0, len(descriptors))
	for _, d := range descriptors {
		if d.Development && !dev {
			continue
		}
		// A registered-but-invalid provider is omitted rather than handed to
		// the settings picker; Resolve reports the validation error.
		if _, err := Resolve(d.ID); err != nil {
			continue
		}
		out = append(out, d)
	}
	return out
}

// Lookup returns the descriptor for id without building anything.
func Lookup(id theme.ID) (Descriptor, bool) {
	for _, d := range descriptors {
		if d.ID == id {
			return d, true
		}
	}
	return Descriptor{}, false
}

var (
	valleyOnce sync.Once
	valleyVal  kit.Bundle
	valleyErr  error
	proofOnce  sync.Once
	proofVal   kit.Bundle
	proofErr   error
)

// Resolve returns the immutable assembled bundle for id. Bundles are built
// lazily on first use and then shared read-only; callers must Clone a palette
// before changing it.
func Resolve(id theme.ID) (kit.Bundle, error) {
	switch id {
	case "", theme.Valley:
		valleyOnce.Do(func() {
			b := kit.ValleyBundle()
			if err := b.Validate(); err != nil {
				valleyErr = err
				return
			}
			valleyVal = b
		})
		if valleyErr != nil {
			return kit.Bundle{}, fmt.Errorf("theme %q failed validation: %w", theme.Valley, valleyErr)
		}
		return valleyVal, nil
	case theme.Proof:
		proofOnce.Do(func() {
			b := proof.Bundle()
			if err := b.Validate(); err != nil {
				proofErr = err
				return
			}
			proofVal = b
		})
		if proofErr != nil {
			return kit.Bundle{}, fmt.Errorf("theme %q failed validation: %w", theme.Proof, proofErr)
		}
		return proofVal, nil
	default:
		return kit.Bundle{}, fmt.Errorf("unknown theme %q", id)
	}
}
