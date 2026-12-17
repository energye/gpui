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
	"image"
	"unsafe"

	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
)

// Flush dispatches all pending commands for this context via the render session.
// FlushOffscreen flushes pending GPU ops into an offscreen isolation RT
// (saveLayer layer view / effect publish view) instead of the window surface.
// The compositor clears offscreen targets transparent; an opaque clear would
// paint a fresh layer RT opaque black under its first composite blit (nested
// isolation). The renderer picks this entry when the flush view is one of its
// offscreen RTs; surface presents keep Flush.
func (rc *GPURenderContext) FlushOffscreen(target render.GPURenderTarget) error {
	if rc == nil {
		return fmt.Errorf("FlushOffscreen: nil context")
	}
	if rc.session != nil {
		rc.session.SetOffscreenBlitTarget(true)
		defer rc.session.SetOffscreenBlitTarget(false)
	}
	prevOffscreen := rc.offscreenFlush
	rc.offscreenFlush = true
	defer func() { rc.offscreenFlush = prevOffscreen }()
	return rc.Flush(target)
}

// FlushOffscreenBase is FlushOffscreen for an effect-publish RT that stands in
// for the base surface: advanced pops whose destination is the base must
// resolve into this RT instead of being kept for a later surface flush.
func (rc *GPURenderContext) FlushOffscreenBase(target render.GPURenderTarget) error {
	if rc == nil {
		return fmt.Errorf("FlushOffscreenBase: nil context")
	}
	prevBase := rc.offscreenBase
	rc.offscreenBase = true
	defer func() { rc.offscreenBase = prevBase }()
	return rc.FlushOffscreen(target)
}

// ensureSessionForAdvancedResolve builds the lazily-created session before
// Flush's pending==0 / advanced-layer early return. resolvePendingAdvancedLayers
// needs a live session for two things: replaying rc.seededViews via
// MarkColorContent (so the effect RT's render pass LOADS the CPU-painted base
// instead of clearing it) and enqueueing the dual-tex leading submit. Without
// this, the effect-publish path ran the entire resolve with session==nil
// the seed mark was dropped (LoadOpClear wiped the red base → black RT) and
// the dual-tex blend command buffer was discarded (multiply never landed).
func (rc *GPURenderContext) ensureSessionForAdvancedResolve() {
	if rc == nil || rc.session != nil || rc.shared == nil {
		return
	}
	rc.shared.mu.Lock()
	device := rc.shared.device
	queue := rc.shared.queue
	reg := rc.shared.resReg
	surface := rc.shared.surfaceCacheLocked()
	direct := rc.shared.directSubmitLocked()
	gen := rc.shared.deviceGen
	sdf := rc.shared.sdfRenderPipeline
	convex := rc.shared.convexRenderer
	stencil := rc.shared.stencilRenderer
	rc.shared.mu.Unlock()
	if device == nil || queue == nil {
		return
	}
	sc := rc.shared.SampleCount()
	if rc.preferSampleCount1 {
		sc = 1
	}
	rc.session = NewGPURenderSessionWithRegistry(device, queue, sc, reg, surface)
	rc.session.SetDirectSubmit(direct)
	for _, v := range rc.seededViews {
		rc.session.MarkColorContent(v)
	}
	rc.session.SetTextureOOMHook(func() { rc.shared.RequestMSAADowngrade() })
	rc.deviceGen = gen
	if rc.preferSampleCount1 {
		rc.session.MarkOwnsShapePipelines()
	} else {
		rc.session.SetSDFPipeline(sdf)
		rc.session.SetConvexRenderer(convex)
		rc.session.SetStencilRenderer(stencil)
	}
	rc.session.submitLock = &rc.shared.submitMu
}

func (rc *GPURenderContext) Flush(target render.GPURenderTarget) error { //nolint:cyclop,gocognit,gocyclo,funlen // sequential resource setup + group dispatch
	// Track View-nil flushes that consume pending into pixmap Data so filter
	// graphs can seed from the full surface (advanced blend mid-flush).
	hadPending := rc.PendingCount() > 0
	viewNil := target.View.IsNil()
	targetFormat := rc.flushTargetFormat(target)
	defer func() {
		// After a successful encode path, pending queues are cleared. If we had
		// work and targeted the CPU-backed surface, pixmap Data is authoritative.
		if hadPending && viewNil && rc.PendingCount() == 0 {
			rc.flushedPendingToData = true
		}
	}()
	// restore present-deferred parent draws.
	// Base/CPU FlushGPU uses View-nil targets — must unstash here or white/cyan
	// base draws remain stashed forever and advanced layer resolve sees black.
	if target.View.IsNil() && rc.presentStash.active {
		rc.unstashPresentPending()
	}
	// Layer RTs also carry a non-nil View; never inject the stash into a layer
	// self-flush (pendingTarget matches the layer View being flushed).
	// layer self-flush while parent is present-stashed can encode+enqueue
	// and coalesce with Present (or the next surface Submit) instead of a mid-frame
	// Queue.Submit per PopLayer (PKS Screen+Multiply ~2 extra submits/frame).
	opt21DeferLayerSubmit := false
	if !target.View.IsNil() && rc.presentStash.active {
		layerSelfFlush := rc.hasPendingTarget && !rc.pendingTarget.View.IsNil() && sameTarget(&rc.pendingTarget, &target)
		if layerSelfFlush {
			opt21DeferLayerSubmit = true
		} else if !rc.hasPendingTarget || rc.pendingTarget.View.IsNil() {
			rc.unstashPresentPending()
		}
	}
	pending := rc.PendingCount()

	if pending == 0 {
		return rc.flushNoPending(target)
	}

	textEng, glyphEng, sessErr := rc.ensureFlushSession(targetFormat, target)
	if sessErr != nil {
		return sessErr
	}

	if err := rc.seedFlushView(target); err != nil {
		return err
	}

	// Propagate per-frame anti-aliasing state to session.
	rc.session.antiAlias = rc.antiAlias

	// Transfer per-context frame tracking to session before rendering.
	rc.session.SetFrameState(rc.frameRendered, rc.lastView)

	// Build scissor groups from the timeline.
	// Pending queues are reset only AFTER atlas sync + RenderFrameGrouped so
	// sub-slices remain valid for the whole encode/submit path.
	groups := rc.buildScissorGroups()
	rc.hasPendingTarget = false
	rc.sceneStats = render.SceneStats{}

	// Collect all text and glyph mask batches for atlas sync without extra copies
	// when a single group owns the full pending text/glyph queues.
	var allTextBatches []TextBatch
	var allGlyphMaskBatches []GlyphMaskBatch
	if len(groups) == 1 {
		allTextBatches = groups[0].TextBatches
		allGlyphMaskBatches = groups[0].GlyphMaskBatches
	} else {
		for i := range groups {
			allTextBatches = append(allTextBatches, groups[i].TextBatches...)
			allGlyphMaskBatches = append(allGlyphMaskBatches, groups[i].GlyphMaskBatches...)
		}
	}

	rc.syncFlushAtlases(groups, allTextBatches, allGlyphMaskBatches, textEng, glyphEng)

	// Two-pass LCD needs real destination colors on the GPU. On the first
	// frame LoadOpClear is transparent; upload the CPU pixmap (ClearWithColor
	// background) as base layer so darken+add samples correct dest.
	hasLCDBatch := false
	for i := range allGlyphMaskBatches {
		if allGlyphMaskBatches[i].IsLCD {
			hasLCDBatch = true
			break
		}
	}
	lcdDestRelease := rc.ensureLCDDestBase(target, hasLCDBatch)
	if lcdDestRelease != nil {
		defer lcdDestRelease()
	}

	baseLayer := rc.baseLayer
	rc.baseLayer = nil

	// bind full-surface R8 mask for convex cover-inline sampling when active.
	if err := rc.session.PrepareFrameMask(rc.shared); err != nil {
		slogger().Warn("prepare frame mask failed", "err", err)
	}

	surfaceView := target.View
	useScratch, frameEnc, singleSubmit := rc.prepareFlushScratch(target, surfaceView)

	// defer mid-frame layer RT Submit into lead queue (no sharedEncoder).
	// Clear immediately after encode so nested resolve/blit paths still submit.
	if opt21DeferLayerSubmit && rc.session != nil && rc.sharedEncoder == nil {
		rc.session.SetDeferSurfaceSubmit(true)
	}
	// Pin the presentation target for this flush: in an offscreen session only
	// this view may persist across frames. Layer/effect RT self-flushes
	// (rc.offscreenFlush) and nested passes must not (第一件 regression
	// persisting them made layer passes LoadOpLoad and double-blend).
	if !rc.offscreenFlush && rc.session.IsOffscreenSession() && !target.View.IsNil() {
		rc.session.SetPresentTargetView(extractTextureView(target.View))
	}
	err := rc.session.RenderFrameGrouped(target, groups, baseLayer, rc.sharedEncoder)
	rc.session.SetPresentTargetView(nil)
	if opt21DeferLayerSubmit && rc.session != nil {
		rc.session.SetDeferSurfaceSubmit(false)
	}
	if err != nil {
		total := 0
		for i := range groups {
			total += len(groups[i].SDFShapes) + len(groups[i].ConvexCommands) + len(groups[i].StencilPaths) +
				len(groups[i].ImageCommands) + len(groups[i].TextBatches) + len(groups[i].GlyphMaskBatches)
		}
		slogger().Warn("render session error",
			"groups", len(groups), "totalItems", total, "err", err)
	}
	// Base pass (including HUD/text) is encoded. Sync session frame state so a
	// nested resolve Flush uses LoadOpLoad instead of clearing scratch.
	// Then drop base command lists — resolve only submits blend composite blits.
	// Re-encoding the full scene in resolve was wiping HUD text: outer Flush had
	// forced rc.frameRendered=false for scratch, and nested Flush restored that
	// Clear state even after the base pass had already painted text.
	if rc.session != nil {
		rc.frameRendered, rc.lastView = rc.session.FrameState()
	}
	if err == nil && len(rc.pendingAdvancedLayers) > 0 {
		rc.dropEncodedPendingCommands()
		if aerr := rc.resolvePendingAdvancedLayersEnc(target, frameEnc); aerr != nil {
			err = aerr
			// dual-tex failure: fall back to non-single-submit residual path.
			singleSubmit = false
		}
	}
	if blitErr := rc.blitScratchToSurface(target, surfaceView, useScratch, &frameEnc, &singleSubmit); blitErr != nil {
		err = blitErr
	}
	rc.releaseBrushCoverResults()
	rc.clearFlushPending()

	// Read back frame tracking from session.
	rc.frameRendered, rc.lastView = rc.session.FrameState()

	return err
}

