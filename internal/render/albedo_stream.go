package render

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"sync"

	"github.com/nsgo-dev/nsgo/gpu"
	"valleyhaven/internal/mapgen"
)

// albedoResource owns the terrain albedo texture and its bind group. The base
// texture is created directly on the GPU so streamed tiles can be written with
// WriteTextureRegion before the map is committed.
type albedoResource struct {
	tex    *gpu.Texture
	bg     *gpu.BindGroup
	width  int
	height int
	mips   uint32
	// mipPixels caches CPU mip levels 1..mips-1 so incremental tile repaints
	// can patch only the affected texels of every level instead of rebuilding
	// the whole 3072² mip chain. Level 0 is always map.Albedo.
	mipPixels [][]byte
}

func (a *albedoResource) close() {
	if a == nil {
		return
	}
	if a.tex != nil {
		_ = a.tex.Close()
		a.tex = nil
	}
	a.bg = nil
	a.mipPixels = nil
}

func (a *albedoResource) valid() bool {
	return a != nil && a.tex != nil && a.tex.Valid() && a.bg != nil
}

// albedoStream accumulates tiles of the next map's albedo texture while the
// CPU generator is still running.
type albedoStream struct {
	token  uint64
	size   int
	tilePx int
	tex    *gpu.Texture
	mips   uint32
	mask   uint64
}

func (s *albedoStream) close() {
	if s != nil && s.tex != nil {
		_ = s.tex.Close()
		s.tex = nil
	}
}

var allTilesMask = func() uint64 {
	n := mapgen.AlbedoTileGrid * mapgen.AlbedoTileGrid
	if n >= 64 {
		return ^uint64(0)
	}
	return (uint64(1) << n) - 1
}()

func (r *Renderer) newRawAlbedoTexture(dev *gpu.Device, size int, label string) (*gpu.Texture, uint32, error) {
	if dev == nil || size <= 0 {
		return nil, 0, fmt.Errorf("invalid albedo texture size %d", size)
	}
	mips := gpu.MaxMipLevels(uint32(size), uint32(size))
	tex, err := dev.CreateTexture(r.cx, gpu.TextureDesc{
		Label:     label,
		Dimension: gpu.Dim2D,
		Width:     uint32(size),
		Height:    uint32(size),
		MipLevels: mips,
		Format:    gpu.FormatRGBA8UnormSRGB,
		Usage:     gpu.TextureSampled | gpu.TextureCopyDst,
		// Temporary/streamed textures are not retained in the device shadow:
		// the CPU map keeps the pixels and re-uploads after device loss.
		Retained: false,
	})
	if err != nil {
		return nil, 0, err
	}
	return tex, mips, nil
}

func (r *Renderer) bindAlbedoTexture(dev *gpu.Device, tex *gpu.Texture) (*gpu.BindGroup, error) {
	if dev == nil || tex == nil {
		return nil, fmt.Errorf("invalid albedo texture")
	}
	return dev.CreateBindGroupDesc(r.cx, gpu.BindGroupDesc{
		Label:  "valley.albedo_bind",
		Layout: r.texLayout,
		Entries: []gpu.BindGroupEntry{
			{Binding: 0, Texture: tex},
			{Binding: 1, Sampler: r.sampler.Sampler()},
		},
	})
}

var (
	mipLUTOnce      sync.Once
	srgbToLinearLUT [256]float64
	linearToSRGBLUT [4097]byte
)

func initMipLUTs() {
	mipLUTOnce.Do(func() {
		for i := 0; i < 256; i++ {
			c := float64(i) / 255
			if c <= 0.04045 {
				srgbToLinearLUT[i] = c / 12.92
			} else {
				srgbToLinearLUT[i] = math.Pow((c+0.055)/1.055, 2.4)
			}
		}
		for i := 0; i <= 4096; i++ {
			v := float64(i) / 4096
			var s float64
			if v <= 0.0031308 {
				s = 12.92 * v
			} else {
				s = 1.055*math.Pow(v, 1/2.4) - 0.055
			}
			linearToSRGBLUT[i] = byte(math.Round(math.Max(0, math.Min(1, s)) * 255))
		}
	})
}

