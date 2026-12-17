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
	"context"
	"fmt"
	"image"
	"log/slog"
	"os"
	"unsafe"

	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
)

// glyphMaskDebugCount caps the glyph-mask debug dump to the first handful of
// batches so it captures one frame's text layers without spamming. Used to
// diagnose text quality issues downstream of the (verified-correct) masks.
var glyphMaskDebugCount int

// render.Matrix convention (see makeGlyphMaskUniform): x' = A*x + B*y + C,
// y' = D*x + E*y + F. A,E carry scale; C,F carry translation.
func glyphMaskDebugLog(viewportW, viewportH, batchIdx int, b GlyphMaskBatch) {
	if glyphMaskDebugCount >= 20 {
		return
	}
	if glyphMaskDebugCount == 0 {
		slogger().Debug("glyph mask debug", "viewportW", viewportW, "viewportH", viewportH)
	}
	glyphMaskDebugCount++
	t := b.Transform
	q := b.Quads[0]
	devX := t.A*float64(q.X0) + t.B*float64(q.Y0) + t.C
	devY := t.D*float64(q.X0) + t.E*float64(q.Y0) + t.F
	slogger().Debug("glyph mask batch",
		"batch", batchIdx,
		"A", t.A, "B", t.B, "C", t.C, "D", t.D, "E", t.E, "F", t.F,
		"quads", len(b.Quads),
		"userX", q.X0, "userY", q.Y0, "w", float64(q.X1-q.X0), "h", float64(q.Y1-q.Y0),
		"deviceX", devX, "deviceY", devY)
}

// LastImageBatchStats returns the most recent image multi-quad batch stats.
func (s *GPURenderSession) LastImageBatchStats() (drawCalls, quads int) {
	return s.lastImageDrawCalls, s.lastImageQuads
}

func (s *GPURenderSession) LastSubmitPathStats() SubmitPathStats {
	return s.lastSubmitStats
}

// StagedWriteOverlaps samples the backend's upload guard (hal.Queue). The gles
// write batch counts same-drain overlapping staged writes: a non-zero value
// means an upload window reused a buffer region, so earlier command buffers
// read later bytes (see docs/RENDER_CPU_1PCT_REPLAY_PLAN.md §4).
func (s *GPURenderSession) StagedWriteOverlaps() int64 {
	if s == nil || s.queue == nil {
		return 0
	}
	return s.queue.StagedWriteOverlaps()
}

// SetDeferSurfaceSubmit toggles encode-only surface finishes.
// When true, encodeSubmitSurface* / encodeBlitOnlyPass enqueue the CB via
// EnqueueLeadingSubmit instead of Queue.Submit — caller must later
// submitWithLeading / FlushLeadingSubmitsOnly (usually Present).
func (s *GPURenderSession) SetDeferSurfaceSubmit(v bool) {
	if s == nil {
		return
	}
	if v && os.Getenv("GPUQNODEFER") == "1" { // TEMP decision-data probe
		v = false
	}
	s.deferSurfaceSubmit = v
}

// SetOffscreenBlitTarget marks the target of the current flush as an offscreen
// isolation RT (layer / effect publish view) rather than the window surface.
// encodeBlitOnlyPass then clears it transparent instead of painting the
// surface's opaque black base: an opaque clear turns a fresh layer RT into
// opaque black under its first composite blit (nested saveLayer isolation).
// Callers must reset it to false after the flush (renderer defers the reset).
func (s *GPURenderSession) SetOffscreenBlitTarget(v bool) {
	if s == nil {
		return
	}
	s.offscreenBlitTarget = v
}

// finishSurfaceSubmit either defers the finished surface CB (leading queue)
// or submits it with any pending leadings. Used by encodeSubmitSurface*.
func (s *GPURenderSession) finishSurfaceSubmit(cmd hal.CommandBuffer) error {
	if s == nil {
		return fmt.Errorf("finishSurfaceSubmit: nil session")
	}
	s.lastSubmitUsedSurface = true
	if s.deferSurfaceSubmit {
		s.EnqueueLeadingSubmit(cmd, nil)
		s.deferredConvexUses++
		return nil
	}
	return s.submitWithLeading(cmd)
}

// EnqueueLeadingSubmit holds a finished command buffer to be submitted together
// with the next surface/blit Submit.
// cleanup runs after a successful or failed submit attempt (bind-group free).
func (s *GPURenderSession) EnqueueLeadingSubmit(cmd hal.CommandBuffer, cleanup func()) {
	if s == nil || cmd == nil {
		if cleanup != nil {
			cleanup()
		}
		return
	}
	s.leadSubmitCBs = append(s.leadSubmitCBs, cmd)
	if cleanup != nil {
		s.leadSubmitClean = append(s.leadSubmitClean, cleanup)
	}
}

// withSubmitErrorScope wraps a queue submit in a validation error scope.
// WGPU validation/device errors become catchable Go errors reported through
// slogger + SubmitPathStats instead of an uncaptured abort. The scope is
// push/pop'd strictly around the closure; PushErrorScope/PopErrorScope are
// synchronous single calls (never PopErrorScopeAsync on the hot path).
func (s *GPURenderSession) withSubmitErrorScope(label string, fn func() error) error {
	if s == nil || s.device == nil || s.queue == nil {
		if fn != nil {
			return fn()
		}
		return nil
	}
	if s.submitLock != nil {
		s.submitLock.Lock()
		defer s.submitLock.Unlock()
	}
	s.device.PushErrorScope(hal.ErrorFilterValidation)
	err := fn()
	if gerr := s.device.PopErrorScope(); gerr != nil {
		s.lastSubmitStats.ErrorScopeErrors++
		slogger().Warn("wgpu submit error scope",
			"label", label, "type", gerr.Type.String(), "msg", gerr.Message, "opErr", err)
	}
	return err
}

// submitWithLeading submits optional leading CBs then cmd in one Queue.Submit.
// Leading CBs are Released after submit; cmd is retained in prevCmdBufs on success
// (same as encodeSubmitSurface). On failure cmd is FreeCommandBuffer'd.
func (s *GPURenderSession) submitWithLeading(cmd hal.CommandBuffer) error {
	if s == nil || s.queue == nil {
		return fmt.Errorf("submitWithLeading: nil session/queue")
	}
	leads := s.leadSubmitCBs
	s.leadSubmitCBs = nil
	cleans := s.leadSubmitClean
	s.leadSubmitClean = nil
	s.deferredConvexUses = 0
	// ImageCache retirements (evict/size-replace/gen==0) go through the
	// session retire hook into the registry, so they release at the next
	// SubmitDone instead of immediately after this submit returns.
	runClean := func() {
		for _, c := range cleans {
			if c != nil {
				c()
			}
		}
	}
	var all []hal.CommandBuffer
	if len(leads) == 0 {
		if cmd == nil {
			runClean()
			return nil
		}
		all = []hal.CommandBuffer{cmd}
	} else {
		all = make([]hal.CommandBuffer, 0, len(leads)+1)
		all = append(all, leads...)
		if cmd != nil {
			all = append(all, cmd)
		}
	}
	s.lastSubmitStats.Submits++
	s.lastSubmitStats.CoalescedCBs = len(all)
	var subIdx uint64
	err := s.withSubmitErrorScope("submitWithLeading", func() error {
		// Queue.Submit takes hal.CommandBuffer: convert element-wise (same
		// elements, same order, behavior unchanged). Reuse the scratch so
		// the per-submit slice header isn't regrown every flush.
		halAll := s.submitHalScratch[:0]
		for _, cb := range all {
			halAll = append(halAll, cb)
		}
		idx, serr := s.queue.Submit(halAll...)
		subIdx = idx
		return serr
	})
	if subIdx > 0 {
		// retain the submission index for fence alignment / diagnostics.
		s.lastSubmissionIndex = subIdx
	}
	// Free leading CBs immediately (not tracked in prevCmdBufs).
	for _, c := range leads {
		if c != nil {
			s.device.FreeCommandBuffer(c)
		}
	}
	runClean()
	if err != nil {
		if cmd != nil {
			s.device.FreeCommandBuffer(cmd)
		}
		return err
	}
	if cmd != nil {
		s.prevCmdBufs = append(s.prevCmdBufs, cmd)
	}
	return nil
}

