package mapgen

// LayoutVersion identifies the world dimensions and sampling specification a
// saved world was generated with. Zero (missing in old saves) is the original
// 240 m layout; Layout480 is the 480 m world.
const (
	LayoutLegacy = 0
	Layout480    = 1
)

// Layout is the immutable geometry/texture specification of a map. All
// coordinate conversions and grid indexing derive from it, so maps of both
// layouts can be generated in the same process without global switches.
type Layout struct {
	Version             int
	Half                float32
	Cells               int
	AlbedoSize          int
	WaterMapSize        int
	PreviewAlbedoSize   int
	PreviewWaterMapSize int
}

var (
	layoutLegacy = Layout{
		Version:             LayoutLegacy,
		Half:                WorldHalf,
		Cells:               GridResolution,
		AlbedoSize:          AlbedoSize,
		WaterMapSize:        WaterMapSize,
		PreviewAlbedoSize:   PreviewAlbedoSize,
		PreviewWaterMapSize: PreviewWaterMapSize,
	}
	layout480 = Layout{
		Version:             Layout480,
		Half:                240,
		Cells:               512,
		AlbedoSize:          4096,
		WaterMapSize:        2048,
		PreviewAlbedoSize:   PreviewAlbedoSize,
		PreviewWaterMapSize: PreviewWaterMapSize,
	}
)

// Layout returns the specification selected by this params snapshot. Unknown
// or zero versions fall back to the legacy layout.
func (p Params) Layout() Layout {
	if p.LayoutVersion == Layout480 {
		return layout480
	}
	return layoutLegacy
}

// Span is the full side length of the square world in meters.
func (l Layout) Span() float32 { return l.Half * 2 }

// Stride is the row length of a height grid: one more sample than cells.
func (l Layout) Stride() int { return l.Cells + 1 }

// Step is the world distance between adjacent height samples in meters.
func (l Layout) Step() float32 { return l.Span() / float32(l.Cells) }

// AlbedoTextureSize selects the full or preview albedo edge length.
func (l Layout) AlbedoTextureSize(d Detail) int {
	if d == DetailPreview {
		return l.PreviewAlbedoSize
	}
	return l.AlbedoSize
}

// WaterTextureSize selects the full or preview water-map edge length.
func (l Layout) WaterTextureSize(d Detail) int {
	if d == DetailPreview {
		return l.PreviewWaterMapSize
	}
	return l.WaterMapSize
}