// DiscardPending drops queued draw work that was never encoded. Idle presents
// run the draw callback before the damage plan decides there is nothing to
// present; the queue must not be stranded across frames (a frozen retained
// window then grows pendingGPUTextureCommands forever). The next frame
// re-queues from scratch.
func (rc *GPURenderContext) DiscardPending() {
	if rc == nil {
		return
	}
	for i := range rc.pendingAdvancedLayers {
		if rel := rc.pendingAdvancedLayers[i].release; rel != nil {
			rel()
		}
	}
	rc.pendingAdvancedLayers = nil
	rc.dropEncodedPendingCommands()
	rc.drainLayerReleaseHold()
}

// dropEncodedPendingCommands clears base draw queues after they have been
// consumed by RenderFrameGrouped. Keeps pendingAdvancedLayers and layer holds.
// Used so advanced-blend resolve only encodes composite blits (LoadOpLoad).
func (rc *GPURenderContext) dropEncodedPendingCommands() {
	if rc == nil {
		return
	}
	clear(rc.pendingShapes)
	clear(rc.pendingConvexCommands)
	clear(rc.pendingStencilPaths)
	clear(rc.pendingImageCommands)
	clear(rc.pendingGPUTextureCommands)
	clear(rc.pendingTextBatches)
	clear(rc.pendingGlyphMaskBatches)
	clear(rc.scissorSegments)
	rc.pendingShapes = rc.pendingShapes[:0]
	rc.pendingConvexCommands = rc.pendingConvexCommands[:0]
	rc.convexMeshPts = rc.convexMeshPts[:0]
	rc.convexMeshVCs = rc.convexMeshVCs[:0]
	rc.convexMeshPacked = rc.convexMeshPacked[:0]
	rc.convexMeshIdx = rc.convexMeshIdx[:0]
	rc.pendingStencilPaths = rc.pendingStencilPaths[:0]
	rc.pendingImageCommands = rc.pendingImageCommands[:0]
	rc.pendingGPUTextureCommands = rc.pendingGPUTextureCommands[:0]
	rc.pendingTextBatches = rc.pendingTextBatches[:0]
	rc.pendingGlyphMaskBatches = rc.pendingGlyphMaskBatches[:0]
	rc.glyphMaskQuadStore = rc.glyphMaskQuadStore[:0]
	rc.scissorSegments = rc.scissorSegments[:0]
	rc.baseLayer = nil
	rc.hasPendingTarget = false
	rc.textBatchSealed = true
	rc.glyphBatchSealed = true
}

// QueueAdvancedLayerComposite defers a PopLayer advanced blend until Flush has a
// live destination View (PresentFrame surface). Keeps src RT alive via release.
func (rc *GPURenderContext) QueueAdvancedLayerComposite(
	srcView gpucontext.TextureView, srcW, srcH int,
	damage image.Rectangle, mode render.BlendMode, opacity float64,
	dstView gpucontext.TextureView, release func(),
	linear bool,
) {
	if rc == nil || srcView.IsNil() {
		if release != nil {
			release()
		}
		return
	}
	rc.pendingAdvancedLayers = append(rc.pendingAdvancedLayers, pendingAdvancedLayer{
		srcView: srcView,
		srcW:    srcW,
		srcH:    srcH,
		damage:  damage,
		mode:    mode,
		opacity: opacity,
		linear:  linear,
		dstView: dstView,
		release: release,
	})
}

// ensureFrameScratch allocates/resizes a BGRA intermediate for advanced blend dest sampling.
func (rc *GPURenderContext) ensureFrameScratch(w, h int) error {
	if rc == nil || w <= 0 || h <= 0 {
		return render.ErrFallbackToCPU
	}
	if rc.frameScratchTex != nil && rc.frameScratchW == w && rc.frameScratchH == h && rc.frameScratchView != nil {
		return nil
	}
	if rc.frameScratchView != nil || rc.frameScratchTex != nil {
		// defer the release — the old scratch may still be referenced by
		// commands queued this frame; the session releases it at the next safe
		// point (BeginFrame / drainQueue), same as prevCmdBufs.
		if rc.session != nil {
			rc.session.RetireTexture(rc.frameScratchTex, rc.frameScratchView)
		} else {
			if rc.frameScratchView != nil {
				rc.frameScratchView.Destroy()
			}
			if rc.frameScratchTex != nil {
				rc.frameScratchTex.Destroy()
			}
		}
		rc.frameScratchView = nil
		rc.frameScratchTex = nil
	}
	rc.shared.mu.Lock()
	device := rc.shared.device
	rc.shared.mu.Unlock()
	if device == nil {
		return render.ErrFallbackToCPU
	}
	usage := types.TextureUsageRenderAttachment | types.TextureUsageCopySrc | types.TextureUsageCopyDst | types.TextureUsageTextureBinding
	tex, err := device.CreateTexture(&hal.TextureDescriptor{
		Label:         "adv_blend_frame_scratch",
		Size:          hal.Extent3D{Width: uint32(w), Height: uint32(h), DepthOrArrayLayers: 1}, //nolint:gosec
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     types.TextureDimension2D,
		Format:        types.TextureFormatBGRA8Unorm,
		Usage:         usage,
	})
	if err != nil {
		return err
	}
	view, err := device.CreateTextureView(tex, &hal.TextureViewDescriptor{
		Label:         "adv_blend_frame_scratch_view",
		Format:        types.TextureFormatBGRA8Unorm,
		Dimension:     types.TextureViewDimension2D,
		Aspect:        types.TextureAspectAll,
		MipLevelCount: 1,
	})
	if err != nil {
		tex.Destroy()
		return err
	}
	rc.frameScratchTex = tex
	rc.frameScratchView = view
	rc.frameScratchW, rc.frameScratchH = w, h
	return nil
}

