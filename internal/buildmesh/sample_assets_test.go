package buildmesh

import (
	"bytes"
	"math"
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/mesh"
)

func samplePackBytes(b *SampleBuilding) ([]byte, []byte) {
	v, idx := b.Finished.Pack()
	for _, sm := range b.StageMeshes {
		sv, si := sm.Mesh.Pack()
		v = append(v, sv...)
		idx = append(idx, si...)
	}
	return v, idx
}

func sampleBoundsAt(t *testing.T, b *SampleBuilding, progress float32) (lo, hi [3]float32, visibleParts int) {
	t.Helper()
	state := b.Timeline.Sample(progress, 0)
	lo = [3]float32{float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))}
	hi = [3]float32{float32(math.Inf(-1)), float32(math.Inf(-1)), float32(math.Inf(-1))}
	for _, sm := range b.StageMeshes {
		ps, ok := state.Parts[sm.Part]
		if !ok || !ps.Visible || ps.Alpha <= 0 {
			continue
		}
		// Stage sample meshes only use translation in their timeline transforms;
		// verify that assumption so bounds stay meaningful.
		if math.Abs(float64(ps.Transform.Rot.X))+math.Abs(float64(ps.Transform.Rot.Y))+math.Abs(float64(ps.Transform.Rot.Z)) > 1e-6 {
			t.Fatalf("stage part %q has non-zero rotation in sample timeline", sm.Part)
		}
		sc := ps.Transform.EffectiveScale()
		if math.Abs(float64(sc.X-1))+math.Abs(float64(sc.Y-1))+math.Abs(float64(sc.Z-1)) > 1e-5 {
			t.Fatalf("stage part %q has non-unit scale in sample timeline: %+v", sm.Part, sc)
		}
		visibleParts++
		off := ps.Transform.Pos
		for _, v := range sm.Mesh.Vertices {
			pt := [3]float32{v.Pos.X + off.X, v.Pos.Y + off.Y, v.Pos.Z + off.Z}
			for i := 0; i < 3; i++ {
				lo[i] = min(lo[i], pt[i])
				hi[i] = max(hi[i], pt[i])
			}
		}
	}
	return lo, hi, visibleParts
}

func sampleVecNear(a, b [3]float32, eps float32) bool {
	for i := 0; i < 3; i++ {
		d := a[i] - b[i]
		if d < 0 {
			d = -d
		}
		if d > eps {
			return false
		}
	}
	return true
}

func sampleBounds(m *mesh.PropMesh) (lo, hi [3]float32) {
	lo = [3]float32{float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))}
	hi = [3]float32{float32(math.Inf(-1)), float32(math.Inf(-1)), float32(math.Inf(-1))}
	for _, v := range m.Vertices {
		pt := [3]float32{v.Pos.X, v.Pos.Y, v.Pos.Z}
		for i := 0; i < 3; i++ {
			lo[i] = min(lo[i], pt[i])
			hi[i] = max(hi[i], pt[i])
		}
	}
	return lo, hi
}

func sampleBoundsEqual(a, b [3]float32, eps float32) bool {
	return sampleVecNear(a, b, eps)
}

