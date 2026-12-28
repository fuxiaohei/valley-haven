package buildmesh

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

// Sample asset IDs used by the 0.3.0 preview and later formal entries.
const (
	MainHallSampleID   = "bld-main-hall-lv1"
	LumberCampSampleID = "bld-lumber-camp"
	StockpileSampleID  = "bld-stockpile-yard"
)

// SampleStageMesh is one stage component mesh of a sample building. Stage is
// the construction phase label (blueprint/frame/partial/done); Part matches
// the StageTimeline part ID. Ephemeral parts (blueprint lines, scaffolding)
// are shown during construction only and are excluded from the finished mesh.
type SampleStageMesh struct {
	Part      animation.PartID
	Stage     animation.StageID
	Mesh      *mesh.PropMesh
	Ephemeral bool
}

// SampleMount is a named attachment point on a stage part for later moving
// parts (signs, tarps, saws...). Offset is relative to the parent part.
type SampleMount struct {
	ID     string
	Parent animation.PartID
	Offset animation.Transform
}

// SampleBuilding is a self-contained sample asset: finished LOD0 mesh,
// per-part stage meshes, the shared stage timeline and moving-part mounts.
// It only uses animation/mesh types and never imports theme/kit.
type SampleBuilding struct {
	ID          string
	Finished    *mesh.PropMesh
	StageMeshes []SampleStageMesh
	Timeline    animation.StageTimeline
	Mounts      []SampleMount
}

// StageMesh returns the stage mesh for a part ID.
func (b *SampleBuilding) StageMesh(part animation.PartID) (SampleStageMesh, bool) {
	if b == nil {
		return SampleStageMesh{}, false
	}
	for _, sm := range b.StageMeshes {
		if sm.Part == part {
			return sm, true
		}
	}
	return SampleStageMesh{}, false
}

// Validate checks mesh legality, part/timeline parity, stage coverage, and
// mount parent references.
func (b *SampleBuilding) Validate() error {
	if b == nil {
		return fmt.Errorf("buildmesh: nil sample building")
	}
	if b.ID == "" {
		return fmt.Errorf("buildmesh: sample building has empty ID")
	}
	if err := validateSampleMesh(b.Finished); err != nil {
		return fmt.Errorf("buildmesh: sample %q finished mesh: %w", b.ID, err)
	}
	if len(b.StageMeshes) == 0 {
		return fmt.Errorf("buildmesh: sample %q has no stage meshes", b.ID)
	}
	if err := b.Timeline.Validate(); err != nil {
		return fmt.Errorf("buildmesh: sample %q timeline: %w", b.ID, err)
	}
	parts := make(map[animation.PartID]SampleStageMesh, len(b.StageMeshes))
	for i, sm := range b.StageMeshes {
		if sm.Part == "" {
			return fmt.Errorf("buildmesh: sample %q stage mesh %d has empty part", b.ID, i)
		}
		if sm.Stage == "" {
			return fmt.Errorf("buildmesh: sample %q stage mesh %q has empty stage", b.ID, sm.Part)
		}
		if _, dup := parts[sm.Part]; dup {
			return fmt.Errorf("buildmesh: sample %q duplicate stage mesh part %q", b.ID, sm.Part)
		}
		if err := validateSampleMesh(sm.Mesh); err != nil {
			return fmt.Errorf("buildmesh: sample %q stage %q: %w", b.ID, sm.Part, err)
		}
		if sm.Ephemeral && !samplePartEndsBeforeDone(b.Timeline, sm.Part) {
			return fmt.Errorf("buildmesh: sample %q ephemeral part %q must end before progress 1", b.ID, sm.Part)
		}
		parts[sm.Part] = sm
	}
	if len(b.Timeline.Parts) != len(b.StageMeshes) {
		return fmt.Errorf("buildmesh: sample %q has %d stage meshes and %d timeline parts", b.ID, len(b.StageMeshes), len(b.Timeline.Parts))
	}
	for _, tp := range b.Timeline.Parts {
		if _, ok := parts[tp.Part]; !ok {
			return fmt.Errorf("buildmesh: sample %q timeline part %q has no stage mesh", b.ID, tp.Part)
		}
	}
	mounts := make(map[string]bool, len(b.Mounts))
	for i, mt := range b.Mounts {
		if mt.ID == "" {
			return fmt.Errorf("buildmesh: sample %q mount %d has empty ID", b.ID, i)
		}
		if mounts[mt.ID] {
			return fmt.Errorf("buildmesh: sample %q duplicate mount %q", b.ID, mt.ID)
		}
		mounts[mt.ID] = true
		if _, ok := parts[mt.Parent]; !ok {
			return fmt.Errorf("buildmesh: sample %q mount %q has unknown parent %q", b.ID, mt.ID, mt.Parent)
		}
		if !mt.Offset.IsFinite() {
			return fmt.Errorf("buildmesh: sample %q mount %q has non-finite offset", b.ID, mt.ID)
		}
	}
	return nil
}

func samplePartEndsBeforeDone(tl animation.StageTimeline, part animation.PartID) bool {
	for _, tp := range tl.Parts {
		if tp.Part == part {
			return tp.End < 1
		}
	}
	return false
}

func validateSampleMesh(m *mesh.PropMesh) error {
	if m == nil {
		return fmt.Errorf("nil mesh")
	}
	if len(m.Vertices) == 0 || len(m.Indices) == 0 {
		return fmt.Errorf("empty mesh")
	}
	if len(m.Indices)%3 != 0 {
		return fmt.Errorf("%d indices is not a triangle list", len(m.Indices))
	}
	for _, idx := range m.Indices {
		if int(idx) >= len(m.Vertices) {
			return fmt.Errorf("index %d out of range (%d vertices)", idx, len(m.Vertices))
		}
	}
	for i, v := range m.Vertices {
		for _, f := range []float32{
			v.Pos.X, v.Pos.Y, v.Pos.Z,
			v.Normal.X, v.Normal.Y, v.Normal.Z,
			v.Color.X, v.Color.Y, v.Color.Z, v.Color.W,
		} {
			if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
				return fmt.Errorf("vertex %d has non-finite component", i)
			}
		}
		if l := v.Normal.Dot(v.Normal); math.Abs(float64(l)-1) > 1e-3 {
			return fmt.Errorf("vertex %d normal length^2 = %v", i, l)
		}
	}
	return nil
}

func appendSampleMesh(dst, src *mesh.PropMesh) {
	if dst == nil || src == nil {
		return
	}
	base := uint32(len(dst.Vertices))
	dst.Vertices = append(dst.Vertices, src.Vertices...)
	for _, idx := range src.Indices {
		dst.Indices = append(dst.Indices, idx+base)
	}
}

func sampleBuilder() *structureBuilder {
	return &structureBuilder{m: &mesh.PropMesh{}}
}

func sampleTransformAt(pos animation.Vec3) animation.Transform {
	return animation.NewTransform(pos, animation.V(0, 0, 0), animation.V(1, 1, 1))
}

func sampleIdentity() animation.Transform { return sampleTransformAt(animation.V(0, 0, 0)) }

func sampleStagePart(part animation.PartID, stage animation.StageID, start, end, fadeIn, fadeOut float32, from, to animation.Vec3) animation.StagePart {
	return animation.StagePart{
		Part: part, Stage: stage, Start: start, End: end,
		From: sampleTransformAt(from), To: sampleTransformAt(to),
		FadeIn: fadeIn, FadeOut: fadeOut,
	}
}

