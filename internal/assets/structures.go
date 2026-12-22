package assets

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"

	"valleyhaven/internal/mapgen"
)

// The entire cottage including its lean-to, steps and ridge pole must fit
// the 4 × 2.36 envelope checked by mapgen. Offset the frame to leave the
// positive-X end of that envelope for the covered work area.
const (
	wallX       = float32(1.35)
	wallZ       = float32(0.80)
	sill        = float32(0.28)
	plate       = float32(1.54)
	frameOffset = float32(-0.12)
)

// AppendYard emits world-space geometry. Each cottage has a level foundation
// at its own elevation, while the fence follows the ground all the way around.
func AppendYard(mesh *PropMesh, st *mapgen.Structure, heightAt func(float32, float32) float32) {
	b := structureBuilder{mesh}
	poly := make([][2]float32, len(st.Poly))
	for i, p := range st.Poly {
		poly[i] = [2]float32{p.X, p.Z}
	}
	b.fence(poly, heightAt, st.Huts)
	for _, h := range st.Huts {
		start := len(mesh.Vertices)
		b.cottage(h.Seed)
		scale := h.Width / 4
		rotate := func(p math3d.Vec3) math3d.Vec3 {
			return math3d.Vec3{X: p.X*h.Right.X - p.Z*h.Right.Z, Y: p.Y, Z: p.X*h.Right.Z + p.Z*h.Right.X}
		}
		pos := math3d.Vec3{X: h.Pos.X, Y: h.Pos.Y, Z: h.Pos.Z}
		for j := start; j < len(mesh.Vertices); j++ {
			v := &mesh.Vertices[j]
			v.Pos.X += frameOffset
			v.Pos = pos.Add(rotate(v.Pos).Scale(scale))
			v.Normal = rotate(v.Normal)
		}
	}
}

func (b *structureBuilder) cottage(seed uint64) {
	oak := HexLinear(0x995e36)
	b.box(-wallX, -0.86, -wallZ, wallX, sill, wallZ, HexLinear(0x766451))
	// Interior lining behind the plank joints. Leave a recessed vestibule
	// rather than exposing the terrain and grass behind the open doorway.
	inside := HexLinear(0x291b13)
	b.box(-wallX+0.01, sill, -wallZ+0.01, wallX-0.01, plate, 0.605, inside)
	for _, s := range []float32{-1, 1} {
		b.box(0.325*s, sill, 0.50, (wallX-0.01)*s, plate, wallZ-0.01, inside)
		x := s * wallX
		for _, z := range []float32{-wallZ, wallZ} {
			b.box(x-0.112, -0.14, z-0.112, x+0.112, sill, z+0.112, HexLinear(0xb8a994))
			b.box(x-0.083, sill, z-0.083, x+0.083, plate, z+0.083, oak)
		}
		for _, end := range []bool{false, true} {
			f := facade{b: b, origin: wallZ, half: wallX, sign: s, end: end}
			if end {
				f.origin, f.half = wallX, wallZ
			}
			f.footing(seed)
			f.boards(seed)
			f.box(-f.half-0.06, plate-0.055, f.half+0.06, plate+0.065, 0.085, oak)
			seed += 781
			switch {
			case end:
				f.gable(seed)
				if s < 0 {
					f.sideDoor(seed)
				} else {
					f.box(-0.74, 0.86, 0.74, 0.94, 0.046, oak)
				}
			case s > 0:
				for _, u := range []float32{-0.86, 0.86} {
					f.window(u)
				}
				b.entrance()
			default:
				f.box(-1.33, 0.82, 1.33, 0.90, 0.047, oak)
				for _, u := range []float32{-0.44, 0.44} {
					f.box(u-0.05, sill, u+0.05, plate, 0.068, oak)
				}
			}
		}
	}
	b.thatch(seed)
	b.leanTo(seed)
	b.doorstepProps(seed)
}

// u runs along the wall. depth is the protrusion from the board face.
type facade struct {
	b                  *structureBuilder
	origin, half, sign float32
	end                bool
}

