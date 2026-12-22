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

// writeMipChain uploads mip levels 1..N built from a tight RGBA8 base image.
// Level 0 must already be in tex (or set includeBase to upload it too).
func writeMipChain(dev *gpu.Device, tex *gpu.Texture, pixels []byte, size int, mips uint32, includeBase bool) {
	initMipLUTs()
	if includeBase {
		dev.WriteTextureMip(tex, 0, 0, pixels[:size*size*4], uint32(size*4))
	}
	if mips <= 1 {
		return
	}
	workers := runtime.NumCPU()
	if workers > 16 {
		workers = 16
	}
	if workers < 1 {
		workers = 1
	}
	cur := pixels
	curW, curH := size, size
	for lvl := uint32(1); lvl < mips; lvl++ {
		nextW := max(1, curW>>1)
		nextH := max(1, curH>>1)
		dst := make([]byte, nextW*nextH*4)
		if curW == nextW*2 && curH == nextH*2 {
			var wg sync.WaitGroup
			for worker := 0; worker < workers; worker++ {
				wg.Add(1)
				go func(worker int) {
					defer wg.Done()
					srcRow := curW * 4
					dstRow := nextW * 4
					for dy := worker; dy < nextH; dy += workers {
						sy0 := dy * 2 * srcRow
						sy1 := sy0 + srcRow
						dOff := dy * dstRow
						for dx := 0; dx < nextW; dx++ {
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
				}(worker)
			}
			wg.Wait()
		} else {
			// Small odd levels (e.g. 3x3 -> 1x1): area-weighted box filter.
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
		dev.WriteTextureMip(tex, lvl, 0, dst, uint32(nextW*4))
		cur, curW, curH = dst, nextW, nextH
	}
}

// createFullAlbedo uploads a complete albedo image (base level + mips).
func (r *Renderer) createFullAlbedo(dev *gpu.Device, pixels []byte, size int) (*albedoResource, error) {
	tex, mips, err := r.newRawAlbedoTexture(dev, size, "valley.albedo")
	if err != nil {
		return nil, err
	}
	writeMipChain(dev, tex, pixels, size, mips, true)
	bg, err := r.bindAlbedoTexture(dev, tex)
	if err != nil {
		_ = tex.Close()
		return nil, err
	}
	return &albedoResource{tex: tex, bg: bg, width: size, height: size, mips: mips}, nil
}

// UpdateAlbedoTiles uploads changed tile rectangles from m.Albedo into the
// currently bound albedo texture's mip 0 and rebuilds the mip chain. Used by
// incremental farm placement so painting a field never rebuilds the map or
// invalidates terrain/prop resources.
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
	if size%grid != 0 {
		writeMipChain(r.dev, tex, m.Albedo, size, mips, true)
		return
	}
	tilePx := size / grid
	for _, ti := range tiles {
		if ti < 0 || ti >= grid*grid {
			continue
		}
		tx, ty := ti%grid, ti/grid
		pix := make([]byte, tilePx*tilePx*4)
		for row := 0; row < tilePx; row++ {
			src := ((ty*tilePx+row)*size + tx*tilePx) * 4
			copy(pix[row*tilePx*4:(row+1)*tilePx*4], m.Albedo[src:src+tilePx*4])
		}
		r.dev.WriteTextureRegion(gpu.TextureWrite{
			Texture:  tex,
			MipLevel: 0,
			OriginX:  uint32(tx * tilePx),
			OriginY:  uint32(ty * tilePx),
			Width:    uint32(tilePx),
			Height:   uint32(tilePx),
		}, pix, gpu.DataLayout{
			BytesPerRow:  uint32(tilePx * 4),
			RowsPerImage: uint32(tilePx),
		})
	}
	if mips > 1 {
		writeMipChain(r.dev, tex, m.Albedo, size, mips, false)
	}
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
	writeMipChain(dev, s.tex, m.Albedo, s.size, s.mips, false)
	bg, err := r.bindAlbedoTexture(dev, s.tex)
	if err != nil {
		r.lastErr = err
		r.discardAlbedoStream()
		return nil, false
	}
	res := &albedoResource{tex: s.tex, bg: bg, width: s.size, height: s.size, mips: s.mips}
	s.tex = nil
	r.stream = nil
	r.commitStreamToken = 0
	log.Printf("albedo stream promoted: %dpx", res.width)
	return res, true
}