// FlushLeadingSubmitsOnly submits any deferred leading CBs without a trailer.
func (s *GPURenderSession) FlushLeadingSubmitsOnly() error {
	if s == nil || len(s.leadSubmitCBs) == 0 {
		return nil
	}
	return s.submitWithLeading(nil)
}

func (s *GPURenderSession) LastBatchDrawStats() BatchDrawStats {
	return s.lastBatchStats
}

// indexBytesFingerprint is a non-cryptographic 64-bit mix of index upload bytes
// . Cheaper than hash/fnv.New64a on the convex sticky path.
func indexBytesFingerprint(b []byte) uint64 {
	const (
		offset = 14695981039346656037
		prime  = 1099511628211
	)
	h := uint64(offset)
	i := 0
	n := len(b)
	for ; i+8 <= n; i += 8 {
		v := uint64(b[i]) | uint64(b[i+1])<<8 | uint64(b[i+2])<<16 | uint64(b[i+3])<<24 |
			uint64(b[i+4])<<32 | uint64(b[i+5])<<40 | uint64(b[i+6])<<48 | uint64(b[i+7])<<56
		h ^= v
		h *= prime
	}
	for ; i < n; i++ {
		h ^= uint64(b[i])
		h *= prime
	}
	// Mix length so equal prefixes with different lens differ.
	h ^= uint64(n)
	h *= prime
	return h
}

// encodeSubmitReadback encodes the unified render pass, copies the resolve
// texture to a staging buffer, submits, waits, and reads back pixels.
func (s *GPURenderSession) encodeSubmitReadback(
	w, h uint32,
	sdfRes *sdfFrameResources,
	sdfShapes []SDFRenderShape,
	convexRes *convexFrameResources,
	stencilRes []*stencilCoverBuffers,
	stencilPaths []StencilPathCommand,
	textRes *textFrameResources,
	glyphMaskRes *glyphMaskFrameResources,
	target render.GPURenderTarget,
) error {
	if s.textures.resolveTex == nil || s.textures.resolveView == nil ||
		s.textures.stencilView == nil ||
		(s.sampleCount > 1 && s.textures.msaaView == nil) {
		return fmt.Errorf("offscreen textures destroyed (concurrent resize?)")
	}

	encoder, err := s.device.CreateCommandEncoder(sessionEncoderDesc)
	s.lastSubmitStats.EncodersCreated++
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Unified render pass descriptor with MSAA color + stencil + resolve.
	rpDesc := &hal.RenderPassDescriptor{
		Label:            "session_unified_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{s.colorAttachment(s.textures.resolveView, types.LoadOpClear)},
		DepthStencilAttachment: &hal.RenderPassDepthStencilAttachment{
			View:              s.textures.stencilView,
			DepthLoadOp:       types.LoadOpClear,
			DepthStoreOp:      types.StoreOpDiscard,
			DepthClearValue:   1.0,
			StencilLoadOp:     types.LoadOpClear,
			StencilStoreOp:    types.StoreOpStore,
			StencilClearValue: 0,
		},
	}

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)
	s.applyScissorRect(rp)

	// Clip bind group is passed to each RecordDraws (must be bound AFTER
	// SetPipeline due to Vulkan pipeline layout requirement).
	clipBG := s.noClipBindGroup

	// Tier 1: SDF shapes (no stencil interaction).
	if sdfRes != nil && len(sdfShapes) > 0 {
		s.sdfPipeline.RecordDraws(rp, sdfRes, clipBG, s.frameMaskBindGroup(), nil)
	}

	// Tier 2a: Convex polygon fast-path (no stencil interaction).
	if convexRes != nil {
		s.convexRenderer.RecordDraws(rp, convexRes, clipBG, s.frameMaskBindGroup())
	}

	// Tier 2b: Stencil-then-cover paths.
	for i, bufs := range stencilRes {
		s.stencilRenderer.RecordPath(rp, bufs, stencilPaths[i].FillRule, clipBG, s.frameMaskBindGroup(), stencilPaths[i].BlendMode)
	}

	// Tier 4: MSDF text (rendered after shapes).
	if textRes != nil && len(textRes.drawCalls) > 0 {
		s.textPipeline.RecordDraws(rp, textRes, clipBG)
	}

	// Tier 6: Glyph mask text (rendered last, on top of all other geometry).
	if glyphMaskRes != nil && len(glyphMaskRes.drawCalls) > 0 {
		s.glyphMaskPipeline.RecordDraws(rp, glyphMaskRes, clipBG)
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// VK-LAYOUT-001: After MSAA resolve the texture is in
	// COLOR_ATTACHMENT_OPTIMAL layout. CopyTextureToBuffer requires
	// TRANSFER_SRC_OPTIMAL. Insert an explicit barrier to transition.
	// This is a no-op on Metal, GLES, software, and native backends.
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: s.textures.resolveTex,
		Usage: hal.TextureUsageTransition{
			OldUsage: types.TextureUsageRenderAttachment,
			NewUsage: types.TextureUsageCopySrc,
		},
	}})

	// Mark encoder as consumed before handing to copySubmitAndReadback,
	// which calls Finish() internally.
	encoderConsumed = true

	// Encode copy and submit, then read back pixels to the target.
	return s.copySubmitAndReadback(encoder, w, h, target)
}

