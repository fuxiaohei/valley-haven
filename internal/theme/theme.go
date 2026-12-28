// Package theme holds the pure-data description of a Valleyhaven visual
// theme. It deliberately has no NSGo, mesh, mapgen or render imports so the
// map generator can consume palettes without learning about themes' GPU side.
package theme

import (
	"encoding/binary"
	"hash/fnv"
	"math"
)

// ID is the stable identifier of a theme. Display names live in the app
// strings, never in the theme packages themselves.
type ID string

const (
	Valley ID = "valley"
	Proof  ID = "proof"
)

// Ramp is one sRGB colour in the 0..1 range. It is intentionally a plain
// array so pure-data packages stay free of core.Color / math3d types.
type Ramp [3]float32

// GroundPalette is the seasonal base coat used by the ground/albedo painter.
// Fields keep the paint semantics of the original groundStyle rather than
// their old hex values: dry/light/mid/lush/deep meadow bands, shore sand,
// underwater soil, rock strata, snow and the baked shade tint.
type GroundPalette struct {
	Dry, Light, Mid, Lush, Deep  Ramp
	Sand, WetSand, Under         Ramp
	RockLight, RockMid, RockDark Ramp
	Snow, SnowShade              Ramp
	DeepDrift, DeepHollow        Ramp
	ShadowTint                   [3]byte
}

// FoliagePalette holds the seasonal broadleaf colour families. Categories are
// selected by the existing grove-noise thresholds; only the colours change.
type FoliagePalette struct {
	Green      []uint32 // normal green canopy
	Blossom    []uint32 // spring blossom band
	Chartreuse []uint32 // spring tips
	Gold       []uint32 // summer/autumn warm canopy
	Rust       []uint32 // autumn rust canopy
	Sage       []uint32 // early-winter cold sage
	Straw      []uint32 // early-winter faded straw
	FadedRust  []uint32 // early-winter rust
	Snow       []uint32 // deep-winter snow canopy
	Copper     []uint32 // deep-winter copper leaves
}

// UISkin is the semantic interface palette. Field names mirror the shared
// ui tokens so the ui package can apply a snapshot without importing kit.
type UISkin struct {
	Paper, PaperLight, PanelBorder, BrownDeep, Brown, BrownMuted uint32
	Pine, PineLight, Mint, Accent, Gold, Brass, Track, DarkText  uint32

	// Settings panel named palette (dark teal shell, sage card, gold accents).
	SettingPanelDark, SettingPanel, SettingPanelLight uint32
	SettingCardTop, SettingCardBottom                 uint32
	SettingInk, SettingInkSoft                        uint32
	SettingLabel, SettingLabelMuted                   uint32
	SettingSidebarText, SettingSidebarMuted           uint32
	SettingGold, SettingGoldLight, SettingGoldDark    uint32
	SettingChip, SettingChipBorder, SettingTrack      uint32
	SettingTeal, SettingTealLight                     uint32

	// New-game setup page named palette.
	NGTitle, NGSubtitle, NGInner, NGCream, NGCreamLight       uint32
	NGChipBorder, NGDivider, NGInk, NGInkSoft, NGSelectedText uint32
	SeedBorder                                                uint32
	// Complete marks that every colour field was deliberately chosen. A
	// zero-valued UISkin is incomplete, while a complete skin may legally use
	// 0x000000 (black) for any field.
	Complete bool
}

// ValleyUISkin is the original 0.2.5 interface palette.
func ValleyUISkin() UISkin {
	return UISkin{
		Paper: 0xf6eedf, PaperLight: 0xfbf4e6, PanelBorder: 0x9a7750,
		BrownDeep: 0x5b3d26, Brown: 0x7a5a3a, BrownMuted: 0x8c6f50,
		Pine: 0x203d38, PineLight: 0x34564b, Mint: 0xc1d9bd,
		Accent: 0x47846a, Gold: 0xf4c665, Brass: 0xc39b54,
		Track: 0xe2d2b4, DarkText: 0x4a2f1a,

		SettingPanelDark: 0x1b3b34, SettingPanel: 0x294c43, SettingPanelLight: 0x3a6558,
		SettingCardTop: 0xa5b0a4, SettingCardBottom: 0x8a9b90,
		SettingInk: 0x24453c, SettingInkSoft: 0x35584d,
		SettingLabel: 0xf5f8ee, SettingLabelMuted: 0xdde8dd,
		SettingSidebarText: 0xd9e7dc, SettingSidebarMuted: 0xaac6b8,
		SettingGold: 0xf2cf82, SettingGoldLight: 0xf8e2a9, SettingGoldDark: 0xe4b65c,
		SettingChip: 0xf5efde, SettingChipBorder: 0x869d90, SettingTrack: 0x5d786d,
		SettingTeal: 0x4fb3a1, SettingTealLight: 0xa8e5cf,

		NGTitle: 0xf4c866, NGSubtitle: 0xc5dbce, NGInner: 0xd9d3c5,
		NGCream: 0xf5eee2, NGCreamLight: 0xfbf4e8, NGChipBorder: 0xc8b39a,
		NGDivider: 0x304f43, NGInk: 0x24493f, NGInkSoft: 0x356050,
		NGSelectedText: 0xf8e5af, SeedBorder: 0xc59b4d,
		Complete: true,
	}
}

