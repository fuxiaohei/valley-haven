package camera

import "testing"

func TestGameCameraTargetNilAndWaterFractionEmpty(t *testing.T) {
	if x, z := GameCameraTarget(nil); x != 0 || z != 0 {
		t.Fatalf("nil map target = (%.2f,%.2f), want (0,0)", x, z)
	}
	if got := VisibleWaterFraction(nil, 10, -10); got != 0 {
		t.Fatalf("nil map water fraction = %v, want 0", got)
	}
}
