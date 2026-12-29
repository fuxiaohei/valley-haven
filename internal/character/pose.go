package character

import (
	"math"

	"valleyhaven/internal/animation"
)

// Pose is the result of sampling a resident model at one time. Parts holds
// local transforms relative to each part's parent (with Rest filled in for
// untracked parts); Actor holds composed actor-space transforms; Mounts holds
// actor-space transforms for hand/back attachment points. Clip is the resolved
// clip ID (unknown clips fall back to idle) and Time is local clip time.
type Pose struct {
	Clip   animation.ClipID
	Time   float32
	Parts  map[animation.PartID]animation.Transform
	Actor  map[animation.PartID]animation.Transform
	Mounts map[MountID]animation.Transform
}

// MountTransform returns the actor-space transform for a mount.
func (p Pose) MountTransform(id MountID) (animation.Transform, bool) {
	if p.Mounts == nil {
		return animation.Transform{}, false
	}
	t, ok := p.Mounts[id]
	return t, ok
}

// Pose samples the model at elapsed seconds for clip. A missing clip falls
// back to idle (or a rest pose when the model has no clips). The returned maps
// are freshly allocated and safe for the caller to mutate.
func (m *Model) Pose(clip animation.ClipID, seconds float32) Pose {
	return m.PoseOnArc(clip, seconds, 0)
}

// PoseOnArc compensates planted feet for the path turn in radians per
// gait cycle. A zero turn samples a straight walk in the actor's frame.
func (m *Model) PoseOnArc(clip animation.ClipID, seconds, turn float32) Pose {
	out := Pose{
		Clip:   clip,
		Parts:  make(map[animation.PartID]animation.Transform),
		Actor:  make(map[animation.PartID]animation.Transform),
		Mounts: make(map[MountID]animation.Transform),
	}
	if m == nil {
		return out
	}
	for _, p := range m.Parts {
		out.Parts[p.ID] = p.Rest
	}
	var sampled animation.Pose
	if c, ok := m.Clips[clip]; ok {
		local, _ := c.ResolveTime(seconds)
		out.Time = local
		sampled = c.Sample(seconds)
	} else if c, ok := m.Clips[ClipIdle]; ok {
		out.Clip = ClipIdle
		local, _ := c.ResolveTime(seconds)
		out.Time = local
		sampled = c.Sample(seconds)
	}
	for part, tr := range sampled {
		if _, ok := out.Parts[part]; ok {
			out.Parts[part] = tr
		}
	}
	if m.groundBoots {
		m.groundResident(&out, turn)
	}
	// Resolve the part hierarchy in actor space. Recursion memoizes parents;
	// Validate() guards against cycles, but guard here too for safety.
	world := make(map[animation.PartID]worldXf, len(m.Parts))
	var resolve func(animation.PartID, map[animation.PartID]bool) worldXf
	resolve = func(id animation.PartID, visiting map[animation.PartID]bool) worldXf {
		if w, ok := world[id]; ok {
			return w
		}
		part, ok := m.Part(id)
		if !ok || visiting[id] {
			return worldIdentity()
		}
		var parentW worldXf
		if part.Parent == "" {
			parentW = worldIdentity()
		} else {
			visiting[id] = true
			parentW = resolve(part.Parent, visiting)
			delete(visiting, id)
		}
		local := out.Parts[id]
		w := composeWorld(parentW, local)
		world[id] = w
		return w
	}
	for _, p := range m.Parts {
		visiting := map[animation.PartID]bool{}
		w := resolve(p.ID, visiting)
		out.Actor[p.ID] = w.toTransform()
	}
	// Reclining and seated poses use authored leg angles. Retain those
	// angles and translate the full hierarchy (including mount parents)
	// by the residual penetration, measured against the real boot meshes.
	if m.groundBoots {
		var lift float32
		for _, id := range []animation.PartID{PartShinL, PartShinR} {
			part, ok := m.Part(id)
			if !ok || part.Mesh == nil {
				continue
			}
			w := world[id]
			for _, v := range part.Mesh.Vertices {
				lift = max(lift, -w.pos.Y-w.rot[1][0]*v.Pos.X-w.rot[1][1]*v.Pos.Y-w.rot[1][2]*v.Pos.Z)
			}
		}
		if lift > 0.00001 {
			root := out.Parts[PartPelvis]
			root.Pos.Y += lift
			out.Parts[PartPelvis] = root
			for id, w := range world {
				w.pos.Y += lift
				world[id] = w
				out.Actor[id] = w.toTransform()
			}
		}
	}
	for _, mt := range m.Mounts {
		parentW, ok := world[mt.Parent]
		if !ok {
			parentW = worldIdentity()
		}
		w := composeWorld(parentW, mt.Rest)
		if out.Clip == ClipFarmHoe && mt.ID == MountHandRTool {
			w.rot = hoeWrist(w, out.Time)
		}
		out.Mounts[mt.ID] = w.toTransform()
	}
	return out
}

