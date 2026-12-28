package character

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"valleyhaven/internal/animation"
)

func TestResidentActionMetadataTable(t *testing.T) {
	infos := ActionInfos()
	if len(infos) != 28 {
		t.Fatalf("ActionInfos count = %d, want base 4 + production 13 + life 11", len(infos))
	}
	prod := ProductionClipIDs()
	if len(prod) != 13 {
		t.Fatalf("ProductionClipIDs count = %d, want 13", len(prod))
	}
	wantProd := []animation.ClipID{
		ClipMine, ClipFarmHoe, ClipFarmSow, ClipFarmHarvest, ClipGather,
		ClipFish, ClipHuntBow, ClipBuildHammer, ClipBlacksmith, ClipBake,
		ClipPasture, ClipShear, ClipMilk,
	}
	for i, id := range wantProd {
		if prod[i] != id {
			t.Fatalf("ProductionClipIDs[%d] = %q, want %q", i, prod[i], id)
		}
	}
	life := LifeClipIDs()
	wantLife := []animation.ClipID{
		ClipPickup, ClipPlace, ClipEat, ClipSitRest, ClipSleep, ClipPray,
		ClipSocialize, ClipStudy, ClipHeal, ClipTrade, ClipLeave,
	}
	if len(life) != len(wantLife) {
		t.Fatalf("LifeClipIDs count = %d, want %d", len(life), len(wantLife))
	}
	for i, id := range wantLife {
		if life[i] != id {
			t.Fatalf("LifeClipIDs[%d] = %q, want %q", i, life[i], id)
		}
	}
	full := ResidentClipIDs()
	if len(full) != 28 {
		t.Fatalf("ResidentClipIDs count = %d, want 28", len(full))
	}
	for i := 0; i < 4; i++ {
		if full[i] != ClipIDs()[i] {
			t.Fatalf("ResidentClipIDs[%d] = %q, want base clip", i, full[i])
		}
	}
	for i := 0; i < 13; i++ {
		if full[4+i] != wantProd[i] {
			t.Fatalf("ResidentClipIDs[%d] = %q, want production clip", 4+i, full[4+i])
		}
	}
	for i := 0; i < 11; i++ {
		if full[17+i] != wantLife[i] {
			t.Fatalf("ResidentClipIDs[%d] = %q, want life clip", 17+i, full[17+i])
		}
	}
	type wantInfo struct {
		nameKey   string
		duration  float32
		loop      bool
		root      float32
		tag       ToolTag
		primary   MountID
		secondary MountID
	}
	wants := map[animation.ClipID]wantInfo{
		ClipIdle:        {"preview.action.idle", 2.4, true, 0, "", "", ""},
		ClipWalk:        {"preview.action.walk", 0.9, true, 1.35, "", "", ""},
		ClipCarryWalk:   {"preview.action.carry", 1.0, true, 0.95, "", MountBackCarry, ""},
		ClipChop:        {"preview.action.chop", 1.2, true, 0, ToolAxe, MountHandRTool, ""},
		ClipMine:        {"preview.action.mine", 1.4, true, 0, ToolPickaxe, MountHandRTool, ""},
		ClipFarmHoe:     {"preview.action.farm-hoe", 1.5, true, 0, ToolHoe, MountHandRTool, ""},
		ClipFarmSow:     {"preview.action.farm-sow", 1.3, true, 0, "", "", ""},
		ClipFarmHarvest: {"preview.action.farm-harvest", 1.3, true, 0, ToolScythe, MountHandRTool, ""},
		ClipGather:      {"preview.action.gather", 1.0, true, 0, "", "", ""},
		ClipFish:        {"preview.action.fish", 2.0, true, 0, ToolFishingRod, MountHandRTool, ""},
		ClipHuntBow:     {"preview.action.hunt-bow", 1.6, false, 0, ToolHuntingBow, MountHandLTool, ""},
		ClipBuildHammer: {"preview.action.build-hammer", 0.9, true, 0, ToolHammer, MountHandRTool, ""},
		ClipBlacksmith:  {"preview.action.blacksmith", 1.3, true, 0, ToolForgeTools, MountHandRTool, MountHandLTool},
		ClipBake:        {"preview.action.bake", 1.6, true, 0, "", "", ""},
		ClipPasture:     {"preview.action.pasture", 2.0, true, 0, ToolShepherdStaff, MountHandRTool, ""},
		ClipShear:       {"preview.action.shear", 1.4, true, 0, ToolShears, MountHandRTool, ""},
		ClipMilk:        {"preview.action.milk", 1.6, true, 0, ToolMilkingBucket, MountHandLTool, ""},
		ClipPickup:      {"preview.action.pickup", 1.0, false, 0, "", "", ""},
		ClipPlace:       {"preview.action.place", 1.0, false, 0, "", "", ""},
		ClipEat:         {"preview.action.eat", 2.2, true, 0, "", MountHandRTool, ""},
		ClipSitRest:     {"preview.action.sit-rest", 2.4, true, 0, "", "", ""},
		ClipSleep:       {"preview.action.sleep", 3.2, true, 0, "", "", ""},
		ClipPray:        {"preview.action.pray", 2.8, true, 0, "", "", ""},
		ClipSocialize:   {"preview.action.socialize", 2.2, true, 0, "", "", ""},
		ClipStudy:       {"preview.action.study", 2.6, true, 0, "", "", ""},
		ClipHeal:        {"preview.action.heal", 2.4, true, 0, "", "", ""},
		ClipTrade:       {"preview.action.trade", 2.4, true, 0, "", "", ""},
		ClipLeave:       {"preview.action.leave", 1.4, false, 0, "", "", ""},
	}
	seen := map[animation.ClipID]bool{}
	for _, info := range infos {
		if seen[info.Clip] {
			t.Fatalf("duplicate action metadata for %q", info.Clip)
		}
		seen[info.Clip] = true
		want, ok := wants[info.Clip]
		if !ok {
			t.Fatalf("unexpected action metadata %q", info.Clip)
		}
		if info.NameKey != want.nameKey || info.Duration != want.duration || info.Loop != want.loop || info.RootSpeed != want.root {
			t.Fatalf("action %q metadata = %+v, want %+v", info.Clip, info, want)
		}
		if info.ToolTag != want.tag || info.PrimaryMount != want.primary || info.SecondaryMount != want.secondary {
			t.Fatalf("action %q tool/mount metadata = %q/%q/%q, want %q/%q/%q",
				info.Clip, info.ToolTag, info.PrimaryMount, info.SecondaryMount, want.tag, want.primary, want.secondary)
		}
	}
	if len(seen) != len(wants) {
		t.Fatalf("action metadata covers %d clips, want %d", len(seen), len(wants))
	}
	// Unknown clips are safe.
	if _, ok := ActionInfoFor("missing-action"); ok {
		t.Fatalf("ActionInfoFor accepted unknown clip")
	}
	if tag := ToolTagForClip("missing-action"); tag != "" {
		t.Fatalf("ToolTagForClip unknown = %q, want empty", tag)
	}
	if tag := ToolTagForClip(ClipBlacksmith); tag != ToolForgeTools {
		t.Fatalf("ToolTagForClip(blacksmith) = %q", tag)
	}
	// Tool tags are the frozen ASSETS §4.3 strings.
	for tag, want := range map[ToolTag]string{
		ToolAxe: "axe", ToolPickaxe: "pickaxe", ToolFishingRod: "fishing-rod",
		ToolHoe: "hoe", ToolScythe: "scythe", ToolHammer: "hammer",
		ToolForgeTools: "forge-tools", ToolShepherdStaff: "shepherd-staff",
		ToolHuntingBow: "hunting-bow", ToolMilkingBucket: "milking-bucket", ToolShears: "shears",
	} {
		if string(tag) != want {
			t.Fatalf("tool tag %q != %q", tag, want)
		}
	}
}

