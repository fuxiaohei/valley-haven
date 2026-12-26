package camera

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/mapgen"
)

// visibleWaterFraction projects a coarse ground grid around a candidate
// operating-camera target and returns the fraction of in-frame ground samples
// that are water. It uses only natural terrain/water grids and the fixed
// operating-camera lens (dist 60, yaw -0.62, pitch 0.80, 16:9 review aspect).
func visibleWaterFraction(m *mapgen.Map, tx, tz float32) float32 {
	if m == nil {
		return 0
	}
	l := m.Params.Layout()
	c := &Camera{Dist: GameCameraDistance, Yaw: camDefaultYaw, Pitch: camDefaultPitch, TargetX: tx, TargetZ: tz}
	cam := c.Frame(16.0/9.0, 1440, 900)
	const marginX, marginY = float32(60), float32(80)
	const bottomY = float32(830)
	var total, water int
	for dz := float32(-44); dz <= 44; dz += 4 {
		for dx := float32(-56); dx <= 56; dx += 4 {
			x, z := tx+dx, tz+dz
			if x < -l.Half || x > l.Half || z < -l.Half || z > l.Half {
				continue
			}
			h, w := m.HeightAt(x, z), m.WaterAt(x, z)
			y := h
			if w > y {
				y = w
			}
			p, _, vis := cam.WorldToScreen(math3d.Vec3{X: x, Y: y, Z: z}, 1440, 900)
			if !vis || p.X < marginX || p.X > 1440-marginX || p.Y < marginY || p.Y > bottomY {
				continue
			}
			total++
			if w > h+0.05 {
				water++
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float32(water) / float32(total)
}

// VisibleWaterFraction reports the projected water fraction for the fixed
// 60m operating-camera lens at a target. It is read-only and used by review
// metrics/tests to quantify lake visibility.
func VisibleWaterFraction(m *mapgen.Map, tx, tz float32) float32 {
	return visibleWaterFraction(m, tx, tz)
}

// GameCameraTarget chooses the operating-camera target from natural terrain
// only (never from player structures or cleared yard props). It scans a fixed
// central grid for a low-slope, dry, open valley-floor spot with few natural
// trees, then rewards candidates whose 60m operating frame actually contains
// water and shoreline (without letting water fill the frame). A two-pass
// threshold keeps the visibility projection cost to a handful of finalists.
// The rule is deterministic and works for every seed/preset; NaturalTrees
// keeps the natural tree snapshot so building/clearing sites cannot move it.
func GameCameraTarget(m *mapgen.Map) (x, z float32) {
	if m == nil || len(m.Heights) == 0 {
		return 0, 0
	}
	trees := m.NaturalTrees
	if len(trees) == 0 {
		trees = m.Trees
	}
	type candidate struct {
		x, z, base float32
	}
	var cands []candidate
	lim := float32(math.Floor(float64(m.Params.Layout().Half*0.42)/5) * 5)
	const step = float32(5)
	bestBase := float32(math.MaxFloat32)
	for gz := -lim; gz <= lim+0.01; gz += step {
		for gx := -lim; gx <= lim+0.01; gx += step {
			h := m.HeightAt(gx, gz)
			w := m.WaterAt(gx, gz)
			if h <= w+1.1 {
				continue
			}
			slope := m.SampleGrid(m.Slope, gx, gz)
			if slope > 0.58 {
				continue
			}
			forest := m.SampleGrid(m.Forest, gx, gz)
			trees12, near22 := 0, 0
			for i := range trees {
				dx := trees[i].Pos.X - gx
				dz := trees[i].Pos.Z - gz
				d2 := dx*dx + dz*dz
				if d2 < 22*22 {
					near22++
					if d2 < 12*12 {
						trees12++
					}
				}
			}
			ringSlope, ringForest := float32(0), float32(0)
			wet := 0
			for _, off := range [][2]float32{{12, 0}, {-12, 0}, {0, 12}, {0, -12}} {
				rx, rz := gx+off[0], gz+off[1]
				ringSlope += m.SampleGrid(m.Slope, rx, rz)
				ringForest += m.SampleGrid(m.Forest, rx, rz)
				if m.HeightAt(rx, rz) <= m.WaterAt(rx, rz)+0.45 {
					wet++
				}
			}
			ringSlope *= 0.25
			ringForest *= 0.25
			centre := float32(math.Hypot(float64(gx), float64(gz)))
			base := centre*0.06 + slope*2.5 + forest*2.0 + ringSlope*0.35 + ringForest*0.6 +
				float32(trees12)*0.22 + float32(near22)*0.035 + float32(wet)*0.35
			cands = append(cands, candidate{gx, gz, base})
			if base < bestBase {
				bestBase = base
			}
		}
	}
	if len(cands) == 0 {
		return 0, 0
	}
	// First pass: prefer dry, open candidates beside the main lake whose
	// 60 m operating frame shows a readable slice of water (roughly 5–35%).
	// The main lake mouth anchors the score so a distant lake or dry meadow
	// cannot win just by being empty. If no candidate qualifies, fall back to
	// the original base-score ranking with its capped water reward.
	lake := m.River.Mouth
	wfs := make([]float32, len(cands))
	const (
		minOpeningWater = float32(0.05)
		maxOpeningWater = float32(0.35)
	)
	bestWaterScore := float32(math.MaxFloat32)
	bestWaterX, bestWaterZ := float32(0), float32(0)
	foundWater := false
	for i, c := range cands {
		wf := visibleWaterFraction(m, c.x, c.z)
		wfs[i] = wf
		if wf < minOpeningWater || wf > maxOpeningWater {
			continue
		}
		dLake := float32(math.Hypot(float64(c.x-lake.X), float64(c.z-lake.Z)))
		score := c.base*0.35 + dLake*0.18 + float32(math.Abs(float64(wf-0.15)))*2.0
		if score < bestWaterScore {
			bestWaterScore = score
			bestWaterX, bestWaterZ = c.x, c.z
			foundWater = true
		}
	}
	if foundWater {
		return bestWaterX, bestWaterZ
	}
	// Fallback: water reward is worth several base-score units so the opening
	// framing stays beside water instead of drifting far up the dry meadow.
	// Max water bonus is 3.0 (visible fraction capped at 0.10); only
	// candidates within 3.0 of the best base score can win.
	best := float32(math.MaxFloat32)
	bestX, bestZ := cands[0].x, cands[0].z
	for i, c := range cands {
		if c.base > bestBase+3.0 {
			continue
		}
		wf := wfs[i]
		bonus := -min(wf/0.10, float32(3.0)) // reward seeing water/shore, capped
		if wf > 0.55 {
			bonus += (wf - 0.55) * 8 // reject frames dominated by water
		}
		score := c.base + bonus
		if score < best {
			best = score
			bestX, bestZ = c.x, c.z
		}
	}
	return bestX, bestZ
}

// ResetGame restores the selected operating camera for a regular game. The
// target follows natural terrain via GameCameraTarget; sandbox and title keep
// Reset/NewCamera's legacy framing.
func (c *Camera) ResetGame(m *mapgen.Map) {
	if m != nil {
		c.SetWorld(m.Params.Layout().Half)
	}
	c.Yaw = camDefaultYaw
	c.Pitch = camDefaultPitch
	c.Dist = GameCameraDistance
	c.TargetX, c.TargetZ = GameCameraTarget(m)
	c.Clamp()
}
