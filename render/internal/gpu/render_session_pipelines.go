//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

//go:build !nogpu

package gpu

import (
	"fmt"
	"os"

	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
)

// ensurePipelines creates core shape pipelines (SDF + convex).
// VRAM: stencil / image / depth-clip / text are ensured on demand so a
// clear/solid present does not compile the full pipeline set (first-frame
// +~128MiB on 940MX was mostly unused stage compile + driver heaps).
// applyColorFormat stamps the session's target format onto every pipeline
// owner that is already instantiated.: an RGBA16Float session target
// rebuilds the pipelines with that format; the zero value keeps BGRA8.
func (s *GPURenderSession) applyColorFormat() {
	if s == nil {
		return
	}
	if s.depthClipPipeline != nil {
		s.depthClipPipeline.colorFormat = s.colorFormat
	}
	if s.sdfPipeline != nil {
		s.sdfPipeline.colorFormat = s.colorFormat
	}
	if s.convexRenderer != nil {
		s.convexRenderer.colorFormat = s.colorFormat
	}
	if s.stencilRenderer != nil {
		s.stencilRenderer.colorFormat = s.colorFormat
	}
	if s.imagePipeline != nil {
		s.imagePipeline.colorFormat = s.colorFormat
	}
	if s.textPipeline != nil {
		s.textPipeline.colorFormat = s.colorFormat
	}
	if s.glyphMaskPipeline != nil {
		s.glyphMaskPipeline.colorFormat = s.colorFormat
	}
}

func (s *GPURenderSession) ensurePipelines() error {
	s.applyColorFormat()
	// Warm path: clip/mask layouts stable and core pipelines present.
	if s.pipelinesReady &&
		s.pipelinesReadyClip == s.clipBindLayout &&
		s.pipelinesReadyMask == s.maskBindLayout &&
		s.sdfPipeline != nil && s.sdfPipeline.pipelineWithStencil != nil &&
		s.convexRenderer != nil && s.convexRenderer.pipelineWithStencil != nil {
		s.lastEnsurePipelines = 0
		s.ensurePipelinesFastN++
		return nil
	}
	s.lastEnsurePipelines = 1
	s.ensurePipelinesFullN++

	if err := s.ensureMaskBindLayout(); err != nil {
		return fmt.Errorf("mask bind layout: %w", err)
	}

	if s.sdfPipeline == nil {
		s.sdfPipeline = NewSDFRenderPipeline(s.device, s.queue, s.sampleCount)
		s.sdfPipeline.colorFormat = s.colorFormat
		s.ownsShapePipelines = true
	}
	if s.ownsShapePipelines {
		s.sdfPipeline.SetClipBindLayout(s.clipBindLayout)
		s.sdfPipeline.SetMaskBindLayout(s.maskBindLayout)
		if err := s.sdfPipeline.ensurePipelineWithStencil(); err != nil {
			return fmt.Errorf("SDF pipeline: %w", err)
		}
	} else if err := s.sdfPipeline.EnsureSharedBase(); err != nil {
		// Shared renderer: layouts were pinned once by GPUShared, never
		// per-session Set — present pipelines are left untouched.
		return fmt.Errorf("SDF pipeline: %w", err)
	}

	if s.convexRenderer == nil {
		s.convexRenderer = NewConvexRenderer(s.device, s.queue, s.sampleCount)
		s.convexRenderer.colorFormat = s.colorFormat
		s.ownsShapePipelines = true
	}
	if s.ownsShapePipelines {
		s.convexRenderer.SetClipBindLayout(s.clipBindLayout)
		s.convexRenderer.SetMaskBindLayout(s.maskBindLayout)
		if err := s.convexRenderer.ensurePipelineWithStencil(); err != nil {
			return fmt.Errorf("convex pipeline: %w", err)
		}
	} else if err := s.convexRenderer.EnsureSharedBase(); err != nil {
		return fmt.Errorf("convex pipeline: %w", err)
	}
	if err := s.ensureMaskDefaults(); err != nil {
		return fmt.Errorf("mask defaults: %w", err)
	}

	// Opt-in linear targets need the stencil/cover pipeline in the same
	// target format as the SDF/convex pipelines; otherwise a stencil-then-
	// cover fill still uses the shared default-format cover shader and writes
	// raw values into the sRGB attachment (window).
	if isSRGBFormat(colorFormatOr(s.colorFormat)) {
		if err := s.ensureStencilPipelines(); err != nil {
			return err
		}
	}

	s.pipelinesReady = true
	s.pipelinesReadyClip = s.clipBindLayout
	s.pipelinesReadyMask = s.maskBindLayout
	return nil
}

