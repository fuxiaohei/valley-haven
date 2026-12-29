package render

import "testing"

func TestPreviewPerfCountersCountPartsAndSlots(t *testing.T) {
	r := &Renderer{}
	r.previewBatches = make([]*customProp, 3)
	r.previewActors = []previewActorGPU{{
		parts:       make([]previewPartGPU, 2),
		attachments: make([]previewAttachmentGPU, 1),
	}}
	r.previewStates = []previewStateGPU{{
		parts: make([]previewPartGPU, 3),
		actor: &previewActorGPU{
			parts:       make([]previewPartGPU, 4),
			attachments: make([]previewAttachmentGPU, 1),
		},
	}}
	r.previewBuildings = []previewBuildingGPU{{parts: make([]previewPartGPU, 5)}}

	// 2 actor parts + 1 attachment + 3 state parts + 4 embedded actor parts
	// + 1 embedded attachment + 5 building stage parts.
	if got, want := previewDynamicInstances(r), 16; got != want {
		t.Fatalf("dynamic instances = %d, want %d", got, want)
	}
	// Three static batches plus the same part/attachment count.
	if got, want := previewUploadSlots(r), int64(19); got != want {
		t.Fatalf("upload slots = %d, want %d", got, want)
	}

	r.recordPreviewDynamic(7)
	r.recordPreviewDynamic(4)
	r.recordPreviewDynamic(11)
	if got := r.perf.previewDynamicPeak.Load(); got != 11 {
		t.Fatalf("dynamic peak = %d, want 11 (records must not regress)", got)
	}
}

func TestClosePreviewClearsUploadedSlots(t *testing.T) {
	r := &Renderer{}
	r.previewBatches = make([]*customProp, 2)
	r.perf.previewSlots.Store(9)
	r.closePreview()
	if got := r.perf.previewSlots.Load(); got != 0 {
		t.Fatalf("preview slots after close = %d, want 0", got)
	}
	if got := previewUploadSlots(r); got != 0 {
		t.Fatalf("live preview slots after close = %d, want 0", got)
	}
}
