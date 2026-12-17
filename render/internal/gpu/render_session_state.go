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
	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/gpu/res"
)

// RenderMode controls how the GPURenderSession outputs rendering results.
type RenderMode int

// NewGPURenderSession creates a new render session with its own isolated
// resource registry and its own surface trio cache. Used by tests and
// standalone sessions; production window sessions share the device-level
// registry and cache through NewGPURenderSessionWithRegistry.
func NewGPURenderSession(device hal.Device, queue hal.Queue, sampleCount uint32) *GPURenderSession {
	return newGPURenderSession(device, queue, sampleCount, res.NewRegistry(), nil)
}

// NewGPURenderSessionWithRegistry creates a render session that shares reg
// (the device-level registry owned by GPUShared) and surfaceCache (the
// device-level trio pool). A nil cache falls back to a session-owned one, so
// tests can share a registry without sharing textures. The session allocates
// its own owner id, so Destroy releases only this window's entries.
func NewGPURenderSessionWithRegistry(device hal.Device, queue hal.Queue, sampleCount uint32, reg *res.Registry, surfaceCache *surfaceCache) *GPURenderSession {
	return newGPURenderSession(device, queue, sampleCount, reg, surfaceCache)
}

func newGPURenderSession(device hal.Device, queue hal.Queue, sampleCount uint32, reg *res.Registry, sharedSurfaceCache *surfaceCache) *GPURenderSession {
	if reg == nil {
		// Contexts built from a bare GPUShared literal (tests) have no
		// device-level registry yet: give the session its own rather than
		// dropping deferred release on the floor.
		reg = res.NewRegistry()
	}
	s := &GPURenderSession{
		device:      device,
		queue:       queue,
		sampleCount: sampleCount,
		antiAlias:   true,
		resReg:      reg,
	}
	s.resOwner = reg.NewOwner()
	// GPU-CLIP-003a: depth-clip pipeline for arbitrary path clipping
	// . Constructed eagerly — no GPU work happens
	// until ensurePipeline() compiles on first depth-clipped frame.
	s.depthClipPipeline = NewDepthClipPipeline(device, queue, sampleCount)
	// submission-tracked deferred release (in-flight resources survive
	// until the GPU finishes the submit).
	s.sub = res.NewSubmission(s.resReg)
	// Surface trios come from the device-level cache; rebuilds hand the old
	// ref to the submission (Track + Release) instead of destroying views
	// that queued commands may still reference.
	s.surfaceCache = sharedSurfaceCache
	if s.surfaceCache == nil {
		s.surfaceCache = newSurfaceCache(reg.DeviceOwner(), "session-surface")
		s.ownsSurfaceCache = true
	}
	s.textures.surfaceCache = s.surfaceCache
	s.textures.deferRelease = s.releaseSurfaceRef
	return s
}

// SetTextureOOMHook registers a callback invoked when a session texture
// allocation fails with GPU memory exhaustion after the built-in retry
// chain (flush callbacks, WaitIdle, per-texture MSAA downgrade). The render
// context wires this to the shared MSAA downgrade so the failure recovers
// as 1x rendering instead of a permanently black window.
func (s *GPURenderSession) SetTextureOOMHook(fn func()) {
	s.onTextureOOM = fn
}

// SetDirectSubmit binds the device-level gate whose holds this session pumps
// at its own GPU-completion points. Production window sessions receive
// GPUShared's gate; nil leaves the shared pools unpumped by this session.
func (s *GPURenderSession) SetDirectSubmit(d *directSubmit) {
	if s != nil {
		s.direct = d
	}
}

// endSubmission resolves the frame submission and pumps the device-level
// direct-submit gate: both only become safe once the GPU caught up with the
// work the session just waited on.
func (s *GPURenderSession) endSubmission() {
	if s.sub != nil {
		s.sub.SubmitDone()
	}
	s.direct.pump()
}

// trackRef marks a resource borrowed from a device-level pool as referenced by
// this session's current submission. Pool owners call it when they hand a
// resource back: the pool may recycle it only after SubmitDone proves the GPU
// finished the frame that sampled it. Nil session (no frame to attach to) is a
// no-op.
func (s *GPURenderSession) trackRef(ref res.Ref) {
	if s != nil && s.sub != nil {
		s.sub.Track(ref)
	}
}

