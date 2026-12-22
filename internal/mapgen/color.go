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

// buildPathMaskBuckets rasterizes every trail segment's bounding box into a
// per-pixel mask (0..255) and buckets touched pixel indices by albedo tile.
func (m *Map) buildPathMaskBuckets(size int) ([]uint8, [AlbedoTileGrid * AlbedoTileGrid][]int32) {
	mask := make([]uint8, size*size)
	var touched [AlbedoTileGrid * AlbedoTileGrid][]int32
	tilePx := size / AlbedoTileGrid
	if tilePx < 1 {
		tilePx = 1
	}
	seed := m.Params.Seed
	for _, path := range m.Paths {
		for i := 0; i+1 < len(path.Points); i++ {
			a, b := path.Points[i], path.Points[i+1]
			pad := path.Width + 0.45
			px0 := int((min32(a.X, b.X)-pad+WorldHalf)/WorldSize*float32(size)) - 1
			px1 := int((max32(a.X, b.X)+pad+WorldHalf)/WorldSize*float32(size)) + 1
			pz0 := int((min32(a.Z, b.Z)-pad+WorldHalf)/WorldSize*float32(size)) - 1
			pz1 := int((max32(a.Z, b.Z)+pad+WorldHalf)/WorldSize*float32(size)) + 1
			if px0 < 0 {
				px0 = 0
			}
			if pz0 < 0 {
				pz0 = 0
			}
			if px1 >= size {
				px1 = size - 1
			}
			if pz1 >= size {
				pz1 = size - 1
			}
			for py := pz0; py <= pz1; py++ {
				v := (float32(py)+0.5)/float32(size)*2 - 1
				z := v * WorldHalf
				for px := px0; px <= px1; px++ {
					u := (float32(px)+0.5)/float32(size)*2 - 1
					x := u * WorldHalf
					d := pointSegmentDistance(x, z, a.X, a.Z, b.X, b.Z)
					d += (valueNoise(x*0.8+1.7, z*0.8+4.1, seed^0x909) - 0.5) * 0.35
					edge := smoothstep(70, 91, max(abs32(x), abs32(z)))
					d += edge * (valueNoise(x*3.2, z*3.2, seed^0x321) - 0.5) * 0.33
					mk := 1 - smoothstep(path.Width*(0.35+0.22*edge), path.Width, d)
					if mk <= 0 {
						continue
					}
					idx := py*size + px
					v8 := clampByte(mk * 255)
					if v8 > mask[idx] {
						if mask[idx] == 0 {
							tx := px / tilePx
							ty := py / tilePx
							if tx >= AlbedoTileGrid {
								tx = AlbedoTileGrid - 1
							}
							if ty >= AlbedoTileGrid {
								ty = AlbedoTileGrid - 1
							}
							touched[ty*AlbedoTileGrid+tx] = append(touched[ty*AlbedoTileGrid+tx], int32(idx))
						}
						mask[idx] = v8
					}
				}
			}
		}
	}
	return mask, touched
}

func (m *Map) pathMaskAt(x, z float32) float32 {
	best := float32(0)
	for _, path := range m.Paths {
		for i := 0; i+1 < len(path.Points); i++ {
			d := pointSegmentDistance(x, z, path.Points[i].X, path.Points[i].Z, path.Points[i+1].X, path.Points[i+1].Z)
			// Wobble the edge a little so the trail does not look ruler-straight.
			d += (valueNoise(x*0.8+1.7, z*0.8+4.1, m.Params.Seed^0x909) - 0.5) * 0.35
			mask := 1 - smoothstep(path.Width*0.35, path.Width, d)
			if mask > best {
				best = mask
			}
		}
	}
	return best
}

// paintSoftShadow darkens a soft ellipse in the albedo buffer around world
// position (wx,wz). The ellipse is rotated by rot (radians) and lerps toward
// tint, which lets winter snow keep cool blue shadows instead of green ones.
func paintSoftShadow(albedo []byte, size int, wx, wz, rx, rz, rot, strength float32, tint [3]byte, clipX0, clipY0, clipX1, clipY1 int) {
	cs := float32(math.Cos(float64(rot)))
	sn := float32(math.Sin(float64(rot)))
	rad := max32(rx, rz) * 1.25
	px0 := int((wx-rad+WorldHalf)/WorldSize*float32(size)) - 1
	px1 := int((wx+rad+WorldHalf)/WorldSize*float32(size)) + 1
	pz0 := int((wz-rad+WorldHalf)/WorldSize*float32(size)) - 1
	pz1 := int((wz+rad+WorldHalf)/WorldSize*float32(size)) + 1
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
		z := v * WorldHalf
		for px := px0; px <= px1; px++ {
			u := (float32(px)+0.5)/float32(size)*2 - 1
			x := u * WorldHalf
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
				z := v * WorldHalf
				for px := 0; px < size; px++ {
					u := (float32(px)+0.5)/float32(size)*2 - 1
					x := u * WorldHalf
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
