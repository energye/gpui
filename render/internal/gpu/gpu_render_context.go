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
	"sync"
	"sync/atomic"
	"unsafe"

	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/gpu/res"
)

// GPURenderContext holds per-render.Context GPU state: pending draw commands,
// clip state, frame tracking, and its own render session. Each render.Context
// lazily creates one GPURenderContext, ensuring isolated pending command
// queues and independent LoadOp tracking.
//
// This follows the enterprise pattern: Skia SurfaceFillContext.fOpsTask
// (per-surface), Flutter EntityPass (per-layer), Vello Scene (per-call).
//
// GPURenderContext references the shared GPUShared for device, pipelines,
// and atlas engines but never owns them.
type GPURenderContext struct {
	shared *GPUShared

	// colorFormat is the render-pass color attachment format these pipelines are
	// built for. Zero means the historical BGRA8 session target; a float
	// target sets it before the pipelines are created.
	colorFormat types.TextureFormat

	// offscreenFormatFalls counts float-format offscreen requests that fell
	// back to the 8-bit target (observability, no silent degradation).
	offscreenFormatFalls atomic.Uint64

	// tonemapPipe lazily builds the 16F→8bit tonemap pass for TonemapView.
	// Guarded by tonemapMu; destroyed in Close.
	tonemapMu   sync.Mutex
	tonemapPipe *tonemapPipeline

	// deviceGen is GPUShared.deviceGen at last session (re)build.
	deviceGen uint64

	// Per-context render session (owns frame textures: MSAA, depth, resolve).
	session *GPURenderSession

	// seededViews records views whose content was uploaded out-of-band before a
	// session existed (the offscreen layer context is created lazily, so the
	// backdrop/filter seed can arrive before its first flush). The marks are
	// re-applied when the session is created and cleared at frame boundaries /
	// device rebuild so pooled views do not inherit stale LoadOp state.
	seededViews []hal.TextureView

	// Per-context pending command queues.
	pendingShapes         []SDFRenderShape
	pendingConvexCommands []ConvexDrawCommand
	// Scratch backing for QueueColoredMesh (avoid per-triangle heap allocs).
	// Slices in pending ConvexDrawCommand point into these until Flush clears.
	convexMeshPts []render.Point
	convexMeshVCs [][4]float32
	// Pre-packed GPU verts: TriangleList mesh packs once at Queue.
	convexMeshPacked []byte
	// uint16 index scratch for indexed mesh commands (DrawIndexed).
	convexMeshIdx             []uint16
	pendingStencilPaths       []StencilPathCommand
	pendingImageCommands      []ImageDrawCommand
	pendingGPUTextureCommands []GPUTextureDrawCommand
	// pendingLinearFixedReqs counts fixed-function draws that requested linear
	// blending while their target view was still unknown (public Context draws
	// queue before FlushGPUWithView binds the target). Flush resolves them
	// against the format actually rendered to, so telemetry never reports a
	// degradation that the sRGB target already avoids.
	pendingLinearFixedReqs int
	// Brush cover results retained until after Flush (no-readback N1/N2).
	pendingBrushCoverResults []brushCoverResult
	pendingTextBatches       []TextBatch
	pendingGlyphMaskBatches  []GlyphMaskBatch
	// Owned backing store for glyph mask quads (LayoutText may reuse scratch).
	glyphMaskQuadStore []GlyphMaskQuad
	baseLayer          *GPUTextureDrawCommand
	pendingTarget      render.GPURenderTarget
	hasPendingTarget   bool
	// presentStash holds View-nil parent draws deferred across layer RT work.
	// Avoids mid-frame offscreen Flush of the whole base scene when entering a layer.
	presentStash presentPendingStash
	// offscreen suspends the main command stream during an isolated sub-pass
	// (PictureTextureCache record → its own offscreen view). See offscreenPass.
	offscreen offscreenPass

	// Per-context clip state.
	clipRect        *[4]uint32
	clipRRect       *ClipParams
	clipPath        *render.Path    // arbitrary clip path for depth clipping (GPU-CLIP-003a)
	clipFillRule    render.FillRule // fill rule of clipPath (winding/even-odd)
	scissorSegments []scissorSegment
	scissorGroups   []ScissorGroup
	scissorRects    [][4]uint32
	scissorClips    []ClipParams

	// Per-tier batch seal flags prevent merging across scissor boundaries.
	// Two separate flags needed: a single shared flag would be consumed by
	// the first Queue call (e.g., QueueText), allowing the second tier
	// (e.g., QueueGlyphMask) to merge across the same boundary.
	textBatchSealed  bool // seals QueueText (MSDF Tier 4)
	glyphBatchSealed bool // seals QueueGlyphMask (Tier 6)

	// Per-context frame tracking (fixes LoadOp corruption).
	// When frameRendered is true, subsequent render passes use LoadOpLoad.
	// Reset by BeginFrame() at the start of each frame.
	frameRendered bool

	// Set when Flush absorbed pending into target.Data (View-nil). Context
	// ApplyImageFilterGraph must re-seed from pixmap afterward (Multiply+filter).
	flushedPendingToData bool
	lastView             hal.TextureView

	// Per-context scene stats (for Auto pipeline mode).
	sceneStats render.SceneStats

	// residual brush bootstrap diagnostic (ColorAt stage + GPU blit).
	brushBootstrapReason string
	// lastBrushPathKind: session-inline (true GPU) vs GPU* bootstrap (v3.9).
	lastBrushPathKind brushPathKind
	pipelineMode      render.PipelineMode

	// Anti-aliasing state for GPU rendering (propagated from Context).
	antiAlias bool
	// preferSampleCount1 forces the per-context session to use 1x samples.
	// Effect RTs (glow/filter offscreens) do not need 4x MSAA resolve every frame.
	preferSampleCount1 bool

	// Shared command encoder for single-command-buffer frames (ADR-017).
	// When set, Flush records render passes into this encoder instead of
	// creating its own + submitting. The caller owns Finish + Submit.
	sharedEncoder hal.CommandEncoder

	// Deferred advanced-blend layer pops (Multiply/Screen/…). PopLayer during
	// draw often has no surface View yet (present View arrives at
	// PresentFrameFull). We keep the layer RT and dual-tex at Flush time when
	// dest View exists — zero mid-draw PollWait readback.
	pendingAdvancedLayers []pendingAdvancedLayer
	// offscreenFlush marks a FlushOffscreen self-flush (layer/effect RT). Such a
	// flush must not consume advanced pops whose destination is the parent
	// surface; they stay queued until the parent/present flush.
	offscreenFlush bool
	// offscreenBase marks a FlushOffscreen whose RT stands in for the base
	// surface (effect publish). Base-destined advanced pops must resolve
	// into that RT instead of waiting for a later base flush.
	offscreenBase bool

	// frameScratch is a BGRA offscreen with CopySrc|TextureBinding used when
	// advanced blends must sample dest. Swapchain textures are RENDER_ATTACHMENT
	// only and cannot be dual-tex sources.
	frameScratchTex  hal.Texture
	frameScratchView hal.TextureView
	frameScratchW    int
	frameScratchH    int

	// compSurface is the persistent composite surface for backends
	// whose swapchain does not preserve its back buffer (wgpu-native rotates
	// images): the frame composites into it with carry semantics (color
	// loads across frames, stencil cleared per pass, damage scissors) and
	// the present blits it full-screen onto the acquired swapchain view.
	// Separate from frameScratch — the advanced-pop scratch is forced
	// clear per use and its LoadOpClear contract is pixel-locked by tests.
	compSurfaceTex   hal.Texture
	compSurfaceView  hal.TextureView
	compSurfaceW     int
	compSurfaceH     int
	layerReleaseHold []func()
	// dual-tex resolve scratch (avoid per-resolve make on the layer blend path).
	dualTexViewOpsScratch []dualTexViewBlendOp

	// offscreenCache pools layer/effect RTs by size through res.Cache
	// (BudgetLayerOffscreen). Natives register under a dedicated per-context
	// owner in the shared device registry; the cache is thread-safe, the
	// mutex only guards lazy construction / teardown. Takes run on the raster
	// thread while returns (deferred releases ≥2 frames later), purges and
	// Close may run elsewhere.
	offscreenCache   *res.Cache
	offscreenOwner   res.Owner
	offscreenCacheMu sync.Mutex
}