// retireNative registers a native for deferred release in the shared registry
// state machine: it is marked in-flight for the current submission, its usage
// ref is dropped, and it is retired. The native reaches Destroy only when the
// submission completes (SubmitDone at BeginFrame / readback sync points), or
// earlier via wait-idle release points that also call SubmitDone. A session
// without a registry releases immediately (zero-value sessions in tests).
func (s *GPURenderSession) retireNative(n res.Native) {
	if n == nil {
		return
	}
	if s == nil || s.resReg == nil {
		n.Release()
		return
	}
	ref := s.resOwner.Register(n)
	if s.sub != nil {
		s.sub.Track(ref)
	}
	s.resReg.Release(ref)
	s.resReg.Retire(ref)
}

// RetireBuffer hands a buffer to the deferred-release state machine; it is
// released once the GPU has finished the frame that may still reference it.
func (s *GPURenderSession) RetireBuffer(b hal.Buffer) {
	if s == nil || b == nil {
		return
	}
	s.retireNative(&bufRetireNative{buf: b})
}

// InvalidateForDeviceLoss discards all resource bookkeeping WITHOUT touching
// native resources (device lost / AutoRecover: the abandon flow owns native
// teardown, and releaseNativeHandle skips on a sticky-lost device). Mirrors
// Registry/Cache/Submission.Invalidate (§3.5). Call before Destroy on the
// device-loss path so no stale bookkeeping outlives the abandoned device.
func (s *GPURenderSession) InvalidateForDeviceLoss() {
	if s == nil {
		return
	}
	// A fresh device gets a fresh OOM probe: drop the terminal-failure latch
	// so recovered heaps are not failed-fast forever (multiwindow 1.3).
	s.textures.clearFailed()
	// Surface trio bookkeeping is device-level (not session-owned): drop it
	// without releasing natives — the abandon flow owns native teardown.
	s.surfaceCache.invalidateAll()
	// Drop only this session's entries: the registry is device-level and the
	// abandon flow invalidates the device-wide pools separately.
	s.resOwner.InvalidateOwned()
	if s.sub != nil {
		s.sub.Invalidate()
	}
}

func (s *GPURenderSession) Reg() *res.Registry {
	if s == nil {
		return nil
	}
	return s.resReg
}

// Res returns this session's owner handle in the device-level registry.
// Registrations made through it are released by this session's Destroy.
func (s *GPURenderSession) Res() res.Owner {
	if s == nil {
		return res.Owner{}
	}
	return s.resOwner
}

func (s *GPURenderSession) ResolveStats() (hits, misses uint64) {
	if s == nil || s.resReg == nil {
		return 0, 0
	}
	return s.resReg.ResolveStats()
}

// ResolveCommandView resolves a command View to its concrete texture view at
// flush time:
//   - deferred SourceKey → current active instance for the role (retry after
//     rebuild); the transient ref is released before returning;
//   - direct Ref → the registered resource, still owned by the command.
//
// Returns (nil, false) when the view cannot be resolved (skip the draw).
func (s *GPURenderSession) ResolveCommandView(view *res.View) (hal.TextureView, bool) {
	if s == nil || view == nil || view.IsNil() || s.resReg == nil {
		return nil, false
	}
	if !view.Key.IsNil() {
		ref, ok := s.resOwner.Resolve(view.Key)
		if !ok {
			return nil, false
		}
		defer s.resReg.Release(ref)
		return s.commandViewOf(ref), true
	}
	if view.Raw != nil {
		// Queue-time fallback (session was nil at queue time): register now
		// that the session exists, resolve, and release the transient ref.
		// Borrowed: the raw view is owned by its producer (texture cache),
		// never destroyed by registry retire.
		tv := unpackRawView(view.Raw)
		if tv == nil {
			return nil, false
		}
		ref := s.resOwner.RegisterBorrowed(&texViewNative{tv})
		s.notePendingViewRetire(ref)
		defer s.resReg.Release(ref)
		return s.commandViewOf(ref), true
	}
	return s.commandViewOf(view.Ref), true
}

// notePendingViewRetire records a transient command-view ref for release at
// the next frame boundary (see pendingViewRetires).
func (s *GPURenderSession) notePendingViewRetire(ref res.Ref) {
	if s == nil || ref.IsNil() {
		return
	}
	s.pendingViewRetires = append(s.pendingViewRetires, ref)
}

