package character

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

type residentVariantExpect struct {
	parts  int
	budget int
	extras []animation.PartID
}

var residentVariantExpectations = map[string]residentVariantExpect{
	"resident-start-a":        {13, 880, []animation.PartID{PartHat}},
	"resident-start-b":        {13, 880, []animation.PartID{PartApron}},
	"resident-start-c":        {13, 900, []animation.PartID{PartMantle}},
	"resident-start-d":        {13, 900, []animation.PartID{PartHat}},
	"resident-era-thatch":     {13, 960, []animation.PartID{PartHat}},
	"resident-era-tile":       {14, 980, []animation.PartID{PartHat, PartApron}},
	"resident-era-brick":      {14, 1000, []animation.PartID{PartMantle, PartBelt}},
	"resident-era-stone":      {14, 1040, []animation.PartID{PartSatchel, PartApron}},
	"resident-era-workshop":   {15, 1060, []animation.PartID{PartApron, PartBelt, PartSatchel}},
	"resident-era-town":       {15, 1080, []animation.PartID{PartHat, PartMantle, PartBelt}},
	"resident-job-farmer":     {13, 900, []animation.PartID{PartApron}},
	"resident-job-herder":     {13, 940, []animation.PartID{PartMantle}},
	"resident-job-woodcutter": {13, 920, []animation.PartID{PartApron}},
	"resident-job-mason":      {13, 930, []animation.PartID{PartApron}},
	"resident-job-smith":      {14, 980, []animation.PartID{PartApron, PartBeard}},
	"resident-job-merchant":   {14, 960, []animation.PartID{PartHat, PartSatchel}},
	"resident-job-scholar":    {14, 1000, []animation.PartID{PartHat, PartSatchel}},
	"resident-job-priest":     {14, 1020, []animation.PartID{PartMantle, PartEmblem}},
	"resident-elder":          {13, 920, []animation.PartID{PartBeard}},
	"resident-youth":          {12, 820, nil},
}

var residentVariantOrder = []string{
	"resident-start-a", "resident-start-b", "resident-start-c", "resident-start-d",
	"resident-era-thatch", "resident-era-tile", "resident-era-brick",
	"resident-era-stone", "resident-era-workshop", "resident-era-town",
	"resident-job-farmer", "resident-job-herder", "resident-job-woodcutter",
	"resident-job-mason", "resident-job-smith", "resident-job-merchant",
	"resident-job-scholar", "resident-job-priest",
	"resident-elder", "resident-youth",
}

func TestResidentVariantsCatalogOrderAndMetadata(t *testing.T) {
	models := ResidentVariants()
	if len(models) != 20 {
		t.Fatalf("ResidentVariants count = %d, want 20", len(models))
	}
	seen := map[string]bool{}
	for i, m := range models {
		want := residentVariantOrder[i]
		if m.ID != want {
			t.Fatalf("variant[%d] ID = %q, want %q", i, m.ID, want)
		}
		if seen[m.ID] {
			t.Fatalf("duplicate variant ID %q", m.ID)
		}
		seen[m.ID] = true
		if m.NameKey != "preview.asset."+m.ID {
			t.Fatalf("variant %q name key = %q", m.ID, m.NameKey)
		}
		if m.PreviewGroup != "residents" {
			t.Fatalf("variant %q preview group = %q, want residents", m.ID, m.PreviewGroup)
		}
		if err := m.Validate(); err != nil {
			t.Fatalf("variant %q Validate: %v", m.ID, err)
		}
	}
}