// offscreenRT is one pooled layer/effect render target (BGRA8 + view).
type offscreenRT struct {
	tex  hal.Texture
	view hal.TextureView
}

// Release destroys the view before its texture.
func (o *offscreenRT) Release() {
	if o == nil {
		return
	}
	if o.view != nil {
		o.view.Destroy()
		o.view = nil
	}
	if o.tex != nil {
		o.tex.Destroy()
		o.tex = nil
	}
}

// offscreenRTBytes is the real per-entry byte size for the key's format
// (RGBA16Float = 8 B/px, 8-bit = 4 B/px), so the layer-offscreen budget and the
// hal VRAM ledger charge the same number.
func offscreenRTBytes(k res.CacheKey) uint64 {
	f := types.TextureFormat(k.Format)
	if f == types.TextureFormatUndefined {
		f = defaultColorFormat
	}
	return hal.VramTextureBytes(types.Extent3D{Width: k.W, Height: k.H, DepthOrArrayLayers: 1}, 1, 1, 1, f)
}

// pendingAdvancedLayer is a PopLayer advanced blend resolved at Flush.
type pendingAdvancedLayer struct {
	srcView gpucontext.TextureView
	srcW    int
	srcH    int
	damage  image.Rectangle
	mode    render.BlendMode
	opacity float64
	// linear: composite this pop in linear light (the layer route
	// used to be hardcoded sRGB on both blend legs).
	linear bool
	// dstView is the parent surface the layer must blend into. Zero means the
	// base/present surface; a non-zero view is an enclosing layer RT (nested
	// advanced saveLayer). Resolve only pops whose destination is the target
	// being flushed, otherwise a later layer self-flush would blend them into
	// the wrong RT and lose earlier blends.
	dstView gpucontext.TextureView
	release func()
}

func (rc *GPURenderContext) LastSubmitPathStats() SubmitPathStats {
	if rc == nil || rc.session == nil {
		return SubmitPathStats{}
	}
	return rc.session.LastSubmitPathStats()
}

// StagedWriteOverlaps reports the backend's same-drain overlapping upload guard.
func (rc *GPURenderContext) StagedWriteOverlaps() int64 {
	if rc == nil || rc.session == nil {
		return 0
	}
	return rc.session.StagedWriteOverlaps()
}

// ImageBatchStats / ResetImageBatchStats expose the session's cumulative image
// batching census to render.Context.
func (rc *GPURenderContext) ImageBatchStats() render.ImageBatchStats {
	if rc == nil || rc.session == nil {
		return render.ImageBatchStats{}
	}
	return rc.session.ImageBatchStats()
}

func (rc *GPURenderContext) ResetImageBatchStats() render.ImageBatchStats {
	if rc == nil || rc.session == nil {
		return render.ImageBatchStats{}
	}
	return rc.session.ResetImageBatchStats()
}

func (rc *GPURenderContext) LastBatchDrawStats() BatchDrawStats {
	if rc == nil || rc.session == nil {
		return BatchDrawStats{}
	}
	return rc.session.LastBatchDrawStats()
}

// PendingCount returns the total number of pending commands (for testing).
func (rc *GPURenderContext) PendingCount() int {
	n := len(rc.pendingShapes) + len(rc.pendingConvexCommands) +
		len(rc.pendingStencilPaths) + len(rc.pendingImageCommands) + len(rc.pendingGPUTextureCommands) +
		len(rc.pendingTextBatches) + len(rc.pendingGlyphMaskBatches)
	if rc.baseLayer != nil {
		n++
	}
	return n
}