func (f facade) point(u, y, depth float32) math3d.Vec3 {
	p := math3d.Vec3{X: u, Y: y, Z: (f.origin + depth) * f.sign}
	if f.end {
		p.X, p.Z = p.Z, p.X
	}
	return p
}

func (f facade) box(u0, y0, u1, y1, depth float32, col math3d.Vec3) {
	a, c := f.point(u0, y0, 0), f.point(u1, y1, depth)
	f.b.box(a.X, a.Y, a.Z, c.X, c.Y, c.Z, col)
}

// Staggered courses with clipped corners and recessed mortar. Only the
// outward faces and bevels are needed against the solid stone foundation.
func (f facade) footing(seed uint64) {
	n := int(f.half*4) + 1
	stone := HexLinear(0xc3b39a)
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	for row := 0; row < 2; row++ {
		step := 2 * f.half / float32(n)
		y := float32(row) * sill / 2
		for i := 0; i <= n; i++ {
			v := mapgenHash(seed + uint64(i*139+row*13))
			start := -f.half + (float32(i)-0.5*float32(row))*step
			l, r := max(-f.half, start+0.004), min(f.half, start+step-0.004)
			if r-l < 0.05 {
				continue
			}
			bottom := y + 0.003
			if row == 0 {
				bottom = -0.10
			}
			top, d := y+sill/2-0.004, 0.046+0.02*v
			face := shadeLin(stone, 0.72+0.26*v)
			corners := [4]math3d.Vec3{f.point(l, bottom, 0.012), f.point(r, bottom, 0.012), f.point(r, top, 0.012), f.point(l, top, 0.012)}
			inset := [4]math3d.Vec3{f.point(l+0.016, bottom+0.012, d), f.point(r-0.016, bottom+0.012, d), f.point(r-0.016, top-0.014, d), f.point(l+0.016, top-0.014, d)}
			f.b.quadRaw(inset[0], inset[1], inset[2], inset[3], normal, face)
			for j := range corners {
				k := (j + 1) % 4
				f.b.quadHint(corners[j], corners[k], inset[k], inset[j], normal, face)
			}
		}
	}
}

// Planks span only the wall, not the entrance. Colour falls off under the
// eaves. The thin darker board edges are actual joints, not a wall texture.
func (f facade) boards(seed uint64) {
	front := !f.end && f.sign > 0
	n := 16
	if f.end {
		n = 10
	}
	step := 2 * f.half / float32(n)
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	for i := 0; i < n; i++ {
		if front && i >= 6 && i < 10 {
			continue
		}
		l := -f.half + float32(i)*step
		v := mapgenHash(seed + uint64(i)*59)
		col := shadeLin(HexLinear(0xd39960), 0.68+0.45*v)
		if f.end {
			col = shadeLin(col, 0.81)
		}
		// The recessed lining closes the joints, so skip buried box faces.
		r, d := l+step-0.009, 0.013+v*0.011
		first := len(f.b.m.Vertices)
		f.b.quadRaw(f.point(l, plate, d), f.point(r, plate, d), f.point(r, sill, d), f.point(l, sill, d), normal, col)
		for j := first; j < first+2; j++ {
			p := &f.b.m.Vertices[j].Color
			p.X *= 0.61
			p.Y *= 0.54
			p.Z *= 0.48
		}
	}
	if front {
		f.box(-0.42, 1.27, 0.42, plate, 0.035, HexLinear(0x63391f))
		for _, s := range []float32{-1, 1} {
			f.box(0.34*s, sill, 1.33*s, sill+0.065, 0.04, HexLinear(0x935830))
		}
	} else {
		f.box(-f.half, sill, f.half, sill+0.074, 0.042, HexLinear(0x935830))
	}
}