// retirePendingViews releases and retires every transient command-view ref
// registered since the last frame boundary. Called only after the GPU has
// finished the submissions that referenced the views (BeginFrame
// vsync/drainQueue, readback Map), so retiring cannot destroy a view that an
// in-flight command buffer still uses.
func (s *GPURenderSession) retirePendingViews() {
	if s == nil || s.resReg == nil || len(s.pendingViewRetires) == 0 {
		return
	}
	for _, ref := range s.pendingViewRetires {
		s.resReg.Release(ref)
		s.resReg.Retire(ref)
	}
	s.pendingViewRetires = s.pendingViewRetires[:0]
}

// commandViewOf unwraps a registered resource to its hal.TextureView.
func (s *GPURenderSession) commandViewOf(ref res.Ref) hal.TextureView {
	if s == nil || s.resReg == nil || ref.IsNil() {
		return nil
	}
	n := s.resReg.NativeOf(ref)
	if n == nil {
		return nil
	}
	if tv, ok := n.(*texViewNative); ok {
		return tv.v
	}
	return nil
}

// RetireTexture hands a texture/view to the deferred-release state machine;
// it is released once the GPU has finished the frame that may still reference
// it (next BeginFrame / after a drainQueue). With a nil receiver the resources
// are released immediately (fallback).
func (s *GPURenderSession) RetireTexture(tex hal.Texture, view hal.TextureView) {
	if tex == nil && view == nil {
		return
	}
	if s == nil {
		if view != nil {
			view.Destroy()
		}
		if tex != nil {
			tex.Destroy()
		}
		return
	}
	s.retireNative(&texRetireNative{tex: tex, view: view})
}

// releaseSurfaceRef hands a surface trio ref back after tracking it for the
// current submission. Rebuilds can still be referenced by commands queued
// earlier in the frame, so the pool may only re-issue the natives after the
// next SubmitDone. retire=true destroys the trio instead of pooling it
// (degraded 1x1 fallback).
func (s *GPURenderSession) releaseSurfaceRef(ref res.Ref, retire bool) {
	if s == nil || ref.IsNil() {
		return
	}
	if s.sub != nil {
		s.sub.Track(ref)
	}
	if s.surfaceCache == nil {
		return
	}
	if retire {
		s.surfaceCache.releaseRetire(ref)
	} else {
		s.surfaceCache.release(ref)
	}
}

// PendingTexRetireCount reports this session's retired resources still waiting
// for a submission-completion point (diagnostics).
func (s *GPURenderSession) PendingTexRetireCount() int {
	if s == nil || s.resReg == nil {
		return 0
	}
	return s.resOwner.PendingReleaseCount()
}

// SetSurfaceTarget configures the session to render directly to the given
// texture view instead of creating an offscreen resolve texture. This
// eliminates the GPU->CPU readback for windowed rendering.
//
// When a surface target is set, RenderFrame ignores GPURenderTarget.Data
// and writes directly to the surface. The MSAA color attachment resolves
// to the surface view. The MSAA color texture and stencil texture are still
// created and managed by the session.
//
// Call with nil view to return to offscreen mode. The caller retains
// ownership of the surface view -- the session will not destroy it.
func (s *GPURenderSession) SetSurfaceTarget(view hal.TextureView, width, height uint32) {
	// If switching modes or resizing, invalidate cached textures so they
	// are recreated on the next RenderFrame call.
	modeChanged := (view == nil) != (s.surfaceView == nil)
	sizeChanged := width != s.surfaceWidth || height != s.surfaceHeight
	if modeChanged || sizeChanged {
		// Offscreen (view == nil) only: no present barrier exists, so drain
		// before destroying. Surface resizes skip the drain: retired
		// textures stay in-flight in the registry and release at the next
		// BeginFrame after the present barrier (same parity as
		// ensureTexturesForView). The BeginFrame below frees previous-frame
		// CBs the same way.
		if view == nil {
			// Drain the GPU before destroying textures — an in-flight command
			// buffer may still reference framebuffers built from these views.
			if len(s.prevCmdBufs) > 0 {
				s.drainQueue()
				s.freePrevCmdBufs()
			}
		}
		s.textures.destroyTextures()
		if view == nil && s.sub != nil {
			// GPU was drained above (or nothing in flight): resolve the
			// submission so everything retired — before and during this
			// rebuild — is released now. Surface mode defers to the next
			// BeginFrame post-present drain instead.
			s.endSubmission()
		}
	}

	// Detect new frame: swapchain creates a new TextureView each frame
	// (gogpu renderer.BeginFrame → CreateTextureView), so a different view
	// pointer means a new frame has started. Reset per-frame state so the
	// first render pass clears the surface while subsequent mid-frame
	// flushes preserve content via LoadOpLoad.
	//
	// When the same view is passed again (e.g., ggcanvas.RenderDirect calls
	// SetSurfaceTarget a second time within the same frame), this is a no-op
	// for frame state — preserving frameRendered so mid-frame content survives.
	if view != s.surfaceView {
		s.BeginFrame()
	}

	s.surfaceView = view
	s.surfaceWidth = width
	s.surfaceHeight = height
	if modeChanged || sizeChanged {
		slogger().Debug("GPURenderSession.SetSurfaceTarget changed",
			"surface", view != nil,
			"width", width, "height", height,
			"modeChanged", modeChanged, "sizeChanged", sizeChanged,
		)
	}
}

