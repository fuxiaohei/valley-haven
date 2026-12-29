package character

import (
	"bytes"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"valleyhaven/internal/animation"
)

type livestockExpectation struct {
	parts       int
	minParts    int
	maxParts    int
	budget      int
	heightLo    float32
	heightHi    float32
	lengthLo    float32
	lengthHi    float32
	walkSpeed   float32
	clipOrder   []animation.ClipID
	headPart    animation.PartID
	excludeTail bool
	// leg parts used for the alternating-stride check.
	legLeft  animation.PartID
	legRight animation.PartID
}

var livestockExpectations = map[string]livestockExpectation{
	"animal-cow": {
		parts: 18, minParts: 16, maxParts: 20, budget: 1400,
		heightLo: 1.55, heightHi: 1.75, lengthLo: 2.0, lengthHi: 2.35,
		walkSpeed: cowWalkRootSpeed, clipOrder: GrazerClipIDs(), headPart: PartMuzzle, excludeTail: true,
		legLeft: PartLegFLUpper, legRight: PartLegFRUpper,
	},
	"animal-beef": {
		parts: 17, minParts: 16, maxParts: 20, budget: 1400,
		heightLo: 1.55, heightHi: 1.75, lengthLo: 2.0, lengthHi: 2.35,
		walkSpeed: cowWalkRootSpeed, clipOrder: GrazerClipIDs(), headPart: PartMuzzle, excludeTail: true,
		legLeft: PartLegFLUpper, legRight: PartLegFRUpper,
	},
	"animal-sheep": {
		parts: 16, minParts: 14, maxParts: 18, budget: 1000,
		heightLo: .90, heightHi: 1.10, lengthLo: 1.0, lengthHi: 1.2,
		walkSpeed: sheepWalkRootSpeed, clipOrder: GrazerClipIDs(), headPart: PartHead, excludeTail: true,
		legLeft: PartLegFLUpper, legRight: PartLegFRUpper,
	},
	"animal-pig": {
		parts: 14, minParts: 12, maxParts: 16, budget: 900,
		heightLo: .65, heightHi: .80, lengthLo: 1.0, lengthHi: 1.2,
		walkSpeed: pigWalkRootSpeed, clipOrder: GrazerClipIDs(), headPart: PartSnout, excludeTail: true,
		legLeft: PartLegFLUpper, legRight: PartLegFRUpper,
	},
	"animal-chicken": {
		parts: 11, minParts: 10, maxParts: 14, budget: 450,
		heightLo: .38, heightHi: .46, lengthLo: .44, lengthHi: .54,
		walkSpeed: chickenWalkRootSpeed, clipOrder: PoultryClipIDs(), headPart: PartBeak,
		legLeft: PartLegL, legRight: PartLegR,
	},
	"animal-rooster": {
		parts: 11, minParts: 10, maxParts: 14, budget: 450,
		heightLo: .46, heightHi: .56, lengthLo: .53, lengthHi: .68,
		walkSpeed: chickenWalkRootSpeed, clipOrder: PoultryClipIDs(), headPart: PartBeak,
		legLeft: PartLegL, legRight: PartLegR,
	},
}

var livestockOrder = []string{"animal-cow", "animal-beef", "animal-sheep", "animal-pig", "animal-chicken", "animal-rooster"}

func TestLivestockCatalogOrderAndMetadata(t *testing.T) {
	models := Livestock()
	if len(models) != len(livestockOrder) {
		t.Fatalf("Livestock count = %d, want %d", len(models), len(livestockOrder))
	}
	for i, m := range models {
		wantID := livestockOrder[i]
		if m.ID != wantID {
			t.Fatalf("livestock[%d] ID = %q, want %q", i, m.ID, wantID)
		}
		exp, ok := livestockExpectations[wantID]
		if !ok {
			t.Fatalf("no expectation for %q", wantID)
		}
		if err := m.Validate(); err != nil {
			t.Fatalf("%s Validate: %v", m.ID, err)
		}
		if m.NameKey != "preview.asset."+m.ID {
			t.Fatalf("%s NameKey = %q", m.ID, m.NameKey)
		}
		if m.PreviewGroup != "livestock" {
			t.Fatalf("%s PreviewGroup = %q, want livestock", m.ID, m.PreviewGroup)
		}
		if len(m.Mounts) != 0 {
			t.Fatalf("%s mounts = %d, want 0 (no required livestock mounts)", m.ID, len(m.Mounts))
		}
		if len(m.Parts) != exp.parts {
			t.Fatalf("%s parts = %d, want %d", m.ID, len(m.Parts), exp.parts)
		}
		if len(m.Clips) != 5 || len(m.ClipOrder) != 5 {
			t.Fatalf("%s clips/order = %d/%d, want 5/5", m.ID, len(m.Clips), len(m.ClipOrder))
		}
		for j, cid := range exp.clipOrder {
			if m.ClipOrder[j] != cid {
				t.Fatalf("%s clip order[%d] = %q, want %q", m.ID, j, m.ClipOrder[j], cid)
			}
			if _, ok := m.Clips[cid]; !ok {
				t.Fatalf("%s missing clip %q", m.ID, cid)
			}
		}
	}
}