func productionClipTracksOK(t *testing.T, modelID string, clip animation.Clip) {
	t.Helper()
	if err := clip.Validate(); err != nil {
		t.Fatalf("variant %q clip %q Validate: %v", modelID, clip.ID, err)
	}
	if len(clip.Tracks) == 0 {
		t.Fatalf("variant %q clip %q has no tracks", modelID, clip.ID)
	}
	for _, tr := range clip.Tracks {
		if len(tr.Keys) < 2 {
			t.Fatalf("variant %q clip %q track %q has <2 keys", modelID, clip.ID, tr.Part)
		}
		first, last := tr.Keys[0], tr.Keys[len(tr.Keys)-1]
		if !approx(first.Time, 0, 1e-6) || !approx(last.Time, clip.Duration, 1e-6) {
			t.Fatalf("variant %q clip %q track %q keys span %v..%v, want 0..%v", modelID, clip.ID, tr.Part, first.Time, last.Time, clip.Duration)
		}
		if clip.Loop {
			requireTransformApprox(t, "production loop seam", last.Transform, first.Transform, 1e-5)
		}
	}
}

func trackFinite(tr animation.Transform) bool {
	return tr.Pos.IsFinite() && tr.Rot.IsFinite() && tr.EffectiveScale().IsFinite()
}

