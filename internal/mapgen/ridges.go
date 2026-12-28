package mapgen

import (
	"math"

	"valleyhaven/internal/theme"
)

// Each pass has a fixed exit on the map edge and a curved approach. Keep
// these separate from incidental low spots: an adjacent parcel can later
// connect to Exit without trying to rediscover the saddle from the mesh.
type Pass struct {
	Exit    Vec2
	outward Vec2
	phase   float32
}

func (p Pass) point(distance float32) Vec2 {
	sway := float32(math.Sin(float64(distance)*0.19+float64(p.phase)))*4.5 + float32(math.Sin(float64(distance)*0.34))*1.65
	sway *= smoothstep(0, 9, distance)
	return Vec2{X: p.Exit.X - distance*p.outward.X - sway*p.outward.Z, Z: p.Exit.Z - distance*p.outward.Z + sway*p.outward.X}
}

func (m *Map) buildPasses(streamDir Vec2) {
	r := newRNG(m.Params.Seed ^ 0xae08)
	half := m.layout().Half
	// Pass mouths stay within a fixed metric band along the edge instead of
	// spreading with the larger map.
	const legacyHalf = 120.0
	for _, axis := range [...]Vec2{{X: 1, Z: 0}, {X: 0, Z: 1}, {X: -1, Z: 0}, {X: 0, Z: -1}} {
		// Keep the headwaters on a high shoulder, away from pass cuts.
		if axis.X*streamDir.X+axis.Z*streamDir.Z > 0.68 {
			continue
		}
		offset := r.rangeFloat(-0.38, 0.38) * legacyHalf
		p := Pass{Exit: Vec2{X: axis.X*half - axis.Z*offset, Z: axis.Z*half + axis.X*offset}, outward: axis, phase: r.rangeFloat(0, 2*math.Pi)}
		m.Passes = append(m.Passes, p)
	}
	// Choose distinct exits before carving saddles. Trimming
	// randomly avoids favoring the first eligible side of the map.
	count := 1 + r.intn(2)
	for len(m.Passes) > count {
		i := r.intn(len(m.Passes))
		m.Passes = append(m.Passes[:i], m.Passes[i+1:]...)
	}
}

// valleyLandform returns a small interior hill/mesa height. ValleyRelief acts
// as a coverage multiplier: higher values expose more knolls and tiered
// little cliffs from the same noise field, but each one stays only a couple of
// metres tall so the valley never grows a second mountain rim.
func valleyLandform(u, v, relief float32, seed uint64) float32 {
	field := fbm(u*8.5+7.3, v*8.5+2.9, seed^0x7a11, 3)
	threshold := 0.71 - 0.14*relief
	lower := smoothstep(threshold, threshold+0.028, field)
	if lower <= 0 {
		return 0
	}
	upper := smoothstep(threshold+0.058, threshold+0.086, field)
	amp := 1.95 + 0.78*(fbm(u*2.1+1.1, v*2.1+4.4, seed^0x5c3, 2)-0.5)*2
	if amp < 0.9 {
		amp = 0.9
	}
	if amp > 2.85 {
		amp = 2.85
	}
	return amp * (0.58*lower + 0.42*upper)
}