// ensureStencilPipelines creates stencil-then-cover pipelines when needed.
func (s *GPURenderSession) ensureStencilPipelines() error {
	if s.device == nil {
		return fmt.Errorf("ensure stencil: nil device")
	}
	if err := s.ensureMaskBindLayout(); err != nil {
		return err
	}
	// A session that owns its shape pipelines must not keep a shared stencil
	// renderer whose shaders/pipelines were baked for another target format:
	// mutating colorFormat after the fact would leave the cover shader and its
	// pipeline in the old format. Drop the borrowed reference and build one
	// owned by this session.
	if s.ownsShapePipelines && s.stencilRenderer != nil &&
		colorFormatOr(s.stencilRenderer.colorFormat) != colorFormatOr(s.colorFormat) {
		s.stencilRenderer = nil
	}
	if s.stencilRenderer == nil {
		s.stencilRenderer = NewStencilRenderer(s.device, s.queue, s.sampleCount)
		s.stencilRenderer.colorFormat = s.colorFormat
		s.ownsShapePipelines = true
	}
	s.stencilRenderer.setSurfaceCache(s.surfaceCache)
	if s.ownsShapePipelines {
		stencilMaskMismatch := s.maskBindLayout != nil &&
			s.stencilRenderer.coverPipeMaskLayout != s.maskBindLayout
		stencilClipMismatch := s.clipBindLayout != nil && !s.stencilRenderer.coverPipeLayoutHasClip
		stencilMissing := s.stencilRenderer.nonZeroStencilPipeline == nil || s.stencilRenderer.uniformLayout == nil
		s.stencilRenderer.SetClipBindLayout(s.clipBindLayout)
		s.stencilRenderer.SetMaskBindLayout(s.maskBindLayout)
		if stencilMissing || stencilClipMismatch || stencilMaskMismatch {
			s.stencilRenderer.destroyPipelines()
			s.stencilRenderer.SetClipBindLayout(s.clipBindLayout)
			s.stencilRenderer.SetMaskBindLayout(s.maskBindLayout)
			if err := s.stencilRenderer.createPipelines(); err != nil {
				return fmt.Errorf("stencil pipelines: %w", err)
			}
		}
		return nil
	}
	// Shared renderer: layouts are pinned process-wide by GPUShared — no
	// per-session Set, no destroy-on-mismatch. Missing pipelines are built
	// once under the renderer's creation lock.
	return s.stencilRenderer.EnsureSharedBase()
}

// ensureImagePipeline creates textured-quad pipelines for DrawImage / GPU tex.
func (s *GPURenderSession) ensureImagePipeline() error {
	if s.device == nil {
		return fmt.Errorf("ensure image: nil device")
	}
	if s.imagePipeline == nil {
		s.imagePipeline = NewTexturedQuadPipeline(s.device, s.queue, s.sampleCount)
		s.imagePipeline.colorFormat = s.colorFormat
	}
	// The textured_quad shader declares clip params at group(1): the layout
	// must include the clip BGL or CreateRenderPipeline fails validation
	// (campaign — standalone sessions reach here before
	// ensureClipBindLayout has lazily created it).
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	s.imagePipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.imagePipeline.ensurePipelineWithStencil(); err != nil {
		return fmt.Errorf("image pipeline: %w", err)
	}
	// bicubic convolution variants (stencil + depth-clip) compile once
	// so bicubic draws never silently fall through with a nil pipeline.
	if err := s.imagePipeline.ensureBicubicPipelines(); err != nil {
		return fmt.Errorf("image bicubic pipeline: %w", err)
	}
	if s.imageCache == nil {
		s.imageCache = NewImageCache(s.device, s.queue)
		s.imageCache.SetRetireHook(s.RetireTexture)
	}
	// ShaderEffect.Close evicts this session's material cache.
	// Same id overwrites, so re-registration stays idempotent.
	render.RegisterShaderEffectEvictor(fmt.Sprintf("material-session-%p", s), s.userMaterial.evictEffect)
	return nil
}

// ensureYUVSessionPipelines builds the YUV convert variants for this
// frame's video draws plus the matching blit variant. Missing variants
// skip the draw (CPU fallback), never silently change pixels.
func (s *GPURenderSession) ensureYUVSessionPipelines() error {
	if s == nil || s.device == nil {
		return fmt.Errorf("ensure yuv: nil session or device")
	}
	if s.imagePipeline == nil {
		s.imagePipeline = NewTexturedQuadPipeline(s.device, s.queue, s.sampleCount)
		s.imagePipeline.colorFormat = s.colorFormat
	}
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	s.imagePipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.imagePipeline.ensureYUVPipelines(); err != nil {
		return err
	}
	return s.imagePipeline.ensureYUVBlitPipeline()
}

// ensureImageBlitPipeline creates only the blit compositor pipeline.
func (s *GPURenderSession) ensureImageBlitPipeline() error {
	if s.device == nil {
		return fmt.Errorf("ensure blit: nil device")
	}
	if s.imagePipeline == nil {
		s.imagePipeline = NewTexturedQuadPipeline(s.device, s.queue, s.sampleCount)
		s.imagePipeline.colorFormat = s.colorFormat
	}
	// Wire the shared RRect clip layout: clipped subtrees are cacheable since
	// so compositor blits can carry a rounded clip (ensureBlitPipeline
	// rebuilds its layout from this).
	if err := s.ensureClipBindLayout(); err != nil {
		return fmt.Errorf("ensure clip bind layout: %w", err)
	}
	s.imagePipeline.SetClipBindLayout(s.clipBindLayout)
	// Was recursive self-call → stack overflow on particle/image blit path.
	if err := s.imagePipeline.ensureBlitPipeline(); err != nil {
		return fmt.Errorf("blit pipeline: %w", err)
	}
	return nil
}