func sampleBuilding(id string, stageMeshes []SampleStageMesh, timelineParts []animation.StagePart, mounts []SampleMount) *SampleBuilding {
	finished := &mesh.PropMesh{}
	for _, sm := range stageMeshes {
		// As in the cottage builder, reserve untagged faces for exposed timber.
		for i := range sm.Mesh.Vertices {
			v := &sm.Mesh.Vertices[i]
			if v.Color.W == matDefault {
				v.Color.W = matWood
			}
		}
		if !sm.Ephemeral {
			appendSampleMesh(finished, sm.Mesh)
		}
	}
	return &SampleBuilding{
		ID:          id,
		Finished:    finished,
		StageMeshes: stageMeshes,
		Timeline:    animation.StageTimeline{Parts: timelineParts},
		Mounts:      mounts,
	}
}

var (
	sStone       = mesh.HexLinear(0x9a8e7c)
	sStoneDark   = mesh.HexLinear(0x7b7062)
	sStoneLight  = mesh.HexLinear(0xb5a993)
	sPlaster     = mesh.HexLinear(0xf0dfbd)
	sPlasterDark = mesh.HexLinear(0xd9c7a3)
	sWood        = mesh.HexLinear(0xa17751)
	sWoodDark    = mesh.HexLinear(0x785439)
	sWoodLight   = mesh.HexLinear(0xb27f51)
	sThatchDark  = mesh.HexLinear(0xa9854b)
	sRope        = mesh.HexLinear(0x6b5a40)
	sGlass       = mesh.HexLinear(0x456066)
	sShutter     = mesh.HexLinear(0x5d7058)
	sBlueprint   = mesh.HexLinear(0xe4c887)
	sBark        = mesh.HexLinear(0x89633f)
	sEndGrain    = mesh.HexLinear(0xc79a62)
	sIron        = mesh.HexLinear(0x555b63)
	sBrass       = mesh.HexLinear(0xb7a06a)
	sCanvas      = mesh.HexLinear(0xcdbb96)
)

func appendSampleLog(m *mesh.PropMesh, from, to math3d.Vec3, radius float32, sides int, bark, end math3d.Vec3) {
	dir := to.Sub(from)
	if dir.Dot(dir) < 1e-8 {
		return
	}
	dir = dir.Norm()
	mesh.AppendCylinder(m, from, to, radius, sides, bark)
	// Slightly smaller end-grain discs protrude at both ends so the log reads
	// as cut wood rather than a solid cylinder.
	mesh.AppendCylinder(m, from, from.Sub(dir.Scale(0.02)), radius*0.86, sides, end)
	mesh.AppendCylinder(m, to, to.Add(dir.Scale(0.02)), radius*0.86, sides, end)
}

// AppendMainHallSample appends the finished main hall mesh into dst (when
// non-nil) and returns the full sample building description.
func AppendMainHallSample(dst *mesh.PropMesh) *SampleBuilding {
	b := MainHallSample()
	if dst != nil {
		appendSampleMesh(dst, b.Finished)
	}
	return b
}

