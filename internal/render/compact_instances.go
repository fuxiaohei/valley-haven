package render

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// Phase 7 compact prop instance layout. A prop instance transform is always an
// affine TRS matrix, whose fourth row (0,0,0,1) and column w components are
// fixed; storing only the 12 meaningful affine floats instead of a 16-float
// mat4 cuts each prop instance from 84 to 68 bytes while preserving the exact
// float values the vertex shader multiplies (no sin/cos reconstruction).
//
// Layout (68 bytes, 4-byte stride):
//
//	@location(3) vec4  packed affine columns 0.x,0.y,0.z,1.x
//	@location(4) vec4  packed affine columns 1.y,1.z,2.x,2.y
//	@location(5) vec4  packed affine columns 2.z,3.x,3.y,3.z
//	@location(6) unorm8x4 instance colour
//	@location(7) vec4  instance material/custom
const (
	propInstanceStride       = 68
	propInstanceColorOffset  = 48
	propInstanceCustomOffset = 52
)

func propInstanceLayout() gpu.VertexBufferLayout {
	return gpu.VertexBufferLayout{
		Stride:   propInstanceStride,
		StepMode: gpu.StepInstance,
		Attributes: []gpu.VertexAttribute{
			{Format: gpu.VertexFloat32x4, Offset: 0, Location: 3},
			{Format: gpu.VertexFloat32x4, Offset: 16, Location: 4},
			{Format: gpu.VertexFloat32x4, Offset: 32, Location: 5},
			{Format: gpu.VertexUnorm8x4, Offset: propInstanceColorOffset, Location: 6},
			{Format: gpu.VertexFloat32x4, Offset: propInstanceCustomOffset, Location: 7},
		},
	}
}

func appendPropInstanceRecord(dst []byte, tf math3d.Mat4, col core.Color, mat math3d.Vec4) []byte {
	start := len(dst)
	if cap(dst)-start < propInstanceStride {
		dst = append(dst, make([]byte, propInstanceStride)...)
	} else {
		dst = dst[:start+propInstanceStride]
	}
	rec := dst[start : start+propInstanceStride]
	put := func(off int, v float32) {
		binary.LittleEndian.PutUint32(rec[off:], math.Float32bits(v))
	}
	// Exact affine columns; math3d matrices are column-major: column 0 is
	// tf[0..3], column 1 tf[4..7], column 2 tf[8..11], translation tf[12..15].
	put(0, tf[0])
	put(4, tf[1])
	put(8, tf[2])
	put(12, tf[4])
	put(16, tf[5])
	put(20, tf[6])
	put(24, tf[8])
	put(28, tf[9])
	put(32, tf[10])
	put(36, tf[12])
	put(40, tf[13])
	put(44, tf[14])
	writePropInstanceColor(rec, col)
	put(propInstanceCustomOffset+0, mat.X)
	put(propInstanceCustomOffset+4, mat.Y)
	put(propInstanceCustomOffset+8, mat.Z)
	put(propInstanceCustomOffset+12, mat.W)
	return dst
}

func writePropInstanceColor(rec []byte, col core.Color) {
	c := uint32(col)
	rec[propInstanceColorOffset+0] = byte(c >> 24)
	rec[propInstanceColorOffset+1] = byte(c >> 16)
	rec[propInstanceColorOffset+2] = byte(c >> 8)
	rec[propInstanceColorOffset+3] = byte(c)
}

// appendNaturalInstanceRecord packs one natural-prop instance record in the
// compact 68-byte layout. Kept as the single helper used by caches and tests.
func appendNaturalInstanceRecord(dst []byte, tf math3d.Mat4, col core.Color, mat math3d.Vec4) []byte {
	return appendPropInstanceRecord(dst, tf, col, mat)
}