// ensureStagePipelines creates optional stages for this frame's command mix.
func (s *GPURenderSession) ensureStagePipelines(needStencil, needImage, needDepthClip bool) error {
	if needStencil {
		if err := s.ensureStencilPipelines(); err != nil {
			return err
		}
	}
	if needImage {
		if err := s.ensureImagePipeline(); err != nil {
			return err
		}
	}
	if needDepthClip {
		// Defensive: session constructors must create the depth-clip
		// pipeline (NewGPURenderSession), but re-create if it was absent
		// (e.g. future call sites) so GPU-CLIP-003a stays live.
		if s.depthClipPipeline == nil {
			s.depthClipPipeline = NewDepthClipPipeline(s.device, s.queue, s.sampleCount)
		}
		// GPU-CLIP-003a: compile the depth-clip pipeline (stencil fill +
		// cover-to-depth) before any group builds depth clip resources.
		// Without this, uniformBGL is nil, BuildClipResources fails with
		// "layout is nil", the group gets no depthClipRes, and arbitrary
		// path clips (Clip/ClipPreserve) draw straight through the region.
		if err := s.depthClipPipeline.ensurePipeline(); err != nil {
			return err
		}
		if err := s.ensureDepthClipPipelineVariants(); err != nil {
			return err
		}
	}
	return nil
}

// hasAnyDepthClip returns true if any group in the slice has depth clipping active.
func (s *GPURenderSession) hasAnyDepthClip(grpRes []groupResources) bool {
	for i := range grpRes {
		if grpRes[i].hasDepthClip {
			return true
		}
	}
	return false
}

// ensureDepthClipPipelineVariants creates the depth-clipped pipeline variant
// for each renderer that participates in the render pass. These are created
// lazily (only when at least one group uses depth clipping) to avoid
// unnecessary GPU pipeline compilation for the common no-clip case.
func (s *GPURenderSession) ensureDepthClipPipelineVariants() error {
	if s.sdfPipeline == nil || s.convexRenderer == nil {
		if err := s.ensurePipelines(); err != nil {
			return err
		}
	}
	if err := s.sdfPipeline.ensureDepthClipPipeline(); err != nil {
		return fmt.Errorf("SDF depth clip pipeline: %w", err)
	}
	if err := s.convexRenderer.ensureDepthClipPipeline(); err != nil {
		return fmt.Errorf("convex depth clip pipeline: %w", err)
	}
	if s.stencilRenderer != nil {
		if err := s.stencilRenderer.ensureDepthClipPipelines(); err != nil {
			return fmt.Errorf("stencil depth clip pipelines: %w", err)
		}
	}
	if s.imagePipeline != nil {
		if err := s.imagePipeline.ensureDepthClipPipeline(); err != nil {
			return fmt.Errorf("image depth clip pipeline: %w", err)
		}
	}
	if s.textPipeline != nil {
		if err := s.textPipeline.ensureDepthClipPipeline(); err != nil {
			return fmt.Errorf("MSDF text depth clip pipeline: %w", err)
		}
	}
	if s.glyphMaskPipeline != nil {
		if err := s.glyphMaskPipeline.ensureDepthClipPipeline(); err != nil {
			return fmt.Errorf("glyph mask depth clip pipeline: %w", err)
		}
	}
	return nil
}

func (s *GPURenderSession) ensureClipBindLayout() error {
	if s.clipBindLayout == nil {
		layout, err := createClipBindGroupLayout(s.device, "clip_bind_layout")
		if err != nil {
			return fmt.Errorf("create clip bind layout: %w", err)
		}
		s.clipBindLayout = layout
		s.clipLayoutOwned = true
	}
	if s.noClipBindGroup != nil {
		return nil
	}

	// Create the no-clip uniform buffer (clip_enabled=0.0).
	noClip := NoClipParams()
	buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "clip_no_clip_uniform",
		Size:  clipParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		return fmt.Errorf("create no-clip uniform buffer: %w", err)
	}
	if err := s.queue.WriteBuffer(buf, 0, noClip.Bytes()); err != nil {
		buf.Destroy()
		return fmt.Errorf("write no-clip uniform buffer: %w", err)
	}
	s.noClipUniformBuf = buf

	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "clip_no_clip_bind",
		Layout: s.clipBindLayout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: buf, Offset: 0, Size: clipParamsSize},
		},
	})
	if err != nil {
		return fmt.Errorf("create no-clip bind group: %w", err)
	}
	s.noClipBindGroup = bg
	return nil
}

