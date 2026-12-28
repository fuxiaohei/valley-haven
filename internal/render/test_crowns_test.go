package render

import "valleyhaven/internal/theme/kit"

// testValleyCrowns is the default-theme crown table tests use to mirror the
// production providers' explicit crown input without the old test-only
// valleyCrowns wrappers.
func testValleyCrowns() []kit.CrownExtent {
	return kit.ValleyBundle().Natural.Crowns
}