// MainHallSample builds the 0.3.0 Lv1 thatched main hall sample: a 9 m x
// 5.5 m longhouse with stone base, timber frame, plastered walls, steep
// thatched roof, front porch and a side tool lean-to. Four construction stages
// are described as individual stage meshes + a StageTimeline:
//
//	blueprint lines (ephemeral) -> foundation/base
//	frame posts + scaffolding (scaffolding ephemeral)
//	partial walls/gables + roof frame
//	done thatch + porch + windows + tool shed
func MainHallSample() *SampleBuilding {
	const (
		halfX  = float32(3.7)
		halfZ  = float32(2.1)
		plateY = float32(2.85)
		ridgeY = float32(4.86)
		wallT  = float32(0.15)
	)
	// 1) Blueprint stakes + ground outline (ephemeral).
	bp := sampleBuilder()
	bp.box(-4.15, 0.02, -2.45, 4.15, 0.06, -2.37, sBlueprint)
	bp.box(-4.15, 0.02, 2.37, 4.15, 0.06, 2.45, sBlueprint)
	bp.box(-4.15, 0.02, -2.45, -4.07, 0.06, 2.45, sBlueprint)
	bp.box(4.07, 0.02, -2.45, 4.15, 0.06, 2.45, sBlueprint)
	// inner main-body outline
	bp.box(-halfX, 0.025, -halfZ, halfX, 0.05, -halfZ+0.06, sBlueprint)
	bp.box(-halfX, 0.025, halfZ-0.06, halfX, 0.05, halfZ, sBlueprint)
	bp.box(-halfX, 0.025, -halfZ, -halfX+0.06, 0.05, halfZ, sBlueprint)
	bp.box(halfX-0.06, 0.025, -halfZ, halfX, 0.05, halfZ, sBlueprint)
	// corner and intermediate stakes
	for _, p := range [][2]float32{
		{-4.15, -2.45}, {4.15, -2.45}, {-4.15, 2.45}, {4.15, 2.45},
		{0, -2.45}, {0, 2.45}, {-4.15, 0}, {4.15, 0},
	} {
		bp.box(p[0]-0.045, 0.0, p[1]-0.045, p[0]+0.045, 0.30, p[1]+0.045, sWoodLight)
	}
	// Pair each corner stake with a splayed brace and a tied guide cord.
	for _, sx := range []float32{-1, 1} {
		for _, sz := range []float32{-1, 1} {
			x, z := sx*4.15, sz*2.45
			bp.beam(math3d.Vec3{X: x, Y: .28, Z: z}, math3d.Vec3{X: x - .31*sx, Y: .035, Z: z}, .04, .046, sWood)
			mesh.AppendCylinder(bp.m, math3d.Vec3{X: x, Y: .23, Z: z}, math3d.Vec3{X: x, Y: .269, Z: z}, .072, 7, sCanvas)
		}
	}
	bpMesh := bp.m

	// 2) Stone foundation/base (persistent).
	fd := sampleBuilder()
	fd.box(-4.15, 0.0, -2.45, 4.15, 0.42, 2.45, sStone)
	// Protruding stone blocks around the front/back/side perimeter for a
	// hand-laid base course language.
	tones := []math3d.Vec3{sStone, sStoneDark, sStoneLight}
	for i := 0; i < 8; i++ {
		x0 := -4.05 + float32(i)*1.0125
		x1 := x0 + 0.92
		for _, z := range []float32{-2.49, 2.41} {
			// Only the exposed faces of these inset stones are visible.
			facing := func(x, y, w float32, tint math3d.Vec3) {
				faceZ := z
				if z > 0 {
					faceZ += .08
				}
				fd.quadHint(math3d.Vec3{X: x, Y: y, Z: faceZ}, math3d.Vec3{X: x + w, Y: y, Z: faceZ}, math3d.Vec3{X: x + w, Y: y + .18, Z: faceZ}, math3d.Vec3{X: x, Y: y + .18, Z: faceZ}, math3d.Vec3{Z: z}, tint)
			}
			facing(x0, .02+float32(i%2)*.015, x1-x0, tones[i%3])
			facing(x0+.12, .22, x1-x0-.04, tones[(i+1)%3])
		}
	}
	for i := 0; i < 4; i++ {
		z0 := -2.35 + float32(i)*1.18
		z1 := z0 + 1.08
		for _, x := range []float32{-4.19, 4.11} {
			fd.box(x, 0.04, z0, x+0.08, 0.38, z1, tones[(i+2)%3])
		}
	}
	// Corner plinth blocks.
	for _, s := range [][2]float32{{-4.18, -2.48}, {4.10, -2.48}, {-4.18, 2.40}, {4.10, 2.40}} {
		fd.box(s[0]-0.04, 0.0, s[1]-0.04, s[0]+0.16, 0.48, s[1]+0.16, sStoneLight)
	}
	fd.mark(0, len(fd.m.Vertices), matStone)
	// Staggered floorboards inside the stone course.
	for i := 0; i < 19; i++ {
		z := -2.28 + float32(i)*.24
		joint := float32(i%3-1) * 1.2
		for _, span := range [][2]float32{{-3.95, joint - .012}, {joint + .012, 3.95}} {
			fd.quadRaw(math3d.Vec3{X: span[0], Y: .43, Z: z}, math3d.Vec3{X: span[0], Y: .43, Z: z + .225}, math3d.Vec3{X: span[1], Y: .43, Z: z + .225}, math3d.Vec3{X: span[1], Y: .43, Z: z}, math3d.Vec3{Y: 1}, shadeLin(sWoodLight, .78+.35*mesh.Hash(uint64(i+13))))
		}
	}
	foundationMesh := fd.m

	// 3) Timber frame / posts / gable framing (persistent).
	fr := sampleBuilder()
	post := func(x, z float32) {
		fr.box(x-0.11, 0.42, z-0.11, x+0.11, plateY, z+0.11, sWoodDark)
	}
	for _, x := range []float32{-halfX, -1.36, 1.36, halfX} {
		for _, z := range []float32{-halfZ, halfZ} {
			post(x, z)
		}
	}
	for _, z := range []float32{-0.7, 0.7} {
		for _, x := range []float32{-halfX, halfX} {
			post(x, z)
		}
	}
	// Top wall plates.
	for _, z := range []float32{-halfZ, halfZ} {
		fr.box(-halfX-0.17, plateY-0.08, z-0.14, halfX+0.17, plateY+0.10, z+0.14, sWood)
	}
	for _, x := range []float32{-halfX, halfX} {
		fr.box(x-0.14, plateY-0.08, -halfZ-0.16, x+0.14, plateY+0.10, halfZ+0.16, sWood)
	}
	// Sill beams along the base top.
	for _, z := range []float32{-halfZ, halfZ} {
		fr.box(-halfX, 0.40, z-0.10, halfX, 0.52, z+0.10, sWoodDark)
	}
	// Diagonal braces at the front/back bays.
	for _, s := range []float32{-1, 1} {
		fr.beam(math3d.Vec3{X: s * 2.95, Y: 0.58, Z: halfZ + 0.02}, math3d.Vec3{X: s * 3.55, Y: 1.35, Z: halfZ + 0.02}, 0.08, 0.08, sWoodDark)
		fr.beam(math3d.Vec3{X: s * 2.95, Y: 0.58, Z: -halfZ - 0.02}, math3d.Vec3{X: s * 3.55, Y: 1.35, Z: -halfZ - 0.02}, 0.08, 0.08, sWoodDark)
	}
	frameMesh := fr.m

	// 4) Scaffolding around the main hall (ephemeral).
	sc := sampleBuilder()
	for _, x := range []float32{-3.95, 0, 3.95} {
		for _, z := range []float32{-2.28, 2.28} {
			sc.box(x-0.06, 0.0, z-0.06, x+0.06, 3.25, z+0.06, sWoodLight)
		}
	}
	for _, z := range []float32{-2.28, 2.28} {
		for _, y := range []float32{1.65, 3.10} {
			sc.box(-4.02, y, z-0.05, 4.02, y+0.10, z+0.05, sWoodLight)
		}
	}
	for _, x := range []float32{-3.95, 0, 3.95} {
		for _, y := range []float32{1.65, 3.10} {
			sc.box(x-0.05, y, -2.30, x+0.05, y+0.10, 2.30, sWoodLight)
		}
	}
	// Plank walkways front and back.
	for _, z := range []float32{-2.18, 2.05} {
		for i := 0; i < 4; i++ {
			x0 := -3.8 + float32(i)*1.92
			sc.box(x0, 1.75, z, x0+1.78, 1.83, z+0.42, sWood)
		}
	}
	// Diagonal scaffold braces on the long sides.
	for _, sx := range []float32{-1, 1} {
		sc.beam(math3d.Vec3{X: sx * 3.95, Y: 0.15, Z: 2.30}, math3d.Vec3{X: sx * 2.60, Y: 3.05, Z: 2.30}, 0.07, 0.07, sWoodLight)
		sc.beam(math3d.Vec3{X: sx * 3.95, Y: 0.15, Z: -2.30}, math3d.Vec3{X: sx * 2.60, Y: 3.05, Z: -2.30}, 0.07, 0.07, sWoodLight)
	}
	// A short ladder clears the front door, leaning onto the plank walk.
	for _, x := range []float32{-3.12, -2.69} {
		sc.beam(math3d.Vec3{X: x, Z: 3.04}, math3d.Vec3{X: x, Y: 2.04, Z: 2.35}, .052, .063, sWoodLight)
	}
	for i := 1; i <= 7; i++ {
		y := float32(i) * .251
		z := 3.04 - .69*y/2.04
		sc.box(-3.13, y, z-.035, -2.68, y+.045, z+.035, sWood)
	}
	scaffoldMesh := sc.m

	// 5) Plaster wall panels + gable triangles (persistent).
	wa := sampleBuilder()
	// Back wall, side walls, front wall split around the central doorway.
	wa.box(-halfX, 0.42, -halfZ, halfX, plateY, -halfZ+wallT, sPlaster)
	wa.box(-halfX, 0.42, -halfZ+wallT, -halfX+wallT, plateY, halfZ-wallT, sPlasterDark)
	wa.box(halfX-wallT, 0.42, -halfZ+wallT, halfX, plateY, halfZ-wallT, sPlasterDark)
	wa.box(-halfX, 0.42, halfZ-wallT, -0.78, plateY, halfZ, sPlaster)
	wa.box(0.78, 0.42, halfZ-wallT, halfX, plateY, halfZ, sPlaster)
	wa.box(-0.78, 2.30, halfZ-wallT, 0.78, plateY, halfZ, sPlasterDark)
	// Gable triangles at ±X ends.
	for _, sx := range []float32{-1, 1} {
		x := sx * halfX
		n := math3d.Vec3{X: sx}
		c := sPlasterDark
		if sx < 0 {
			c = sPlaster
		}
		// Slightly inset from the outer frame face.
		xx := x - sx*0.02
		wa.triRaw(
			math3d.Vec3{X: xx, Y: plateY, Z: -halfZ + 0.01},
			math3d.Vec3{X: xx, Y: plateY, Z: halfZ - 0.01},
			math3d.Vec3{X: xx, Y: ridgeY - 0.04, Z: 0},
			n, c,
		)
	}
	// The deep overhang shades the upper plaster; leave the sill warm.
	wa.gradeY(0, len(wa.m.Vertices), math3d.Vec3{X: 1.1, Y: 1.05, Z: .99}, math3d.Vec3{X: .52, Y: .54, Z: .56})
	wa.mark(0, len(wa.m.Vertices), matPlaster)
	for _, side := range []float32{-1, 1} {
		for _, x := range []float32{-3.46, 3.46} {
			wa.box(x-.055, .44, side*2.14-.055, x+.055, 2.69, side*2.14+.055, sWood)
		}
	}
	wallsMesh := wa.m

	// 6) Roof frame: ridge beam, gable end framing, rafters, purlins (persistent).
	rf := sampleBuilder()
	rf.box(-4.02, ridgeY-0.18, -0.09, 4.02, ridgeY+0.02, 0.09, sWoodDark)
	// Gable end framing (king post + diagonal struts) on both ±X ends.
	for _, sx := range []float32{-1, 1} {
		x := sx * (halfX + 0.03)
		rf.box(x-0.075, plateY, -0.09, x+0.075, ridgeY-0.06, 0.09, sWoodDark)
		rf.box(x-0.065, plateY+0.02, -halfZ, x+0.065, plateY+0.14, halfZ, sWood)
		for _, sz := range []float32{-1, 1} {
			rf.beam(math3d.Vec3{X: x, Y: plateY + 0.10, Z: sz * 1.70}, math3d.Vec3{X: x, Y: ridgeY - 0.35, Z: 0}, 0.09, 0.10, sWoodDark)
		}
	}
	for _, x := range []float32{-3.78, -2.26, -0.75, 0.75, 2.26, 3.78} {
		for _, sz := range []float32{-1, 1} {
			rf.beam(
				math3d.Vec3{X: x, Y: ridgeY - 0.12, Z: 0},
				math3d.Vec3{X: x, Y: 2.86, Z: sz * 2.66},
				0.11, 0.14, sWoodDark,
			)
		}
	}
	for _, sz := range []float32{-1, 1} {
		for _, t := range []float32{0.35, 0.72, 1.0} {
			y := ridgeY - 0.10 + (2.88-(ridgeY-0.10))*t
			z := sz * 2.66 * t
			rf.beam(
				math3d.Vec3{X: -4.04, Y: y, Z: z},
				math3d.Vec3{X: 4.04, Y: y, Z: z},
				0.09, 0.10, sWood,
			)
		}
	}
	// Short collar ties under the ridge.
	for _, x := range []float32{-2.26, 2.26} {
		rf.beam(
			math3d.Vec3{X: x, Y: ridgeY - 0.71, Z: -1.15},
			math3d.Vec3{X: x, Y: ridgeY - 0.71, Z: 1.15},
			0.08, 0.09, sWood,
		)
	}
	roofFrameMesh := rf.m

	// 7) Layered thatch roof + ridge cap (persistent).
	th := sampleBuilder()
	for _, side := range []float32{-1, 1} {
		th.reedSlope(0, 4.28, 5.12, 2.93, 0, side*2.98, 64, uint64(52+side))
	}
	// Narrow timber pole, rope ties and a broken sod seam at the crest.
	ridge := func(x float32) math3d.Vec3 { return math3d.Vec3{X: x, Y: 5.17 + .009*x*x} }
	for i := -4; i < 4; i++ {
		x := float32(i) * 1.1
		a, b := ridge(x), ridge(x+1.1)
		mesh.AppendCylinder(th.m, a, b, .115, 5, sWoodDark)
		tieStart := len(th.m.Vertices)
		mesh.AppendLimb(th.m, mixLin(a, b, .46), mixLin(a, b, .50), .127, .127, 5, sCanvas)
		th.mark(tieStart, len(th.m.Vertices), matRope)
	}
	sodStart := len(th.m.Vertices)
	for _, side := range []float32{-1, 1} {
		var last math3d.Vec3
		for i := 0; i <= 48; i++ {
			x := -4.28 + float32(i)*8.56/48
			h := mesh.Hash(uint64(47*i+2) + uint64(side+1))
			edge := ridge(x).Add(math3d.Vec3{Y: -.13 - .18*h, Z: side * (.20 + .16*h)})
			if i > 0 {
				th.quadHint(ridge(last.X), ridge(x), edge, last, math3d.Vec3{Y: 1}, shadeLin(mesh.HexLinear(0x84963e), .61+.46*h))
			}
			last = edge
		}
	}
	// Small irregular tufts grow from both sides of the ridge pole.
	for i := 0; i < 112; i++ {
		h := mesh.Hash(uint64(i + 44))
		x := -4.21 + float32(i)*.0755 + .085*(h-.5)
		side := float32(1 - 2*(i%2))
		a := ridge(x).Add(math3d.Vec3{Y: -.089, Z: side * (.13 + .082*h)})
		th.triHint(a, a.Add(math3d.Vec3{X: .052 + .059*h}), a.Add(math3d.Vec3{X: .16 * (h - .26), Y: .079 + .19*mesh.Hash(uint64(729+i)), Z: side * .053}), math3d.Vec3{Y: .55, Z: side}, shadeLin(mesh.HexLinear(0xb7b849), .48+.69*h))
	}
	th.mark(sodStart, len(th.m.Vertices), matGrass)
	thatchMesh := th.m

	// 8) Front porch + door + awning (persistent).
	po := sampleBuilder()
	// Door panel and frame.
	po.box(-0.68, 0.44, halfZ+0.02, 0.68, 2.28, halfZ+0.09, sWoodDark)
	po.box(-0.86, 0.42, halfZ-0.02, -0.72, 2.38, halfZ+0.13, sWood)
	po.box(0.72, 0.42, halfZ-0.02, 0.86, 2.38, halfZ+0.13, sWood)
	po.box(-0.96, 2.28, halfZ-0.02, 0.96, 2.42, halfZ+0.14, sWood)
	po.box(0.38, 1.18, halfZ+0.09, 0.50, 1.28, halfZ+0.14, sBrass)
	// Hinges and simple plank lines on the door.
	for _, y := range []float32{0.95, 1.85} {
		po.quadRaw(math3d.Vec3{X: -.66, Y: y, Z: 2.22}, math3d.Vec3{X: -.36, Y: y, Z: 2.22}, math3d.Vec3{X: -.36, Y: y + .07, Z: 2.22}, math3d.Vec3{X: -.66, Y: y + .07, Z: 2.22}, math3d.Vec3{Z: 1}, sIron)
	}
	po.quadRaw(math3d.Vec3{X: -.018, Y: .46, Z: 2.217}, math3d.Vec3{X: .018, Y: .46, Z: 2.217}, math3d.Vec3{X: .018, Y: 2.26, Z: 2.217}, math3d.Vec3{X: -.018, Y: 2.26, Z: 2.217}, math3d.Vec3{Z: 1}, sWood)
	// Porch slab and two steps.
	stoop := len(po.m.Vertices)
	po.box(-1.35, 0, halfZ, 1.35, 0.44, 2.72, sStoneLight)
	po.box(-1.12, .0, 2.72, 1.12, 0.30, 2.94, sStone)
	po.box(-1.05, .0, 2.94, 1.05, .145, 3.18, sStoneLight)
	// Chipped flagstones lead off the bottom step; each rim tapers
	// to ground level so no vertical edges float above the lane.
	for i, slab := range [][4]float32{{-.54, 3.37, .42, .18}, {.30, 3.39, .37, .19}, {-.16, 3.76, .43, .20}, {.13, 4.13, .3, .15}} {
		center := math3d.Vec3{X: slab[0], Y: .043, Z: slab[1]}
		edge := func(j int) math3d.Vec3 {
			angle := float64(j)*math.Pi/4 + .18*float64(i)
			r := .88 + .14*mesh.Hash(uint64(8*i+j%8))
			return math3d.Vec3{X: center.X + slab[2]*r*float32(math.Cos(angle)), Y: .003, Z: center.Z + slab[3]*r*float32(math.Sin(angle))}
		}
		for j := 0; j < 8; j++ {
			po.triHint(center, edge(j+1), edge(j), math3d.Vec3Up(), shadeLin(sStone, .78+.15*float32(i%2)))
		}
	}
	po.mark(stoop, len(po.m.Vertices), matStone)
	// Posts, top beams and braces.
	for _, s := range []float32{-1, 1} {
		po.box(s*1.25-0.075, 0.44, 2.58, s*1.25+0.075, 2.38, 2.73, sWood)
		po.beam(math3d.Vec3{X: s * 1.25, Y: 2.36, Z: 2.65}, math3d.Vec3{X: s * 1.25, Y: 2.70, Z: halfZ}, 0.10, 0.10, sWoodDark)
		po.beam(math3d.Vec3{X: s * 1.25, Y: 2.31, Z: 2.62}, math3d.Vec3{X: s * 0.95, Y: 2.12, Z: 2.65}, 0.07, 0.07, sWoodDark)
	}
	po.box(-1.42, 2.30, 2.58, 1.42, 2.402, 2.72, sWood)
	// Small thatched awning sloping from the wall to the porch posts.
	po.reedSlope(0, 1.72, 2.79, 2.22, 2, 3.1, 22, 73)
	for i := -4; i <= 4; i++ {
		x := float32(i) * .145
		po.quadRaw(math3d.Vec3{X: x - .068, Y: .46, Z: 2.203}, math3d.Vec3{X: x + .068, Y: .46, Z: 2.203}, math3d.Vec3{X: x + .068, Y: 2.25, Z: 2.203}, math3d.Vec3{X: x - .068, Y: 2.25, Z: 2.203}, math3d.Vec3{Z: 1}, shadeLin(sWood, .68+.36*mesh.Hash(uint64(i+5))))
	}
	// The little lantern hangs inside the eave, beside the latch.
	po.box(.925, 1.64, 2.46, 1.105, 1.90, 2.64, mesh.HexLinear(0xffcd74))
	for _, y := range []float32{1.60, 1.9} {
		po.box(.898, y, 2.433, 1.132, y+.045, 2.667, sIron)
	}
	mesh.AppendLimb(po.m, math3d.Vec3{X: 1.015, Y: 1.94, Z: 2.55}, math3d.Vec3{X: 1.015, Y: 2.335, Z: 2.6}, .013, .013, 4, sIron)
	po.hallDoorstep()
	porchMesh := po.m

	// 9) Windows and shutters (persistent).
	wn := sampleBuilder()
	// Front windows (facing +Z) either side of the door.
	for _, cx := range []float32{-2.45, 2.45} {
		z := halfZ
		glassStart := len(wn.m.Vertices)
		wn.box(cx-0.48, 0.98, z+0.02, cx+0.48, 1.82, z+0.07, sGlass)
		wn.mark(glassStart, len(wn.m.Vertices), matPane)
		wn.box(cx-0.56, 0.90, z+0.04, cx-0.48, 1.90, z+0.12, sWood)
		wn.box(cx+0.48, 0.90, z+0.04, cx+0.56, 1.90, z+0.12, sWood)
		wn.box(cx-0.56, 1.82, z+0.04, cx+0.56, 1.92, z+0.12, sWood)
		wn.box(cx-0.60, 0.86, z+0.04, cx+0.60, 0.94, z+0.14, sWoodDark)
		// Flower troughs below the shutters.
		wn.box(cx-.58, .72, z+.09, cx+.58, .91, z+.37, sWoodLight)
		wn.box(cx-.61, .86, z+.08, cx+.61, .92, z+.39, sWoodDark)
		wn.flowerBox(cx, z+.23)
		// Cross mullion.
		wn.box(cx-0.035, 0.94, z+0.07, cx+0.035, 1.82, z+0.105, sWood)
		wn.box(cx-0.48, 1.36, z+0.07, cx+0.48, 1.41, z+0.105, sWood)
		// Shutters folded open at each side.
		for _, sx := range []float32{-1, 1} {
			sx0 := cx + sx*0.66
			for _, y := range []float32{1.05, 1.66} {
				x := sx0 + sx*.13
				wn.quadRaw(math3d.Vec3{X: x - .125, Y: y, Z: z + .112}, math3d.Vec3{X: x + .125, Y: y, Z: z + .112}, math3d.Vec3{X: x + .125, Y: y + .054, Z: z + .112}, math3d.Vec3{X: x - .125, Y: y + .054, Z: z + .112}, math3d.Vec3{Z: 1}, sWoodLight)
			}
			wn.box(min(sx0, sx0+sx*0.26), 0.94, z+0.03, max(sx0, sx0+sx*0.26), 1.86, z+0.10, sShutter)
		}
	}
	// Side windows on ±X walls (thin along X, centered on z=0).
	for _, sx := range []float32{-1, 1} {
		x := sx * halfX
		xo := x + sx*0.02
		xi := x + sx*0.12
		xa, xb := min(xo, xi), max(xo, xi)
		glassStart := len(wn.m.Vertices)
		wn.box(xa, 1.00, -0.42, xb, 1.76, 0.42, sGlass)
		wn.mark(glassStart, len(wn.m.Vertices), matPane)
		// Top/bottom/side frames, slightly proud of the glass.
		fo, fi := x+sx*0.02, x+sx*0.14
		fa, fb := min(fo, fi), max(fo, fi)
		wn.box(fa, 0.90, -0.52, fb, 1.00, 0.52, sWood)
		wn.box(fa, 1.76, -0.52, fb, 1.86, 0.52, sWood)
		wn.box(fa, 0.90, -0.54, fb, 1.86, -0.40, sWood)
		wn.box(fa, 0.90, 0.40, fb, 1.86, 0.54, sWood)
	}
	windowsMesh := wn.m

	// 10) Side tool lean-to with workbench and tools (persistent).
	ts := sampleBuilder()
	// Sloping thatch/shingle roof from the hall wall out to the -X post line.
	mesh.AppendRoofPanel(ts.m,
		math3d.Vec3{X: -4.58, Y: 2.02, Z: -1.24},
		math3d.Vec3{X: -4.58, Y: 2.02, Z: 1.24},
		math3d.Vec3{X: -3.72, Y: 2.56, Z: 1.24},
		math3d.Vec3{X: -3.72, Y: 2.56, Z: -1.24},
		0.12, sThatchDark)
	for i := -3; i <= 3; i++ {
		z := float32(i) * .32
		ts.beam(math3d.Vec3{X: -4.59, Y: 2.05, Z: z}, math3d.Vec3{X: -3.72, Y: 2.59, Z: z}, .037, .043, sWoodLight)
	}
	for _, z := range []float32{-1.08, 1.08} {
		ts.box(-4.48, 0.0, z-0.065, -4.35, 2.10, z+0.065, sWood)
		ts.beam(math3d.Vec3{X: -4.40, Y: 2.02, Z: z}, math3d.Vec3{X: -3.72, Y: 2.42, Z: z}, 0.09, 0.09, sWoodDark)
	}
	ts.box(-4.46, 2.02, -1.20, -4.34, 2.14, 1.20, sWood)
	// Workbench top, legs, lower shelf and a few tools/blocks.
	ts.box(-4.34, 0.78, -0.82, -3.80, 0.88, 0.82, sWoodLight)
	for _, z := range []float32{-0.70, 0.70} {
		ts.box(-4.29, 0.0, z-0.055, -4.19, 0.78, z+0.055, sWoodDark)
		ts.box(-3.95, 0.0, z-0.055, -3.85, 0.78, z+0.055, sWoodDark)
	}
	ts.box(-4.32, 0.24, -0.72, -3.86, 0.32, 0.72, sWood)
	// Plank and mallet/box on the bench.
	ts.box(-4.28, 0.88, -0.55, -3.88, 0.97, -0.05, sWood)
	ts.box(-4.20, 0.88, 0.18, -3.90, 1.00, 0.54, sWoodDark)
	ts.box(-4.26, 0.93, -0.38, -4.05, 1.12, -0.20, sIron)
	// A couple of stacked logs under the bench.
	appendSampleLog(ts.m, math3d.Vec3{X: -4.22, Y: 0.40, Z: -0.64}, math3d.Vec3{X: -3.90, Y: 0.40, Z: 0.20}, 0.075, 6, sBark, sEndGrain)
	toolshedMesh := ts.m

	stageMeshes := []SampleStageMesh{
		{Part: "blueprint", Stage: animation.StageBlueprint, Mesh: bpMesh, Ephemeral: true},
		{Part: "foundation", Stage: animation.StageBlueprint, Mesh: foundationMesh},
		{Part: "frame", Stage: animation.StageFrame, Mesh: frameMesh},
		{Part: "scaffold", Stage: animation.StageFrame, Mesh: scaffoldMesh, Ephemeral: true},
		{Part: "walls", Stage: animation.StagePartial, Mesh: wallsMesh},
		{Part: "roof_frame", Stage: animation.StagePartial, Mesh: roofFrameMesh},
		{Part: "thatch", Stage: animation.StageDone, Mesh: thatchMesh},
		{Part: "porch", Stage: animation.StageDone, Mesh: porchMesh},
		{Part: "windows", Stage: animation.StageDone, Mesh: windowsMesh},
		{Part: "tool_shed", Stage: animation.StageDone, Mesh: toolshedMesh},
	}
	timeline := []animation.StagePart{
		sampleStagePart("blueprint", animation.StageBlueprint, 0.00, 0.16, 0.02, 0.04, animation.V(0, 0, 0), animation.V(0, 0, 0)),
		sampleStagePart("foundation", animation.StageBlueprint, 0.08, 1.0, 0.04, 0, animation.V(0, -0.22, 0), animation.V(0, 0, 0)),
		sampleStagePart("frame", animation.StageFrame, 0.16, 1.0, 0.04, 0, animation.V(0, -0.12, 0), animation.V(0, 0, 0)),
		sampleStagePart("scaffold", animation.StageFrame, 0.18, 0.82, 0.04, 0.08, animation.V(0, 0, 0), animation.V(0, 0, 0)),
		sampleStagePart("walls", animation.StagePartial, 0.34, 1.0, 0.05, 0, animation.V(0, -0.08, 0), animation.V(0, 0, 0)),
		sampleStagePart("roof_frame", animation.StagePartial, 0.52, 1.0, 0.04, 0, animation.V(0, -0.16, 0), animation.V(0, 0, 0)),
		sampleStagePart("thatch", animation.StageDone, 0.70, 1.0, 0.06, 0, animation.V(0, -0.12, 0), animation.V(0, 0, 0)),
		sampleStagePart("porch", animation.StageDone, 0.78, 1.0, 0.05, 0, animation.V(0, -0.10, 0), animation.V(0, 0, 0)),
		sampleStagePart("windows", animation.StageDone, 0.82, 1.0, 0.04, 0, animation.V(0, -0.06, 0), animation.V(0, 0, 0)),
		sampleStagePart("tool_shed", animation.StageDone, 0.86, 1.0, 0.05, 0, animation.V(0, -0.10, 0), animation.V(0, 0, 0)),
	}
	return sampleBuilding(MainHallSampleID, stageMeshes, timeline, nil)
}

