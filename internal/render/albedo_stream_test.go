package render

import (
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

// TestStreamedAlbedoPromotesToSamePixels streams every tile of a small albedo
// into a pending GPU texture, promotes it, then reads back mip 0 and mip 1 to
// verify the GPU texture matches the CPU pixels exactly.
func TestStreamedAlbedoPromotesToSamePixels(t *testing.T) {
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
