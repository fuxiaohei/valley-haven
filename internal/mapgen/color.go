package mapgen

import (
	"math"
	"runtime"
	"sync"
)

// SunDir is the direction toward the sun in world space (normalized by the
// renderer). The baked ground shadows in the albedo use the same direction so
// they agree with the real-time lighting of trees and terrain.
var SunDir = [3]float32{0.35, 0.80, -0.50}

// shadowOffsetWorld returns the ground offset of a shadow from a tree canopy
// of the given height, in world units, assuming a flat ground.
func shadowOffsetWorld(height float32) (dx, dz float32) {
	return -SunDir[0] / SunDir[1] * height, -SunDir[2] / SunDir[1] * height
}

type rgb struct{ r, g, b float32 }

func mixRGB(a, b rgb, t float32) rgb {
	t = clamp01(t)
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// paintSoftShadow darkens a soft ellipse in the albedo buffer around world
// position (wx,wz). The ellipse is rotated by rot (radians) and lerps toward
// tint, which lets winter snow keep cool blue shadows instead of green ones.
func paintSoftShadow(albedo []byte, size int, l Layout, wx, wz, rx, rz, rot, strength float32, tint [3]byte, clipX0, clipY0, clipX1, clipY1 int) {
	half, span := l.Half, l.Span()
	cs := float32(math.Cos(float64(rot)))
	sn := float32(math.Sin(float64(rot)))
	rad := max32(rx, rz) * 1.25
	px0 := int((wx-rad+half)/span*float32(size)) - 1
	px1 := int((wx+rad+half)/span*float32(size)) + 1
	pz0 := int((wz-rad+half)/span*float32(size)) - 1
	pz1 := int((wz+rad+half)/span*float32(size)) + 1
	if px0 < clipX0 {
		px0 = clipX0
	}
	if pz0 < clipY0 {
		pz0 = clipY0
	}
	if px1 >= clipX1 {
		px1 = clipX1 - 1
	}
	if pz1 >= clipY1 {
		pz1 = clipY1 - 1
	}
	if px0 > px1 || pz0 > pz1 {
		return
	}
	for py := pz0; py <= pz1; py++ {
		v := (float32(py)+0.5)/float32(size)*2 - 1
		z := v * half
		for px := px0; px <= px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			x := u * half
			dx := x - wx
			dz := z - wz
			lx := dx*cs + dz*sn
			lz := -dx*sn + dz*cs
			q := (lx/rx)*(lx/rx) + (lz/rz)*(lz/rz)
			if q >= 1 {
				continue
			}
			if rx > 1 {
				q += (valueNoise(x*2.8, z*2.8, 0x5ca) - 0.5) * 0.26
			}
			fall := 1 - smoothstep(0.37, 1.0, q)
			// Retain cool skylight under overlapping crowns instead of
			// multiplying an already shaded forest floor down to black.
			i := (py*size + px) * 4
			amt := strength * fall * 1.45
			albedo[i] = clampByte(lerp(float32(albedo[i]), float32(tint[0]), amt))
			albedo[i+1] = clampByte(lerp(float32(albedo[i+1]), float32(tint[1]), amt))
			albedo[i+2] = clampByte(lerp(float32(albedo[i+2]), float32(tint[2]), amt))
		}
	}
}

func (m *Map) renderWaterMap() {
	size := m.WaterMapResolution()
	half := m.layout().Half
	pix := make([]byte, size*size*4)
	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for py := worker; py < size; py += workers {
				if py&15 == 0 && m.aborted() {
					return
				}
				v := (float32(py)+0.5)/float32(size)*2 - 1
				z := v * half
				for px := 0; px < size; px++ {
					u := (float32(px)+0.5)/float32(size)*2 - 1
					x := u * half
					h := m.HeightAt(x, z)
					i := (py*size + px) * 4
					depth := clamp01((m.WaterAt(x, z) - h) / 1.35)
					shore := 1 - smoothstep(0.25, 2.6, m.SampleGrid(m.bankDistance, x, z))
					pix[i+0] = clampByte(depth * 255)
					pix[i+1] = clampByte(shore * 255)
					pix[i+2] = colorByte(m.SampleGrid(m.Lake, x, z))
					pix[i+3] = 255
				}
			}
		}(worker)
	}
	wg.Wait()
	m.WaterMap = pix
}

func colorByte(v float32) byte {
	return clampByte(v * 255)
}

func clampByte(v float32) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v + 0.5)
}
