//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build (windows || linux) && !(js && wasm)

package gles

import (
	"fmt"
	"time"

	"github.com/energye/gpui/gpu/gwgpu/gles/gl"
	"github.com/energye/gpui/gpu/hal"
	gputypes "github.com/energye/gpui/gpu/types"
)

// Queue returns the device's command queue.
func (d *Device) Queue() hal.Queue { return d.queue }

// Features returns the device's enabled features.
func (d *Device) Features() gputypes.Features { return d.features }

// Limits returns the device's resource limits.
func (d *Device) Limits() gputypes.Limits { return d.limits }

// DestroyBuffer destroys a GPU buffer. Delegates to the self-locked
// Buffer.Destroy; no pre-lock (non-reentrant).
func (d *Device) DestroyBuffer(buffer hal.Buffer) {
	b, ok := buffer.(*Buffer)
	if !ok {
		return
	}
	b.Destroy()
}

// DestroyTexture destroys a GPU texture. Delegates to the self-locked
// Texture.Destroy; no pre-lock (non-reentrant).
func (d *Device) DestroyTexture(texture hal.Texture) {
	t, ok := texture.(*Texture)
	if !ok {
		return
	}
	t.Destroy()
}

// CreateTextureView creates a view into a texture.
// Accepts both *Texture and *SurfaceTexture (default framebuffer).
func (d *Device) CreateTextureView(texture hal.Texture, desc *TextureViewDescriptor) (hal.TextureView, error) {
	// Surface texture (default framebuffer) — return a view with no GL texture.
	if st, ok := texture.(*SurfaceTexture); ok {
		return &TextureView{
			isSurface:  true,
			surfaceTex: st,
		}, nil
	}

	t, ok := texture.(*Texture)
	if !ok {
		return nil, fmt.Errorf("gles: invalid texture type")
	}

	view := &TextureView{
		texture: t,
	}
	if desc != nil {
		view.aspect = desc.Aspect
		view.baseMip = desc.BaseMipLevel
		view.mipCount = desc.MipLevelCount
		view.baseLayer = desc.BaseArrayLayer
		view.layerCount = desc.ArrayLayerCount
	}
	return view, nil
}

// DestroyTextureView destroys a texture view.
func (d *Device) DestroyTextureView(view hal.TextureView) {
	// TextureViews don't hold GL resources in OpenGL
}

// CreateSampler creates a texture sampler using GL sampler objects (GL 3.3+).
func (d *Device) CreateSampler(desc *SamplerDescriptor) (hal.Sampler, error) {
	glCtx := d.ctx.Lock()
	defer d.ctx.Unlock()

	if desc == nil {
		return &Sampler{glCtx: glCtx, ctx: d.ctx}, nil
	}
	id := configureSampler(glCtx, desc)
	if id != 0 {
		hal.VramAdd(vramSamplerHandle(id), hal.VramSamplerBytes)
	}
	return &Sampler{
		id:    id,
		glCtx: glCtx,
		ctx:   d.ctx,
	}, nil
}

// DestroySampler destroys a sampler. Delegates to the self-locked
// Sampler.Destroy (no pre-lock: see DestroyBuffer).
func (d *Device) DestroySampler(sampler hal.Sampler) {
	s, ok := sampler.(*Sampler)
	if !ok {
		return
	}
	s.Destroy()
}

// CreateBindGroupLayout creates a bind group layout.
func (d *Device) CreateBindGroupLayout(desc *BindGroupLayoutDescriptor) (hal.BindGroupLayout, error) {
	return &BindGroupLayout{
		entries: desc.Entries,
	}, nil
}

// DestroyBindGroupLayout destroys a bind group layout.
func (d *Device) DestroyBindGroupLayout(layout hal.BindGroupLayout) {}

// CreateBindGroup creates a bind group.
func (d *Device) CreateBindGroup(desc *BindGroupDescriptor) (hal.BindGroup, error) {
	if desc == nil {
		return nil, fmt.Errorf("gles: bind group descriptor is nil")
	}
	layout, ok := desc.Layout.(*BindGroupLayout)
	if !ok || layout == nil {
		return nil, fmt.Errorf("gles: invalid bind group layout type")
	}

	return &BindGroup{
		layout:  layout,
		entries: desc.Entries,
	}, nil
}

// DestroyBindGroup destroys a bind group.
func (d *Device) DestroyBindGroup(group hal.BindGroup) {}

// CreatePipelineLayout creates a pipeline layout.
// . Five resource type counters (samplers,
// textures, images, uniform buffers, storage buffers) are incremented sequentially
// across all bind group layouts, producing a flat GL slot index per binding.
func (d *Device) CreatePipelineLayout(desc *PipelineLayoutDescriptor) (hal.PipelineLayout, error) {
	layouts := make([]*BindGroupLayout, len(desc.BindGroupLayouts))
	for i, l := range desc.BindGroupLayouts {
		layout, ok := l.(*BindGroupLayout)
		if !ok {
			return nil, fmt.Errorf("gles: invalid bind group layout at index %d", i)
		}
		layouts[i] = layout
	}

	bindingMap, groupInfos := computeBindingMap(layouts)

	return &PipelineLayout{
		bindGroupLayouts: layouts,
		groupInfos:       groupInfos,
		bindingMap:       bindingMap,
	}, nil
}