// EnsureCompositeSurface allocates/resizes the persistent composite
// surface for backends whose swapchain does not preserve its back buffer
// (wgpu-native rotates images). recreated=true means the texture was
// (re)allocated — content is undefined and the caller must clear the
// composite-validity gate so the next composite runs full and re-seeds it.
func (rc *GPURenderContext) EnsureCompositeSurface(w, h int) (gpucontext.TextureView, bool, error) {
	if rc == nil || w <= 0 || h <= 0 {
		return gpucontext.TextureView{}, false, render.ErrFallbackToCPU
	}
	if rc.compSurfaceTex != nil && rc.compSurfaceW == w && rc.compSurfaceH == h && rc.compSurfaceView != nil {
		return packView(rc.compSurfaceView), false, nil
	}
	if rc.compSurfaceView != nil || rc.compSurfaceTex != nil {
		// Size change / recreate: defer the release — the old surface may
		// still be referenced by commands queued this frame (same contract
		// as ensureFrameScratch's retire).
		if rc.session != nil {
			rc.session.RetireTexture(rc.compSurfaceTex, rc.compSurfaceView)
		} else {
			if rc.compSurfaceView != nil {
				rc.compSurfaceView.Destroy()
			}
			if rc.compSurfaceTex != nil {
				rc.compSurfaceTex.Destroy()
			}
		}
		rc.compSurfaceView = nil
		rc.compSurfaceTex = nil
	}
	rc.shared.mu.Lock()
	device := rc.shared.device
	rc.shared.mu.Unlock()
	if device == nil {
		return gpucontext.TextureView{}, false, render.ErrFallbackToCPU
	}
	// Same usage set as frameScratch: the composite surface doubles as a
	// dual-tex-capable target (advanced pops need CopySrc|TextureBinding
	// dest; swapchain views lack them) and is copied to the swapchain.
	usage := types.TextureUsageRenderAttachment | types.TextureUsageCopySrc | types.TextureUsageCopyDst | types.TextureUsageTextureBinding
	tex, err := device.CreateTexture(&hal.TextureDescriptor{
		Label:         "composite_surface",
		Size:          hal.Extent3D{Width: uint32(w), Height: uint32(h), DepthOrArrayLayers: 1}, //nolint:gosec
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     types.TextureDimension2D,
		Format:        types.TextureFormatBGRA8Unorm,
		Usage:         usage,
	})
	if err != nil {
		return gpucontext.TextureView{}, false, err
	}
	view, err := device.CreateTextureView(tex, &hal.TextureViewDescriptor{
		Label:         "composite_surface_view",
		Format:        types.TextureFormatBGRA8Unorm,
		Dimension:     types.TextureViewDimension2D,
		Aspect:        types.TextureAspectAll,
		MipLevelCount: 1,
	})
	if err != nil {
		tex.Destroy()
		return gpucontext.TextureView{}, false, err
	}
	rc.compSurfaceTex = tex
	rc.compSurfaceView = view
	rc.compSurfaceW, rc.compSurfaceH = w, h
	return packView(view), true, nil
}

// compositeSurfaceTargets reports whether the packed view IS the composite
// surface (identity via unpack — packing allocates a fresh box per call, so
// packed-value equality would never hold).
func (rc *GPURenderContext) compositeSurfaceTargets(view gpucontext.TextureView) bool {
	if rc == nil || rc.compSurfaceView == nil {
		return false
	}
	hv := unpackView(view)
	return hv != nil && hv == rc.compSurfaceView
}

// BlitCompositeSurface copies the composite surface onto dst (the acquired
// swapchain view) as a full-screen textured quad with no damage scissor —
// the swapchain image starts undefined and must be written everywhere
// (wgpu-native has no incremental present). Mirrors the scratch→surface
// blit (Flush's useScratch block) as a standalone flush.
func (rc *GPURenderContext) BlitCompositeSurfaceTo(dst gpucontext.TextureView, w, h uint32) error {
	if rc == nil || rc.compSurfaceView == nil || dst.IsNil() || w == 0 || h == 0 {
		return fmt.Errorf("composite surface blit: nil surface/dst or zero extent")
	}
	target := render.GPURenderTarget{
		View:       dst,
		ViewWidth:  w,
		ViewHeight: h,
		Width:      int(w),
		Height:     int(h),
	}
	rc.frameRendered = false
	rc.lastView = nil
	if rc.session != nil {
		rc.session.SetFrameState(false, nil)
	}
	clear(rc.pendingShapes)
	clear(rc.pendingConvexCommands)
	clear(rc.pendingStencilPaths)
	clear(rc.pendingImageCommands)
	clear(rc.pendingGPUTextureCommands)
	clear(rc.pendingTextBatches)
	clear(rc.pendingGlyphMaskBatches)
	rc.pendingShapes = rc.pendingShapes[:0]
	rc.pendingConvexCommands = rc.pendingConvexCommands[:0]
	rc.pendingStencilPaths = rc.pendingStencilPaths[:0]
	rc.pendingImageCommands = rc.pendingImageCommands[:0]
	rc.pendingGPUTextureCommands = rc.pendingGPUTextureCommands[:0]
	rc.pendingTextBatches = rc.pendingTextBatches[:0]
	rc.pendingGlyphMaskBatches = rc.pendingGlyphMaskBatches[:0]
	rc.glyphMaskQuadStore = rc.glyphMaskQuadStore[:0]
	rc.scissorSegments = rc.scissorSegments[:0]
	rc.hasPendingTarget = false

	rc.QueueGPUTextureDraw(target,
		packView(rc.compSurfaceView),
		0, 0, float32(w), float32(h), 1.0, w, h)
	err := rc.Flush(target)
	// The swapchain view handle is per-frame; the pass-end markViewRendered
	// registered it as persistent content (any stable handle on a present
	// frame auto-persists). Drop it — per-frame handles must not accumulate
	// in persistentContentViews (the doc's per-frame leak warning).
	if rc.session != nil {
		rc.session.ForgetPersistentContent(extractTextureView(dst))
	}
	return err
}

// ReadCompositeSurfacePixels (diagnostic) reads the composite surface
// back as top-down RGBA — the same pixels the present blit pushes to the
// swapchain. wgpu-native has no FBO readback (GL's Surface.ReadPixels), so
// the live-surface capture path (SaveSurfacePNG / GPUI_SURFACE_SHOT) reads
// here instead. Must run on the GL/raster thread; blocks on MapBuffer like
// the session's own readback (copySubmitAndReadback).
func (rc *GPURenderContext) ReadCompositeSurfacePixels() ([]byte, int, int, bool) {
	if rc == nil || rc.compSurfaceTex == nil || rc.compSurfaceView == nil || rc.compSurfaceW <= 0 || rc.compSurfaceH <= 0 {
		return nil, 0, 0, false
	}
	rc.shared.mu.Lock()
	device := rc.shared.device
	rc.shared.mu.Unlock()
	if device == nil || rc.session == nil || rc.session.queue == nil {
		return nil, 0, 0, false
	}
	w, h := uint32(rc.compSurfaceW), uint32(rc.compSurfaceH) //nolint:gosec
	bytesPerRow := w * 4
	const copyPitchAlignment = 256
	alignedBytesPerRow := (bytesPerRow + copyPitchAlignment - 1) &^ (copyPitchAlignment - 1)
	stagingBufSize := uint64(alignedBytesPerRow) * uint64(h)
	stagingBuf, err := device.CreateBuffer(&hal.BufferDescriptor{
		Label: "composite_surface_readback",
		Size:  stagingBufSize,
		Usage: types.BufferUsageMapRead | types.BufferUsageCopyDst,
	})
	if err != nil {
		return nil, 0, 0, false
	}
	defer stagingBuf.Destroy()
	encoder, err := device.CreateCommandEncoder(&hal.CommandEncoderDescriptor{Label: "composite_surface_readback"})
	if err != nil {
		return nil, 0, 0, false
	}
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()
	// RenderAttachment → CopySrc → back (same layout dance as the session's
	// own readback; no-op on GLES/software, required on native).
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: rc.compSurfaceTex,
		Usage:   hal.TextureUsageTransition{OldUsage: types.TextureUsageRenderAttachment, NewUsage: types.TextureUsageCopySrc},
	}})
	encoder.CopyTextureToBuffer(rc.compSurfaceTex, stagingBuf, []hal.BufferTextureCopy{{
		BufferLayout: hal.ImageDataLayout{Offset: 0, BytesPerRow: alignedBytesPerRow, RowsPerImage: h},
		TextureBase:  hal.ImageCopyTexture{Texture: rc.compSurfaceTex, MipLevel: 0},
		Size:         hal.Extent3D{Width: w, Height: h, DepthOrArrayLayers: 1},
	}})
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: rc.compSurfaceTex,
		Usage:   hal.TextureUsageTransition{OldUsage: types.TextureUsageCopySrc, NewUsage: types.TextureUsageRenderAttachment},
	}})
	cmdBuf, err := encoder.Finish()
	if err != nil {
		return nil, 0, 0, false
	}
	encoderConsumed = true
	defer cmdBuf.Destroy()
	if _, serr := rc.session.queue.Submit(cmdBuf); serr != nil {
		return nil, 0, 0, false
	}
	mapping, err := device.MapBuffer(stagingBuf, 0, stagingBufSize)
	if err != nil {
		return nil, 0, 0, false
	}
	raw := make([]byte, stagingBufSize)
	copy(raw, unsafe.Slice((*byte)(mapping.Ptr), stagingBufSize)) //nolint:gosec // hal.BufferMapping opaque pointer
	if err := device.UnmapBuffer(stagingBuf); err != nil {
		slogger().Warn("composite surface readback unmap failed", "err", err)
	}
	// Strip row padding and swizzle BGRA → RGBA.
	rowLen := int(bytesPerRow)
	out := make([]byte, rowLen*int(h))
	for y := 0; y < int(h); y++ {
		srcRow := raw[y*int(alignedBytesPerRow) : y*int(alignedBytesPerRow)+rowLen]
		dstRow := out[y*rowLen : (y+1)*rowLen]
		for x := 0; x < int(w); x++ {
			o := x * 4
			dstRow[o], dstRow[o+1], dstRow[o+2], dstRow[o+3] = srcRow[o+2], srcRow[o+1], srcRow[o], srcRow[o+3]
		}
	}
	return out, rc.compSurfaceW, rc.compSurfaceH, true
}