// copySubmitAndReadback creates a staging buffer, encodes the texture-to-buffer
// copy, submits the command buffer, waits for the GPU, and reads back pixels
// into the render target. This is the second half of encodeSubmitReadback,
// extracted for readability.
func (s *GPURenderSession) copySubmitAndReadback(
	encoder hal.CommandEncoder, w, h uint32, target render.GPURenderTarget,
) error {
	if s.textures.resolveTex == nil {
		return fmt.Errorf("resolve texture nil in copySubmitAndReadback (concurrent resize?)")
	}

	// this method takes ownership of encoder.
	// Defer ensures DiscardEncoding on any error or panic before Finish.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Copy resolve texture to staging buffer for CPU readback.
	// WebGPU (and DX12) requires BytesPerRow aligned to 256 bytes.
	bytesPerRow := w * 4
	const copyPitchAlignment = 256
	alignedBytesPerRow := (bytesPerRow + copyPitchAlignment - 1) &^ (copyPitchAlignment - 1)
	stagingBufSize := uint64(alignedBytesPerRow) * uint64(h)

	stagingBuf, err := s.device.CreateBuffer(&hal.BufferDescriptor{
		Label: "session_staging",
		Size:  stagingBufSize,
		Usage: types.BufferUsageMapRead | types.BufferUsageCopyDst,
	})
	if err != nil {
		return fmt.Errorf("create staging buffer: %w", err)
	}
	defer stagingBuf.Destroy()

	encoder.CopyTextureToBuffer(s.textures.resolveTex, stagingBuf, []hal.BufferTextureCopy{{
		BufferLayout: hal.ImageDataLayout{Offset: 0, BytesPerRow: alignedBytesPerRow, RowsPerImage: h},
		TextureBase:  hal.ImageCopyTexture{Texture: s.textures.resolveTex, MipLevel: 0},
		Size:         hal.Extent3D{Width: w, Height: h, DepthOrArrayLayers: 1},
	}})

	// Transition resolve texture back to RenderAttachment so the next frame's
	// render pass End() can transition from RENDER_TARGET → RESOLVE_DEST.
	// Without this, the texture remains in COPY_SOURCE and the next resolve
	// barrier (which expects RENDER_TARGET) would be invalid on DX12.
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: s.textures.resolveTex,
		Usage: hal.TextureUsageTransition{
			OldUsage: types.TextureUsageCopySrc,
			NewUsage: types.TextureUsageRenderAttachment,
		},
	}})

	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end encoding: %w", err)
	}
	encoderConsumed = true
	// Offscreen readback: Submit does not drop the CB ref. Must Release or
	// CommandBuffers accumulate (~1/frame per effect RT) and pin device VRAM
	// across AutoRecover (CreateTexture OOM on 1GB cards).
	defer cmdBuf.Destroy()

	// Submit (auto-polls pending maps at tail).
	if err := s.withSubmitErrorScope("copySubmitAndReadback", func() error {
		_, serr := s.queue.Submit(cmdBuf)
		return serr
	}); err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	// Map the staging buffer. MapBuffer blocks until the GPU finishes the copy
	// via Device.Poll-driven submission tracking (no manual WaitIdle needed).
	mapping, err := s.device.MapBuffer(stagingBuf, 0, stagingBufSize)
	if err != nil {
		return fmt.Errorf("map staging: %w", err)
	}
	// Resolve the submission: Map proves the GPU finished, so SubmitDone
	// releases retired textures/buffers and image-cache entries queued above.
	// Critical for offscreen readback paths that may never reach BeginFrame:
	// without this the deferred releases accumulate across resize/rebuild
	// cycles (VRAM leak).
	if s.sub != nil {
		s.endSubmission()
	}
	// Same sync point as BeginFrame: the readback Map proves the GPU finished,
	// so transient command views registered for this work are safe to retire.
	s.retirePendingViews()
	readback := make([]byte, stagingBufSize)
	copy(readback, unsafe.Slice((*byte)(mapping.Ptr), stagingBufSize)) //nolint:gosec // hal.BufferMapping opaque pointer
	if err := s.device.UnmapBuffer(stagingBuf); err != nil {
		slogger().Warn("unmap failed", "err", err)
	}

	// Strip row padding (if any) and composite BGRA over existing RGBA pixmap.
	// Compositing (Porter-Duff "over") preserves existing pixmap content where
	// the GPU rendered transparent pixels. This is essential when Flush() is
	// called multiple times per frame (e.g., before each CPU text draw).
	if alignedBytesPerRow == bytesPerRow {
		// No padding — fast path.
		compositeBGRAOverRGBA(readback, target.Data, target.Width*target.Height)
	} else {
		// Strip per-row padding from aligned readback data, then composite.
		tight := make([]byte, uint64(bytesPerRow)*uint64(h))
		for row := uint32(0); row < h; row++ {
			srcOff := int(row) * int(alignedBytesPerRow)
			dstOff := int(row) * int(bytesPerRow)
			copy(tight[dstOff:dstOff+int(bytesPerRow)], readback[srcOff:srcOff+int(bytesPerRow)])
		}
		compositeBGRAOverRGBA(tight, target.Data, target.Width*target.Height)
	}
	return nil
}