// HasPendingAdvanced reports whether any advanced saveLayer pop is queued.
func (rc *GPURenderContext) HasPendingAdvanced() bool {
	return rc != nil && len(rc.pendingAdvancedLayers) > 0
}

// HasPendingAdvancedFor reports whether an advanced saveLayer pop targets view.
// Used by PopLayer before releasing an enclosing layer RT: a nested advanced
// child may be the only pending work, and its destination must be flushed
// before the parent view is destroyed.
func (rc *GPURenderContext) HasPendingAdvancedFor(view gpucontext.TextureView) bool {
	if rc == nil || view.IsNil() {
		return false
	}
	for i := range rc.pendingAdvancedLayers {
		if rc.pendingAdvancedLayers[i].dstView == view {
			return true
		}
	}
	return false
}

// SetPipelineMode sets the pipeline mode for this context's operations.
func (rc *GPURenderContext) SetPipelineMode(mode render.PipelineMode) {
	rc.pipelineMode = mode
}

// SetAntiAlias sets the anti-aliasing state for GPU rendering.
// When false, SDF shapes use binary step coverage instead of smoothstep.
func (rc *GPURenderContext) SetAntiAlias(enabled bool) {
	rc.antiAlias = enabled
}

// SetPreferSampleCount1 forces 1x MSAA for this context's GPU session.
// Used by continuous effect offscreens (glow/blur) where 4x resolve dominates cost.
func (rc *GPURenderContext) SetPreferSampleCount1(enabled bool) {
	if rc == nil {
		return
	}
	if rc.preferSampleCount1 == enabled {
		return
	}
	rc.preferSampleCount1 = enabled
	// Recreate session on next flush with the new sample count.
	if rc.session != nil {
		rc.session.Destroy()
		rc.session = nil
	}
}

// SetClipRect records a scissor rect change for this context.
func (rc *GPURenderContext) SetClipRect(x, y, w, h uint32) {
	rect := [4]uint32{x, y, w, h}
	rc.clipRect = &rect
	rc.recordScissorSegment(&rect)
}

// ClearClipRect removes the scissor rect for this context.
func (rc *GPURenderContext) ClearClipRect() {
	rc.clipRect = nil
	rc.recordScissorSegment(nil)
}

// SetClipRRect sets the rounded rectangle clip for this context.
func (rc *GPURenderContext) SetClipRRect(x, y, w, h, radius float32) {
	rc.clipRRect = &ClipParams{
		RectX1:  x,
		RectY1:  y,
		RectX2:  x + w,
		RectY2:  y + h,
		Radius:  radius,
		Enabled: 1.0,
	}
	rc.recordScissorSegment(rc.clipRect)
}

// ClearClipRRect removes the rounded rectangle clip for this context.
func (rc *GPURenderContext) ClearClipRRect() {
	rc.clipRRect = nil
	rc.recordScissorSegment(rc.clipRect)
}

// SetClipPath sets an arbitrary clip path for depth-based clipping (GPU-CLIP-003a).
// The path must be in device-space coordinates. fillRule selects how the
// path's own contour overlaps resolve (Skia fills a clip path using the path
// fill type). When set, subsequent draws are clipped to the path region via
// the depth buffer. The path is fan-tessellated and rendered to the depth
// buffer before content; content fragments test against the clip depth so
// only pixels within the clipped region pass. At sampleCount==1 the R8
// coverage mask also carries the fill rule, carving even-odd holes out of
// the winding stencil region.
func (rc *GPURenderContext) SetClipPath(path *render.Path, fillRule render.FillRule) {
	rc.clipPath = path
	rc.clipFillRule = fillRule
	rc.recordScissorSegment(rc.clipRect)
}

// ClearClipPath removes the arbitrary clip path, restoring full rendering.
func (rc *GPURenderContext) ClearClipPath() {
	rc.clipPath = nil
	rc.clipFillRule = render.FillRuleNonZero
	rc.recordScissorSegment(rc.clipRect)
}

// drainLayerReleaseHold frees deferred advanced-layer RT releases.
func (rc *GPURenderContext) drainLayerReleaseHold() {
	if rc == nil {
		return
	}
	for _, rel := range rc.layerReleaseHold {
		if rel != nil {
			rel()
		}
	}
	rc.layerReleaseHold = rc.layerReleaseHold[:0]
}

// BeginFrame resets per-frame state so the first render pass clears the surface.
// HasPresentView reports whether this context is bound to a window/surface
// present path (non-nil last surface view). Offscreen unit tests use View-nil
// FlushGPU and should prefer immediate advanced-layer CPU composite.
func (rc *GPURenderContext) HasPresentView() bool {
	if rc == nil {
		return false
	}
	return rc.lastView != nil
}

func (rc *GPURenderContext) MidFrameDataFlush() bool {
	return rc != nil && rc.flushedPendingToData
}

func (rc *GPURenderContext) ClearMidFrameDataFlush() {
	if rc != nil {
		rc.flushedPendingToData = false
	}
}

// DigCmdBufStats exposes session CB retain stats for mem digs.
func (rc *GPURenderContext) DigCmdBufStats() (prev int, usedSurface bool) {
	if rc == nil || rc.session == nil {
		return -1, false
	}
	return rc.session.DigCmdBufStats()
}

// MarkSurfaceContent tells the session that this frame's surface view already
// holds the previous complete composite (persistent back buffer, e.g. the GL
// offscreen FBO). The view handle is per-frame, so it is registered only for
// this frame (never in persistentContentViews): the first pass then loads the
// existing pixels and the composite can scissor to damage.
func (rc *GPURenderContext) MarkSurfaceContent(view gpucontext.TextureView) {
	if rc == nil || rc.session == nil || view.IsNil() {
		return
	}
	v := extractTextureView(view)
	if v == nil {
		return
	}
	rc.session.MarkSurfaceContent(v)
}