// DestroyPipelineLayout destroys a pipeline layout.
func (d *Device) DestroyPipelineLayout(layout hal.PipelineLayout) {}

// DestroyShaderModule destroys a shader module. Delegates to the
// self-locked ShaderModule.Destroy (no pre-lock: see DestroyBuffer).
func (d *Device) DestroyShaderModule(module hal.ShaderModule) {
	m, ok := module.(*ShaderModule)
	if !ok {
		return
	}
	m.Destroy()
}

// DestroyRenderPipeline destroys a render pipeline. Delegates to the
// self-locked RenderPipeline.Destroy (no pre-lock: see DestroyBuffer).
func (d *Device) DestroyRenderPipeline(pipeline hal.RenderPipeline) {
	p, ok := pipeline.(*RenderPipeline)
	if !ok {
		return
	}
	p.Destroy()
}

// DestroyComputePipeline destroys a compute pipeline. Delegates to the
// self-locked ComputePipeline.Destroy (no pre-lock: see DestroyBuffer).
func (d *Device) DestroyComputePipeline(pipeline hal.ComputePipeline) {
	p, ok := pipeline.(*ComputePipeline)
	if !ok {
		return
	}
	p.Destroy()
}

// DestroyQuerySet destroys a query set and releases GL query objects.
// Nil-safe: nil or foreign query sets are ignored. Delegates to the
// self-locked QuerySet.Destroy (no pre-lock: see DestroyBuffer).
func (d *Device) DestroyQuerySet(qs hal.QuerySet) {
	q, ok := qs.(*QuerySet)
	if !ok || q == nil {
		return
	}
	q.Destroy()
}

// CreateFence creates a synchronization fence.
func (d *Device) CreateFence() (hal.Fence, error) {
	f := NewFence(d.ctx.GL())
	f.ctx = d.ctx
	return f, nil
}

// DestroyFence destroys a fence. Delegates to the self-locked
// Fence.Destroy (no pre-lock: see DestroyBuffer).
func (d *Device) DestroyFence(fence hal.Fence) {
	f, ok := fence.(*Fence)
	if !ok {
		return
	}
	f.Destroy()
}

// WaitForFence waits for a fence to reach the specified value. The wait
// issues GL queries (see Fence contract in resource.go), so it binds
// first; on bind failure it answers from the cached value.
func (d *Device) WaitForFence(fence hal.Fence, value uint64, timeout time.Duration) (bool, error) {
	f, ok := fence.(*Fence)
	if !ok {
		return false, fmt.Errorf("gles: invalid fence type")
	}
	if d.ctx == nil {
		return f.Wait(value, timeout), nil
	}
	if _, err := d.ctx.TryLock(); err != nil {
		return f.lastCompleted.Load() >= value, nil
	}
	defer d.ctx.Unlock()
	return f.Wait(value, timeout), nil
}

// ResetFence resets a fence to the unsignaled state. Binds first: Reset
// deletes GL sync objects, which is a silent no-op with nothing current.
// No-context devices (nil EGL in tests, nil ctx) reset the bookkeeping
// directly — same as the counter fallback path, no GL touched.
func (d *Device) ResetFence(fence hal.Fence) error {
	f, ok := fence.(*Fence)
	if !ok {
		return fmt.Errorf("gles: invalid fence type")
	}
	if d.ctx == nil {
		f.Reset()
		return nil
	}
	if _, err := d.ctx.TryLock(); err != nil {
		// No GL context (unit-test devices, teardown): the fence holds
		// no sync objects in this state, so reset the counters inline.
		// Only a live GL fence with pending sync objects needs the bind.
		if f.glCtx == nil || !f.glCtx.SupportsFenceSync() {
			f.Reset()
			return nil
		}
		return fmt.Errorf("gles: ResetFence bind failed: %w", err)
	}
	defer d.ctx.Unlock()
	f.Reset()
	return nil
}

// GetFenceStatus returns true if the fence is signaled (non-blocking).
// Binds first like WaitForFence; on bind failure answers from cache.
func (d *Device) GetFenceStatus(fence hal.Fence) (bool, error) {
	f, ok := fence.(*Fence)
	if !ok {
		return false, fmt.Errorf("gles: invalid fence type")
	}
	if d.ctx == nil {
		return f.GetValue() > 0, nil
	}
	if _, err := d.ctx.TryLock(); err != nil {
		return f.lastCompleted.Load() > 0, nil
	}
	defer d.ctx.Unlock()
	return f.GetValue() > 0, nil
}

// FreeCommandBuffer is a no-op for GLES.
// GLES doesn't have Vulkan-style command pools - commands are recorded directly.
func (d *Device) FreeCommandBuffer(cmdBuffer hal.CommandBuffer) {
	// GLES command buffers don't need explicit freeing
}

// CreateRenderBundleEncoder returns a plain gles error (no sentinel):
// render bundles are supported on neither GL build.
func (d *Device) CreateRenderBundleEncoder(desc *hal.RenderBundleEncoderDescriptor) (hal.RenderBundleEncoder, error) {
	return nil, fmt.Errorf("gles: render bundles not supported")
}

