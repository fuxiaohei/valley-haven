// Package geom holds Valleyhaven's shared ground-plane and world-space vector
// primitives. It is pure data with no package dependencies.
package geom

// Vec2 is a ground-plane point (X east, Z south).
type Vec2 struct {
	X, Z float32
}

// Vec3 is a point in world space (Y up).
type Vec3 struct {
	X, Y, Z float32
}