func TestLivestockClipTablesDurationsAndRootSpeeds(t *testing.T) {
	for _, m := range Livestock() {
		exp := livestockExpectations[m.ID]
		wantDur := map[animation.ClipID]float32{
			ClipIdle:    clipLivestockIdleDuration,
			ClipWalk:    clipLivestockWalkDuration,
			ClipGraze:   clipLivestockGrazeDuration,
			ClipStartle: clipLivestockStartleDuration,
			ClipRest:    clipLivestockRestDuration,
		}
		if m.ID == "animal-chicken" || m.ID == "animal-rooster" {
			wantDur = map[animation.ClipID]float32{
				ClipIdle:    clipChickenIdleDuration,
				ClipWalk:    clipChickenWalkDuration,
				ClipPeck:    clipChickenPeckDuration,
				ClipStartle: clipChickenStartleDuration,
				ClipRest:    clipChickenRestDuration,
			}
		}
		if len(m.Clips) != len(wantDur) {
			t.Fatalf("%s clips = %d, want %d", m.ID, len(m.Clips), len(wantDur))
		}
		for cid, want := range wantDur {
			c, ok := m.Clips[cid]
			if !ok {
				t.Fatalf("%s missing clip %q", m.ID, cid)
			}
			if err := c.Validate(); err != nil {
				t.Fatalf("%s clip %q Validate: %v", m.ID, cid, err)
			}
			if !approx(c.Duration, want, 1e-6) {
				t.Fatalf("%s clip %q duration = %v, want %v", m.ID, cid, c.Duration, want)
			}
			wantLoop := cid != ClipStartle
			if c.Loop != wantLoop {
				t.Fatalf("%s clip %q Loop = %v, want %v", m.ID, cid, c.Loop, wantLoop)
			}
			wantSpeed := float32(0)
			if cid == ClipWalk {
				wantSpeed = exp.walkSpeed
			}
			if !approx(c.RootSpeed, wantSpeed, 1e-6) {
				t.Fatalf("%s clip %q RootSpeed = %v, want %v", m.ID, cid, c.RootSpeed, wantSpeed)
			}
			if cid == ClipWalk && c.RootSpeed <= 0 {
				t.Fatalf("%s walk root speed must be positive", m.ID)
			}
		}
	}
}

func livestockPartRestPos(m *Model, id animation.PartID) math3d.Vec3 {
	pos := math3d.Vec3{}
	for cur := id; cur != ""; {
		p, ok := m.Part(cur)
		if !ok {
			break
		}
		pos.X += p.Rest.Pos.X
		pos.Y += p.Rest.Pos.Y
		pos.Z += p.Rest.Pos.Z
		cur = p.Parent
	}
	return pos
}

// livestockRestBounds returns the union of every part mesh in rest pose. All
// livestock rest rotations are zero, so accumulating rest translations is
// exact; the test checks that assumption too. skip excludes one part (the
// tail) so body length can be measured from rump to nose.
func livestockRestBounds(m *Model, skip animation.PartID) (min, max math3d.Vec3) {
	min = math3d.Vec3{X: 1e9, Y: 1e9, Z: 1e9}
	max = math3d.Vec3{X: -1e9, Y: -1e9, Z: -1e9}
	for _, p := range m.Parts {
		if p.ID == skip {
			continue
		}
		base := livestockPartRestPos(m, p.ID)
		for _, v := range p.Mesh.Vertices {
			pos := base.Add(v.Pos)
			if pos.X < min.X {
				min.X = pos.X
			}
			if pos.Y < min.Y {
				min.Y = pos.Y
			}
			if pos.Z < min.Z {
				min.Z = pos.Z
			}
			if pos.X > max.X {
				max.X = pos.X
			}
			if pos.Y > max.Y {
				max.Y = pos.Y
			}
			if pos.Z > max.Z {
				max.Z = pos.Z
			}
		}
	}
	return min, max
}