// encodeSubmitSurface encodes the unified render pass with the given view
// as the resolve target, then submits without readback. The MSAA color
// attachment resolves directly to the provided texture view.
//
// This is the zero-copy path for windowed rendering: no staging buffer, no
// CopyTextureToBuffer, no ReadBuffer, no fence wait (presentation handles
// synchronization).
func (s *GPURenderSession) encodeSubmitSurface(
	view hal.TextureView,
	w, h uint32,
	sdfRes *sdfFrameResources,
	sdfShapes []SDFRenderShape,
	convexRes *convexFrameResources,
	stencilRes []*stencilCoverBuffers,
	stencilPaths []StencilPathCommand,
	textRes *textFrameResources,
	glyphMaskRes *glyphMaskFrameResources,
) error {
	encoder, err := s.device.CreateCommandEncoder(sessionSurfaceEncoderDesc)
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	s.lastSubmitStats.EncodersCreated++
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Per-view frame tracking: when the view changes between flushes
	// (e.g., two render.Context instances rendering to different targets),
	// reset frameRendered so the new view gets LoadOpClear on its first
	// pass. This prevents shapes from one Context leaking into another.
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}

	// Surface render pass LoadOp: first pass clears, subsequent passes
	// preserve existing content. This handles mid-frame flushes caused by
	// CPU fallback operations (e.g., DrawImage between GPU draw calls).
	// Without this, each flush would wipe previously rendered shapes.
	colorLoadOp := types.LoadOpClear
	stencilLoadOp := types.LoadOpClear
	if s.viewRendered(view) && !s.isSurfaceCarry(view) {
		// Returning to a view rendered earlier this frame (nested backdrop /
		// layer RT round-trip) must preserve its content — color AND stencil
		// (both were written by this frame's earlier pass; the stencil winding
		// is still live). A surface-carry view must NOT load stencil: its
		// winding bits belong to a finished frame (see isSurfaceCarry).
		colorLoadOp = types.LoadOpLoad
		stencilLoadOp = types.LoadOpLoad
	} else if s.hasColorContent(view) {
		// Backdrop seed / filter reseed, or a persistent surface carrying the
		// previous frame's composite: keep the COLOR, but never load stencil.
		// Stencil is transient per frame; loading a cross-frame stencil makes
		// stencil-then-cover fill paths to their bounding box (solid icons).
		colorLoadOp = types.LoadOpLoad
	}
	// Depth is ALWAYS cleared — never loaded. DepthStoreOp=Discard means
	// depth content is undefined after each render pass, so LoadOpLoad would
	// read garbage on subsequent passes. The depth clip pipeline (GPU-CLIP-003a)
	// writes Z=0.0 inside clip regions fresh each pass, so clearing to 1.0 is
	// always the correct initial state.
	depthLoadOp := types.LoadOpClear

	slogger().Debug("SURFPASS",
		"f", s.dbgFrame, "view", view, "w", w, "h", h,
		"colorOp", colorLoadOp, "stencilOp", stencilLoadOp,
		"vr", s.viewRendered(view), "carry", s.isSurfaceCarry(view))
	rpDesc := s.surfaceRenderPassDesc("session_surface_pass", view, colorLoadOp, stencilLoadOp, depthLoadOp)

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)
	s.applyScissorRect(rp)

	// Clip bind group is passed to each RecordDraws (must be bound AFTER
	// SetPipeline due to Vulkan pipeline layout requirement).
	clipBG := s.noClipBindGroup

	// Tier 1: SDF shapes (no stencil interaction).
	if sdfRes != nil && len(sdfShapes) > 0 {
		s.sdfPipeline.RecordDraws(rp, sdfRes, clipBG, s.frameMaskBindGroup(), nil)
	}

	// Tier 2a: Convex polygon fast-path (no stencil interaction).
	if convexRes != nil {
		s.convexRenderer.RecordDraws(rp, convexRes, clipBG, s.frameMaskBindGroup())
	}

	// Tier 2b: Stencil-then-cover paths.
	for i, bufs := range stencilRes {
		s.stencilRenderer.RecordPath(rp, bufs, stencilPaths[i].FillRule, clipBG, s.frameMaskBindGroup(), stencilPaths[i].BlendMode)
	}

	// Tier 4: MSDF text (rendered after shapes).
	if textRes != nil && len(textRes.drawCalls) > 0 {
		s.textPipeline.RecordDraws(rp, textRes, clipBG)
	}

	// Tier 6: Glyph mask text (rendered last, on top of all other geometry).
	if glyphMaskRes != nil && len(glyphMaskRes.drawCalls) > 0 {
		s.glyphMaskPipeline.RecordDraws(rp, glyphMaskRes, clipBG)
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// No CopyTextureToBuffer -- the surface is the resolve target.
	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end encoding: %w", err)
	}
	encoderConsumed = true

	// Submit the command buffer. Do NOT free any previous command buffers
	// here — multiple FlushGPUWithView calls per frame each produce a
	// command buffer. Freeing one mid-frame would vkResetCommandPool on a
	// pool whose command buffer is still in-flight (undefined behavior,
	// manifests as trail artifacts from incomplete MSAA resolve).
	// All command buffers are freed at the start of the NEXT frame
	// (BeginFrame) when VSync guarantees the GPU is done.
	// coalesce deferred dual-tex multi CB when present.
	if err := s.finishSurfaceSubmit(cmdBuf); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	// Mark that at least one render pass has been submitted this frame.
	// Subsequent mid-frame flushes will use LoadOpLoad to preserve content.
	s.frameRendered = true
	s.markViewRendered(view)

	return nil
}

