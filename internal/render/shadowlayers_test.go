package render

import "testing"

func testParseShadowLayersDefaultsAndLists(t *testing.T) {
	all, err := ParseShadowLayers("")
	if err != nil || all != AllShadowLayers() {
		t.Fatalf("empty list = %+v, %v; want all layers", all, err)
	}
	for _, tc := range []struct {
		in   string
		want ShadowLayers
		str  string
	}{
		{"contact", ShadowLayers{Contact: true}, "contact"},
		{"contact,dir", ShadowLayers{Contact: true, Dir: true}, "contact,dir"},
		{" dir , shade ", ShadowLayers{Shade: true, Dir: true}, "shade,dir"},
		{"contact,shade,dir", AllShadowLayers(), "contact,shade,dir"},
	} {
		got, err := ParseShadowLayers(tc.in)
		if err != nil {
			t.Fatalf("ParseShadowLayers(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseShadowLayers(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
		if got.String() != tc.str {
			t.Fatalf("ParseShadowLayers(%q).String() = %q, want %q", tc.in, got.String(), tc.str)
		}
	}
}

func testParseShadowLayersRejectsMistakes(t *testing.T) {
	for _, in := range []string{"contacts", "contact,contact", "contact,,dir", "shadows"} {
		if got, err := ParseShadowLayers(in); err == nil {
			t.Fatalf("ParseShadowLayers(%q) = %+v, want an error", in, got)
		}
	}
	if got := (ShadowLayers{}).String(); got != "none" {
		t.Fatalf("empty layers String() = %q, want none", got)
	}
}

func TestShadowLayerParsing(t *testing.T) {
	t.Run("ParseShadowLayersDefaultsAndLists", testParseShadowLayersDefaultsAndLists)
	t.Run("ParseShadowLayersRejectsMistakes", testParseShadowLayersRejectsMistakes)
}