func TestLivestockPartsBudgetProportionsAndFacing(t *testing.T) {
	for _, m := range Livestock() {
		exp := livestockExpectations[m.ID]
		if len(m.Parts) < exp.minParts || len(m.Parts) > exp.maxParts {
			t.Fatalf("%s parts = %d, want %d..%d", m.ID, len(m.Parts), exp.minParts, exp.maxParts)
		}
		tris := 0
		for _, p := range m.Parts {
			if p.Rest.Rot != (animation.Vec3{}) {
				t.Fatalf("%s part %q has non-zero rest rotation %+v; livestock bounds assume zero rest rotation", m.ID, p.ID, p.Rest.Rot)
			}
			tris += len(p.Mesh.Indices) / 3
		}
		if tris > exp.budget {
			t.Fatalf("%s tris = %d, budget %d", m.ID, tris, exp.budget)
		}
		if tris < 300 {
			t.Fatalf("%s tris = %d, want at least the 300-tri baseline", m.ID, tris)
		}
		skip := animation.PartID("")
		if exp.excludeTail {
			skip = PartTail
		}
		min, max := livestockRestBounds(m, skip)
		if min.Y < -.03 || min.Y > .03 {
			t.Fatalf("%s feet min Y = %v, want ~0", m.ID, min.Y)
		}
		height := max.Y
		if height < exp.heightLo || height > exp.heightHi {
			t.Fatalf("%s height = %v, want %v..%v", m.ID, height, exp.heightLo, exp.heightHi)
		}
		length := max.Z - min.Z
		if length < exp.lengthLo || length > exp.lengthHi {
			t.Fatalf("%s body length (tail excluded=%v) = %v, want %v..%v", m.ID, exp.excludeTail, length, exp.lengthLo, exp.lengthHi)
		}
		// Front is +Z: the forward-most detail part sits ahead of the body and
		// the tail trails behind it.
		bodyPos := livestockPartRestPos(m, PartBody)
		headPos := livestockPartRestPos(m, exp.headPart)
		if headPos.Z <= bodyPos.Z || headPos.Z <= 0 {
			t.Fatalf("%s head part %q z = %v, want ahead of body z = %v (+Z facing)", m.ID, exp.headPart, headPos.Z, bodyPos.Z)
		}
		if tailPos := livestockPartRestPos(m, PartTail); tailPos.Z >= bodyPos.Z {
			t.Fatalf("%s tail z = %v, want behind body z = %v", m.ID, tailPos.Z, bodyPos.Z)
		}
		t.Logf("%s: %d parts, %d tris, height %.2f m, length %.2f m (tail excluded=%v)", m.ID, len(m.Parts), tris, height, length, exp.excludeTail)
	}
}

func TestLivestockClipsFiniteLoopSeamsAndStartle(t *testing.T) {
	for _, m := range Livestock() {
		for _, cid := range m.ClipOrder {
			c := m.Clips[cid]
			times := []float32{-0.2, 0, .1, c.Duration * .25, c.Duration * .5, c.Duration * .75, c.Duration, c.Duration + .3}
			for _, at := range times {
				p := m.Pose(cid, at)
				if p.Clip != cid {
					t.Fatalf("%s Pose(%q,%v).Clip = %q", m.ID, cid, at, p.Clip)
				}
				for _, part := range m.Parts {
					tr, ok := p.Parts[part.ID]
					if !ok || !transformFinite(tr) {
						t.Fatalf("%s %s local part %q invalid: %+v", m.ID, cid, part.ID, tr)
					}
					atr, ok := p.Actor[part.ID]
					if !ok || !transformFinite(atr) {
						t.Fatalf("%s %s actor part %q invalid: %+v", m.ID, cid, part.ID, atr)
					}
				}
				if len(p.Mounts) != 0 {
					t.Fatalf("%s %s pose mounts = %d, want 0", m.ID, cid, len(p.Mounts))
				}
			}
			if c.Loop {
				a, b := m.Pose(cid, 0), m.Pose(cid, c.Duration)
				for _, part := range m.Parts {
					requireTransformApprox(t, m.ID+"-"+string(cid)+"-seam", a.Actor[part.ID], b.Actor[part.ID], 1e-4)
				}
			}
		}
		// startle is a once clip that lands on the neutral idle pose and holds.
		startle := m.Clips[ClipStartle]
		if startle.Loop {
			t.Fatalf("%s startle must not loop", m.ID)
		}
		neutral := m.Pose(ClipIdle, 0)
		end := m.Pose(ClipStartle, startle.Duration)
		for _, part := range m.Parts {
			requireTransformApprox(t, m.ID+"-startle-settle", end.Actor[part.ID], neutral.Actor[part.ID], 1e-4)
		}
		late := m.Pose(ClipStartle, startle.Duration+2)
		for _, part := range m.Parts {
			requireTransformApprox(t, m.ID+"-startle-hold", late.Actor[part.ID], end.Actor[part.ID], 1e-5)
		}
		peak := float32(.22)
		if m.ID == "animal-chicken" || m.ID == "animal-rooster" {
			peak = .18
		}
		if livestockPosesEqual(m, ClipStartle, peak, ClipIdle, 0, 1e-3) {
			t.Fatalf("%s startle peak at %v equals idle neutral", m.ID, peak)
		}
	}
}