func TestResidentVariantsProductionClips(t *testing.T) {
	for _, m := range ResidentVariants() {
		if len(m.Clips) != 28 || len(m.ClipOrder) != 28 {
			t.Fatalf("variant %q clips/order = %d/%d, want 28", m.ID, len(m.Clips), len(m.ClipOrder))
		}
		if err := m.Validate(); err != nil {
			t.Fatalf("variant %q Validate: %v", m.ID, err)
		}
		wantOrder := ResidentClipIDs()
		for i, id := range wantOrder {
			if m.ClipOrder[i] != id {
				t.Fatalf("variant %q clip order[%d] = %q, want %q", m.ID, i, m.ClipOrder[i], id)
			}
			if _, ok := m.Clip(id); !ok {
				t.Fatalf("variant %q missing clip %q", m.ID, id)
			}
		}
		for _, id := range ProductionClipIDs() {
			c, ok := m.Clip(id)
			if !ok {
				t.Fatalf("variant %q missing production clip %q", m.ID, id)
			}
			info, ok := ActionInfoFor(id)
			if !ok {
				t.Fatalf("production clip %q missing metadata", id)
			}
			if c.ID != id || c.Duration != info.Duration || c.Loop != info.Loop || c.RootSpeed != info.RootSpeed {
				t.Fatalf("variant %q clip %q = %+v, metadata %+v", m.ID, id, c, info)
			}
			if !strings.HasPrefix(info.NameKey, "preview.action.") {
				t.Fatalf("clip %q name key = %q", id, info.NameKey)
			}
			productionClipTracksOK(t, m.ID, c)

			// Finite deterministic sampling at several times, including once-clip clamp.
			times := []float32{0, 0.17, c.Duration * 0.45, c.Duration * 0.8, c.Duration}
			if !c.Loop {
				times = append(times, c.Duration+2.5)
			}
			var firstPose Pose
			for ti, secs := range times {
				p := m.Pose(id, secs)
				if p.Clip != id {
					t.Fatalf("variant %q Pose(%q,%v).Clip = %q", m.ID, id, secs, p.Clip)
				}
				for _, part := range m.Parts {
					lt, ok := p.Parts[part.ID]
					if !ok || !trackFinite(lt) {
						t.Fatalf("variant %q clip %q part %q local invalid at %v: %+v", m.ID, id, part.ID, secs, lt)
					}
					at, ok := p.Actor[part.ID]
					if !ok || !trackFinite(at) {
						t.Fatalf("variant %q clip %q part %q actor invalid at %v: %+v", m.ID, id, part.ID, secs, at)
					}
				}
				for mount, mt := range p.Mounts {
					if !trackFinite(mt) {
						t.Fatalf("variant %q clip %q mount %q invalid at %v: %+v", m.ID, id, mount, secs, mt)
					}
				}
				if ti == 0 {
					firstPose = p
				}
			}
			if c.Loop {
				for _, part := range m.Parts {
					requireTransformApprox(t, "loop first=last local", m.Pose(id, 0).Parts[part.ID], m.Pose(id, c.Duration).Parts[part.ID], 1e-4)
				}
			}
			if !c.Loop {
				end := m.Pose(id, c.Duration)
				clamped := m.Pose(id, c.Duration+3)
				for _, part := range m.Parts {
					requireTransformApprox(t, "once final clamp", clamped.Parts[part.ID], end.Parts[part.ID], 1e-6)
				}
				// hunt-bow recovers to the ready pose.
				if c.ID == ClipHuntBow {
					for _, part := range m.Parts {
						requireTransformApprox(t, "hunt-bow recovery", end.Parts[part.ID], firstPose.Parts[part.ID], 1e-5)
					}
				}
			}
			// Deterministic repeat sample.
			pa, pb := m.Pose(id, 0.37), m.Pose(id, 0.37)
			for _, part := range m.Parts {
				requireTransformApprox(t, "deterministic pose", pa.Actor[part.ID], pb.Actor[part.ID], 0)
			}

			// Tool mounts follow the action; metadata points at real mounts.
			infoEntry, _ := ActionInfoFor(id)
			if infoEntry.ToolTag == "" {
				if infoEntry.PrimaryMount != "" || infoEntry.SecondaryMount != "" {
					t.Fatalf("tool-less clip %q has mounts %q/%q", id, infoEntry.PrimaryMount, infoEntry.SecondaryMount)
				}
			} else {
				mountMoves := func(mount MountID, minMove float32) {
					p0 := m.Pose(id, 0)
					base, ok := p0.MountTransform(mount)
					if !ok {
						t.Fatalf("variant %q clip %q missing mount %q", m.ID, id, mount)
					}
					moved := false
					for _, frac := range []float32{0.2, 0.4, 0.6, 0.75, 0.9} {
						p := m.Pose(id, c.Duration*frac)
						mt, _ := p.MountTransform(mount)
						if dist := mt.Pos.Sub(base.Pos).Length(); dist > minMove {
							moved = true
							break
						}
					}
					if !moved {
						t.Fatalf("variant %q clip %q mount %q did not move (> %v)", m.ID, id, mount, minMove)
					}
				}
				mountMoves(infoEntry.PrimaryMount, 0.02)
				if infoEntry.SecondaryMount != "" {
					mountMoves(infoEntry.SecondaryMount, 0.005)
				}
			}
		}
	}
}

