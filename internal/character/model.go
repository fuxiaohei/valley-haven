// Package character holds the procedural segmented resident and livestock
// models, their part hierarchies, animation clips and deterministic pose
// sampling. It is pure CPU data built from internal/mesh and
// internal/animation: no NSGo, renderer or theme imports.
package character

import (
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// Part IDs for the default resident. The 12-part set stays within the
// 10–13 part budget and keeps head/hair replaceable.
const (
	PartPelvis    animation.PartID = "pelvis"
	PartTorso     animation.PartID = "torso"
	PartHead      animation.PartID = "head"
	PartHair      animation.PartID = "hair"
	PartUpperArmL animation.PartID = "upperarm_l"
	PartLowerArmL animation.PartID = "lowerarm_l"
	PartUpperArmR animation.PartID = "upperarm_r"
	PartLowerArmR animation.PartID = "lowerarm_r"
	PartThighL    animation.PartID = "thigh_l"
	PartShinL     animation.PartID = "shin_l"
	PartThighR    animation.PartID = "thigh_r"
	PartShinR     animation.PartID = "shin_r"
)

// Accessory part IDs frozen by docs/ASSETS.md §4.2. Resident variants attach
// them to the shared head/torso parts; they are not required on every model.
const (
	PartHat     animation.PartID = "hat"
	PartBeard   animation.PartID = "beard"
	PartApron   animation.PartID = "apron"
	PartBelt    animation.PartID = "belt"
	PartSatchel animation.PartID = "satchel"
	PartMantle  animation.PartID = "mantle"
	PartEmblem  animation.PartID = "emblem"
)

// MountID identifies an attachment point on the resident rig.
type MountID string

const (
	// MountHandRTool is the right-hand grip mount for tools such as the axe.
	MountHandRTool MountID = "hand_r_tool"
	// MountHandLTool is the left-hand/off-hand grip mount added for 0.3.1
	// residents (bows, tongs, milking buckets). resident-base keeps its two
	// 0.3.0 mounts.
	MountHandLTool MountID = "hand_l_tool"
	// MountBackCarry is the back/shoulder carry mount (placeholder in 0.3.0,
	// used by logs and other carried goods from 0.3.1).
	MountBackCarry MountID = "back_carry"
)

// Slot labels a replaceable part family (head, hair/hat, torso, arm, leg...).
type Slot string

const (
	SlotBody  Slot = "body"
	SlotTorso Slot = "torso"
	SlotHead  Slot = "head"
	SlotHair  Slot = "hair"
	SlotArm   Slot = "arm"
	SlotLeg   Slot = "leg"
	SlotHat   Slot = "hat"
	SlotBeard Slot = "beard"
	SlotApron Slot = "apron"
	SlotOther Slot = "accessory"
)

// Part is one rigid segment in the resident hierarchy. Rest is its default
// local transform relative to Parent (empty Parent means the actor root).
// Mesh vertices are authored around this part's pivot (joint).
type Part struct {
	ID     animation.PartID
	Parent animation.PartID
	Slot   Slot
	Rest   animation.Transform
	Mesh   *mesh.PropMesh
}

// Mount is an attachment point following a parent part.
type Mount struct {
	ID     MountID
	Parent animation.PartID
	Rest   animation.Transform
}

// Model is a complete resident or livestock rig: replaceable part meshes,
// mounts, the clip table and the pure metadata used by previews/gameplay.
// DefaultModel builds the 0.3.0 resident-base asset.
type Model struct {
	groundBoots  bool // 0.3.1 resident rig with pentagonal boot soles
	ID           string
	NameKey      string
	PreviewGroup string
	Parts        []Part
	Mounts       []Mount
	Clips        map[animation.ClipID]animation.Clip
	// ClipOrder is the canonical display/auto-play order for the model's
	// clips. Every entry must exist in Clips.
	ClipOrder []animation.ClipID
}

// Part returns the named part, if present.
func (m *Model) Part(id animation.PartID) (Part, bool) {
	if m == nil {
		return Part{}, false
	}
	for _, p := range m.Parts {
		if p.ID == id {
			return p, true
		}
	}
	return Part{}, false
}

// Mount returns the named mount, if present.
func (m *Model) Mount(id MountID) (Mount, bool) {
	if m == nil {
		return Mount{}, false
	}
	for _, mt := range m.Mounts {
		if mt.ID == id {
			return mt, true
		}
	}
	return Mount{}, false
}

// ClipIDs returns the clip IDs in stable display order.
func ClipIDs() []animation.ClipID {
	return []animation.ClipID{ClipIdle, ClipWalk, ClipCarryWalk, ClipChop}
}

// DefaultModel builds the resident-base asset: 12 procedural parts (pelvis,
// torso, head, hair, two-segment arms and legs), right-hand tool mount and
// back carry mount, plus the four 0.3.0 clips (idle, walk, carry-walk, chop).
func DefaultModel() *Model {
	m := &Model{
		ID:           "resident-base",
		NameKey:      "preview.asset.resident-base",
		PreviewGroup: "sample",
		Parts:        residentCoreParts(),
		Mounts:       residentCoreMounts(false),
		ClipOrder:    ClipIDs(),
	}
	m.Clips = buildClips(m)
	return m
}

func restTransform(x, y, z float32) animation.Transform {
	return animation.NewTransform(animation.V(x, y, z), animation.V(0, 0, 0), animation.V(1, 1, 1))
}

// residentCoreParts returns a fresh copy of the shared 12-part resident
// skeleton. Models replace meshes/append accessory parts, never edit each
// other's slices.
func residentCoreParts() []Part {
	rest := restTransform
	return []Part{
		{ID: PartPelvis, Parent: "", Slot: SlotBody, Rest: rest(0, 0.72, 0), Mesh: pelvisMesh()},
		{ID: PartTorso, Parent: PartPelvis, Slot: SlotTorso, Rest: rest(0, 0.12, 0), Mesh: torsoMesh()},
		{ID: PartHead, Parent: PartTorso, Slot: SlotHead, Rest: rest(0, 0.46, 0), Mesh: headMesh()},
		{ID: PartHair, Parent: PartHead, Slot: SlotHair, Rest: rest(0, 0, 0), Mesh: hairMesh()},
		{ID: PartUpperArmL, Parent: PartTorso, Slot: SlotArm, Rest: rest(-0.255, 0.35, 0), Mesh: upperArmMesh(-1)},
		{ID: PartLowerArmL, Parent: PartUpperArmL, Slot: SlotArm, Rest: rest(0, -0.26, 0), Mesh: lowerArmMesh(-1)},
		{ID: PartUpperArmR, Parent: PartTorso, Slot: SlotArm, Rest: rest(0.255, 0.35, 0), Mesh: upperArmMesh(1)},
		{ID: PartLowerArmR, Parent: PartUpperArmR, Slot: SlotArm, Rest: rest(0, -0.26, 0), Mesh: lowerArmMesh(1)},
		{ID: PartThighL, Parent: PartPelvis, Slot: SlotLeg, Rest: rest(-0.119, -0.02, 0), Mesh: thighMesh(-1)},
		{ID: PartShinL, Parent: PartThighL, Slot: SlotLeg, Rest: rest(0, -0.33, 0), Mesh: shinMesh(-1)},
		{ID: PartThighR, Parent: PartPelvis, Slot: SlotLeg, Rest: rest(0.119, -0.02, 0), Mesh: thighMesh(1)},
		{ID: PartShinR, Parent: PartThighR, Slot: SlotLeg, Rest: rest(0, -0.33, 0), Mesh: shinMesh(1)},
	}
}

// residentCoreMounts returns the resident mounts. The 0.3.1 variants opt
// into the left-hand tool mount; resident-base keeps the 0.3.0 two-mount set.
func residentCoreMounts(withLeft bool) []Mount {
	rest := restTransform
	right := Mount{ID: MountHandRTool, Parent: PartLowerArmR, Rest: rest(0, -0.25, 0.055)}
	back := Mount{ID: MountBackCarry, Parent: PartTorso, Rest: rest(0, 0.20, -0.195)}
	if !withLeft {
		return []Mount{right, back}
	}
	left := Mount{ID: MountHandLTool, Parent: PartLowerArmL, Rest: rest(0, -0.25, 0.055)}
	return []Mount{right, left, back}
}

func c(hex uint32) math3d.Vec3 { return mesh.HexLinear(hex) }

var (
	colSkin    = c(0xffc291)
	colSkinDk  = c(0xe58d63)
	colTunic   = c(0x589892)
	colTunicDk = c(0x306260)
	colPants   = c(0x78614d)
	colPantsDk = c(0x4b4034)
	colBoot    = c(0x804935)
	colBelt    = c(0x3a2b20)
	colBuckle  = c(0xb7a06a)
	colHair    = c(0x5c3d27)
	colHairDk  = c(0x452d1c)
	colCuff    = c(0xf4d59f)
)

// A stack of elliptical sections defines each part. Only the two ends
// need caps, leaving room for cuffs and folds within the resident budget.
type section struct {
	y, rx, rz, z float32
	col          math3d.Vec3
}

func turned(m *mesh.PropMesh, n int, rings ...section) {
	start := len(m.Vertices)
	for i, r := range rings[:len(rings)-1] {
		next := rings[i+1]
		for j := 0; j < n; j++ {
			point := func(a int, s section) math3d.Vec3 {
				angle := 2 * math.Pi * (float64(a) + .5) / float64(n)
				return math3d.Vec3{X: s.rx * float32(math.Sin(angle)), Y: s.y, Z: s.z + s.rz*float32(math.Cos(angle))}
			}
			a, b, d, e := point(j, r), point(j+1, r), point(j+1, next), point(j, next)
			mesh.AppendQuad(m, a, b, d, e, b.Sub(a).Cross(e.Sub(a)).Norm(), r.col)
		}
	}
	// Duplicate rim vertices so the flat caps never interpolate side normals.
	for _, top := range []bool{false, true} {
		offset, ny := start, float32(-1)
		if top {
			offset += 4*n*(len(rings)-2) + 3
			ny = 1
		}
		base := uint32(len(m.Vertices))
		for j := 0; j < n; j++ {
			v := m.Vertices[offset+4*j]
			v.Normal = math3d.Vec3{Y: ny}
			m.Vertices = append(m.Vertices, v)
		}
		for j := 1; j < n-1; j++ {
			a, b := base+uint32(j), base+uint32(j+1)
			if !top {
				a, b = b, a
			}
			m.Indices = append(m.Indices, base, a, b)
		}
	}
}

func pelvisMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 7,
		section{-.104, .257, .185, 0, colTunicDk},
		section{-.063, .253, .183, 0, colTunic},
		section{.074, .211, .168, 0, colBelt},
		section{.148, .216, .172, 0, colBelt},
	)
	mesh.AppendBox(m, math3d.Vec3{X: -.044, Y: .084, Z: .154}, math3d.Vec3{X: .044, Y: .137, Z: .181}, colBuckle)
	mesh.AppendBox(m, math3d.Vec3{X: -.231, Y: -.028, Z: .103}, math3d.Vec3{X: -.105, Y: .104, Z: .191}, c(0xb97539))
	return m
}

func torsoMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 8,
		section{.019, .208, .167, 0, colTunic},
		section{.165, .247, .199, .009, colTunic},
		section{.354, .262, .18, 0, colTunicDk},
		section{.423, .174, .136, 0, colTunicDk},
	)
	turned(m, 7,
		section{.337, .204, .198, .02, c(0xc94d2a)},
		section{.398, .237, .212, .015, c(0xfb7940)},
		section{.469, .147, .155, 0, colCuff},
	)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: -.079, Y: .215, Z: .196}, math3d.Vec3{Y: .375, Z: .207}, .016, .073, 5, c(0xd94f2b))
	return m
}

func headMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 10,
		section{-.018, .123, .119, .018, colSkin},
		section{.069, .207, .189, .01, colSkin},
		section{.226, .218, .204, 0, colSkin},
		section{.308, .152, .135, 0, colSkin},
	)
	for _, side := range []float32{-1, 1} {
		x := side * .078
		// Flat eye and cheek accents hug the front facets.
		face := func(cx, y, z, w, h float32, col math3d.Vec3) {
			mesh.AppendQuad(m, math3d.Vec3{X: cx - w, Y: y, Z: z}, math3d.Vec3{X: cx + w, Y: y, Z: z}, math3d.Vec3{X: cx + w, Y: y + h, Z: z}, math3d.Vec3{X: cx - w, Y: y + h, Z: z}, math3d.Vec3{Z: 1}, col)
		}
		face(x, .105, .194, .019, .044, colHairDk)
		face(x-.005, .133, .195, .005, .009, colCuff)
		face(x*1.45, .077, .173, .023, .013, c(0xe98968))
	}
	mesh.AppendBox(m, math3d.Vec3{X: -.023, Y: .074, Z: .191}, math3d.Vec3{X: .023, Y: .11, Z: .221}, colSkinDk)
	return m
}

