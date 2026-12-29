package character

import (
	"math"

	"valleyhaven/internal/animation"
)

// The 0.3.1 boot is rigidly joined to the shin. In a crouch the front
// edge of the pentagonal sole is the contact pivot. Use its actual
// position, including the model's uniform variant scale.
func (m *Model) groundResident(p *Pose, turn float32) {
	root := p.Parts[PartPelvis]
	shin, ok := p.Parts[PartShinL]
	if !ok || shin.Pos.Y >= 0 {
		return
	}
	scale := -shin.Pos.Y / .33
	gait := p.Clip == ClipWalk || p.Clip == ClipCarryWalk
	if gait {
		// Lower the hips on double support so the extended leg can reach.
		phase := p.Time / m.Clips[p.Clip].Duration
		_, cos := sinCos(phase * 4 * math.Pi)
		root.Pos.Y = (.668 - .055*cos) * scale
		p.Parts[PartPelvis] = root
	}
	if p.Clip == ClipIdle || p.Clip == ClipSleep || p.Clip == ClipSitRest || p.Clip == ClipLeave {
		return
	}
	hipRot := eulerMatrix(root.Rot)
	for i, pair := range [][2]animation.PartID{{PartThighL, PartShinL}, {PartThighR, PartShinR}} {
		upper, lower := p.Parts[pair[0]], p.Parts[pair[1]]
		hip := root.Pos.Add(hipRot.mulVec(upper.Pos))
		yaw := root.Rot.Y
		if !gait {
			// A planted leg absorbs the pelvis drop by bending the knee. For a
			// boot pitch b, the knee must sit sole*cos(b)+toe*sin(b) above ground.
			// Solve the vertical projection of the rigid thigh, not a mesh scale.
			drop := max(0, .70-hip.Y/scale)
			b := min(.65, drop*2.8)
			sn, cs := sinCos(b)
			knee := (.37*cs + .215*sn) * scale
			a := -float32(math.Acos(float64(clampUnit((hip.Y - knee) / -lower.Pos.Y))))
			thigh := eulerMatrix(animation.V(a, yaw, 0))
			upper.Rot = eulerFromMat3(hipRot.transpose().mul(thigh))
			lower.Rot = animation.V(b-a, 0, 0)
			p.Parts[pair[0]], p.Parts[pair[1]] = upper, lower
			continue
		}
		var contact animation.Vec3
		clip := m.Clips[p.Clip]
		// Mid-stance at .25 (left) and .75 (right). During support the
		// target is constant in path space. During swing advance exactly one
		// stride, with zero velocity at both ground contacts.
		u := animation.LoopPhase(p.Time/clip.Duration+.25-float32(i)*.5, 1) - .5
		step := -u
		if abs := float32(math.Abs(float64(u))); abs > .12 {
			f := (abs - .12) / .76
			step += float32(math.Copysign(float64(f*f*(3-2*f+3*(1-f)*(1-2*f))), float64(u)))
			lift, _ := sinCos(math.Pi * f)
			contact.Y = .063 * scale * lift * lift
		}
		stride := clip.RootSpeed * clip.Duration
		contact.X = upper.Pos.X
		contact.Z = step * stride
		yaw = 0
		if turn != 0 {
			// Transform the planted point and its forward direction back through
			// the current path frame. The renderer applies that frame just once.
			s, c := sinCos(turn * step)
			radius := stride / turn
			x := radius + upper.Pos.X
			contact.X = x*c - radius
			contact.Z = x * s
			yaw = -turn * step
		}
		// The boot and shin form one rigid piece. Keep the sole horizontal
		// and point the trouser leg from hip to knee. The knee slides inside
		// the cuff as the two rigid meshes overlap; neither mesh is scaled.
		knee := contact.Add(animation.V(0, .37*scale, 0))
		d := knee.Sub(hip)
		roll := math.Asin(float64(clampUnit(d.X / d.Length())))
		pitch := math.Atan2(float64(-d.Z), float64(-d.Y))
		thigh := eulerMatrix(animation.V(float32(pitch), 0, 0)).mul(eulerMatrix(animation.V(0, 0, float32(roll))))
		boot := eulerMatrix(animation.V(0, yaw, 0))
		upper.Rot = eulerFromMat3(hipRot.transpose().mul(thigh))
		lower.Pos = animation.V(0, -d.Length(), 0)
		lower.Rot = eulerFromMat3(thigh.transpose().mul(boot))
		p.Parts[pair[0]], p.Parts[pair[1]] = upper, lower
	}
}

func clampUnit(x float32) float32 { return max(-1, min(1, x)) }
func (r mat3) transpose() mat3 {
	return mat3{{r[0][0], r[1][0], r[2][0]}, {r[0][1], r[1][1], r[2][1]}, {r[0][2], r[1][2], r[2][2]}}
}