// getClipBindGroup returns a bind group for the given ClipParams. If params
// is nil, returns the shared no-clip bind group. Otherwise, allocates from
// a pool of per-frame clip uniform buffers.
func (s *GPURenderSession) getClipBindGroup(params *ClipParams) (hal.BindGroup, error) {
	if params == nil {
		return s.noClipBindGroup, nil
	}

	// Reuse from pool if available.
	idx := s.clipPoolUsed
	s.clipBytesScratch = params.BytesInto(s.clipBytesScratch)
	// Each clip owns its bytes until the queue drains: GLES stages
	// WriteBuffer payloads by reference and reads them at Submit, so handing
	// the shared scratch to several pool buffers made every clip read the
	// last group's rect.
	clipData := append([]byte(nil), s.clipBytesScratch...)
	if idx < len(s.clipUniformPool) {
		// Reuse existing buffer, just update its contents.
		if err := s.queueWriteBuffer(s.clipUniformPool[idx], 0, clipData); err != nil {
			return nil, fmt.Errorf("write clip uniform: %w", err)
		}
		s.clipPoolUsed++
		return s.clipBindPool[idx], nil
	}

	// Grow pool: create new buffer and bind group.
	buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: fmt.Sprintf("clip_uniform_%d", idx),
		Size:  clipParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		return nil, fmt.Errorf("create clip uniform buffer: %w", err)
	}
	if err := s.queueWriteBuffer(buf, 0, clipData); err != nil {
		buf.Destroy()
		return nil, fmt.Errorf("write clip uniform: %w", err)
	}
	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  fmt.Sprintf("clip_bind_%d", idx),
		Layout: s.clipBindLayout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: buf, Offset: 0, Size: clipParamsSize},
		},
	})
	if err != nil {
		buf.Destroy()
		return nil, fmt.Errorf("create clip bind group: %w", err)
	}
	s.clipUniformPool = append(s.clipUniformPool, buf)
	s.clipBindPool = append(s.clipBindPool, bg)
	s.clipPoolUsed++
	return bg, nil
}

// Safe to call multiple times.
func (s *GPURenderSession) ensureMaskBindLayout() error {
	if s.maskBindLayout != nil {
		return nil
	}
	layout, err := createMaskBindGroupLayout(s.device, "session_mask_bind_layout")
	if err != nil {
		return fmt.Errorf("create mask bind layout: %w", err)
	}
	s.maskBindLayout = layout
	s.maskLayoutOwned = true
	return nil
}

func (s *GPURenderSession) ensureMaskDefaults() error {
	if s.noMaskBindGroup != nil {
		return nil
	}
	if s.device == nil {
		return fmt.Errorf("ensure mask defaults: nil device (session not bound)")
	}
	if err := s.ensureMaskBindLayout(); err != nil {
		return err
	}
	layout := s.maskBindLayout

	// 1x1 white R8 — samples as coverage 1.0 when mask_enabled=0 path still samples.
	tex, err := s.device.CreateTexture(&hal.TextureDescriptor{
		Label:         "convex_nomask_r8",
		Size:          hal.Extent3D{Width: 1, Height: 1, DepthOrArrayLayers: 1},
		MipLevelCount: 1, SampleCount: 1, Dimension: types.TextureDimension2D,
		Format: types.TextureFormatR8Unorm,
		Usage:  types.TextureUsageTextureBinding | types.TextureUsageCopyDst,
	})
	if err != nil {
		return fmt.Errorf("create no-mask texture: %w", err)
	}
	view, err := s.device.CreateTextureView(tex, &hal.TextureViewDescriptor{
		Label: "convex_nomask_view", Format: types.TextureFormatR8Unorm,
		Dimension: types.TextureViewDimension2D, Aspect: types.TextureAspectAll, MipLevelCount: 1,
	})
	if err != nil {
		tex.Destroy()
		return fmt.Errorf("create no-mask view: %w", err)
	}
	if err := s.queue.WriteTexture(
		&hal.ImageCopyTexture{Texture: tex, MipLevel: 0},
		[]byte{255},
		&hal.ImageDataLayout{BytesPerRow: 256, RowsPerImage: 1},
		&hal.Extent3D{Width: 1, Height: 1, DepthOrArrayLayers: 1},
	); err != nil {
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("upload no-mask texel: %w", err)
	}

	samp, err := s.device.CreateSampler(&hal.SamplerDescriptor{
		Label:        "convex_mask_samp",
		AddressModeU: types.AddressModeClampToEdge,
		AddressModeV: types.AddressModeClampToEdge,
		AddressModeW: types.AddressModeClampToEdge,
		MagFilter:    types.FilterModeNearest,
		MinFilter:    types.FilterModeNearest,
		MipmapFilter: types.MipmapFilterModeNearest,
	})
	if err != nil {
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create mask sampler: %w", err)
	}

	uOff := NoMaskParams()
	ubuf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "convex_nomask_uniform",
		Size:  maskParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create no-mask uniform: %w", err)
	}
	if err := s.queue.WriteBuffer(ubuf, 0, uOff.Bytes()); err != nil {
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("write no-mask uniform: %w", err)
	}

	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "convex_nomask_bg",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, TextureView: view},
			{Binding: 1, Sampler: samp},
			{Binding: 2, Buffer: ubuf, Offset: 0, Size: maskParamsSize},
		},
	})
	if err != nil {
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create no-mask bind group: %w", err)
	}

	// Enabled mask uniform (reused; view changes per frame).
	uOn := &MaskParams{Enabled: 1}
	ubufOn, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "convex_mask_on_uniform",
		Size:  maskParamsSize,
		Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
	})
	if err != nil {
		bg.Destroy()
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("create mask-on uniform: %w", err)
	}
	if err := s.queue.WriteBuffer(ubufOn, 0, uOn.Bytes()); err != nil {
		ubufOn.Destroy()
		bg.Destroy()
		ubuf.Destroy()
		samp.Destroy()
		view.Destroy()
		tex.Destroy()
		return fmt.Errorf("write mask-on uniform: %w", err)
	}

	s.noMaskTex = tex
	s.noMaskView = view
	s.maskSampler = samp
	s.noMaskUniform = ubuf
	s.noMaskBindGroup = bg
	s.maskUniform = ubufOn
	s.maskBindGroup = bg
	s.maskBGOwned = false
	return nil
}