func checkSampleBuildingCommon(t *testing.T, name string, build func() *SampleBuilding, budget int) *SampleBuilding {
	t.Helper()
	first := build()
	if err := first.Validate(); err != nil {
		t.Fatalf("%s Validate: %v", name, err)
	}
	second := build()
	if err := second.Validate(); err != nil {
		t.Fatalf("%s second Validate: %v", name, err)
	}
	tris := len(first.Finished.Indices) / 3
	if tris <= 0 || tris > budget {
		t.Fatalf("%s finished triangles = %d, want 1..%d", name, tris, budget)
	}
	v1, i1 := samplePackBytes(first)
	v2, i2 := samplePackBytes(second)
	if !bytes.Equal(v1, v2) || !bytes.Equal(i1, i2) {
		t.Fatalf("%s mesh packing is not deterministic", name)
	}
	if len(first.StageMeshes) < 3 {
		t.Fatalf("%s stage mesh count = %d, want >=3", name, len(first.StageMeshes))
	}
	if len(first.Timeline.Parts) != len(first.StageMeshes) {
		t.Fatalf("%s timeline parts = %d, stage meshes = %d", name, len(first.Timeline.Parts), len(first.StageMeshes))
	}
	// Finished equals the sum of non-ephemeral stage meshes.
	wantVerts, wantIdx := 0, 0
	for _, sm := range first.StageMeshes {
		if !sm.Ephemeral {
			wantVerts += len(sm.Mesh.Vertices)
			wantIdx += len(sm.Mesh.Indices)
		}
	}
	if len(first.Finished.Vertices) != wantVerts || len(first.Finished.Indices) != wantIdx {
		t.Fatalf("%s finished mesh %d verts/%d idx; want %d/%d from persistent parts", name, len(first.Finished.Vertices), len(first.Finished.Indices), wantVerts, wantIdx)
	}
	// At progress 1 all persistent parts are visible, ephemerals are not, and
	// visible bounds match the finished mesh bounds.
	state := first.Timeline.Sample(1, 0)
	for _, sm := range first.StageMeshes {
		ps := state.Parts[sm.Part]
		if ps.Visible != !sm.Ephemeral {
			t.Fatalf("%s part %q visible=%v at progress 1, ephemeral=%v", name, sm.Part, ps.Visible, sm.Ephemeral)
		}
	}
	minAt1, maxAt1, _ := sampleBoundsAt(t, first, 1)
	minFin, maxFin := sampleBounds(first.Finished)
	if !sampleBoundsEqual(minAt1, minFin, 1e-4) || !sampleBoundsEqual(maxAt1, maxFin, 1e-4) {
		t.Fatalf("%s visible bounds at p=1 %v..%v != finished %v..%v", name, minAt1, maxAt1, minFin, maxFin)
	}
	return first
}

func TestMainHallSampleValidAndProportioned(t *testing.T) {
	b := checkSampleBuildingCommon(t, "main-hall", MainHallSample, 5500)
	if b.ID != MainHallSampleID {
		t.Fatalf("ID = %q, want %q", b.ID, MainHallSampleID)
	}
	// Stage labels cover all four construction phases.
	stages := map[animation.StageID]bool{}
	for _, sm := range b.StageMeshes {
		stages[sm.Stage] = true
	}
	for _, want := range []animation.StageID{animation.StageBlueprint, animation.StageFrame, animation.StagePartial, animation.StageDone} {
		if !stages[want] {
			t.Fatalf("main hall missing stage %q", want)
		}
	}
	// Main hall is clearly larger than a 4 x 2.36 m cottage and 1.7 m resident.
	minB, maxB := sampleBounds(b.Finished)
	spanX, spanZ, height := maxB[0]-minB[0], maxB[2]-minB[2], maxB[1]-minB[1]
	if spanX < 8.2 {
		t.Fatalf("main hall span X = %.2f, want >= 8.2 m (much larger than 4 m cottage)", spanX)
	}
	if spanZ < 5.2 {
		t.Fatalf("main hall span Z = %.2f, want >= 5.2 m (much larger than 2.36 m cottage)", spanZ)
	}
	if minB[1] < -0.15 || minB[1] > 0.05 {
		t.Fatalf("main hall min Y = %.2f, want ground-contact near 0", minB[1])
	}
	if height < 4.7 || height > 5.6 {
		t.Fatalf("main hall height = %.2f, want 4.7..5.6 m", height)
	}
	if height < 1.7*2.5 {
		t.Fatalf("main hall height %.2f is less than 2.5x resident height 1.7", height)
	}
	if height < 0.74*5.0 {
		t.Fatalf("main hall height %.2f is less than 5x roughly 0.74 m fence post", height)
	}
	// Scaffold/blueprint are ephemeral; final building excludes them.
	for _, sm := range b.StageMeshes {
		switch sm.Part {
		case "blueprint", "scaffold":
			if !sm.Ephemeral {
				t.Fatalf("%q must be ephemeral", sm.Part)
			}
		default:
			if sm.Ephemeral {
				t.Fatalf("persistent part %q marked ephemeral", sm.Part)
			}
		}
	}
}

