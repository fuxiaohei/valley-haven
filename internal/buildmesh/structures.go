package buildmesh

import (
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mesh"

	"valleyhaven/internal/build"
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
func AppendYard(mesh *mesh.PropMesh, st *build.Structure, heightAt func(float32, float32) float32) {
	appendYard(mesh, st, heightAt, false, DefaultYardStyle())
}

// AppendYardDetailed is the near-camera LOD0 yard: more fence posts and
// braces, finer stone courses, tighter boards, doubled thatch reeds, finer
// ridge lashings and richer door/window trims while keeping the same bounds.
func AppendYardDetailed(mesh *mesh.PropMesh, st *build.Structure, heightAt func(float32, float32) float32) {
	appendYard(mesh, st, heightAt, true, DefaultYardStyle())
}

// AppendYardStyled builds a yard with an explicit review style. Production
// render paths use DefaultYardStyle; the 0.1.8 fixtures use this entry to
// isolate facade, roof, fence and prop choices on the same world geometry.
func AppendYardStyled(mesh *mesh.PropMesh, st *build.Structure, heightAt func(float32, float32) float32, detail bool, style YardStyle) {
	appendYard(mesh, st, heightAt, detail, style)
}

func appendYard(mesh *mesh.PropMesh, st *build.Structure, heightAt func(float32, float32) float32, detail bool, style YardStyle) {
	b := structureBuilder{m: mesh, detail: detail, style: style, lampStep: YardLampStep(st)}
	poly := make([][2]float32, len(st.Poly))
	for i, p := range st.Poly {
		poly[i] = [2]float32{p.X, p.Z}
	}
	b.fence(poly, heightAt, st)
	// Untinted yard geometry uses alpha for materials and roof coordinates.
	// Keep explicit stone/rope markings from the detailed fence.
	for i := range mesh.Vertices {
		if mesh.Vertices[i].Color.W == matDefault {
			mesh.Vertices[i].Color.W = matWood
		}
	}
	for _, h := range st.Huts {
		start := len(mesh.Vertices)
		b.cottage(h.Seed, h.DoorSpread(), h.Seed%3 == 2)
		scale := h.Width / 4
		depth := h.Depth / 2.36
		if depth <= 0 {
			depth = scale
		}
		height := min(scale, depth)
		rotate := func(p math3d.Vec3) math3d.Vec3 {
			return math3d.Vec3{X: p.X*h.Right.X - p.Z*h.Right.Z, Y: p.Y, Z: p.X*h.Right.Z + p.Z*h.Right.X}
		}
		pos := math3d.Vec3{X: h.Pos.X, Y: h.Pos.Y, Z: h.Pos.Z}
		for j := start; j < len(mesh.Vertices); j++ {
			v := &mesh.Vertices[j]
			v.Pos.X += frameOffset
			v.Pos.X *= scale
			v.Pos.Y *= height
			v.Pos.Z *= depth
			v.Pos = pos.Add(rotate(v.Pos))
			v.Normal = math3d.Vec3{X: v.Normal.X / scale, Y: v.Normal.Y / height, Z: v.Normal.Z / depth}.Norm()
			v.Normal = rotate(v.Normal)
			if v.Color.W == matDefault {
				v.Color.W = matWood
			}
		}
	}
}

func (b *structureBuilder) cottage(seed uint64, spread float32, porch bool) {
	first := len(b.m.Vertices)
	oak := mesh.HexLinear(0x9f643b)
	foundation := len(b.m.Vertices)
	b.box(-wallX, -0.86, -wallZ, wallX, sill, wallZ, mesh.HexLinear(0x7e6d5a))
	b.mark(foundation, len(b.m.Vertices), matStone)
	// Interior lining behind the plank joints. Leave a recessed vestibule
	// rather than exposing the terrain and grass behind the open doorway.
	inside := mesh.HexLinear(0x291b13)
	b.box(-wallX+0.01, sill, -wallZ+0.01, wallX-0.01, plate, 0.605, inside)
	for _, s := range []float32{-1, 1} {
		if spread == 0 {
			b.box(0.325*s, sill, 0.50, (wallX-0.01)*s, plate, wallZ-0.01, inside)
		}
		x := s * wallX
		for _, z := range []float32{-wallZ, wallZ} {
			foot := len(b.m.Vertices)
			b.box(x-0.112, -0.14, z-0.112, x+0.112, sill, z+0.112, mesh.HexLinear(0xc0b19a))
			b.gradeY(foot, len(b.m.Vertices), math3d.Vec3{X: 0.94, Y: 0.96, Z: 1.02}, math3d.Vec3{X: 1.04, Y: 1.01, Z: 0.95})
			b.mark(foot, len(b.m.Vertices), matStone)
			post := len(b.m.Vertices)
			b.box(x-0.083, sill, z-0.083, x+0.083, plate, z+0.083, oak)
			b.gradeY(post, len(b.m.Vertices), math3d.Vec3{X: 0.91, Y: 0.89, Z: 0.84}, math3d.Vec3{X: 0.68, Y: 0.62, Z: 0.55})
		}
		for _, end := range []bool{false, true} {
			f := facade{b: b, origin: wallZ, half: wallX, sign: s, end: end}
			if end {
				f.origin, f.half = wallX, wallZ
			}
			f.footing(seed)
			if spread > 0 && !end && s > 0 {
				b.hallFront(f, spread)
				continue
			}
			f.boards(seed)
			f.box(-f.half-0.06, plate-0.055, f.half+0.06, plate+0.065, 0.085, oak)
			seed += 781
			switch {
			case end:
				f.gable(seed)
				if s < 0 {
					f.sideDoor(seed)
				} else {
					trim := len(b.m.Vertices)
					f.box(-0.74, 0.86, 0.74, 0.94, 0.046, mesh.HexLinear(0xb2794c))
					b.gradeY(trim, len(b.m.Vertices), math3d.Vec3{X: 1.05, Y: 1.03, Z: 0.95}, math3d.Vec3{X: 1.05, Y: 1.03, Z: 0.95})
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
	if b.style.Roof == RoofLayered {
		b.roundCorners(first, wallX+.085, wallZ+.085, .23)
	}
	b.thatch(seed)
	if b.style.Roof == RoofOriginal {
		b.leanTo(seed)
	} else if spread > 0 {
		b.chimney()
	}
	if porch {
		// The porch variant has a full-width timber stoop.
		for i := 0; i < 3; i++ {
			z := float32(.82) + float32(i)*.115
			for _, s := range []float32{-1, 1} {
				b.box(.46*s, .16, z, 1.52*s, .25, z+.11, mesh.HexLinear(0xb87948))
			}
		}
		for _, s := range []float32{-1, 1} {
			for _, x := range []float32{.52, 1.42} {
				b.box(s*x-.045, -.12, 1.02, s*x+.045, 1.64, 1.11, oak)
			}
			b.box(s*.52, .61, 1.03, s*1.42, .69, 1.10, oak)
		}
	} else if spread == 0 {
		b.doorstepProps(seed)
	}
	for i := first; i < len(b.m.Vertices); i++ {
		if b.m.Vertices[i].Color.W == matDefault {
			b.m.Vertices[i].Color.W = matWood
		}
	}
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
	if f.b.detail {
		f.footingDetailed(seed)
		return
	}
	n := int(f.half*4) + 1
	palette := [...]math3d.Vec3{mesh.HexLinear(0xc8b99f), mesh.HexLinear(0xb8b4a5), mesh.HexLinear(0xc5af92)}
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	first := len(f.b.m.Vertices)
	for row := 0; row < 2; row++ {
		step := 2 * f.half / float32(n)
		y := float32(row) * sill / 2
		for i := 0; i <= n; i++ {
			v := mesh.Hash(seed + uint64(i*139+row*13))
			start := -f.half + (float32(i)-0.5*float32(row))*step
			l, r := max(-f.half, start+0.007), min(f.half, start+step-0.007)
			if r-l < 0.05 {
				continue
			}
			bottom := y + 0.006
			if row == 0 {
				bottom = -0.10
			}
			// Hand-cut courses: slight top-height drift plus warm and cool stones.
			top := y + sill/2 - 0.007
			if row == 0 {
				top += (v - 0.5) * 0.022
			}
			d := 0.052 + 0.032*v
			base := shadeLin(palette[int(v*31+float32(row)*2)%3], 0.78+0.30*mesh.Hash(seed+uint64(i*29+row*101)))
			bottomCol := tintLin(base, math3d.Vec3{X: 0.60, Y: 0.63, Z: 0.70})
			topCol := tintLin(base, math3d.Vec3{X: 1.08, Y: 1.04, Z: 0.94})
			corners := [4]math3d.Vec3{f.point(l, bottom, 0.012), f.point(r, bottom, 0.012), f.point(r, top, 0.012), f.point(l, top, 0.012)}
			inset := [4]math3d.Vec3{f.point(l+0.016, bottom+0.012, d), f.point(r-0.016, bottom+0.012, d), f.point(r-0.016, top-0.014, d), f.point(l+0.016, top-0.014, d)}
			f.b.quadGrad(inset[0], inset[1], inset[2], inset[3], normal, bottomCol, bottomCol, topCol, topCol)
			edgeCol := mixLin(bottomCol, topCol, 0.55)
			for j := range corners {
				k := (j + 1) % 4
				f.b.quadHint(corners[j], corners[k], inset[k], inset[j], normal, edgeCol)
			}
		}
	}
	f.b.mark(first, len(f.b.m.Vertices), matStone)
}

// footingDetailed lays four finer staggered courses with tighter mortared
// joints while keeping the same stone base envelope and palette.
func (f facade) footingDetailed(seed uint64) {
	const rows = 4
	n := int(f.half*8) + 1
	palette := [...]math3d.Vec3{mesh.HexLinear(0xc8b99f), mesh.HexLinear(0xb8b4a5), mesh.HexLinear(0xc5af92)}
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	first := len(f.b.m.Vertices)
	course := (sill + 0.093) / rows
	step := 2 * f.half / float32(n)
	for row := 0; row < rows; row++ {
		y0 := -0.10 + float32(row)*course
		y1 := y0 + course - 0.007
		if row == rows-1 {
			y1 = sill - 0.008
		}
		stagger := float32(row%2) * 0.5
		for i := 0; i <= n; i++ {
			v := mesh.Hash(seed + uint64(i*139+row*257))
			start := -f.half + (float32(i)-stagger)*step
			l, r := max(-f.half, start+0.006), min(f.half, start+step-0.008)
			if r-l < 0.035 {
				continue
			}
			bottom, top := y0+0.006, y1
			if row == 0 {
				bottom = -0.10
			}
			if row == rows-1 {
				top += (v - 0.5) * 0.014
			}
			d := 0.052 + 0.032*v
			base := shadeLin(palette[int(v*31+float32(row)*2)%3], 0.78+0.30*mesh.Hash(seed+uint64(i*29+row*101)))
			bottomCol := tintLin(base, math3d.Vec3{X: 0.60, Y: 0.63, Z: 0.70})
			topCol := tintLin(base, math3d.Vec3{X: 1.08, Y: 1.04, Z: 0.94})
			corners := [4]math3d.Vec3{f.point(l, bottom, 0.012), f.point(r, bottom, 0.012), f.point(r, top, 0.012), f.point(l, top, 0.012)}
			inset := [4]math3d.Vec3{f.point(l+0.012, bottom+0.009, d), f.point(r-0.012, bottom+0.009, d), f.point(r-0.012, top-0.010, d), f.point(l+0.012, top-0.010, d)}
			f.b.quadGrad(inset[0], inset[1], inset[2], inset[3], normal, bottomCol, bottomCol, topCol, topCol)
			edgeCol := mixLin(bottomCol, topCol, 0.55)
			for j := range corners {
				k := (j + 1) % 4
				f.b.quadHint(corners[j], corners[k], inset[k], inset[j], normal, edgeCol)
			}
		}
	}
	f.b.mark(first, len(f.b.m.Vertices), matStone)
}

// Planks span only the wall, not the entrance. Colour falls off under the
// eaves. The thin darker board edges are actual joints, not a wall texture.
func (f facade) boards(seed uint64) {
	front := !f.end && f.sign > 0
	n := 16
	if f.end {
		n = 10
	}
	if f.b.detail {
		n *= 2
	}
	step := 2 * f.half / float32(n)
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	style := f.b.style.Facade
	// Mid-height catches the sun; the top sits in the cool eave shadow and
	// the foot picks up slightly warmer, darker bounce light.
	stops := []struct {
		y    float32
		tint math3d.Vec3
	}{
		{sill, math3d.Vec3{X: 0.77, Y: 0.73, Z: 0.68}},
		{0.84, math3d.Vec3{X: 1.08, Y: 1.04, Z: 0.93}},
		{1.20, math3d.Vec3{X: 0.97, Y: 0.94, Z: 0.86}},
		{plate, math3d.Vec3{X: 0.58, Y: 0.51, Z: 0.45}},
	}
	if f.b.detail {
		stops = []struct {
			y    float32
			tint math3d.Vec3
		}{
			{sill, math3d.Vec3{X: 0.77, Y: 0.73, Z: 0.68}},
			{0.56, math3d.Vec3{X: 0.93, Y: 0.89, Z: 0.81}},
			{0.84, math3d.Vec3{X: 1.08, Y: 1.04, Z: 0.93}},
			{1.02, math3d.Vec3{X: 1.03, Y: 1.0, Z: 0.90}},
			{1.20, math3d.Vec3{X: 0.97, Y: 0.94, Z: 0.86}},
			{plate, math3d.Vec3{X: 0.58, Y: 0.51, Z: 0.45}},
		}
	}
	baseCol := mesh.HexLinear(0xd9a368)
	if style == FacadePaleWood {
		baseCol = mesh.HexLinear(0xefd2a4)
	}
	if style == FacadePlaster {
		baseCol = mesh.HexLinear(0xffedcc)
		stops = []struct {
			y    float32
			tint math3d.Vec3
		}{
			{sill, math3d.Vec3{X: 0.87, Y: 0.84, Z: 0.78}},
			{0.84, math3d.Vec3{X: 1.02, Y: 1.00, Z: 0.94}},
			{1.20, math3d.Vec3{X: 0.95, Y: 0.92, Z: 0.86}},
			{plate, math3d.Vec3{X: 0.72, Y: 0.68, Z: 0.61}},
		}
		if f.b.detail {
			stops = []struct {
				y    float32
				tint math3d.Vec3
			}{
				{sill, math3d.Vec3{X: 0.87, Y: 0.84, Z: 0.78}},
				{0.56, math3d.Vec3{X: 0.94, Y: 0.91, Z: 0.85}},
				{0.84, math3d.Vec3{X: 1.02, Y: 1.00, Z: 0.94}},
				{1.02, math3d.Vec3{X: 0.99, Y: 0.97, Z: 0.91}},
				{1.20, math3d.Vec3{X: 0.95, Y: 0.92, Z: 0.86}},
				{plate, math3d.Vec3{X: 0.72, Y: 0.68, Z: 0.61}},
			}
		}
	}
	doorStart, doorEnd := 6, 10
	if f.b.detail {
		doorStart, doorEnd = 12, 20
	}
	plasterFrom := len(f.b.m.Vertices)
	for i := 0; i < n; i++ {
		if front && i >= doorStart && i < doorEnd {
			continue
		}
		l := -f.half + float32(i)*step
		v := mesh.Hash(seed + uint64(i)*59)
		warm := mesh.Hash(seed + uint64(i)*37 + 11)
		col := shadeLin(baseCol, 0.80+0.31*v)
		if style == FacadePaleWood {
			col = shadeLin(baseCol, 0.88+0.16*v)
		}
		if style == FacadePlaster {
			col = shadeLin(baseCol, 0.93+0.08*v)
		}
		warmTint, coolTint := math3d.Vec3{X: 1.045, Y: 1.0, Z: 0.91}, math3d.Vec3{X: 0.96, Y: 0.985, Z: 1.03}
		if style == FacadePlaster {
			warmTint, coolTint = math3d.Vec3{X: 1.018, Y: 1.0, Z: 0.965}, math3d.Vec3{X: 0.985, Y: 0.992, Z: 1.012}
		}
		if warm > 0.55 {
			col = tintLin(col, warmTint)
		} else {
			col = tintLin(col, coolTint)
		}
		if f.end {
			shade := float32(0.81)
			if style == FacadePlaster {
				shade = 0.88
			} else if style == FacadePaleWood {
				shade = 0.86
			}
			col = shadeLin(col, shade)
		}
		// The recessed lining closes the joints, so skip buried box faces.
		r, d := l+step-0.010, 0.013+v*0.011
		for k := 0; k+1 < len(stops); k++ {
			a, c := stops[k], stops[k+1]
			f.b.quadGrad(
				f.point(l, c.y, d), f.point(r, c.y, d),
				f.point(r, a.y, d), f.point(l, a.y, d), normal,
				tintLin(col, c.tint), tintLin(col, c.tint),
				tintLin(col, a.tint), tintLin(col, a.tint),
			)
		}
	}
	if style == FacadePlaster && len(f.b.m.Vertices) > plasterFrom {
		f.b.mark(plasterFrom, len(f.b.m.Vertices), matPlaster)
	}
	if style == FacadePlaster {
		f.timberFrame()
	}
	if front {
		trim := len(f.b.m.Vertices)
		f.box(-0.42, 1.27, 0.42, plate, 0.035, mesh.HexLinear(0x77482b))
		f.b.gradeY(trim, len(f.b.m.Vertices), math3d.Vec3{X: 1.04, Y: 1.02, Z: 0.96}, math3d.Vec3{X: 0.72, Y: 0.68, Z: 0.61})
		for _, s := range []float32{-1, 1} {
			f.box(0.34*s, sill, 1.33*s, sill+0.065, 0.04, mesh.HexLinear(0xa2693d))
		}
	} else {
		f.box(-f.half, sill, f.half, sill+0.074, 0.042, mesh.HexLinear(0xa2693d))
	}
}

// timberFrame lays the exposed dark posts and nogging over the plaster
// panels. Corner posts, sill beams and the plate beam already exist; these
// intermediate studs break the wall into readable plaster bays at mid view.
func (f facade) timberFrame() {
	wood := mesh.HexLinear(0x754329)
	add := func(u float32) {
		first := len(f.b.m.Vertices)
		f.box(u-0.036, sill, u+0.036, plate-0.028, 0.074, wood)
		f.b.gradeY(first, len(f.b.m.Vertices), math3d.Vec3{X: 0.77, Y: 0.70, Z: 0.60}, math3d.Vec3{X: 1.03, Y: 1.0, Z: 0.92})
	}
	switch {
	case f.end:
		for _, u := range []float32{-0.62, 0.62} {
			add(u)
		}
	case f.sign > 0:
		for _, u := range []float32{-0.475, 0.475} {
			add(u)
		}
	default:
		for _, u := range []float32{-0.56, 0.56} {
			add(u)
		}
		first := len(f.b.m.Vertices)
		f.box(-f.half+0.04, 0.86, f.half-0.04, 0.93, 0.072, wood)
		f.b.gradeY(first, len(f.b.m.Vertices), math3d.Vec3{X: 0.78, Y: 0.72, Z: 0.62}, math3d.Vec3{X: 1.02, Y: 0.99, Z: 0.91})
	}
}

func (f facade) gableHeight(z float32) float32 {
	y := 2.69 - 1.02*mesh.Abs32(z)
	return y
}

func (f facade) gable(seed uint64) {
	if f.b.detail {
		f.gableDetailed(seed)
		return
	}
	n := math3d.Vec3{X: f.sign}
	peak := f.gableHeight
	style := f.b.style.Facade
	base := mesh.HexLinear(0xa56a42)
	toneLo, toneHi := float32(0.76), float32(0.31)
	bottomTint, topTint := math3d.Vec3{X: 0.60, Y: 0.55, Z: 0.49}, math3d.Vec3{X: 1.03, Y: 0.99, Z: 0.91}
	switch style {
	case FacadePaleWood:
		base = mesh.HexLinear(0xe0b98a)
		toneLo, toneHi = 0.88, 0.14
		bottomTint, topTint = math3d.Vec3{X: 0.70, Y: 0.66, Z: 0.59}, math3d.Vec3{X: 1.03, Y: 1.0, Z: 0.93}
	case FacadePlaster:
		base = mesh.HexLinear(0xffedcc)
		toneLo, toneHi = 0.93, 0.07
		bottomTint, topTint = math3d.Vec3{X: 0.78, Y: 0.74, Z: 0.67}, math3d.Vec3{X: 1.01, Y: 0.99, Z: 0.94}
	}
	from := len(f.b.m.Vertices)
	for i := 0; i < 12; i++ {
		l, r := float32(i-6)*0.14, float32(i-5)*0.14
		tone := toneLo + toneHi*mesh.Hash(seed+uint64(i)*23)
		col := shadeLin(base, tone)
		if i%2 == 0 {
			col = tintLin(col, math3d.Vec3{X: 1.025, Y: 1.0, Z: 0.955})
		}
		bottom := tintLin(col, bottomTint)
		top := tintLin(col, topTint)
		f.b.quadGrad(
			f.point(l, plate, 0), f.point(r, plate, 0),
			f.point(r, peak(r), 0), f.point(l, peak(l), 0), n,
			bottom, bottom, top, top,
		)
	}
	if style == FacadePlaster {
		f.b.mark(from, len(f.b.m.Vertices), matPlaster)
	}
	f.box(-0.62, 1.91, 0.62, 1.99, 0.063, mesh.HexLinear(0xa3683f))
	for _, s := range []float32{-1, 1} {
		f.b.beam(f.point(0, 2.58, 0.042), f.point(0.87*s, 1.64, 0.042), 0.115, 0.115, mesh.HexLinear(0x9c603a))
	}
}

// gableDetailed doubles the gable boards and splits each board vertically
// at the mid sun line, adding a warmer middle tone between foot and ridge.
func (f facade) gableDetailed(seed uint64) {
	n := math3d.Vec3{X: f.sign}
	peak := f.gableHeight
	const strips = 24
	style := f.b.style.Facade
	base := mesh.HexLinear(0xa56a42)
	toneLo, toneHi := float32(0.76), float32(0.31)
	bottomTint, midTint, topTint := math3d.Vec3{X: 0.60, Y: 0.55, Z: 0.49}, math3d.Vec3{X: 0.96, Y: 0.92, Z: 0.84}, math3d.Vec3{X: 1.03, Y: 0.99, Z: 0.91}
	switch style {
	case FacadePaleWood:
		base = mesh.HexLinear(0xe0b98a)
		toneLo, toneHi = 0.88, 0.14
		bottomTint, midTint, topTint = math3d.Vec3{X: 0.70, Y: 0.66, Z: 0.59}, math3d.Vec3{X: 0.97, Y: 0.94, Z: 0.88}, math3d.Vec3{X: 1.03, Y: 1.0, Z: 0.93}
	case FacadePlaster:
		base = mesh.HexLinear(0xffedcc)
		toneLo, toneHi = 0.93, 0.07
		bottomTint, midTint, topTint = math3d.Vec3{X: 0.78, Y: 0.74, Z: 0.67}, math3d.Vec3{X: 0.98, Y: 0.96, Z: 0.91}, math3d.Vec3{X: 1.01, Y: 0.99, Z: 0.94}
	}
	from := len(f.b.m.Vertices)
	for i := 0; i < strips; i++ {
		l, r := float32(i-strips/2)*0.07, float32(i-strips/2+1)*0.07
		tone := toneLo + toneHi*mesh.Hash(seed+uint64(i)*23)
		col := shadeLin(base, tone)
		if i%2 == 0 {
			col = tintLin(col, math3d.Vec3{X: 1.025, Y: 1.0, Z: 0.955})
		}
		bottom := tintLin(col, bottomTint)
		mid := tintLin(col, midTint)
		top := tintLin(col, topTint)
		pl, pr := peak(l), peak(r)
		ml, mr := plate+(pl-plate)*0.46, plate+(pr-plate)*0.46
		f.b.quadGrad(
			f.point(l, plate, 0), f.point(r, plate, 0),
			f.point(r, mr, 0), f.point(l, ml, 0), n,
			bottom, bottom, mid, mid,
		)
		f.b.quadGrad(
			f.point(l, ml, 0), f.point(r, mr, 0),
			f.point(r, pr, 0), f.point(l, pl, 0), n,
			mid, mid, top, top,
		)
	}
	if style == FacadePlaster {
		f.b.mark(from, len(f.b.m.Vertices), matPlaster)
	}
	f.box(-0.62, 1.91, 0.62, 1.99, 0.063, mesh.HexLinear(0xa3683f))
	for _, s := range []float32{-1, 1} {
		f.b.beam(f.point(0, 2.58, 0.042), f.point(0.87*s, 1.64, 0.042), 0.115, 0.115, mesh.HexLinear(0x9c603a))
	}
	// Small purlin pegs under the ridge beam catch close-up light.
	for _, x := range []float32{-0.52, 0, 0.52} {
		f.b.beam(f.point(x, peak(x)-0.20, 0.05), f.point(x, peak(x)-0.29, 0.085), 0.045, 0.06, mesh.HexLinear(0xc4945d))
	}
}

func (f facade) window(u float32) {
	wood := mesh.HexLinear(0xa86b40)
	trim := mesh.HexLinear(0xbd8050)
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	// Four deep panes. A cool sky tint at the top fades into a warm, dim
	// interior at the sill; the glass sits behind a heavy projecting frame.
	top, bottom := mesh.HexLinear(0x222a32), mesh.HexLinear(0x463124)
	pane := len(f.b.m.Vertices)
	f.b.quadGrad(
		f.point(u-0.232, 1.154, 0.036), f.point(u+0.232, 1.154, 0.036),
		f.point(u+0.232, 0.722, 0.036), f.point(u-0.232, 0.722, 0.036), normal,
		top, top, bottom, bottom,
	)
	f.b.mark(pane, len(f.b.m.Vertices), LampTag(matPane, f.b.lampStep))
	for _, x := range []float32{u - 0.262, u + 0.262} {
		f.box(x-0.030, 0.69, x+0.030, 1.19, 0.085, wood)
	}
	f.box(u-0.018, 0.72, u+0.018, 1.157, 0.086, wood)
	f.box(u-0.232, 0.922, u+0.232, 0.957, 0.086, wood)
	f.box(u-0.338, 0.642, u+0.338, 0.727, 0.148, mesh.HexLinear(0x9f673d))
	f.box(u-0.335, 0.636, u+0.335, 0.662, 0.136, trim)
	f.box(u-0.328, 1.154, u+0.328, 1.216, 0.11, mesh.HexLinear(0x98603a))
	f.box(u-0.324, 1.214, u+0.324, 1.235, 0.125, trim)
	if f.b.detail {
		shutter := math3d.Vec3{X: 0.78, Y: 0.64, Z: 0.48}
		shutterHi := math3d.Vec3{X: 1.02, Y: 0.92, Z: 0.72}
		for _, side := range []float32{-1, 1} {
			sx := u + side*0.372
			start := len(f.b.m.Vertices)
			f.box(sx-0.068, 0.70, sx+0.068, 1.20, 0.082, shutter)
			f.b.gradeY(start, len(f.b.m.Vertices), math3d.Vec3{X: 0.86, Y: 0.82, Z: 0.74}, shutterHi)
			for k := 0; k < 4; k++ {
				y := 0.77 + float32(k)*0.092
				f.box(sx-0.054, y, sx+0.054, y+0.022, 0.094, shadeLin(shutterHi, 0.70))
			}
		}
		// Planted window box under the sill.
		planter := len(f.b.m.Vertices)
		f.box(u-0.265, 0.545, u+0.265, 0.635, 0.135, math3d.Vec3{X: 1.0, Y: 0.88, Z: 0.62})
		f.b.gradeY(planter, len(f.b.m.Vertices), math3d.Vec3{X: 0.85, Y: 0.82, Z: 0.74}, math3d.Vec3{X: 1.03, Y: 0.98, Z: 0.86})
		grass := len(f.b.m.Vertices)
		for k := 0; k < 7; k++ {
			x := u - 0.21 + float32(k)*0.07
			p := f.point(x, 0.635, 0.10+0.015*float32(k%2))
			tip := f.point(x+0.035*float32(k%3-1), 0.71+0.025*float32(k%2), 0.10+0.015*float32(k%2))
			f.b.triRaw(p, p.Add(f.point(x+0.03, 0.635, 0.10+0.015*float32(k%2)).Sub(p)), tip, normal, shadeLin(mesh.HexLinear(0x7c9f47), 0.80+0.20*float32(k%2)))
		}
		f.b.mark(grass, len(f.b.m.Vertices), matGrass)
	}
}

func (f facade) sideDoor(seed uint64) {
	wood := mesh.HexLinear(0xa4683e)
	f.box(-0.39, sill, 0.39, 1.32, 0.033, mesh.HexLinear(0x41291e))
	normal := f.point(0, 0, 1).Sub(f.point(0, 0, 0))
	boards := 6
	if f.b.detail {
		boards = 12
	}
	boardStep := 0.66 / float32(boards)
	boardW := boardStep - 0.008
	for i := 0; i < boards; i++ {
		x := -0.33 + float32(i)*boardStep
		col := shadeLin(mesh.HexLinear(0xba7c4b), 0.68+0.30*mesh.Hash(seed+uint64(i)))
		if i%2 == 0 {
			col = tintLin(col, math3d.Vec3{X: 1.04, Y: 1.0, Z: 0.92})
		}
		bottom, mid, top := tintLin(col, math3d.Vec3{X: 0.77, Y: 0.74, Z: 0.69}), tintLin(col, math3d.Vec3{X: 1.06, Y: 1.02, Z: 0.94}), tintLin(col, math3d.Vec3{X: 0.67, Y: 0.61, Z: 0.54})
		d := float32(0.049)
		f.b.quadGrad(f.point(x, 1.28, d), f.point(x+boardW, 1.28, d), f.point(x+boardW, 0.86, d), f.point(x, 0.86, d), normal, top, top, mid, mid)
		f.b.quadGrad(f.point(x, 0.86, d), f.point(x+boardW, 0.86, d), f.point(x+boardW, sill, d), f.point(x, sill, d), normal, mid, mid, bottom, bottom)
	}
	for _, x := range []float32{-0.37, 0.37} {
		f.box(x-0.042, sill, x+0.042, 1.33, 0.084, wood)
	}
	f.box(-0.44, 1.27, 0.44, 1.35, 0.109, mesh.HexLinear(0xba7c4b))
	// Forged strap hinges and a latch plate.
	for _, y := range []float32{0.62, 1.03} {
		f.box(-0.345, y, -0.21, y+0.052, 0.095, mesh.HexLinear(0x3d2d23))
	}
	f.box(-0.26, 0.74, -0.21, 0.8, 0.086, mesh.HexLinear(0x382517))
	step := len(f.b.m.Vertices)
	f.box(-0.45, -0.09, 0.45, 0.18, 0.17, mesh.HexLinear(0xc3b199))
	f.box(-0.47, -0.1, 0.47, 0.094, 0.30, mesh.HexLinear(0xb0a08a))
	f.b.gradeY(step, len(f.b.m.Vertices), math3d.Vec3{X: 0.95, Y: 0.97, Z: 1.02}, math3d.Vec3{X: 1.04, Y: 1.01, Z: 0.96})
	f.b.mark(step, len(f.b.m.Vertices), matStone)
}

func (b *structureBuilder) entrance() {
	wood := mesh.HexLinear(0x9f6239)
	for _, s := range []float32{-1, 1} {
		x := 0.36 * s
		frame := len(b.m.Vertices)
		b.box(x-0.060, sill, 0.65, x+0.060, 1.35, 0.918, mesh.HexLinear(0x8f5732))
		b.gradeY(frame, len(b.m.Vertices), math3d.Vec3{X: 1.04, Y: 1.02, Z: 0.95}, math3d.Vec3{X: 0.73, Y: 0.67, Z: 0.59})
	}
	b.box(-0.46, 1.26, 0.75, 0.46, 1.37, 0.95, wood)
	b.box(-0.49, 1.35, 0.76, 0.49, 1.39, 0.968, mesh.HexLinear(0xbb7c49))
	// Actual opening: a dim, graded vestibule, floorboards and a recessed leaf.
	back := len(b.m.Vertices)
	b.quadGrad(
		math3d.Vec3{X: -0.325, Y: 1.30, Z: 0.609}, math3d.Vec3{X: 0.325, Y: 1.30, Z: 0.609},
		math3d.Vec3{X: 0.325, Y: sill, Z: 0.609}, math3d.Vec3{X: -0.325, Y: sill, Z: 0.609}, math3d.Vec3{Z: 1},
		mesh.HexLinear(0x20242b), mesh.HexLinear(0x20242b), mesh.HexLinear(0x4a3224), mesh.HexLinear(0x4a3224),
	)
	b.mark(back, len(b.m.Vertices), LampTag(matVestibule, b.lampStep))
	// A second, deeper gradient gives the middle of the room its own shadow.
	mid := len(b.m.Vertices)
	b.quadGrad(
		math3d.Vec3{X: -0.24, Y: 1.00, Z: 0.606}, math3d.Vec3{X: 0.24, Y: 1.00, Z: 0.606},
		math3d.Vec3{X: 0.24, Y: 0.38, Z: 0.606}, math3d.Vec3{X: -0.24, Y: 0.38, Z: 0.606}, math3d.Vec3{Z: 1},
		mesh.HexLinear(0x2d241f), mesh.HexLinear(0x2d241f), mesh.HexLinear(0x3d2b21), mesh.HexLinear(0x3d2b21),
	)
	b.mark(mid, len(b.m.Vertices), LampTag(matVestibule, b.lampStep))
	// Planked door leaf swung inward against the left jamb.
	leafBoards := 3
	leafStep := float32(0.032)
	leafWidth := float32(0.030)
	if b.detail {
		leafBoards, leafStep, leafWidth = 6, 0.016, 0.013
	}
	for i := 0; i < leafBoards; i++ {
		x := -0.305 + float32(i)*leafStep
		col := shadeLin(mesh.HexLinear(0x7a4a2d), 0.76+0.19*float32(i%4))
		b.box(x, sill, 0.57, x+leafWidth, 1.24, 0.73, col)
	}
	b.box(-0.315, 0.86, 0.57, -0.205, 0.918, 0.744, mesh.HexLinear(0x3e2d22))
	for _, y := range []float32{0.62, 1.04} {
		b.box(-0.312, y, 0.72, -0.21, y+0.046, 0.766, mesh.HexLinear(0x342820))
	}
	// Threshold, trodden boards and a stone step.
	b.box(-0.32, 0.27, 0.82, 0.32, 0.357, 0.864, mesh.HexLinear(0x98613b))
	b.box(-0.34, sill, 0.60, 0.34, 0.35, 0.84, mesh.HexLinear(0x4b3424))
	thresholdBoards := 5
	if b.detail {
		thresholdBoards = 10
	}
	treadW := float32(0.630) / float32(thresholdBoards)
	for i := 0; i < thresholdBoards; i++ {
		x := float32(i)*treadW - 0.315
		b.box(x, 0.349, 0.60, x+treadW-0.003, 0.36, 0.82, shadeLin(mesh.HexLinear(0x805235), 0.72+0.16*float32(i%2)))
	}
	steps := len(b.m.Vertices)
	b.box(-0.42, -0.12, 0.80, 0.42, 0.245, 0.947, mesh.HexLinear(0xcbbba1))
	b.box(-0.45, -0.12, 0.94, 0.45, 0.15, 1.062, mesh.HexLinear(0xc1af95))
	b.gradeY(steps, len(b.m.Vertices), math3d.Vec3{X: 0.77, Y: 0.80, Z: 0.84}, math3d.Vec3{X: 1.06, Y: 1.03, Z: 0.96})
	b.mark(steps, len(b.m.Vertices), matStone)
	for j := 0; j < 2; j++ {
		z := 1.062 + 0.059*float32(j)
		b.box(-0.46, -0.12, z, 0.46, 0.061, z+0.055, shadeLin(mesh.HexLinear(0xba8750), 1.0-0.09*float32(j)))
	}
}
