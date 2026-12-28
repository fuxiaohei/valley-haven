package render

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func TestPropsModeForMaterials(t *testing.T) {
	cases := []struct {
		name string
		mats []math3d.Vec4
		want int
	}{
		{"leaf tree", []math3d.Vec4{{X: 1}}, propModeLeaf},
		{"stone rock", []math3d.Vec4{{Z: 1}}, propModeStone},
		{"simple grass", []math3d.Vec4{{Y: 1}}, propModeSimple},
		{"zero simple", []math3d.Vec4{{}}, propModeSimple},
		{"farm wheat leaf", []math3d.Vec4{{X: 1, Y: 0.25}}, propModeLeaf},
		{"yard general", []math3d.Vec4{{Z: 1, W: 1}}, propModeGeneral},
		{"mixed leaf+stone general", []math3d.Vec4{{X: 1}, {Z: 1}}, propModeGeneral},
	}
	for _, tc := range cases {
		if got := propModeForMaterials(tc.mats); got != tc.want {
			t.Fatalf("%s: mode = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestSpecializedShaderVariantsDifferOnlyInModeConstants(t *testing.T) {
	r := &Renderer{}
	propsBase, err := r.materialPropsSource(propModeGeneral)
	if err != nil {
		t.Fatalf("general props source: %v", err)
	}
	if propsBase != propsWGSL {
		t.Fatal("general props variant should be the base shader")
	}
	for _, mode := range []int{propModeLeaf, propModeStone, propModeSimple} {
		src, err := r.materialPropsSource(mode)
		if err != nil {
			t.Fatalf("props mode %d source: %v", mode, err)
		}
		if src == propsWGSL {
			t.Fatalf("props mode %d did not substitute PROP_MODE", mode)
		}
		if !strings.Contains(src, "const PROP_MODE: i32 = "+string(rune('0'+mode))+";") {
			t.Fatalf("props mode %d missing const marker", mode)
		}
	}
	waterBase, err := r.materialWaterSource(waterModeNormal)
	if err != nil {
		t.Fatalf("normal water source: %v", err)
	}
	if waterBase != waterWGSL {
		t.Fatal("normal water variant should be the base shader")
	}
	for _, mode := range []int{waterModeEarlyWinter, waterModeDeepWinter} {
		src, err := r.materialWaterSource(mode)
		if err != nil {
			t.Fatalf("water mode %d source: %v", mode, err)
		}
		if src == waterWGSL || !strings.Contains(src, "const WATER_MODE: i32 = "+string(rune('0'+mode))+";") {
			t.Fatalf("water mode %d did not substitute WATER_MODE", mode)
		}
	}
	if shadowMaskWGSLForMode(shadowModeGeneral) != shadowMaskWGSL {
		t.Fatal("general shadow variant should be the base shader")
	}
	for _, mode := range []int{shadowModeRoof, shadowModePost, shadowModeTree, shadowModeSmall} {
		if src := shadowMaskWGSLForMode(mode); src == shadowMaskWGSL || !strings.Contains(src, "const SHADOW_MODE: i32 = "+string(rune('0'+mode))+";") {
			t.Fatalf("shadow mode %d did not substitute SHADOW_MODE", mode)
		}
	}
}

func TestWaterModeForSeason(t *testing.T) {
	cases := map[int]int{
		1: waterModeNormal,
		2: waterModeNormal,
		3: waterModeNormal,
		4: waterModeNormal,
		5: waterModeEarlyWinter,
		6: waterModeDeepWinter,
	}
	for season, want := range cases {
		if got := waterModeForSeason(season); got != want {
			t.Fatalf("season %d: water mode = %d, want %d", season, got, want)
		}
	}
}

func TestPropInstanceLayoutUsesCompactStride(t *testing.T) {
	layout := propInstanceLayout()
	if layout.Stride != propInstanceStride || propInstanceStride >= 84 {
		t.Fatalf("compact stride = %d (layout %d), want < 84", layout.Stride, propInstanceStride)
	}
	// Every attribute must fit inside the stride and not overlap.
	want := []struct {
		loc    uint32
		offset uint64
		size   int
	}{
		{3, 0, 16}, {4, 16, 16}, {5, 32, 16}, {6, propInstanceColorOffset, 4}, {7, propInstanceCustomOffset, 16},
	}
	if len(layout.Attributes) != len(want) {
		t.Fatalf("attributes = %d, want %d", len(layout.Attributes), len(want))
	}
	used := make([]bool, propInstanceStride)
	for i, a := range layout.Attributes {
		w := want[i]
		if a.Location != w.loc || a.Offset != w.offset {
			t.Fatalf("attribute %d = loc %d offset %d, want loc %d offset %d", i, a.Location, a.Offset, w.loc, w.offset)
		}
		end := int(a.Offset) + w.size
		if end > propInstanceStride {
			t.Fatalf("attribute %d overflows stride: end=%d", a.Location, end)
		}
		for b := int(a.Offset); b < end; b++ {
			if used[b] {
				t.Fatalf("attribute %d overlaps at byte %d", a.Location, b)
			}
			used[b] = true
		}
	}
}