func TestMainHallConstructionStagesGrowInHeightAndVolume(t *testing.T) {
	b := MainHallSample()
	probes := []float32{0.05, 0.25, 0.55, 0.92, 1.0}
	type growth struct {
		p         float32
		min, max  [3]float32
		volume    float64
		height    float32
		partCount int
	}
	var rows []growth
	for _, p := range probes {
		lo, hi, n := sampleBoundsAt(t, b, p)
		if n == 0 {
			t.Fatalf("progress %v has no visible parts", p)
		}
		// Rising parts start slightly below the ground plane; measure the
		// above-ground volume so settling at progress 1 does not shrink it.
		minY := max(lo[1], 0)
		dx, dy, dz := float64(hi[0]-lo[0]), float64(hi[1]-minY), float64(hi[2]-lo[2])
		rows = append(rows, growth{p: p, min: lo, max: hi, volume: dx * dy * dz, height: hi[1] - lo[1], partCount: n})
	}
	// Blueprint stage is low and small.
	if rows[0].height > 0.45 {
		t.Fatalf("blueprint height = %.2f, want low ground stakes/lines", rows[0].height)
	}
	// Frame stage rises to wall-plate/scaffold height (~3 m), partial/roof and
	// finished stages reach higher.
	if rows[1].height < 2.5 || rows[1].height > 3.8 {
		t.Fatalf("frame-stage height = %.2f, want 2.5..3.8", rows[1].height)
	}
	if rows[2].height < 4.4 {
		t.Fatalf("partial-stage height = %.2f, want >=4.4", rows[2].height)
	}
	if rows[3].height < 4.9 || rows[4].height < 4.9 {
		t.Fatalf("done-stage heights = %.2f / %.2f, want >=4.9", rows[3].height, rows[4].height)
	}
	// Volume strictly grows across the chosen probes (each stage adds or
	// extends geometry into the silhouette).
	for i := 1; i < len(rows); i++ {
		if rows[i].volume <= rows[i-1].volume {
			t.Fatalf("volume did not grow from p=%.2f (%0.f) to p=%.2f (%0.f)", rows[i-1].p, rows[i-1].volume, rows[i].p, rows[i].volume)
		}
	}
	// At done stage scaffolding outlines should be hidden.
	state := b.Timeline.Sample(0.92, 0)
	if state.Parts["scaffold"].Visible || state.Parts["blueprint"].Visible {
		t.Fatalf("ephemeral parts visible at p=0.92: scaffold=%+v blueprint=%+v", state.Parts["scaffold"], state.Parts["blueprint"])
	}
}