func linearToSRGBByteFast(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return linearToSRGBLUT[int(v*4096+0.5)]
}

// albedoRect is a half-open pixel rectangle [X0,X1) × [Y0,Y1) in one mip
// level. Phase 6 incremental tile uploads carry a small dirty-rect list down
// the mip chain so only texels under the changed tiles are recomputed/uploaded.
type albedoRect struct {
	x0, y0, x1, y1 int
}

func mergeAlbedoRects(rects []albedoRect) []albedoRect {
	if len(rects) <= 1 {
		return rects
	}
	out := make([]albedoRect, 0, len(rects))
	for _, r := range rects {
		if r.x1 <= r.x0 || r.y1 <= r.y0 {
			continue
		}
		merged := false
		for i := range out {
			a := &out[i]
			if r.x0 > a.x1 || r.x1 < a.x0 || r.y0 > a.y1 || r.y1 < a.y0 {
				continue
			}
			if r.x0 < a.x0 {
				a.x0 = r.x0
			}
			if r.y0 < a.y0 {
				a.y0 = r.y0
			}
			if r.x1 > a.x1 {
				a.x1 = r.x1
			}
			if r.y1 > a.y1 {
				a.y1 = r.y1
			}
			merged = true
			break
		}
		if !merged {
			out = append(out, r)
		}
	}
	return out
}

// downsampleEven2xRect writes the same sRGB-space 2×2 box filter used by the
// full mip builder for output pixels in [x0,x1) × [y0,y1).
func downsampleEven2xRect(cur []byte, curW int, dst []byte, dstW, x0, y0, x1, y1 int) {
	srcRow := curW * 4
	dstRow := dstW * 4
	for dy := y0; dy < y1; dy++ {
		sy0 := dy * 2 * srcRow
		sy1 := sy0 + srcRow
		dOff := dy * dstRow
		for dx := x0; dx < x1; dx++ {
			sx := dx * 8
			i00 := sy0 + sx
			i10 := i00 + 4
			i01 := sy1 + sx
			i11 := i01 + 4
			out := dOff + dx*4
			for ch := 0; ch < 3; ch++ {
				avg := (srgbToLinearLUT[cur[i00+ch]] + srgbToLinearLUT[cur[i10+ch]] +
					srgbToLinearLUT[cur[i01+ch]] + srgbToLinearLUT[cur[i11+ch]]) * 0.25
				dst[out+ch] = linearToSRGBByteFast(avg)
			}
			sumA := int(cur[i00+3]) + int(cur[i10+3]) + int(cur[i01+3]) + int(cur[i11+3])
			dst[out+3] = byte((sumA + 2) >> 2)
		}
	}
}

// downsampleOddMirror writes the area-weighted box filter used by small odd
// mip levels (e.g. 3×3 -> 1×1), matching writeMipChain exactly.
func downsampleOddMirror(cur []byte, curW, curH, nextW, nextH int, dst []byte) {
	scaleX := float64(curW) / float64(nextW)
	scaleY := float64(curH) / float64(nextH)
	for dy := 0; dy < nextH; dy++ {
		sy0 := float64(dy) * scaleY
		sy1 := float64(dy+1) * scaleY
		iy0 := int(math.Floor(sy0))
		iy1 := min(curH-1, int(math.Ceil(sy1))-1)
		for dx := 0; dx < nextW; dx++ {
			sx0 := float64(dx) * scaleX
			sx1 := float64(dx+1) * scaleX
			ix0 := int(math.Floor(sx0))
			ix1 := min(curW-1, int(math.Ceil(sx1))-1)
			var sum [4]float64
			var sumW float64
			for sy := iy0; sy <= iy1; sy++ {
				wy := math.Min(float64(sy+1), sy1) - math.Max(float64(sy), sy0)
				for sx := ix0; sx <= ix1; sx++ {
					wx := math.Min(float64(sx+1), sx1) - math.Max(float64(sx), sx0)
					w := wx * wy
					off := (sy*curW + sx) * 4
					sum[0] += srgbToLinearLUT[cur[off]] * w
					sum[1] += srgbToLinearLUT[cur[off+1]] * w
					sum[2] += srgbToLinearLUT[cur[off+2]] * w
					sum[3] += float64(cur[off+3]) * w
					sumW += w
				}
			}
			out := (dy*nextW + dx) * 4
			if sumW > 0 {
				inv := 1 / sumW
				dst[out] = linearToSRGBByteFast(sum[0] * inv)
				dst[out+1] = linearToSRGBByteFast(sum[1] * inv)
				dst[out+2] = linearToSRGBByteFast(sum[2] * inv)
				dst[out+3] = byte(math.Round(sum[3] * inv))
			}
		}
	}
}