// LastCompositeFullReason returns the last surface composite reason
// ("" = damage-scissored). Nil-safe; observation only.
func (rc *GPURenderContext) LastCompositeFullReason() string {
	if rc == nil || rc.session == nil {
		return ""
	}
	return rc.session.LastCompositeFullReason()
}

func (rc *GPURenderContext) BeginFrame() {
	// Free previous frame command buffers (prevCmdBufs). Without this, windowed
	// PresentFrame paths never call SetSurfaceTarget, so CBs accumulate every
	// frame and native RSS climbs (~hundreds of KB/s on PKS solid_only).
	if rc.session != nil {
		rc.session.BeginFrame()
	}
	// The layer RT pool is reused per frame; a seed mark belongs to this frame's
	// upload, not to the next user of the same pooled view.
	rc.seededViews = rc.seededViews[:0]
	rc.clipRect = nil
	rc.clipPath = nil
	rc.clipFillRule = render.FillRuleNonZero
	rc.frameRendered = false
	rc.lastView = nil
	rc.textBatchSealed = false
	rc.glyphBatchSealed = false
	// Drop any advanced layers not resolved last frame (avoid VRAM leak).
	if len(rc.pendingAdvancedLayers) > 0 {
		for i := range rc.pendingAdvancedLayers {
			if rc.pendingAdvancedLayers[i].release != nil {
				rc.pendingAdvancedLayers[i].release()
			}
		}
		rc.pendingAdvancedLayers = rc.pendingAdvancedLayers[:0]
	}
	for _, rel := range rc.layerReleaseHold {
		if rel != nil {
			rel()
		}
	}
	rc.layerReleaseHold = rc.layerReleaseHold[:0]
}

// SetSharedEncoder sets a shared command encoder for single-command-buffer
// frames (ADR-017). When set, Flush() records render passes into this encoder
// instead of creating its own and submitting. The caller is responsible for
// encoder.Finish() + queue.Submit() after all contexts have flushed.
// Pass a zero-value CommandEncoder (IsNil() == true) to restore normal
// per-context submit behavior.
func (rc *GPURenderContext) SetSharedEncoder(encoder gpucontext.CommandEncoder) {
	if encoder.IsNil() {
		rc.sharedEncoder = nil
		return
	}
	// gpucontext handle holds a boxed hal.CommandEncoder (see CreateEncoder);
	// unbox without naming a concrete backend type.
	boxed := (*hal.CommandEncoder)(encoder.Pointer())
	if boxed != nil && *boxed != nil {
		rc.sharedEncoder = *boxed
		return
	}
	rc.sharedEncoder = nil
}

// CreateEncoder creates a new command encoder for shared use across contexts.
// Returns a zero-value CommandEncoder (IsNil() == true) if the session is not
// initialized or encoder creation fails.
func (rc *GPURenderContext) CreateEncoder() gpucontext.CommandEncoder {
	if rc.session == nil {
		return gpucontext.CommandEncoder{}
	}
	enc, err := rc.session.device.CreateCommandEncoder(&hal.CommandEncoderDescriptor{
		Label: "shared_frame_encoder",
	})
	if err != nil {
		return gpucontext.CommandEncoder{}
	}
	// Box the hal interface so the opaque gpucontext handle never names a
	// concrete backend type; unboxed in SetSharedEncoder/SubmitEncoder.
	boxed := new(hal.CommandEncoder)
	*boxed = enc
	return gpucontext.NewCommandEncoder(unsafe.Pointer(boxed)) //nolint:gosec // Go spec Rule 1 (ADR-018)
}

// SubmitEncoder finishes the shared encoder and submits the command buffer.
func (rc *GPURenderContext) SubmitEncoder(encoder gpucontext.CommandEncoder) error {
	if rc.session == nil {
		return fmt.Errorf("GPU session not initialized")
	}
	if encoder.IsNil() {
		return fmt.Errorf("nil command encoder")
	}
	boxed := (*hal.CommandEncoder)(encoder.Pointer())
	if boxed == nil || *boxed == nil {
		return fmt.Errorf("invalid command encoder handle")
	}
	enc := *boxed
	cmdBuf, err := enc.Finish()
	if err != nil {
		return fmt.Errorf("finish shared encoder: %w", err)
	}
	rc.shared.LockSubmit()
	_, serr := rc.session.queue.Submit(cmdBuf)
	rc.shared.UnlockSubmit()
	if serr != nil {
		rc.session.device.FreeCommandBuffer(cmdBuf)
		return fmt.Errorf("submit shared encoder: %w", serr)
	}
	// Retain until next session.BeginFrame (matches finishSurfaceSubmit).
	rc.session.prevCmdBufs = append(rc.session.prevCmdBufs, cmdBuf)
	return nil
}

// SceneStats returns the accumulated scene statistics for this context.
func (rc *GPURenderContext) SceneStats() render.SceneStats {
	return rc.sceneStats
}

// brushPathKind classifies the last successful non-solid brush fill path.
type brushPathKind int

const (
	brushPathNone brushPathKind = iota
	// brushPathSessionInline: main-pass stencil+cover (true GPU, not bootstrap).
	brushPathSessionInline
	// brushPathGPUStar: retain/readback/field×R8/ColorAt stage (GPU* bootstrap).
	brushPathGPUStar
)

func (rc *GPURenderContext) markBrushSessionInline() {
	if rc != nil {
		rc.lastBrushPathKind = brushPathSessionInline
	}
}

func (rc *GPURenderContext) markBrushGPUStar() {
	if rc != nil {
		rc.lastBrushPathKind = brushPathGPUStar
	}
}

// noteBrushBootstrapIfGPUStar records bootstrap only for GPU* paths, not
// session-inline native covers (v3.9). Clears lastBrushPathKind.
func (rc *GPURenderContext) noteBrushBootstrapIfGPUStar(reason string) {
	if rc == nil {
		return
	}
	if rc.lastBrushPathKind == brushPathGPUStar {
		rc.noteBrushBootstrap(reason)
	}
	rc.lastBrushPathKind = brushPathNone
}