func TestLumberCampSampleStagesAndMounts(t *testing.T) {
	b := checkSampleBuildingCommon(t, "lumber-camp", LumberCampSample, 2600)
	if b.ID != LumberCampSampleID {
		t.Fatalf("ID = %q, want %q", b.ID, LumberCampSampleID)
	}
	stages := map[animation.StageID]bool{}
	for _, sm := range b.StageMeshes {
		stages[sm.Stage] = true
	}
	for _, want := range []animation.StageID{animation.StageFrame, animation.StagePartial, animation.StageDone} {
		if !stages[want] {
			t.Fatalf("lumber camp missing stage %q", want)
		}
	}
	if len(b.Mounts) == 0 {
		t.Fatalf("lumber camp has no moving-part mounts")
	}
	seenMount := map[string]bool{}
	for _, mt := range b.Mounts {
		if seenMount[mt.ID] {
			t.Fatalf("duplicate mount %q", mt.ID)
		}
		seenMount[mt.ID] = true
		if _, ok := b.StageMesh(mt.Parent); !ok {
			t.Fatalf("mount %q parent %q has no stage mesh", mt.ID, mt.Parent)
		}
	}
	// Distinct stage heights: frame posts ~2.4 m, partial roof/logs taller,
	// done tools are small additions; overall footprint plausible for a camp.
	minB, maxB := sampleBounds(b.Finished)
	if maxB[1] < 2.2 || maxB[1] > 3.1 {
		t.Fatalf("lumber camp height = %.2f, want 2.2..3.1", maxB[1])
	}
	if maxB[0]-minB[0] < 4.0 || maxB[2]-minB[2] < 3.0 {
		t.Fatalf("lumber camp footprint = %.2fx%.2f, want >=4x3", maxB[0]-minB[0], maxB[2]-minB[2])
	}
	if minB[1] < -0.05 {
		t.Fatalf("lumber camp min Y = %.2f below ground", minB[1])
	}
	// Stage progression: frame → partial roof/logs → done tools.
	pFrame := b.Timeline.Sample(0.10, 0)
	if !pFrame.Parts["frame"].Visible || pFrame.Parts["shelter"].Visible || pFrame.Parts["logs"].Visible || pFrame.Parts["tools"].Visible {
		t.Fatalf("lumber camp p=0.10 visibility wrong: %+v", pFrame.Parts)
	}
	pPartial := b.Timeline.Sample(0.50, 0)
	if !pPartial.Parts["frame"].Visible || !pPartial.Parts["shelter"].Visible || !pPartial.Parts["logs"].Visible || pPartial.Parts["tools"].Visible {
		t.Fatalf("lumber camp p=0.50 visibility wrong: %+v", pPartial.Parts)
	}
	pDone := b.Timeline.Sample(0.90, 0)
	if !pDone.Parts["frame"].Visible || !pDone.Parts["shelter"].Visible || !pDone.Parts["logs"].Visible || !pDone.Parts["tools"].Visible {
		t.Fatalf("lumber camp p=0.90 visibility wrong: %+v", pDone.Parts)
	}
	// Visible bounds differ across stages (height/volume grow).
	hFrame := stageVisibleHeight(t, b, 0.10)
	hPartial := stageVisibleHeight(t, b, 0.50)
	hDone := stageVisibleHeight(t, b, 0.90)
	if !(hFrame < hPartial) {
		t.Fatalf("lumber camp height did not grow frame->partial: %.2f -> %.2f", hFrame, hPartial)
	}
	if hDone < hPartial-0.1 {
		t.Fatalf("lumber camp height dropped unexpectedly at done: %.2f -> %.2f", hPartial, hDone)
	}
}

