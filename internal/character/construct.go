package character

import (
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// ResidentVariant describes a 0.3.1 resident variant built on the shared
// 12-part resident skeleton and three mounts (right hand, left hand, back).
// PartMeshes replaces the mesh of an existing part by ID; Extras appends
// accessory parts (hat, beard, apron, ...) that reference existing parents.
// Clips/ClipOrder default to the 0.3.0 four-clip set used while variants are
// being built; later steps supply the full 28-clip table and canonical order.
type ResidentVariant struct {
	ID           string
	NameKey      string
	PreviewGroup string
	PartMeshes   map[animation.PartID]*mesh.PropMesh
	Extras       []Part
	// Scale optionally scales the whole rig uniformly (rest positions, mount
	// offsets and mesh vertices) while leaving rotations unchanged. Zero/one
	// means the baseline 1.7 m resident.
	Scale float32
	// RestRot adds local Euler rotation deltas after scaling, used for pose
	// silhouettes such as the elder's slight stoop.
	RestRot   map[animation.PartID]animation.Vec3
	Clips     map[animation.ClipID]animation.Clip
	ClipOrder []animation.ClipID
}

// NewResident builds a resident variant from the shared skeleton without
// copying pose logic. The returned model must still pass Validate (callers
// register it through the theme Bundle, which validates models).
func NewResident(v ResidentVariant) *Model {
	group := v.PreviewGroup
	if group == "" {
		group = "residents"
	}
	m := &Model{
		ID:           v.ID,
		NameKey:      v.NameKey,
		PreviewGroup: group,
		Parts:        residentCoreParts(),
		Mounts:       residentCoreMounts(true),
	}
	for id, pm := range v.PartMeshes {
		if pm == nil {
			continue
		}
		for i := range m.Parts {
			if m.Parts[i].ID == id {
				m.Parts[i].Mesh = pm
			}
		}
	}
	m.Parts = append(m.Parts, v.Extras...)
	if v.Scale > 0 && v.Scale != 1 {
		scaleResidentRig(m, v.Scale)
	}
	for id, delta := range v.RestRot {
		for i := range m.Parts {
			if m.Parts[i].ID == id {
				m.Parts[i].Rest.Rot = m.Parts[i].Rest.Rot.Add(delta)
			}
		}
	}
	if v.Clips != nil {
		m.Clips = cloneClips(v.Clips)
	} else {
		m.Clips = buildClips(m)
	}
	if len(v.ClipOrder) > 0 {
		m.ClipOrder = append([]animation.ClipID(nil), v.ClipOrder...)
	} else {
		m.ClipOrder = ClipIDs()
	}
	return m
}

func scaleResidentRig(m *Model, s float32) {
	for i := range m.Parts {
		p := &m.Parts[i]
		p.Rest.Pos = p.Rest.Pos.Scale(s)
		if p.Mesh != nil {
			p.Mesh = scaledPropMesh(p.Mesh, s)
		}
	}
	for i := range m.Mounts {
		m.Mounts[i].Rest.Pos = m.Mounts[i].Rest.Pos.Scale(s)
	}
}

func scaledPropMesh(src *mesh.PropMesh, s float32) *mesh.PropMesh {
	out := &mesh.PropMesh{
		Vertices: make([]mesh.PropVertex, len(src.Vertices)),
		Indices:  append([]uint32(nil), src.Indices...),
	}
	for i, v := range src.Vertices {
		v.Pos = v.Pos.Scale(s)
		out.Vertices[i] = v
	}
	return out
}

// LivestockRig describes a 0.3.1 livestock or prey actor rig. Livestock and
// game animals use the same Model/Pose/mount path as residents but bring
// their own parts, optional mounts, clip table and canonical clip order.
type LivestockRig struct {
	ID           string
	NameKey      string
	PreviewGroup string
	Parts        []Part
	Mounts       []Mount
	Clips        map[animation.ClipID]animation.Clip
	ClipOrder    []animation.ClipID
}

// NewLivestock builds a livestock Model from a rig description. The default
// PreviewGroup is "livestock"; callers supply the species clip table.
func NewLivestock(r LivestockRig) *Model {
	group := r.PreviewGroup
	if group == "" {
		group = "livestock"
	}
	return &Model{
		ID:           r.ID,
		NameKey:      r.NameKey,
		PreviewGroup: group,
		Parts:        append([]Part(nil), r.Parts...),
		Mounts:       append([]Mount(nil), r.Mounts...),
		Clips:        cloneClips(r.Clips),
		ClipOrder:    append([]animation.ClipID(nil), r.ClipOrder...),
	}
}

func cloneClips(in map[animation.ClipID]animation.Clip) map[animation.ClipID]animation.Clip {
	out := make(map[animation.ClipID]animation.Clip, len(in))
	for id, clip := range in {
		out[id] = clip
	}
	return out
}
