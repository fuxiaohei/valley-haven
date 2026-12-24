package render

import (
	"fmt"
	"strings"
)

// ShadowLayers selects which of the 0.1.6 shadow layers draw: contact
// darkening (trees, walls, posts standing in the turf), canopy shade and the
// moving directional projection stay independently switchable so art-review
// columns can isolate one factor at a time. This is test tooling picked via
// the test-only VALLEYHAVEN_SHADOW_LAYERS fixture; it is never a player
// setting or a save field: production always draws AllShadowLayers; the
// test fixtures read VALLEYHAVEN_SHADOW_LAYERS and call SetShadowLayers. The
// zero value draws nothing.
type ShadowLayers struct {
	Contact bool
	Shade   bool
	Dir     bool
}

// AllShadowLayers returns the production default: every layer on.
func AllShadowLayers() ShadowLayers {
	return ShadowLayers{Contact: true, Shade: true, Dir: true}
}

// ParseShadowLayers parses a comma-separated layer list such as
// "contact,shade,dir". An empty string means all layers; unknown names and
// duplicates are errors so a mistyped review run fails loudly instead of
// silently dropping a layer from its comparison.
func ParseShadowLayers(s string) (ShadowLayers, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return AllShadowLayers(), nil
	}
	var l ShadowLayers
	seen := map[string]bool{}
	for _, tok := range strings.Split(s, ",") {
		tok = strings.TrimSpace(tok)
		if seen[tok] {
			return ShadowLayers{}, fmt.Errorf("render: shadow layer %q listed twice in %q", tok, s)
		}
		seen[tok] = true
		switch tok {
		case "contact":
			l.Contact = true
		case "shade":
			l.Shade = true
		case "dir":
			l.Dir = true
		default:
			return ShadowLayers{}, fmt.Errorf("render: unknown shadow layer %q in %q (want contact, shade or dir)", tok, s)
		}
	}
	return l, nil
}

// String lists the enabled layers in fixed order, "none" when everything is
// off. Shot logs print this so every evidence frame records its layer set.
func (l ShadowLayers) String() string {
	var parts []string
	for _, p := range []struct {
		name string
		on   bool
	}{
		{"contact", l.Contact},
		{"shade", l.Shade},
		{"dir", l.Dir},
	} {
		if p.on {
			parts = append(parts, p.name)
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ",")
}

// SetShadowLayers stores the layer selection the draw pass gates on. It is
// plain configuration set before drawing; nothing re-creates resources for it.
func (r *Renderer) SetShadowLayers(l ShadowLayers) {
	r.shadowLayers, r.shadowLayersSet = l, true
}

// ShadowLayers reports the layer selection: all layers on until something
// calls SetShadowLayers explicitly.
func (r *Renderer) ShadowLayers() ShadowLayers {
	if !r.shadowLayersSet {
		return AllShadowLayers()
	}
	return r.shadowLayers
}

// DegradeReason reports a short explanation while the draw path runs reduced
// quality, "" at full quality. Art evidence logs record it so a degraded
// capture cannot masquerade as a full-quality one; the first reason tracked is
// a missing shadow pipeline (the 0.1.6 layers extend this as they land).
func (r *Renderer) DegradeReason() string {
	if r.shadowMaskPipe == nil || !r.shadowMaskPipe.Valid() {
		return "no-shadow-pipeline"
	}
	if r.shadowReceivePipe == nil || !r.shadowReceivePipe.Valid() {
		return "no-shadow-receive-pipeline"
	}
	if r.contactPipe == nil || !r.contactPipe.Valid() {
		return "no-contact-pipeline"
	}
	if r.shadowApplyPipe == nil || !r.shadowApplyPipe.Valid() {
		return "no-shadow-apply-pipeline"
	}
	if r.heightLayout == nil || r.shadeOffBG == nil || r.shadowMaskMapLayout == nil || r.shadowMaskSampleLayout == nil || r.shadowPatchVB == nil || r.shadowPatchIB == nil {
		return "no-shadow-resources"
	}
	return ""
}
