//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build !(js && wasm)

// Package hal provides the Hardware Abstraction Layer for WebGPU implementations.
//
// The HAL defines backend-agnostic interfaces for GPU operations, allowing
// different graphics backends (Vulkan, Metal, DX12, GL) to be used interchangeably.
//
// # Architecture
//
// The HAL is organized into several layers:
//
//  1. Backend - Factory for creating instances (entry point)
//  2. Instance - Entry point for adapter enumeration and surface creation
//  3. Adapter - Physical GPU representation with capability queries
//  4. Device - Logical device for resource creation and command submission
//  5. Queue - Command buffer submission and presentation
//  6. CommandEncoder - Command recording
//
// # Validation Contract
//
// The HAL follows a defense-in-depth validation pattern:
//
//   - The core layer performs exhaustive spec-level validation BEFORE
//     calling HAL methods. This includes dimension checks, format validation, usage
//     flags, mip levels, sample counts, and all WebGPU spec rules.
//
//   - HAL methods assume their input has been validated by core. They do NOT
//     re-validate spec rules (size > 0, valid format, usage checks, etc.).
//
//   - HAL methods DO retain nil/null pointer checks as defense-in-depth guards.
//     These checks use a "BUG:" prefix in their error messages to indicate that
//     they should never fire in normal operation. If a "BUG:" error is returned,
//     it means the core validation layer has a gap that must be fixed.
//
//   - Example BUG error: "BUG: buffer descriptor is nil in Vulkan.CreateBuffer — core validation gap"
//
// This contract ensures:
//   - No redundant validation between core and HAL (single source of truth)
//   - No panics from nil pointer dereferences (safety-critical)
//   - Clear diagnostics when core validation is incomplete
//
// # Resource Types
//
// All GPU resources (buffers, textures, pipelines, etc.) implement the Resource
// interface which provides a Destroy method. Resources must be explicitly destroyed
// to free GPU memory.
//
// # Backend Registration
//
// Backends register themselves using RegisterBackend. The core layer can then
// query available backends and create instances dynamically:
//
//	backend, ok := hal.GetBackend(types.BackendVulkan)
//	if !ok {
//		return fmt.Errorf("vulkan backend not available")
//	}
//	instance, err := backend.CreateInstance(desc)
//
// # Thread Safety
//
// Unless explicitly stated, HAL interfaces are not thread-safe. Synchronization
// is the caller's responsibility. Notable exceptions:
//
//   - Backend registration (RegisterBackend, GetBackend) is thread-safe
//   - Queue.Submit is typically thread-safe (backend-specific)
//
// # Error Handling
//
// The HAL uses error values for unrecoverable errors:
//
//   - ErrDeviceOutOfMemory - GPU memory exhausted
//   - ErrDeviceLost - GPU disconnected or driver reset
//   - ErrSurfaceLost - Window destroyed or surface invalidated
//   - ErrSurfaceOutdated - Window resized, need reconfiguration
//
// Validation errors (invalid descriptors, incorrect usage) are the core layer's
// responsibility and are not checked by the HAL. HAL nil checks are defense-in-depth
// only, prefixed with "BUG:" to signal a core validation gap.
//