func (f facade) gable(seed uint64) {
	n := math3d.Vec3{X: f.sign}
	timber := HexLinear(0x83502f)
	peak := func(z float32) float32 { return 2.69 - 1.02*abs32(z) }
	for i := 0; i < 12; i++ {
		l, r := float32(i-6)*0.14, float32(i-5)*0.14
		tone := 0.65 + 0.34*mapgenHash(seed+uint64(i)*23)
		f.b.quadRaw(f.point(l, plate, 0), f.point(r, plate, 0), f.point(r, peak(r), 0), f.point(l, peak(l), 0), n, shadeLin(timber, tone))
	}
	f.box(-0.62, 1.91, 0.62, 1.99, 0.063, timber)
	for _, s := range []float32{-1, 1} {
		f.b.beam(f.point(0, 2.58, 0.042), f.point(0.87*s, 1.64, 0.042), 0.11, 0.11, timber)
	}
}

func (f facade) window(u float32) {
	wood := HexLinear(0x985e35)
	f.box(u-0.248, 0.71, u+0.248, 1.17, 0.04, HexLinear(0x281910))
	for _, x := range []float32{u - 0.25, u + 0.25} {
		f.box(x-0.028, 0.69, x+0.028, 1.19, 0.08, wood)
	}
	for _, x := range []float32{u - 0.074, u + 0.074} {
		f.box(x-0.013, 0.71, x+0.013, 1.17, 0.074, wood)
	}
	f.box(u-0.31, 0.66, u+0.31, 0.73, 0.12, wood)
	f.box(u-0.30, 1.15, u+0.30, 1.21, 0.095, wood)
}

func (f facade) sideDoor(seed uint64) {
	wood := HexLinear(0x875431)
	f.box(-0.39, sill, 0.39, 1.32, 0.033, HexLinear(0x41291e))
	for i := 0; i < 6; i++ {
		x := float32(i-3) * 0.11
		f.box(x, sill, x+0.102, 1.28, 0.046, shadeLin(wood, 0.65+0.27*mapgenHash(seed+uint64(i))))
	}
	for _, x := range []float32{-0.37, 0.37} {
		f.box(x-0.042, sill, x+0.042, 1.33, 0.083, wood)
	}
	f.box(-0.44, 1.28, 0.44, 1.35, 0.1, wood)
	f.box(-0.26, 0.74, -0.21, 0.8, 0.086, HexLinear(0x382517))
	f.box(-0.45, -0.09, 0.45, 0.18, 0.17, HexLinear(0xb7a68d))
	f.box(-0.47, -0.1, 0.47, 0.094, 0.30, HexLinear(0xa18e76))
}

func (b *structureBuilder) entrance() {
	wood := HexLinear(0x89532c)
	for _, s := range []float32{-1, 1} {
		x := 0.36 * s
		b.box(x-0.055, sill, 0.65, x+0.055, 1.35, 0.914, wood)
	}
	b.box(-0.45, 1.26, 0.77, 0.45, 1.37, 0.943, wood)
	// Actual opening: dark room, floorboards and a recessed door leaf.
	b.box(-0.33, sill, 0.51, -0.285, 1.24, 0.72, HexLinear(0x492818))
	b.box(-0.34, sill, 0.60, 0.34, 0.35, 0.84, HexLinear(0x332014))
	for i := 0; i < 5; i++ {
		x := float32(i)*0.126 - 0.315
		b.box(x, 0.349, 0.60, x+0.12, 0.36, 0.82, shadeLin(wood, 0.40+0.06*float32(i%2)))
	}
	b.box(-0.32, 0.24, 0.82, 0.32, 0.348, 0.863, wood)
	b.box(-0.42, -0.12, 0.80, 0.42, 0.245, 0.947, HexLinear(0xc6b295))
	b.box(-0.45, -0.12, 0.94, 0.45, 0.15, 1.062, HexLinear(0xbda989))
	for j := 0; j < 2; j++ {
		z := 1.062 + 0.059*float32(j)
		b.box(-0.46, -0.12, z, 0.46, 0.061, z+0.055, HexLinear(0xc28c4d))
	}
}