func TestStockpileSampleStagesAndMounts(t *testing.T) {
	b := checkSampleBuildingCommon(t, "stockpile", StockpileSample, 2000)
	if b.ID != StockpileSampleID {
		t.Fatalf("ID = %q, want %q", b.ID, StockpileSampleID)
	}
	stages := map[animation.StageID]bool{}
	for _, sm := range b.StageMeshes {
		stages[sm.Stage] = true
	}
	for _, want := range []animation.StageID{animation.StageFrame, animation.StagePartial, animation.StageDone} {
		if !stages[want] {
			t.Fatalf("stockpile missing stage %q", want)
		}
	}
	if len(b.Mounts) == 0 {
		t.Fatalf("stockpile has no moving-part mounts")
	}
	for _, mt := range b.Mounts {
		if _, ok := b.StageMesh(mt.Parent); !ok {
			t.Fatalf("mount %q parent %q has no stage mesh", mt.ID, mt.Parent)
		}
	}
	minB, maxB := sampleBounds(b.Finished)
	if minB[1] < -0.05 {
		t.Fatalf("stockpile min Y = %.2f below ground", minB[1])
	}
	if maxB[1] < 0.7 || maxB[1] > 2.2 {
		t.Fatalf("stockpile height = %.2f, want 0.7..2.2", maxB[1])
	}
	if maxB[0]-minB[0] < 3.5 || maxB[2]-minB[2] < 3.0 {
		t.Fatalf("stockpile footprint = %.2fx%.2f, want >=3.5x3", maxB[0]-minB[0], maxB[2]-minB[2])
	}
	pFrame := b.Timeline.Sample(0.10, 0)
	if !pFrame.Parts["fence"].Visible || pFrame.Parts["log_stack"].Visible || pFrame.Parts["stone_pile"].Visible || pFrame.Parts["stock_tools"].Visible {
		t.Fatalf("stockpile p=0.10 visibility wrong: %+v", pFrame.Parts)
	}
	pPartial := b.Timeline.Sample(0.55, 0)
	if !pPartial.Parts["fence"].Visible || !pPartial.Parts["log_stack"].Visible || !pPartial.Parts["stone_pile"].Visible || pPartial.Parts["stock_tools"].Visible {
		t.Fatalf("stockpile p=0.55 visibility wrong: %+v", pPartial.Parts)
	}
	pDone := b.Timeline.Sample(0.90, 0)
	if !pDone.Parts["fence"].Visible || !pDone.Parts["log_stack"].Visible || !pDone.Parts["stone_pile"].Visible || !pDone.Parts["stock_tools"].Visible {
		t.Fatalf("stockpile p=0.90 visibility wrong: %+v", pDone.Parts)
	}
	hFrame := stageVisibleHeight(t, b, 0.10)
	hDone := stageVisibleHeight(t, b, 0.90)
	if hDone <= hFrame {
		t.Fatalf("stockpile height did not grow frame->done: %.2f -> %.2f", hFrame, hDone)
	}
}

func stageVisibleHeight(t *testing.T, b *SampleBuilding, progress float32) float32 {
	t.Helper()
	min, max, n := sampleBoundsAt(t, b, progress)
	if n == 0 {
		t.Fatalf("progress %v has no visible parts", progress)
	}
	return max[1] - min[1]
}

func TestSampleBuildingsValidateRejectsCorruption(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*SampleBuilding)
	}{
		{"empty ID", func(b *SampleBuilding) { b.ID = "" }},
		{"nil finished", func(b *SampleBuilding) { b.Finished = nil }},
		{"empty finished", func(b *SampleBuilding) { b.Finished = &mesh.PropMesh{} }},
		{"no stages", func(b *SampleBuilding) { b.StageMeshes = nil }},
		{"duplicate stage part", func(b *SampleBuilding) { b.StageMeshes[1].Part = b.StageMeshes[0].Part }},
		{"empty stage part", func(b *SampleBuilding) { b.StageMeshes[0].Part = "" }},
		{"empty stage label", func(b *SampleBuilding) { b.StageMeshes[0].Stage = "" }},
		{"ephemeral sticks to done", func(b *SampleBuilding) { b.StageMeshes[0].Ephemeral = true }},
		{"timeline mismatch", func(b *SampleBuilding) { b.Timeline.Parts = b.Timeline.Parts[:len(b.Timeline.Parts)-1] }},
		{"bad stage mesh", func(b *SampleBuilding) { b.StageMeshes[0].Mesh.Indices[0] = 999999 }},
		{"duplicate mount", func(b *SampleBuilding) { b.Mounts = append(b.Mounts, b.Mounts[0]) }},
		{"empty mount ID", func(b *SampleBuilding) { b.Mounts[0].ID = "" }},
		{"mount unknown parent", func(b *SampleBuilding) { b.Mounts[0].Parent = "missing" }},
		{"mount non-finite offset", func(b *SampleBuilding) { b.Mounts[0].Offset.Pos.X = float32(math.NaN()) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := StockpileSample()
			if tc.name == "ephemeral sticks to done" {
				// Blueprint/scaffold are main-hall-only; use main hall for the
				// ephemeral-end guard.
				b = MainHallSample()
				b.StageMeshes[0].Ephemeral = false
				b.StageMeshes[1].Ephemeral = true // foundation ends at 1.0
			}
			if tc.name == "no stages" || tc.name == "duplicate stage part" || tc.name == "empty stage part" ||
				tc.name == "empty stage label" || tc.name == "bad stage mesh" {
				b = MainHallSample()
			}
			tc.mut(b)
			if err := b.Validate(); err == nil {
				t.Fatalf("Validate accepted corrupted sample (%s)", tc.name)
			}
		})
	}
	if err := (*SampleBuilding)(nil).Validate(); err == nil {
		t.Fatalf("nil sample Validate accepted")
	}
}