func poseSignature(m *Model, clip animation.ClipID, secs float32) string {
	p := m.Pose(clip, secs)
	var b strings.Builder
	f := func(v float32) string { return strconv.FormatFloat(float64(v), 'g', -1, 32) }
	for _, part := range m.Parts {
		tr := p.Actor[part.ID]
		b.WriteString(string(part.ID))
		b.WriteString(f(tr.Pos.X))
		b.WriteString(",")
		b.WriteString(f(tr.Pos.Y))
		b.WriteString(",")
		b.WriteString(f(tr.Pos.Z))
		b.WriteString(";")
		b.WriteString(f(tr.Rot.X))
		b.WriteString(",")
		b.WriteString(f(tr.Rot.Y))
		b.WriteString(",")
		b.WriteString(f(tr.Rot.Z))
		b.WriteString("|")
	}
	return b.String()
}

func TestProductionClipsDifferFromBaseAndEachOther(t *testing.T) {
	m := ResidentVariants()[0]
	baseClips := ClipIDs()
	prodClips := ProductionClipIDs()
	sigs := map[animation.ClipID]string{}
	for _, id := range prodClips {
		c, _ := m.Clip(id)
		var sig strings.Builder
		for _, frac := range []float32{0.17, 0.38, 0.62} {
			sig.WriteString(poseSignature(m, id, c.Duration*frac))
			sig.WriteString("#")
		}
		sigs[id] = sig.String()
		// Distinct from every 0.3.0 base clip at the same three times.
		for _, baseID := range baseClips {
			bc, _ := m.Clip(baseID)
			for _, frac := range []float32{0.17, 0.38, 0.62} {
				if poseSignature(m, id, c.Duration*frac) == poseSignature(m, baseID, bc.Duration*frac) {
					t.Fatalf("clip %q pose equals base clip %q at fraction %v", id, baseID, frac)
				}
			}
		}
	}
	for i := 0; i < len(prodClips); i++ {
		for j := i + 1; j < len(prodClips); j++ {
			if sigs[prodClips[i]] == sigs[prodClips[j]] {
				t.Fatalf("production clips %q and %q have identical sampled poses", prodClips[i], prodClips[j])
			}
		}
	}
	// DefaultModel/resident-base stays on the original four clips.
	base := DefaultModel()
	if len(base.Clips) != 4 || len(base.ClipOrder) != 4 {
		t.Fatalf("DefaultModel clips/order = %d/%d, want 4", len(base.Clips), len(base.ClipOrder))
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("DefaultModel Validate: %v", err)
	}
	for _, id := range prodClips {
		if _, ok := base.Clip(id); ok {
			t.Fatalf("DefaultModel unexpectedly has production clip %q", id)
		}
	}
	// A production clip on resident-base falls back to idle deterministically.
	fallback := base.Pose(ClipMine, 0.31)
	idle := base.Pose(ClipIdle, 0.31)
	if fallback.Clip != ClipIdle {
		t.Fatalf("default model fallback clip = %q, want idle", fallback.Clip)
	}
	for _, part := range base.Parts {
		requireTransformApprox(t, "default fallback idle", fallback.Actor[part.ID], idle.Actor[part.ID], 1e-6)
	}
}

