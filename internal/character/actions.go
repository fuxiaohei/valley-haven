package character

import (
	"sort"

	"valleyhaven/internal/animation"
)

// ToolTag names the tool family an action expects. The tags are frozen by
// docs/ASSETS.md §4.3 and map to the theme Items provider via ItemAsset.ToolTag.
type ToolTag string

const (
	ToolAxe           ToolTag = "axe"
	ToolPickaxe       ToolTag = "pickaxe"
	ToolFishingRod    ToolTag = "fishing-rod"
	ToolHoe           ToolTag = "hoe"
	ToolScythe        ToolTag = "scythe"
	ToolHammer        ToolTag = "hammer"
	ToolForgeTools    ToolTag = "forge-tools"
	ToolShepherdStaff ToolTag = "shepherd-staff"
	ToolHuntingBow    ToolTag = "hunting-bow"
	ToolMilkingBucket ToolTag = "milking-bucket"
	ToolShears        ToolTag = "shears"
)

// Production/tool action clip IDs added in 0.3.1 step 5.
const (
	ClipMine        animation.ClipID = "mine"
	ClipFarmHoe     animation.ClipID = "farm-hoe"
	ClipFarmSow     animation.ClipID = "farm-sow"
	ClipFarmHarvest animation.ClipID = "farm-harvest"
	ClipGather      animation.ClipID = "gather"
	ClipFish        animation.ClipID = "fish"
	ClipHuntBow     animation.ClipID = "hunt-bow"
	ClipBuildHammer animation.ClipID = "build-hammer"
	ClipBlacksmith  animation.ClipID = "blacksmith"
	ClipBake        animation.ClipID = "bake"
	ClipPasture     animation.ClipID = "pasture"
	ClipShear       animation.ClipID = "shear"
	ClipMilk        animation.ClipID = "milk"
)

// Life/social action clip IDs added in 0.3.1 step 6.
const (
	ClipPickup    animation.ClipID = "pickup"
	ClipPlace     animation.ClipID = "place"
	ClipEat       animation.ClipID = "eat"
	ClipSitRest   animation.ClipID = "sit-rest"
	ClipSleep     animation.ClipID = "sleep"
	ClipPray      animation.ClipID = "pray"
	ClipSocialize animation.ClipID = "socialize"
	ClipStudy     animation.ClipID = "study"
	ClipHeal      animation.ClipID = "heal"
	ClipTrade     animation.ClipID = "trade"
	ClipLeave     animation.ClipID = "leave"
)

// Target/measured durations for the 13 production actions. They match the
// clips built in clips_farm.go, clips_work.go and clips_herd.go and are
// recorded in docs/ASSETS.md §4.3.
const (
	clipMineDuration        = float32(1.4)
	clipFarmHoeDuration     = float32(1.5)
	clipFarmSowDuration     = float32(1.3)
	clipFarmHarvestDuration = float32(1.3)
	clipGatherDuration      = float32(1.0)
	clipFishDuration        = float32(2.0)
	clipHuntBowDuration     = float32(1.6)
	clipBuildHammerDuration = float32(0.9)
	clipBlacksmithDuration  = float32(1.3)
	clipBakeDuration        = float32(1.6)
	clipPastureDuration     = float32(2.0)
	clipShearDuration       = float32(1.4)
	clipMilkDuration        = float32(1.6)
	clipPickupDuration      = float32(1.0)
	clipPlaceDuration       = float32(1.0)
	clipEatDuration         = float32(2.2)
	clipSitRestDuration     = float32(2.4)
	clipSleepDuration       = float32(3.2)
	clipPrayDuration        = float32(2.8)
	clipSocializeDuration   = float32(2.2)
	clipStudyDuration       = float32(2.6)
	clipHealDuration        = float32(2.4)
	clipTradeDuration       = float32(2.4)
	clipLeaveDuration       = float32(1.4)
)

