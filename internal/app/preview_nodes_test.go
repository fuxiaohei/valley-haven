package app

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
	"valleyhaven/internal/preview"
	"valleyhaven/internal/theme/kit"
)

func TestValleyNodePreviewNameKeysAreLocalized(t *testing.T) {
	b := kit.ValleyBundle()
	resourceIDs := preview.NodeAssetIDs(b, preview.NodeGroupResources)
	stockpileIDs := preview.NodeAssetIDs(b, preview.NodeGroupStockpiles)
	if len(resourceIDs) != 11 || len(stockpileIDs) != 8 {
		t.Fatalf("node preview groups = %d resources, %d stockpiles; want 11 and 8", len(resourceIDs), len(stockpileIDs))
	}
	for _, id := range append(append([]string{}, resourceIDs...), stockpileIDs...) {
		asset, ok := preview.NodeAsset(b, id)
		if !ok {
			t.Fatalf("missing node asset %q", id)
		}
		if asset.NameKey != "preview.asset."+id {
			t.Fatalf("node %q name key = %q", id, asset.NameKey)
		}
		for _, locale := range []string{"en", "zh-Hans"} {
			if got := valleyCatalog.T(locale, asset.NameKey); got == "" || got == asset.NameKey {
				t.Fatalf("missing localization string %q for %s", asset.NameKey, locale)
			}
		}
	}
	for _, key := range []string{
		"preview.cat.nodes", "preview.subtitle.nodes", "preview.action.run", "preview.action.idle", "preview.action.startle",
		"preview.node.group", "preview.node.asset", "preview.node.state", "preview.node.action",
		"preview.group.resources", "preview.group.stockpiles",
		"preview.state.auto", "preview.state.grow", "preview.state.full", "preview.state.depleted", "preview.state.regrow",
		"preview.state.empty", "preview.state.half", "preview.state.add", "preview.state.remove",
		"preview.motion", "preview.motion.inplace", "preview.motion.move",
	} {
		for _, locale := range []string{"en", "zh-Hans"} {
			if got := valleyCatalog.T(locale, key); got == "" || got == key {
				t.Fatalf("missing node preview localization %q for %s", key, locale)
			}
		}
	}
}