// When shared has an active MaskAware R8 texture, cover shaders sample it inline.
func (s *GPURenderSession) PrepareFrameMask(shared *GPUShared) error {
	if err := s.ensureMaskDefaults(); err != nil {
		return err
	}
	// Drop previous owned active BG (not the shared noMask one).
	if s.maskBGOwned && s.maskBindGroup != nil && s.maskBindGroup != s.noMaskBindGroup {
		s.maskBindGroup.Destroy()
	}
	s.maskBindGroup = s.noMaskBindGroup
	s.maskBGOwned = false

	if shared == nil {
		return nil
	}
	view, ok := shared.MaskTextureView()
	if !ok || view == nil {
		return nil
	}
	layout := s.maskBindLayout
	if layout == nil {
		return nil
	}
	bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "frame_mask_active_bg",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, TextureView: view},
			{Binding: 1, Sampler: s.maskSampler},
			{Binding: 2, Buffer: s.maskUniform, Offset: 0, Size: maskParamsSize},
		},
	})
	if err != nil {
		return fmt.Errorf("create active mask bind group: %w", err)
	}
	s.maskBindGroup = bg
	s.maskBGOwned = true
	return nil
}

func (s *GPURenderSession) frameMaskBindGroup() hal.BindGroup {
	if s.maskBindGroup != nil {
		return s.maskBindGroup
	}
	return s.noMaskBindGroup
}

func (s *GPURenderSession) releaseMaskResources() {
	if s.maskBGOwned && s.maskBindGroup != nil && s.maskBindGroup != s.noMaskBindGroup {
		s.maskBindGroup.Destroy()
	}
	s.maskBindGroup = nil
	s.maskBGOwned = false
	if s.maskLayoutOwned && s.maskBindLayout != nil {
		s.maskBindLayout.Destroy()
		s.maskBindLayout = nil
	} else {
		// Borrowed from GPUShared (see clip layout above).
		s.maskBindLayout = nil
	}
	s.maskLayoutOwned = false
	if s.noMaskBindGroup != nil {
		s.noMaskBindGroup.Destroy()
		s.noMaskBindGroup = nil
	}
	if s.noMaskUniform != nil {
		s.noMaskUniform.Destroy()
		s.noMaskUniform = nil
	}
	if s.maskUniform != nil {
		s.maskUniform.Destroy()
		s.maskUniform = nil
	}
	if s.maskSampler != nil {
		s.maskSampler.Destroy()
		s.maskSampler = nil
	}
	if s.noMaskView != nil {
		s.noMaskView.Destroy()
		s.noMaskView = nil
	}
	if s.noMaskTex != nil {
		s.noMaskTex.Destroy()
		s.noMaskTex = nil
	}
}

func (s *GPURenderSession) ClipBindLayout() hal.BindGroupLayout {
	return s.clipBindLayout
}

// ensureTextPipeline creates the MSDF text pipeline on demand. Called only
// when text batches are present. Returns error if shader compilation fails.
func (s *GPURenderSession) ensureTextPipeline() error {
	if s.textPipeline == nil {
		s.textPipeline = NewMSDFTextPipeline(s.device, s.queue, s.sampleCount)
		s.textPipeline.colorFormat = s.colorFormat
	}
	s.textPipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.textPipeline.ensurePipelineWithStencil(); err != nil {
		return fmt.Errorf("text pipeline: %w", err)
	}
	return nil
}

// ensureTextBatchPools grows the bind group/view pools to at
// least n entries. Uniforms ride the shared slab (no per-batch buffers);
// bind groups address slab slots by offset. Existing entries are preserved.
func (s *GPURenderSession) ensureTextBatchPools(n int) {
	for len(s.textBindGroups) < n {
		s.textBindGroups = append(s.textBindGroups, nil) // bind group created lazily
		s.textBGViews = append(s.textBGViews, nil)
	}
}