func TestAppendSampleHelpersAppendFinishedMesh(t *testing.T) {
	for _, tc := range []struct {
		name   string
		append func(*mesh.PropMesh) *SampleBuilding
	}{
		{"main hall", AppendMainHallSample},
		{"lumber camp", AppendLumberCampSample},
		{"stockpile", AppendStockpileSample},
	} {
		dst := &mesh.PropMesh{}
		b := tc.append(dst)
		if b == nil {
			t.Fatalf("%s append returned nil", tc.name)
		}
		if err := b.Validate(); err != nil {
			t.Fatalf("%s sample invalid: %v", tc.name, err)
		}
		if len(dst.Vertices) != len(b.Finished.Vertices) || len(dst.Indices) != len(b.Finished.Indices) {
			t.Fatalf("%s append produced %d/%d, want finished %d/%d", tc.name, len(dst.Vertices), len(dst.Indices), len(b.Finished.Vertices), len(b.Finished.Indices))
		}
		// Appending onto a non-empty mesh must offset indices by the existing
		// vertex count.
		baseVerts := make([]mesh.PropVertex, len(b.Finished.Vertices))
		copy(baseVerts, b.Finished.Vertices)
		dst2 := &mesh.PropMesh{
			Vertices: append([]mesh.PropVertex{{Normal: b.Finished.Vertices[0].Normal}}, baseVerts...),
			Indices:  make([]uint32, len(b.Finished.Indices)),
		}
		for i, idx := range b.Finished.Indices {
			dst2.Indices[i] = idx + 1
		}
		copy(dst2.Vertices[1:], b.Finished.Vertices)
		b2 := tc.append(dst2)
		if len(dst2.Vertices) != 1+2*len(b2.Finished.Vertices) {
			t.Fatalf("%s double-append vertex count = %d, want %d", tc.name, len(dst2.Vertices), 1+2*len(b2.Finished.Vertices))
		}
		for _, idx := range dst2.Indices {
			if int(idx) >= len(dst2.Vertices) {
				t.Fatalf("%s double-append index %d out of range %d", tc.name, idx, len(dst2.Vertices))
			}
		}
	}
}

func TestSampleReedMaterials(t *testing.T) {
	for _, b := range []*SampleBuilding{MainHallSample(), LumberCampSample()} {
		for _, stage := range b.StageMeshes {
			count := 0
			for _, v := range stage.Mesh.Vertices {
				if v.Color.W <= .6 {
					continue
				}
				if v.Color.W < .86 || v.Color.W > 1 {
					t.Fatalf("%s/%s reed coordinate outside reserved band: %f", b.ID, stage.Part, v.Color.W)
				}
				count++
			}
			if (stage.Part == "thatch" || stage.Part == "porch" || stage.Part == "shelter") && count == 0 {
				t.Fatalf("%s/%s lost reed material", b.ID, stage.Part)
			}
		}
	}
}
