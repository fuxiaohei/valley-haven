package preview

import (
	"testing"

	"valleyhaven/internal/animation"
	"valleyhaven/internal/character"
	"valleyhaven/internal/theme/kit"
)

func TestItemAssetIDsFollowFrozenOrder(t *testing.T) {
	bundle := kit.ValleyBundle()
	ids := ItemAssetIDs(bundle)
	if len(ids) != 53 {
		t.Fatalf("ItemAssetIDs = %d, want 53 (24 tools + 29 items)", len(ids))
	}
	if ids[0] != "item-axe-crude" || ids[23] != "item-shears-upgraded" ||
		ids[24] != "item-stick" || ids[25] != "item-log" || ids[52] != "item-clothes" {
		t.Fatalf("item preview order = first %q, tool[23] %q, item[0] %q, item[1] %q, last %q",
			ids[0], ids[23], ids[24], ids[25], ids[52])
	}
}

func TestItemMountModesAndClips(t *testing.T) {
	bundle := kit.ValleyBundle()
	asset := func(id string) kit.ItemAsset {
		t.Helper()
		a, ok := bundle.Items.Asset(id)
		if !ok {
			t.Fatalf("sanity: missing item asset %q", id)
		}
		return a
	}
	axe := asset("item-axe-crude")
	logItem := asset("item-log")
	bow := asset("item-hunting-bow-crude")
	tongs := asset("item-tongs-crude")
	berries := asset("item-berries")
	meal := asset("item-meal")
	herb := asset("item-herb")
	flour := asset("item-flour")

	if !ItemHasMountChoice(logItem) || !ItemHasMountChoice(berries) {
		t.Fatalf("log/berries should expose hand+back mounts")
	}
	if ItemHasMountChoice(axe) || ItemHasMountChoice(meal) || ItemHasMountChoice(bow) {
		t.Fatalf("single-mount assets must not expose the mount switch")
	}
	if got := ItemMountMode(character.MountHandRTool); got != ItemMountHand {
		t.Fatalf("right hand mode = %q", got)
	}
	if got := ItemMountMode(character.MountHandLTool); got != ItemMountHand {
		t.Fatalf("left hand mode = %q", got)
	}
	if got := ItemMountMode(character.MountBackCarry); got != ItemMountBack {
		t.Fatalf("back mode = %q", got)
	}
	if got := ItemMountMode("mystery"); got != "" {
		t.Fatalf("unknown mount mode = %q, want empty", got)
	}
	// Unknown/unavailable mounts fall back to the asset default.
	if m, ok := ItemMountFor(axe, ItemMountBack); !ok || m.Mount != character.MountHandRTool {
		t.Fatalf("axe back fallback = %+v (ok=%v)", m, ok)
	}
	if m, ok := ItemMountFor(logItem, ItemMountHand); !ok || m.Mount != character.MountHandRTool {
		t.Fatalf("log hand mount = %+v (ok=%v)", m, ok)
	}
	if m, ok := ItemMountFor(logItem, ItemMountBack); !ok || m.Mount != character.MountBackCarry {
		t.Fatalf("log back mount = %+v (ok=%v)", m, ok)
	}
	if m, ok := ItemMountFor(meal, ItemMountBack); !ok || m.Mount != character.MountHandRTool {
		t.Fatalf("meal back fallback = %+v (ok=%v), want hand", m, ok)
	}
	hand := func(a kit.ItemAsset) kit.ItemMount {
		t.Helper()
		m, ok := ItemMountFor(a, ItemMountHand)
		if !ok {
			t.Fatalf("asset %q has no hand mount", a.ID)
		}
		return m
	}
	back := func(a kit.ItemAsset) kit.ItemMount {
		t.Helper()
		m, ok := ItemMountFor(a, ItemMountBack)
		if !ok || ItemMountMode(m.Mount) != ItemMountBack {
			t.Fatalf("asset %q has no back mount", a.ID)
		}
		return m
	}
	checkClip := func(a kit.ItemAsset, m kit.ItemMount, want animation.ClipID) {
		t.Helper()
		if got := ItemClipFor(a, m); got != want {
			t.Fatalf("asset %q clip = %q, want %q", a.ID, got, want)
		}
	}
	checkClip(axe, hand(axe), character.ClipChop)
	checkClip(bow, hand(bow), character.ClipHuntBow)
	checkClip(tongs, hand(tongs), character.ClipBlacksmith)
	checkClip(berries, hand(berries), character.ClipEat)
	checkClip(berries, back(berries), character.ClipIdle)
	checkClip(meal, hand(meal), character.ClipEat)
	checkClip(herb, hand(herb), character.ClipHeal)
	checkClip(flour, hand(flour), character.ClipBake)
	checkClip(logItem, hand(logItem), character.ClipIdle)
	checkClip(logItem, back(logItem), character.ClipIdle)
}