func requireMountMotion(t *testing.T, m *Model, clip animation.Clip, mount MountID, minMove float32) {
	t.Helper()
	base, ok := m.Pose(clip.ID, 0).MountTransform(mount)
	if !ok {
		t.Fatalf("variant %q clip %q missing mount %q", m.ID, clip.ID, mount)
	}
	for _, frac := range []float32{0.2, 0.4, 0.6, 0.75, 0.9} {
		mt, _ := m.Pose(clip.ID, clip.Duration*frac).MountTransform(mount)
		if mt.Pos.Sub(base.Pos).Length() > minMove {
			return
		}
	}
	t.Fatalf("variant %q clip %q mount %q did not move (threshold %v)", m.ID, clip.ID, mount, minMove)
}

func TestResidentFullActionMatrix(t *testing.T) {
	all := ResidentClipIDs()
	if len(all) != 28 {
		t.Fatalf("ResidentClipIDs = %d, want 28", len(all))
	}
	onceClips := map[animation.ClipID]bool{
		ClipHuntBow: true, ClipPickup: true, ClipPlace: true, ClipLeave: true,
	}
	for _, m := range ResidentVariants() {
		if len(m.Clips) != 28 || len(m.ClipOrder) != 28 {
			t.Fatalf("variant %q clips/order = %d/%d, want 28", m.ID, len(m.Clips), len(m.ClipOrder))
		}
		if err := m.Validate(); err != nil {
			t.Fatalf("variant %q Validate: %v", m.ID, err)
		}
		for i, id := range all {
			if m.ClipOrder[i] != id {
				t.Fatalf("variant %q clip order[%d] = %q, want %q", m.ID, i, m.ClipOrder[i], id)
			}
			c, ok := m.Clip(id)
			if !ok {
				t.Fatalf("variant %q missing clip %q", m.ID, id)
			}
			info, ok := ActionInfoFor(id)
			if !ok {
				t.Fatalf("clip %q missing action metadata", id)
			}
			if c.ID != id || c.Duration != info.Duration || c.Loop != info.Loop || c.RootSpeed != info.RootSpeed {
				t.Fatalf("variant %q clip %q = %+v, metadata %+v", m.ID, id, c, info)
			}
			if math.IsNaN(float64(c.RootSpeed)) || math.IsInf(float64(c.RootSpeed), 0) || c.RootSpeed < 0 {
				t.Fatalf("clip %q has invalid root speed %v", id, c.RootSpeed)
			}
			if info.Loop == onceClips[id] {
				t.Fatalf("clip %q loop=%v, want once=%v", id, info.Loop, onceClips[id])
			}
			if err := c.Validate(); err != nil {
				t.Fatalf("variant %q clip %q Validate: %v", m.ID, id, err)
			}
			for _, mount := range []MountID{info.PrimaryMount, info.SecondaryMount} {
				if mount == "" {
					continue
				}
				if _, ok := m.Mount(mount); !ok {
					t.Fatalf("variant %q clip %q metadata names missing mount %q", m.ID, id, mount)
				}
			}
			for _, tr := range c.Tracks {
				if len(tr.Keys) < 2 {
					t.Fatalf("variant %q clip %q track %q has <2 keys", m.ID, id, tr.Part)
				}
				first, last := tr.Keys[0], tr.Keys[len(tr.Keys)-1]
				if !approx(first.Time, 0, 1e-6) || !approx(last.Time, c.Duration, 1e-6) {
					t.Fatalf("variant %q clip %q track %q keys span %v..%v, want 0..%v", m.ID, id, tr.Part, first.Time, last.Time, c.Duration)
				}
				if c.Loop {
					requireTransformApprox(t, "full loop seam", last.Transform, first.Transform, 1e-5)
				}
			}
			times := []float32{0, c.Duration * 0.25, c.Duration * 0.5, c.Duration * 0.75, c.Duration}
			if !c.Loop {
				times = append(times, c.Duration+2.5)
			}
			for _, secs := range times {
				p := m.Pose(id, secs)
				if p.Clip != id {
					t.Fatalf("variant %q Pose(%q,%v).Clip = %q", m.ID, id, secs, p.Clip)
				}
				for _, part := range m.Parts {
					if lt, ok := p.Parts[part.ID]; !ok || !trackFinite(lt) {
						t.Fatalf("variant %q clip %q part %q local invalid at %v: %+v", m.ID, id, part.ID, secs, lt)
					}
					if at, ok := p.Actor[part.ID]; !ok || !trackFinite(at) {
						t.Fatalf("variant %q clip %q part %q actor invalid at %v: %+v", m.ID, id, part.ID, secs, at)
					}
				}
				for mount, mt := range p.Mounts {
					if !trackFinite(mt) {
						t.Fatalf("variant %q clip %q mount %q invalid at %v: %+v", m.ID, id, mount, secs, mt)
					}
				}
			}
			if c.Loop {
				for _, part := range m.Parts {
					requireTransformApprox(t, "full loop local seam", m.Pose(id, 0).Parts[part.ID], m.Pose(id, c.Duration).Parts[part.ID], 1e-4)
				}
			} else {
				end := m.Pose(id, c.Duration)
				clamped := m.Pose(id, c.Duration+3)
				for _, part := range m.Parts {
					requireTransformApprox(t, "full once clamp", clamped.Parts[part.ID], end.Parts[part.ID], 1e-6)
				}
			}
			// Deterministic repeat sampling.
			a, b := m.Pose(id, 0.31), m.Pose(id, 0.31)
			for _, part := range m.Parts {
				requireTransformApprox(t, "full deterministic", a.Actor[part.ID], b.Actor[part.ID], 0)
			}
			if info.PrimaryMount != "" {
				requireMountMotion(t, m, c, info.PrimaryMount, 0.004)
			}
			if info.SecondaryMount != "" {
				requireMountMotion(t, m, c, info.SecondaryMount, 0.004)
			}
		}
	}

	// pickup and place move the right hand down to the ground and back up.
	m := ResidentVariants()[0]
	for _, id := range []animation.ClipID{ClipPickup, ClipPlace} {
		c, _ := m.Clip(id)
		h0, _ := m.Pose(id, 0).MountTransform(MountHandRTool)
		hMid, _ := m.Pose(id, c.Duration*0.5).MountTransform(MountHandRTool)
		hEnd, _ := m.Pose(id, c.Duration).MountTransform(MountHandRTool)
		if h0.Pos.Y-hMid.Pos.Y < 0.15 {
			t.Fatalf("%s hand does not reach down enough: start %.3f mid %.3f", id, h0.Pos.Y, hMid.Pos.Y)
		}
		if hEnd.Pos.Y-hMid.Pos.Y < 0.15 {
			t.Fatalf("%s hand does not rise after ground work: mid %.3f end %.3f", id, hMid.Pos.Y, hEnd.Pos.Y)
		}
	}
	// leave turns the body through a large yaw and settles turned away.
	leave, _ := m.Clip(ClipLeave)
	l0 := m.Pose(ClipLeave, 0)
	lEnd := m.Pose(ClipLeave, leave.Duration)
	if lEnd.Parts[PartPelvis].Rot.Y-l0.Parts[PartPelvis].Rot.Y < 1.5 {
		t.Fatalf("leave pelvis yaw delta = %v, want a clear turn", lEnd.Parts[PartPelvis].Rot.Y-l0.Parts[PartPelvis].Rot.Y)
	}
}

