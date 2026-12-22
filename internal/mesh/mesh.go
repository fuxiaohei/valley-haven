// Package mesh provides Valleyhaven's shared CPU mesh primitives: vertex
// layout, packing, linear color conversion and deterministic jitter helpers
// used by both natural props and player-built structure meshes.
package mesh

import (
	"encoding/binary"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// PropVertexLayout is the vertex layout for procedural low-poly props:
// location 0 position, 1 normal, 2 linear RGBA color whose alpha is the
// instance-tint weight (or a material tag / thatch coordinate in untinted
// yard batches).
func PropVertexLayout() gpu.VertexBufferLayout {
	return gpu.VertexBufferLayout{
		Stride:   40,
		StepMode: gpu.StepVertex,
		Attributes: []gpu.VertexAttribute{
			{Format: gpu.VertexFloat32x3, Offset: 0, Location: 0},
			{Format: gpu.VertexFloat32x3, Offset: 12, Location: 1},
			{Format: gpu.VertexFloat32x4, Offset: 24, Location: 2},
		},
	}
}

// PropVertex is one vertex of a procedural prop mesh. Color is linear RGBA.
type PropVertex struct {
	Pos    math3d.Vec3
	Normal math3d.Vec3
	Color  math3d.Vec4
}

// PropMesh is a CPU-side indexed prop mesh plus its packed GPU bytes.
type PropMesh struct {
	Vertices []PropVertex
	Indices  []uint32
}

func (m *PropMesh) Pack() (vertexBytes, indexBytes []byte) {
	vertexBytes = make([]byte, len(m.Vertices)*40)
	for i, v := range m.Vertices {
		b := vertexBytes[i*40:]
		putF32(b, 0, v.Pos.X)
		putF32(b, 4, v.Pos.Y)
		putF32(b, 8, v.Pos.Z)
		putF32(b, 12, v.Normal.X)
		putF32(b, 16, v.Normal.Y)
		putF32(b, 20, v.Normal.Z)
		putF32(b, 24, v.Color.X)
		putF32(b, 28, v.Color.Y)
		putF32(b, 32, v.Color.Z)
		putF32(b, 36, v.Color.W)
	}
	indexBytes = make([]byte, len(m.Indices)*4)
	for i, idx := range m.Indices {
		binary.LittleEndian.PutUint32(indexBytes[i*4:], idx)
	}
	return vertexBytes, indexBytes
}

func putF32(b []byte, off int, v float32) {
	binary.LittleEndian.PutUint32(b[off:], math.Float32bits(v))
}

func linearChannel(c float32) float32 {
	c = Clamp01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return float32(math.Pow(float64((c+0.055)/1.055), 2.4))
}

// SRGBLinear converts an sRGB color to linear light.
func SRGBLinear(c [3]float32) math3d.Vec3 {
	return math3d.Vec3{X: linearChannel(c[0]), Y: linearChannel(c[1]), Z: linearChannel(c[2])}
}

// HexLinear converts an sRGB hex color to linear light.
func HexLinear(hex uint32) math3d.Vec3 {
	return SRGBLinear([3]float32{
		float32((hex>>16)&0xff) / 255,
		float32((hex>>8)&0xff) / 255,
		float32(hex&0xff) / 255,
	})
}

// LinearInstanceColor packs a linear RGB color into core.Color bytes so the
// shader receives linear values (the instance color attribute is UNORM8).
func LinearInstanceColor(c [3]float32) core.Color {
	lin := SRGBLinear(c)
	r := uint32(Clamp01(lin.X)*255 + 0.5)
	g := uint32(Clamp01(lin.Y)*255 + 0.5)
	b := uint32(Clamp01(lin.Z)*255 + 0.5)
	return core.Color(r<<24 | g<<16 | b<<8 | 0xff)
}

// Hash is a cheap deterministic 0..1 hash for mesh jitter.
func Hash(x uint64) float32 {
	z := x + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z ^= z >> 31
	return float32(z>>40) / float32(1<<24)
}

// Rand is a deterministic SplitMix64 generator for mesh variation.
type Rand struct{ State uint64 }

func (r *Rand) Next() uint64 {
	r.State += 0x9e3779b97f4a7c15
	z := r.State
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// Range returns a deterministic value in [lo, hi).
func (r *Rand) Range(lo, hi float32) float32 {
	f := float32(r.Next()>>40) / float32(1<<24)
	return lo + (hi-lo)*f
}

// Abs32 returns |v|.
func Abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// Clamp01 clamps v to [0, 1].
func Clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
