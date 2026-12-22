package mapgen

import "valleyhaven/internal/geom"

// Vec2 and Vec3 alias the shared geometry types so map callers and tests keep
// the familiar mapgen shape while vectors have a single home in internal/geom.
type Vec2 = geom.Vec2
type Vec3 = geom.Vec3