func TestItemSceneUsesFixedResidentAndSelectedAsset(t *testing.T) {
	bundle := kit.ValleyBundle()
	build := func(assetID, mount string) AnimatedScene {
		t.Helper()
		return AnimatedSceneWithSelection(7, SeasonSpring, CategoryItems, assetID, mount, bundle)
	}
	checkActor := func(scene AnimatedScene) ActorSpec {
		t.Helper()
		if len(scene.Static) != 1 || scene.Static[0].Label != "ground" || scene.Static[0].Mesh == nil {
			t.Fatalf("items scene static = %+v, want one neutral ground batch", scene.Static)
		}
		if len(scene.Actors) != 1 {
			t.Fatalf("items scene actors = %d, want 1 fixed resident", len(scene.Actors))
		}
		actor := scene.Actors[0]
		if actor.Model == nil || actor.Model.ID != "resident-start-a" || actor.AssetID != "resident-start-a" {
			t.Fatalf("items scene actor model/asset = %v/%q, want fixed resident-start-a", actor.Model, actor.AssetID)
		}
		return actor
	}
	// Default asset: crude axe on the resident's right hand, chop clip.
	actor := checkActor(build("", ""))
	if len(actor.Attachments) != 1 {
		t.Fatalf("default items attachments = %d, want 1", len(actor.Attachments))
	}
	att := actor.Attachments[0]
	if att.ItemID != "item-axe-crude" || att.Mount != character.MountHandRTool ||
		att.ToolTag != character.ToolAxe || att.Mesh == nil || !att.Local.IsFinite() {
		t.Fatalf("default items attachment = %+v", att)
	}
	if actor.DefaultClip != character.ClipChop || len(actor.Clips) != 1 || actor.Clips[0] != character.ClipChop {
		t.Fatalf("default items clips = %q / %v, want one chop clip", actor.DefaultClip, actor.Clips)
	}

	// Hand/back modes choose the matching mount; back carry drops a use action
	// to idle while hand-held berries play eat.
	berries := build("item-berries", "")
	actor = checkActor(berries)
	att = actor.Attachments[0]
	if att.ItemID != "item-berries" || att.Mount != character.MountHandRTool ||
		actor.DefaultClip != character.ClipEat || actor.Clips[0] != character.ClipEat {
		t.Fatalf("hand-held berries = %+v clip %q", att, actor.DefaultClip)
	}
	actor = checkActor(build("item-berries", ItemMountBack))
	att = actor.Attachments[0]
	if att.ItemID != "item-berries" || att.Mount != character.MountBackCarry ||
		actor.DefaultClip != character.ClipIdle || len(actor.Clips) != 1 || actor.Clips[0] != character.ClipIdle {
		t.Fatalf("back-carried berries = %+v clip %q", att, actor.DefaultClip)
	}

	// The raw log defaults to the back and can still be shown in hand.
	actor = checkActor(build("item-log", ""))
	if actor.Attachments[0].ItemID != "item-log" || actor.Attachments[0].Mount != character.MountBackCarry ||
		actor.DefaultClip != character.ClipIdle {
		t.Fatalf("default item-log = %+v clip %q", actor.Attachments[0], actor.DefaultClip)
	}
	actor = checkActor(build("item-log", ItemMountHand))
	if actor.Attachments[0].Mount != character.MountHandRTool {
		t.Fatalf("hand item-log mount = %q", actor.Attachments[0].Mount)
	}

	// Left-hand tools keep their preset mount and use clip.
	actor = checkActor(build("item-hunting-bow-crude", ""))
	att = actor.Attachments[0]
	if att.Mount != character.MountHandLTool || att.ToolTag != character.ToolHuntingBow ||
		actor.DefaultClip != character.ClipHuntBow || actor.Clips[0] != character.ClipHuntBow {
		t.Fatalf("hunting bow attachment = %+v clip %q", att, actor.DefaultClip)
	}
	actor = checkActor(build("item-tongs-crude", ""))
	if actor.Attachments[0].Mount != character.MountHandLTool || actor.DefaultClip != character.ClipBlacksmith {
		t.Fatalf("tongs attachment = %+v clip %q", actor.Attachments[0], actor.DefaultClip)
	}

	// Hand-only meal, unsupported back mode falls back to the hand default.
	actor = checkActor(build("item-meal", ItemMountBack))
	if actor.Attachments[0].Mount != character.MountHandRTool || actor.DefaultClip != character.ClipEat {
		t.Fatalf("meal back fallback = %+v clip %q", actor.Attachments[0], actor.DefaultClip)
	}

	// Unknown asset/mount fall back to the first item and default grip; an
	// asset from another preview category is not accepted as an item asset.
	for _, tc := range []struct{ assetID, mount string }{
		{"missing-item", "mystery"},
		{"resident-start-b", "mystery"},
	} {
		actor = checkActor(build(tc.assetID, tc.mount))
		if actor.Attachments[0].ItemID != "item-axe-crude" || actor.Attachments[0].Mount != character.MountHandRTool {
			t.Fatalf("fallback for asset %q mount %q = %+v", tc.assetID, tc.mount, actor.Attachments[0])
		}
	}
}