// recordGroupDraws records all tier draw commands for a single group into
// the given render pass encoder. This is the inner loop of the grouped
// encode methods — called once per scissor group within a single render pass.
// recordGroupDraws encodes one scissor group's tiers into the open pass.
// ledger carries the SDF bind-dedup state: the surface pass threads its own
// ledger (shared across its groups within the pass), offscreen record passes
// pass nil and always take the full bind path.
func (s *GPURenderSession) recordGroupDraws(rp hal.RenderPassEncoder, gr *groupResources, ledger *PassBindLedger) {
	if slogger().Enabled(context.Background(), slog.LevelDebug) {
		nGpu, nImg, nText, nSDF, nConv, nSt := 0, 0, 0, 0, 0, 0
		if gr.gpuTexRes != nil {
			nGpu = len(gr.gpuTexRes.drawCalls)
		}
		if gr.imageRes != nil {
			nImg = len(gr.imageRes.drawCalls)
		}
		if gr.textRes != nil {
			nText = len(gr.textRes.drawCalls)
		}
		nSDF = len(gr.sdfShapes)
		if gr.convexRes != nil {
			nConv = 1
		}
		nSt = len(gr.stencilRes)
		slogger().Debug("GRP",
			"f", s.dbgFrame, "gpu", nGpu, "img", nImg, "text", nText,
			"sdf", nSDF, "conv", nConv, "stencil", nSt)
	}
	// AFTER SetPipeline and BEFORE Draw. Vulkan requires a valid pipeline
	// layout when calling vkCmdBindDescriptorSets.
	clipBG := gr.clipBindGroup

	// GPU-CLIP-003a: record depth clip draw BEFORE all content.
	// This populates the depth buffer with Z=0.0 where the clip geometry
	// exists. Content pipelines then use DepthCompare=GreaterEqual to
	// restrict rendering to the clipped region.
	if gr.hasDepthClip && gr.depthClipRes != nil {
		s.depthClipPipeline.RecordDraw(rp, gr.depthClipRes)
		s.passLedger.Invalidate()
	}

	// At sampleCount==1, the depth-clip boundary is binary (aliased).
	// Falls back to the frame mask (Context mask or disabled) when absent.
	maskBG := s.frameMaskBindGroup()
	if gr.hasDepthClip && gr.depthClipRes != nil && gr.depthClipRes.maskBG != nil {
		maskBG = gr.depthClipRes.maskBG
	}

	// Tier 1: SDF shapes (no stencil interaction). SDF carries the pass
	// ledger, so its Draws update it; every other tier invalidates below.
	if gr.sdfRes != nil && len(gr.sdfShapes) > 0 {
		s.sdfPipeline.RecordDraws(rp, gr.sdfRes, clipBG, maskBG, ledger, gr.hasDepthClip)
	}

	// Tier 2a: Convex polygon fast-path (no stencil interaction).
	if gr.convexRes != nil {
		s.convexRenderer.RecordDraws(rp, gr.convexRes, clipBG, maskBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 2b: Stencil-then-cover paths.
	if len(gr.stencilRes) > 0 {
		for i, bufs := range gr.stencilRes {
			s.stencilRenderer.RecordPath(rp, bufs, gr.stencilPaths[i].FillRule, clipBG, maskBG, gr.stencilPaths[i].BlendMode, gr.hasDepthClip)
		}
		s.passLedger.Invalidate()
	}

	// Tier 3: Textured quad images (CPU-uploaded).
	if gr.imageRes != nil && len(gr.imageRes.drawCalls) > 0 {
		s.imagePipeline.RecordDraws(rp, gr.imageRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 3b: GPU texture compositing (pre-existing GPU texture, zero upload).
	if gr.gpuTexRes != nil && len(gr.gpuTexRes.drawCalls) > 0 {
		s.imagePipeline.RecordDraws(rp, gr.gpuTexRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 4: MSDF text (rendered after shapes).
	if gr.textRes != nil && len(gr.textRes.drawCalls) > 0 {
		s.textPipeline.RecordDraws(rp, gr.textRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}

	// Tier 6: Glyph mask text (rendered last, on top of all other geometry).
	if gr.glyphMaskRes != nil && len(gr.glyphMaskRes.drawCalls) > 0 {
		s.glyphMaskPipeline.RecordDraws(rp, gr.glyphMaskRes, clipBG, gr.hasDepthClip)
		s.passLedger.Invalidate()
	}
}

// applyGroupScissor sets or clears the scissor rect on the render pass for
// a given group. When rect is nil, the scissor is reset to the full
// framebuffer (w x h). When non-nil, the scissor clips to the given rect.
func (s *GPURenderSession) applyGroupScissor(rp hal.RenderPassEncoder, rect *[4]uint32, w, h uint32) bool {
	if rect != nil {
		// Clamp to the render target: wgpu requires scissor ⊆ target bounds
		// and silently drops the whole encode when violated. Bounds-sized RTs
		// (PictureTextureCache recordLocal) legitimately receive clip rects
		// in surface coordinates that extend past the small offscreen view.
		x0 := rect[0]
		y0 := rect[1]
		x1 := minU32(rect[0]+rect[2], w)
		y1 := minU32(rect[1]+rect[3], h)
		if x1 <= x0 || y1 <= y0 {
			// Skia isClipEmpty: an empty clip covers no pixels — the caller
			// must skip the draw. Setting no scissor here would leave a
			// stale or full scissor active and paint outside the clip.
			return false
		}
		rp.SetScissorRect(x0, y0, x1-x0, y1-y0)
	} else {
		rp.SetScissorRect(0, 0, w, h)
	}
	return true
}

func minU32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}

// applyGroupScissorWithDamage sets the scissor for a group, intersected with
// the frame damage rect. When damage is empty (full-frame render), behaves
// identically to applyGroupScissor. When damage is non-empty, the effective
// scissor is the intersection of group clip and damage — preventing draws
// outside the damage region that would corrupt LoadOpLoad preserved content.
// Returns false when intersection is empty (caller should skip the draw).
func (s *GPURenderSession) applyGroupScissorWithDamage(rp hal.RenderPassEncoder, rect *[4]uint32, w, h uint32, damage image.Rectangle) bool {
	if damage.Empty() {
		return s.applyGroupScissor(rp, rect, w, h)
	}

	x, y, dw, dh, valid := computeDamageScissor(rect, w, h, damage)
	if !valid {
		return false
	}
	rp.SetScissorRect(x, y, dw, dh)
	return true
}

// applyGroupScissorWithDamageRects is the multi-rect form of
// applyGroupScissorWithDamage. Instead of using a global damage union (which
// over-widens scissor when distant rects exist), it unions only those damage
// rects that overlap this group.
//
// Semantics:
//   - no damage rects → full group scissor (same as empty single damage)
//   - damage present but none overlaps group → skip draw (return false)
//   - otherwise → scissor = group ∩ relevant damage union
func (s *GPURenderSession) applyGroupScissorWithDamageRects(rp hal.RenderPassEncoder, rect *[4]uint32, w, h uint32, damageRects []image.Rectangle) bool {
	if len(damageRects) == 0 {
		return s.applyGroupScissor(rp, rect, w, h)
	}
	relevant := damageRectsRelevantToGroup(rect, w, h, damageRects)
	slogger().Debug("GSC", "f", s.dbgFrame, "clip", rect, "relevant", relevant, "dmg", damageRects)
	if relevant.Empty() {
		slogger().Debug("GROUPSKIP", "rect", rect, "w", w, "h", h, "dmg", damageRects)
		return false
	}
	return s.applyGroupScissorWithDamage(rp, rect, w, h, relevant)
}

// encodeSubmitReadbackGrouped encodes a single render pass with per-group
// scissor state changes, then copies the resolve texture to a staging buffer
// for CPU readback. This is the grouped version of encodeSubmitReadback.
func (s *GPURenderSession) encodeSubmitReadbackGrouped(
	w, h uint32,
	grpRes []groupResources,
	target render.GPURenderTarget,
	baseLayerRes *imageFrameResources,
) error {
	if s.textures.resolveTex == nil || s.textures.resolveView == nil ||
		s.textures.stencilView == nil ||
		(s.sampleCount > 1 && s.textures.msaaView == nil) {
		return fmt.Errorf("offscreen textures destroyed (concurrent resize?)")
	}

	encoder, err := s.device.CreateCommandEncoder(sessionEncoderDesc)
	s.lastSubmitStats.EncodersCreated++
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Unified render pass descriptor with MSAA color + stencil + resolve.
	rpDesc := &hal.RenderPassDescriptor{
		Label:            "session_unified_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{s.colorAttachment(s.textures.resolveView, types.LoadOpClear)},
		DepthStencilAttachment: &hal.RenderPassDepthStencilAttachment{
			View:              s.textures.stencilView,
			DepthLoadOp:       types.LoadOpClear,
			DepthStoreOp:      types.StoreOpDiscard,
			DepthClearValue:   1.0,
			StencilLoadOp:     types.LoadOpClear,
			StencilStoreOp:    types.StoreOpStore,
			StencilClearValue: 0,
		},
	}

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// Base layer: pixmap textured quad drawn FIRST, before all tiers (ADR-015).
	if baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0 {
		rp.SetScissorRect(0, 0, w, h)
		s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
	}

	// Render each group with its scissor rect applied.
	for i := range grpRes {
		if !s.applyGroupScissor(rp, grpRes[i].scissorRect, w, h) {
			continue
		}
		s.recordGroupDraws(rp, &grpRes[i], nil)
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// VK-LAYOUT-001: After MSAA resolve the texture is in
	// COLOR_ATTACHMENT_OPTIMAL layout. CopyTextureToBuffer requires
	// TRANSFER_SRC_OPTIMAL. Insert an explicit barrier to transition.
	encoder.TransitionTextures([]hal.TextureBarrier{{
		Texture: s.textures.resolveTex,
		Usage: hal.TextureUsageTransition{
			OldUsage: types.TextureUsageRenderAttachment,
			NewUsage: types.TextureUsageCopySrc,
		},
	}})

	// Mark encoder as consumed before handing to copySubmitAndReadback,
	// which calls Finish() internally.
	encoderConsumed = true

	// Encode copy and submit, then read back pixels to the target.
	return s.copySubmitAndReadback(encoder, w, h, target)
}

// isBlitOnly returns true when the frame contains only textured quads (base
// layer and/or overlay GPU textures) with zero vector shapes that need MSAA.
// Allows overlay-only frames (no base layer) for damage-aware compositing:
// LoadOpLoad preserves previous content, overlays blit only the changed region.
// compositeFullReason is the pure reason classifier for the surface
// composite decision. It mirrors the encoding gates exactly: no damage →
// no_damage; MSAA cannot preserve the pre-resolve surface → msaa; a target
// that never held a full composite → fresh_target; otherwise the frame is
// damage-scissored ("").
func compositeFullReason(sampleCount int, hasDamage, viewRendered bool) string {
	if !hasDamage {
		return "no_damage"
	}
	if sampleCount > 1 {
		return "msaa"
	}
	if !viewRendered {
		return "fresh_target"
	}
	return ""
}

func (s *GPURenderSession) isBlitOnly(grpRes []groupResources, baseLayerRes *imageFrameResources) bool {
	hasBase := baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0
	hasOverlay := false
	for i := range grpRes {
		gr := &grpRes[i]
		if (gr.sdfRes != nil && gr.sdfRes.vertCount > 0) ||
			(gr.convexRes != nil && gr.convexRes.vertCount > 0) ||
			len(gr.stencilRes) > 0 ||
			(gr.imageRes != nil && len(gr.imageRes.drawCalls) > 0) ||
			(gr.textRes != nil && len(gr.textRes.drawCalls) > 0) ||
			(gr.glyphMaskRes != nil && len(gr.glyphMaskRes.drawCalls) > 0) {
			return false
		}
		// gpuTexRes (GPU texture overlays from RepaintBoundary) are textured
		// quads — same shader as base layer, no MSAA needed. Allow them in
		// the blit-only fast path.
		if gr.gpuTexRes != nil && len(gr.gpuTexRes.drawCalls) > 0 {
			hasOverlay = true
		}
	}
	return hasBase || hasOverlay
}

func (s *GPURenderSession) blitClipBG(gr *groupResources) hal.BindGroup {
	if gr != nil && gr.clipBindGroup != nil {
		return gr.clipBindGroup
	}
	return s.noClipBindGroup
}

// encodeBlitOnlyPass renders textured quads directly to the swapchain surface
// in a non-MSAA (1x) render pass. No MSAA texture, no depth/stencil, no resolve.
// This is the compositor fast path (ADR-016) — 93% bandwidth reduction vs 4x MSAA.
func (s *GPURenderSession) encodeBlitOnlyPass(
	view hal.TextureView, w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.ensureImageBlitPipeline(); err != nil {
		return fmt.Errorf("ensure blit pipeline: %w", err)
	}

	encoder, err := s.device.CreateCommandEncoder(sessionBlitEncoderDesc)
	s.lastSubmitStats.EncodersCreated++
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Preserve prior content when this view already has a resolved frame.
	// Damage rects force LoadOpLoad (partial update). advanced-blend
	// resolve also needs LoadOpLoad: base+HUD were already painted into
	// frameScratch via MSAA resolve; overlay-only dual-tex blits must not
	// clear the whole scratch (was wiping FPS text to black).
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}
	hasDamage := len(damageRects) > 0
	loadOp := types.LoadOpClear
	if s.viewRendered(view) || hasDamage || s.hasColorContent(view) {
		loadOp = types.LoadOpLoad
	}
	// Offscreen isolation RTs (layer / effect publish) start transparent —
	// Skia saveLayer semantics. The window surface keeps the opaque black
	// base so uncovered pixels present as the frame background.
	clearAlpha := 1.0
	if s.offscreenBlitTarget {
		clearAlpha = 0
	}

	rp, err := encoder.BeginRenderPass(&hal.RenderPassDescriptor{
		Label: "session_blit_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{{
			View:       view,
			LoadOp:     loadOp,
			StoreOp:    types.StoreOpStore,
			ClearValue: types.Color{R: 0, G: 0, B: 0, A: clearAlpha},
		}},
	})
	if err != nil {
		return fmt.Errorf("begin blit render pass: %w", err)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// ADR-028: base layer drawn once per damage rect (per-draw dynamic scissor).
	// Multi-rect: N small scissors. Single rect: 1 scissor. No rects: full surface.
	//
	// Fresh/unknown target: when frameRendered is false the target image has
	// never been fully composited (first frame, swapchain image rotation with
	// per-frame views, resize). Scissoring to damage rects then leaves the
	// untouched areas with stale/absent content (black window, single-block
	// artifact). Composite the full frame so every image carries the complete
	// scene (skia/flutter composite-pass semantics); the damage scissor is
	// only safe once the same image already holds the full composite.
	fullSurface := !s.viewRendered(view)
	if hasDamage && !fullSurface {
		for _, dr := range damageRects {
			dx, dy, dw, dh, valid := computeDamageScissor(nil, w, h, dr)
			if valid {
				rp.SetScissorRect(dx, dy, dw, dh)
				s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
			}
		}
	} else {
		s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
	}

	// Draw GPU texture overlays (e.g., RepaintBoundary cached textures).
	// ADR-028: per-overlay scissor from group-relevant damage only.
	// Distant multi-rect damage no longer inflates one global AABB.
	// Layer clip always applies (same as the grouped pass, which sets the
	// group scissor unconditionally): fullSurface only skips the damage
	// intersection, never the clip. Skipping both left viewport-clipped
	// blits (B/C text bands carry a 200px cull margin) unclipped on every
	// full-surface present.
	for i := range grpRes {
		gr := &grpRes[i]
		if gr.gpuTexRes == nil || len(gr.gpuTexRes.drawCalls) == 0 {
			continue
		}
		if fullSurface {
			if !s.applyGroupScissor(rp, gr.scissorRect, w, h) {
				continue
			}
			s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			continue
		}
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, gr.scissorRect, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
			continue
		}
		// Per-rect scissor: the AABB of distant damage rects would repaint
		// the non-damaged gap with this group's content (erasing static
		// pixels between two damage rects).
		for _, dr := range damageRectsForGroup(gr.scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("blit render pass End failed", "err", endErr)
	}

	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end blit encoding: %w", err)
	}
	encoderConsumed = true

	// coalesce deferred dual-tex multi CB with blit CB.
	// Do NOT free previous command buffers mid-frame — see encodeSubmitSurface.
	if err := s.finishSurfaceSubmit(cmdBuf); err != nil {
		return fmt.Errorf("submit blit: %w", err)
	}
	s.frameRendered = true
	s.markViewRendered(view)
	s.lastView = view

	return nil
}

// surfaceTexturesReady rejects encoding against a retired depth view.
// Another window's purge/resize may retire it between ensure and encode
// (shared device, N sessions). Fail clean like the offscreen path
// instead of handing a nil view to BeginRenderPass (native abort /
// Go panic).
func (s *GPURenderSession) surfaceTexturesReady() error {
	if s.textures.stencilView == nil {
		return fmt.Errorf("surface textures destroyed (concurrent resize/purge?)")
	}
	return nil
}

// encodeSubmitSurfaceGrouped encodes a single render pass with per-group
// scissor state changes, resolving directly to the given view. No readback
// occurs. This is the grouped version of encodeSubmitSurface.
func (s *GPURenderSession) encodeSubmitSurfaceGrouped(
	view hal.TextureView,
	w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.surfaceTexturesReady(); err != nil {
		return err
	}
	encoder, err := s.device.CreateCommandEncoder(sessionSurfaceEncoderDesc)
	if err != nil {
		return fmt.Errorf("create command encoder: %w", err)
	}
	s.lastSubmitStats.EncodersCreated++
	// defer-based safety net ensures the encoder
	// is always finalized even if a panic or unexpected error path is hit.
	// DiscardEncoding is idempotent (no-op if already released by Finish).
	encoderConsumed := false
	defer func() {
		if !encoderConsumed {
			encoder.DiscardEncoding()
		}
	}()

	// Per-view frame tracking (same as encodeSubmitSurface).
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}

	// Surface render pass LoadOp: first pass clears, subsequent passes
	// preserve existing content. This handles mid-frame flushes caused by
	// CPU fallback operations (e.g., DrawImage between GPU draw calls).
	colorLoadOp := types.LoadOpClear
	stencilLoadOp := types.LoadOpClear
	if s.viewRendered(view) && !s.isSurfaceCarry(view) {
		// Returning to a view rendered earlier this frame (nested backdrop /
		// layer RT round-trip) must preserve its content — color AND stencil
		// (both were written by this frame's earlier pass; the stencil winding
		// is still live). A surface-carry view must NOT load stencil: its
		// winding bits belong to a finished frame (see isSurfaceCarry).
		colorLoadOp = types.LoadOpLoad
		stencilLoadOp = types.LoadOpLoad
	} else if s.hasColorContent(view) {
		// Backdrop seed / filter reseed, or a persistent surface carrying the
		// previous frame's composite: keep the COLOR, but never load stencil.
		// Stencil is transient per frame; loading a cross-frame stencil makes
		// stencil-then-cover fill paths to their bounding box (solid icons).
		colorLoadOp = types.LoadOpLoad
	}
	// Depth is ALWAYS cleared — never loaded. DepthStoreOp=Discard means
	// depth content is undefined after each render pass, so LoadOpLoad would
	// read garbage on subsequent passes. The depth clip pipeline (GPU-CLIP-003a)
	// writes Z=0.0 inside clip regions fresh each pass, so clearing to 1.0 is
	// always the correct initial state.
	depthLoadOp := types.LoadOpClear

	// Encode content. Bind-group layouts differ across tiers (stencil fill
	// min_binding_size=None vs SDF Some(16) vs textured_quad Some(80)+tex).
	// wgpu validates the currently set bind groups against each new pipeline;
	// a single long pass that switches stencil→SDF/image can therefore
	// validation-panic on submit. We still use one
	// pass for throughput, but each Record* rebinds group 0 after SetPipeline.
	// If a group's draw list is empty after damage scissor, it is skipped.
	slogger().Debug("SURFPASS",
		"f", s.dbgFrame, "view", view, "w", w, "h", h,
		"colorOp", colorLoadOp, "stencilOp", stencilLoadOp,
		"vr", s.viewRendered(view), "carry", s.isSurfaceCarry(view))
	rpDesc := s.surfaceRenderPassDesc("session_surface_pass", view, colorLoadOp, stencilLoadOp, depthLoadOp)

	rp, rpErr := encoder.BeginRenderPass(rpDesc)
	if rpErr != nil {
		return fmt.Errorf("begin render pass: %w", rpErr)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// New pass generation. The surface pass threads its own ledger through
	// the groups below (offscreen record passes pass nil and take the full
	// bind path). The ledger object stays session-local — never stored on
	// the shared SDF pipeline, so concurrent windows cannot observe or
	// mutate each other's dedup state.
	s.passLedger.BeginPassLedger()

	// Base layer: pixmap textured quad drawn FIRST, before all tiers (ADR-015).
	// Damage frames draw it once per damage rect: the base is opaque, so the
	// AABB of distant rects would repaint (and erase) the gap between them.
	if baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0 {
		if len(damageRects) > 0 {
			for _, dr := range damageRects {
				if dx, dy, dw, dh, ok := computeDamageScissor(nil, w, h, dr); ok {
					rp.SetScissorRect(dx, dy, dw, dh)
					s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
					s.passLedger.Invalidate()
				}
			}
		} else {
			rp.SetScissorRect(0, 0, w, h)
			s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
			s.passLedger.Invalidate()
		}
	}

	// Render each group with its scissor rect applied. Per-rect when damaged:
	// a group scissored to the AABB of distant damage rects repaints the
	// non-damaged gap and erases static pixels there.
	for i := range grpRes {
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, grpRes[i].scissorRect, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], &s.passLedger)
			}
			continue
		}
		for _, dr := range damageRectsForGroup(grpRes[i].scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], &s.passLedger)
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("render pass End failed", "err", endErr)
	}

	// No CopyTextureToBuffer -- the surface is the resolve target.
	cmdBuf, err := encoder.Finish()
	if err != nil {
		return fmt.Errorf("end encoding: %w", err)
	}
	encoderConsumed = true

	// coalesce deferred dual-tex multi CB with this blit/surface CB.
	// Do NOT free previous command buffers mid-frame — see encodeSubmitSurface.
	if err := s.finishSurfaceSubmit(cmdBuf); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	// Mark that at least one render pass has been submitted this frame.
	s.frameRendered = true
	s.markViewRendered(view)

	return nil
}

