package render

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"valleyhaven/internal/mapgen"
)

// TestFallingInstancesDigest pins the exact instance bytes across seasons,
// cameras, elapsed times, quality levels and precipitation. The refactored
// staged builder must match the pre-refactor output bit-for-bit.
func TestFallingInstancesDigest(t *testing.T) {
	h := sha256.New()
	wind := fallingTestWind()
	cams := []struct {
		name    string
		x, y, z float32
	}{
		{"front", 0, 35, 55},
		{"side", 12, 22, -8},
	}
	var meta [8]byte
	for _, season := range []int{mapgen.SeasonSpring, mapgen.SeasonEarly, mapgen.SeasonLate} {
		c := syntheticFallingCache(season, 120, 45)
		for _, camCase := range cams {
			cam := precipTestCam(camCase.x, camCase.y, camCase.z)
			for _, elapsed := range []float32{0.5, 2.25, 6.0, 13.75} {
				for _, low := range []bool{false, true} {
					for _, precip := range [][4]float32{
						{},
						{0.45, 0, 0.4, 0},
						{0, 0.6, 0, 0.5},
					} {
						b, _, n := buildFallingInstances(nil, nil, cam, elapsed, wind, precip, low, c, nil, 1440, 900)
						if n < 0 || len(b) != n*fallingInstanceStride {
							t.Fatalf("bad falling output: n=%d len=%d", n, len(b))
						}
						binary.LittleEndian.PutUint32(meta[:4], uint32(season))
						binary.LittleEndian.PutUint32(meta[4:], uint32(n))
						h.Write(meta[:])
						h.Write([]byte(camCase.name))
						h.Write(b)
					}
				}
			}
		}
	}
	got := hex.EncodeToString(h.Sum(nil))
	const want = "ba86bae17344fb879584a661edcff7e664f4ffa4b189c12d8b486f34c2911ee1"
	if got != want {
		t.Fatalf("falling instance digest = %s, want %s", got, want)
	}
}
