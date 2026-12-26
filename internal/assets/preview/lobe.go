package preview

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"
)

// leafLobe describes one rounded foliage volume. Instead of building a smooth
// canopy shell, the broadleaf crown and shrubs scatter many small detailed
// leaves over these ellipsoid lobes, preserving the old rounded layered
// silhouette while replacing flat canopy faces with real leaf geometry.
type leafLobe struct {
	center     math3d.Vec3
	rx, ry, rz float32
	leafLen    float32
	leafHalfW  float32
	count      int
	light      float32
	seed       uint64
}

func appendLobeLeaves(m *mesh.PropMesh, lobe leafLobe, base, tip math3d.Vec3, spread float32) {
	if lobe.count <= 0 {
		return
	}
	phase := mesh.Hash(lobe.seed) * 2 * math.Pi
	for k := 0; k < lobe.count; k++ {
		hz := func(n uint64) float32 { return mesh.Hash(lobe.seed ^ (n * 0x9e3779b97f4a7c15)) }
		// Fibonacci distribution biased toward the upper/outer shell, with a
		// smaller underside skirt so lobes overlap like the old rounded caps.
		u := (float32(k) + 0.5) / float32(lobe.count)
		yDir := 1.0 - 1.55*u + (hz(uint64(k*3+1))-0.5)*0.10
		if yDir < -0.42 {
			yDir = -0.42
		}
		xz := float32(math.Sqrt(float64(max(0, 1-yDir*yDir))))
		az := phase + float32(k)*2.3999632
		ca, sa := float32(math.Cos(float64(az))), float32(math.Sin(float64(az)))
		outDir := math3d.Vec3{X: ca * xz, Y: yDir, Z: sa * xz}
		outward := safeNorm(math3d.Vec3{
			X: outDir.X * lobe.rx,
			Y: outDir.Y * lobe.ry,
			Z: outDir.Z * lobe.rz,
		}, up())
		surface := lobe.center.Add(math3d.Vec3{
			X: outDir.X * lobe.rx * 0.90,
			Y: outDir.Y * lobe.ry * 0.90,
			Z: outDir.Z * lobe.rz * 0.90,
		})
		// Leaves overlap outward and slightly upward on top, drooping around
		// the lower rim so each lobe reads as a rounded leafy mass.
		tangent := math3d.Vec3{X: -sa, Z: ca}
		upBias := float32(0.18 + 0.30*clamp01(yDir+0.25))
		if yDir < 0 {
			upBias = -0.10 - 0.18*clamp01(-yDir)
		}
		leafDir := outward.Scale(0.78).
			Add(up().Scale(upBias)).
			Add(tangent.Scale((hz(uint64(k*7+2)) - 0.5) * 0.75)).
			Add(radial(az + 1.2).Scale((hz(uint64(k*11+3)) - 0.5) * 0.35))
		leafDir = safeNorm(leafDir, outward)
		face := outward.Scale(0.60).Add(up().Scale(0.72)).Add(tangent.Scale((hz(uint64(k*13+4)) - 0.5) * 0.35))
		face = safeNorm(face, up())
		root := surface.Sub(outward.Scale(lobe.leafLen * (0.10 + 0.08*hz(uint64(k*17+5)))))
		size := lobe.leafLen * (0.76 + 0.42*hz(uint64(k*19+6))) * spread
		hw := lobe.leafHalfW * (0.80 + 0.36*hz(uint64(k*23+7))) * spread
		// Lower and inner leaves sit in shade; upper/outer leaves catch the key.
		posLight := 0.76 + 0.28*clamp01(yDir*0.5+0.5)
		light := lobe.light * posLight * (0.86 + 0.24*hz(uint64(k*29+8)))
		appendLeaf(m, root, leafDir, face, leafParams{
			length: size, halfWidth: hw,
			fold:  0.45 + 0.30*hz(uint64(k*31+9)),
			droop: 0.38 + 0.55*hz(uint64(k*37+10)),
			light: light, base: base, tip: tip,
			seed: lobe.seed + uint64(k+1)*7919,
		})
	}
}