// ActionInfo is the skeleton-independent metadata for one resident action:
// preview name key, duration, loop/once, root speed, tool tag and the mounts
// used by the action's tool or optional held/carried prop. ToolTag is empty
// for empty-handed actions; PrimaryMount may still name an optional prop mount
// (for example hand_r_tool for eat or back_carry for carry-walk). The preview
// and tool metadata read this table instead of guessing by clip or asset ID.
type ActionInfo struct {
	Clip           animation.ClipID
	NameKey        string
	Duration       float32
	Loop           bool
	RootSpeed      float32
	ToolTag        ToolTag
	PrimaryMount   MountID
	SecondaryMount MountID
}

// ProductionClipIDs returns the 13 production/tool actions in the canonical
// ASSETS §4.3 order.
func ProductionClipIDs() []animation.ClipID {
	return []animation.ClipID{
		ClipMine, ClipFarmHoe, ClipFarmSow, ClipFarmHarvest, ClipGather,
		ClipFish, ClipHuntBow, ClipBuildHammer, ClipBlacksmith, ClipBake,
		ClipPasture, ClipShear, ClipMilk,
	}
}

// LifeClipIDs returns the 11 life/social actions in the canonical ASSETS
// §4.3 order.
func LifeClipIDs() []animation.ClipID {
	return []animation.ClipID{
		ClipPickup, ClipPlace, ClipEat, ClipSitRest, ClipSleep, ClipPray,
		ClipSocialize, ClipStudy, ClipHeal, ClipTrade, ClipLeave,
	}
}

// ResidentClipIDs returns the complete canonical 28-clip order for 0.3.1
// resident variants: base 4 + production 13 + life/social 11.
func ResidentClipIDs() []animation.ClipID {
	order := make([]animation.ClipID, 0, 28)
	order = append(order, ClipIDs()...)
	order = append(order, ProductionClipIDs()...)
	order = append(order, LifeClipIDs()...)
	return order
}

// actionInfos is the canonical action table for the base four clips, the 13
// production actions and the 11 life/social actions (28 total).
var actionInfos = []ActionInfo{
	{Clip: ClipIdle, NameKey: "preview.action.idle", Duration: clipIdleDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipWalk, NameKey: "preview.action.walk", Duration: clipWalkDuration, Loop: true, RootSpeed: clipWalkRootSpeed},
	{Clip: ClipCarryWalk, NameKey: "preview.action.carry", Duration: clipCarryWalkDuration, Loop: true, RootSpeed: clipCarryRootSpeed,
		PrimaryMount: MountBackCarry},
	{Clip: ClipChop, NameKey: "preview.action.chop", Duration: clipChopDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolAxe, PrimaryMount: MountHandRTool},
	{Clip: ClipMine, NameKey: "preview.action.mine", Duration: clipMineDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolPickaxe, PrimaryMount: MountHandRTool},
	{Clip: ClipFarmHoe, NameKey: "preview.action.farm-hoe", Duration: clipFarmHoeDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolHoe, PrimaryMount: MountHandRTool},
	{Clip: ClipFarmSow, NameKey: "preview.action.farm-sow", Duration: clipFarmSowDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipFarmHarvest, NameKey: "preview.action.farm-harvest", Duration: clipFarmHarvestDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolScythe, PrimaryMount: MountHandRTool},
	{Clip: ClipGather, NameKey: "preview.action.gather", Duration: clipGatherDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipFish, NameKey: "preview.action.fish", Duration: clipFishDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolFishingRod, PrimaryMount: MountHandRTool},
	{Clip: ClipHuntBow, NameKey: "preview.action.hunt-bow", Duration: clipHuntBowDuration, Loop: false, RootSpeed: 0,
		ToolTag: ToolHuntingBow, PrimaryMount: MountHandLTool},
	{Clip: ClipBuildHammer, NameKey: "preview.action.build-hammer", Duration: clipBuildHammerDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolHammer, PrimaryMount: MountHandRTool},
	{Clip: ClipBlacksmith, NameKey: "preview.action.blacksmith", Duration: clipBlacksmithDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolForgeTools, PrimaryMount: MountHandRTool, SecondaryMount: MountHandLTool},
	{Clip: ClipBake, NameKey: "preview.action.bake", Duration: clipBakeDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipPasture, NameKey: "preview.action.pasture", Duration: clipPastureDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolShepherdStaff, PrimaryMount: MountHandRTool},
	{Clip: ClipShear, NameKey: "preview.action.shear", Duration: clipShearDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolShears, PrimaryMount: MountHandRTool},
	{Clip: ClipMilk, NameKey: "preview.action.milk", Duration: clipMilkDuration, Loop: true, RootSpeed: 0,
		ToolTag: ToolMilkingBucket, PrimaryMount: MountHandLTool},
	{Clip: ClipPickup, NameKey: "preview.action.pickup", Duration: clipPickupDuration, Loop: false, RootSpeed: 0},
	{Clip: ClipPlace, NameKey: "preview.action.place", Duration: clipPlaceDuration, Loop: false, RootSpeed: 0},
	{Clip: ClipEat, NameKey: "preview.action.eat", Duration: clipEatDuration, Loop: true, RootSpeed: 0,
		PrimaryMount: MountHandRTool},
	{Clip: ClipSitRest, NameKey: "preview.action.sit-rest", Duration: clipSitRestDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipSleep, NameKey: "preview.action.sleep", Duration: clipSleepDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipPray, NameKey: "preview.action.pray", Duration: clipPrayDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipSocialize, NameKey: "preview.action.socialize", Duration: clipSocializeDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipStudy, NameKey: "preview.action.study", Duration: clipStudyDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipHeal, NameKey: "preview.action.heal", Duration: clipHealDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipTrade, NameKey: "preview.action.trade", Duration: clipTradeDuration, Loop: true, RootSpeed: 0},
	{Clip: ClipLeave, NameKey: "preview.action.leave", Duration: clipLeaveDuration, Loop: false, RootSpeed: 0},
}