func packPropInstances(transforms []math3d.Mat4, colors []core.Color, custom []math3d.Vec4) []byte {
	if len(colors) != 0 && len(colors) != len(transforms) {
		colors = nil
	}
	if len(custom) != 0 && len(custom) != len(transforms) {
		custom = nil
	}
	out := make([]byte, 0, len(transforms)*propInstanceStride)
	for i, tf := range transforms {
		var col core.Color = 0xffffffff
		if len(colors) == len(transforms) {
			col = colors[i]
		}
		var mat math3d.Vec4
		if len(custom) == len(transforms) {
			mat = custom[i]
		}
		out = appendPropInstanceRecord(out, tf, col, mat)
	}
	return out
}

// compactInstanceBuffer is the renderer's small persistent prop instance
// vertex buffer. It mirrors render3d.InstanceBuffer's growth/retained
// semantics for the compact 68-byte stride (the library layout is fixed at
// 84B and still used by the shadow-mask caster buffers).
type compactInstanceBuffer struct {
	cx       *core.Scope
	dev      *gpu.Device
	buf      *gpu.Buffer
	capacity int
	count    uint32
	label    string
	retained bool
}

func newCompactInstanceBuffer(cx *core.Scope, dev *gpu.Device, label string, capacity int, retained bool) (*compactInstanceBuffer, error) {
	if dev == nil {
		return nil, gpu.Error{Code: gpu.ErrDeviceLost, Message: "render: nil device"}
	}
	if capacity <= 0 {
		capacity = 256
	}
	buf, err := dev.CreateBuffer(cx, gpu.BufferDesc{
		Label:    label,
		Size:     uint64(capacity) * propInstanceStride,
		Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
		Retained: retained,
	})
	if err != nil {
		return nil, err
	}
	return &compactInstanceBuffer{
		cx: cx, dev: dev, buf: buf, capacity: capacity, label: label, retained: retained,
	}, nil
}

// Write packs and uploads prop instances, accepting the same slices as
// render3d.InstanceBuffer.Write.
func (b *compactInstanceBuffer) Write(transforms []math3d.Mat4, colors []core.Color, custom []math3d.Vec4) error {
	if len(colors) != 0 && len(colors) != len(transforms) {
		return fmt.Errorf("render: %d colors for %d transforms", len(colors), len(transforms))
	}
	if len(custom) != 0 && len(custom) != len(transforms) {
		return fmt.Errorf("render: %d custom values for %d transforms", len(custom), len(transforms))
	}
	return b.UploadBytes(packPropInstances(transforms, colors, custom))
}

func (b *compactInstanceBuffer) UploadBytes(data []byte) error {
	if !b.Valid() {
		return gpu.Error{Code: gpu.ErrDeviceLost, Message: "render: prop instance buffer is not valid"}
	}
	if len(data)%propInstanceStride != 0 {
		return fmt.Errorf("render: prop instance byte length %d is not a multiple of %d", len(data), propInstanceStride)
	}
	n := len(data) / propInstanceStride
	if n > b.capacity {
		newCap := b.capacity * 2
		if newCap < n {
			newCap = n
		}
		next, err := b.dev.CreateBuffer(b.cx, gpu.BufferDesc{
			Label:    b.label,
			Size:     uint64(newCap) * propInstanceStride,
			Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
			Retained: b.retained,
		})
		if err != nil {
			return err
		}
		_ = b.buf.Close()
		b.buf = next
		b.capacity = newCap
	}
	if n > 0 {
		b.dev.WriteBuffer(b.buf, 0, data)
	}
	b.count = uint32(n)
	return nil
}

func (b *compactInstanceBuffer) Valid() bool {
	return b != nil && b.buf != nil && b.buf.Valid()
}

func (b *compactInstanceBuffer) Buffer() *gpu.Buffer {
	if b == nil {
		return nil
	}
	return b.buf
}

func (b *compactInstanceBuffer) Close() error {
	if b == nil || b.buf == nil {
		return nil
	}
	b.count = 0
	return b.buf.Close()
}
