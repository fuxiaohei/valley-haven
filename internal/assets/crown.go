package assets

import (
	"math"
	"sync"
)

// BroadleafCrownExtent is the measured outer canopy envelope of one procedural
// broadleaf variant, in model space (metres before the instance transform):
// the crown top height and the largest horizontal foliage radius.
type BroadleafCrownExtent struct {
	Top    float32
	Radius float32
}

var broadleafCrownExtents = sync.OnceValue(func() []BroadleafCrownExtent {
	variants := BroadleafVariants()
	out := make([]BroadleafCrownExtent, len(variants))
	for i, m := range variants {
		var top, radius float32
		for _, v := range m.Vertices {
			if v.Pos.Y > top {
				top = v.Pos.Y
			}
			r := float32(math.Hypot(float64(v.Pos.X), float64(v.Pos.Z)))
			if r > radius {
				radius = r
			}
		}
		out[i] = BroadleafCrownExtent{Top: top, Radius: radius}
	}
	return out
})

// BroadleafCrownExtents returns the measured outer canopy extent for each
// BroadleafVariants mesh, in the same order. Seasonal falling leaves use it to
// seed petals/leaves on the real crown shell instead of guessing from the
// instance scale alone.
func BroadleafCrownExtents() []BroadleafCrownExtent {
	return broadleafCrownExtents()
}