func hairMesh() *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{.015, .171, .104, -.082, colHairDk},
		section{.191, .234, .172, -.06, colHair},
		section{.267, .206, .16, -.04, colHair},
	)
	for _, x := range []float32{-.193, .193} {
		mesh.AppendTaperedPrism(m, math3d.Vec3{X: x, Y: .076, Z: .051}, math3d.Vec3{X: x, Y: .231, Z: .054}, .032, .069, 4, colHair)
	}
	turned(m, 11,
		section{.221, .342, .285, -.014, c(0xb57738)},
		section{.239, .349, .291, -.014, c(0xf2bf5b)},
		section{.276, .241, .227, 0, c(0x99462b)},
		section{.324, .231, .219, 0, c(0xf5ca71)},
		section{.404, .192, .187, 0, c(0xfbd37b)},
		section{.433, .143, .138, 0, c(0xffda85)},
	)
	return m
}

func upperArmMesh(_ float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.278, .088, .091, 0, colCuff},
		section{-.225, .109, .104, 0, c(0xffe7bd)},
		section{-.092, .128, .137, 0, colTunicDk},
		section{.019, .119, .117, 0, colTunic},
		section{.073, .064, .074, 0, colTunic},
	)
	return m
}

func lowerArmMesh(side float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.309, .068, .069, .018, colSkin},
		section{-.244, .086, .083, .018, colSkin},
		section{-.184, .069, .066, 0, colSkinDk},
		section{-.08, .086, .084, 0, colSkin},
		section{.024, .084, .089, 0, colSkin},
	)
	mesh.AppendTaperedPrism(m, math3d.Vec3{X: -side * .058, Y: -.266, Z: .043}, math3d.Vec3{X: -side * .061, Y: -.192, Z: .051}, .033, .028, 3, colSkinDk)
	return m
}