// encodeToEncoder records a surface render pass into an external command encoder
// WITHOUT creating the encoder or submitting. The caller is responsible for
// encoder.Finish() + queue.Submit(). Used for single-command-buffer frames
// where multiple contexts share one encoder (ADR-017, Flutter Impeller pattern).
func (s *GPURenderSession) encodeToEncoder(
	encoder hal.CommandEncoder,
	view hal.TextureView,
	w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.surfaceTexturesReady(); err != nil {
		return err
	}
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}

	colorLoadOp := types.LoadOpClear
	stencilLoadOp := types.LoadOpClear
	if s.viewRendered(view) && !s.isSurfaceCarry(view) {
		// Returning to a view rendered earlier this frame (nested backdrop /
		// layer RT round-trip) must preserve its content — color AND stencil
		// (both were written by this frame's earlier pass; the stencil winding
		// is still live). A surface-carry view must NOT load stencil: its
		// winding bits belong to a finished frame (see isSurfaceCarry).
		colorLoadOp = types.LoadOpLoad
		stencilLoadOp = types.LoadOpLoad
	} else if s.hasColorContent(view) {
		// Backdrop seed / filter reseed, or a persistent surface carrying the
		// previous frame's composite: keep the COLOR, but never load stencil.
		// Stencil is transient per frame; loading a cross-frame stencil makes
		// stencil-then-cover fill paths to their bounding box (solid icons).
		colorLoadOp = types.LoadOpLoad
	}
	// Depth always cleared (see encodeSubmitSurfaceGrouped comment).
	depthLoadOp := types.LoadOpClear

	rp, err := encoder.BeginRenderPass(&hal.RenderPassDescriptor{
		Label:            "session_shared_surface_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{s.colorAttachment(view, colorLoadOp)},
		DepthStencilAttachment: &hal.RenderPassDepthStencilAttachment{
			View:              s.textures.stencilView,
			DepthLoadOp:       depthLoadOp,
			DepthStoreOp:      types.StoreOpDiscard,
			DepthClearValue:   1.0,
			StencilLoadOp:     stencilLoadOp,
			StencilStoreOp:    types.StoreOpStore,
			StencilClearValue: 0,
		},
	})
	if err != nil {
		return fmt.Errorf("begin shared render pass: %w", err)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	if baseLayerRes != nil && len(baseLayerRes.drawCalls) > 0 {
		if len(damageRects) > 0 {
			for _, dr := range damageRects {
				if dx, dy, dw, dh, ok := computeDamageScissor(nil, w, h, dr); ok {
					rp.SetScissorRect(dx, dy, dw, dh)
					s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
				}
			}
		} else {
			rp.SetScissorRect(0, 0, w, h)
			s.imagePipeline.RecordDraws(rp, baseLayerRes, s.noClipBindGroup)
		}
	}

	// Per-rect damage scissor inside each group (gaps between distant rects
	// must stay untouched).
	for i := range grpRes {
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, grpRes[i].scissorRect, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], nil)
			}
			continue
		}
		for _, dr := range damageRectsForGroup(grpRes[i].scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.recordGroupDraws(rp, &grpRes[i], nil)
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("shared render pass End failed", "err", endErr)
	}

	s.frameRendered = true
	s.markViewRendered(view)
	return nil
}