// buildMipLevel builds one level from cur (parallel row workers for the common
// exact 2× downscale). The returned buffer is also retained as albedoResource
// mip cache data.
func buildMipLevel(cur []byte, curW, curH int, parallel bool) ([]byte, int, int) {
	nextW := max(1, curW>>1)
	nextH := max(1, curH>>1)
	dst := make([]byte, nextW*nextH*4)
	if curW == nextW*2 && curH == nextH*2 {
		if !parallel {
			downsampleEven2xRect(cur, curW, dst, nextW, 0, 0, nextW, nextH)
			return dst, nextW, nextH
		}
		workers := runtime.NumCPU()
		if workers > 16 {
			workers = 16
		}
		if workers < 1 {
			workers = 1
		}
		var wg sync.WaitGroup
		for worker := 0; worker < workers; worker++ {
			y0 := worker * nextH / workers
			y1 := (worker + 1) * nextH / workers
			if y0 >= y1 {
				continue
			}
			wg.Add(1)
			go func(y0, y1 int) {
				defer wg.Done()
				downsampleEven2xRect(cur, curW, dst, nextW, 0, y0, nextW, y1)
			}(y0, y1)
		}
		wg.Wait()
		return dst, nextW, nextH
	}
	downsampleOddMirror(cur, curW, curH, nextW, nextH, dst)
	return dst, nextW, nextH
}

// writeMipChain uploads mip levels 1..N built from a tight RGBA8 base image
// and returns the retained CPU level buffers (index 0 = level 1). Level 0 must
// already be in tex (or set includeBase to upload it too).
func writeMipChain(dev *gpu.Device, tex *gpu.Texture, pixels []byte, size int, mips uint32, includeBase bool) [][]byte {
	initMipLUTs()
	if includeBase {
		dev.WriteTextureMip(tex, 0, 0, pixels[:size*size*4], uint32(size*4))
	}
	if mips <= 1 {
		return nil
	}
	levels := make([][]byte, 0, mips-1)
	cur := pixels
	curW, curH := size, size
	for lvl := uint32(1); lvl < mips; lvl++ {
		dst, nextW, nextH := buildMipLevel(cur, curW, curH, true)
		dev.WriteTextureMip(tex, lvl, 0, dst, uint32(nextW*4))
		levels = append(levels, dst)
		cur, curW, curH = dst, nextW, nextH
	}
	return levels
}

// createFullAlbedo uploads a complete albedo image (base level + mips).
func (r *Renderer) createFullAlbedo(dev *gpu.Device, pixels []byte, size int) (*albedoResource, error) {
	tex, mips, err := r.newRawAlbedoTexture(dev, size, "valley.albedo")
	if err != nil {
		return nil, err
	}
	levels := writeMipChain(dev, tex, pixels, size, mips, true)
	bg, err := r.bindAlbedoTexture(dev, tex)
	if err != nil {
		_ = tex.Close()
		return nil, err
	}
	return &albedoResource{tex: tex, bg: bg, width: size, height: size, mips: mips, mipPixels: levels}, nil
}

// uploadAlbedoRect uploads one tight dirty rect from a full level buffer.
func uploadAlbedoRect(dev *gpu.Device, tex *gpu.Texture, level uint32, pixels []byte, levelW int, r albedoRect) {
	if r.x1 <= r.x0 || r.y1 <= r.y0 {
		return
	}
	dev.WriteTextureRegion(gpu.TextureWrite{
		Texture:  tex,
		MipLevel: level,
		OriginX:  uint32(r.x0),
		OriginY:  uint32(r.y0),
		Width:    uint32(r.x1 - r.x0),
		Height:   uint32(r.y1 - r.y0),
	}, pixels, gpu.DataLayout{
		Offset:       uint64((r.y0*levelW + r.x0) * 4),
		BytesPerRow:  uint32(levelW * 4),
		RowsPerImage: uint32(r.y1 - r.y0),
	})
}

