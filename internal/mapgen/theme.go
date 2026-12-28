package mapgen

import "valleyhaven/internal/theme"

// PaintOptions is the immutable visual input for one map generation job.
// Params stays theme-free: the same params and seed must build the same
// terrain, props, fields and roads for every paint configuration.
type PaintOptions struct {
	ThemeID theme.ID
	Palette theme.Palette
}

func resolvePaint(opts []PaintOptions) PaintOptions {
	if len(opts) == 0 || (opts[0].ThemeID == "" && opts[0].Palette.IsZero()) {
		return PaintOptions{ThemeID: theme.Valley, Palette: theme.ValleyPalette()}
	}
	p := opts[0]
	if p.Palette.IsZero() {
		p.Palette = theme.ValleyPalette()
	}
	if p.ThemeID == "" {
		p.ThemeID = theme.Valley
	}
	return p
}

// PaintPalette returns the palette stored on the map, or the valley baseline
// for hand-built test maps that predate the theme field.
func (m *Map) PaintPalette() theme.Palette {
	if m.Palette.IsZero() {
		return theme.ValleyPalette()
	}
	return m.Palette
}

func (m *Map) paintThemeID() theme.ID {
	if m.ThemeID == "" {
		return theme.Valley
	}
	return m.ThemeID
}

func (m *Map) paletteHash() uint64 {
	if m.PaletteHash != 0 {
		return m.PaletteHash
	}
	return m.PaintPalette().Hash()
}

func mapRGB(c theme.Ramp) rgb { return rgb{c[0], c[1], c[2]} }

// sourceColor returns the stable valley-palette tint used by render caches.
// Hand-built fixtures that predate SourceColor fall back to their Color.
func sourceColor(color, source [3]float32) [3]float32 {
	if source == ([3]float32{}) {
		return color
	}
	return source
}

func themedColorValue(hex uint32, jitter float32) [3]float32 {
	return [3]float32{
		clamp01(float32(hex>>16)/255 + jitter),
		clamp01(float32(hex>>8&255)/255 + jitter),
		clamp01(float32(hex&255)/255 + jitter),
	}
}

// pickThemedColor consumes exactly the same RNG draws as pickColor(slots):
// one index into the valley slot list and one jitter. The display colour is
// read from the theme's list at the same slot (wrapping if it is shorter);
// the returned source colour reproduces the original valley tint.
func pickThemedColor(r *rng, slots, display []uint32) (color, source [3]float32) {
	if len(slots) == 0 {
		if len(display) == 0 {
			return color, source
		}
		slots = display
	}
	if len(display) == 0 {
		display = slots
	}
	i := r.intn(len(slots))
	jitter := r.rangeFloat(-0.034, 0.034)
	return themedColorValue(display[i%len(display)], jitter), themedColorValue(slots[i], jitter)
}