func thighMesh(_ float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.36, .095, .106, .007, colPantsDk},
		section{-.29, .105, .119, 0, colPants},
		section{-.15, .129, .145, 0, colPants},
		section{.018, .108, .121, 0, colPants},
	)
	return m
}

func shinMesh(_ float32) *mesh.PropMesh {
	m := &mesh.PropMesh{}
	turned(m, 6,
		section{-.37, .116, .167, .047, colBelt},
		section{-.333, .117, .171, .047, colBoot},
		section{-.271, .11, .164, .048, colBoot},
		section{-.219, .096, .105, 0, colBoot},
		section{-.135, .113, .117, 0, c(0xab6d42)},
		section{-.087, .118, .123, 0, colPantsDk},
		section{.023, .098, .104, 0, colPantsDk},
	)
	return m
}

func validateMeshPart(m *mesh.PropMesh) error {
	if m == nil {
		return fmt.Errorf("nil mesh")
	}
	if len(m.Vertices) == 0 || len(m.Indices) == 0 {
		return fmt.Errorf("empty mesh")
	}
	if len(m.Indices)%3 != 0 {
		return fmt.Errorf("index count %d is not a triangle list", len(m.Indices))
	}
	for _, idx := range m.Indices {
		if int(idx) >= len(m.Vertices) {
			return fmt.Errorf("index %d out of range (%d vertices)", idx, len(m.Vertices))
		}
	}
	for i, v := range m.Vertices {
		for _, f := range []float32{v.Pos.X, v.Pos.Y, v.Pos.Z, v.Normal.X, v.Normal.Y, v.Normal.Z, v.Color.X, v.Color.Y, v.Color.Z, v.Color.W} {
			if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
				return fmt.Errorf("vertex %d has non-finite component", i)
			}
		}
	}
	return nil
}

