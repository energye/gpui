//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package render

import (
	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/render/text"
)

// Named optional capability interfaces probed on the GPU accelerator, the
// per-context GPU ops value, or a surface. Every optional type assertion in
// this package goes through one of these names (or a hal.* optional interface)
// so the capability checklist lives in one place; a new backend can be audited
// against this file plus the gpuContextOps interface and the hal optional
// interfaces (MaxStagingBufferSizer, CrossThreadTextureWriter, PixelPresenter,
// PixelWriter, PixelReader, PersistentBackBuffer).

// SurfaceResourcePurger is an optional accelerator capability: frees
// surface-bound GPU memory (session depth/MSAA, offscreen pools, texture pool)
// without abandoning the device. Probed on GPUAccelerator.
type SurfaceResourcePurger interface {
	PurgeSurfaceResources()
}

// DeviceProviderAbandoner is an optional accelerator capability: drops GPU
// objects without installing a replacement (Skia abandonContext analog).
// Probed on GPUAccelerator.
type DeviceProviderAbandoner interface {
	AbandonDeviceProvider()
}

// PendingCounter reports how many GPU draw commands are queued and not yet
// flushed. Probed on gpuContextOps.
type PendingCounter interface {
	PendingCount() int
}

// SampleCountPreferrer requests a 1x (no-MSAA) session on the base GPU
// context (used by SetEffectSurface). Probed on gpuContextOps.
type SampleCountPreferrer interface {
	SetPreferSampleCount1(enabled bool)
}

// PendingAdvancedReporter reports whether the queue holds advanced-blend
// (destination-sampling) draws. Probed on gpuContextOps.
type PendingAdvancedReporter interface {
	HasPendingAdvanced() bool
}

// PendingAdvancedViewReporter reports whether the queue holds advanced-blend
// draws targeting one specific view. Probed on gpuContextOps.
type PendingAdvancedViewReporter interface {
	HasPendingAdvancedFor(view gpucontext.TextureView) bool
}

// PendingDiscarder drops queued GPU draw commands without encoding or
// presenting them. Probed on gpuContextOps.
type PendingDiscarder interface {
	DiscardPending()
}

// DeviceReadyReporter reports whether the GPU session's device is usable.
// Probed on gpuContextOps; absence means ready (third-party impls keep old
// behavior).
type DeviceReadyReporter interface {
	IsDeviceReady() bool
}

// DeviceExposer exposes the session's hal.Device for same-device checks
// (e.g. video slot texture ownership). Probed on gpuContextOps.
type DeviceExposer interface {
	Device() hal.Device
}

// LinearFixedFunctionReporter reports how many paints fell back to
// fixed-function sRGB blending on a linear target. Probed on gpuContextOps.
type LinearFixedFunctionReporter interface {
	LinearFixedFunctionFallbacks() int64
}

// OffscreenFormatFallbackReporter reports how many offscreen format requests
// fell back to the 8-bit target. Probed on gpuContextOps.
type OffscreenFormatFallbackReporter interface {
	OffscreenFormatFallbacks() uint64
}

// ViewSeedMarker marks a GPU view as already holding color content so the
// first render pass loads instead of clearing it. Probed on gpuContextOps.
type ViewSeedMarker interface {
	MarkViewSeeded(view gpucontext.TextureView)
}

// ViewSeedUnmarker clears the seeded mark on a GPU view. Probed on
// gpuContextOps.
type ViewSeedUnmarker interface {
	UnmarkViewSeeded(view gpucontext.TextureView)
}

// ViewUploader uploads a tight RGBA8 pixmap into an existing GPU view.
// Probed on gpuContextOps.
type ViewUploader interface {
	UploadRGBAToView(view gpucontext.TextureView, data []byte, w, h int) error
}

// OffscreenPassBeginner begins an isolated offscreen sub-pass and returns a
// restore func. Probed on gpuContextOps.
type OffscreenPassBeginner interface {
	BeginOffscreenPass(target GPURenderTarget) func()
}

// VideoPlanesDrawer queues a GPU-side YUV plane draw. Probed on gpuContextOps.
type VideoPlanesDrawer interface {
	QueueGPUVideoPlanesDraw(target GPURenderTarget, yView, uvView gpucontext.TextureView, videoW, videoH int, dstX, dstY, dstW, dstH, opacity float32, vpW, vpH uint32) bool
}

// CompositeSurfaceController owns the per-session persistent composite
// surface (ensure + blit). Probed on gpuContextOps.
type CompositeSurfaceController interface {
	EnsureCompositeSurface(w, h int) (gpucontext.TextureView, bool, error)
	BlitCompositeSurfaceTo(dst gpucontext.TextureView, w, h uint32) error
}

// CompositeSurfaceEnsurer allocates/resizes the composite surface. Probed on
// gpuContextOps.
type CompositeSurfaceEnsurer interface {
	EnsureCompositeSurface(w, h int) (gpucontext.TextureView, bool, error)
}

// CompositeSurfaceBlitter blits the composite surface to the swapchain view.
// Probed on gpuContextOps.
type CompositeSurfaceBlitter interface {
	BlitCompositeSurfaceTo(dst gpucontext.TextureView, w, h uint32) error
}

// SurfaceContentMarker marks a swapchain/surface view as holding a complete
// frame. Probed on gpuContextOps.
type SurfaceContentMarker interface {
	MarkSurfaceContent(view gpucontext.TextureView)
}

// CompositeSurfacePixelReader reads the composite surface back as top-down
// RGBA. Probed on gpuContextOps.
type CompositeSurfacePixelReader interface {
	ReadCompositeSurfacePixels() ([]byte, int, int, bool)
}

// SurfacePixelReader exposes a surface's framebuffer readback (FBO extent +
// pixels) for live-surface capture. Probed on hal.Surface.
type SurfacePixelReader interface {
	ReadPixels() []byte
	FBOExtent() (int, int)
}

// FaceRunProvider is an optional text.Face capability exposing shaped runs
// (paragraph run layout). Probed on text.Face.
type FaceRunProvider interface {
	Runs(string) []text.FaceRun
}