func TestAllResidentActionsHaveDistinctPoses(t *testing.T) {
	all := ResidentClipIDs()
	for _, m := range ResidentVariants() {
		sigs := make(map[string]animation.ClipID, len(all))
		for _, id := range all {
			c, _ := m.Clip(id)
			var sig strings.Builder
			for _, frac := range []float32{0.15, 0.35, 0.6, 0.85} {
				sig.WriteString(poseSignature(m, id, c.Duration*frac))
				sig.WriteString("#")
			}
			key := sig.String()
			if other, dup := sigs[key]; dup {
				t.Fatalf("variant %q clips %q and %q have identical sampled poses", m.ID, other, id)
			}
			sigs[key] = id
		}
		if len(sigs) != len(all) {
			t.Fatalf("variant %q distinct action signatures = %d, want %d", m.ID, len(sigs), len(all))
		}
	}
}

func TestAutoClipAtUsesModelCanonicalOrder(t *testing.T) {
	m := ResidentVariants()[0]
	id, local := AutoClipAt(m, 0)
	if id != ClipIdle || local != 0 {
		t.Fatalf("AutoClipAt(0) = (%q,%v), want (idle,0)", id, local)
	}
	idleDur := m.Clips[ClipIdle].Duration
	id, _ = AutoClipAt(m, idleDur+0.1)
	if id != ClipWalk {
		t.Fatalf("AutoClipAt after idle = %q, want walk", id)
	}
	if id, _ := AutoClipAt(m, float32(math.NaN())); id != ClipIdle {
		t.Fatalf("AutoClipAt(NaN) = %q, want idle", id)
	}
	base := DefaultModel()
	id, _ = AutoClipAt(base, 0)
	if id != ClipIdle {
		t.Fatalf("DefaultModel AutoClipAt(0) = %q, want idle", id)
	}
	id, _ = AutoClipAt(base, base.Clips[ClipIdle].Duration+0.1)
	if id != ClipWalk {
		t.Fatalf("DefaultModel AutoClipAt after idle = %q, want walk", id)
	}
	if id, _ := AutoClipAt(nil, 1); id != "" {
		t.Fatalf("AutoClipAt(nil) = %q, want empty", id)
	}
}
