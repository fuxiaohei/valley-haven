package mapgen

import (
	"math"

	"valleyhaven/internal/build"
)

func keyMix(h, v uint64) uint64 {
	h ^= v
	h *= 0x9e3779b97f4a7c15
	h ^= h >> 29
	return h
}

func keyFloat(h uint64, v float32) uint64 {
	return keyMix(h, uint64(math.Float32bits(v)))
}

// GeometryKey identifies the terrain, water and shore layout. Season and
// ForestDensity do not change these grids, so they can be updated in place.
func (p Params) GeometryKey() uint64 {
	h := uint64(0x243f6a8885a308d3)
	// Legacy layouts keep their original hash; only explicit newer layouts
	// mix the version so old saves and caches remain stable.
	if p.LayoutVersion != LayoutLegacy {
		h = keyMix(h, uint64(p.LayoutVersion))
	}
	h = keyMix(h, p.Seed)
	h = keyFloat(h, p.ValleySize)
	h = keyFloat(h, p.MountainHeight)
	h = keyFloat(h, p.WaterLevel)
	h = keyFloat(h, p.ValleyRelief)
	return h
}

// SurfaceKey identifies the painted albedo/water textures (geometry + season).
func (p Params) SurfaceKey() uint64 {
	return keyMix(p.GeometryKey(), uint64(p.Season))
}

// PropKey identifies tree, bush, rock, tuft and shadow placement, including
// fenced cottage yards and farms that clear natural props inside their polygons.
func (p Params) PropKey() uint64 {
	h := keyFloat(p.SurfaceKey(), p.ForestDensity)
	h = build.HashStructureSites(h, build.StructureCottage, p.Sites)
	h = build.HashStructureSites(h, build.StructureFarm, p.Sites)
	return build.HashStructureSites(h, build.StructureRoad, p.Sites)
}

// Map dimensions. GridResolution is the number of height cells per side, so
// the height grid has (GridResolution+1)^2 vertices. WorldHalf is half the
// world extent in meters: the map spans [-WorldHalf, WorldHalf] on X and Z.
const (
	GridResolution = 256
	WorldHalf      = 120.0
	WorldSize      = WorldHalf * 2

	AlbedoSize   = 3072
	WaterMapSize = 1024
	// Preview textures are used while a slider is being dragged / previewed;
	// they keep the same UV mapping at a ninth of the full pixel cost.
	PreviewAlbedoSize   = 1024
	PreviewWaterMapSize = 512
	DefaultSeed         = 20261221
	MaxTreeChecks       = 60000
)

// Seasons select the tree and ground palette. Spring keeps its own value so
// existing screenshot/env numeric values for the other seasons stay stable;
// the two winter values were appended after it for the same reason.
const (
	SeasonSummer      = 1 // lush greens with a few lime tones
	SeasonEarly       = 2 // greens mixed with golden and orange trees
	SeasonLate        = 3 // deep autumn: lots of gold, orange and rust
	SeasonSpring      = 4 // fresh greens, scattered blossoms and wildflower drifts
	SeasonEarlyWinter = 5 // first frost: muted tawny woods, frosted grass, snowy peaks
	SeasonDeepWinter  = 6 // snowbound valley, snow-laden crowns, frozen lake
)

// Params controls one generated map. Zero values are filled in by Normalize,
// so a freshly constructed Params generates the default valley.
type Params struct {
	// LayoutVersion selects the world size/sampling specification; zero is the
	// original 240 m layout used by old saves.
	LayoutVersion  int     `json:"layoutVersion,omitempty"`
	Seed           uint64  `json:"seed"`
	ValleySize     float32 `json:"valleySize"`     // multiplier of the flat valley floor: 0.6..1.3
	MountainHeight float32 `json:"mountainHeight"` // rim peak scale in meters: 14..44
	WaterLevel     float32 `json:"waterLevel"`     // slider 0..1 mapped to lake height
	ValleyRelief   float32 `json:"valleyRelief"`   // interior hill/terrace coverage multiplier: 0.2..1.6
	ForestDensity  float32 `json:"forestDensity"`  // 0.2..1.6
	Season         int     `json:"season"`         // SeasonSpring / SeasonSummer / SeasonEarly / SeasonLate / SeasonEarlyWinter / SeasonDeepWinter
	// Sites are player-drawn buildings and farms layered on the generated
	// terrain. Immutable snapshots keep Params comparable while background
	// jobs read their own copy.
	Sites *build.Sites `json:"-"`
}

// DefaultParams returns the tuned valley settings used on first launch.
func DefaultParams() Params {
	return Params{
		Seed:           DefaultSeed,
		ValleySize:     1.0,
		MountainHeight: 28,
		WaterLevel:     0.5,
		ValleyRelief:   1.0,
		ForestDensity:  0.5,
		Season:         SeasonEarly,
	}
}

// NewWorldParams returns the default settings for newly created worlds. It
// uses the 480 m layout; DefaultParams stays the legacy 240 m baseline.
func NewWorldParams() Params {
	p := DefaultParams()
	p.LayoutVersion = Layout480
	return p
}

// Normalize fills zero values with defaults and clamps every field to its
// supported range. It is idempotent.
func (p Params) Normalize() Params {
	d := DefaultParams()
	if p.LayoutVersion != LayoutLegacy && p.LayoutVersion != Layout480 {
		p.LayoutVersion = LayoutLegacy
	}
	if p.Seed == 0 {
		p.Seed = d.Seed
	}
	if p.ValleySize == 0 {
		p.ValleySize = d.ValleySize
	}
	p.ValleySize = clampRange(p.ValleySize, 0.6, 1.3)
	if p.MountainHeight == 0 {
		p.MountainHeight = d.MountainHeight
	}
	p.MountainHeight = clampRange(p.MountainHeight, 14, 44)
	if p.WaterLevel == 0 {
		p.WaterLevel = d.WaterLevel
	}
	p.WaterLevel = clampRange(p.WaterLevel, 0, 1)
	if p.ValleyRelief == 0 {
		p.ValleyRelief = d.ValleyRelief
	}
	p.ValleyRelief = clampRange(p.ValleyRelief, 0.2, 1.6)
	if p.ForestDensity == 0 {
		p.ForestDensity = d.ForestDensity
	}
	p.ForestDensity = clampRange(p.ForestDensity, 0.2, 1.6)
	if p.Season < SeasonSummer || p.Season > SeasonDeepWinter {
		p.Season = d.Season
	}
	return p
}

// WaterWorldY maps the WaterLevel slider to world height.
func (p Params) WaterWorldY() float32 {
	return 0.2 + p.WaterLevel*1.1
}

func clampRange(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