// noteBrushBootstrap records an explicit ColorAt→GPU-blit bootstrap reason.
func (rc *GPURenderContext) noteBrushBootstrap(reason string) {
	if rc == nil || reason == "" {
		return
	}
	rc.brushBootstrapReason = reason
}

// userShaderKnownRejected 问「这枚模块是不是早就被这台设备拒过了」（填充腿）。
// 调用方据此分清首次发现（具名 + 打一次日志）与重复拒画（普通 CPU 回退，零计数零日志）。
func (rc *GPURenderContext) userShaderKnownRejected(effect *render.ShaderEffect) bool {
	if rc == nil || effect == nil {
		return false
	}
	c := &rc.shared.userShader
	c.mu.Lock()
	defer c.mu.Unlock()
	_, bad := c.rejected[effect]
	return bad
}

// TakeMaterialRefusals 取走并清零本会话的拒收计数：skips=被整笔摘掉的材质绘制数
// freshFails=**首次**发现某模块被后端拒收的次数（重复拒画不再碰设备，也不再计数）。
func (rc *GPURenderContext) TakeMaterialRefusals() (skips, freshFails int) {
	if rc == nil || rc.session == nil {
		return 0, 0
	}
	return rc.session.TakeMaterialRefusals()
}

// TakeBrushBootstrapReason returns and clears the last brush bootstrap reason.
func (rc *GPURenderContext) TakeBrushBootstrapReason() string {
	if rc == nil {
		return ""
	}
	r := rc.brushBootstrapReason
	rc.brushBootstrapReason = ""
	return r
}

// presentPendingStash stores present-deferred GPU commands (no surface View yet).
type presentPendingStash struct {
	active        bool
	shapes        []SDFRenderShape
	convex        []ConvexDrawCommand
	convexMeshPts []render.Point
	convexMeshVCs [][4]float32
	// owned copies of PackedVerts / Indices so parent mesh survives
	// layer Queue overwriting rc.convexMeshPacked.
	convexMeshPacked []byte
	convexMeshIdx    []uint16
	stencil          []StencilPathCommand
	images           []ImageDrawCommand
	gpuTex           []GPUTextureDrawCommand
	text             []TextBatch
	glyph            []GlyphMaskBatch
	// Owned quad payload for stashed glyph batches: rc.glyphMaskQuadStore is
	// truncated by the layer flush, so the stash must own a copy.
	glyphQuads      []GlyphMaskQuad
	scissorSegments []scissorSegment
	baseLayer       *GPUTextureDrawCommand
	// pendingLinearFixedReqs moves with the commands it explains.
	pendingLinearFixedReqs int
}

// offscreenPass holds the ENTIRE pending command stream while an isolated
// sub-pass (PictureTextureCache.recordLocalWith → FlushGPUWithView to its own
// offscreen texture) executes on the same GPURenderContext.
//
// This is suspend-and-restore, NOT stash-merge: the main pass's queues are
// swapped out wholesale and swapped back untouched, so the sub-pass can never
// interleave, merge, or consume main-pass commands — the root cause of the
// black-texture bug, where a mid-frame sub-pass flush triggered prepareTarget
// to stash the mixed queue and swallow the layer being recorded. It mirrors
// the per-surface GrRenderTargetContext.fOpsTask / the per-pass
// EntityPass: each render target owns its command stream exclusively.
type offscreenPass struct {
	active bool
	// Main-pass state suspended while the sub-pass owns the context.
	target           render.GPURenderTarget
	hasTarget        bool
	shapes           []SDFRenderShape
	convex           []ConvexDrawCommand
	convexMeshPts    []render.Point
	convexMeshVCs    [][4]float32
	convexMeshPacked []byte
	convexMeshIdx    []uint16
	stencil          []StencilPathCommand
	images           []ImageDrawCommand
	gpuTex           []GPUTextureDrawCommand
	text             []TextBatch
	glyph            []GlyphMaskBatch
	glyphQuads       []GlyphMaskQuad
	baseLayer        *GPUTextureDrawCommand
	clipRect         *[4]uint32
	clipRRect        *ClipParams
	clipPath         *render.Path
	clipFillRule     render.FillRule
	scissorSegments  []scissorSegment
	textBatchSealed  bool
	glyphBatchSealed bool
	frameRendered    bool
	lastView         hal.TextureView
	flushedToData    bool
	pendingAdvLayers []pendingAdvancedLayer
	layerReleaseHold []func()
	// pendingLinearFixedReqs moves with the suspended main pass.
	pendingLinearFixedReqs int
}