// RoadPalette is the dirt-track paint ramp: light/mid/dark/deep soil and the
// worn threshold colour mixed near a yard gate.
type RoadPalette struct {
	Light, Mid, Dark, Deep, Wear Ramp
}

// YardPalette is the worn yard ground, wall-base ring, door trample and short
// path paint ramp.
type YardPalette struct {
	Tint, Ring, Trample, Path Ramp
}

// PreviewPalette is the title-screen diorama's compact seasonal colour set.
// It is intentionally separate from the in-map ground palette: the preview is
// a fixed exhibition scene tuned for a few specimens, not a piece of the map.
type PreviewPalette struct {
	BroadleafA, BroadleafB          uint32
	Conifer, Bush, Grass            uint32
	GroundA, GroundB, GroundC, Dirt uint32
}

// FarmPalette is the painted soil/crop underlay palette for one season.
type FarmPalette struct {
	BaseA, BaseB, Shade, Highlight, EdgeSoil, EdgeGreen Ramp
}

// Palette carries every base colour the map generator and its overlays paint.
// Season slots follow mapgen's season values: 1 summer, 2 early autumn,
// 3 late autumn, 4 spring, 5 early winter, 6 deep winter. Slot 0 is kept as a
// neutral fallback for hand-built maps and is never selected by Normalize.
// IsZero reports whether the foliage palette has no entries at all.
func (f FoliagePalette) IsZero() bool {
	return len(f.Green) == 0 && len(f.Blossom) == 0 && len(f.Chartreuse) == 0 && len(f.Gold) == 0 &&
		len(f.Rust) == 0 && len(f.Sage) == 0 && len(f.Straw) == 0 && len(f.FadedRust) == 0 &&
		len(f.Snow) == 0 && len(f.Copper) == 0
}

type Palette struct {
	Ground       [7]GroundPalette
	GrassTufts   [7][]uint32   // sRGB 0xRRGGBB instancing colours by season
	FlowerGroups [7][][]uint32 // seasonal flower colour families
	StalkColors  [7][]uint32   // tall grass stalk instancing colours
	BushColors   [7][]uint32   // shrub instancing colours
	Foliage      [7]FoliagePalette
	Conifers     [7][]uint32
	Road         RoadPalette
	Yard         YardPalette
	Reeds        [7][]uint32
	Preview      [7]PreviewPalette
	Farm         [7]FarmPalette
	RockGain     Ramp
	UplandRocks  []uint32
	BankRocks    []uint32
}

// IsZero reports whether no palette was supplied. Hand-built test maps leave
// the field empty and fall back to the default valley palette.
func (p Palette) IsZero() bool {
	if p.Ground != ([7]GroundPalette{}) {
		return false
	}
	if p.Road != (RoadPalette{}) || p.Yard != (YardPalette{}) || p.Preview != ([7]PreviewPalette{}) || p.Farm != ([7]FarmPalette{}) || p.RockGain != (Ramp{}) || len(p.UplandRocks) != 0 || len(p.BankRocks) != 0 {
		return false
	}
	for i := range p.GrassTufts {
		if len(p.GrassTufts[i]) != 0 || len(p.FlowerGroups[i]) != 0 || len(p.StalkColors[i]) != 0 || len(p.BushColors[i]) != 0 || len(p.Conifers[i]) != 0 || len(p.Reeds[i]) != 0 {
			return false
		}
		if !p.Foliage[i].IsZero() {
			return false
		}
	}
	return true
}