// ActionInfos returns a copy of the canonical action metadata table.
func ActionInfos() []ActionInfo {
	return append([]ActionInfo(nil), actionInfos...)
}

// ActionInfoFor returns the metadata for one clip ID.
func ActionInfoFor(clip animation.ClipID) (ActionInfo, bool) {
	for _, a := range actionInfos {
		if a.Clip == clip {
			return a, true
		}
	}
	return ActionInfo{}, false
}

// ToolTagForClip returns the tool tag required by an action, or an empty tag
// for empty-handed actions/unknown clips.
func ToolTagForClip(clip animation.ClipID) ToolTag {
	if info, ok := ActionInfoFor(clip); ok {
		return info.ToolTag
	}
	return ""
}

// AutoClipAt resolves a model's canonical auto-play sequence at seconds. It
// uses the model's ClipOrder, skipping missing clips, and falls back to a
// deterministic sorted clip table when no order is recorded. Non-finite times
// follow animation.AutoClipAt's deterministic fallback.
func AutoClipAt(m *Model, seconds float32) (animation.ClipID, float32) {
	if m == nil || len(m.Clips) == 0 {
		return "", 0
	}
	order := m.ClipOrder
	if len(order) == 0 {
		order = make([]animation.ClipID, 0, len(m.Clips))
		for id := range m.Clips {
			order = append(order, id)
		}
		sort.Slice(order, func(i, j int) bool { return string(order[i]) < string(order[j]) })
	}
	entries := make([]animation.ClipDuration, 0, len(order))
	seen := make(map[animation.ClipID]bool, len(order))
	for _, id := range order {
		if seen[id] {
			continue
		}
		if c, ok := m.Clips[id]; ok {
			entries = append(entries, animation.ClipDuration{ID: id, Duration: c.Duration})
			seen[id] = true
		}
	}
	return animation.AutoClipAt(entries, seconds)
}