// livestockPosesEqual compares two sampled clips part by part.
func livestockPosesEqual(m *Model, a animation.ClipID, atA float32, b animation.ClipID, atB, eps float32) bool {
	pa, pb := m.Pose(a, atA), m.Pose(b, atB)
	for _, part := range m.Parts {
		ta, tb := pa.Actor[part.ID], pb.Actor[part.ID]
		for _, d := range []float32{
			ta.Pos.X - tb.Pos.X, ta.Pos.Y - tb.Pos.Y, ta.Pos.Z - tb.Pos.Z,
			ta.Rot.X - tb.Rot.X, ta.Rot.Y - tb.Rot.Y, ta.Rot.Z - tb.Rot.Z,
		} {
			if d > eps || d < -eps {
				return false
			}
		}
	}
	return true
}

func TestLivestockActionsDifferAndReadable(t *testing.T) {
	for _, m := range Livestock() {
		exp := livestockExpectations[m.ID]
		// Every pair of clips must differ at some moment in its cycle.
		order := m.ClipOrder
		for i := 0; i < len(order); i++ {
			for j := i + 1; j < len(order); j++ {
				differs := false
				for _, t := range []float32{.15, .3, .45, .6, .75, .9} {
					if !livestockPosesEqual(m,
						order[i], t*m.Clips[order[i]].Duration,
						order[j], t*m.Clips[order[j]].Duration, 1e-3) {
						differs = true
						break
					}
				}
				if !differs {
					t.Fatalf("%s clips %q and %q never differ", m.ID, order[i], order[j])
				}
			}
		}
		partY := func(cid animation.ClipID, sec float32, part animation.PartID) float32 {
			return m.Pose(cid, sec).Actor[part].Pos.Y
		}
		idleHead := partY(ClipIdle, 0, exp.headPart)
		grazeClip, grazeAt, idleHeadDrop := ClipGraze, float32(.6), float32(.1)
		switch m.ID {
		case "animal-cow", "animal-beef":
			idleHeadDrop = .40
		case "animal-sheep":
			grazeClip = ClipGraze
			idleHeadDrop = .14
		case "animal-pig":
			idleHeadDrop = .08
		case "animal-chicken", "animal-rooster":
			grazeClip, grazeAt, idleHeadDrop = ClipPeck, .32, .08
		}
		lowHead := partY(grazeClip, grazeAt, exp.headPart)
		if lowHead >= idleHead-idleHeadDrop {
			t.Fatalf("%s %s head %q y = %v, want at least %v below idle %v", m.ID, grazeClip, exp.headPart, lowHead, idleHeadDrop, idleHead)
		}
		idleBody := partY(ClipIdle, 0, PartBody)
		restBody := partY(ClipRest, m.Clips[ClipRest].Duration*.5, PartBody)
		drop := idleBody - restBody
		wantDrop := map[string]float32{"animal-cow": .25, "animal-beef": .25, "animal-sheep": .12, "animal-pig": .08, "animal-chicken": .04, "animal-rooster": .04}[m.ID]
		if wantDrop == 0 {
			wantDrop = .08
		}
		if drop < wantDrop {
			t.Fatalf("%s rest lowers body by %v, want >= %v", m.ID, drop, wantDrop)
		}
		peak := float32(.22)
		if m.ID == "animal-chicken" || m.ID == "animal-rooster" {
			peak = .18
		}
		startleHead := partY(ClipStartle, peak, exp.headPart)
		raise := startleHead - idleHead
		wantRaise := map[string]float32{"animal-cow": .20, "animal-beef": .20, "animal-sheep": .06, "animal-pig": .06, "animal-chicken": .03, "animal-rooster": .03}[m.ID]
		if raise < wantRaise {
			t.Fatalf("%s startle raises head by %v, want >= %v", m.ID, raise, wantRaise)
		}
		// Diagonal gait: at t=0 the left and right legs are at opposite
		// extremes of the stride.
		walk := m.Pose(ClipWalk, 0)
		left, lok := walk.Parts[exp.legLeft]
		right, rok := walk.Parts[exp.legRight]
		if !lok || !rok {
			t.Fatalf("%s walk missing stride parts %q/%q", m.ID, exp.legLeft, exp.legRight)
		}
		if left.Rot.X*right.Rot.X >= 0 {
			t.Fatalf("%s walk legs not opposite at contact: left x=%v right x=%v", m.ID, left.Rot.X, right.Rot.X)
		}
		// The stride must actually move the legs over time.
		walkLater := m.Pose(ClipWalk, m.Clips[ClipWalk].Duration*.5)
		later, _ := walkLater.Parts[exp.legLeft]
		if approx(later.Rot.X, left.Rot.X, 1e-3) {
			t.Fatalf("%s walk left leg does not change over half a cycle", m.ID)
		}
	}
}