// freePrevCmdBufs releases previous-frame command buffers. Call only where
// no present barrier exists (offscreen paths) or after an explicit drain:
// the buffers may still be in flight otherwise. Surface paths rely on the
// present barrier + BeginFrame instead and must not call this mid-frame.
func (s *GPURenderSession) freePrevCmdBufs() {
	for _, cb := range s.prevCmdBufs {
		if cb != nil {
			s.device.FreeCommandBuffer(cb)
		}
	}
	s.prevCmdBufs = s.prevCmdBufs[:0]
}

// DigCmdBufStats returns retained command-buffer count for mem digs.
func (s *GPURenderSession) DigCmdBufStats() (prev int, usedSurface bool) {
	if s == nil {
		return 0, false
	}
	return len(s.prevCmdBufs), s.lastSubmitUsedSurface
}

// SetFrameState sets the per-context frame tracking state before a render pass.
// MarkColorContent records that the view already holds color content uploaded
// out-of-band (backdrop snapshot seed). The next pass on that view must load
// instead of clear. Cleared per frame (BeginFrame / device reset).
func (s *GPURenderSession) MarkColorContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	for i := range s.colorContentViews {
		if s.colorContentViews[i] == view {
			return
		}
	}
	s.colorContentViews = append(s.colorContentViews, view)
}

// forgetViewContent drops a view from this frame's content tracking so the
// next render pass clears it instead of loading stale pixels. Reusable filter
// source scratches call this before every application: otherwise the previous
// filter's silhouette (still marked rendered/content this frame) rides into the
// next filter and PopLayer re-composites it at its own position (frame-local
// stacking; DrawShadow and every layered filter are affected).
func (s *GPURenderSession) forgetViewContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	for i := range s.colorContentViews {
		if s.colorContentViews[i] == view {
			s.colorContentViews = append(s.colorContentViews[:i], s.colorContentViews[i+1:]...)
			break
		}
	}
	for i := range s.renderedViews {
		if s.renderedViews[i] == view {
			s.renderedViews = append(s.renderedViews[:i], s.renderedViews[i+1:]...)
			break
		}
	}
}

func (s *GPURenderSession) hasColorContent(view hal.TextureView) bool {
	if s == nil || view == nil {
		return false
	}
	for i := range s.colorContentViews {
		if s.colorContentViews[i] == view {
			return true
		}
	}
	return false
}

// MarkSurfaceContent registers this frame's surface view as already holding
// the previous complete composite (persistent back buffer). The view handle is
// new each frame, so this is per-frame only: it must NOT enter
// persistentContentViews (that list is for offscreen textures whose view
// identity survives frames; surface views rotate/recreate).
func (s *GPURenderSession) MarkSurfaceContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	if !s.viewRendered(view) {
		s.renderedViews = append(s.renderedViews, view)
	}
	if !s.hasColorContent(view) {
		s.colorContentViews = append(s.colorContentViews, view)
	}
	for i := range s.surfaceCarryViews {
		if s.surfaceCarryViews[i] == view {
			return
		}
	}
	s.surfaceCarryViews = append(s.surfaceCarryViews, view)
}

