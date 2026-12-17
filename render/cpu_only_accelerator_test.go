package render

import (
	"sync/atomic"
	"testing"
)

// maskCallAccelerator counts MaskAware uploads so a CPU-only context can be
// proven not to touch the accelerator (which would lazily open a GPU device).
type maskCallAccelerator struct {
	mockAccelerator
	setCalls   atomic.Int64
	clearCalls atomic.Int64
}

func (a *maskCallAccelerator) SetMaskTexture(_ []byte, _, _ int) {
	a.setCalls.Add(1)
}

func (a *maskCallAccelerator) ClearMaskTexture() {
	a.clearCalls.Add(1)
}

// TestCPUOnlyContextSkipsAcceleratorMaskUpload pins the CPU-only gate: a
// context forced onto the software rasterizer must not upload masks to the
// GPU accelerator. Without the gate, SetMask/syncGPUMaskTexture reached the
// registered accelerator and lazily created a standalone Vulkan device
// (loading the whole ICD stack) even though every draw was CPU.
func TestCPUOnlyContextSkipsAcceleratorMaskUpload(t *testing.T) {
	resetAccelerator(t)
	accel := &maskCallAccelerator{mockAccelerator: mockAccelerator{name: "mask-counter"}}
	if err := RegisterAccelerator(accel); err != nil {
		t.Fatalf("RegisterAccelerator: %v", err)
	}
	t.Cleanup(func() { CloseAccelerator() })

	dc := NewContext(32, 32, WithCPUOnly())
	defer dc.Close()

	mask := NewMask(8, 8)
	for i := range mask.Data() {
		mask.Data()[i] = 255
	}
	dc.SetMask(mask)
	dc.InvertMask()
	dc.ClearMask()

	if got := accel.setCalls.Load(); got != 0 {
		t.Fatalf("CPU-only SetMask uploaded %d mask textures to the accelerator; want 0", got)
	}
	if got := accel.clearCalls.Load(); got != 0 {
		t.Fatalf("CPU-only mask ops called ClearMaskTexture %d times; want 0", got)
	}
	if dc.gpuPathAvailable() {
		t.Fatal("gpuPathAvailable() must be false for a CPU-only context")
	}
}

// TestGPUContextStillUploadsMask guards the flip side: a GPU context keeps
// using the accelerator mask path (the CPU-only gate must not silence it).
func TestGPUContextStillUploadsMask(t *testing.T) {
	resetAccelerator(t)
	accel := &maskCallAccelerator{mockAccelerator: mockAccelerator{name: "mask-counter"}}
	if err := RegisterAccelerator(accel); err != nil {
		t.Fatalf("RegisterAccelerator: %v", err)
	}
	t.Cleanup(func() { CloseAccelerator() })

	dc := NewContext(32, 32)
	defer dc.Close()

	mask := NewMask(8, 8)
	for i := range mask.Data() {
		mask.Data()[i] = 255
	}
	dc.SetMask(mask)
	if got := accel.setCalls.Load(); got == 0 {
		t.Fatal("GPU context SetMask did not upload to the accelerator")
	}
	dc.ClearMask()
	if got := accel.clearCalls.Load(); got == 0 {
		t.Fatal("GPU context ClearMask did not clear the accelerator mask")
	}
}