// ensureTextUniformSlab grows the shared batch-uniform slab (image slab
// parity: one buffer, 256B stride, one upload). Legacy per-batch uniform
// buffers are retired once; bind groups are invalidated on slab recreate
// (offsets point into the old slab).
func (s *GPURenderSession) ensureTextUniformSlab(n int) error {
	need := uint64(n) * textUniformSlotStride //nolint:gosec // bounded by batch count
	if n > 0 && (s.textUniformSlab == nil || s.textUniformSlabCap < need) {
		if s.textUniformSlab != nil {
			s.RetireBuffer(s.textUniformSlab) // grow fix
			s.textUniformSlab = nil
		}
		alloc := need * 2
		if alloc < textUniformSlotStride*16 {
			alloc = textUniformSlotStride * 16
		}
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: "text_uniform_slab",
			Size:  alloc,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			s.textUniformSlab = nil
			s.textUniformSlabCap = 0
			return fmt.Errorf("create text uniform slab: %w", err)
		}
		s.textUniformSlab = buf
		s.textUniformSlabCap = alloc
		s.textUniformLastValid = false
		// Bind groups hold offsets into the old slab — drop them.
		for i, bg := range s.textBindGroups {
			if bg != nil {
				s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, bg)
				s.textBindGroups[i] = nil
			}
		}
		for i := range s.textBGViews {
			s.textBGViews[i] = nil
		}
	}
	// Retire legacy per-batch uniform buffers once: bind groups now
	// address the slab, so these would leak.
	if len(s.textUniformBufs) > 0 {
		for _, buf := range s.textUniformBufs {
			if buf != nil {
				s.RetireBuffer(buf)
			}
		}
		s.textUniformBufs = nil
	}
	return nil
}

// invalidateTextBindGroups destroys all cached text bind groups so they are
// recreated with updated buffer references.
func (s *GPURenderSession) invalidateTextBindGroups() {
	for i, bg := range s.textBindGroups {
		if bg != nil {
			bg.Destroy()
			s.textBindGroups[i] = nil
		}
	}
	for i := range s.textBGViews {
		s.textBGViews[i] = nil
	}
}

// SetTextAtlasPages updates the MSDF atlas page views for this session.
// Pages are non-owning references — textures are owned by GPUShared and
// shared across sessions. Bind groups are invalidated only when the page
// set actually changes: each page keeps a persistent texture, so the view
// identity is stable across data uploads.
//
// Call this after uploading atlas data to the GPU (e.g., from
// GPURenderContext.syncTextAtlases).
func (s *GPURenderSession) SetTextAtlasPages(views map[int]hal.TextureView) {
	if sameTextAtlasViews(s.textAtlasViews, views) {
		return
	}
	s.textAtlasViews = views
	s.invalidateTextBindGroups()
}

func sameTextAtlasViews(a, b map[int]hal.TextureView) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// TextPipelineRef returns the MSDF text pipeline. It is lazily created by
// ensurePipelines, so may be nil before RenderFrame is called.
func (s *GPURenderSession) TextPipelineRef() *MSDFTextPipeline {
	return s.textPipeline
}

// SetTextPipeline sets an external MSDF text pipeline for the session to use.
// The session does not own the pipeline and will not destroy it.
func (s *GPURenderSession) SetTextPipeline(p *MSDFTextPipeline) {
	s.textPipeline = p
}

func (c *gpuTexBGSlotCache) getOrCreate(
	device hal.Device,
	layout hal.BindGroupLayout,
	uniform hal.Buffer,
	uniformOffset uint64,
	texView hal.TextureView,
	sampler hal.Sampler,
	pendingRelease *[]hal.BindGroup,
) (hal.BindGroup, error) {
	if c == nil || device == nil || layout == nil || uniform == nil || texView == nil || sampler == nil {
		return nil, fmt.Errorf("gpu tex bg: nil arg")
	}
	if os.Getenv("WR_NO_BGCACHE") != "1" {
		for i := range c.entries {
			if c.entries[i].view == texView && c.entries[i].bg != nil {
				return c.entries[i].bg, nil
			}
		}
	}
	bg, err := device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "gpu_tex_bind_cached",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: uniform, Offset: uniformOffset, Size: imageUniformSize},
			{Binding: 1, TextureView: texView},
			{Binding: 2, Sampler: sampler},
		},
	})
	if err != nil {
		return nil, err
	}
	slot := c.next % len(c.entries)
	c.next++
	if old := c.entries[slot].bg; old != nil && pendingRelease != nil {
		// Defer release until after Submit (BG may still be referenced by in-flight CB).
		*pendingRelease = append(*pendingRelease, old)
	}
	c.entries[slot].view = texView
	c.entries[slot].bg = bg
	return bg, nil
}