// mapRectsEven2x maps dirty source rects to the 2× downscaled destination
// rects whose 2×2 footprints intersect them, clipped to [0,nextW)×[0,nextH).
func mapRectsEven2x(rects []albedoRect, nextW, nextH int) []albedoRect {
	out := make([]albedoRect, 0, len(rects))
	for _, r := range rects {
		d := albedoRect{
			x0: r.x0 / 2,
			y0: r.y0 / 2,
			x1: (r.x1 + 1) / 2,
			y1: (r.y1 + 1) / 2,
		}
		d.x0 = max(0, min(nextW, d.x0))
		d.x1 = max(0, min(nextW, d.x1))
		d.y0 = max(0, min(nextH, d.y0))
		d.y1 = max(0, min(nextH, d.y1))
		if d.x1 > d.x0 && d.y1 > d.y0 {
			out = append(out, d)
		}
	}
	return mergeAlbedoRects(out)
}

// updateAlbedoTilesIncremental patches the cached mip levels for the changed
// tiles. Returns false when the cache is unavailable/invalid so the caller
// falls back to a full mip-chain rebuild.
func (r *Renderer) updateAlbedoTilesIncremental(m *mapgen.Map, tiles []int, size, grid int) bool {
	res := &r.current
	albedo := &res.albedo
	mips := albedo.mips
	if len(albedo.mipPixels) != int(mips)-1 {
		return false
	}
	initMipLUTs()
	tilePx := size / grid
	var rects []albedoRect
	for _, ti := range tiles {
		if ti < 0 || ti >= grid*grid {
			continue
		}
		tx, ty := ti%grid, ti/grid
		rect := albedoRect{x0: tx * tilePx, y0: ty * tilePx, x1: (tx + 1) * tilePx, y1: (ty + 1) * tilePx}
		duplicate := false
		for _, existing := range rects {
			if existing == rect {
				duplicate = true
				break
			}
		}
		if !duplicate {
			rects = append(rects, rect)
		}
	}
	if len(rects) == 0 {
		return true
	}
	rects = mergeAlbedoRects(rects)
	tex := albedo.tex
	for _, rect := range rects {
		uploadAlbedoRect(r.dev, tex, 0, m.Albedo, size, rect)
	}
	cur := m.Albedo
	curW, curH := size, size
	srcRects := rects
	for lvl := uint32(1); lvl < mips; lvl++ {
		nextW := max(1, curW>>1)
		nextH := max(1, curH>>1)
		cache := albedo.mipPixels[lvl-1]
		expected := nextW * nextH * 4
		if len(cache) != expected {
			return false
		}
		if curW == nextW*2 && curH == nextH*2 {
			dstRects := mapRectsEven2x(srcRects, nextW, nextH)
			for _, rect := range dstRects {
				downsampleEven2xRect(cur, curW, cache, nextW, rect.x0, rect.y0, rect.x1, rect.y1)
			}
			for _, rect := range dstRects {
				uploadAlbedoRect(r.dev, tex, lvl, cache, nextW, rect)
			}
			srcRects = dstRects
		} else {
			// Small odd levels are tiny; rebuild/upload them whole from the
			// cached previous level.
			dst := make([]byte, expected)
			downsampleOddMirror(cur, curW, curH, nextW, nextH, dst)
			albedo.mipPixels[lvl-1] = dst
			cache = dst
			r.dev.WriteTextureMip(tex, lvl, 0, cache, uint32(nextW*4))
			srcRects = []albedoRect{{x0: 0, y0: 0, x1: nextW, y1: nextH}}
		}
		cur, curW, curH = cache, nextW, nextH
	}
	return true
}

