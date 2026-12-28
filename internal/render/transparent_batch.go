package render

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-game/pkg/render3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// transparentBatchSpec describes one transparent, depth-tested instanced pass
// (precipitation, falling petals/leaves, or ambient life). Its pipeline and
// double-slot instance buffers share the same creation and cleanup contract.
type transparentBatchSpec struct {
	label      string
	errorName  string
	wgsl       string
	layout     gpu.VertexBufferLayout
	bufferSize uint64
}

// setupTransparentBatch compiles the shader, creates its alpha-blended pipeline
// and allocates the [2] instance buffers used by the season/transition slots.
// Partial failures close anything this call created before returning.
func (r *Renderer) setupTransparentBatch(cx *core.Scope, dev *gpu.Device, spec transparentBatchSpec) (*gpu.Pipeline, [2]*gpu.Buffer, error) {
	mod, err := gpu.CompileShader(gpu.ShaderDesc{Label: spec.label, Source: render3d.CameraWGSL + commonWGSL + spec.wgsl})
	if err != nil {
		return nil, [2]*gpu.Buffer{}, fmt.Errorf("%s shader: %w", spec.errorName, err)
	}
	pipe, err := dev.CreatePipeline(cx, gpu.PipelineDesc{
		Label:         spec.label,
		Vertex:        gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment:      gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:       []*gpu.BindGroupLayout{r.camBuf.Layout(), r.sceneLayout},
		VertexBuffers: []gpu.VertexBufferLayout{spec.layout},
		Primitive:     gpu.PrimitiveState{Topology: gpu.TopologyTriangleList, FrontFace: gpu.FrontCCW, CullMode: gpu.CullNone},
		DepthStencil:  &gpu.DepthStencilState{Format: DepthFormat, DepthWrite: false, DepthCompare: gpu.CompareLessEqual},
		Targets:       []gpu.ColorTargetState{{Format: dev.SurfaceFormat(), Blend: gpu.BlendAlpha()}},
		SampleCount:   r.samples,
		Retained:      true,
	})
	if err != nil {
		return nil, [2]*gpu.Buffer{}, fmt.Errorf("%s pipeline: %w", spec.errorName, err)
	}
	var bufs [2]*gpu.Buffer
	for i := range bufs {
		buf, err := dev.CreateBuffer(cx, gpu.BufferDesc{
			Label:    fmt.Sprintf("%s_instances_%d", spec.label, i),
			Size:     spec.bufferSize,
			Usage:    gpu.UsageVertex | gpu.UsageCopyDst,
			Retained: true,
		})
		if err != nil {
			for j := 0; j < i; j++ {
				if bufs[j] != nil {
					_ = bufs[j].Close()
				}
			}
			_ = pipe.Close()
			return nil, [2]*gpu.Buffer{}, fmt.Errorf("%s instance buffer %d: %w", spec.errorName, i, err)
		}
		bufs[i] = buf
	}
	return pipe, bufs, nil
}