// getOrCreateYUV builds the YUV bind group (uniform + Y + UV + sampler)
// for one video plane draw. Same 4-slot cache shape as getOrCreate; the
// key is the Y view identity (one draw per video quad, no cross-draw
// sharing). Nil-safe: any missing arg errors to the CPU fallback.
func (c *gpuTexBGSlotCache) getOrCreateYUV(
	device hal.Device,
	layout hal.BindGroupLayout,
	uniform hal.Buffer,
	uniformOffset uint64,
	yView, uvView hal.TextureView,
	sampler hal.Sampler,
	pendingRelease *[]hal.BindGroup,
) (hal.BindGroup, error) {
	if c == nil || device == nil || layout == nil || uniform == nil || yView == nil || uvView == nil || sampler == nil {
		return nil, fmt.Errorf("gpu yuv bg: nil arg")
	}
	for i := range c.entries {
		if c.entries[i].view == yView && c.entries[i].bg != nil {
			return c.entries[i].bg, nil
		}
	}
	bg, err := device.CreateBindGroup(&hal.BindGroupDescriptor{
		Label:  "video_yuv_bind_cached",
		Layout: layout,
		Entries: []hal.BindGroupEntry{
			{Binding: 0, Buffer: uniform, Offset: uniformOffset, Size: imageUniformSize},
			{Binding: 1, TextureView: yView},
			{Binding: 2, TextureView: uvView},
			{Binding: 3, Sampler: sampler},
		},
	})
	if err != nil {
		return nil, err
	}
	slot := c.next % len(c.entries)
	c.next++
	if old := c.entries[slot].bg; old != nil && pendingRelease != nil {
		*pendingRelease = append(*pendingRelease, old)
	}
	c.entries[slot].view = yView
	c.entries[slot].bg = bg
	return bg, nil
}

func (c *gpuTexBGSlotCache) releaseAll() {
	if c == nil {
		return
	}
	for i := range c.entries {
		if c.entries[i].bg != nil {
			c.entries[i].bg.Destroy()
			c.entries[i].bg = nil
		}
		c.entries[i].view = nil
	}
	c.next = 0
}

func (s *GPURenderSession) gpuTexBGCacheCount() int {
	if s == nil {
		return 0
	}
	n := 0
	for i := range s.gpuTexBGCaches {
		for j := range s.gpuTexBGCaches[i].entries {
			if s.gpuTexBGCaches[i].entries[j].bg != nil {
				n++
			}
		}
	}
	return n
}

// queueWriteBufferSkipped records a fingerprint-skipped upload in the
// submit-path stats so retained second-flush counters stay honest: the
// bytes were logically produced this frame, only the native call was
// elided (Skia upload-skip parity in accounting).
func (s *GPURenderSession) queueWriteBufferSkipped(n int) {
	s.lastSubmitStats.WriteBuffers++
	s.lastSubmitStats.WriteBytes += int64(n)
}

func (s *GPURenderSession) queueWriteBuffer(buf hal.Buffer, offset uint64, data []byte) error {
	s.lastSubmitStats.WriteBuffers++
	s.lastSubmitStats.WriteBytes += int64(len(data))
	return s.queue.WriteBuffer(buf, offset, data)
}

// ensureGlyphMaskPipeline creates the glyph mask pipeline on demand. Called
// only when glyph mask batches are present. If hasLCD is true, also creates
// the LCD pipeline variant for ClearType rendering.
func (s *GPURenderSession) ensureGlyphMaskPipeline(hasLCD bool) error {
	if s.glyphMaskPipeline == nil {
		s.glyphMaskPipeline = NewGlyphMaskPipeline(s.device, s.queue, s.sampleCount)
		s.glyphMaskPipeline.colorFormat = s.colorFormat
	}
	s.glyphMaskPipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.glyphMaskPipeline.ensurePipelineWithStencil(); err != nil {
		return fmt.Errorf("glyph mask pipeline: %w", err)
	}
	if hasLCD {
		if err := s.glyphMaskPipeline.ensureLCDPipelineWithStencil(); err != nil {
			slogger().Warn("glyph mask LCD pipeline init failed, falling back to grayscale", "err", err)
			// Non-fatal: LCD batches will render with the grayscale pipeline.
		}
	}
	return nil
}

// ensureColorGlyphPipeline creates the RGBA color glyph pipeline on demand.
// Called only when color glyph batches are present.
func (s *GPURenderSession) ensureColorGlyphPipeline() error {
	if s.glyphMaskPipeline == nil {
		s.glyphMaskPipeline = NewGlyphMaskPipeline(s.device, s.queue, s.sampleCount)
		s.glyphMaskPipeline.colorFormat = s.colorFormat
	}
	s.glyphMaskPipeline.SetClipBindLayout(s.clipBindLayout)
	if err := s.glyphMaskPipeline.ensureColorPipelineWithStencil(); err != nil {
		return fmt.Errorf("glyph color pipeline: %w", err)
	}
	return nil
}

// ensureGlyphMaskBatchPools grows the uniform buffer and bind group pools to
// at least n entries. Existing entries are preserved. Uses glyphMaskLCDUniformSize
// (96 bytes) for all buffers so they work for both grayscale and LCD modes.
func (s *GPURenderSession) ensureGlyphMaskBatchPools(n int) {
	for len(s.glyphMaskUniformBufs) < n {
		buf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
			Label: fmt.Sprintf("session_glyph_mask_uniform_%d", len(s.glyphMaskUniformBufs)),
			Size:  glyphMaskLCDUniformSize,
			Usage: types.BufferUsageUniform | types.BufferUsageCopyDst,
		})
		if err != nil {
			slogger().Warn("failed to create glyph mask uniform buffer", "err", err)
			return
		}
		s.glyphMaskUniformBufs = append(s.glyphMaskUniformBufs, buf)
		s.glyphMaskBindGroups = append(s.glyphMaskBindGroups, nil) // bind group created lazily
	}
}

