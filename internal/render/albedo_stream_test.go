package render

import (
	"bytes"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

// TestStreamedAlbedoPromotesToSamePixels streams every tile of a small albedo
// into a pending GPU texture, promotes it, then reads back mip 0 and mip 1 to
// verify the GPU texture matches the CPU pixels exactly.
func testStreamedAlbedoPromotesToSamePixels(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	dev := sr.Device()
	cx := core.NewRoot(core.RootOptions{})
	texLayout, err := render3d.TextureBindingLayout(cx, dev)
	if err != nil {
		t.Fatalf("texture layout: %v", err)
	}
	samplerOpts := render3d.SamplerLinearClamp()
	samplerOpts.Retained = true
	sampler, err := render3d.NewGPUSampler(cx, dev, samplerOpts)
	if err != nil {
		t.Fatalf("sampler: %v", err)
	}
	r := &Renderer{cx: cx, dev: dev, ready: true, texLayout: texLayout, sampler: sampler}

	const size = 64
	const tilePx = size / mapgen.AlbedoTileGrid
	m := &mapgen.Map{AlbedoRes: size, Albedo: make([]byte, size*size*4)}
	for i := 0; i < size*size; i++ {
		x := i % size
		y := i / size
		off := i * 4
		m.Albedo[off+0] = byte((x*3 + y*5 + 7) & 0xff)
		m.Albedo[off+1] = byte((x*11 + y*2 + 31) & 0xff)
		m.Albedo[off+2] = byte((x*7 + y*13 + 97) & 0xff)
		m.Albedo[off+3] = byte((x + y*3 + 255) & 0xff)
	}

	const token = 42
	for ti := 0; ti < mapgen.AlbedoTileGrid*mapgen.AlbedoTileGrid; ti++ {
		tx := ti % mapgen.AlbedoTileGrid
		ty := ti / mapgen.AlbedoTileGrid
		pix := make([]byte, tilePx*tilePx*4)
		for row := 0; row < tilePx; row++ {
			src := ((ty*tilePx+row)*size + tx*tilePx) * 4
			copy(pix[row*tilePx*4:(row+1)*tilePx*4], m.Albedo[src:src+tilePx*4])
		}
		r.SubmitAlbedoTile(token, mapgen.AlbedoTileUpdate{Resolution: size, Index: ti, Size: tilePx, Pixels: pix})
	}
	r.CommitAlbedoStream(token)
	res, ok := r.promoteStream(dev, m)
	if !ok || res == nil {
		t.Fatalf("promoteStream failed: ok=%v err=%v", ok, r.lastErr)
	}
	if !res.valid() || res.width != size || res.height != size {
		t.Fatalf("invalid promoted albedo resource: %+v", res)
	}
	if res.mips < 2 {
		t.Fatalf("expected mip chain, got %d levels", res.mips)
	}
	var got []byte
	var gotErr error
	dev.ReadTexture(res.tex, gpu.TextureRegion{MipLevel: 0, Width: size, Height: size}, func(rgba []byte, err error) {
		got, gotErr = rgba, err
	})
	if gotErr != nil {
		t.Fatalf("read mip0: %v", gotErr)
	}
	if len(got) != len(m.Albedo) {
		t.Fatalf("mip0 readback bytes=%d, want %d", len(got), len(m.Albedo))
	}
	for i := range got {
		if got[i] != m.Albedo[i] {
			t.Fatalf("GPU albedo differs from CPU at byte %d: got %d want %d", i, got[i], m.Albedo[i])
		}
	}
	var mip1 []byte
	var mipErr error
	dev.ReadTexture(res.tex, gpu.TextureRegion{MipLevel: 1, Width: size / 2, Height: size / 2}, func(rgba []byte, err error) {
		mip1, mipErr = rgba, err
	})
	if mipErr != nil {
		t.Fatalf("read mip1: %v", mipErr)
	}
	if len(mip1) != (size/2)*(size/2)*4 {
		t.Fatalf("mip1 readback bytes=%d, want %d", len(mip1), (size/2)*(size/2)*4)
	}
	res.close()
}

// TestIncrementalAlbedoTilesMatchFullMipChain verifies the Phase 6 dirty-rect
// mip update produces byte-identical GPU texels to a full mip-chain rebuild
// after successive tile repaints, including every mip level.
func testIncrementalAlbedoTilesMatchFullMipChain(t *testing.T) {
	sr := gpu.NewSoftwareRenderer(8, 8, gpu.FormatUndefined)
	dev := sr.Device()
	cx := core.NewRoot(core.RootOptions{})
	texLayout, err := render3d.TextureBindingLayout(cx, dev)
	if err != nil {
		t.Fatalf("texture layout: %v", err)
	}
	samplerOpts := render3d.SamplerLinearClamp()
	samplerOpts.Retained = true
	sampler, err := render3d.NewGPUSampler(cx, dev, samplerOpts)
	if err != nil {
		t.Fatalf("sampler: %v", err)
	}
	r := &Renderer{cx: cx, dev: dev, ready: true, texLayout: texLayout, sampler: sampler}
	const size = 64
	m := &mapgen.Map{AlbedoRes: size, Albedo: make([]byte, size*size*4)}
	for i := 0; i < size*size; i++ {
		off := i * 4
		x, y := i%size, i/size
		m.Albedo[off+0] = byte((x*7 + y*3 + 11) & 0xff)
		m.Albedo[off+1] = byte((x*2 + y*13 + 37) & 0xff)
		m.Albedo[off+2] = byte((x*17 + y*5 + 91) & 0xff)
		m.Albedo[off+3] = byte((x + y*7 + 200) & 0xff)
	}
	albedo, err := r.createFullAlbedo(dev, m.Albedo, size)
	if err != nil {
		t.Fatalf("createFullAlbedo: %v", err)
	}
	defer albedo.close()
	r.current.albedo = *albedo
	r.current.albedoRes = size

	grid := mapgen.AlbedoTileGrid
	tilePx := size / grid
	repaint := func(tiles []int, seed int) {
		for _, ti := range tiles {
			tx, ty := ti%grid, ti/grid
			for y := ty * tilePx; y < (ty+1)*tilePx; y++ {
				for x := tx * tilePx; x < (tx+1)*tilePx; x++ {
					off := (y*size + x) * 4
					m.Albedo[off+0] = byte((x*3 + y*5 + seed*17) & 0xff)
					m.Albedo[off+1] = byte((x*11 + y*2 + seed*29) & 0xff)
					m.Albedo[off+2] = byte((x*5 + y*13 + seed*43) & 0xff)
					m.Albedo[off+3] = byte((x*3 + y*7 + seed*59 + 17) & 0xff)
				}
			}
		}
		r.UpdateAlbedoTiles(m, tiles)
	}
	// Two successive updates: corner + non-adjacent tiles first, then an
	// adjacent strip so the rect merge path on deeper levels is exercised.
	repaint([]int{0, 9, 63}, 1)
	repaint([]int{27, 28, 35, 36}, 2)

	// Build the expected levels from the final CPU albedo.
	expected := make([][]byte, 0, albedo.mips-1)
	cur := m.Albedo
	curW, curH := size, size
	for lvl := uint32(1); lvl < albedo.mips; lvl++ {
		dst, nw, nh := buildMipLevel(cur, curW, curH, false)
		expected = append(expected, dst)
		cur, curW, curH = dst, nw, nh
	}
	// Level 0.
	readMip := func(tex *gpu.Texture, mip uint32) []byte {
		w := max(1, size>>mip)
		var got []byte
		var gotErr error
		dev.ReadTexture(tex, gpu.TextureRegion{MipLevel: mip, Width: uint32(w), Height: uint32(w)}, func(rgba []byte, err error) {
			got, gotErr = rgba, err
		})
		if gotErr != nil {
			t.Fatalf("read mip %d: %v", mip, gotErr)
		}
		return got
	}
	if got := readMip(albedo.tex, 0); !bytes.Equal(got, m.Albedo) {
		t.Fatal("incremental mip0 differs from map albedo")
	}
	for lvl := uint32(1); lvl < albedo.mips; lvl++ {
		got := readMip(albedo.tex, lvl)
		want := expected[lvl-1]
		if !bytes.Equal(got, want) {
			bad := 0
			for i := range want {
				if i >= len(got) || got[i] != want[i] {
					bad++
				}
			}
			t.Fatalf("incremental mip %d differs from full mip chain (%d bad bytes, got %d want %d)", lvl, bad, len(got), len(want))
		}
	}
}

func TestStreamedAndIncrementalAlbedo(t *testing.T) {
	t.Run("StreamedAlbedoPromotesToSamePixels", testStreamedAlbedoPromotesToSamePixels)
	t.Run("IncrementalAlbedoTilesMatchFullMipChain", testIncrementalAlbedoTilesMatchFullMipChain)
}