// BeginOffscreenPass suspends the main pass entirely: every piece of pending
// stream state moves into an offscreenPass record and the context starts from
// a clean slate bound to `target`. While active, Queue*/SetClip*/Flush only
// see sub-pass commands. Nested calls panic — a sub-pass must be a leaf; the
// caller guarantees it via its own recursion structure.
//
// The returned restore func MUST be called (defer) after the sub-pass has
// flushed; EndOffscreenPanics if no pass is active.
func (rc *GPURenderContext) BeginOffscreenPass(target render.GPURenderTarget) func() {
	if rc == nil {
		return func() {}
	}
	if rc.offscreen.active {
		panic("gpu: nested BeginOffscreenPass")
	}
	o := &rc.offscreen
	o.active = true

	// Suspend the whole main-pass stream state (move semantics: slices are
	// taken over, not copied — capacity stays with whichever side last used).
	o.target, o.hasTarget = rc.pendingTarget, rc.hasPendingTarget
	rc.pendingTarget, rc.hasPendingTarget = target, true

	o.shapes = append(o.shapes[:0], rc.pendingShapes...)
	rc.pendingShapes = rc.pendingShapes[:0]
	o.convex = append(o.convex[:0], rc.pendingConvexCommands...)
	rc.pendingConvexCommands = rc.pendingConvexCommands[:0]
	o.convexMeshPts = append(o.convexMeshPts[:0], rc.convexMeshPts...)
	rc.convexMeshPts = rc.convexMeshPts[:0]
	o.convexMeshVCs = append(o.convexMeshVCs[:0], rc.convexMeshVCs...)
	rc.convexMeshVCs = rc.convexMeshVCs[:0]
	o.convexMeshPacked = append(o.convexMeshPacked[:0], rc.convexMeshPacked...)
	rc.convexMeshPacked = rc.convexMeshPacked[:0]
	o.convexMeshIdx = append(o.convexMeshIdx[:0], rc.convexMeshIdx...)
	rc.convexMeshIdx = rc.convexMeshIdx[:0]

	o.stencil = append(o.stencil[:0], rc.pendingStencilPaths...)
	rc.pendingStencilPaths = rc.pendingStencilPaths[:0]
	o.images = append(o.images[:0], rc.pendingImageCommands...)
	rc.pendingImageCommands = rc.pendingImageCommands[:0]
	o.gpuTex = append(o.gpuTex[:0], rc.pendingGPUTextureCommands...)
	rc.pendingGPUTextureCommands = rc.pendingGPUTextureCommands[:0]
	o.text = append(o.text[:0], rc.pendingTextBatches...)
	rc.pendingTextBatches = rc.pendingTextBatches[:0]
	// Rehome glyph batch quad payloads into offscreen-owned storage so the
	// truncated component store can be reused by sub-pass draws without
	// clobbering main batches.
	o.glyph = o.glyph[:0]
	for i := range rc.pendingGlyphMaskBatches {
		g := &rc.pendingGlyphMaskBatches[i]
		qb := len(o.glyphQuads)
		o.glyphQuads = append(o.glyphQuads, g.Quads...)
		gg := *g
		gg.Quads = o.glyphQuads[qb : qb+len(g.Quads)]
		o.glyph = append(o.glyph, gg)
	}
	rc.glyphMaskQuadStore = rc.glyphMaskQuadStore[:0]
	rc.pendingGlyphMaskBatches = rc.pendingGlyphMaskBatches[:0]

	o.baseLayer, rc.baseLayer = rc.baseLayer, nil
	o.clipRect, rc.clipRect = rc.clipRect, nil
	o.clipRRect, rc.clipRRect = rc.clipRRect, nil
	o.clipPath, rc.clipPath = rc.clipPath, nil
	o.clipFillRule, rc.clipFillRule = rc.clipFillRule, render.FillRuleNonZero
	o.scissorSegments = append(o.scissorSegments[:0], rc.scissorSegments...)
	rc.scissorSegments = rc.scissorSegments[:0]

	o.textBatchSealed, rc.textBatchSealed = rc.textBatchSealed, false
	o.glyphBatchSealed, rc.glyphBatchSealed = rc.glyphBatchSealed, false

	// Frame tracking: the sub-pass targets a fresh offscreen view that has
	// never been composited — it must get LoadOpClear regardless of what the
	// main surface saw this frame. The main values are restored verbatim.
	o.frameRendered, o.lastView = rc.frameRendered, rc.lastView
	rc.frameRendered, rc.lastView = false, nil
	if rc.session != nil {
		rc.session.SetFrameState(false, nil)
	}

	o.flushedToData, rc.flushedPendingToData = rc.flushedPendingToData, false
	o.pendingAdvLayers, rc.pendingAdvancedLayers = rc.pendingAdvancedLayers, nil
	o.layerReleaseHold, rc.layerReleaseHold = rc.layerReleaseHold, nil
	o.pendingLinearFixedReqs, rc.pendingLinearFixedReqs = rc.pendingLinearFixedReqs, 0

	return func() { rc.EndOffscreenPass() }
}

// EndOffscreenPass flushes nothing by itself: the sub-pass body must have
// flushed its commands into its own view already (recordLocalWith always does).
// Any residual sub-pass commands are dropped with the same clear() discipline
// as Flush's post-encode path (ownership was consumed or abandoned). The
// suspended main pass is then restored exactly as it was left — queues,
// clip timeline, frame/LoadOp tracking, deferred advanced layers.
func (rc *GPURenderContext) EndOffscreenPass() {
	if rc == nil || !rc.offscreen.active {
		return
	}
	o := &rc.offscreen
	o.active = false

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

	// Restore the suspended main pass verbatim (move back).
	rc.pendingTarget, rc.hasPendingTarget = o.target, o.hasTarget
	o.target, o.hasTarget = render.GPURenderTarget{}, false
	rc.pendingLinearFixedReqs = o.pendingLinearFixedReqs
	o.pendingLinearFixedReqs = 0

	rc.pendingShapes = append(rc.pendingShapes[:0], o.shapes...)
	o.shapes = o.shapes[:0]
	rc.pendingConvexCommands = append(rc.pendingConvexCommands[:0], o.convex...)
	o.convex = o.convex[:0]
	rc.convexMeshPts = append(rc.convexMeshPts[:0], o.convexMeshPts...)
	o.convexMeshPts = o.convexMeshPts[:0]
	rc.convexMeshVCs = append(rc.convexMeshVCs[:0], o.convexMeshVCs...)
	o.convexMeshVCs = o.convexMeshVCs[:0]
	// Mesh scratch comes home first so restored PackedVerts/Indices point into
	// rc-owned buffers again (sub-pass could not have touched them: its mesh
	// packs went through the same rc scratch after we took the main bytes away,
	// which is why those were also moved out at Begin).
	rc.convexMeshPacked = append(rc.convexMeshPacked[:0], o.convexMeshPacked...)
	o.convexMeshPacked = o.convexMeshPacked[:0]
	rc.convexMeshIdx = append(rc.convexMeshIdx[:0], o.convexMeshIdx...)
	o.convexMeshIdx = o.convexMeshIdx[:0]

	rc.pendingStencilPaths = append(rc.pendingStencilPaths[:0], o.stencil...)
	o.stencil = o.stencil[:0]
	rc.pendingImageCommands = append(rc.pendingImageCommands[:0], o.images...)
	o.images = o.images[:0]
	rc.pendingGPUTextureCommands = append(rc.pendingGPUTextureCommands[:0], o.gpuTex...)
	o.gpuTex = o.gpuTex[:0]
	rc.pendingTextBatches = prependSlice(rc.pendingTextBatches[:0], o.text)
	o.text = o.text[:0]
	rc.glyphMaskQuadStore = append(rc.glyphMaskQuadStore[:0], o.glyphQuads...)
	o.glyphQuads = o.glyphQuads[:0]
	rc.pendingGlyphMaskBatches = append(rc.pendingGlyphMaskBatches[:0], o.glyph...)
	o.glyph = o.glyph[:0]

	rc.baseLayer, o.baseLayer = o.baseLayer, nil
	rc.clipRect, o.clipRect = o.clipRect, nil
	rc.clipRRect, o.clipRRect = o.clipRRect, nil
	rc.clipPath, o.clipPath = o.clipPath, nil
	rc.clipFillRule, o.clipFillRule = o.clipFillRule, render.FillRuleNonZero
	rc.scissorSegments = append(rc.scissorSegments[:0], o.scissorSegments...)
	o.scissorSegments = o.scissorSegments[:0]

	rc.textBatchSealed, o.textBatchSealed = o.textBatchSealed, false
	rc.glyphBatchSealed, o.glyphBatchSealed = o.glyphBatchSealed, false

	rc.frameRendered, rc.lastView = o.frameRendered, o.lastView
	o.frameRendered, o.lastView = false, nil
	if rc.session != nil {
		rc.session.SetFrameState(rc.frameRendered, rc.lastView)
	}

	rc.flushedPendingToData = o.flushedToData
	o.flushedToData = false
	rc.pendingAdvancedLayers, o.pendingAdvLayers = o.pendingAdvLayers, nil
	rc.layerReleaseHold, o.layerReleaseHold = o.layerReleaseHold, nil
}