func TestNodePreviewControlsSwitchGroupAssetStateActionAndPause(t *testing.T) {
	disableRender(t)
	app, a := startValleyWithArgs(t, nil, nsgotest.Size(1280, 720))
	app.Press("id:title-preview")
	app.Advance(32 * time.Millisecond)
	app.Find("id:preview-cat-nodes")
	if app.Exists("id:preview-node-controls") {
		t.Fatal("node controls shown before selecting nodes")
	}
	app.Press("id:preview-cat-nodes")
	app.Advance(32 * time.Millisecond)
	if got := a.previewCategoryValue(); got != previewCategoryNodes {
		t.Fatalf("preview category = %q, want nodes", got)
	}
	if txt := app.Find("id:preview-subtitle").Text; !strings.Contains(txt, "Resource") {
		t.Fatalf("nodes subtitle = %q", txt)
	}
	if c := a.previewCam; c.Dist < 2 || c.Dist > 36 {
		t.Fatalf("nodes preview camera = %+v", c)
	}
	treeDist := a.previewCam.Dist
	if treeDist <= 5 {
		t.Fatalf("tree framing dist = %v, want a bounds-based wider shot", treeDist)
	}
	for _, id := range []string{
		"preview-node-controls", "preview-node-group-row", "preview-group-resources", "preview-group-stockpiles",
		"preview-node-asset-row", "preview-asset-prev", "preview-asset-next", "preview-current-asset",
		"preview-node-state-row", "preview-state-prev", "preview-state-next", "preview-node-current-state",
		"preview-state-auto", "preview-state-pause",
	} {
		app.Find("id:" + id)
	}
	if app.Exists("id:preview-node-action-row") || app.Exists("id:preview-motion-row") {
		t.Fatal("tree node showing prey action/motion controls")
	}
	if app.Exists("id:preview-resident-controls") || app.Exists("id:preview-item-controls") || app.Exists("id:preview-livestock-controls") || app.Exists("id:preview-sample-controls") {
		t.Fatal("other category controls mounted inside nodes")
	}
	if got := a.previewAssetValue(); got != "resource-tree-broadleaf" {
		t.Fatalf("default node asset = %q", got)
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.resource-tree-broadleaf") {
		t.Fatalf("default node asset text = %q", got)
	}
	if got := app.Find("id:preview-node-current-state").Text; got != valleyCatalog.T("en", "preview.state.grow") {
		t.Fatalf("default node state text = %q, want Grow", got)
	}
	state := a.previewAnimState()
	if state.Asset != "resource-tree-broadleaf" || state.State != previewStateAuto || state.Clip != previewClipAuto || state.Paused || !state.UseSampleTime {
		t.Fatalf("default node render state = %+v", state)
	}
	if state.Motion != previewMotionInPlace {
		t.Fatalf("default node motion = %q, want inplace", state.Motion)
	}

	bundle := kit.ValleyBundle()
	resourceIDs := preview.NodeAssetIDs(bundle, preview.NodeGroupResources)
	var deerFrame previewCameraPreset
	for _, want := range resourceIDs[1:] {
		app.Press("id:preview-asset-next")
		app.Advance(16 * time.Millisecond)
		if got := a.previewAssetValue(); got != want {
			t.Fatalf("next node asset = %q, want %q", got, want)
		}
		if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset."+want) {
			t.Fatalf("node asset text = %q, want %q", got, want)
		}
		asset, _ := preview.NodeAsset(bundle, want)
		hasActor := asset.Actor != nil
		if app.Exists("id:preview-node-action-row") != hasActor {
			t.Fatalf("%s action row presence = %v, want %v", want, app.Exists("id:preview-node-action-row"), hasActor)
		}
		if c := a.previewCam; c.Dist < 2 || c.Dist > 36 {
			t.Fatalf("%s preview camera = %+v", want, c)
		}
		switch want {
		case "resource-game-deer":
			deerFrame = a.previewCameraPreset()
		case "resource-game-boar":
			if frame := a.previewCameraPreset(); frame != deerFrame || a.previewCam.Dist != deerFrame.dist {
				t.Fatalf("inconsistent prey framing: deer %+v, boar %+v", deerFrame, frame)
			}
		}
		wantState := previewStateAuto
		if hasActor {
			wantState = previewStateFull
		}
		if st := a.previewAnimState(); st.Asset != want || st.State != wantState || st.Clip != previewClipAuto {
			t.Fatalf("%s reset render state = %+v", want, st)
		}
	}
	// Boar is the last resource asset; its prey action row offers idle,
	// startle and run plus Auto. Run is the registered moving loop.
	if got := a.previewAssetValue(); got != "resource-game-boar" {
		t.Fatalf("last resource asset = %q, want boar", got)
	}
	if c := a.previewCam; c.Dist >= treeDist || c.Dist > 4.2 {
		t.Fatalf("large prey framing dist = %v, want a close bounds-based shot", c.Dist)
	}
	for _, id := range []string{"preview-node-action-row", "preview-state-idle", "preview-state-startle", "preview-state-run", "preview-node-action-auto", "preview-node-current-action"} {
		app.Find("id:" + id)
	}
	app.Press("id:preview-state-run")
	app.Advance(16 * time.Millisecond)
	if st := a.previewAnimState(); st.Clip != "run" {
		t.Fatalf("boar run action = %+v", st)
	}
	if got := app.Find("id:preview-node-current-action").Text; got != valleyCatalog.T("en", "preview.action.run") {
		t.Fatalf("boar current action text = %q", got)
	}
	app.Find("id:preview-motion-row")
	app.Press("id:preview-motion-move")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Motion; got != previewMotionMove {
		t.Fatalf("move toggle = %q, want move", got)
	}
	app.Press("id:preview-motion-inplace")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Motion; got != previewMotionInPlace {
		t.Fatalf("in-place toggle = %q", got)
	}
	app.Press("id:preview-state-idle")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != "idle" {
		t.Fatalf("boar idle action = %q", got)
	}
	if app.Exists("id:preview-motion-row") {
		t.Fatal("motion row still shown for stationary idle action")
	}
	app.Press("id:preview-node-action-auto")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().Clip; got != previewClipAuto {
		t.Fatalf("boar auto action = %q", got)
	}

	// Boar state-cycle: full -> depleted -> regrow -> full.
	for _, want := range []string{"depleted", "regrow", "full"} {
		app.Press("id:preview-state-next")
		app.Advance(16 * time.Millisecond)
		if got := a.previewAnimState().State; got != want {
			t.Fatalf("boar state = %q, want %q", got, want)
		}
		if got := app.Find("id:preview-node-current-state").Text; got != valleyCatalog.T("en", "preview.state."+want) {
			t.Fatalf("boar state text = %q, want %q", got, want)
		}
		if want != "full" && app.Exists("id:preview-node-action-row") {
			t.Fatalf("action row still shown for boar state %s", want)
		}
	}
	// Auto cycles the state; the row's Auto button reports Auto while the
	// leaf text follows the sampled state.
	app.Press("id:preview-state-auto")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().State; got != previewStateAuto {
		t.Fatalf("boar auto state = %q", got)
	}
	app.Press("id:preview-state-prev")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().State; got != "regrow" {
		t.Fatalf("prev from auto = %q, want regrow", got)
	}

	// Pause freezes the shared preview clock for nodes as well.
	app.Press("id:preview-state-pause")
	app.Advance(16 * time.Millisecond)
	if !a.previewAnimState().Paused {
		t.Fatal("pause did not reach the node render state")
	}
	held := a.previewSeconds()
	app.Advance(160 * time.Millisecond)
	if got := a.previewSeconds(); got != held {
		t.Fatalf("paused node seconds = %v, want %v", got, held)
	}
	if got := a.previewAnimState().SampleTime; got != held {
		t.Fatalf("paused node sample time = %v, want %v", got, held)
	}
	app.Press("id:preview-state-pause")
	app.Advance(32 * time.Millisecond)
	if a.previewAnimState().Paused || a.previewSeconds() < held {
		t.Fatal("node resume failed")
	}

	// Stockpiles group: first asset, empty action/motion rows, all eight
	// stockpile assets reachable, and the state list includes add/remove.
	app.Press("id:preview-group-stockpiles")
	app.Advance(32 * time.Millisecond)
	if got := a.previewNodeGroupValue(); got != preview.NodeGroupStockpiles {
		t.Fatalf("node group = %q, want stockpiles", got)
	}
	if got := a.previewAssetValue(); got != "stock-log-pile" {
		t.Fatalf("first stockpile = %q", got)
	}
	if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset.stock-log-pile") {
		t.Fatalf("stockpile asset text = %q", got)
	}
	if got := a.previewAnimState().State; got != previewStateAuto {
		t.Fatalf("stockpile default state = %q", got)
	}
	if app.Exists("id:preview-node-action-row") || app.Exists("id:preview-motion-row") {
		t.Fatal("stockpile showing prey action/motion controls")
	}
	if c := a.previewCam; c.Dist < 2 || c.Dist > 36 || c.Dist >= treeDist {
		t.Fatalf("stockpile camera dist = %v, want bounds-framed below tree %v", c.Dist, treeDist)
	}
	stockpileIDs := preview.NodeAssetIDs(bundle, preview.NodeGroupStockpiles)
	for _, want := range stockpileIDs[1:] {
		app.Press("id:preview-asset-next")
		app.Advance(16 * time.Millisecond)
		if got := a.previewAssetValue(); got != want {
			t.Fatalf("next stockpile = %q, want %q", got, want)
		}
		if got := app.Find("id:preview-current-asset").Text; got != valleyCatalog.T("en", "preview.asset."+want) {
			t.Fatalf("stockpile asset text = %q, want %q", got, want)
		}
	}
	for _, want := range []string{"empty", "half", "full", "add", "remove"} {
		app.Press("id:preview-state-next")
		app.Advance(16 * time.Millisecond)
		if got := a.previewAnimState().State; got != want {
			t.Fatalf("stockpile state = %q, want %q", got, want)
		}
		if got := app.Find("id:preview-node-current-state").Text; got != valleyCatalog.T("en", "preview.state."+want) {
			t.Fatalf("stockpile state text = %q, want %q", got, want)
		}
	}
	app.Press("id:preview-state-auto")
	app.Advance(16 * time.Millisecond)
	if got := a.previewAnimState().State; got != previewStateAuto {
		t.Fatalf("stockpile auto state = %q", got)
	}

	// Group switch back resets to the first node asset and default state.
	app.Press("id:preview-group-resources")
	app.Advance(32 * time.Millisecond)
	if got := a.previewNodeGroupValue(); got != preview.NodeGroupResources {
		t.Fatalf("node group after switch = %q", got)
	}
	if got := a.previewAssetValue(); got != "resource-tree-broadleaf" {
		t.Fatalf("resource group default after switch = %q", got)
	}
	if got := a.previewAnimState().State; got != previewStateAuto {
		t.Fatalf("state after group switch = %q", got)
	}

	// Shuffle/season only change presentation: selection and state persist.
	app.Press("id:preview-asset-next") // tree -> berry bush
	app.Advance(16 * time.Millisecond)
	selected := a.previewAssetValue()
	stateBefore := a.previewStateValue()
	seedBefore := a.previewSeed
	app.Press("id:preview-random")
	app.Advance(16 * time.Millisecond)
	if a.previewSeed == seedBefore || a.previewAssetValue() != selected || a.previewStateValue() != stateBefore {
		t.Fatalf("random seed changed node selection: seed %d->%d asset=%q state=%q", seedBefore, a.previewSeed, a.previewAssetValue(), a.previewStateValue())
	}
	a.setPreviewSeason(preview.SeasonSummer)
	app.Advance(16 * time.Millisecond)
	if a.previewAssetValue() != selected || a.previewStateValue() != stateBefore {
		t.Fatalf("season switch changed node selection: asset=%q state=%q", a.previewAssetValue(), a.previewStateValue())
	}

	// Leaving the category unmounts controls and resets the node selection.
	app.Press("id:preview-cat-residents")
	app.Advance(32 * time.Millisecond)
	if app.Exists("id:preview-node-controls") {
		t.Fatal("node controls still mounted after leaving category")
	}
	app.Find("id:preview-resident-controls")
	app.Press("id:preview-cat-nodes")
	app.Advance(32 * time.Millisecond)
	if got := a.previewAssetValue(); got != "resource-tree-broadleaf" || a.previewNodeGroupValue() != preview.NodeGroupResources || a.previewStateValue() != previewStateAuto {
		t.Fatalf("re-entered node preview state = asset %q group %q state %q", a.previewAssetValue(), a.previewNodeGroupValue(), a.previewStateValue())
	}
	app.Press("id:preview-back")
	app.Advance(32 * time.Millisecond)
	if a.previewActive() || a.previewPausedValue() || a.previewResidentActionValue() != previewClipAuto {
		t.Fatal("leaving preview did not reset node preview state")
	}
	if a.previewNodeGroupValue() != preview.NodeGroupResources || a.previewStateValue() != previewStateAuto || a.previewMotionValue() != previewMotionInPlace {
		t.Fatalf("node signals not reset after close: group=%q state=%q motion=%q", a.previewNodeGroupValue(), a.previewStateValue(), a.previewMotionValue())
	}
}