// Validate checks model invariants: non-empty asset name key and preview
// group, unique part/mount IDs, valid parent links with no cycles, legal
// meshes, finite rest transforms, clips whose tracks only target declared
// parts, and a canonical clip order whose entries all exist.
func (m *Model) Validate() error {
	if m == nil {
		return fmt.Errorf("character: nil model")
	}
	if m.ID == "" {
		return fmt.Errorf("character: model has empty ID")
	}
	if strings.TrimSpace(m.NameKey) == "" {
		return fmt.Errorf("character: model %q has empty name key", m.ID)
	}
	if strings.TrimSpace(m.PreviewGroup) == "" {
		return fmt.Errorf("character: model %q has empty preview group", m.ID)
	}
	if len(m.Parts) == 0 {
		return fmt.Errorf("character: model %q has no parts", m.ID)
	}
	parts := make(map[animation.PartID]Part, len(m.Parts))
	for i, p := range m.Parts {
		if p.ID == "" {
			return fmt.Errorf("character: model %q part %d has empty ID", m.ID, i)
		}
		if _, dup := parts[p.ID]; dup {
			return fmt.Errorf("character: model %q duplicate part %q", m.ID, p.ID)
		}
		if !p.Rest.IsFinite() {
			return fmt.Errorf("character: model %q part %q has non-finite rest transform", m.ID, p.ID)
		}
		if err := validateMeshPart(p.Mesh); err != nil {
			return fmt.Errorf("character: model %q part %q: %w", m.ID, p.ID, err)
		}
		parts[p.ID] = p
	}
	for _, p := range m.Parts {
		if p.Parent == "" {
			continue
		}
		if _, ok := parts[p.Parent]; !ok {
			return fmt.Errorf("character: model %q part %q has unknown parent %q", m.ID, p.ID, p.Parent)
		}
	}
	// Parent-chain cycle check (walk up with a bounded step count).
	for _, p := range m.Parts {
		seen := map[animation.PartID]bool{p.ID: true}
		cur := p
		for cur.Parent != "" {
			if seen[cur.Parent] {
				return fmt.Errorf("character: model %q parent cycle at part %q", m.ID, p.ID)
			}
			seen[cur.Parent] = true
			parent, ok := parts[cur.Parent]
			if !ok {
				break
			}
			cur = parent
		}
	}
	mounts := make(map[MountID]Mount, len(m.Mounts))
	for i, mt := range m.Mounts {
		if mt.ID == "" {
			return fmt.Errorf("character: model %q mount %d has empty ID", m.ID, i)
		}
		if _, dup := mounts[mt.ID]; dup {
			return fmt.Errorf("character: model %q duplicate mount %q", m.ID, mt.ID)
		}
		if _, ok := parts[mt.Parent]; !ok {
			return fmt.Errorf("character: model %q mount %q has unknown parent %q", m.ID, mt.ID, mt.Parent)
		}
		if !mt.Rest.IsFinite() {
			return fmt.Errorf("character: model %q mount %q has non-finite rest transform", m.ID, mt.ID)
		}
		mounts[mt.ID] = mt
	}
	if len(m.Clips) == 0 {
		return fmt.Errorf("character: model %q has no clips", m.ID)
	}
	for id, clip := range m.Clips {
		if id == "" {
			return fmt.Errorf("character: model %q has clip with empty ID", m.ID)
		}
		if clip.ID != id {
			return fmt.Errorf("character: model %q clip key %q does not match clip.ID %q", m.ID, id, clip.ID)
		}
		if err := clip.Validate(); err != nil {
			return fmt.Errorf("character: model %q: %w", m.ID, err)
		}
		for _, track := range clip.Tracks {
			if _, ok := parts[track.Part]; !ok {
				return fmt.Errorf("character: model %q clip %q targets unknown part %q", m.ID, id, track.Part)
			}
		}
	}
	if len(m.ClipOrder) == 0 {
		return fmt.Errorf("character: model %q has no clip order", m.ID)
	}
	ordered := make(map[animation.ClipID]bool, len(m.ClipOrder))
	for i, id := range m.ClipOrder {
		if id == "" {
			return fmt.Errorf("character: model %q clip order %d has empty clip ID", m.ID, i)
		}
		if ordered[id] {
			return fmt.Errorf("character: model %q clip order lists %q twice", m.ID, id)
		}
		ordered[id] = true
		if _, ok := m.Clips[id]; !ok {
			return fmt.Errorf("character: model %q clip order entry %q is not a model clip", m.ID, id)
		}
	}
	return nil
}