// AppendLumberCampSample appends the finished lumber camp sample mesh into
// dst (when non-nil) and returns its stage description.
func AppendLumberCampSample(dst *mesh.PropMesh) *SampleBuilding {
	b := LumberCampSample()
	if dst != nil {
		appendSampleMesh(dst, b.Finished)
	}
	return b
}

// LumberCampSample builds the 0.3.0 lumber camp sample: open wood shelter with
// thatched/plank roof, back wall planks, stacked logs, sawbuck and tool rack.
// Stages: frame (shelter/saw frame), partial (roof/planks + log pile), done
// (saw/tools). A future saw pivot and hanging lantern mount are provided.
func LumberCampSample() *SampleBuilding {
	// 1) Frame posts and beams (persistent).
	fr := sampleBuilder()
	// Shelter posts around x[-2.25,0.05], z[-1.65,-0.15].
	for _, x := range []float32{-2.25, 0.05} {
		for _, z := range []float32{-1.65, -0.15} {
			// Step the rear posts up under the pitch, clear of the straw surface.
			top := float32(2.34)
			if z < -1 {
				top = 2.59
			}
			fr.box(x-0.08, 0.0, z-0.08, x+0.08, top, z+0.08, sWoodDark)
		}
	}
	// Top beams and shelter braces.
	for _, z := range []float32{-1.65, -0.15} {
		fr.beam(math3d.Vec3{X: -2.35, Y: 2.30, Z: z}, math3d.Vec3{X: 0.15, Y: 2.30, Z: z}, 0.10, 0.10, sWood)
	}
	for _, x := range []float32{-2.25, 0.05} {
		fr.beam(math3d.Vec3{X: x, Y: 2.60, Z: -1.70}, math3d.Vec3{X: x, Y: 2.32, Z: -0.10}, 0.09, 0.09, sWood)
	}
	for _, x := range []float32{-2.25, 0.05} {
		fr.beam(math3d.Vec3{X: x, Y: 0.25, Z: -1.60}, math3d.Vec3{X: x, Y: 2.10, Z: -0.35}, 0.07, 0.07, sWoodDark)
	}
	// Sawbuck frame uprights (front-center work area).
	sawX := []float32{-1.20, 0.35}
	for _, x := range sawX {
		for _, sz := range []float32{-1, 1} {
			fr.beam(math3d.Vec3{X: x, Y: 0.05, Z: .92 + sz*.34}, math3d.Vec3{X: x, Y: 1.09, Z: .92 - sz*.11}, 0.08, 0.08, sWoodDark)
		}
	}
	fr.beam(math3d.Vec3{X: -1.30, Y: 0.86, Z: 0.92}, math3d.Vec3{X: 0.45, Y: 0.86, Z: 0.92}, 0.09, 0.09, sWood)
	frameMesh := fr.m

	// 2) Shelter roof, back/side planks and workbench (persistent).
	sh := sampleBuilder()
	sh.reedSlope(-1.1, 1.42, 2.73, 2.36, -1.96, .27, 38, 291)
	for i := 0; i < 7; i++ {
		x := -2.4 + float32(i)*.43
		sh.beam(math3d.Vec3{X: x, Y: 2.762, Z: -1.88}, math3d.Vec3{X: x, Y: 2.39, Z: .18}, .043, .052, sWoodLight)
	}
	// Back wall planks and one side wall plank panel.
	sh.box(-2.20, 0.06, -1.80, 0.0, 2.25, -1.70, sWood)
	sh.box(-2.34, 0.06, -1.74, -2.24, 2.25, -0.10, sWoodDark)
	for i := 0; i < 5; i++ {
		y := 0.35 + float32(i)*0.38
		sh.box(-2.18, y, -1.84, 0.0, y+0.06, -1.76, sWoodDark)
	}
	// Workbench under the shelter back wall.
	sh.box(-1.95, 0.72, -1.56, -0.35, 0.82, -1.24, sWoodLight)
	for _, x := range []float32{-1.82, -0.48} {
		sh.box(x-0.06, 0.0, -1.53, x+0.06, 0.72, -1.41, sWoodDark)
		sh.box(x-0.06, 0.0, -1.39, x+0.06, 0.72, -1.27, sWoodDark)
	}
	sh.box(-1.80, 0.82, -1.48, -1.40, 0.96, -1.30, sWood)
	shelterMesh := sh.m

	// 3) Log pile right side (persistent).
	lg := sampleBuilder()
	// Bottom row 3 logs, top row 2, one more on top.
	logZ := []float32{-1.32, -0.96, -0.60}
	for _, z := range logZ {
		appendSampleLog(lg.m, math3d.Vec3{X: 0.75, Y: 0.15, Z: z}, math3d.Vec3{X: 2.35, Y: 0.15, Z: z}, 0.14, 7, sBark, sEndGrain)
	}
	for _, z := range []float32{-1.14, -0.78} {
		appendSampleLog(lg.m, math3d.Vec3{X: 0.86, Y: 0.39, Z: z}, math3d.Vec3{X: 2.24, Y: 0.39, Z: z}, 0.13, 7, sBark, sEndGrain)
	}
	appendSampleLog(lg.m, math3d.Vec3{X: 0.98, Y: 0.62, Z: -0.96}, math3d.Vec3{X: 2.12, Y: 0.62, Z: -0.96}, 0.12, 7, sBark, sEndGrain)
	// Chopping block near the front-left corner.
	mesh.AppendCylinder(lg.m, math3d.Vec3{X: -2.05, Y: 0.0, Z: 1.15}, math3d.Vec3{X: -2.05, Y: 0.38, Z: 1.15}, 0.26, 7, sBark)
	mesh.AppendCylinder(lg.m, math3d.Vec3{X: -2.05, Y: 0.38, Z: 1.15}, math3d.Vec3{X: -2.05, Y: 0.40, Z: 1.15}, 0.24, 7, sEndGrain)
	logsMesh := lg.m

	// 4) Tools: long saw on sawbuck, axe at chopping block, rack/toolbox.
	tl := sampleBuilder()
	// Saw blade across the sawbuck with a wooden handle.
	tl.box(-1.25, 0.88, 0.86, 0.58, 0.95, 0.98, sIron)
	tl.box(0.55, 0.86, 0.82, 0.78, 0.97, 1.02, sWoodDark)
	for i := 0; i < 7; i++ {
		x := -1.15 + float32(i)*0.22
		tl.box(x, 0.84, 0.89, x+0.05, 0.88, 0.96, sIron)
	}
	// Axe stuck in chopping block (handle + head).
	tl.beam(math3d.Vec3{X: -2.05, Y: 0.40, Z: 1.15}, math3d.Vec3{X: -1.92, Y: 1.05, Z: 1.22}, 0.055, 0.055, sWoodLight)
	tl.box(-2.06, 0.52, 1.12, -1.88, 0.68, 1.28, sIron)
	// Tool rack under the shelter with handles.
	tl.box(-1.90, 1.35, -1.72, -0.40, 1.43, -1.66, sWoodDark)
	for _, x := range []float32{-1.62, -1.28, -0.94} {
		tl.box(x-0.03, 0.95, -1.69, x+0.03, 1.38, -1.63, sWoodLight)
	}
	// Small crate by the bench.
	tl.box(-0.30, 0.0, -1.58, 0.08, 0.42, -1.20, sWood)
	tl.box(-0.26, 0.42, -1.54, 0.04, 0.48, -1.24, sWoodDark)
	// A low stack of fresh planks straddles two wooden sleepers.
	for _, x := range []float32{1.12, 2.02} {
		tl.box(x-.055, 0, -.33, x+.055, .086, .37, sWoodDark)
	}
	for i := 0; i < 4; i++ {
		y := .086 + .065*float32(i)
		for _, z := range []float32{-.28, .025} {
			x := .88 + .136*mesh.Hash(uint64(16*i+int((z+.3)*10)))
			tl.box(x, y, z, x+1.32, y+.06, z+.28, shadeLin(sWoodLight, 1.07+.23*mesh.Hash(uint64(7*i))))
		}
	}
	tl.splitWood(1.31, .46)
	// Chips scatter out from the block, away from the walking aisle.
	for i := 0; i < 32; i++ {
		a := float64(i) * 2.4
		r := .29 + .27*mesh.Hash(uint64(51+i))
		p := math3d.Vec3{X: -2.05 + r*float32(math.Cos(a)), Y: .009, Z: 1.15 + r*float32(math.Sin(a))}
		tl.triHint(p, p.Add(math3d.Vec3{X: .045, Z: .012}), p.Add(math3d.Vec3{X: .09 * float32(math.Sin(a)), Y: .025, Z: .077}), math3d.Vec3Up(), shadeLin(sEndGrain, .74+.48*mesh.Hash(uint64(i))))
	}
	toolsMesh := tl.m

	stageMeshes := []SampleStageMesh{
		{Part: "frame", Stage: animation.StageFrame, Mesh: frameMesh},
		{Part: "shelter", Stage: animation.StagePartial, Mesh: shelterMesh},
		{Part: "logs", Stage: animation.StagePartial, Mesh: logsMesh},
		{Part: "tools", Stage: animation.StageDone, Mesh: toolsMesh},
	}
	timeline := []animation.StagePart{
		sampleStagePart("frame", animation.StageFrame, 0.04, 1.0, 0.05, 0, animation.V(0, -0.12, 0), animation.V(0, 0, 0)),
		sampleStagePart("shelter", animation.StagePartial, 0.30, 1.0, 0.05, 0, animation.V(0, -0.10, 0), animation.V(0, 0, 0)),
		sampleStagePart("logs", animation.StagePartial, 0.42, 1.0, 0.05, 0, animation.V(0, -0.08, 0), animation.V(0, 0, 0)),
		sampleStagePart("tools", animation.StageDone, 0.72, 1.0, 0.05, 0, animation.V(0, -0.06, 0), animation.V(0, 0, 0)),
	}
	mounts := []SampleMount{
		{ID: "saw_pivot", Parent: "tools", Offset: sampleTransformAt(animation.V(-0.35, 1.05, 0.92))},
		{ID: "lantern_pivot", Parent: "frame", Offset: sampleTransformAt(animation.V(0.0, 2.20, -0.15))},
	}
	return sampleBuilding(LumberCampSampleID, stageMeshes, timeline, mounts)
}