// # Backend Implementation Contract
//
// The HAL interfaces above leave a few behaviors intentionally backend-specific.
// This section is the written contract each backend must satisfy so a new
// backend can be checked against a checklist instead of reverse-engineering
// an existing one. Three in-tree backends are referenced below: gles
// (gpu/gwgpu/gles, pure-Go OpenGL/EGL/WGL), rwgpu (gpu/rwgpu, wgpu-native FFI;
// also backs gpu/webgpu), and metal (gpu/gwgpu/metal).
//
// ## Locking model
//
//   - gles: per-context mutex. Every AdapterContext owns a sync.Mutex and a
//     GL function table; Device/Queue/Surface operations call
//     AdapterContext.Lock/TryLock (which acquires the mutex, pins the goroutine
//     with runtime.LockOSThread, and calls MakeCurrent) and Unlock/
//     UnlockKeepBinding. There is no process-global GPU lock. The same
//     AdapterContext is shared by all windows on one device, so the lock is
//     the serialization point across windows.
//   - rwgpu: process-global mutex gpuMu (gpu/rwgpu/safety.go) serializing
//     Device and Surface native entry points; wgpu-native objects are not
//     free-threaded, so concurrent Configure/GetCurrentTexture/Present can
//     corrupt state. LockGPU/UnlockGPU/WithGPU expose scoped access.
//     webgpu inherits this model because it delegates to rwgpu.
//   - metal: per-object Objective-C reference counting; calls are
//     serialized by the caller (the render thread).
//
// ## Thread affinity
//
//   - gles: a GL context is bound to the OS thread that makes it current.
//     Lock() pins the calling goroutine to its OS thread for the duration of
//     the critical section (runtime.LockOSThread) and unlocks on release; a
//     context created on one thread cannot be used from another without a
//     fresh MakeCurrent. UnlockKeepBinding deliberately keeps the binding on
//     the process-wide GL (raster) thread between Submit and Present.
//   - rwgpu: calls may originate from any goroutine; gpuMu serializes native
//     access. Surface.Configure/GetCurrentTexture/Present must still be
//     driven from the single render loop (see rwgpu doc.go).
//   - metal: Objective-C objects are not thread-affine beyond their own
//     serialization; callers drive them from the render thread.
//
// ## Resource lifetime and destruction
//
//   - Resources are destroyed explicitly through Device.DestroyX (or the
//     resource's own Destroy/Release) and are idempotent and nil-safe.
//   - gles: Device.DestroyX delegates to the resource's self-locked Destroy
//     (which takes AdapterContext.Lock internally; do not pre-lock — the mutex
//     is non-reentrant). Device.Release tears down the persistent VAO; on
//     Linux it also drops one AdapterContext ownership claim (refcounted —
//     the context is destroyed when the last claim drops and the context is
//     owned), while on Windows the context is released by its owning Instance.
//     IsLost reports a released device; a lost device is re-created by the
//     caller (GPUShared.ensureGPU).
//   - rwgpu: native handles are reference-counted by wgpu-native. Destroy*
//     forces teardown and marks the handle sticky-lost; Release drops the Go
//     reference. Device.Destroy force-destroys the native device and marks it
//     lost; Device.Release only drops the reference and skips native release
//     when the device is already lost. Resources created from a lost device
//     refuse with ErrDeviceLost.
//   - metal: Objective-C retain/release; Destroy* releases the Go wrapper's
//     reference. Device.Release releases the device reference.
//
// ## Surface and present
//
//   - gles: Linux uses EGL (X11 or Wayland surfaces); Windows uses WGL.
//     Present blits the swapchain FBO to the default framebuffer. Partial
//     present (damage) is reported via Swapchain.PresentStats; Windows WGL
//     has no partial-present protocol and reports zero partial counts.
//   - rwgpu/webgpu: present goes through the wgpu-native surface; damage
//     rectangles are expressed as scissored copy/blit regions. Surface
//     errors map to ErrSurfaceLost / ErrSurfaceOutdated.
//   - metal: CAMetalLayer drawables; present presents the next drawable.
//
// ## Error handling
//
// Backends return the HAL sentinel errors (ErrDeviceOutOfMemory, ErrDeviceLost,
// ErrSurfaceLost, ErrSurfaceOutdated) wrapped so callers can use errors.Is.
// Backend-specific validation gaps use the "BUG:" prefix as described in the
// Validation Contract above. Missing optional capabilities return the
// capability sentinel from the relevant optional interface rather than
// panicking.
//
// ## Capability coverage
//
// The HAL Device interface declares the full method set. Backends implement
// all of it, but optional capabilities are expressed through the optional
// interfaces declared in this package and by returning capability errors for
// unsupported operations. gles and rwgpu differ in which optional interfaces
// they implement and in how Destroy* behaves (see above); a new backend should
// implement the full Device interface and declare which optional interfaces it
// supports.
//
// # Optional capability checklist
//
// Core interfaces (every backend must implement): Backend, Instance, Adapter,
// Device, Queue, CommandEncoder, RenderPassEncoder, ComputePassEncoder,
// RenderBundle, RenderBundleEncoder, Surface, Swapchain, and the resource
// interfaces (Buffer, Texture, TextureView, Sampler, ShaderModule,
// BindGroupLayout, BindGroup, PipelineLayout, RenderPipeline,
// ComputePipeline, CommandBuffer, Fence, QuerySet, SurfaceTexture).
//
// Optional interfaces in gpu/hal (probe by type assertion; absence means the
// safe default):
//
//   - MaxStagingBufferSizer (Device): max safe staging buffer allocation.
//     Absent → default 64MB.
//   - CrossThreadTextureWriter (Queue): WriteTexture may run off the raster
//     thread. Absent → false. Present: webgpu (true), metal (false), gles
//     (false), noop (true).
//   - PixelPresenter / PixelWriter / PixelReader (Surface): direct CPU pixel
//     present/write/read. Software-style surfaces implement them; GPU
//     backends use AcquireTexture → render pass → Present.
//   - PersistentBackBuffer (Surface): back-buffer content survives acquires.
//     gles implements it (true); webgpu reports false (swapchain rotation).
//
// Optional render-layer capability probes (not hal interfaces; declared in
// render/capability_probes.go so the list is centralized):
//   - GPUAccelerator: DeviceProviderAware, GPURenderContextProvider,
//     FrameAware, MSAAAware, AdapterAware, ComputePipelineAware,
//     PipelineModeAware, ForceSDFAware, ClipAware, RRectClipAware,
//     PathClipAware, LCDLayoutAware, MaskAware, GPUTextAccelerator,
//     GPUGlyphMaskAccelerator, GPUAliasedTextAccelerator,
//     GPUColorGlyphAccelerator, GPUTransformMaskTextAccelerator,
//     GPUShapedTextAccelerator, SurfaceResourcePurger,
//     DeviceProviderAbandoner.
//   - gpuContextOps (render/context_damage.go): the full method set is
//     mandatory; narrower optional capabilities are probed through named
//     interfaces (PendingCounter, PendingAdvancedReporter,
//     PendingAdvancedViewReporter, PendingDiscarder, DeviceReadyReporter,
//     DeviceExposer, LinearFixedFunctionReporter,
//     OffscreenFormatFallbackReporter, ViewSeedMarker, ViewSeedUnmarker,
//     ViewUploader, OffscreenPassBeginner, VideoPlanesDrawer,
//     CompositeSurfaceController, CompositeSurfaceEnsurer,
//     CompositeSurfaceBlitter, SurfaceContentMarker,
//     CompositeSurfacePixelReader, SampleCountPreferrer).
//   - Surface (render): SurfacePixelReader (FBOExtent + ReadPixels) for
//     live-surface capture; FaceRunProvider (text.Face) for shaped runs.
//
// A new backend must implement the core interfaces and explicitly decide on
// each optional interface above (implement or document why absent); the safe
// default when absent is the conservative path (no staging cap override, no
// cross-thread writes, no persistent back buffer, no composite surface).
//
// # Reference
package hal