func TestAllItemPreviewAssetsSelectableWithValidClips(t *testing.T) {
	bundle := kit.ValleyBundle()
	ids := ItemAssetIDs(bundle)
	if len(ids) != 53 {
		t.Fatalf("ItemAssetIDs = %d, want 53", len(ids))
	}
	for _, id := range ids {
		asset, ok := bundle.Items.Asset(id)
		if !ok {
			t.Fatalf("asset %q missing from Items", id)
		}
		for _, mountMode := range []string{"", ItemMountHand, ItemMountBack} {
			scene := AnimatedSceneWithSelection(3, SeasonSummer, CategoryItems, id, mountMode, bundle)
			if len(scene.Actors) != 1 || len(scene.Static) != 1 {
				t.Fatalf("item %q mount %q scene actor/static = %d/%d", id, mountMode, len(scene.Actors), len(scene.Static))
			}
			actor := scene.Actors[0]
			if len(actor.Attachments) != 1 {
				t.Fatalf("item %q mount %q attachments = %d, want 1", id, mountMode, len(actor.Attachments))
			}
			att := actor.Attachments[0]
			if att.ItemID != id || att.Mesh == nil || !att.Local.IsFinite() {
				t.Fatalf("item %q mount %q attachment = %+v", id, mountMode, att)
			}
			mount, _ := ItemMountFor(asset, mountMode)
			if att.Mount != mount.Mount {
				t.Fatalf("item %q mount %q resolved %q, want %q", id, mountMode, att.Mount, mount.Mount)
			}
			if len(actor.Clips) != 1 || actor.DefaultClip != actor.Clips[0] {
				t.Fatalf("item %q mount %q clips = %q / %v, want one default clip", id, mountMode, actor.DefaultClip, actor.Clips)
			}
			if _, ok := actor.Model.Clips[actor.DefaultClip]; !ok {
				t.Fatalf("item %q clip %q missing from fixed resident model", id, actor.DefaultClip)
			}
			if want := ItemClipFor(asset, mount); actor.DefaultClip != want {
				t.Fatalf("item %q mount %q clip = %q, want %q", id, mountMode, actor.DefaultClip, want)
			}
			if len(actor.Model.Clips) == 0 {
				t.Fatalf("item %q fixed resident model has no clips", id)
			}
		}
	}
}