// AppendStockpileSample appends the finished stockpile yard sample mesh into
// dst (when non-nil) and returns its stage description.
func AppendStockpileSample(dst *mesh.PropMesh) *SampleBuilding {
	b := StockpileSample()
	if dst != nil {
		appendSampleMesh(dst, b.Finished)
	}
	return b
}

// StockpileSample builds the 0.3.0 open storage yard sample: low perimeter
// fence with a front entrance gap, log stack, stone pile and stock marker/crate.
// Stages: frame (fence), partial (log/stone stacks), done (marker/crates).
func StockpileSample() *SampleBuilding {
	// 1) Low perimeter fence with a front-center gap (persistent).
	fn := sampleBuilder()
	const fy0, fy1 = float32(0.0), float32(0.78)
	// Posts around x[-2.2,2.2], z[-1.7,1.7] with gap x[-0.65,0.65] on z=1.7.
	post := func(x, z float32) {
		fn.box(x-.049, fy0, z-.049, x+.049, fy1, z+.049, sWood)
		fn.box(x-.061, fy1, z-.061, x+.061, fy1+.034, z+.061, sWoodLight)
		fn.box(x-.057, .01, z-.057, x+.057, .13, z+.057, sStoneDark)
	}
	for _, z := range []float32{-1.70, 1.70} {
		for _, x := range []float32{-2.20, -0.65, 0.65, 2.20} {
			post(x, z)
		}
	}
	for _, x := range []float32{-2.20, 2.20} {
		for _, z := range []float32{-0.55, 0.55} {
			post(x, z)
		}
	}
	// Two horizontal rails on each side (front left/right separated by gap).
	for _, z := range []float32{-1.68, 1.68} {
		xRuns := [][2]float32{{-2.20, 2.20}}
		if z > 0 {
			xRuns = [][2]float32{{-2.20, -0.65}, {0.65, 2.20}}
		}
		for _, xr := range xRuns {
			for _, y := range []float32{0.32, 0.566} {
				fn.box(xr[0], y, z-0.035, xr[1], y+0.061, z+0.035, sWood)
			}
		}
	}
	for _, x := range []float32{-2.18, 2.18} {
		for _, y := range []float32{0.32, 0.566} {
			fn.box(x-0.035, y, -1.70, x+0.035, y+0.061, 1.70, sWood)
		}
	}
	fenceMesh := fn.m

	// 2) Log stack left/back (persistent).
	lgs := sampleBuilder()
	for _, z := range []float32{-1.28, -0.92, -0.56} {
		appendSampleLog(lgs.m, math3d.Vec3{X: -1.82, Y: 0.14, Z: z}, math3d.Vec3{X: -0.28, Y: 0.14, Z: z}, 0.13, 7, sBark, sEndGrain)
	}
	for _, z := range []float32{-1.10, -0.74} {
		appendSampleLog(lgs.m, math3d.Vec3{X: -1.68, Y: 0.37, Z: z}, math3d.Vec3{X: -0.42, Y: 0.37, Z: z}, 0.12, 7, sBark, sEndGrain)
	}
	appendSampleLog(lgs.m, math3d.Vec3{X: -1.52, Y: 0.59, Z: -0.92}, math3d.Vec3{X: -0.58, Y: 0.59, Z: -0.92}, 0.11, 7, sBark, sEndGrain)
	logStackMesh := lgs.m

	// 3) Stone pile right/back (persistent).
	st := sampleBuilder()
	rock := func(x, z, r, h float32, col math3d.Vec3) {
		mesh.AppendTaperedPrism(st.m,
			math3d.Vec3{X: x, Y: 0.05, Z: z},
			math3d.Vec3{X: x + r*0.12, Y: h, Z: z - r*0.08},
			r, r*0.62, 5, col)
	}
	rock(0.72, -1.26, 0.34, 0.42, sStoneDark)
	rock(1.34, -1.34, 0.30, 0.34, sStone)
	rock(1.70, -0.84, 0.25, 0.28, sStoneLight)
	rock(0.82, -0.68, 0.27, 0.31, sStone)
	rock(1.28, -0.52, 0.24, 0.25, sStoneDark)
	rock(1.12, -1.02, 0.28, 0.52, sStoneLight)
	st.mark(0, len(st.m.Vertices), matStone)
	stonePileMesh := st.m

	// 4) Stock marker, crates and scale/bench (persistent).
	tb := sampleBuilder()
	// Notice board post at the entrance right side.
	tb.box(0.92, 0.0, 1.42, 1.02, 1.50, 1.52, sWoodDark)
	tb.box(0.62, 1.16, 1.40, 1.32, 1.56, 1.47, sWoodLight)
	tb.box(0.68, 1.22, 1.465, 1.26, 1.50, 1.485, sCanvas)
	// Two crates and a small sack pile by the fence.
	tb.box(-0.25, 0.0, 0.80, 0.38, 0.50, 1.32, sWood)
	tb.box(-0.20, 0.50, 0.85, 0.32, 0.57, 1.26, sWoodDark)
	tb.box(0.55, 0.0, 0.85, 1.02, 0.38, 1.30, sWoodDark)
	tb.box(0.62, 0.38, 0.92, 0.95, 0.44, 1.22, sWood)
	// Simple sack mounds near the stone pile.
	for i := 0; i < 3; i++ {
		x := 0.25 + float32(i)*0.28
		at := func(y float32) math3d.Vec3 { return math3d.Vec3{X: x + .11, Y: y, Z: -.16} }
		mesh.AppendTaperedPrism(tb.m, at(.006), at(.17), .104, .145, 7, sCanvas)
		mesh.AppendTaperedPrism(tb.m, at(.17), at(.29), .145, .045, 7, sCanvas)
		mesh.AppendCylinder(tb.m, at(.285), at(.31), .052, 6, sRope)
		mesh.AppendTaperedPrism(tb.m, at(.31), at(.35), .046, .084, 6, sCanvas)
	}
	// Battens, lid planks and diagonal bracing distinguish the two crates.
	for _, box := range [][4]float32{{-.25, .38, .50, 1.32}, {.55, 1.02, .38, 1.30}} {
		x0, x1, h, z := box[0], box[1], box[2], box[3]
		for _, x := range []float32{x0, x1 - .047} {
			tb.box(x, 0, z, x+.047, h, z+.03, sWoodLight)
		}
		for j := 0; j < 4; j++ {
			zz := z - float32(j)*.119
			tb.box(x0, h+.07, zz-.11, x1, h+.088, zz, shadeLin(sWoodLight, .85+.07*float32(j)))
		}
		tb.beam(math3d.Vec3{X: x0, Y: .02, Z: z + .021}, math3d.Vec3{X: x1, Y: h - .02, Z: z + .021}, .048, .026, sWoodLight)
	}
	toolsMesh := tb.m

	stageMeshes := []SampleStageMesh{
		{Part: "fence", Stage: animation.StageFrame, Mesh: fenceMesh},
		{Part: "log_stack", Stage: animation.StagePartial, Mesh: logStackMesh},
		{Part: "stone_pile", Stage: animation.StagePartial, Mesh: stonePileMesh},
		{Part: "stock_tools", Stage: animation.StageDone, Mesh: toolsMesh},
	}
	timeline := []animation.StagePart{
		sampleStagePart("fence", animation.StageFrame, 0.04, 1.0, 0.05, 0, animation.V(0, -0.10, 0), animation.V(0, 0, 0)),
		sampleStagePart("log_stack", animation.StagePartial, 0.30, 1.0, 0.05, 0, animation.V(0, -0.08, 0), animation.V(0, 0, 0)),
		sampleStagePart("stone_pile", animation.StagePartial, 0.42, 1.0, 0.05, 0, animation.V(0, -0.08, 0), animation.V(0, 0, 0)),
		sampleStagePart("stock_tools", animation.StageDone, 0.68, 1.0, 0.05, 0, animation.V(0, -0.06, 0), animation.V(0, 0, 0)),
	}
	mounts := []SampleMount{
		{ID: "tarp_pivot", Parent: "log_stack", Offset: sampleTransformAt(animation.V(-1.05, 0.78, -0.92))},
		{ID: "sign_pivot", Parent: "stock_tools", Offset: sampleTransformAt(animation.V(0.97, 1.36, 1.44))},
	}
	return sampleBuilding(StockpileSampleID, stageMeshes, timeline, mounts)
}
