package render

import (
	"sync"

	"valleyhaven/internal/assets"
	"valleyhaven/internal/theme/kit"
)

var valleyCrownsOnce = sync.OnceValue(func() []kit.CrownExtent {
	src := assets.BroadleafCrownExtents()
	out := make([]kit.CrownExtent, len(src))
	for i, c := range src {
		out[i] = kit.CrownExtent{Top: c.Top, Radius: c.Radius}
	}
	return out
})

// valleyCrowns keeps old test helpers aligned with the default Valley meshes.
// Production calls pass r.activeTheme().Natural.Crowns instead.
func valleyCrowns() []kit.CrownExtent { return valleyCrownsOnce() }