// Ridge width varies along the perimeter. Broad spurs reach into the valley,
// while narrow ridges rise near the edge and fall slightly beyond their crest.
// Rock-band widths and noise frequencies are kept in meters from the nearest
// map edge so the 480 m layout gets the same mountain belt as the legacy map.
func (m *Map) ridgeAt(u, v, floor float32) (height, rim float32) {
	p := m.Params
	l := m.layout()
	half := l.Half
	x, z := u*half, v*half
	reach := half / 120.0
	ru, rv := u*reach, v*reach
	var edge, cornerT float32
	if reach == 1 {
		edge = max(abs32(u), abs32(v))
		cornerT = min(abs32(u), abs32(v))
	} else {
		edge = 1 - (reach - max(abs32(ru), abs32(rv)))
		cornerT = 1 - reach + min(abs32(ru), abs32(rv))
	}
	if edge < 0.27 {
		return floor, 0
	}
	seed := p.Seed
	width := fbm(ru*2.45+3.3, rv*2.45+6.7, seed^0xa11, 3)
	toe := clampRange(0.57+0.38*(p.ValleySize-1)+0.51*(width-0.5), 0.29, 0.78)
	corner := smoothstep(0.49, 1, cornerT)
	warp := fbm(ru*5.8, rv*5.8, seed^0xb22, 2) - 0.5
	d := edge + 0.074*corner + warp*0.105
	rim = smoothstep(toe, 0.935, d)
	// Striations and broken ridgelines rather than a table-flat raised rim.
	spine := ridgedFbm(ru*3.7+3.3, rv*3.7+8.1, seed^0xe55, 4)
	fold := ridgedFbm(ru*10.5, rv*10.5, seed^0xf66, 3)
	peak := 0.34 + 0.65*spine + 0.25*(fold-0.4)
	peak *= 1 - 0.26*smoothstep(0.91, 1.05, d)
	height = floor + p.MountainHeight*rim*max(0.31, peak)
	if edge > 0.84 {
		height = max(height, m.WaterY+smoothstep(0.84, 0.91, edge)*7.1)
	}
	for _, pass := range m.Passes {
		dist := half - x*pass.outward.X - z*pass.outward.Z
		if dist > 60 {
			continue
		}
		center := pass.point(dist)
		cross := abs32((x-center.X)*pass.outward.Z - (z-center.Z)*pass.outward.X)
		// The broad saddle keeps the main rock mass back. A narrower graded
		// shelf follows the same centerline as the painted switchbacks.
		weight := (1 - smoothstep(4, 27, cross)) * (1 - smoothstep(42, 60, dist))
		grade := 1 - smoothstep(5, 38, dist)
		base := max(floor, m.WaterY+0.45)
		bench := lerp(base, m.WaterY+7.85, grade)
		shelf := 1 - smoothstep(1.8, 6, cross)
		bench += smoothstep(2, 16, cross) * (1 + 3*fold)
		height = lerp(height, bench, weight)
		height = lerp(height, lerp(m.WaterY+0.65, m.WaterY+7.85, grade), shelf*(1-smoothstep(37, 52, dist)))
		rim = lerp(rim, 0.29*grade, weight)
	}
	return height, rim
}

func (m *Map) dressUplands() {
	r := newRNG(m.Params.Seed ^ 0x8d329)
	baseRocks := theme.ValleyPalette().UplandRocks
	rocks := m.PaintPalette().UplandRocks
	if len(rocks) == 0 {
		rocks = baseRocks
	}
	stone := func(x, z, scale float32, variant int) {
		y := m.HeightAt(x, z)
		if y < m.WaterAt(x, z)-0.05 {
			return
		}
		rot := r.float() * 2 * math.Pi
		color, source := pickThemedColor(&r, baseRocks, rocks)
		m.Rocks = append(m.Rocks, Rock{Pos: Vec3{X: x, Y: y, Z: z}, Scale: scale, RotY: rot, Variant: uint8(variant), Color: color, SourceColor: source})
	}
	// A broken outcrop behind each spring and smaller flanking boulders.
	for _, stream := range m.AllRivers() {
		for s := stream.Length + 2.4; s > stream.Foot; s -= r.rangeFloat(0.8, 1.6) {
			p := stream.Point(s)
			for _, side := range [...]float32{-1, 1} {
				d := side * r.rangeFloat(1.43, 2.75)
				if s > stream.Length {
					d *= 0.67
				} else if r.chance(0.33) {
					continue
				}
				x, z := p.X+d*stream.Direction.Z, p.Z-d*stream.Direction.X
				size := r.rangeFloat(0.52, 1.38)
				if s > stream.Length {
					size *= 1.65
				}
				stone(x, z, size, r.intn(3))
			}
		}
	}
}