// isSurfaceCarry reports whether view's content was carried across frames by
// MarkSurfaceContent (complete color, stale stencil).
func (s *GPURenderSession) isSurfaceCarry(view hal.TextureView) bool {
	if s == nil {
		return false
	}
	for i := range s.surfaceCarryViews {
		if s.surfaceCarryViews[i] == view {
			return true
		}
	}
	return false
}

func (s *GPURenderSession) markViewRendered(view hal.TextureView) {
	if s == nil || view == nil || s.viewRendered(view) {
		return
	}
	s.renderedViews = append(s.renderedViews, view)
	// Only the offscreen PRESENT target persists across frames (发现第一
	// 件). Layer/effect RTs are re-recorded every frame and must stay
	// LoadOpClear; persisting them double-blends last frame's layer pixels
	// (backdrop band darkening). Surface sessions must never persist:
	// swapchain FIFO rotation makes "previous content" undefined (发现
	// 第三件 stays structural).
	if s.surfaceView == nil && s.presentTargetView != nil && view == s.presentTargetView {
		s.MarkPersistentContent(view)
	}
}

// IsOffscreenSession reports whether this session presents to an offscreen
// texture instead of a swapchain surface.
func (s *GPURenderSession) IsOffscreenSession() bool {
	return s != nil && s.surfaceView == nil
}

// SetPresentTargetView pins this flush's presentation target. Only that view
// may enter persistentContentViews when markViewRendered runs — intermediate
// layer/effect RT views use the same offscreen session and would otherwise be
// marked too (第一件's fix was too broad; see persistentContentViews).
func (s *GPURenderSession) SetPresentTargetView(view hal.TextureView) {
	if s == nil {
		return
	}
	s.presentTargetView = view
}

// markPersistentContent registers an OFFSCREEN view whose content survives
// frame boundaries (offscreen textures are not swapchain-rotated). Persistent
// views re-enter renderedViews/colorContentViews at every BeginFrame, so
// damage-scissor LoadOpLoad loads real previous content instead of treating
// them as fresh. Swapchain surface views must NOT be
// registered here — their FIFO-rotated buffers make "previous content"
// undefined (stays structural).
func (s *GPURenderSession) MarkPersistentContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	for i := range s.persistentContentViews {
		if s.persistentContentViews[i] == view {
			return
		}
	}
	s.persistentContentViews = append(s.persistentContentViews, view)
	s.markViewRendered(view)
	if !s.hasColorContent(view) {
		s.colorContentViews = append(s.colorContentViews, view)
	}
}

// ForgetPersistentContent drops an OFFSCREEN view from every cross-frame
// tracking list (persistent/rendered/color-content). Called when a pooled
// offscreen RT is released back to the pool: the next Acquire may hand the
// same view to an unrelated consumer, which must not inherit the previous
// owner's "content survives frames" marks (gpuframe C 腿复用
// viewC 池纹理，弃排区读回上一消费者的 bar 内容).
func (s *GPURenderSession) ForgetPersistentContent(view hal.TextureView) {
	if s == nil || view == nil {
		return
	}
	drop := func(list []hal.TextureView) []hal.TextureView {
		out := list[:0]
		for _, v := range list {
			if v != view {
				out = append(out, v)
			}
		}
		return out
	}
	s.persistentContentViews = drop(s.persistentContentViews)
	s.renderedViews = drop(s.renderedViews)
	s.colorContentViews = drop(s.colorContentViews)
	if s.lastView == view {
		s.lastView = nil
	}
}

func (s *GPURenderSession) viewRendered(view hal.TextureView) bool {
	if s == nil || view == nil {
		return false
	}
	for i := range s.renderedViews {
		if s.renderedViews[i] == view {
			return true
		}
	}
	return false
}

// GPURenderContext transfers its frameRendered/lastView into the session so the
// session can compute the correct LoadOp (Clear vs Load) for this context.
func (s *GPURenderSession) SetFrameState(frameRendered bool, lastView hal.TextureView) {
	s.frameRendered = frameRendered
	s.lastView = lastView
}