func livestockSignature(m *Model) []byte {
	var b bytes.Buffer
	b.WriteString(m.ID)
	b.WriteString("|")
	for _, p := range m.Parts {
		b.WriteString(string(p.ID))
		b.Write(meshSignature(p.Mesh))
	}
	b.WriteString("|")
	for _, cid := range m.ClipOrder {
		for _, at := range []float32{0, .13, .37, .61, .89} {
			p := m.Pose(cid, at*m.Clips[cid].Duration)
			for _, part := range m.Parts {
				tr := p.Actor[part.ID]
				for _, f := range []float32{tr.Pos.X, tr.Pos.Y, tr.Pos.Z, tr.Rot.X, tr.Rot.Y, tr.Rot.Z, tr.Scale.X, tr.Scale.Y, tr.Scale.Z} {
					b.Write([]byte{byte(int(f * 1000))})
				}
			}
		}
	}
	return b.Bytes()
}

func TestLivestockDeterministicAndDistinct(t *testing.T) {
	first := Livestock()
	second := Livestock()
	signatures := map[string][]byte{}
	for i, m := range first {
		again := second[i]
		if m.ID != again.ID {
			t.Fatalf("Livestock order changed: %q vs %q", m.ID, again.ID)
		}
		if len(m.Parts) != len(again.Parts) || len(m.Clips) != len(again.Clips) {
			t.Fatalf("%s structure differs between builds", m.ID)
		}
		sig := livestockSignature(m)
		if !bytes.Equal(sig, livestockSignature(again)) {
			t.Fatalf("%s is not deterministic across builds", m.ID)
		}
		for _, other := range signatures {
			if bytes.Equal(sig, other) {
				t.Fatalf("%s shares a mesh/pose signature with another species", m.ID)
			}
		}
		signatures[m.ID] = sig
	}
}

func TestPoultryPeckContact(t *testing.T) {
	for _, m := range Livestock() {
		if _, ok := m.Clips[ClipPeck]; !ok {
			continue
		}
		for _, at := range []float32{.32, .58, .84} {
			beak := m.Pose(ClipPeck, at).Actor[PartBeak]
			tip := animation.ComposeTransform(beak, restTransform(0, -.012, .07)).Pos
			if tip.Y < -.01 || tip.Y > .015 {
				t.Errorf("%s peck %.2f tip %v", m.ID, at, tip)
			}
		}
	}
}

func TestLivestockCattleSilhouettes(t *testing.T) {
	widths := map[string]float32{}
	for _, m := range Livestock() {
		if m.ID != "animal-cow" && m.ID != "animal-beef" {
			continue
		}
		udder := false
		for _, p := range m.Parts {
			if p.ID == PartUdder {
				udder = true
			}
			if p.ID == PartBody {
				for _, v := range p.Mesh.Vertices {
					widths[m.ID] = max(widths[m.ID], v.Pos.X)
				}
			}
		}
		if udder != (m.ID == "animal-cow") {
			t.Errorf("%s udder=%v", m.ID, udder)
		}
	}
	if widths["animal-beef"] < 1.15*widths["animal-cow"] {
		t.Errorf("cattle silhouettes too similar: %v", widths)
	}
}