// relocateConvexMeshData copies PackedVerts/Indices into dstPacked/dstIdx and
// rewrites command slice headers to point at the destination (stash or rc).
func relocateConvexMeshData(cmds []ConvexDrawCommand, from int, dstPacked *[]byte, dstIdx *[]uint16) {
	for i := from; i < len(cmds); i++ {
		cmd := &cmds[i]
		if n := len(cmd.PackedVerts); n > 0 {
			off := len(*dstPacked)
			*dstPacked = append(*dstPacked, cmd.PackedVerts...)
			cmd.PackedVerts = (*dstPacked)[off : off+n : off+n]
		}
		if n := len(cmd.Indices); n > 0 {
			off := len(*dstIdx)
			*dstIdx = append(*dstIdx, cmd.Indices...)
			cmd.Indices = (*dstIdx)[off : off+n : off+n]
		}
	}
}

// HasPendingStash reports whether the present-stash currently holds
// parent-surface draws. While active, stashed composite quads may still
// reference held layer textures, so those textures must not be released.
func (rc *GPURenderContext) HasPendingStash() bool {
	return rc != nil && rc.presentStash.active
}

func (rc *GPURenderContext) stashPresentPending() {
	if rc == nil || !rc.hasPendingTarget {
		return
	}
	// Merge into existing stash (multiple layer enter/exit within a frame).
	// Scissor segment counts are absolute indices into the pending queues — when
	// merging a second parent batch, re-base the new segments by the already-
	// stashed command lengths so buildScissorGroups never sees inverted ranges.
	s := &rc.presentStash
	baseSDF := len(s.shapes)
	baseConvex := len(s.convex)
	baseStencil := len(s.stencil)
	baseImage := len(s.images)
	baseGPUTex := len(s.gpuTex)
	baseText := len(s.text)
	baseGlyph := len(s.glyph)

	s.shapes = append(s.shapes, rc.pendingShapes...)
	s.convex = append(s.convex, rc.pendingConvexCommands...)
	// deep-copy packed mesh bytes/indices into stash-owned storage so
	// subsequent layer QueueColoredMesh* cannot overwrite parent PackedVerts.
	// baseConvex is the pre-append length (declared above with scissor bases).
	relocateConvexMeshData(s.convex, baseConvex, &s.convexMeshPacked, &s.convexMeshIdx)
	s.convexMeshPts = append(s.convexMeshPts, rc.convexMeshPts...)
	s.convexMeshVCs = append(s.convexMeshVCs, rc.convexMeshVCs...)
	s.stencil = append(s.stencil, rc.pendingStencilPaths...)
	s.images = append(s.images, rc.pendingImageCommands...)
	s.gpuTex = append(s.gpuTex, rc.pendingGPUTextureCommands...)
	s.text = append(s.text, rc.pendingTextBatches...)
	s.glyph = append(s.glyph, rc.pendingGlyphMaskBatches...)
	// Rehome stashed quads into stash-owned storage — the component store is
	// truncated below and reused by layer draws.
	for i := baseGlyph; i < len(s.glyph); i++ {
		g := &s.glyph[i]
		qb := len(s.glyphQuads)
		s.glyphQuads = append(s.glyphQuads, g.Quads...)
		g.Quads = s.glyphQuads[qb : qb+len(g.Quads)]
	}
	if len(rc.scissorSegments) > 0 {
		if baseSDF|baseConvex|baseStencil|baseImage|baseGPUTex|baseText|baseGlyph == 0 {
			s.scissorSegments = append(s.scissorSegments, rc.scissorSegments...)
		} else {
			for i := range rc.scissorSegments {
				seg := rc.scissorSegments[i]
				seg.sdfCount += baseSDF
				seg.convexCount += baseConvex
				seg.stencilCount += baseStencil
				seg.imageCount += baseImage
				seg.gpuTexCount += baseGPUTex
				seg.textCount += baseText
				seg.glyphCount += baseGlyph
				s.scissorSegments = append(s.scissorSegments, seg)
			}
		}
	}
	if s.baseLayer == nil {
		s.baseLayer = rc.baseLayer
	}
	s.pendingLinearFixedReqs += rc.pendingLinearFixedReqs
	rc.pendingLinearFixedReqs = 0
	s.active = true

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

// prependSlice puts prefix before dst without the double-alloc
// append(append([]T{}, prefix...), dst...) pattern. Reuses dst capacity when
// possible (in-place shift) so present-stash unstash does not thrash the heap
// every frame with full-scene particle/mesh command lists.
func prependSlice[T any](dst, prefix []T) []T {
	if len(prefix) == 0 {
		return dst
	}
	if len(dst) == 0 {
		return append(dst[:0], prefix...)
	}
	need := len(prefix) + len(dst)
	if cap(dst) >= need {
		old := len(dst)
		dst = dst[:need]
		copy(dst[len(prefix):], dst[:old])
		copy(dst[:len(prefix)], prefix)
		return dst
	}
	out := make([]T, need)
	copy(out, prefix)
	copy(out[len(prefix):], dst)
	return out
}

func (rc *GPURenderContext) unstashPresentPending() {
	if rc == nil || !rc.presentStash.active {
		return
	}
	s := &rc.presentStash
	// Stash is earlier in z-order: put it before current pending.
	// Current scissor counts index into the post-stash queues only — shift them
	// by the stashed prefix lengths before concatenating timelines.
	offSDF := len(s.shapes)
	offConvex := len(s.convex)
	offStencil := len(s.stencil)
	offImage := len(s.images)
	offGPUTex := len(s.gpuTex)
	offText := len(s.text)
	offGlyph := len(s.glyph)
	if len(rc.scissorSegments) > 0 && (offSDF|offConvex|offStencil|offImage|offGPUTex|offText|offGlyph) != 0 {
		for i := range rc.scissorSegments {
			rc.scissorSegments[i].sdfCount += offSDF
			rc.scissorSegments[i].convexCount += offConvex
			rc.scissorSegments[i].stencilCount += offStencil
			rc.scissorSegments[i].imageCount += offImage
			rc.scissorSegments[i].gpuTexCount += offGPUTex
			rc.scissorSegments[i].textCount += offText
			rc.scissorSegments[i].glyphCount += offGlyph
		}
	}

	rc.pendingShapes = prependSlice(rc.pendingShapes, s.shapes)
	rc.pendingConvexCommands = prependSlice(rc.pendingConvexCommands, s.convex)
	// Move stash-owned packed mesh into rc scratch and re-point.
	// Prefix (stashed) commands need relocate from 0..len(s.convex); any
	// already-pending cmds after the prefix keep their own rc packing.
	if len(s.convex) > 0 {
		// First copy all current pending packed after stash prefix into a temp
		// path: relocate entire pending set into a fresh rc buffer.
		newPacked := rc.convexMeshPacked[:0]
		if cap(newPacked) < 1 {
			newPacked = make([]byte, 0, len(s.convexMeshPacked)+256)
		}
		newIdx := rc.convexMeshIdx[:0]
		relocateConvexMeshData(rc.pendingConvexCommands, 0, &newPacked, &newIdx)
		rc.convexMeshPacked = newPacked
		rc.convexMeshIdx = newIdx
	}
	rc.convexMeshPts = prependSlice(rc.convexMeshPts, s.convexMeshPts)
	rc.convexMeshVCs = prependSlice(rc.convexMeshVCs, s.convexMeshVCs)
	rc.pendingStencilPaths = prependSlice(rc.pendingStencilPaths, s.stencil)
	rc.pendingImageCommands = prependSlice(rc.pendingImageCommands, s.images)
	rc.pendingGPUTextureCommands = prependSlice(rc.pendingGPUTextureCommands, s.gpuTex)
	rc.pendingTextBatches = prependSlice(rc.pendingTextBatches, s.text)
	rc.pendingGlyphMaskBatches = prependSlice(rc.pendingGlyphMaskBatches, s.glyph)
	rc.scissorSegments = prependSlice(rc.scissorSegments, s.scissorSegments)
	if rc.baseLayer == nil {
		rc.baseLayer = s.baseLayer
	}
	rc.pendingLinearFixedReqs += s.pendingLinearFixedReqs
	s.pendingLinearFixedReqs = 0
	// Reset stash (keep capacity for next frame).
	s.active = false
	s.shapes = s.shapes[:0]
	s.convex = s.convex[:0]
	s.convexMeshPts = s.convexMeshPts[:0]
	s.convexMeshVCs = s.convexMeshVCs[:0]
	s.convexMeshPacked = s.convexMeshPacked[:0]
	s.convexMeshIdx = s.convexMeshIdx[:0]
	s.stencil = s.stencil[:0]
	s.images = s.images[:0]
	s.gpuTex = s.gpuTex[:0]
	s.text = s.text[:0]
	s.glyph = s.glyph[:0]
	s.glyphQuads = s.glyphQuads[:0]
	s.scissorSegments = s.scissorSegments[:0]
	s.baseLayer = nil
	s.pendingLinearFixedReqs = 0
}

// PrepareTarget is the exported entry for Context.setGPUClipRect / callers that
// must bind the command stream before recording scissor segments.
func (rc *GPURenderContext) PrepareTarget(target render.GPURenderTarget) error {
	return rc.prepareTarget(target)
}

// prepareTarget switches the active GPU target.: defer View-nil parent flushes
// by stashing when entering a layer RT (avoids mid-frame full-scene offscreen encode).
func (rc *GPURenderContext) prepareTarget(target render.GPURenderTarget) error {
	if rc == nil {
		return nil
	}
	if rc.hasPendingTarget && !sameTarget(&rc.pendingTarget, &target) {
		if rc.pendingTarget.View.IsNil() && !target.View.IsNil() {
			rc.stashPresentPending()
		} else if err := rc.Flush(rc.pendingTarget); err != nil {
			return err
		}
	}
	rc.pendingTarget = target
	rc.hasPendingTarget = true
	return nil
}
