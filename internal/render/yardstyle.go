package render

import "valleyhaven/internal/buildmesh"

// SetYardStyle selects the 0.1.8 presentation options for subsequent yard,
// farm-fence, contact and post-shadow rebuilds. Production code never calls
// it: the zero value is the shipped 0.1.8 style. The art fixtures call it
// right after startup and before placing structures to render single-factor
// facade/roof/fence/prop comparisons.
func (r *Renderer) SetYardStyle(style buildmesh.YardStyle) {
	r.yardStyle = style
	r.yardStyleSet = true
}

// YardStyle reports the active review/production style (for fixture logs).
func (r *Renderer) YardStyle() buildmesh.YardStyle { return r.yardStyle }

// BuildingLODNearCount reports how many cottage yards are on the detailed LOD0
// mesh in the current uploaded map. Art fixtures log it to correlate continuous
// zoom frames with actual LOD transitions; production code never needs to call.
func (r *Renderer) BuildingLODNearCount() int {
	n := 0
	for _, near := range r.current.buildingLOD {
		if near {
			n++
		}
	}
	return n
}