func TestResidentVariantsPartsBudgetHeightAndFeet(t *testing.T) {
	for _, m := range ResidentVariants() {
		exp, ok := residentVariantExpectations[m.ID]
		if !ok {
			t.Fatalf("variant %q has no expectation entry", m.ID)
		}
		if len(m.Parts) != exp.parts {
			t.Fatalf("variant %q parts = %d, want %d", m.ID, len(m.Parts), exp.parts)
		}
		extraSet := map[animation.PartID]bool{}
		for _, id := range exp.extras {
			extraSet[id] = true
			if _, ok := m.Part(id); !ok {
				t.Fatalf("variant %q missing expected accessory %q", m.ID, id)
			}
		}
		for _, p := range m.Parts {
			switch p.ID {
			case PartPelvis, PartTorso, PartHead, PartHair,
				PartUpperArmL, PartLowerArmL, PartUpperArmR, PartLowerArmR,
				PartThighL, PartShinL, PartThighR, PartShinR:
			default:
				if !extraSet[p.ID] {
					t.Fatalf("variant %q has unexpected extra part %q", m.ID, p.ID)
				}
			}
		}
		tris := 0
		for _, p := range m.Parts {
			tris += len(p.Mesh.Indices) / 3
		}
		if tris > exp.budget {
			t.Fatalf("variant %q tris = %d, budget %d", m.ID, tris, exp.budget)
		}
		if tris < 600 {
			t.Fatalf("variant %q tris = %d, want at least the 600-tri resident baseline", m.ID, tris)
		}

		if len(m.Mounts) != 3 {
			t.Fatalf("variant %q mounts = %d, want 3", m.ID, len(m.Mounts))
		}
		for _, mt := range []MountID{MountHandRTool, MountHandLTool, MountBackCarry} {
			if _, ok := m.Mount(mt); !ok {
				t.Fatalf("variant %q missing mount %q", m.ID, mt)
			}
		}
		if left, _ := m.Mount(MountHandLTool); left.Parent != PartLowerArmL {
			t.Fatalf("variant %q hand_l_tool parent = %q, want lowerarm_l", m.ID, left.Parent)
		}
		wantClips := len(ResidentClipIDs())
		if len(m.Clips) != wantClips || len(m.ClipOrder) != wantClips {
			t.Fatalf("variant %q clips/order = %d/%d, want %d (base 4 + production 13 + life 11)", m.ID, len(m.Clips), len(m.ClipOrder), wantClips)
		}
		wantOrder := ResidentClipIDs()
		for i, id := range wantOrder {
			if m.ClipOrder[i] != id {
				t.Fatalf("variant %q clip order[%d] = %q, want %q", m.ID, i, m.ClipOrder[i], id)
			}
		}

		// Rest silhouette height/foot check from cumulative rest Y + mesh extents.
		restY := func(id animation.PartID) float32 {
			y := float32(0)
			for cur := id; cur != ""; {
				p, ok := m.Part(cur)
				if !ok {
					break
				}
				y += p.Rest.Pos.Y
				cur = p.Parent
			}
			return y
		}
		minY, maxY := float32(math.Inf(1)), float32(math.Inf(-1))
		for _, p := range m.Parts {
			base := restY(p.ID)
			for _, v := range p.Mesh.Vertices {
				y := base + v.Pos.Y
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
		if !approx(minY, 0, 0.03) {
			t.Fatalf("variant %q feet min Y = %v, want ~0", m.ID, minY)
		}
		lo, hi := float32(1.58), float32(1.82)
		switch m.ID {
		case "resident-elder":
			lo, hi = 1.52, 1.72
		case "resident-youth":
			lo, hi = 1.40, 1.58
		}
		if maxY < lo || maxY > hi {
			t.Fatalf("variant %q height = %v, want %v..%v", m.ID, maxY, lo, hi)
		}
	}
}

func meshSignature(m *mesh.PropMesh) []byte {
	var b bytes.Buffer
	v, idx := m.Pack()
	b.Write(v)
	b.Write(idx)
	return b.Bytes()
}

func TestResidentVariantsDistinctAndDeterministic(t *testing.T) {
	models := ResidentVariants()
	signatures := make(map[string][]byte, len(models))
	for _, m := range models {
		var sig bytes.Buffer
		for _, p := range m.Parts {
			sig.WriteString(string(p.ID))
			sig.Write(meshSignature(p.Mesh))
			sig.WriteString(string(p.Parent))
			sig.WriteString(string(p.Slot))
		}
		for _, mt := range m.Mounts {
			sig.WriteString(string(mt.ID))
			sig.WriteString(string(mt.Parent))
		}
		signatures[m.ID] = sig.Bytes()
	}
	for i := 0; i < len(models); i++ {
		for j := i + 1; j < len(models); j++ {
			if bytes.Equal(signatures[models[i].ID], signatures[models[j].ID]) {
				t.Fatalf("variants %q and %q have identical part geometry/colour", models[i].ID, models[j].ID)
			}
		}
	}
	again := ResidentVariants()
	for i := range models {
		a, b := models[i], again[i]
		if a.ID != b.ID {
			t.Fatalf("repeat build ID mismatch %q/%q", a.ID, b.ID)
		}
		if len(a.Parts) != len(b.Parts) || len(a.Mounts) != len(b.Mounts) {
			t.Fatalf("repeat build %q part/mount count changed", a.ID)
		}
		for pi := range a.Parts {
			pa, pb := a.Parts[pi], b.Parts[pi]
			if pa.ID != pb.ID || pa.Parent != pb.Parent || pa.Slot != pb.Slot {
				t.Fatalf("repeat build %q part %d metadata changed", a.ID, pi)
			}
			if !bytes.Equal(meshSignature(pa.Mesh), meshSignature(pb.Mesh)) {
				t.Fatalf("repeat build %q part %q mesh bytes differ", a.ID, pa.ID)
			}
			if pa.Rest != pb.Rest {
				t.Fatalf("repeat build %q part %q rest differs", a.ID, pa.ID)
			}
		}
		for mi := range a.Mounts {
			if a.Mounts[mi] != b.Mounts[mi] {
				t.Fatalf("repeat build %q mount %d differs", a.ID, mi)
			}
		}
		// Deterministic pose sampling on all four baseline clips.
		for _, clip := range ClipIDs() {
			p1 := a.Pose(clip, 0.41)
			p2 := b.Pose(clip, 0.41)
			for _, part := range a.Parts {
				t1, ok1 := p1.Actor[part.ID]
				t2, ok2 := p2.Actor[part.ID]
				if !ok1 || !ok2 || !transformFinite(t1) || t1 != t2 {
					t.Fatalf("variant %q clip %q part %q pose is non-finite or non-deterministic", a.ID, clip, part.ID)
				}
			}
		}
	}
}

// Hat variants once showed crown flicker because the hair cap and the hat top
// closed on the same height (and some hats were narrower than the hair). The
// hat variants now use hairShortCap under the hat; keep a clear vertical gap
// so no hair top plane can compete with a hat crown plane.
func TestHattedResidentVariantsKeepHairBelowHatCrown(t *testing.T) {
	hatted := 0
	for _, m := range ResidentVariants() {
		hat, ok := m.Part(PartHat)
		if !ok {
			continue
		}
		hatted++
		hair, ok := m.Part(PartHair)
		if !ok || hair.Mesh == nil || hat.Mesh == nil {
			t.Fatalf("variant %q missing hair or hat mesh", m.ID)
		}
		top := func(m *mesh.PropMesh) float32 {
			y := float32(-math.MaxFloat32)
			for _, v := range m.Vertices {
				if v.Pos.Y > y {
					y = v.Pos.Y
				}
			}
			return y
		}
		hairTop, hatTop := top(hair.Mesh), top(hat.Mesh)
		if hatTop-hairTop < 0.04 {
			t.Fatalf("variant %q hat top %v too close to hair top %v (would z-fight at the crown)", m.ID, hatTop, hairTop)
		}
	}
	if hatted != 7 {
		t.Fatalf("hatted resident variants = %d, want 7", hatted)
	}
}

// Apron front faces must sit clearly proud of the pelvis/belt and torso front
// surfaces. Earlier bib/panel planes shared or intersected those surfaces and
// z-fought around the belt/bib.
func TestApronVariantsLayeringClearsBodyFront(t *testing.T) {
	aprons := 0
	for _, m := range ResidentVariants() {
		apron, ok := m.Part(PartApron)
		if !ok {
			continue
		}
		aprons++
		maxZ := func(m *mesh.PropMesh) float32 {
			z := float32(-math.MaxFloat32)
			for _, v := range m.Vertices {
				if v.Pos.Z > z {
					z = v.Pos.Z
				}
			}
			return z
		}
		pelvis, _ := m.Part(PartPelvis)
		torso, _ := m.Part(PartTorso)
		apronZ, pelvisZ, torsoZ := maxZ(apron.Mesh), maxZ(pelvis.Mesh), maxZ(torso.Mesh)
		if apronZ < pelvisZ+0.02 {
			t.Fatalf("variant %q apron front z=%v too close to pelvis front z=%v", m.ID, apronZ, pelvisZ)
		}
		if apronZ < torsoZ+0.005 {
			t.Fatalf("variant %q apron front z=%v too close to torso front z=%v", m.ID, apronZ, torsoZ)
		}
	}
	if aprons != 8 {
		t.Fatalf("apron resident variants = %d, want 8", aprons)
	}
}

func TestTurnedFlatCaps(t *testing.T) {
	m := &mesh.PropMesh{}
	turned(m, 8, section{0, .4, .4, 0, c(0xffffff)}, section{.1, .2, .2, 0, c(0xffffff)})
	caps := 0
	for i := 0; i < len(m.Indices); i += 3 {
		a, b, d := m.Vertices[m.Indices[i]], m.Vertices[m.Indices[i+1]], m.Vertices[m.Indices[i+2]]
		if a.Pos.Y != b.Pos.Y || a.Pos.Y != d.Pos.Y {
			continue
		}
		caps++
		want := pv(0, 1, 0)
		if a.Pos.Y == 0 {
			want.Y = -1
		}
		if a.Normal != want || b.Normal != want || d.Normal != want || b.Pos.Sub(a.Pos).Cross(d.Pos.Sub(a.Pos)).Dot(want) <= 0 {
			t.Fatalf("cap triangle %d has inconsistent normals or winding", i/3)
		}
	}
	if caps != 12 {
		t.Fatalf("got %d cap triangles, want 12", caps)
	}
}