// encodeBlitToEncoder records a non-MSAA blit pass into an external encoder.
// Same as encodeBlitOnlyPass but without encoder creation or submit.
func (s *GPURenderSession) encodeBlitToEncoder(
	encoder hal.CommandEncoder,
	view hal.TextureView,
	w, h uint32,
	grpRes []groupResources,
	baseLayerRes *imageFrameResources,
	damageRects []image.Rectangle,
) error {
	if err := s.ensureImageBlitPipeline(); err != nil {
		return fmt.Errorf("ensure blit pipeline: %w", err)
	}

	// Shared-encoder composite
	// onto frameScratch must LoadOpLoad so base+HUD survive dual-tex overlays.
	if view != s.lastView {
		s.frameRendered = false
		s.lastView = view
	}
	hasDamage := len(damageRects) > 0
	loadOp := types.LoadOpClear
	if s.viewRendered(view) || hasDamage || s.hasColorContent(view) {
		loadOp = types.LoadOpLoad
	}
	// Same offscreen/surface clear split as encodeBlitOnlyPass.
	clearAlpha := 1.0
	if s.offscreenBlitTarget {
		clearAlpha = 0
	}

	rp, err := encoder.BeginRenderPass(&hal.RenderPassDescriptor{
		Label: "session_shared_blit_pass",
		ColorAttachments: []hal.RenderPassColorAttachment{{
			View:       view,
			LoadOp:     loadOp,
			StoreOp:    types.StoreOpStore,
			ClearValue: types.Color{R: 0, G: 0, B: 0, A: clearAlpha},
		}},
	})
	if err != nil {
		return fmt.Errorf("begin shared blit pass: %w", err)
	}
	rp.SetViewport(0, 0, float32(w), float32(h), 0, 1)

	// ADR-028: base layer per-rect scissor (same as encodeBlitOnlyPass).
	if hasDamage {
		for _, dr := range damageRects {
			dx, dy, dw, dh, valid := computeDamageScissor(nil, w, h, dr)
			if valid {
				rp.SetScissorRect(dx, dy, dw, dh)
				s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
			}
		}
	} else {
		s.imagePipeline.RecordBlitDraws(rp, baseLayerRes, s.noClipBindGroup)
	}

	// overlay scissor uses per-rect group damage (same as encodeBlitOnlyPass):
	// the AABB of distant damage rects would repaint the non-damaged gap.
	for i := range grpRes {
		gr := &grpRes[i]
		if gr.gpuTexRes == nil || len(gr.gpuTexRes.drawCalls) == 0 {
			continue
		}
		if len(damageRects) == 0 {
			if s.applyGroupScissor(rp, gr.scissorRect, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
			continue
		}
		for _, dr := range damageRectsForGroup(gr.scissorRect, w, h, damageRects) {
			rr := [4]uint32{uint32(dr.Min.X), uint32(dr.Min.Y), uint32(dr.Dx()), uint32(dr.Dy())}
			if s.applyGroupScissor(rp, &rr, w, h) {
				s.imagePipeline.RecordBlitDraws(rp, gr.gpuTexRes, s.blitClipBG(gr))
			}
		}
	}

	if endErr := rp.End(); endErr != nil {
		slogger().Warn("shared blit pass End failed", "err", endErr)
	}

	s.frameRendered = true
	s.markViewRendered(view)
	return nil
}

// SDFPipeline returns the SDF render pipeline.
func (s *GPURenderSession) SDFPipeline() *SDFRenderPipeline {
	return s.sdfPipeline
}

// StencilRendererRef returns the stencil renderer.
func (s *GPURenderSession) StencilRendererRef() *StencilRenderer {
	return s.stencilRenderer
}

// SetSDFPipeline sets an external SDF pipeline for the session to use.
// The session does not own the pipeline and will not destroy it.
func (s *GPURenderSession) SetSDFPipeline(p *SDFRenderPipeline) {
	s.sdfPipeline = p
	s.ownsShapePipelines = false
	s.pipelinesReady = false
}

// ConvexRendererRef returns the convex renderer.
func (s *GPURenderSession) ConvexRendererRef() *ConvexRenderer {
	return s.convexRenderer
}

// SetConvexRenderer sets an external convex renderer for the session to use.
// The session does not own the renderer and will not destroy it.
// SetMaskBindLayout injects the shared mask bind layout for standalone
// sessions: production sessions receive it from GPUShared
// (gpu_render_context.go hands sharedMask over); tests building sessions
// without a shared must inject it or pipelines needing the mask layout fail
// validation (campaign).
func (s *GPURenderSession) SetMaskBindLayout(layout hal.BindGroupLayout) {
	if s == nil || layout == nil {
		return
	}
	s.maskBindLayout = layout
}

func (s *GPURenderSession) SetConvexRenderer(r *ConvexRenderer) {
	s.convexRenderer = r
	s.ownsShapePipelines = false
	s.pipelinesReady = false
}

// SetStencilRenderer sets an external stencil renderer for the session to use.
// The session does not own the renderer and will not destroy it.
func (s *GPURenderSession) SetStencilRenderer(r *StencilRenderer) {
	s.stencilRenderer = r
	s.ownsShapePipelines = false
	s.pipelinesReady = false
}

// MarkOwnsShapePipelines forces this session to create and retain its own
// SDF/convex/stencil pipelines (effect offscreens with preferSampleCount1).
func (s *GPURenderSession) MarkOwnsShapePipelines() {
	if s != nil {
		s.ownsShapePipelines = true
		s.pipelinesReady = false
	}
}

// RenderSessionStats holds diagnostic statistics for the render session.
type RenderSessionStats struct {
	SDFBindGroup     bool
	ConvexBindGroup  bool
	ImageBindGroups  int
	TextBindGroups   int
	GlyphBindGroups  int
	GPUTexBindGroups int
	PendingRelease   int
	StencilPoolSize  int
}

// Stats returns render session statistics for diagnostics.
func (s *GPURenderSession) Stats() RenderSessionStats {
	return RenderSessionStats{
		SDFBindGroup:     s.sdfBindGroup != nil,
		ConvexBindGroup:  s.convexBindGroup != nil,
		ImageBindGroups:  len(s.imageBindGroups),
		TextBindGroups:   len(s.textBindGroups),
		GlyphBindGroups:  len(s.glyphMaskBindGroups),
		GPUTexBindGroups: s.gpuTexBGCacheCount(),
		PendingRelease:   len(s.pendingBindGroupRelease),
		StencilPoolSize:  len(s.stencilBufPool),
	}
}
