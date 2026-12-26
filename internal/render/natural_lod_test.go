package render

import (
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
)

// TestNaturalPropCacheMoveProp guards the O(1) swap-remove/append bookkeeping
// used by incremental natural LOD updates: moving props between far/near
// slots must preserve every transform/colour, keep slot member arrays aligned
// with batch arrays, and mark exactly the affected slots dirty.
func TestNaturalPropCacheMoveProp(t *testing.T) {
	l := propLayouts{
		broadleafStart:    0,
		broadleafCount:    2,
		lodBroadleafStart: 2,
		lodBroadleafCount: 2,
		total:             4,
	}
	c := naturalPropCache{
		ready:        true,
		batches:      make([]propInstanceBatch, l.total),
		slotMembers:  make([][]int32, l.total),
		maxSlotCount: make([]int, l.total),
		dirtyFlags:   make([]bool, l.total),
	}
	for slot := range c.batches {
		c.maxSlotCount[slot] = 3
		c.batches[slot].transforms = make([]math3d.Mat4, 0, 3)
		c.batches[slot].colors = make([]core.Color, 0, 3)
		c.batches[slot].materials = make([]math3d.Vec4, 0, 3)
		c.slotMembers[slot] = make([]int32, 0, 3)
	}
	appendProp := func(farSlot, nearSlot int, id int32, color core.Color) {
		tf := math3d.TRS(math3d.Vec3{X: float32(id)}, math3d.QuatIdentity(), math3d.Vec3{X: 1, Y: 1, Z: 1})
		b := &c.batches[farSlot]
		b.transforms = append(b.transforms, tf)
		b.colors = append(b.colors, color)
		b.materials = append(b.materials, l.naturalMaterial(farSlot))
		c.slotMembers[farSlot] = append(c.slotMembers[farSlot], id)
		c.props = append(c.props, naturalPropInstance{
			transform: tf, color: color,
			farSlot: int32(farSlot), nearSlot: int32(nearSlot),
			curSlot: int32(farSlot), pos: int32(len(c.slotMembers[farSlot]) - 1),
		})
	}
	// Three props: id 0,1 in far slot 0; id 2 in far slot 1.
	appendProp(0, 2, 0, core.RGBA(0xff0000ff, 1))
	appendProp(0, 2, 1, core.RGBA(0x00ff00ff, 1))
	appendProp(1, 3, 2, core.RGBA(0x0000ffff, 1))
	orig := append([]naturalPropInstance(nil), c.props...)

	// Move id 0 near: slot 0 swaps id 1 into position 0; slot 2 appends id 0.
	c.moveProp(0, true, l)
	if c.props[0].curSlot != 2 || c.props[0].pos != 0 {
		t.Fatalf("moved prop state = slot %d pos %d, want slot 2 pos 0", c.props[0].curSlot, c.props[0].pos)
	}
	if c.props[1].curSlot != 0 || c.props[1].pos != 0 {
		t.Fatalf("swapped prop state = slot %d pos %d, want slot 0 pos 0", c.props[1].curSlot, c.props[1].pos)
	}
	if len(c.slotMembers[0]) != 1 || c.slotMembers[0][0] != 1 {
		t.Fatalf("slot 0 members = %v, want [1]", c.slotMembers[0])
	}
	if len(c.slotMembers[2]) != 1 || c.slotMembers[2][0] != 0 {
		t.Fatalf("slot 2 members = %v, want [0]", c.slotMembers[2])
	}
	checkAligned := func() {
		t.Helper()
		for slot := range c.batches {
			b := c.batches[slot]
			mem := c.slotMembers[slot]
			if len(b.transforms) != len(mem) || len(b.colors) != len(mem) || len(b.materials) != len(mem) {
				t.Fatalf("slot %d array lengths transforms=%d colors=%d materials=%d members=%d",
					slot, len(b.transforms), len(b.colors), len(b.materials), len(mem))
			}
			for pos, id := range mem {
				p := c.props[id]
				if int(p.curSlot) != slot || int(p.pos) != pos {
					t.Fatalf("prop %d stored at slot %d pos %d, index says slot %d pos %d", id, p.curSlot, p.pos, slot, pos)
				}
				if b.transforms[pos] != p.transform || b.colors[pos] != p.color {
					t.Fatalf("slot %d pos %d data does not match prop %d cache", slot, pos, id)
				}
				if b.materials[pos] != l.naturalMaterial(slot) {
					t.Fatalf("slot %d pos %d material mismatch", slot, pos)
				}
			}
		}
	}
	checkAligned()
	if !c.dirtyFlags[0] || !c.dirtyFlags[2] || c.dirtyFlags[1] || c.dirtyFlags[3] {
		t.Fatalf("dirty flags after move = %v, want slots 0 and 2", c.dirtyFlags)
	}
	c.dirtySlots = c.dirtySlots[:0]
	for i := range c.dirtyFlags {
		c.dirtyFlags[i] = false
	}

	// Move id 1 near, then id 0 back far; verify roundtrip data integrity.
	c.moveProp(1, true, l)
	c.moveProp(0, false, l)
	checkAligned()
	if len(c.slotMembers[0]) != 1 || c.slotMembers[0][0] != 0 || len(c.slotMembers[2]) != 1 || c.slotMembers[2][0] != 1 {
		t.Fatalf("roundtrip slots: far=%v near=%v", c.slotMembers[0], c.slotMembers[2])
	}
	for i := range orig {
		if c.props[i].transform != orig[i].transform || c.props[i].color != orig[i].color {
			t.Fatalf("prop %d cached transform/colour changed during moves", i)
		}
	}
	// Moving to the current slot is a no-op.
	c.dirtySlots = c.dirtySlots[:0]
	for i := range c.dirtyFlags {
		c.dirtyFlags[i] = false
	}
	c.moveProp(0, false, l)
	if len(c.dirtySlots) != 0 {
		t.Fatalf("no-op move marked slots dirty: %v", c.dirtySlots)
	}
}