// FrameState returns the current frame tracking state after a render pass.
// GPURenderContext reads this back to maintain per-context LoadOp tracking.
func (s *GPURenderSession) FrameState() (frameRendered bool, lastView hal.TextureView) {
	return s.frameRendered, s.lastView
}

// LastCompositeFullReason returns the last surface composite reason
// ("" = damage-scissored). Nil-safe; observation only.
func (s *GPURenderSession) LastCompositeFullReason() string {
	if s == nil {
		return ""
	}
	return s.lastCompositeFullReason
}

// resolveActiveView returns the per-pass texture view to use for surface
// rendering. The per-pass target.View takes priority over the session-level
// surfaceView (which is retained for backward compatibility with callers
// that still use SetSurfaceTarget).
//
// Returns nil when rendering should use the CPU readback path.
func (s *GPURenderSession) resolveActiveView(target render.GPURenderTarget) hal.TextureView {
	if !target.View.IsNil() {
		if v := extractTextureView(target.View); v != nil {
			return v
		}
	}
	// No View → readback path. The caller is an offscreen context or
	// a context that wants CPU pixel access. Per WebGPU spec, the render
	// target is determined by what the caller passes, not by session state.
	return nil
}

// extractTextureView recovers the hal.TextureView boxed by packView
// from a gpucontext.TextureView opaque handle (no concrete type named).
func extractTextureView(view gpucontext.TextureView) hal.TextureView {
	if view.IsNil() {
		return nil
	}
	return unpackView(view)
}

// colorAttachment returns the render pass color attachment descriptor.
// When sampleCount > 1 (MSAA), renders to msaaView and resolves to targetView.
// When sampleCount == 1, renders DIRECTLY to targetView (no MSAA indirection).
// Also avoids Mesa 23.2.1 lavapipe MSAA resolve regression for offscreen textures.
func (s *GPURenderSession) colorAttachment(targetView hal.TextureView, loadOp types.LoadOp) hal.RenderPassColorAttachment {
	if s.sampleCount > 1 && s.textures.msaaView != nil {
		// Guard against invalid resolve wiring (same view/texture as MSAA color).
		if targetView == nil || targetView == s.textures.msaaView {
			return hal.RenderPassColorAttachment{
				View:       s.textures.msaaView,
				LoadOp:     loadOp,
				StoreOp:    types.StoreOpStore,
				ClearValue: types.Color{R: 0, G: 0, B: 0, A: 0},
			}
		}
		return hal.RenderPassColorAttachment{
			View:          s.textures.msaaView,
			ResolveTarget: targetView,
			LoadOp:        loadOp,
			// Keep the multisample content: a later mid-frame pass may load
			// this attachment (backdrop / layer round-trip / damage). WebGPU
			// makes LoadOpLoad after StoreOpDiscard undefined, and the final
			// pass of a frame is not knowable at encode time. ADR-021's
			// Discard optimization is therefore only safe for a frame whose
			// MSAA attachment is guaranteed single-pass.
			StoreOp:    types.StoreOpStore,
			ClearValue: types.Color{R: 0, G: 0, B: 0, A: 0},
		}
	}
	return hal.RenderPassColorAttachment{
		View:       targetView,
		LoadOp:     loadOp,
		StoreOp:    types.StoreOpStore,
		ClearValue: types.Color{R: 0, G: 0, B: 0, A: 0},
	}
}

// surfaceRenderPassDesc fills s.surfaceRPDesc for a surface/offscreen pass with
// depth+stencil. Reuses backing storage so encodeSubmit* avoids heap allocs
// every frame.
func (s *GPURenderSession) surfaceRenderPassDesc(
	label string,
	view hal.TextureView,
	colorLoadOp, stencilLoadOp, depthLoadOp types.LoadOp,
) *hal.RenderPassDescriptor {
	if !s.surfaceRPInited {
		s.surfaceRPDesc.ColorAttachments = s.surfaceColorAtt[:]
		s.surfaceRPDesc.DepthStencilAttachment = &s.surfaceDSAtt
		s.surfaceRPInited = true
	}
	s.surfaceRPDesc.Label = label
	s.surfaceColorAtt[0] = s.colorAttachment(view, colorLoadOp)
	s.surfaceDSAtt = hal.RenderPassDepthStencilAttachment{
		View:              s.textures.stencilView,
		DepthLoadOp:       depthLoadOp,
		DepthStoreOp:      types.StoreOpDiscard,
		DepthClearValue:   1.0,
		StencilLoadOp:     stencilLoadOp,
		StencilStoreOp:    types.StoreOpStore,
		StencilClearValue: 0,
	}
	return &s.surfaceRPDesc
}