// glyphMaskPendingView stores an atlas view for deferred bind group creation.
// Bind groups must be created AFTER pipeline stabilization (ensureClipBindLayout
// may trigger destroyPipeline → uniformLayout released → stale bind groups).
// on llvmpipe (strict), stale bind groups cause text to be invisible.
type glyphMaskPendingView struct {
	batchIndex int
	atlasView  hal.TextureView
	isLCD      bool
	isColor    bool
}

// SetGlyphMaskAtlasView records an atlas view for deferred bind group creation.
// The actual bind group is created in materializeGlyphMaskBindGroups() which runs
// AFTER pipeline stabilization inside RenderFrameGrouped/RenderFrame. This prevents
// the stale bind group bug where destroyPipeline releases uniformLayout but bind
// groups still reference the old layout.
func (s *GPURenderSession) SetGlyphMaskAtlasView(batchIndex int, atlasView hal.TextureView, isLCD bool) {
	s.setGlyphAtlasView(batchIndex, atlasView, isLCD, false)
}

// SetColorGlyphAtlasView records an RGBA color atlas view for a color batch.
// Same deferred bind group contract as SetGlyphMaskAtlasView.
func (s *GPURenderSession) SetColorGlyphAtlasView(batchIndex int, atlasView hal.TextureView) {
	s.setGlyphAtlasView(batchIndex, atlasView, false, true)
}

func (s *GPURenderSession) setGlyphAtlasView(batchIndex int, atlasView hal.TextureView, isLCD, isColor bool) {
	if atlasView == nil {
		slogger().Warn("SetGlyphMaskAtlasView: nil atlas view", "batchIndex", batchIndex)
		return
	}
	for i := range s.glyphMaskPendingViews {
		if s.glyphMaskPendingViews[i].batchIndex == batchIndex {
			s.glyphMaskPendingViews[i] = glyphMaskPendingView{
				batchIndex: batchIndex,
				atlasView:  atlasView,
				isLCD:      isLCD,
				isColor:    isColor,
			}
			return
		}
	}
	s.glyphMaskPendingViews = append(s.glyphMaskPendingViews, glyphMaskPendingView{
		batchIndex: batchIndex,
		atlasView:  atlasView,
		isLCD:      isLCD,
		isColor:    isColor,
	})
}

// materializeGlyphMaskBindGroups creates bind groups from pending atlas views.
// Must be called AFTER pipeline stabilization (ensureGlyphMaskPipeline with
// final clip layout).
func (s *GPURenderSession) materializeGlyphMaskBindGroups() {
	if len(s.glyphMaskPendingViews) == 0 || s.glyphMaskPipeline == nil {
		return
	}

	for _, pv := range s.glyphMaskPendingViews {
		s.ensureGlyphMaskBatchPools(pv.batchIndex + 1)
		if pv.batchIndex >= len(s.glyphMaskBindGroups) {
			continue
		}

		layout := s.glyphMaskPipeline.uniformLayout
		uniformSize := uint64(glyphMaskUniformSize)
		sampler := s.glyphMaskPipeline.sampler
		if pv.isLCD && s.glyphMaskPipeline.lcdUniformLayout != nil {
			layout = s.glyphMaskPipeline.lcdUniformLayout
			uniformSize = glyphMaskLCDUniformSize
		}
		if pv.isColor {
			// Same 80B uniform layout; linear sampler for scaled bitmaps.
			if s.glyphMaskPipeline.colorSampler != nil {
				sampler = s.glyphMaskPipeline.colorSampler
			}
		}

		for len(s.glyphMaskBGViews) <= pv.batchIndex {
			s.glyphMaskBGViews = append(s.glyphMaskBGViews, nil)
			s.glyphMaskBGIsLCD = append(s.glyphMaskBGIsLCD, false)
		}
		prev := s.glyphMaskBindGroups[pv.batchIndex]
		if prev != nil && s.glyphMaskBGViews[pv.batchIndex] == pv.atlasView && s.glyphMaskBGIsLCD[pv.batchIndex] == pv.isLCD {
			// Uniform buffer contents change in place; atlas view stable → reuse BG.
			continue
		}
		bg, err := s.device.CreateBindGroup(&hal.BindGroupDescriptor{
			Label:  fmt.Sprintf("session_glyph_mask_bind_%d", pv.batchIndex),
			Layout: layout,
			Entries: []hal.BindGroupEntry{
				{Binding: 0, Buffer: s.glyphMaskUniformBufs[pv.batchIndex], Offset: 0, Size: uniformSize},
				{Binding: 1, TextureView: pv.atlasView},
				{Binding: 2, Sampler: sampler},
			},
		})
		if err != nil {
			slogger().Warn("failed to create glyph mask bind group", "index", pv.batchIndex, "err", err)
			continue
		}
		if prev != nil {
			s.pendingBindGroupRelease = append(s.pendingBindGroupRelease, prev)
		}
		s.glyphMaskBindGroups[pv.batchIndex] = bg
		s.glyphMaskBGViews[pv.batchIndex] = pv.atlasView
		s.glyphMaskBGIsLCD[pv.batchIndex] = pv.isLCD
	}
	s.glyphMaskPendingViews = nil
}