// DestroyRenderBundle is a nil-safe no-op (creation never succeeds).
func (d *Device) DestroyRenderBundle(bundle hal.RenderBundle) {}

// CreateAccelerationStructure returns a plain gles error (no sentinel):
// no ray tracing on OpenGL ES (Metal keeps the real implementation).
func (d *Device) CreateAccelerationStructure(_ *hal.AccelerationStructureDescriptor) (hal.AccelerationStructure, error) {
	return nil, fmt.Errorf("gles: ray tracing not supported")
}

// DestroyAccelerationStructure is a nil-safe no-op (GLES has no ray tracing).
func (d *Device) DestroyAccelerationStructure(_ hal.AccelerationStructure) {}

// GetAccelerationStructureBuildSizes returns zero sizes (GLES has no ray tracing).
func (d *Device) GetAccelerationStructureBuildSizes(_ *hal.GetAccelerationStructureBuildSizesDescriptor) hal.AccelerationStructureBuildSizes {
	return hal.AccelerationStructureBuildSizes{}
}

// GetAccelerationStructureDeviceAddress returns 0 (GLES has no ray tracing).
func (d *Device) GetAccelerationStructureDeviceAddress(_ hal.AccelerationStructure) uint64 {
	return 0
}

// TlasInstanceToBytes returns nil (GLES has no ray tracing).
func (d *Device) TlasInstanceToBytes(_ hal.TlasInstance) []byte { return nil }

// Poll returns true (GLES is synchronous after Finish).
func (d *Device) Poll(_ hal.PollType) bool { return true }

// FlushCallbacks is a no-op for GLES.
func (d *Device) FlushCallbacks() {}

// PushErrorScope is a no-op for GLES.
func (d *Device) PushErrorScope(_ hal.ErrorFilter) {}

// PopErrorScope returns nil (GLES never captures errors).
func (d *Device) PopErrorScope() *hal.GPUError { return nil }

// textureFormatToGL converts a WebGPU texture format to GL format info.
func textureFormatToGL(format gputypes.TextureFormat) (internalFormat, dataFormat, dataType uint32) {
	switch format {
	case gputypes.TextureFormatR8Unorm:
		return gl.R8, gl.RED, gl.UNSIGNED_BYTE
	case gputypes.TextureFormatRG8Unorm:
		return gl.RG8, gl.RG, gl.UNSIGNED_BYTE
	case gputypes.TextureFormatRGBA8Unorm:
		return gl.RGBA8, gl.RGBA, gl.UNSIGNED_BYTE
	case gputypes.TextureFormatRGBA8UnormSrgb:
		return gl.SRGB8_ALPHA8, gl.RGBA, gl.UNSIGNED_BYTE
	case gputypes.TextureFormatBGRA8Unorm:
		return gl.RGBA8, gl.BGRA, gl.UNSIGNED_BYTE
	case gputypes.TextureFormatBGRA8UnormSrgb:
		return gl.SRGB8_ALPHA8, gl.BGRA, gl.UNSIGNED_BYTE
	case gputypes.TextureFormatR16Float:
		return gl.R16F, gl.RED, gl.HALF_FLOAT
	case gputypes.TextureFormatRG16Float:
		return gl.RG16F, gl.RG, gl.HALF_FLOAT
	case gputypes.TextureFormatRGBA16Float:
		return gl.RGBA16F, gl.RGBA, gl.HALF_FLOAT
	case gputypes.TextureFormatR32Float:
		return gl.R32F, gl.RED, gl.FLOAT
	case gputypes.TextureFormatRG32Float:
		return gl.RG32F, gl.RG, gl.FLOAT
	case gputypes.TextureFormatRGBA32Float:
		return gl.RGBA32F, gl.RGBA, gl.FLOAT
	case gputypes.TextureFormatDepth16Unorm:
		return gl.DEPTH_COMPONENT16, gl.DEPTH_COMPONENT, gl.UNSIGNED_SHORT
	case gputypes.TextureFormatDepth24Plus:
		return gl.DEPTH_COMPONENT24, gl.DEPTH_COMPONENT, gl.UNSIGNED_INT
	case gputypes.TextureFormatDepth24PlusStencil8:
		return gl.DEPTH24_STENCIL8, gl.DEPTH_STENCIL, gl.UNSIGNED_INT_24_8
	case gputypes.TextureFormatDepth32Float:
		return gl.DEPTH_COMPONENT32, gl.DEPTH_COMPONENT, gl.FLOAT
	case gputypes.TextureFormatDepth32FloatStencil8:
		return gl.DEPTH32F_STENCIL8, gl.DEPTH_STENCIL, gl.FLOAT
	default:
		// Default to RGBA8
		return gl.RGBA8, gl.RGBA, gl.UNSIGNED_BYTE
	}
}

// maxInt32 returns the larger of a or b.
func maxInt32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

// maxUint32 returns the larger of a or b.
func maxUint32(a, b uint32) uint32 {
	if a > b {
		return a
	}
	return b
}