// resolvePendingAdvancedLayers composites deferred advanced-blend layers at
// Present Flush. When the active target is frameScratch (or any texture with
// CopySrc|TextureBinding), dual-tex samples dest+src without CPU PollWait.
// Damage-tight UV is used for both dual-tex and the opacity fallback blit.
func (rc *GPURenderContext) resolvePendingAdvancedLayers(target render.GPURenderTarget) error {
	return rc.resolvePendingAdvancedLayersEnc(target, nil)
}

func (rc *GPURenderContext) resolvePendingAdvancedLayersEnc(target render.GPURenderTarget, enc hal.CommandEncoder) error {
	if rc == nil || len(rc.pendingAdvancedLayers) == 0 {
		return nil
	}
	// Seed the destination BEFORE compositing (campaign): the advanced
	// blend's dual-tex samples the dst view — on the effect-publish path the
	// CPU base seed must land first, or the multiply reads an empty dst and
	// the later seed overwrites the blended result (misc_draw red-fix).
	if target.SeedFromData && !target.View.IsNil() && len(target.Data) > 0 {
		seedW, seedH := target.Width, target.Height
		if seedW <= 0 || seedH <= 0 {
			seedW, seedH = int(target.ViewWidth), int(target.ViewHeight)
		}
		if err := rc.seedViewFromRGBA(target.View, target.Data, seedW, seedH); err != nil {
			return err
		}
		target.SeedFromData = false
	}
	// A pop is ready only for its actual destination. In particular an
	// offscreen layer self-flush must not consume a pop destined for the base
	// surface: doing so blended the earlier DrawColor overlay into the next
	// layer's RT, and the final Screen pop then saw transparent pixels (the
	// overlay vanished). Keep non-ready pops for the parent/present flush.
	ready := make([]pendingAdvancedLayer, 0, len(rc.pendingAdvancedLayers))
	keep := rc.pendingAdvancedLayers[:0]
	for _, pl := range rc.pendingAdvancedLayers {
		if pl.dstView.IsNil() {
			if rc.offscreenFlush && !rc.offscreenBase {
				keep = append(keep, pl)
				continue
			}
		} else if target.View.IsNil() || pl.dstView != target.View {
			keep = append(keep, pl)
			continue
		}
		ready = append(ready, pl)
	}
	if len(ready) == 0 {
		rc.pendingAdvancedLayers = keep
		return nil
	}
	rc.pendingAdvancedLayers = keep
	layers := ready

	// View-nil Image/FlushGPU path: dual-tex Multiply with empty alpha was wiping
	// base (black outside). Materialize each layer RT and CPU-blend into
	// target.Data (base already flushed into Data by RenderFrameGrouped).
	// Present FlushGPUWithView keeps dual-tex below.
	if target.View.IsNil() && len(target.Data) >= target.Width*target.Height*4 && target.Width > 0 && target.Height > 0 {
		var firstErr error
		for i := range layers {
			pl := &layers[i]
			if pl.srcView.IsNil() {
				if pl.release != nil {
					pl.release()
				}
				continue
			}
			rgba, err := rc.ReadbackViewRGBA(pl.srcView, pl.srcW, pl.srcH)
			if pl.release != nil {
				pl.release()
			}
			if err != nil || len(rgba) < pl.srcW*pl.srcH*4 {
				if firstErr == nil && err != nil {
					firstErr = err
				}
				continue
			}
			if err := cpuCompositeAdvancedLayer(target.Data, target.Width, target.Height, rgba, pl.srcW, pl.srcH, pl.mode, pl.opacity, pl.damage, pl.linear); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}

	// FlushGPU (View-nil / CPU readback target): still composite via frameScratch,
	// then copy result into target.Data so sampleRGBA / Image paths see blends.
	readbackToData := false
	if target.View.IsNil() {
		tw, th := target.Width, target.Height
		if tw <= 0 || th <= 0 {
			for i := range layers {
				if layers[i].release != nil {
					layers[i].release()
				}
			}
			return render.ErrFallbackToCPU
		}
		if err := rc.ensureFrameScratch(tw, th); err != nil {
			for i := range layers {
				if layers[i].release != nil {
					layers[i].release()
				}
			}
			return err
		}
		// First paint base pixmap into scratch if we have CPU data (prior draws).
		// Callers often FlushGPU after PopLayer with empty pending; base already
		// lives in target.Data from previous flushes.
		target.View = packView(rc.frameScratchView)
		target.ViewWidth = uint32(tw)  //nolint:gosec
		target.ViewHeight = uint32(th) //nolint:gosec
		readbackToData = true
		// Seed scratch from CPU pixmap so dual-tex has a real dest.
		if len(target.Data) >= tw*th*4 {
			_ = rc.uploadPixmapToView(target)
		}
	}

	vpW := uint32(target.Width)  //nolint:gosec
	vpH := uint32(target.Height) //nolint:gosec
	if target.ViewWidth > 0 && target.ViewHeight > 0 {
		vpW, vpH = target.ViewWidth, target.ViewHeight
	}
	tw, th := int(vpW), int(vpH)
	full := image.Rect(0, 0, tw, th)

	rc.shared.mu.Lock()
	device := rc.shared.device
	queue := rc.shared.queue
	cache := rc.shared.dualTexBlendLocked()
	rc.shared.mu.Unlock()

	var dstTex hal.Texture
	if !target.View.IsNil() {
		dstTex = unpackView(target.View).Texture()
	}
	canDual := device != nil && queue != nil && dstTex != nil

	// batch advanced layers into one dual-tex Submit writing directly into
	// frameScratch (dest). Falls back to opacity blit if dual-tex fails.
	holds := rc.layerReleaseHold[:0]
	viewOps := rc.dualTexViewOpsScratch[:0]
	if cap(viewOps) < len(layers) {
		viewOps = make([]dualTexViewBlendOp, 0, len(layers))
	}
	type fallbackLayer struct {
		pl     pendingAdvancedLayer
		bounds image.Rectangle
		op     float32
	}
	var fallbacks []fallbackLayer

	for i := range layers {
		pl := &layers[i]
		if pl.srcView.IsNil() {
			if pl.release != nil {
				pl.release()
			}
			continue
		}
		op := float32(pl.opacity)
		if op < 0 {
			op = 0
		}
		if op > 1 {
			op = 1
		}
		bounds := pl.damage
		if bounds.Empty() {
			bounds = image.Rect(0, 0, pl.srcW, pl.srcH)
		}
		bounds = bounds.Inset(-2).Intersect(full).Intersect(image.Rect(0, 0, pl.srcW, pl.srcH))
		if bounds.Empty() {
			if pl.release != nil {
				holds = append(holds, pl.release)
			}
			continue
		}
		srcHalView := unpackView(pl.srcView)
		var srcTex hal.Texture
		if srcHalView != nil {
			srcTex = srcHalView.Texture()
		}
		if canDual && srcTex != nil && srcHalView != nil {
			viewOps = append(viewOps, dualTexViewBlendOp{
				srcView: srcHalView,
				bounds:  bounds,
				mode:    pl.mode,
				opacity: op,
				linear:  pl.linear,
			})
			if pl.release != nil {
				holds = append(holds, pl.release)
			}
		} else {
			fallbacks = append(fallbacks, fallbackLayer{pl: *pl, bounds: bounds, op: op})
		}
	}

	rc.dualTexViewOpsScratch = viewOps
	var err error
	// Live path: dualTexAdvancedBlendViewsRegionSized / multi bundle → out RT → blit.
	// batch all layers into one dual-tex Submit when possible.
	var outs []dualTexViewBlendOut
	// dual-tex passes must not share an encoder with the composite blit
	// that samples their outputs. Recording both into one encoder resolved
	// the blend outputs to transparent on wgpu-native (multiply stayed
	// white, screen stayed black) with no submit error. An external enc
	// (ADR-017 single-submit) still uses IntoEncoder per caller contract;
	// otherwise use the bundle path (separate dual-tex encoder
	// coalesced via the lead queue), then per-op path.
	if len(viewOps) > 0 {
		dstView := unpackView(target.View)
		recordEnc := enc
		// Prefer IntoEncoder. Fall back to
		// separate dual-tex CB + leading coalesce, then per-op path.
		var mout []dualTexViewBlendOut
		var derr error
		if recordEnc != nil {
			mout, derr = dualTexAdvancedBlendViewsMultiIntoEncoder(
				device, queue, cache, dstView, viewOps, tw, th, recordEnc)
		} else {
			derr = fmt.Errorf("dual-tex multi: no encoder")
		}
		if derr != nil {
			// finish dual-tex multi without Submit; coalesce with following
			// blit Flush into one Queue.Submit (multi CB, ordered).
			bundle, berr := dualTexAdvancedBlendViewsMultiBundle(device, queue, cache, dstView, viewOps, tw, th, false)
			if berr != nil {
				err = berr
				// Fallback: per-op path (still correct, more submits).
				for i := range viewOps {
					op := viewOps[i]
					outTex, outView, outRef, oerr := dualTexAdvancedBlendViewsRegionSized(
						device, queue, cache, dstView, op.srcView, op.bounds, op.mode, tw, th, op.linear)
					if oerr != nil {
						err = oerr
						continue
					}
					outs = append(outs, dualTexViewBlendOut{view: outView, tex: outTex, ref: outRef, bounds: op.bounds, opacity: op.opacity})
				}
			} else {
				for _, mo := range bundle.Outs {
					outs = append(outs, dualTexViewBlendOut{view: mo.view, tex: mo.tex, ref: mo.ref, bounds: mo.bounds, opacity: mo.opacity})
				}
				if bundle.Cmd != nil && rc.session != nil {
					rc.session.EnqueueLeadingSubmit(bundle.Cmd, bundle.Cleanup)
				} else if bundle.Cleanup != nil {
					bundle.Cleanup()
				}
			}
		} else {
			for _, mo := range mout {
				outs = append(outs, dualTexViewBlendOut{view: mo.view, tex: mo.tex, ref: mo.ref, bounds: mo.bounds, opacity: mo.opacity})
			}
			// Dual-tex passes live on enc — no separate lead CB.
		}
	}

	// If viewsRegion produced nothing and dual-tex path failed, demote to opacity blits.
	if len(outs) == 0 {
		for i := range layers {
			pl := &layers[i]
			if pl.srcView.IsNil() {
				continue
			}
			bounds := pl.damage
			if bounds.Empty() {
				bounds = image.Rect(0, 0, pl.srcW, pl.srcH)
			}
			bounds = bounds.Inset(-2).Intersect(full).Intersect(image.Rect(0, 0, pl.srcW, pl.srcH))
			if bounds.Empty() {
				continue
			}
			op := float32(pl.opacity)
			if op < 0 {
				op = 0
			}
			if op > 1 {
				op = 1
			}
			fallbacks = append(fallbacks, fallbackLayer{pl: *pl, bounds: bounds, op: op})
		}
	}

	for i := range outs {
		o := &outs[i]
		u0, v0, u1, v1 := float32(0), float32(0), float32(1), float32(1)
		gv := packView(o.view)
		rc.QueueGPUTextureDrawUV(target, gv,
			float32(o.bounds.Min.X), float32(o.bounds.Min.Y),
			float32(o.bounds.Dx()), float32(o.bounds.Dy()),
			o.opacity, vpW, vpH, u0, v0, u1, v1)
		// Keep outTex/view alive until after Flush samples them, then hand the
		// snap back to the device-level pool: the frame's submission tracks the
		// ref, so the pool cannot re-lend it before the GPU is done with it.
		out := *o
		holds = append(holds, func() {
			cache.recycleOut(out, rc.session.trackRef)
		})
	}

	for i := range fallbacks {
		fb := &fallbacks[i]
		u0 := float32(fb.bounds.Min.X) / float32(fb.pl.srcW)
		v0 := float32(fb.bounds.Min.Y) / float32(fb.pl.srcH)
		u1 := float32(fb.bounds.Max.X) / float32(fb.pl.srcW)
		v1 := float32(fb.bounds.Max.Y) / float32(fb.pl.srcH)
		rc.QueueGPUTextureDrawUV(target, fb.pl.srcView,
			float32(fb.bounds.Min.X), float32(fb.bounds.Min.Y),
			float32(fb.bounds.Dx()), float32(fb.bounds.Dy()),
			fb.op, vpW, vpH, u0, v0, u1, v1)
	}
	rc.layerReleaseHold = holds

	if rc.PendingCount() > 0 {
		// pendingAdvancedLayers already nil — no recursion into resolve.
		if enc != nil && rc.session != nil {
			// external single-submit encoder owns Finish/Submit.
			// Encode dual-tex out→scratch blits into enc; do not Finish here.
			rc.sharedEncoder = enc
			ferr := rc.Flush(target)
			rc.sharedEncoder = nil
			if ferr != nil && err == nil {
				err = ferr
			}
		} else {
			// path: Flush surface/blit CB; session coalesces deferred dual-tex multi.
			if ferr := rc.Flush(target); ferr != nil && err == nil {
				err = ferr
			}
		}
	} else if rc.session != nil {
		// Dual-tex multi finished but no composite blit queued — still submit.
		if ferr := rc.session.FlushLeadingSubmitsOnly(); ferr != nil && err == nil {
			err = ferr
		}
	}
	// When encoding into an external single-submit encoder, layer RT textures
	// must stay alive until Finish/Submit. Caller drains layerReleaseHold after.
	if enc == nil {
		rc.drainLayerReleaseHold()
	}
	if readbackToData && !target.View.IsNil() && len(target.Data) > 0 {
		if rgba, rerr := rc.ReadbackViewRGBA(target.View, target.Width, target.Height); rerr == nil {
			// ReadbackViewRGBA is RGBA; pixmap Data is premultiplied RGBA.
			n := len(target.Data)
			if len(rgba) < n {
				n = len(rgba)
			}
			copy(target.Data[:n], rgba[:n])
		} else if err == nil {
			err = rerr
		}
	}
	return err
}

func (rc *GPURenderContext) flushVello(target render.GPURenderTarget) error {
	effectiveMode := rc.effectivePipelineMode()
	rc.shared.mu.Lock()
	va := rc.shared.velloAccel
	rc.shared.mu.Unlock()
	if va != nil && va.PendingCount() > 0 && effectiveMode == render.PipelineModeCompute {
		if err := va.Flush(target); err != nil {
			slogger().Debug("vello compute flush failed", "err", err)
		}
	}
	rc.sceneStats = render.SceneStats{}
	return nil
}

// CommitScratchRegion writes CPU-rasterized retained-pass pixels into an
// offscreen view, then marks the view rendered so the pass-closing flush
// loads instead of clearing the upload away. The payload is BGRA bytes
// with the given row pitch covering a w-by-h extent at view origin (the
// pass region is top-left aligned by construction, see
// render.ContextPassScratch).
func (rc *GPURenderContext) CommitScratchRegion(view gpucontext.TextureView, payload []byte, bytesPerRow, rows, w, h int) error {
	if rc == nil || view.IsNil() || len(payload) == 0 || w <= 0 || h <= 0 || rows <= 0 {
		return fmt.Errorf("gpu: CommitScratchRegion: bad region (w=%d h=%d rows=%d payload=%d)", w, h, rows, len(payload))
	}
	queue := rc.shared.Queue()
	if queue == nil {
		return fmt.Errorf("gpu: CommitScratchRegion: no queue")
	}
	halView := unpackView(view)
	if halView == nil {
		return fmt.Errorf("gpu: CommitScratchRegion: nil native view")
	}
	tex := halView.Texture()
	if tex == nil {
		return fmt.Errorf("gpu: CommitScratchRegion: nil texture")
	}
	if err := queue.WriteTexture(
		&hal.ImageCopyTexture{Texture: tex, MipLevel: 0},
		payload,
		&hal.ImageDataLayout{BytesPerRow: uint32(bytesPerRow), RowsPerImage: uint32(rows)}, //nolint:gosec // view-bounded
		&hal.Extent3D{Width: uint32(w), Height: uint32(h), DepthOrArrayLayers: 1},          //nolint:gosec // view-bounded
	); err != nil {
		return err
	}
	// The queued texture write only executes on a queue submit; without it a
	// later submit may present the uninitialized view (same hazard documented
	// in uploadPixmapToView). An empty command buffer submit flushes the
	// write queue.
	if enc, err := rc.shared.Device().CreateCommandEncoder(&hal.CommandEncoderDescriptor{Label: "pass_scratch_commit"}); err != nil {
		return err
	} else if cmdBuf, err := enc.Finish(); err != nil {
		return err
	} else if _, err := rc.shared.submitLocked(func() (uint64, error) { return queue.Submit(cmdBuf) }); err != nil {
		return err
	} else {
		// wgpu-native does not drop the CB ref on Submit; release manually.
		rc.shared.Device().FreeCommandBuffer(cmdBuf)
	}
	// The view now holds pass content: the closing flush must load, not
	// clear. Transfer via per-context frame tracking (consumed by Flush at
	// session setup); this also covers a lazily created session, which
	// inherits the state instead of defaulting to Clear.
	rc.frameRendered = true
	rc.lastView = halView
	return nil
}

// uploadPixmapToView uploads CPU-rasterized pixmap content to an offscreen
// GPU texture on rasterAtlas strategy. Skia Graphite pattern: shapes are
// CPU-rasterized, then uploaded via WriteTexture (no render pass needed).
func (rc *GPURenderContext) uploadPixmapToView(target render.GPURenderTarget) error {
	rc.sceneStats = render.SceneStats{}

	queue := rc.shared.Queue()
	if queue == nil || len(target.Data) == 0 {
		return nil
	}
	if unpackView(target.View) == nil {
		return nil
	}
	if err := rc.writeRGBAToView(target.View, target.Data, target.Width, target.Height); err != nil {
		return err
	}
	// The queued texture write only executes on a queue submit; without it the
	// swapchain presents the uninitialized surface texture (black window).
	// An empty command buffer submit flushes the write queue.
	if enc, err := rc.shared.Device().CreateCommandEncoder(&hal.CommandEncoderDescriptor{Label: "cpu_present_flush"}); err != nil {
		return err
	} else if cmdBuf, err := enc.Finish(); err != nil {
		return err
	} else if _, err := rc.shared.submitLocked(func() (uint64, error) { return queue.Submit(cmdBuf) }); err != nil {
		return err
	} else {
		// wgpu-native does not drop the CB ref on Submit; release manually.
		rc.shared.Device().FreeCommandBuffer(cmdBuf)
	}
	return nil
}

// flushTargetFormat resolves the render target's own texture format (Skia:
// the surface color type drives the pipeline) and settles deferred linear
// fixed-function telemetry against it.
func (rc *GPURenderContext) flushTargetFormat(target render.GPURenderTarget) types.TextureFormat {
	// the render target's own texture format decides the session's
	// color attachment format (Skia: the surface color type drives the
	// pipeline). A float target forces 1x and session-owned pipelines
	// 8-bit targets keep the historical shared-pipeline path byte-identical.
	targetFormat := defaultColorFormat
	if !target.View.IsNil() {
		if tv := unpackView(target.View); tv != nil {
			if tex := tv.Texture(); tex != nil {
				if f := tex.Format(); f != types.TextureFormatUndefined {
					targetFormat = f
				}
			}
		}
	}
	rc.colorFormat = targetFormat
	// Resolve deferred linear fixed-function telemetry against the format that
	// is actually rendered to. Public Context draws queue while the view is
	// still unknown; the previous frame's format must not decide the count.
	if rc.pendingLinearFixedReqs > 0 {
		if !isSRGBFormat(colorFormatOr(targetFormat)) {
			rc.shared.linearFixedFunctionFallbacks.Add(int64(rc.pendingLinearFixedReqs))
		}
		rc.pendingLinearFixedReqs = 0
	}
	return targetFormat
}

// ensureFlushSession acquires the shared GPU state, rebuilds the session when
// the device or format changed, and wires pipelines/layouts. Returns the
// shared text engines snapshotted under the shared lock.
func (rc *GPURenderContext) ensureFlushSession(targetFormat types.TextureFormat, target render.GPURenderTarget) (textEng *GPUTextEngine, glyphEng *GlyphMaskEngine, err error) {
	rc.shared.mu.Lock()
	// Lazy GPU initialization — also when the device is LOST/Released
	// (campaign): a released device wrapper is non-nil; ensureGPU's
	// IsLost check re-creates, and the locals below must read the fresh
	// device (the stale wrapper SIGSEGVs on the next CreateTexture).
	if rc.shared.device == nil || (func() bool {
		defer func() { _ = recover() }()
		return rc.shared.device.IsLost()
	})() {
		if err := rc.shared.ensureGPU(); err != nil {
			rc.shared.mu.Unlock()
			// A flush attempt consumes the frame's counters: the caller
			// falls back to CPU and the next GPU frame must start from
			// zero, otherwise stats double-count paths across the failure.
			rc.sceneStats = render.SceneStats{}
			slogger().Warn("GPU init failed, using CPU fallback", "err", err)
			return nil, nil, render.ErrFallbackToCPU
		}
	} else if !gpuFilterGraphRegistered {
		// device already live — only register filter graph once.
		// Skip ensureGPU body on the warm present path (was every Flush).
		rc.shared.registerFilterGraphIfNeeded()
	}
	// Opt-in sRGB/linear targets own their shape pipelines in the target
	// format; compiling the shared default-format pipelines here would create
	// a second, stale pipeline set (and the first draw could bind it before
	// the session is created). Default 8-bit targets keep the shared fast path.
	if !isSRGBFormat(colorFormatOr(targetFormat)) {
		rc.shared.ensurePipelines()
	}

	device := rc.shared.device
	queue := rc.shared.queue
	sdfPipeline := rc.shared.sdfRenderPipeline
	convexRend := rc.shared.convexRenderer
	stencilRend := rc.shared.stencilRenderer
	sharedClip := rc.shared.clipBindLayout
	sharedMask := rc.shared.maskBindLayout
	textEng = rc.shared.textEngine
	glyphEng = rc.shared.glyphMaskEngine
	sharedGen := rc.shared.deviceGen
	sharedReg := rc.shared.resReg
	sharedSurface := rc.shared.surfaceCacheLocked()
	sharedDirect := rc.shared.directSubmitLocked()
	rc.shared.mu.Unlock()

	// After AutoRecover / SetDeviceProvider, shared pipelines are Destroy()'d and
	// deviceGen bumps. Session still holds the released *Device + stale pipeline
	// pointers → CreateShaderModule "resource already released". Rebuild session.
	if rc.session != nil && (rc.deviceGen != sharedGen || rc.session.device != device) {
		rc.session.InvalidateForDeviceLoss()
		rc.session.Destroy()
		rc.session = nil
		rc.seededViews = rc.seededViews[:0]
		rc.frameRendered = false
		rc.lastView = nil
	}

	// Borrow the shared clip/mask layouts into the session before any
	// ensure runs: window sessions must never create their own layouts
	// while using shared pipelines (per-session handles baked into shared
	// pipeline layouts forced destroy+recreate across windows — the
	// multi-window abort). Effect/offscreen sessions (preferSampleCount1)
	// and rasterAtlas fallbacks keep session-owned layouts.
	borrowSharedLayouts := func() {
		if rc.preferSampleCount1 {
			return
		}
		if rc.session.clipBindLayout == nil && sharedClip != nil {
			rc.session.clipBindLayout = sharedClip
		}
		if rc.session.maskBindLayout == nil && sharedMask != nil {
			rc.session.maskBindLayout = sharedMask
		}
	}

	wantSC := rc.shared.SampleCount()
	if rc.preferSampleCount1 || targetFormat != defaultColorFormat {
		wantSC = 1
	}
	if rc.session != nil && (colorFormatOr(rc.session.colorFormat) != targetFormat || rc.session.sampleCount != wantSC) {
		// Target format or sample count changed (HDR float target ⟷ 8-bit
		// surface): pipelines are baked per format, so rebuild the session.
		rc.session.Destroy()
		rc.session = nil
	}
	// Ensure session exists with all renderers.
	if rc.session == nil {
		rc.session = NewGPURenderSessionWithRegistry(device, queue, wantSC, sharedReg, sharedSurface)
		rc.session.colorFormat = targetFormat
		rc.session.SetDirectSubmit(sharedDirect)
		for _, v := range rc.seededViews {
			rc.session.MarkColorContent(v)
		}
		// OOM-downgrade wiring: a 4x session texture allocation failure is
		// non-fatal — drop shared MSAA to 1x and let the next flush rebuild
		// this session at the lower sample count.
		rc.session.SetTextureOOMHook(func() { rc.shared.RequestMSAADowngrade() })
		rc.deviceGen = sharedGen
		// Effect/offscreen surfaces (preferSampleCount1) MUST own sampleCount-matched
		// shape pipelines. Injecting the shared stencil/sdf/convex renderers thrashes
		// createPipelines every alternating main↔effect flush: each session has its
		// own mask/clip BGL objects, so coverPipeMaskLayout mismatches and rebuilds
		// WGSL+pipelines (~40% CPU on continuous glow). Also sampleCount may differ
		// (shared=4 vs effect=1). Main/window contexts keep shared pipelines.
		if rc.preferSampleCount1 || targetFormat != defaultColorFormat {
			rc.session.MarkOwnsShapePipelines()
		} else {
			rc.session.SetSDFPipeline(sdfPipeline)
			rc.session.SetConvexRenderer(convexRend)
			rc.session.SetStencilRenderer(stencilRend)
		}
	} else if !rc.preferSampleCount1 {
		// Same device: re-bind only when GPUShared replaced pipeline objects
		// (avoids pipelinesReady=false every frame).
		if sdfPipeline != nil && rc.session.sdfPipeline != sdfPipeline {
			rc.session.SetSDFPipeline(sdfPipeline)
		}
		if convexRend != nil && rc.session.convexRenderer != convexRend {
			rc.session.SetConvexRenderer(convexRend)
		}
		if stencilRend != nil && rc.session.stencilRenderer != stencilRend {
			rc.session.SetStencilRenderer(stencilRend)
		}
	}
	borrowSharedLayouts()
	// Serializes Queue.Submit + error-scope Push/Pop on the shared device.
	rc.session.submitLock = &rc.shared.submitMu
	return textEng, glyphEng, nil
}

// seedFlushView uploads caller-marked CPU surface content into the offscreen
// view before this flush's command buffer submit.
func (rc *GPURenderContext) seedFlushView(target render.GPURenderTarget) error {
	// Optional CPU base seed: the caller marked target.Data as the surface
	// content rasterized on the CPU (ClearWithColor / CPU draws). Upload it into
	// the offscreen view and mark the view as color content so the pass below
	// loads it instead of clearing (Skia filter layer semantics: the filter sees
	// CPU- and GPU-rasterized content alike). The queue write is ordered before
	// this flush's command buffer submit.
	if target.SeedFromData && !target.View.IsNil() && len(target.Data) > 0 {
		seedW, seedH := target.Width, target.Height
		if seedW <= 0 || seedH <= 0 {
			seedW, seedH = int(target.ViewWidth), int(target.ViewHeight)
		}
		if err := rc.seedViewFromRGBA(target.View, target.Data, seedW, seedH); err != nil {
			return err
		}
	}
	return nil
}

// syncFlushAtlases uploads dirty MSDF/glyph-mask atlas pages and propagates
// shared atlas views to the session before rendering.
func (rc *GPURenderContext) syncFlushAtlases(groups []ScissorGroup, allTextBatches []TextBatch, allGlyphMaskBatches []GlyphMaskBatch, textEng *GPUTextEngine, glyphEng *GlyphMaskEngine) {
	// Upload dirty MSDF atlases to the GPU before rendering text.
	if len(allTextBatches) > 0 && textEng != nil {
		rc.shared.mu.Lock()
		err := rc.syncTextAtlases()
		rc.shared.mu.Unlock()
		if err != nil {
			slogger().Warn("atlas sync failed", "err", err)
			for i := range groups {
				groups[i].TextBatches = nil
			}
		}
	}

	// Upload dirty glyph mask atlas pages.
	if len(allGlyphMaskBatches) > 0 && glyphEng != nil {
		rc.shared.mu.Lock()
		err := rc.syncGlyphMaskAtlases(allGlyphMaskBatches)
		rc.shared.mu.Unlock()
		if err != nil {
			slogger().Warn("glyph mask atlas sync failed", "err", err)
			for i := range groups {
				groups[i].GlyphMaskBatches = nil
			}
		}
	}

	// Propagate shared atlas texture to this session (may differ from session's own).
	// This ensures offscreen sessions see the atlas even if they didn't sync it.
	if len(rc.shared.msdfAtlasViews) > 0 {
		rc.session.SetTextAtlasPages(rc.shared.msdfAtlasViews)
	}

	// Propagate glyph mask atlas page views for offscreen sessions.
	// Same pattern as MSDF atlas — engine is shared, views must reach each session.
	// Color batches carry RGBA color page views, never R8 mask views.
	if len(allGlyphMaskBatches) > 0 && glyphEng != nil {
		for i, batch := range allGlyphMaskBatches {
			if batch.IsColor {
				continue
			}
			view := glyphEng.PageTextureView(batch.AtlasPageIndex)
			if view != nil {
				rc.session.SetGlyphMaskAtlasView(i, view, batch.IsLCD)
			}
		}
		if rc.shared.colorGlyphEngine != nil {
			for i, batch := range allGlyphMaskBatches {
				if !batch.IsColor {
					continue
				}
				view := rc.shared.colorGlyphEngine.PageTextureView(batch.AtlasPageIndex)
				if view != nil {
					rc.session.SetColorGlyphAtlasView(i, view)
				}
			}
		}
	}
}

// clearFlushPending frees brush cover results and resets all pending queues
// and scratch slices after a flush.
func (rc *GPURenderContext) clearFlushPending() {
	// Cover textures must outlive RenderFrameGrouped bind/sample; free after submit.
	rc.releaseBrushCoverResults()

	clear(rc.pendingShapes)
	clear(rc.pendingConvexCommands)
	clear(rc.pendingStencilPaths)
	clear(rc.pendingImageCommands)
	clear(rc.pendingGPUTextureCommands)
	clear(rc.pendingTextBatches)
	clear(rc.pendingGlyphMaskBatches)
	clear(rc.scissorSegments)
	rc.pendingShapes = rc.pendingShapes[:0]
	rc.pendingConvexCommands = rc.pendingConvexCommands[:0]
	rc.convexMeshPts = rc.convexMeshPts[:0]
	rc.convexMeshVCs = rc.convexMeshVCs[:0]
	rc.convexMeshPacked = rc.convexMeshPacked[:0]
	rc.convexMeshIdx = rc.convexMeshIdx[:0]
	rc.pendingStencilPaths = rc.pendingStencilPaths[:0]
	rc.pendingImageCommands = rc.pendingImageCommands[:0]
	rc.pendingGPUTextureCommands = rc.pendingGPUTextureCommands[:0]
	rc.pendingTextBatches = rc.pendingTextBatches[:0]
	rc.pendingGlyphMaskBatches = rc.pendingGlyphMaskBatches[:0]
	rc.glyphMaskQuadStore = rc.glyphMaskQuadStore[:0]
	rc.scissorSegments = rc.scissorSegments[:0]

}

// flushNoPending handles a flush with no queued draws: advanced-only resolve,
// rasterAtlas/CPU-only pixmap upload, no-op present, or vello fallback.
func (rc *GPURenderContext) flushNoPending(target render.GPURenderTarget) error {

	if len(rc.pendingAdvancedLayers) > 0 {
		// Advanced-only flush returns before the main path creates the
		// session. Build it here so the resolve can replay seededViews
		// and enqueue its dual-tex leading submit (effect publish).
		rc.ensureSessionForAdvancedResolve()
		return rc.resolvePendingAdvancedLayers(target)
	}
	// rasterAtlas: CPU shapes already in pixmap, upload to offscreen texture.
	// GOGPU_RENDER_MODE=cpu (render.CPUOnlyMode): every draw went through
	// the CPU rasterizer, so the window present uploads the pixmap instead
	// of the GPU session — the swapchain no longer depends on the GPU
	// raster pipelines (they may fail on CPU-only setups — black window).
	// SeedFromData: the caller marked pixmap as the sole
	// surface truth (CPU filter / CPU direct-write after a present). The
	// no-op present would otherwise leave a STALE view that later view-sync
	// readbacks use to overwrite the filtered pixmap — upload the truth.
	if !target.View.IsNil() && (rc.shared.strategy == strategyRasterAtlas || render.CPUOnlyMode() || target.SeedFromData) {
		return rc.uploadPixmapToView(target)
	}
	// 第三件补充：viewRendered=false 的 no-op present 会全量重画
	// 旧 base（不含最新 damage flush 内容），覆盖掉刚种上的像素。视图
	// 已持有真实内容（上一 damage flush 刚画完）时 no-op present 应为
	// 纯 no-op —— 不重画不种子，保持视图现状。
	if !target.View.IsNil() && rc.session != nil && rc.session.viewRendered(extractTextureView(target.View)) {
		return nil
	}
	return rc.flushVello(target)
}

// blitScratchToSurface blits the frame scratch view to the swapchain surface
// when the advanced-layer path rendered into the intermediate, or finishes a
// pending single-submit encoder.
func (rc *GPURenderContext) blitScratchToSurface(target render.GPURenderTarget, surfaceView gpucontext.TextureView, useScratch bool, frameEnc *hal.CommandEncoder, singleSubmit *bool) error {
	var err error
	// Blit scratch → swapchain when advanced path used the intermediate.
	if err == nil && useScratch && !surfaceView.IsNil() && rc.frameScratchView != nil {
		vpW := uint32(target.Width)  //nolint:gosec
		vpH := uint32(target.Height) //nolint:gosec
		if target.ViewWidth > 0 && target.ViewHeight > 0 {
			vpW, vpH = target.ViewWidth, target.ViewHeight
		}
		blitTarget := target
		blitTarget.View = surfaceView
		rc.frameRendered = false
		rc.lastView = nil
		if rc.session != nil {
			rc.session.SetFrameState(false, nil)
		}
		// Queue blit as base-layer style texture draw on a clean pending set.
		// (pending shape lists already cleared below only after this block — so
		// clear command lists first for a blit-only encode.)
		clear(rc.pendingShapes)
		clear(rc.pendingConvexCommands)
		clear(rc.pendingStencilPaths)
		clear(rc.pendingImageCommands)
		clear(rc.pendingGPUTextureCommands)
		clear(rc.pendingTextBatches)
		clear(rc.pendingGlyphMaskBatches)
		rc.pendingShapes = rc.pendingShapes[:0]
		rc.pendingConvexCommands = rc.pendingConvexCommands[:0]
		rc.pendingStencilPaths = rc.pendingStencilPaths[:0]
		rc.pendingImageCommands = rc.pendingImageCommands[:0]
		rc.pendingGPUTextureCommands = rc.pendingGPUTextureCommands[:0]
		rc.pendingTextBatches = rc.pendingTextBatches[:0]
		rc.pendingGlyphMaskBatches = rc.pendingGlyphMaskBatches[:0]
		rc.glyphMaskQuadStore = rc.glyphMaskQuadStore[:0]
		rc.scissorSegments = rc.scissorSegments[:0]
		rc.hasPendingTarget = false

		rc.QueueGPUTextureDraw(blitTarget,
			packView(rc.frameScratchView),
			0, 0, float32(vpW), float32(vpH), 1.0, vpW, vpH)

		if (*singleSubmit) && *frameEnc != nil {
			// Encode surface blit into frameEnc without nested Flush singleSubmit.
			rc.sharedEncoder = *frameEnc
			groups2 := rc.buildScissorGroups()
			base2 := rc.baseLayer
			rc.baseLayer = nil
			if berr := rc.session.RenderFrameGrouped(blitTarget, groups2, base2, *frameEnc); berr != nil {
				err = berr
			}
			rc.sharedEncoder = nil
			// Drop pending after encode.
			rc.pendingGPUTextureCommands = rc.pendingGPUTextureCommands[:0]
			rc.hasPendingTarget = false
			cmd, ferr := (*frameEnc).Finish()
			if ferr != nil {
				err = ferr
			} else if cmd != nil {
				// submitWithLeading retains cmd in prevCmdBufs on success.
				if serr := rc.session.submitWithLeading(cmd); serr != nil && err == nil {
					err = serr
				}
			}
			*frameEnc = nil
			// Layer RTs sampled by dual-tex are safe to free after submit.
			rc.drainLayerReleaseHold()
		} else {
			if *frameEnc != nil {
				// Abandon single-submit encoder; submit whatever was recorded first.
				rc.sharedEncoder = nil
				if cmd, ferr := (*frameEnc).Finish(); ferr == nil && cmd != nil {
					_ = rc.session.submitWithLeading(cmd)
				}
				*frameEnc = nil
			}
			// Normal separate submit for blit.
			if ferr := rc.Flush(blitTarget); ferr != nil {
				err = ferr
			}
			// resolve deferred holds if dual-tex used external enc then fell back.
			rc.drainLayerReleaseHold()
		}
	} else if *frameEnc != nil {
		// Advanced resolved into scratch but no blit (shouldn't happen with useScratch).
		rc.sharedEncoder = nil
		cmd, ferr := (*frameEnc).Finish()
		if ferr != nil && err == nil {
			err = ferr
		} else if cmd != nil {
			if serr := rc.session.submitWithLeading(cmd); serr != nil && err == nil {
				err = serr
			}
		}
		rc.drainLayerReleaseHold()
	}
	if *frameEnc != nil {
		rc.sharedEncoder = nil
	}
	// Safety: if advanced path ran without useScratch, holds may still be pending.
	if len(rc.layerReleaseHold) > 0 {
		rc.drainLayerReleaseHold()
	}

	return err
}

// prepareFlushScratch redirects the frame target to frameScratch when advanced
// layer pops are pending (dual-tex destination) and prepares the optional
// single-submit encoder.
func (rc *GPURenderContext) prepareFlushScratch(target render.GPURenderTarget, surfaceView gpucontext.TextureView) (bool, hal.CommandEncoder, bool) {
	var useScratch bool
	var frameEnc hal.CommandEncoder
	var singleSubmit bool
	// when advanced layer pops are pending, render the frame into frameScratch
	// (CopySrc|TextureBinding|RenderAttachment) so dual-tex can sample dest.
	// Swapchain views lack COPY_SRC and cannot be dual-tex destinations.
	// when the target already IS the composite surface (non-persistent
	// present path), it has the dual-tex usage set — skip the redirect.
	// Offscreen layer/effect self-flushes render into their own RT. They must
	// not switch to frameScratch for a parent-surface advanced pop, otherwise
	// the child flush blits scratch back to itself recursively.
	useScratch = !rc.offscreenFlush && len(rc.pendingAdvancedLayers) > 0 && !surfaceView.IsNil() &&
		!rc.compositeSurfaceTargets(surfaceView)
	if useScratch {
		sw, sh := target.Width, target.Height
		if target.ViewWidth > 0 && target.ViewHeight > 0 {
			sw, sh = int(target.ViewWidth), int(target.ViewHeight)
		}
		if sw > 0 && sh > 0 {
			if serr := rc.ensureFrameScratch(sw, sh); serr != nil {
				useScratch = false
			} else {
				target.View = packView(rc.frameScratchView)
				// Force LoadOpClear on scratch for this frame.
				rc.frameRendered = false
				rc.lastView = nil
				if rc.session != nil {
					rc.session.SetFrameState(false, nil)
				}
			}
		} else {
			useScratch = false
		}
	}

	// full-frame single-submit (base+dual-tex+surface blit one encoder) is
	// still disabled — enabling regressed TestF1_AdvancedLayerPresentView* pixels
	// (Multiply white / Screen black). Live path remains multi-submit MultiInto
	// out-RT + blit. Re-enable only with dest-correct proof +green.
	singleSubmit = false && useScratch && rc.sharedEncoder == nil && len(rc.pendingAdvancedLayers) > 0 &&
		rc.session != nil && rc.session.device != nil && rc.session.queue != nil
	if singleSubmit {
		enc, eerr := rc.session.device.CreateCommandEncoder(&hal.CommandEncoderDescriptor{Label: "f1_frame_enc"})
		if eerr == nil && enc != nil {
			frameEnc = enc
			rc.sharedEncoder = enc
		} else {
			singleSubmit = false
		}
	}

	return useScratch, frameEnc, singleSubmit
}