// effectiveDimensions returns the width and height to use for MSAA textures
// and viewport. When rendering to a view, uses the view dimensions; otherwise
// uses the CPU readback target dimensions.
func (s *GPURenderSession) effectiveDimensions(target render.GPURenderTarget, activeView hal.TextureView) (uint32, uint32) {
	if activeView != nil {
		// Per-pass view dimensions from target take priority.
		if !target.View.IsNil() && target.ViewWidth > 0 && target.ViewHeight > 0 {
			return target.ViewWidth, target.ViewHeight
		}
		// Fall back to session-level surface dimensions (backward compat).
		if s.surfaceWidth > 0 && s.surfaceHeight > 0 {
			return s.surfaceWidth, s.surfaceHeight
		}
	}
	return uint32(target.Width), uint32(target.Height) //nolint:gosec // dimensions always fit uint32
}

// ensureTexturesForView creates or ensures MSAA/stencil textures sized for
// the active render target. In surface/view mode only MSAA and stencil are
// created (the view itself is the resolve target). In offscreen mode a
// resolve texture is also created for CPU readback.
//
// When the dimensions change (e.g., switching from a 100x100 offscreen target
// to a 700x500 swapchain within the same frame), old textures must be
// destroyed. If there are in-flight command buffers from earlier flushes in
// the same frame, we must drain the GPU first — otherwise destroying MSAA
// textures referenced by in-flight render passes is undefined behavior.
func (s *GPURenderSession) ensureTexturesForView(activeView hal.TextureView, w, h uint32) error {
	// Drain before destroying session textures when size OR mode changes.
	// Surface mode drops resolve; offscreen mode recreates it. Destroying
	// textures still referenced by in-flight surface CBs is undefined and
	// surfaces as invalid session_resolve_view on the next Submit under VRAM pressure.
	hasSessionTex := s.textures.msaaTex != nil || s.textures.stencilTex != nil || s.textures.resolveTex != nil
	sizeChanged := hasSessionTex && (s.textures.width != w || s.textures.height != h)
	modeNeedsResolve := activeView == nil
	hasResolve := s.textures.resolveTex != nil
	modeChanged := hasSessionTex && (modeNeedsResolve != hasResolve)
	if (sizeChanged || modeChanged) && (len(s.prevCmdBufs) > 0 || hasSessionTex) && activeView == nil {
		// Offscreen only: no present barrier exists, so drain before
		// destroying. Surface mode (activeView != nil) skips the drain:
		// retired textures go through the res registry and release at the
		// next BeginFrame SubmitDone after the present barrier (Flutter
		// fl_framebuffer parity: glDelete with no glFinish). Draining here
		// stalled every resize-storm frame (glFinish each step, p99 ~376ms
		// on GL).
		s.drainQueue()
		s.freePrevCmdBufs()
	}

	if activeView != nil {
		return s.textures.ensureSurfaceTextures(s.device, w, h, "session", s.sampleCount)
	}
	return s.textures.ensureTextures(s.device, w, h, "session", s.sampleCount)
}

// SetScissorRect sets the scissor rect for subsequent GPU draw commands.
// Coordinates are in device pixels. The scissor rect clips all rendering
// to the rectangle (x, y, w, h).
func (s *GPURenderSession) SetScissorRect(x, y, w, h uint32) {
	s.scissorRect = &[4]uint32{x, y, w, h}
}

// ClearScissorRect removes the scissor rect, restoring full-framebuffer
// rendering for subsequent draw commands.
func (s *GPURenderSession) ClearScissorRect() {
	s.scissorRect = nil
}

// applyScissorRect applies the current scissor rect (if any) to the given
// render pass encoder. Call this after BeginRenderPass and before draw calls.
func (s *GPURenderSession) applyScissorRect(rp hal.RenderPassEncoder) {
	if s.scissorRect != nil {
		rp.SetScissorRect(s.scissorRect[0], s.scissorRect[1], s.scissorRect[2], s.scissorRect[3])
	}
}