// Clone returns a palette whose slices do not alias p. Themes are passed as
// read-only snapshots; this helper lets callers apply an explicit override
// without editing the valley default.
func (p Palette) Clone() Palette {
	out := p
	out.UplandRocks = append([]uint32(nil), p.UplandRocks...)
	out.BankRocks = append([]uint32(nil), p.BankRocks...)
	for i := range p.GrassTufts {
		out.GrassTufts[i] = append([]uint32(nil), p.GrassTufts[i]...)
		out.StalkColors[i] = append([]uint32(nil), p.StalkColors[i]...)
		out.BushColors[i] = append([]uint32(nil), p.BushColors[i]...)
		out.FlowerGroups[i] = make([][]uint32, len(p.FlowerGroups[i]))
		for j := range p.FlowerGroups[i] {
			out.FlowerGroups[i][j] = append([]uint32(nil), p.FlowerGroups[i][j]...)
		}
		out.Conifers[i] = append([]uint32(nil), p.Conifers[i]...)
		out.Reeds[i] = append([]uint32(nil), p.Reeds[i]...)
		f := p.Foliage[i]
		f.Green = append([]uint32(nil), f.Green...)
		f.Blossom = append([]uint32(nil), f.Blossom...)
		f.Chartreuse = append([]uint32(nil), f.Chartreuse...)
		f.Gold = append([]uint32(nil), f.Gold...)
		f.Rust = append([]uint32(nil), f.Rust...)
		f.Sage = append([]uint32(nil), f.Sage...)
		f.Straw = append([]uint32(nil), f.Straw...)
		f.FadedRust = append([]uint32(nil), f.FadedRust...)
		f.Snow = append([]uint32(nil), f.Snow...)
		f.Copper = append([]uint32(nil), f.Copper...)
		out.Foliage[i] = f
	}
	return out
}

// Hash stabilises every palette value for cache keys. Only values that can
// change painted pixels are included; callers combine it with the theme and
// material versions separately.
func (p Palette) Hash() uint64 {
	h := fnv.New64a()
	var b [8]byte
	writeFloat := func(v float32) {
		binary.LittleEndian.PutUint32(b[:4], math.Float32bits(v))
		_, _ = h.Write(b[:4])
	}
	for _, g := range p.Ground {
		for _, c := range [...]Ramp{g.Dry, g.Light, g.Mid, g.Lush, g.Deep, g.Sand, g.WetSand, g.Under, g.RockLight, g.RockMid, g.RockDark, g.Snow, g.SnowShade, g.DeepDrift, g.DeepHollow} {
			writeFloat(c[0])
			writeFloat(c[1])
			writeFloat(c[2])
		}
		_, _ = h.Write(g.ShadowTint[:])
	}
	for _, c := range [...]Ramp{p.RockGain} {
		writeFloat(c[0])
		writeFloat(c[1])
		writeFloat(c[2])
	}
	for _, r := range [...]Ramp{p.Road.Light, p.Road.Mid, p.Road.Dark, p.Road.Deep, p.Road.Wear, p.Yard.Tint, p.Yard.Ring, p.Yard.Trample, p.Yard.Path} {
		writeFloat(r[0])
		writeFloat(r[1])
		writeFloat(r[2])
	}
	for _, v := range p.Preview {
		for _, c := range [...]uint32{v.BroadleafA, v.BroadleafB, v.Conifer, v.Bush, v.Grass, v.GroundA, v.GroundB, v.GroundC, v.Dirt} {
			binary.LittleEndian.PutUint32(b[:4], c)
			_, _ = h.Write(b[:4])
		}
	}
	for _, v := range p.Farm {
		for _, c := range [...]Ramp{v.BaseA, v.BaseB, v.Shade, v.Highlight, v.EdgeSoil, v.EdgeGreen} {
			writeFloat(c[0])
			writeFloat(c[1])
			writeFloat(c[2])
		}
	}
	writeColors := func(colors []uint32) {
		binary.LittleEndian.PutUint32(b[:4], uint32(len(colors)))
		_, _ = h.Write(b[:4])
		for _, c := range colors {
			binary.LittleEndian.PutUint32(b[:4], c)
			_, _ = h.Write(b[:4])
		}
	}
	for i := range p.GrassTufts {
		writeColors(p.GrassTufts[i])
		writeColors(p.StalkColors[i])
		writeColors(p.BushColors[i])
		writeColors(p.Conifers[i])
		writeColors(p.Reeds[i])
		binary.LittleEndian.PutUint32(b[:4], uint32(len(p.FlowerGroups[i])))
		_, _ = h.Write(b[:4])
		for _, group := range p.FlowerGroups[i] {
			writeColors(group)
		}
		f := p.Foliage[i]
		writeColors(f.Green)
		writeColors(f.Blossom)
		writeColors(f.Chartreuse)
		writeColors(f.Gold)
		writeColors(f.Rust)
		writeColors(f.Sage)
		writeColors(f.Straw)
		writeColors(f.FadedRust)
		writeColors(f.Snow)
		writeColors(f.Copper)
	}
	writeColors(p.UplandRocks)
	writeColors(p.BankRocks)
	return h.Sum64()
}