// mat3 is a row-major 3×3 rotation matrix. It is internal to pose
// resolution; callers receive Euler transforms from Pose.
type mat3 [3][3]float32

func mat3Identity() mat3 {
	return mat3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
}

// eulerMatrix builds R = Rz(z) * Ry(y) * Rx(x) for Euler XYZ radians.
func eulerMatrix(r animation.Vec3) mat3 {
	sx, cx := sinCos(r.X)
	sy, cy := sinCos(r.Y)
	sz, cz := sinCos(r.Z)
	return mat3{
		{cz * cy, cz*sy*sx - sz*cx, cz*sy*cx + sz*sx},
		{sz * cy, sz*sy*sx + cz*cx, sz*sy*cx - cz*sx},
		{-sy, cy * sx, cy * cx},
	}
}

func sinCos(v float32) (float32, float32) {
	return float32(math.Sin(float64(v))), float32(math.Cos(float64(v)))
}

func (a mat3) mul(b mat3) mat3 {
	var out mat3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			out[i][j] = a[i][0]*b[0][j] + a[i][1]*b[1][j] + a[i][2]*b[2][j]
		}
	}
	return out
}

func (a mat3) mulVec(v animation.Vec3) animation.Vec3 {
	return animation.V(
		a[0][0]*v.X+a[0][1]*v.Y+a[0][2]*v.Z,
		a[1][0]*v.X+a[1][1]*v.Y+a[1][2]*v.Z,
		a[2][0]*v.X+a[2][1]*v.Y+a[2][2]*v.Z,
	)
}

// eulerFromMat3 decomposes R = Rz(y) * Ry(y) * Rx(x). Gimbal cases are
// clamped deterministically.
func eulerFromMat3(r mat3) animation.Vec3 {
	sy := -r[2][0]
	if sy > 1 {
		sy = 1
	}
	if sy < -1 {
		sy = -1
	}
	cy := float32(math.Sqrt(float64(max(0, 1-sy*sy))))
	var y, x, z float32
	if cy > 1e-5 {
		y = float32(math.Asin(float64(sy)))
		x = float32(math.Atan2(float64(r[2][1]), float64(r[2][2])))
		z = float32(math.Atan2(float64(r[1][0]), float64(r[0][0])))
	} else {
		// Gimbal lock: fold the lost degree into Z deterministically.
		y = float32(math.Copysign(math.Pi/2, float64(sy)))
		x = float32(math.Atan2(float64(-r[1][2]), float64(r[1][1])))
		z = 0
	}
	return animation.V(x, y, z)
}

// worldXf is the internal resolved actor-space transform: rotation is kept as
// a matrix so parent-child composition and mount sampling do not accumulate
// Euler decomposition error.
type worldXf struct {
	pos   animation.Vec3
	rot   mat3
	scale animation.Vec3
}

func worldIdentity() worldXf {
	return worldXf{rot: mat3Identity(), scale: animation.V(1, 1, 1)}
}

func composeWorld(parent worldXf, local animation.Transform) worldXf {
	localScale := local.EffectiveScale()
	// p = parent.pos + parent.R * (parent.scale * local.pos)
	scaledPos := parent.scale.Mul(local.Pos)
	rotated := parent.rot.mulVec(scaledPos)
	pos := parent.pos.Add(rotated)
	rot := parent.rot.mul(eulerMatrix(local.Rot))
	scale := parent.scale.Mul(localScale)
	return worldXf{pos: pos, rot: rot, scale: scale}
}

func (w worldXf) toTransform() animation.Transform {
	return animation.NewTransform(w.pos, eulerFromMat3(w.rot), w.scale)
}