// UpdateAlbedoTiles uploads changed tile rectangles from m.Albedo into the
// currently bound albedo texture's mip 0 and patches only the affected texels
// of the retained mip levels. Used by incremental farm/road/cottage placement
// so painting ground never rebuilds the map, props or the full mip chain.
func (r *Renderer) UpdateAlbedoTiles(m *mapgen.Map, tiles []int) {
	if r == nil || !r.ready || r.dev == nil || m == nil || !r.current.albedo.valid() {
		return
	}
	size := m.AlbedoResolution()
	if size <= 0 || len(m.Albedo) != size*size*4 || r.current.albedo.width != size {
		return
	}
	tex := r.current.albedo.tex
	mips := r.current.albedo.mips
	grid := mapgen.AlbedoTileGrid
	if size%grid == 0 && r.updateAlbedoTilesIncremental(m, tiles, size, grid) {
		return
	}
	r.current.albedo.mipPixels = writeMipChain(r.dev, tex, m.Albedo, size, mips, true)
}

// SubmitAlbedoTile receives one streamed tile from the background generator.
// It is called on the main/render thread. Tiles for a new token replace any
// older pending stream.
func (r *Renderer) SubmitAlbedoTile(token uint64, u mapgen.AlbedoTileUpdate) {
	if r == nil || !r.ready || r.dev == nil || u.Resolution <= 0 || u.Size <= 0 || len(u.Pixels) != u.Size*u.Size*4 {
		return
	}
	grid := mapgen.AlbedoTileGrid
	tilePx := u.Resolution / grid
	if tilePx <= 0 || u.Size != tilePx || u.Index < 0 || u.Index >= grid*grid {
		return
	}
	if r.stream == nil || r.stream.token != token || r.stream.size != u.Resolution {
		r.discardAlbedoStream()
		tex, mips, err := r.newRawAlbedoTexture(r.dev, u.Resolution, "valley.albedo_stream")
		if err != nil {
			r.lastErr = err
			return
		}
		r.stream = &albedoStream{token: token, size: u.Resolution, tilePx: tilePx, tex: tex, mips: mips}
	}
	tx := u.Index % grid
	ty := u.Index / grid
	r.dev.WriteTextureRegion(gpu.TextureWrite{
		Texture:  r.stream.tex,
		MipLevel: 0,
		OriginX:  uint32(tx * tilePx),
		OriginY:  uint32(ty * tilePx),
		Width:    uint32(tilePx),
		Height:   uint32(tilePx),
	}, u.Pixels, gpu.DataLayout{
		BytesPerRow:  uint32(tilePx * 4),
		RowsPerImage: uint32(tilePx),
	})
	r.stream.mask |= uint64(1) << uint(u.Index)
}

// CommitAlbedoStream marks which token's completed texture should be used for
// the next uploaded map.
func (r *Renderer) CommitAlbedoStream(token uint64) {
	if r != nil {
		r.commitStreamToken = token
	}
}

// DiscardAlbedoStream drops any pending streamed albedo texture.
func (r *Renderer) DiscardAlbedoStream() {
	if r != nil {
		r.discardAlbedoStream()
	}
}

func (r *Renderer) discardAlbedoStream() {
	if r.stream != nil {
		r.stream.close()
		r.stream = nil
	}
	r.commitStreamToken = 0
}

// promoteStream turns a fully populated stream texture into the renderer's
// albedoResource, uploading only mip levels 1..N (base level is already there).
func (r *Renderer) promoteStream(dev *gpu.Device, m *mapgen.Map) (*albedoResource, bool) {
	s := r.stream
	if s == nil || s.token != r.commitStreamToken || s.size != m.AlbedoResolution() || s.mask != allTilesMask {
		return nil, false
	}
	levels := writeMipChain(dev, s.tex, m.Albedo, s.size, s.mips, false)
	bg, err := r.bindAlbedoTexture(dev, s.tex)
	if err != nil {
		r.lastErr = err
		r.discardAlbedoStream()
		return nil, false
	}
	res := &albedoResource{tex: s.tex, bg: bg, width: s.size, height: s.size, mips: s.mips, mipPixels: levels}
	s.tex = nil
	r.stream = nil
	r.commitStreamToken = 0
	log.Printf("albedo stream promoted: %dpx", res.width)
	return res, true
}
