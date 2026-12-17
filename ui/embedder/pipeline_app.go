//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package embedder

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/recording"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/platform"
	"github.com/energye/gpui/ui/raster"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scene"
	"github.com/energye/gpui/ui/scheduler"
)

// PipelineOptions configures a demand-driven tree present loop.
type PipelineOptions struct {
	ClearR, ClearG, ClearB, ClearA float64
	// MaxFrames / RunFor stop conditions.
	MaxFrames int64
	RunFor    time.Duration
	// OnRunEnd, when set, runs once when the loop exits and BEFORE the GPU
	// teardown performed by Run. Use it to sample run-end metrics (RSS/peak)
	// that must not include teardown allocations.
	OnRunEnd func()
	// OnEvent optional.
	OnEvent func(ev platform.Event)
	// When set,
	// pointer/key events are normalized and routed automatically via the
	// router; the per-example OnEvent input handling is not needed. Windows
	// without Input keep the existing OnEvent path unchanged.
	Input *InputRouter
	// IME is the optional input-method capability; when both are set it is
	// attached to Input for automatic session management (plan I4).
	IME platform.IME
	// Clipboard is the optional cross-platform clipboard capability; when
	// both are set it is auto-injected into focused TextEditTargets so
	// apps no longer hand-wire each box (F-B5, X11 nil->fallback).
	Clipboard platform.Clipboard
	// WarmUp runs one full paint before the loop (F11).
	WarmUp bool
	// Overlay is the optional F13 overlay stack (P5d). Hit-test is overlay-first.
	Overlay *overlay.State
	// SaveLayerMaxOps / SaveLayerMaxArea configure the per-frame SaveLayerBudget
	// . 0 = unlimited. Rejections are counted in savelayer_reject.
	SaveLayerMaxOps  int
	SaveLayerMaxArea float64
	// SnapshotPath (optional) saves a GPU readback PNG of the final frame
	// before Close. Use for AA/pixel verification windows: xwd reads the X11
	// backing store, which can lag/diverge from the composited GPU content.
	SnapshotPath string
	// CloseRequested, when set, is consulted for EventCloseRequested
	// before the loop quits. Return false to keep the window open
	// (application-level close interception). EventClose (already
	// destroyed) is never interceptable. nil keeps the historical
	// behavior (close-requested quits the loop).
	CloseRequested func() bool
}

// boundaryFrameSnap is the last paintPresentTree frame's boundary cache counters.
type boundaryFrameSnap struct {
	Rerecord int64
	Skip     int64
	// Shell partitioning: shell-tagged boundaries counted separately.
	ShellRerecord int64
	ShellSkip     int64
}

// lastBoundaryFrame is published by paintPresentTree for metrics pickup.
var lastBoundaryFrame atomic.Value // stores boundaryFrameSnap

// lastFiltersApplied publishes the per-frame filter layer count from the
// textured composite (raster thread) for metrics pickup.
var lastFiltersApplied atomic.Int64

// texturePaintSnap is the texture-layer accounting of the most recent retained
// composite (raster thread) for evidence pickup. A texture layer is never
// raster-cached, so Painted==0 while a texture layer is in the tree means the
// source resolved to nothing — the counter is the leak detector for that.
type texturePaintSnap struct {
	Painted int64
	Missed  int64
}

var lastTexturePaint atomic.Value // stores texturePaintSnap

// compositeSnap is the per-app last-frame retained-composite observation
// (P6 P0). Set on the raster thread after present; read by metrics.
type compositeSnap struct {
	LayersVisited int64
	LayersCulled  int64
	BlitsIssued   int64
	FullReason    string
}

// resizeCalmWindow: after this long without a resize event the swapchain
// switches back from Mailbox/Immediate to Fifo (vsync).
const resizeCalmWindow = 200 * time.Millisecond

// PipelineApp runs layout/paint → FramePacket → async raster present.
// Steady-state submits never block the UI (SubmitLatest coalesces); open,
// close, snapshot, warm-up and surface teardown synchronize with the raster
// thread by design.
type PipelineApp struct {
	host  platform.Host
	sched *scheduler.FrameScheduler
	loop  *raster.Loop
	pipe  *rendering.PipelineOwner
	root  rendering.RenderObject
	opts  PipelineOptions
	input *InputRouter

	target *render.PresentTarget

	quit     atomic.Bool
	presents atomic.Int64
	// frames counts completed raster jobs (MaxFrames). presents counts only
	// frames that actually hit the swapchain (idle plans present nothing), so
	// fps/present metrics cannot hide a frozen window behind job completions.
	frames    atomic.Int64
	schedules atomic.Int64
	frameID   atomic.Uint64
	// lastStats holds the last raster-thread dirty-layer stats (T2: written
	// on raster, read on UI via LastRasterStats — guarded, never bare).
	lastStatsMu sync.Mutex
	lastStats   scene.RasterStats
	// lastComposite holds the last retained-composite observation (P6 P0).
	lastComposite atomic.Value // stores compositeSnap
	// layoutFrames counts flushes that actually laid out.
	layoutFrames atomic.Int64
	// forceFullPresent is set on warm-up/resize so the next present full-clears.
	// A counter (not bool): a swapchain rebuild (resize) leaves every buffer
	// undefined except the one written by the first full frame; retained frames
	// LoadOpLoad the other buffers → black artifacts. Full-present for several
	// consecutive frames covers all swapchain buffers (observed black bursts
	// after min/max resize cycles until a second full frame landed).
	forceFullPresent atomic.Int64
	// occluded latches window visibility: when fully obscured the frame
	// loop stops rendering (Flutter lifecycle paused → stop frames);
	// a visible-again event resumes scheduling. Minimized (iconified)
	// latches separately below: X11 reports it via StateChanged, not
	// VisibilityNotify, but the stop/resume policy is identical.
	occluded atomic.Bool
	// minimized latches the StateChanged minimized bit (user iconify).
	// Kept apart from occluded so an unrelated StateChanged (e.g. a
	// maximize while obscured) can never clear the obscured stop.
	minimized atomic.Bool
	// lastResizeScale tracks the last DPR seen in EventResize; boundary
	// Pictures are only invalidated when the DPR actually changes (pure size
	// changes rely on tryReplay's size/fingerprint checks instead).
	lastResizeScale float64
	// lastResizeW/H track the last effective size seen in EventResize. WM
	// resize-drag floods many coalesced requests with the same final size;
	// skipping those avoids a full relayout + full-present storm per request.
	lastResizeW, lastResizeH int
	// pendingResize defers the relayout from the event loop to the render
	// frame boundary (applied in Run's frame step). Flutter/Skia-style:
	// resize events only record state; the frame driven by the scheduler
	// applies the latest size once per frame (read from the host at the frame
	// boundary), so a resize-drag event storm never monopolizes the event
	// loop and rendering keeps its pace while tracking the final size.
	// While set, the frame gate is bypassed (resize-storm immediate render).
	pendingResize bool
	// refreshSeeded marks the pacing baseline as fed from the display's
	// real refresh. Wayland mode/enter events arrive after Open(), so the
	// Run loop retries until the host reports a sane rate.
	refreshSeeded bool
	// lowLatency / lastResizeAt drive the swapchain present-mode switch
	// during resize storms: while a resize is fresher than resizeCalmWindow,
	// the target presents with Mailbox/Immediate (SetVsync(false)) so content
	// frames are not blocked ~16.5ms per Fifo vblank; after the storm ends
	// (calm window elapsed with no new resize) the target returns to Fifo.
	lowLatency   atomic.Bool
	lastResizeAt time.Time
	// debugRepaint enables R12b overlay on live paints (not cache Replay).
	debugRepaint atomic.Bool
	// debugRepaintDraws accumulates NoteDebugRepaint counts across presents.
	debugRepaintDraws atomic.Int64
	// useRetained: steady frames use CompositeOnly paint + PresentWithAuto damage
	// . Warm-up/resize still full-paint. Default true = retained.
	useRetained atomic.Bool

	// saveStats / saveBudget wire SaveLayer budget accounting:
	// saveStats accumulates allow/reject outcomes; saveBudget (nil = unlimited)
	// is reset every paint frame and injected into the paint PaintContext.
	saveStats  *rendering.SaveLayerStats
	saveBudget *rendering.SaveLayerBudget
	// lastSaveAllow/Reject deltas from the previous sampling (raster thread)
	// turn the cumulative stats into per-frame increments for NoteSaveLayer.
	lastSaveAllow  int64
	lastSaveReject int64

	// pictureTex is the cross-frame layer texture cache for the retained
	// textured-composite path (scene.CompositeFramePacketTextured). Lazy-created
	// on the raster thread; only touched by serialized FrameJobs.
	pictureTex *scene.PictureTextureCache

	// lastTexturedPkt is the packet of the most recent retained composite.
	// Written and read only by serialized raster jobs (same confinement as
	// pictureTex), so it needs no lock; RetainedSnapshot replays it to prove
	// what the retained path actually put on screen.
	lastTexturedPkt *scene.FramePacket

	damageMu          sync.Mutex
	damageSumArea     int64
	damageMaxArea     int64
	damageSumRectArea int64
	damageMaxRectSum  int64
	damageSamples     int64
	damageMultiN      int64 // frames with present_mode damage_multi
	lastDirtyIDs      []uint64
	maxDirtyIDCount   int
	lastPresentMode   string
	// lastPresentModeAtNs timestamps the last REAL (non-idle) mode above
	lastPresentModeAtNs int64

	// R16 H-family first-present observation: wall start of Open; recorded once
	// at the first present (warm-up full paint or first loop present).
	firstPresentT0       time.Time
	firstPresentRecorded atomic.Bool

	// cacheInvalidations counts programmatic boundary-cache invalidations
	// issued via InvalidateBoundaryCache.
	cacheInvalidations atomic.Int64

	// UI side waits on each request's done channel.
	snapshotMu    sync.Mutex
	snapshotQueue []func()

	// oom tracks consecutive OOM-class present failures for the 1.3
	// exit-instead-of-black-loop contract (raster notes, Run reads).
	oom oomExit

	// T2 three-thread state (all atomics; UI writes input side, raster writes
	// completion side, either side reads without locking).
	// inputSeq counts routed pointer/key/touch/scroll samples (G9 event frame
	// numbers: each input sample carries a stream number into the frame).
	inputSeq atomic.Uint64
	// lastInputFrame is the next frameID expected to carry the last input
	// (frameID at input time + 1). Raster completion compares against it for
	// input_latency_frames (T2 door: point-click stays within 2 frames).
	lastInputFrame atomic.Uint64
	// completedFrame is the last raster-completed frameID (D5 completion
	// receipt via the G9 channel: raster stores, UI gates MaxFrames on it).
	completedFrame atomic.Uint64
	// submitted counts UI submissions (for pending_coalesce_drop honesty:
	// submitted minus completed minus in-flight equals coalesced away).
	submitted atomic.Int64
	// coalesceDrop counts SubmitLatest pending replaces (threw unstarted old,
	// kept new). preDrop counts G4 build-before-place skips (full, not built).
	coalesceDrop atomic.Int64
	preDrop      atomic.Int64
}

// SetDebugRepaint toggles R12b repaint visualization for subsequent presents.
func (a *PipelineApp) SetDebugRepaint(on bool) {
	if a == nil {
		return
	}
	a.debugRepaint.Store(on)
}

// DebugRepaintDraws returns cumulative debug overlay strokes.
func (a *PipelineApp) DebugRepaintDraws() int64 {
	if a == nil {
		return 0
	}
	return a.debugRepaintDraws.Load()
}

// SnapshotAsync schedules fn to run at the end of the next raster frame and
// waits for it. The raster thread owns the render context and swapchain, so
// GPU readback (context.Image / SavePNG) must execute there — calling it from
// the UI thread races the present that owns the texture and aborts wgpu
// ("invalid texture for image copy texture").
func (a *PipelineApp) SnapshotAsync(fn func()) {
	if a == nil || fn == nil {
		return
	}
	a.queueSnapshot(fn, 500*time.Millisecond)
}

// queueSnapshot runs fn on the raster thread within wait and reports whether it
// finished in time. The bound is the caller's: a lightweight readback of an
// already-drawn context fits in a few frames, while a retained-packet replay
// (composite plus PNG write on a large surface) legitimately needs longer than
// the two-vsync default — timing it out early would only produce a false error
// line, since the queued closure still runs afterwards.
func (a *PipelineApp) queueSnapshot(fn func(), wait time.Duration) bool {
	done := make(chan struct{})
	a.snapshotMu.Lock()
	a.snapshotQueue = append(a.snapshotQueue, func() {
		defer close(done)
		fn()
	})
	a.snapshotMu.Unlock()
	a.ScheduleFrame()
	// Bounded spin: the raster thread runs independently, but the frame gate
	// may defer the next present by up to ~2 vsync intervals. Poll instead of
	// blocking the full wait so a deferred frame cannot stall the UI loop.
	deadline := time.Now().Add(wait)
	for {
		select {
		case <-done:
			return true
		case <-time.After(2 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			fmt.Fprintln(os.Stderr, "embedder: snapshot request timed out")
			return false
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// drainSnapshots executes queued snapshot closures on the raster thread.
// Verification readbacks stall the frame past HitchThresholdMs, which is not
// animation jank (C4/P2.6): hitch counting is paused for the drain and the
// first interval after it (the straddling present-completion sample) skips
// once. Percentiles/max stay recorded — only HitchCount is scoped.
func (a *PipelineApp) drainSnapshots() {
	if a == nil {
		return
	}
	a.snapshotMu.Lock()
	q := a.snapshotQueue
	a.snapshotQueue = nil
	a.snapshotMu.Unlock()
	if q == nil {
		return
	}
	var m *scheduler.MetricsStore
	if a.sched != nil {
		m = a.sched.Metrics()
		m.PauseHitchCount()
		defer m.ResumeHitchCount()
	}
	for _, fn := range q {
		fn()
	}
}

// TexturePaintStats returns the texture-layer counts of the most recent
// retained composite (painted = sources that drew pixels, missed = ids that
// resolved to nothing). Both are 0 when the last frame carried no texture
// layer. Safe from any thread: published through an atomic by the raster job.
// LastCompositeStats returns the most recent retained-composite observation
// (P6 P0). Zero/empty before the first retained present.
func (a *PipelineApp) LastCompositeStats() (visited, culled, blits int64, fullReason string) {
	if a == nil {
		return 0, 0, 0, ""
	}
	v := a.lastComposite.Load()
	if v == nil {
		return 0, 0, 0, ""
	}
	s := v.(compositeSnap)
	return s.LayersVisited, s.LayersCulled, s.BlitsIssued, s.FullReason
}

func (a *PipelineApp) TexturePaintStats() (painted, missed int64) {
	v := lastTexturePaint.Load()
	if v == nil {
		return 0, 0
	}
	s, ok := v.(texturePaintSnap)
	if !ok {
		return 0, 0
	}
	return s.Painted, s.Missed
}

// RetainedSnapshot replays the packet of the most recent retained composite on
// the raster thread and writes it as a PNG to path. It reports false when no
// retained frame has been composited yet or the write failed.
//
// This is the pixel proof for the retained path. SnapshotPath repaints the live
// tree (force, compositeOnly=false), so its PNG describes what a FullPaint walk
// would show — not what the sealed packet actually shipped to the screen. Here
// the same immutable packet is composited again into the same context, so a
// video texture layer lands through scene.TextureLayer → render.TextureSource
// exactly as it did on screen. Evidence-only: replaying mid-loop costs one extra
// composite and re-records cacheable layers into the live cache (measured on
// VR8: frame interval p95 22.5ms without a replay vs 22.5ms with two).
//
// THREADING: the replay is a raster job that the UI thread has to submit, so a
// caller that occupies the UI thread also blocks the frame carrying its own
// request — call it from a goroutine, or from the UI thread only when the loop
// is idle-stopped and the request itself drives the submit.
func (a *PipelineApp) RetainedSnapshot(path string) bool {
	if a == nil || path == "" {
		return false
	}
	ok := false
	if !a.replayComposite(func(dc *render.Context) bool {
		if err := dc.SavePNG(path); err != nil {
			fmt.Fprintf(os.Stderr, "embedder: retained snapshot %s: %v\n", path, err)
			return false
		}
		ok = true
		return true
	}) {
		return false
	}
	return ok
}

// RetainedSnapshotImage replays the last retained composite and returns the
// frame IN MEMORY (no image file is ever produced — V1 数字证据通道:
// UI 组件开发全程禁图, 证据/诊断一律内存读回数字输出, 2026-11-21 用户裁决).
func (a *PipelineApp) RetainedSnapshotImage() (image.Image, bool) {
	if a == nil {
		return nil, false
	}
	var img image.Image
	if !a.replayComposite(func(dc *render.Context) bool {
		img = dc.Image()
		return img != nil
	}) {
		return nil, false
	}
	return img, img != nil
}

// replayComposite queues the snapshot replay on the raster thread: full
// composite of the last retained packet (MarkFullRedraw seeds full-surface
// damage so the P2 gate cannot cull everything — K1 symptom-③ fix,
// 2026-11-21) on the window surface, then consume(dc) inside the replay.
func (a *PipelineApp) replayComposite(consume func(dc *render.Context) bool) bool {
	var done atomic.Bool
	// A packet replay is a full composite plus a readback on the window
	// surface: give it a longer bound than the two-vsync default, or the caller
	// would see a timeout line while the replay still lands seconds later.
	finished := a.queueSnapshot(func() {
		pkt := a.lastTexturedPkt
		if a.target == nil {
			return
		}
		dc := a.target.Context()
		if pkt == nil || dc == nil {
			return
		}
		tex := a.pictureTex
		if tex == nil {
			tex = scene.NewPictureTextureCache(dc, 0)
		}
		dc.BeginFrame()
		// Snapshot replays composite FULL: the replay surface has no
		// "previous complete frame" to keep — when the packet is already
		// clean (live frames consumed the dirty flags) the damage accumulator
		// is empty and the P2 gate activates with an empty union, culling
		// EVERY layer and producing a blank frame. MarkFullRedraw seeds
		// full-surface damage so the gate deactivates and every layer
		// composites, identical to force-frame semantics. BeginFrame resets
		// the damage, so the seed stays confined to this snapshot frame.
		dc.MarkFullRedraw()
		st := scene.CompositeFramePacketTexturedFullVector(pkt, dc, tex)
		if os.Getenv("WR_SNAP_DBG") == "1" {
			fmt.Fprintf(os.Stderr, "SNAPDBG layers=%d blits=%d ops=%d culled=%d rerecord=%d rejected=%v\n",
				st.LayersVisited, st.BlitsIssued, st.ReplayedOps, st.LayersCulled, st.RasterLayerCount, st.RejectedUnsealed)
		}
		if !consume(dc) {
			return
		}
		done.Store(true)
	}, 3*time.Second)
	// queueSnapshot can time out while the queued closure is still in flight;
	// the atomic is what makes that late write safe to observe here. A timeout
	// reports failure even if the closure lands afterwards.
	return finished && done.Load()
}

// SurfaceImage returns the PRESENTED back buffer in memory (the pixels the
// window actually shows, post-blit) — the numeric verification channel for
// resize-time rendering quality (V1: no image files, 2026-11-21). Runs the
// readback on the GL/raster thread like SaveSurfacePNG.
func (a *PipelineApp) SurfaceImage() (image.Image, bool) {
	if a == nil || a.target == nil {
		return nil, false
	}
	var img image.Image
	var done atomic.Bool
	a.runOnGL(func() {
		data, w, h, ok := a.target.ReadSurfacePixels()
		if !ok || w <= 0 || h <= 0 || len(data) < w*h*4 {
			return
		}
		m := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			copy(m.Pix[y*m.Stride:(y+1)*m.Stride], data[y*w*4:(y+1)*w*4])
		}
		img = m
		done.Store(true)
	})
	return img, done.Load() && img != nil
}

// CompositeSurfaceImage returns the render-owned composite surface (the
// pixels the window actually presents) as an IN-MEMORY image — the numeric
// evidence channel for present-surface holes (ghosts/damage emission gaps;
// V1: no image files, 2026-11-21). Raster-confined like snapshot replay.
func (a *PipelineApp) CompositeSurfaceImage() (image.Image, bool) {
	if a == nil {
		return nil, false
	}
	var img image.Image
	var done atomic.Bool
	finished := a.queueSnapshot(func() {
		if a.target == nil {
			return
		}
		dc := a.target.Context()
		if dc == nil {
			return
		}
		i, ok := dc.CompositeSurfaceImage()
		if !ok {
			return
		}
		img = i
		done.Store(true)
	}, 3*time.Second)
	return img, finished && done.Load() && img != nil
}

// SetPresentPolicy sets window present strategy and metrics present_policy.
// Use scheduler.PresentPolicyFullPaint for correctness windows that need a
// full tree repaint every frame.
func (a *PipelineApp) SetPresentPolicy(policy string) {
	if a == nil || policy == "" {
		return
	}
	if m := a.Metrics(); m != nil {
		m.SetPresentPolicy(policy)
	}
	a.useRetained.Store(policy == scheduler.PresentPolicyRetained || policy == scheduler.PresentPolicyHybrid)
}

// DamageStats returns cumulative present damage samples (physical px² from PresentTarget).
// samples is the number of steady presents that reported area≥0.
func (a *PipelineApp) DamageStats() (sumArea, maxArea, samples, multiModeFrames int64) {
	if a == nil {
		return 0, 0, 0, 0
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	return a.damageSumArea, a.damageMaxArea, a.damageSamples, a.damageMultiN
}

// DamageRectSumStats returns cumulative physical-pixel damage measured as the
// sum of the coalesced damage rects (not their union bbox). samples is shared
// with DamageStats. Use this for retained cost when dirty layers are far apart:
// union bbox also counts the untouched gap, while the rect sum tracks the
// pixels actually handed to the compositor.
func (a *PipelineApp) DamageRectSumStats() (sumArea, maxArea, samples int64) {
	if a == nil {
		return 0, 0, 0
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	return a.damageSumRectArea, a.damageMaxRectSum, a.damageSamples
}

// LastDirtyLayerIDs returns a copy of the most recent frame's DirtyLayerIDs.
func (a *PipelineApp) LastDirtyLayerIDs() []uint64 {
	if a == nil {
		return nil
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	if len(a.lastDirtyIDs) == 0 {
		return nil
	}
	out := make([]uint64, len(a.lastDirtyIDs))
	copy(out, a.lastDirtyIDs)
	return out
}

// MaxDirtyLayerIDCount is the peak len(DirtyLayerIDs) observed in one frame.
func (a *PipelineApp) MaxDirtyLayerIDCount() int {
	if a == nil {
		return 0
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	return a.maxDirtyIDCount
}

// LastPresentMode is the last PresentOutcome mode string (full|damage_union|damage_multi|idle).
func (a *PipelineApp) LastPresentMode() string {
	if a == nil {
		return ""
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	return a.lastPresentMode
}

// LastPresentModeAgeSec is seconds since the last REAL (non-idle) present
// set the mode (R3-6: idle preserves the value, so gate readers can tell
// fresh steady-state from stale residue instead of trusting it blindly).
func (a *PipelineApp) LastPresentModeAgeSec() float64 {
	if a == nil {
		return -1
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	if a.lastPresentModeAtNs <= 0 {
		return -1
	}
	return time.Since(time.Unix(0, a.lastPresentModeAtNs)).Seconds()
}

func (a *PipelineApp) noteDamage(area, rectSum int64, mode string) {
	if a == nil {
		return
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	a.damageSamples++
	a.damageSumArea += area
	if area > a.damageMaxArea {
		a.damageMaxArea = area
	}
	a.damageSumRectArea += rectSum
	if rectSum > a.damageMaxRectSum {
		a.damageMaxRectSum = rectSum
	}
	// Idle presents carry no drawing and are not the retained steady-state
	// mode (e.g. an X11 Expose-triggered frame with nothing dirty). Keep the
	// last real present mode so LastPresentMode/gates observe the true
	// retained incremental mode (damage_union/damage_multi) instead of the
	// event-noise idle frame.
	if mode != render.PresentModeIdle.String() {
		a.lastPresentMode = mode
		a.lastPresentModeAtNs = time.Now().UnixNano()
	}
	if mode == "damage_multi" || mode == render.PresentModeDamageMulti.String() {
		a.damageMultiN++
		// R4b: cumulative damage_multi presents into metrics JSON.
		if m := a.sched.Metrics(); m != nil {
			m.NoteDamageMultiFrame()
		}
	}
}

func (a *PipelineApp) noteDirtyIDs(ids []uint64) {
	if a == nil {
		return
	}
	a.damageMu.Lock()
	defer a.damageMu.Unlock()
	a.lastDirtyIDs = append([]uint64(nil), ids...)
	if n := len(ids); n > a.maxDirtyIDCount {
		a.maxDirtyIDCount = n
	}
	// R4b: last-frame dirty layer ids into metrics JSON.
	if m := a.sched.Metrics(); m != nil {
		m.SetDirtyLayerIDs(ids)
	}
}

// LastBoundaryFrame returns the most recent paintPresentTree boundary skip/rerecord.
func LastBoundaryFrame() (rerecord, skip int64) {
	v := lastBoundaryFrame.Load()
	if v == nil {
		return 0, 0
	}
	s, ok := v.(boundaryFrameSnap)
	if !ok {
		return 0, 0
	}
	return s.Rerecord, s.Skip
}

// LastShellBoundaryFrame returns the last frame's shell-tagged boundary
// skip/rerecord. A scrolling body must keep the shell rerecord at 0.
func LastShellBoundaryFrame() (shellRerecord, shellSkip int64) {
	v := lastBoundaryFrame.Load()
	if v == nil {
		return 0, 0
	}
	s, ok := v.(boundaryFrameSnap)
	if !ok {
		return 0, 0
	}
	return s.ShellRerecord, s.ShellSkip
}

// lastOverlayBandSnap is the last frame's band-separated dirty observation
// : main-band dirty id count vs overlay-band dirty id count. The main
// count is taken from the packet BEFORE overlay ids are merged in, so an
// overlay open/close must leave it at its pre-overlay level.
type overlayBandSnap struct {
	MainDirtyCount    int
	OverlayDirtyCount int
}

var lastOverlayBandFrame atomic.Value // stores overlayBandSnap

// NoteOverlayBandFrame publishes the last frame's band dirty counts
// (called by the frame loop around AttachToPacket).
func noteOverlayBandFrame(mainDirty, overlayDirty int) {
	lastOverlayBandFrame.Store(overlayBandSnap{
		MainDirtyCount:    mainDirty,
		OverlayDirtyCount: overlayDirty,
	})
}

// LastOverlayBandFrame returns the last frame's band-separated dirty counts.
// MainDirtyCount excludes overlay dirties; OverlayDirtyCount is the overlay
// band portion only.
func LastOverlayBandFrame() (mainDirty, overlayDirty int) {
	v := lastOverlayBandFrame.Load()
	if v == nil {
		return 0, 0
	}
	s, ok := v.(overlayBandSnap)
	if !ok {
		return 0, 0
	}
	return s.MainDirtyCount, s.OverlayDirtyCount
}

// BoundaryCache returns the PipelineOwner's long-lived boundary Picture cache.
func (a *PipelineApp) BoundaryCache() *rendering.BoundaryCache {
	if a == nil || a.pipe == nil {
		return nil
	}
	return a.pipe.BoundaryCache()
}

// LayerCache returns the PipelineOwner's long-lived incremental-build
// recording cache (O11 ① 层录制复用): window-side gates read Totals() to
// prove a steady retained frame reuses display lists instead of re-recording.
func (a *PipelineApp) LayerCache() *rendering.LayerCache {
	if a == nil || a.pipe == nil {
		return nil
	}
	return a.pipe.LayerCache()
}

// PictureTextures returns the retained-path layer texture cache (raster-thread
// owned; read-only inspection from snapshot closures is safe because drains
// run serialized on the raster thread).
func (a *PipelineApp) PictureTextures() *scene.PictureTextureCache {
	if a == nil {
		return nil
	}
	return a.pictureTex
}

// cacheEntryCount is the R14 combined live-entry count of both layer caches
// (boundary Picture cache + retained-path texture LRU).
func (a *PipelineApp) cacheEntryCount() int64 {
	n := int64(0)
	if c := a.BoundaryCache(); c != nil {
		n += int64(c.Len())
	}
	if t := a.PictureTextures(); t != nil {
		n += int64(t.Len())
	}
	return n
}

// cacheEvictions is the cumulative R14 eviction count across both caches
// (explicit budget drops + capacity LRU + generational sweep).
func (a *PipelineApp) cacheEvictions() int64 {
	n := int64(0)
	if c := a.BoundaryCache(); c != nil {
		n += c.Stats().Evictions
	}
	if t := a.PictureTextures(); t != nil {
		n += t.EvictionCount()
	}
	return n
}

// cacheBudgetRefusals is the cumulative R0-5 EnsureCapacity growth refusal
// count (multi-window budget pressure; X9 observability). Only the texture
// cache refuses growth today; the boundary cache is unbounded by design.
func (a *PipelineApp) cacheBudgetRefusals() int64 {
	if t := a.PictureTextures(); t != nil {
		return t.BudgetRefusals()
	}
	return 0
}

// Overlay returns the overlay stack (may be nil).
func (a *PipelineApp) Overlay() *overlay.State {
	if a == nil {
		return nil
	}
	return a.opts.Overlay
}

// SetOverlay attaches an overlay stack (P5d).
func (a *PipelineApp) SetOverlay(st *overlay.State) {
	if a == nil {
		return
	}
	a.opts.Overlay = st
}

// NewPipelineApp builds a tree-driven app. Call Open then Run.
// PhaseSeq assigns the pacing phase slot (see scheduler.SetPhaseSeq):
// windows spawned later stagger their frame boundary within the display
// period so multi-window submits spread out instead of colliding. 0 =
// legacy grid (single-window behavior unchanged).
func NewPipelineApp(host platform.Host, root rendering.RenderObject, opts PipelineOptions) *PipelineApp {
	return newPipelineApp(host, root, opts, 0)
}

// NewPipelineAppWithPhase is NewPipelineApp with an explicit pacing phase
// slot for the window (see NewPipelineApp and scheduler.SetPhaseSeq).
// Application shells pass each window's spawn-order slot here.
func NewPipelineAppWithPhase(host platform.Host, root rendering.RenderObject, phaseSeq int, opts PipelineOptions) *PipelineApp {
	return newPipelineApp(host, root, opts, phaseSeq)
}

func newPipelineApp(host platform.Host, root rendering.RenderObject, opts PipelineOptions, phaseSeq int) *PipelineApp {
	if opts.ClearA == 0 && opts.ClearR == 0 && opts.ClearG == 0 && opts.ClearB == 0 {
		opts.ClearR, opts.ClearG, opts.ClearB, opts.ClearA = 0.10, 0.12, 0.16, 1
	}
	s := scheduler.New()
	s.SetPhaseSeq(phaseSeq)
	s.Metrics().SetPresentPolicy(scheduler.PresentPolicyRetained)
	app := &PipelineApp{
		host:  host,
		sched: s,
		loop:  raster.NewLoop(raster.DefaultPipelineDepth, s.Metrics()),
		pipe:  rendering.NewPipelineOwner(root),
		root:  root,
		opts:  opts,
	}
	app.useRetained.Store(true)
	// Dirty→frame-demand wake wiring (ENGINE_FRAME_PRESENT_STANDARD 块1
	// correctness): a SetState/MarkNeeds* from outside the frame loop (async
	// data landing on a goroutine) must wake the sleeping event loop, or the
	// UI stays stale until the next input event. ScheduleFrame is
	// thread-safe (atomic pending + host WakeUp for IDLE/TRANSIENT).
	app.pipe.SetNeedsFrameHook(app.ScheduleFrame)
	app.saveStats = &rendering.SaveLayerStats{}
	if opts.SaveLayerMaxOps > 0 || opts.SaveLayerMaxArea > 0 {
		app.saveBudget = &rendering.SaveLayerBudget{
			MaxOps:  opts.SaveLayerMaxOps,
			MaxArea: opts.SaveLayerMaxArea,
		}
	}
	if opts.Input != nil {
		opts.Input.SetHitTest(app.HitTestPointer)
		if opts.IME != nil {
			opts.Input.AttachIME(opts.IME)
		}
		if opts.Clipboard != nil {
			opts.Input.AttachClipboard(opts.Clipboard)
		}
		app.input = opts.Input
	}
	// 框架侧的时间轴泵：有按 dt 推进显示态的部件（光标闪烁、动图逐帧）在自己
	// 的状态变化时注册进渲染树的注册表，本泵负责在 UI 线程把它们推进一把。
	// 它自己不索要帧：翻转/换帧由部件标脏，帧跟着脏态来，不跟着 ticker 活着来。
	// 只有注册表从空转非空时才把泵挂上帧调度器，所以一棵没有参与者的树不花钱。
	pump := &tickPump{pipe: app.pipe}
	app.pipe.SetTickerCtl(func(active bool) {
		if active {
			app.sched.Tickers().Add(pump)
		}
	})
	return app
}

// tickPump 是渲染树与帧调度器之间的桥：把窗口给它的 dt 转交给本棵树的参与者。
// 注册表空时 Tick 返回 false，由调度器自动摘掉自己，等下一次注册再挂回来。
type tickPump struct {
	// pipe: 被驱动的渲染树。构造时绑定，一生不换树。
	pipe *rendering.PipelineOwner
	// last: 上一次被 tick 的墙上时刻，用来算真实间隔。零值表示还没走过。
	last time.Time
}

// Tick 推进本棵树全部在册参与者，返回「泵还要不要留着」。
//
// dt: 帧调度器给出的本帧步长（秒），这里只用它兜底首帧。
// 返回: 注册表里是否还有参与者；false 时调度器把泵摘掉，表重新有人注册再挂回。
//
// 注意：喂给参与者的不是 dt 而是真实墙上间隔。事件循环按截止点睡醒后，醒来
// 的间隔就是闪烁半周期本身，若用调度器钳过的 dt 会把 500ms 的相位网格越钳越慢。
func (p *tickPump) Tick(dt float64) bool {
	if p == nil || p.pipe == nil {
		return false
	}
	now := time.Now()
	real := dt
	if !p.last.IsZero() {
		real = now.Sub(p.last).Seconds()
		if real < 0 {
			real = 0
		}
	}
	p.last = now
	p.pipe.TickAllTickers(real)
	return p.pipe.HasTickers()
}

// NextWake 实现 scheduler.DeadlineWanter：报出本棵树最早的下一次可见变化，
// 让事件循环睡到点再醒，而不是占住帧节拍。
//
// 返回: 最早截止时长与是否有截止；没有参与者、或没人报得出截止时返回 false，
// 循环转而等事件。事件总能打断这次等待，早醒只是重算状态，不额外派活。
func (p *tickPump) NextWake() (time.Duration, bool) {
	if p == nil || p.pipe == nil {
		return 0, false
	}
	return p.pipe.NextTickerWake()
}

// WantsFrame 实现 scheduler.FrameWanter：泵只推进时间轴状态，不要每 tick 一帧。
// 少了这个声明，泵自己（只要有光标在闪就挂着）会把「要帧」一直保持为真，
// 空闲循环就永远睡不下。
func (p *tickPump) WantsFrame() bool { return false }

// SetInputRouter attaches (or replaces) the unified input router after
// construction. The router's hit-test is bound to this app's HitTestPointer.
// Pass nil to detach (fall back to OnEvent input handling).
func (a *PipelineApp) SetInputRouter(r *InputRouter) {
	if a == nil {
		return
	}
	if r != nil {
		r.SetHitTest(a.HitTestPointer)
	}
	a.input = r
}

// SaveLayerStats returns the cumulative SaveLayer allow/reject outcomes.
func (a *PipelineApp) SaveLayerStats() (allow, reject int64) {
	if a == nil || a.saveStats == nil {
		return 0, 0
	}
	return a.saveStats.Allow.Load(), a.saveStats.Reject.Load()
}

// Occluded reports the fully-obscured latch (VisibilityNotify / Wayland
// suspended). While true the frame loop produces no frames.
func (a *PipelineApp) Occluded() bool {
	if a == nil {
		return false
	}
	return a.occluded.Load()
}

// Minimized reports the iconified latch (StateChanged minimized bit).
// While true the frame loop produces no frames, like Occluded.
func (a *PipelineApp) Minimized() bool {
	if a == nil {
		return false
	}
	return a.minimized.Load()
}

// Scheduler returns the frame scheduler (for AddTicker / AnimationController).
func (a *PipelineApp) Scheduler() *scheduler.FrameScheduler {
	if a == nil {
		return nil
	}
	return a.sched
}

// Pipeline returns the pipeline owner.
func (a *PipelineApp) Pipeline() *rendering.PipelineOwner {
	if a == nil {
		return nil
	}
	return a.pipe
}

// Target returns the present target (nil before Open).
// RASTER THREAD ONLY: render.Context is raster-exclusive and Image()
// flushes + reads back GPU state. UI-thread callers must go through
// SnapshotAsync (or another raster-side hook); sampling the dc off raster
// races the present it observes.
func (a *PipelineApp) Target() *render.PresentTarget {
	if a == nil {
		return nil
	}
	return a.target
}

// Metrics returns metrics store.
func (a *PipelineApp) Metrics() *scheduler.MetricsStore {
	if a == nil {
		return nil
	}
	return a.sched.Metrics()
}

// LastRasterStats returns the last dirty-layer raster stats.
func (a *PipelineApp) LastRasterStats() scene.RasterStats {
	if a == nil {
		return scene.RasterStats{}
	}
	a.lastStatsMu.Lock()
	defer a.lastStatsMu.Unlock()
	return a.lastStats
}

// noteRasterStats publishes raster-thread stats for UI readers (T2: raster
// writes, UI reads — mutex, never bare).
func (a *PipelineApp) noteRasterStats(st scene.RasterStats) {
	if a == nil {
		return
	}
	a.lastStatsMu.Lock()
	a.lastStats = st
	a.lastStatsMu.Unlock()
}

// LayoutFlushCount returns how many times layout actually ran during Run.
func (a *PipelineApp) LayoutFlushCount() int64 {
	if a == nil {
		return 0
	}
	return a.layoutFrames.Load()
}

// FrameCounters is a lock-free snapshot for acceptance/idle gates.
type FrameCounters struct {
	Frames    int64
	Presents  int64
	Schedules int64
	// Built is the last UI-built frame ID (packet build counter); the next
	// frame built after a state change carries Built+1.
	Built uint64
	// Completed is the last raster-completed frame ID (D5 receipt): when
	// Completed >= a frame ID, that frame's packet is the last textured packet
	// RetainedSnapshotImage replays.
	Completed uint64
}

// FrameCounters returns completed frames, swapchain presents, frame requests,
// and the built/completed frame IDs since Open. Callers compare two snapshots
// to measure an interval or synchronize a snapshot with a state change.
func (a *PipelineApp) FrameCounters() FrameCounters {
	if a == nil {
		return FrameCounters{}
	}
	return FrameCounters{
		Frames:    a.frames.Load(),
		Presents:  a.presents.Load(),
		Schedules: a.schedules.Load(),
		Built:     a.frameID.Load(),
		Completed: a.completedFrame.Load(),
	}
}

// PresentCount returns presents that actually reached the swapchain (idle
// plans present nothing and are excluded; the synchronous warm-up path counts
// when it really presents). Use CompletedFrameID / frame_count for raster jobs.
func (a *PipelineApp) PresentCount() int64 {
	if a == nil {
		return 0
	}
	return a.presents.Load()
}

// CompletedFrameID returns the last raster-completed frameID (D5 receipt).
func (a *PipelineApp) CompletedFrameID() uint64 {
	if a == nil {
		return 0
	}
	return a.completedFrame.Load()
}

// SubmittedCount returns UI submissions (honesty: submitted vs completed).
func (a *PipelineApp) SubmittedCount() int64 {
	if a == nil {
		return 0
	}
	return a.submitted.Load()
}

// PendingCoalesceDrops returns SubmitLatest pending replaces plus G4 pre-drops.
func (a *PipelineApp) PendingCoalesceDrops() (pending, pre int64) {
	if a == nil {
		return 0, 0
	}
	return a.coalesceDrop.Load(), a.preDrop.Load()
}

// NoteInputEvent stamps one routed input sample with a G9 stream number.
// Call on the UI thread for each pointer/key/touch/scroll sample; the next
// built frame carries this seq so raster completion can measure
// input-to-present frames.
func (a *PipelineApp) NoteInputEvent() {
	if a == nil {
		return
	}
	a.inputSeq.Add(1)
	// Next frameID to be built carries this input (frameID not yet Add(1)).
	a.lastInputFrame.Store(a.frameID.Load() + 1)
}

// InputLatencyFrames returns completedFrame minus inputFrame plus 1 for the
// last input (0 when no input or completion has not caught up yet).
func (a *PipelineApp) InputLatencyFrames() int64 {
	if a == nil {
		return 0
	}
	inp := a.lastInputFrame.Load()
	if inp == 0 {
		return 0
	}
	comp := a.completedFrame.Load()
	if comp < inp {
		return 0
	}
	return int64(comp-inp) + 1
}

// cloneFrameBudget returns a per-frame SaveLayer budget copy (D14 single-side
// decision): the shared template carries only MaxOps/MaxArea config. The hot
// frame path always clones (consecutive frames never share mutable ops/area);
// the two synchronous paths (SnapshotPath, presentSyncFull warm-up) pass the
// template itself and Reset it — serialized with everything else there, so no
// race, but "never mutated" holds for the frame path only.
func cloneFrameBudget(shared *rendering.SaveLayerBudget) *rendering.SaveLayerBudget {
	if shared == nil {
		return nil
	}
	return &rendering.SaveLayerBudget{
		MaxOps:  shared.MaxOps,
		MaxArea: shared.MaxArea,
	}
}

// ScheduleFrame requests a frame.
func (a *PipelineApp) ScheduleFrame() {
	if a == nil {
		return
	}
	a.schedules.Add(1)
	if os.Getenv("GPUI_FRAME_CAUSE") == "1" {
		var pcs [6]uintptr
		n := runtime.Callers(2, pcs[:])
		frames := runtime.CallersFrames(pcs[:n])
		for i := 0; i < 4; i++ {
			f, more := frames.Next()
			fmt.Fprintf(os.Stderr, "GPUI schedule[%d] %s:%d\n", i, f.Function, f.Line)
			if !more {
				break
			}
		}
	}
	flipped := a.sched.ScheduleFrame()
	// Only a fresh idle→pending flip needs a cross-thread wake. Demand is a
	// latch: while it is already pending the loop either renders at the next
	// pacing boundary or is about to wake for it, so writing the wake pipe
	// again would just turn that pacing sleep into a busy spin (drag/scroll
	// CPU root cause). Persistent mode already wakes at ≤period by itself.
	if flipped && a.host != nil && a.sched.Mode() != scheduler.ModePersistent {
		a.host.WakeUp()
	}
}

// Quit requests exit.
func (a *PipelineApp) Quit() {
	if a == nil {
		return
	}
	a.quit.Store(true)
	if a.host != nil {
		a.host.WakeUp()
	}
}

// Open creates the present target.
// Open creates the present target and wires the optional platform
// notifications (swapchain size / hidden detach). Called automatically by
// Run when the target is not yet open; examples may call it eagerly.
func (a *PipelineApp) Open() error {
	if a == nil || a.host == nil {
		return errors.New("embedder: nil app/host")
	}
	if a.target != nil {
		return nil
	}
	// C7 (P2.4e): run the whole open sequence on the process GL thread. The
	// open path binds the shared EGL contexts from this controller thread
	// (surface create, adapter probe, swapchain FBO configure); the frame
	// C7 (P2.4e): the open sequence runs as ONE hub GL-thread job. The open
	// path binds the shared EGL contexts from this controller thread; the
	// frame path keeps its binding across Submit→Present, and a contending
	// MakeCurrent fails with EGL_BAD_ACCESS 0x3002 — the C7 open race. One
	// hub job serializes the open with every frame by construction (the
	// GL-thread inline fast-path keeps nested RunSync deadlock-free).
	// Validated: go 档 l1_blank 853 帧 rc=0、multiwin go 8 窗 rc=0（此前两
	// 形态必挂）。副作用排查结论：multiwin 池命中波动是 mutter configure
	// 抖动的环境附属事件，与开窗方式无关（e4-c7-pool-regression.md）。
	var t *render.PresentTarget
	err := raster.RunGLSync(func() error {
		var rerr error
		t, rerr = OpenPresentTarget(a.host)
		return rerr
	})
	if err != nil {
		return err
	}
	// The swapchain-resize notification lets the Wayland host declare xdg
	// window geometry in the same wire batch as the new-size buffer (a
	// geometry declared before the buffer catches up leaves mutter with
	// negative frame extents, which corrupt the maximize/unmaximize restore
	// size). Fires on the raster thread inside the present critical section.
	t.SetOnSwapchainResized(func(logicalW, logicalH int) {
		if ps, ok := a.host.(platform.SurfacePresenter); ok {
			ps.OnSurfaceResized(logicalW, logicalH)
		}
	})
	a.target = t
	// Multiwindow 1.3: report the actual backend + downgrade count once.
	if m := a.Metrics(); m != nil {
		m.NoteGPUBackend(t.GPUBackend(), t.Fallbacks())
	}
	// Pacing baseline follows the display's real refresh; 0/unknown keeps
	// the nominal floor and the stamp learner still trims on top.
	a.seedRefreshFromHost()
	return nil
}

// seedRefreshFromHost feeds the scheduler baseline from the display's real
// refresh when the host reports it. Reports false until a sane rate lands,
// so the Run loop keeps retrying (Wayland mode/enter arrives late).
func (a *PipelineApp) seedRefreshFromHost() bool {
	if a == nil || a.sched == nil || a.host == nil {
		return true
	}
	r, ok := a.host.(platform.DisplayRefreshReporter)
	if !ok {
		return true // host never reports; stop asking
	}
	hz := r.DisplayRefreshHz()
	if hz < 20 || hz > 240 {
		return false
	}
	a.sched.SeedDisplayRefreshHz(hz)
	return true
}

// handleLifecycle serves the unified window-lifecycle trio:
// occlusion stops/resumes frame demand, hide parks (or reopens) the native
// surface stack, frame notices feed pacing. It reports whether the event was
// consumed; the pump loop only routes the trio here.
func (a *PipelineApp) handleLifecycle(in input.Event) bool {
	if a == nil {
		return false
	}
	switch in.Kind {
	case input.KindOccluded:
		// Window fully obscured → stop rendering
		// visible again → resume. Minimized is tracked separately
		// (KindStateChanged below) so the two stops never clear
		// each other.
		a.occluded.Store(in.Occluded)
		if in.Occluded {
			a.sched.ClearPending()
		} else {
			a.ScheduleFrame()
		}
		return true
	case input.KindStateChanged:
		// User iconify/restore (X11 WM_STATE via PropertyNotify):
		// minimized stops rendering like occlusion; restore
		// resumes. Transition-guarded so an unrelated StateChanged
		// (maximize/fullscreen) raises no spurious demand.
		if was := a.minimized.Swap(in.State.Minimized); in.State.Minimized != was {
			if in.State.Minimized {
				a.sched.ClearPending()
			} else {
				a.ScheduleFrame()
			}
		}
		return true
	case input.KindHidden:
		// unmaps. Show
		// re-creates the stack on the platform side first; this event
		// is delivered only after the new surface is re-mapped, so
		// Open() below recreates the present target against the NEW
		// wl_surface and frames resume.
		a.occluded.Store(in.Hidden)
		if in.Hidden {
			a.sched.ClearPending()
			a.parkNativeSurface()
		} else {
			if a.target == nil {
				if err := a.Open(); err != nil {
					fmt.Fprintf(os.Stderr, "embedder: reopen present target after Show: %v\n", err)
					a.occluded.Store(true)
					return true
				}
			}
			a.ScheduleFrame()
		}
		return true
	case input.KindFramePresented:
		// Compositor "frame shown" notice (块2): stamps a fresh pacing
		// timestamp only — demand stays with events/tickers, so idle
		// costs nothing (on-demand rendering, 块1).
		a.sched.NoteFramePresented()
		return true
	default:
		return false
	}
}

// Called on the event thread from the unified Hidden branch.
func (a *PipelineApp) parkNativeSurface() {
	if a.loop != nil {
		deadline := time.Now().Add(2 * time.Second)
		for a.loop.InFlight() > 0 && time.Now().Before(deadline) {
			time.Sleep(2 * time.Millisecond)
		}
	}
	if a.target != nil {
		// Drain in-flight presents before the surface/swapchain goes away.
		// Closing them while the GPU still references the window lets the
		// NVIDIA Xorg driver touch a freed pixmap (nvidiaUnlock crash on
		// 940MX). WaitIdle is nil/closed-safe.
		_ = a.target.WaitIdle()
		// Surface + swapchain destroys need the context current, which the GL
		// thread holds (see runOnGL).
		a.runOnGL(func() {
			if a.target != nil {
				_ = a.target.Close()
				a.target = nil
			}
		})
	}
	if hs, ok := a.host.(platform.HiddenSurface); ok {
		hs.ApplyHiddenDetach()
	}
}

// Close stops raster and releases GPU.
func (a *PipelineApp) Close() {
	if a == nil {
		return
	}
	a.quit.Store(true)
	// Teardown runs on the GL thread while the loop is still alive. It destroys
	// GL objects (layer textures, swapchain, context), and those calls need a
	// current context, so a UI-thread teardown would bind-fail (0x3002) and
	// silently no-op, leaking every GL object of the window. RunSync queues
	// behind the presents already submitted, so nothing is destroyed in
	// flight.
	a.runOnGL(func() {
		// Raster is drained, but GPU submissions may still be in flight.
		// WaitIdle before tearing anything down so deferred view releases and
		// the swapchain/surface destroy never race a present. On the 940MX/
		// NVIDIA Xorg path an in-flight present during surface teardown crashes
		// the X server (nvidia_drv.so nvidiaUnlock). Best-effort wait: on error
		// still close (device teardown releases).
		if a.target != nil {
			_ = a.target.WaitIdle()
		}
		// Drop the layer-texture cache before its device goes away; then Close
		// the cache (Clear + force-drain the deferred queue — no frames run
		// after this, so BeginFrame can never drain it again) and unregister it.
		if a.pictureTex != nil {
			a.pictureTex.Close()
			render.UnregisterPurgeEvictable(a.pictureTex)
			a.pictureTex = nil
		}
		if a.target != nil {
			_ = a.target.Close()
			a.target = nil
		}
	})
	if a.loop != nil {
		a.loop.Stop()
	}
}

// runOnGL runs GL-thread work (warm-up full presents, snapshot readback,
// teardown destroys) on the shared GL thread and waits for it.
//
// Those paths touch the GL context, and the frame-end present paths keep that
// context current on the GL thread (gles UnlockKeepBinding — Impeller model).
// Issued from the UI thread they bind-fail with EGL_BAD_ACCESS (0x3002) and
// every GL call silently no-ops.
func (a *PipelineApp) runOnGL(fn func()) {
	if a == nil || fn == nil {
		return
	}
	if a.loop == nil {
		fn()
		return
	}
	if err := a.loop.RunSync(func() error {
		fn()
		return nil
	}); err != nil {
		fmt.Fprintf(os.Stderr, "embedder: GL-thread work failed: %v\n", err)
	}
}

// SaveSurfacePNG captures the presented back buffer (GL FBO) for diagnostic
// live-surface gates. Unlike SnapshotPath this is the actual presented surface,
// not a full-tree repaint. Must be called while the app is running; the
// readback runs on the GL/raster thread.
func (a *PipelineApp) SaveSurfacePNG(path string) error {
	if a == nil || a.target == nil {
		return errors.New("embedder: no present target")
	}
	var err error
	a.runOnGL(func() {
		data, w, h, ok := a.target.ReadSurfacePixels()
		if !ok {
			err = errors.New("embedder: surface readback unavailable")
			return
		}
		// The render projection maps the app's Y-down origin to GL window
		// coordinates so the FBO read (row 0 = app top) is already top-down;
		// the present path later applies the Y-flip for the window. Do not
		// flip here.
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			copy(img.Pix[y*img.Stride:(y+1)*img.Stride], data[y*w*4:(y+1)*w*4])
		}
		f, e := os.Create(path)
		if e != nil {
			err = e
			return
		}
		defer f.Close()
		err = png.Encode(f, img)
	})
	return err
}

// Run pumps events, ticks animations, builds packets, presents asynchronously.
func (a *PipelineApp) Run() error {
	if a == nil {
		return errors.New("embedder: nil app")
	}
	if a.target == nil {
		if err := a.Open(); err != nil {
			return err
		}
	}
	a.loop.Start()
	defer a.Close()
	if a.opts.OnRunEnd != nil {
		// Registered after Close => runs first (LIFO), before GPU teardown.
		defer a.opts.OnRunEnd()
	}

	w, h := a.host.Size()
	scale := a.host.ScaleFactor()
	if scale <= 0 {
		scale = 1
	}
	vp := rendering.Size{Width: float64(w), Height: float64(h)}

	// Initial layout + optional warm-up full paint (F11).
	if a.pipe.FlushLayout(vp, true) {
		a.layoutFrames.Add(1)
	}
	a.forceFullPresent.Store(3) // first presents after open are always full
	a.firstPresentT0 = time.Now()
	if a.opts.WarmUp {
		// Warm-up is a full paint: it runs on the GL thread like every other
		// present — a full present binds the window surface, and a foreign
		// thread cannot take the context over afterwards (see runOnGL).
		a.runOnGL(a.presentSyncFull)
		a.forceFullPresent.Add(-1) // warm-up covered one buffer, two owed
	}
	// Base-idle discovery (2026-10-25): this unconditional ScheduleFrame
	// after warm-up put the scheduler into a 60Hz continuous frame loop
	// even in ModeIdle with no tickers — a static window burned 14% CPU
	// presenting ~3600 identical frames. On-demand rendering must start
	// from zero demand: the warm-up present itself is the first frame;
	// subsequent frames come from ScheduleFrame calls by tickers/events.
	// (Windows with tickers/animation call ScheduleFrame themselves and
	// are unaffected.)
	if a.sched.Tickers().MayWantFrames() {
		a.ScheduleFrame()
	}

	deadline := time.Time{}
	if a.opts.RunFor > 0 {
		deadline = time.Now().Add(a.opts.RunFor)
	}

	for !a.quit.Load() {
		if !deadline.IsZero() && time.Now().After(deadline) {
			break
		}
		if a.opts.MaxFrames > 0 && a.frames.Load() >= a.opts.MaxFrames {
			break
		}

		timeout := a.sched.WaitTimeout()
		// If tickers active, ensure persistent mode.
		if a.sched.Tickers().HasActive() {
			a.sched.SetMode(scheduler.ModePersistent)
			timeout = a.sched.WaitTimeout()
		}
		// Cap wait by RunFor deadline so IDLE does not block past exit time.
		if !deadline.IsZero() {
			left := time.Until(deadline)
			if left < 0 {
				break
			}
			if timeout < 0 || timeout > left {
				timeout = left
			}
		}

		evs := a.host.WaitEvents(timeout)
		// Pacing baseline follows the live display refresh: re-seed every
		// loop so output/mode changes (e.g. window moved to a 120Hz monitor)
		// update the scheduler baseline. Unknown (0) keeps the last good.
		a.refreshSeeded = a.seedRefreshFromHost() || a.refreshSeeded
		a.processEvents(evs)

		if a.sched.Mode() == scheduler.ModePersistent || a.sched.Tickers().HasActive() {
			a.sched.WaitFramePace(a.host)
		}

		// Advance tickers ONLY when a frame will actually render below: one
		// Tick per presented frame with the display-period dt. Ticking on
		// every loop spin advances sim state twice per frame on multi-wake
		// iterations, so the eye sees doubled steps. Tick sits AFTER the
		// FrameDue gate so skipped iterations never advance animation.
		// Ticker aliveness must NOT imply frame demand: an idle window with
		// a registered ticker (blink pump, HUD budgets) has to cost ~nothing.
		// Frames follow dirtiness (below), explicit ScheduleFrame calls, and
		// tickers that opt into per-frame rendering via FrameWanter.
		// Dirty widgets (blink toggles, input edits, HUD budgets) request
		// their frame here (Flutter markNeedsPaint → scheduleFrame).
		if a.pipe != nil && a.pipe.NeedsFrame() {
			a.ScheduleFrame()
		}
		a.sched.RecomputeMode()

		if !a.sched.Pending() && !a.sched.Tickers().HasActive() {
			continue
		}

		// Window not visible (occluded/minimized): stop rendering entirely —
		// no frames are produced until a visible-again event. The vsync
		// listener may keep stamping, but the frame gate stays closed.
		if a.occluded.Load() || a.minimized.Load() {
			a.sched.ClearPending()
			continue
		}

		// Resize-storm present-mode restore: once no resize has arrived for
		// the calm window, switch the swapchain back to Fifo (vsync). The
		// switch is record-only (applied at the next present boundary).
		if a.lowLatency.Load() && time.Since(a.lastResizeAt) > resizeCalmWindow {
			a.lowLatency.Store(false)
			if a.target != nil {
				a.target.SetVsync(true)
			}
		}

		// Flutter frame-callback gate (non-blocking): render only when a
		// fresh vsync signal arrived or the software interval elapsed since
		// the last rendered frame. Skipping here just re-enters WaitEvents,
		// which keeps the cadence — the frame loop never blocks on vsync.
		//
		// Resize-storm bypass: an unapplied resize (pendingResize) renders
		// IMMEDIATELY, before the vsync gate. The CSD chrome tracks the
		// pointer synchronously (its buffers are rebuilt on every configure),
		// so a vsync-quantized content would visibly trail the title bar
		// during a fast drag; rendering each resize step now keeps the
		// content width in lockstep with the window. pendingResize clears
		// after the frame, so the gate re-closes until the next resize event
		// (no busy spin).
		if !a.sched.FrameDue() && !a.pendingResize {
			continue
		}
		// One Tick per presented frame: gate opened, so sim steps map 1:1
		// to built frames.
		a.sched.Tick()
		if a.sched.FrameWanted() {
			a.ScheduleFrame()
		}

		// Demand gate: skip the expensive build+raster+present unless
		// something needs it. Pending already covers dirtiness (set above
		// from NeedsFrame on the same thread). Overlay windows keep today's
		// behavior — overlay dirtiness is tracked separately.
		if a.opts.Overlay == nil && !a.sched.Pending() &&
			a.forceFullPresent.Load() == 0 && !a.pendingResize {
			continue
		}

		// T2 G4 build-before-place: pipeline full means skip this frame's
		// expensive layout and build entirely and retry next vsync (Flutter
		// Pipeline.Produce fails when full). SubmitLatest would only park in
		// pending — do not waste a build to throw the old one away.
		if a.loop != nil && !a.loop.TryReserve() {
			a.preDrop.Add(1)
			continue
		}
		// T2 G5: UI-only section must never run on the raster thread.
		if a.loop != nil {
			a.loop.AssertUIThread()
		}

		// Layout only if dirty.
		// Apply a deferred resize at the frame boundary, exactly once per
		// frame: the drag storm only records the latest
		// size; the actual relayout happens here so event processing never
		// monopolizes the loop and rendering keeps its pace during the drag.
		// The size used is the CURRENT host size — the same size the content
		// below is laid out and built at — so the swapchain extent matches
		// the rendered content and the window (an acquire is not constantly
		// "outdated" during interactive resize drags).
		w, h = a.host.Size()
		vp = rendering.Size{Width: float64(w), Height: float64(h)}
		resizeScale := a.host.ScaleFactor()
		if resizeScale <= 0 {
			resizeScale = 1
		}
		if a.pendingResize {
			a.pendingResize = false
			// PresentTarget.Resize is record-only: it updates the logical
			// size/context; the wgpu swapchain reconfigure (the expensive part
			// on llvmpipe) runs on the raster thread at the present boundary,
			// serialized with presents — the UI thread never stalls on the
			// surface and never races the raster thread's Configure. The size
			// is the CURRENT host size — the same size the content below is
			// laid out and built at — so the swapchain extent matches the
			// rendered content and the window (an acquire is not constantly
			// "outdated" during interactive resize drags).
			_ = a.target.Resize(w, h, resizeScale)
			if a.pictureTex != nil {
				a.pictureTex.Resize(w, h)
			}
			if a.pipe.FlushLayout(vp, true) {
				a.layoutFrames.Add(1)
			}
			// First storm frame: switch the swapchain to Mailbox/Immediate so
			// content frames present without waiting a Fifo vblank (~16.5ms)
			// per frame — the CSD title bar is a separate subsurface updated
			// per configure, so vsync-quantized content visibly trails it.
			if !a.lowLatency.Swap(true) && a.target != nil {
				a.target.SetVsync(false)
			}
		}
		if a.pipe.FlushLayout(vp, false) {
			a.layoutFrames.Add(1)
		}
		if a.opts.Overlay != nil {
			a.opts.Overlay.Layout(float64(w), float64(h))
		}

		// Present path decision (before consuming paint flags): a retained
		// frame composites the packet recorded on the UI thread, and force
		// frames (first frame / resize / explicit) take that same packet with
		// a full clear + full present — the raster job never walks the live
		// tree. FullPaint-policy frames run the same live walk, but record it
		// into a full-window display list on the UI thread and hand the raster
		// job only that recording (S3); "repaint every frame" semantics probes
		// stay honest because the walk still paints every node every frame.
		force := false
		if a.forceFullPresent.Load() > 0 {
			a.forceFullPresent.Add(-1)
			force = true
		}
		compositeOnly := a.useRetained.Load() && !force && !a.inFullRecovery()
		// Full recovery changes present policy (clear/damage), not the paint
		// path. Keep building the retained packet during resize/recovery too:
		// a packet-less live walk during recovery rasterizes text differently
		// from the steady retained frame (the one-shot coarse-text frame).
		packetPath := a.useRetained.Load()

		t0 := time.Now()
		frameID := a.frameID.Add(1)
		scale = a.host.ScaleFactor()
		if scale <= 0 {
			scale = 1
		}
		if os.Getenv("GPUI_FRAME_DBG") == "1" {
			tw, th, ts := 0, 0, 0.0
			if a.target != nil {
				tw, th = a.target.LogicalSize()
				ts = a.target.Scale()
			}
			fmt.Fprintf(os.Stderr, "GPUI frame=%d host=%dx%d scale=%.3f force=%v comp=%v recovery=%v packet=%v target=%dx%d/%.3f full=%d elapsed=%.1fms\n",
				frameID, w, h, scale, force, compositeOnly, a.inFullRecovery(), packetPath, tw, th, ts, a.forceFullPresent.Load(), time.Since(a.firstPresentT0).Seconds()*1000)
		}
		// R3b compositing-bits flush (Flutter updateCompositingBits runs before
		// paint): propagate needsCompositing bottom-up.
		// E2: boundary / op / measure counts ride the single build walk below
		// (FrameBuildStats) — no separate CountRepaintBoundaries /
		// CountPictureOps / TreeMeasureCacheStats passes. Those helpers stay
		// for other callers.
		a.pipe.UpdateCompositingBits()
		// T2 D14 single-side budget: shared template never mutates; each
		// frame clones its own budget for packet extras plus raster job alone.
		frameBudget := cloneFrameBudget(a.saveBudget)
		pkt, fbStats := rendering.BuildFramePacketWithSaveLayerStats(a.root, frameID, scale, float64(w), float64(h), a.saveStats, frameBudget, a.pipe.LayerCache())
		if os.Getenv("WR_RESIZE_DBG") == "1" {
			fmt.Fprintf(os.Stderr, "DBG frame %d viewport=%dx%d dirty=%v\n", frameID, w, h, pkt.DirtyLayerIDs)
		}
		if m := a.sched.Metrics(); m != nil {
			m.SetBoundaryDiscovery(fbStats.BoundaryCount, fbStats.BoundaryMaxDepth)
			m.SetPictureOpCount(fbStats.PictureOpCount)
			m.SetMeasureCacheStats(fbStats.MeasureHits, fbStats.MeasureMisses)
		}
		if a.opts.Overlay != nil {
			// R8 band-separated dirty observation: sample the main-band
			// dirty count BEFORE AttachToPacket merges overlay ids into
			// DirtyLayerIDs; the overlay portion comes from the mirror list.
			mainDirtyPre := len(pkt.DirtyLayerIDs)
			a.opts.Overlay.AttachToPacket(pkt)
			noteOverlayBandFrame(mainDirtyPre, len(pkt.OverlayDirtyLayerIDs))
		}
		if pkt != nil {
			a.noteDirtyIDs(pkt.DirtyLayerIDs)
		}
		// The packet captured this frame's content on the UI thread, so the
		// paint flags are consumed here and never by the raster job. Only the
		// no-packet fallback live-paints, and it keeps its flags for that walk.
		a.consumePacketPaintFlags(packetPath && pkt != nil)
		// T2 main move: RasterizeDirty (dirty walk plus NeedsRaster clear) plus
		// texture record/replay over the UI-thread recordings (via
		// CompositeFramePacketTextured) now runs inside the raster FrameJob
		// below. The raster job only plays immutable recordings — it never
		// touches live render-tree objects. UI builds the packet and returns to
		// the event loop immediately — never blocks on Present.
		buildMs := time.Since(t0).Seconds() * 1000
		a.sched.Metrics().NoteBuildMs(buildMs)
		if m := a.sched.Metrics(); m != nil {
			// Wave P0: wire cumulative layout/paint flush counters into JSON metrics.
			if a.pipe != nil {
				m.SetLayoutCount(a.pipe.LayoutCount)
				m.SetPaintCount(a.pipe.PaintCount)
			}
			// vsync_source is set honestly by FrameScheduler.WaitFramePace
			// (true only after a successful WaitVSync, else fallback).
		}

		target := a.target
		root := a.root
		pipe := a.pipe
		ov := a.opts.Overlay
		clearR, clearG, clearB, clearA := a.opts.ClearR, a.opts.ClearG, a.opts.ClearB, a.opts.ClearA
		// Steady frames: force=false → PresentWithAuto.
		// full_paint: full tree paint every frame (GPU Clear safe).
		// retained: CompositeOnly paint — only dirty paths; LoadOpLoad keeps static.
		// Warm-up / resize / open: force=true → full clear + full paint.
		metrics := a.sched.Metrics()
		if metrics != nil && metrics.PresentPolicy() == "" {
			metrics.SetPresentPolicy(scheduler.PresentPolicyRetained)
		}
		dbgOn := a.debugRepaint.Load()
		dbgAccum := &a.debugRepaintDraws
		if os.Getenv("WR_RESIZE_DBG") == "1" {
			fmt.Fprintf(os.Stderr, "DBG frame %d comp=%v force=%v recov=%v\n", frameID, compositeOnly, force, a.inFullRecovery())
		}
		// FullPaint frames record their whole display list here, on the thread
		// that owns the tree. The raster job then only clears (force frames)
		// and replays immutable commands — it never walks live RenderObjects,
		// so clearPaintDirty/NeedsPaint/boundary-cache state stay UI-thread
		// confined (Flutter model: UI records, raster executes).
		var frameDraws, frameVisits int64
		opts := paintPresentTreeOpts{
			debugRepaint:  dbgOn,
			debugDraws:    &frameDraws,
			paintVisits:   &frameVisits,
			compositeOnly: compositeOnly,
			layerStats:    a.saveStats,
			layerBudget:   frameBudget,
		}
		var frameRec *recording.Recording
		var frameBoundary boundaryFrameSnap
		if !packetPath {
			frameRec, frameBoundary = recordFullFrame(pipe, root, ov, w, h, scale, force, compositeOnly, opts)
		}
		// Retained textured path: texture-cache frame reset moved into the
		// raster job (T2: UI never touches pictureTex; raster serializes
		// EndFrame and BeginFrame with record and composite, so per-frame
		// counters cannot be clobbered by a UI running ahead).
		// Force frames (bootstrap/resize) paint the whole tree directly and do
		// NOT clear the texture cache: layer views survive a resize (each entry
		// rebuilds itself on size mismatch) and unchanged layers blit their old
		// texture on the next retained frame. Clearing here would force a full
		// 58-layer re-record wave per resize step while dragging — re-record
		// frames stall 60ms–1.5s because every layer submits independently.
		jobFrameID := a.frameID.Load()
		fr := &rasterFrameState{
			jobFrameID: jobFrameID, pkt: pkt, packetPath: packetPath,
			target: target, pipe: pipe, root: root, ov: ov,
			clearR: clearR, clearG: clearG, clearB: clearB, clearA: clearA,
			force: force, frameRec: frameRec, frameBoundary: frameBoundary,
			opts: opts, frameDraws: &frameDraws, frameVisits: &frameVisits,
			dbgAccum: dbgAccum, metrics: metrics,
		}
		job := raster.FrameJob{
			Run: func() error {
				return a.runRasterFrame(fr)
			},
		}
		// Async: never block UI on Present.
		if os.Getenv("HITCH_DIAG") == "1" {
			HitchSpanMark(jobFrameID, "submit")
		}
		a.submitted.Add(1)
		if !a.loop.SubmitLatest(job) {
			// Backpressure parked in pending (threw unstarted old, kept new).
			a.coalesceDrop.Add(1)
		}
		a.sched.ClearPending()
		// Keep scheduling while a ticker wants per-frame rendering
		// (animations; legacy default). Registered-but-quiet pumps (blink,
		// HUD budgets) must not re-arm frames by themselves.
		if a.sched.FrameWanted() {
			a.ScheduleFrame()
		}
		a.sched.RecomputeMode()
	}

	if a.opts.SnapshotPath != "" {
		a.snapshotFinalFrame()
	}
	if err := a.oom.runErr(); err != nil {
		return err
	}
	return nil
}

// PaintPresentTree draws the RO tree into dc for window/GPU present.
//
//	force=true → full-surface clear + full tree paint; MarkFullRedraw (bootstrap/resize).
//	force=false → no UI-side full clear; still **full tree paint** (CompositeOnly=false).
//
// Steady retained frames go through PaintPresentTreeCompositeOnly +
// PresentWithAuto damage (LoadOpLoad keeps clean pixels); force frames use the
// full path. Partial CompositeOnly without damage present (GPU full Clear) is
//
// Layer-tree Present walk: scene.CompositeToContext / PaintPresentLayerTree.
func PaintPresentTree(dc *render.Context, pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, cr, cg, cb, ca float64, force bool) {
	paintPresentTree(dc, pipe, root, ov, cr, cg, cb, ca, force, false /* compositeOnly */)
}

// PaintPresentTreeCompositeOnly is the experimental partial-paint path:
// force=false uses FlushPaint CompositeOnly (skip clean boundaries). Safe on CPU
// pixmap tests; **unsafe** as default GPU window present until layer textures
// exist (LoadOpClear drops skipped content). Prefer PaintPresentTree for apps.
func PaintPresentTreeCompositeOnly(dc *render.Context, pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, cr, cg, cb, ca float64, force bool) {
	paintPresentTree(dc, pipe, root, ov, cr, cg, cb, ca, force, true)
}

// paintPresentTreeOpts optional flags from PipelineApp (debug repaint / retained).
type paintPresentTreeOpts struct {
	debugRepaint  bool
	debugDraws    *int64 // optional: accumulate debug repaint draws (R12b)
	paintVisits   *int64 // per-frame node visits; nil = no count
	compositeOnly bool
	layerStats    *rendering.SaveLayerStats
	layerBudget   *rendering.SaveLayerBudget
}

// snapshotPaintOpts mirrors the evidence-relevant flags of a live present.
// SnapshotPath repaints the final frame into the readback context; without the
// debug flag an R12b evidence PNG silently loses the magenta live-paint overlay
// and on/off snapshots become indistinguishable. debugDraws stays nil so the
// snapshot repaint does not inflate the cumulative live-repaint counter.
func (a *PipelineApp) snapshotPaintOpts() paintPresentTreeOpts {
	if a == nil {
		return paintPresentTreeOpts{}
	}
	return paintPresentTreeOpts{
		debugRepaint: a.debugRepaint.Load(),
		layerStats:   a.saveStats,
		layerBudget:  a.saveBudget,
	}
}

// consumePacketPaintFlags clears live dirty flags when this frame's content is
// already captured in the packet built on the UI thread, so the raster job
// never reads or clears RenderObject flags. A frame without a packet falls back
// to the live walk and must keep its flags until that walk runs.
func (a *PipelineApp) consumePacketPaintFlags(packetPath bool) {
	if a == nil || a.pipe == nil || !packetPath {
		return
	}
	a.pipe.ConsumeNeedsPaint()
}

func paintPresentTree(dc *render.Context, pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, cr, cg, cb, ca float64, force, compositeOnly bool) {
	paintPresentTreeWithOpts(dc, pipe, root, ov, cr, cg, cb, ca, force, compositeOnly, paintPresentTreeOpts{})
}

func paintPresentTreeWithOpts(dc *render.Context, pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, cr, cg, cb, ca float64, force, compositeOnly bool, opts paintPresentTreeOpts) {
	if dc == nil || pipe == nil || root == nil {
		return
	}
	if force {
		dc.SetRGBA(cr, cg, cb, ca)
		dc.DrawRectangle(0, 0, float64(dc.Width()), float64(dc.Height()))
		_ = dc.Fill()
		dc.MarkFullRedraw()
	}
	publishBoundaryFrame(walkPresentTree(dc, dc.DeviceScale(), pipe, root, ov, force, compositeOnly, opts))
}

// walkPresentTree runs the paint walk against any Canvas target: a live
// *render.Context (warm-up / snapshot) or a display-list recorder (FullPaint
// frames, recorded on the UI thread). All render-tree access — needs-paint
// flags, boundary cache, layer budget/stats — happens here, on the owning
// thread; nothing is deferred to the raster thread.
func walkPresentTree(canvas render.Canvas, scale float64, pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, force, compositeOnly bool, opts paintPresentTreeOpts) boundaryFrameSnap {
	pc := rendering.NewPaintContext(canvas, scale)
	if opts.layerBudget != nil {
		opts.layerBudget.Reset()
	}
	pc.LayerBudget = opts.layerBudget
	pc.LayerStats = opts.layerStats
	// reuse PipelineOwner's long-lived Picture cache so clean boundaries
	// skip re-record across frames (Replay still draws — GPU Clear safe).
	cache := pipe.BoundaryCache()
	if cache == nil {
		cache = rendering.NewBoundaryCache()
	}
	pc.BoundaryCache = cache
	pc.UseBoundaryCache = true
	pc.DebugRepaint = opts.debugRepaint
	pc.DebugRepaintDraws = opts.debugDraws
	if opts.paintVisits != nil {
		pc.PaintVisits = opts.paintVisits
	}
	cache.BeginFrame()
	// force clear path always full-paints; steady path full-paints unless
	// compositeOnly (test/Retained experiment).
	paintForce := force || !compositeOnly
	pipe.FlushPaint(pc, paintForce)
	if ov != nil {
		ov.Paint(pc)
	}
	// Per-frame boundary stats for metrics pickup (NoteBoundaryFrame).
	st := cache.Stats()
	return boundaryFrameSnap{
		Rerecord:      st.FrameRerecord,
		Skip:          st.FrameSkip,
		ShellRerecord: st.FrameShellRerecord,
		ShellSkip:     st.FrameShellSkip,
	}
}

func publishBoundaryFrame(snap boundaryFrameSnap) {
	lastBoundaryFrame.Store(snap)
}

// recordFullFrame paints the whole tree into a display list on the calling
// (UI) thread. FullPaint keeps its "repaint every frame" semantics — every
// node paints, dirty boundaries re-record, clean ones replay — but the result
// is an immutable Recording; the raster thread only executes it and never
// reads or clears live RenderObject state.
func recordFullFrame(pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, w, h int, scale float64, force, compositeOnly bool, opts paintPresentTreeOpts) (*recording.Recording, boundaryFrameSnap) {
	if pipe == nil || root == nil {
		return nil, boundaryFrameSnap{}
	}
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	rec := recording.NewRecorder(w, h)
	rec.SetDeviceScale(scale)
	snap := walkPresentTree(rec, scale, pipe, root, ov, force, compositeOnly, opts)
	return rec.FinishRecording(), snap
}

// presentRecordedFrame clears (when force) and replays a UI-thread display
// list. Damage is tracked by the replayed draw commands exactly as the live
// walk tracked it, so PresentWithAuto keeps reporting full-surface damage for
// FullPaint frames.
func presentRecordedFrame(target *render.PresentTarget, rec *recording.Recording, cr, cg, cb, ca float64, force bool, snap boundaryFrameSnap) (render.PresentOutcome, error) {
	if target == nil || rec == nil {
		return render.PresentOutcome{}, errors.New("embedder: presentRecordedFrame nil")
	}
	dc := target.Context()
	if dc == nil {
		return render.PresentOutcome{}, errors.New("embedder: presentRecordedFrame no context")
	}
	publishBoundaryFrame(snap)
	draw := func(d *render.Context) {
		if force {
			d.SetRGBA(cr, cg, cb, ca)
			d.DrawRectangle(0, 0, float64(d.Width()), float64(d.Height()))
			_ = d.Fill()
			d.MarkFullRedraw()
		}
		_ = rec.Playback(recording.NewCanvasBackend(d))
	}
	if force {
		err := target.PresentWith(draw)
		return target.LastPresentOutcome(), err
	}
	return target.PresentWithAuto(draw)
}

// PaintPresentLayerTree clears (when force) then composites a retained layer
// tree via scene.CompositeToContext. Use when the frame is already recorded into
// PictureLayers (tests / future PipelineApp packet path).
func PaintPresentLayerTree(dc *render.Context, root scene.Layer, cr, cg, cb, ca float64, force bool) scene.CompositeStats {
	if dc == nil {
		return scene.CompositeStats{}
	}
	if force {
		dc.SetRGBA(cr, cg, cb, ca)
		dc.DrawRectangle(0, 0, float64(dc.Width()), float64(dc.Height()))
		_ = dc.Fill()
		dc.MarkFullRedraw()
	}
	return scene.CompositeToContext(root, dc)
}

// DamageAreaLogical returns the area (px²) of dc.FrameDamageUnion in logical pixels.
func DamageAreaLogical(dc *render.Context) int64 {
	if dc == nil {
		return 0
	}
	u := dc.FrameDamageUnion()
	if u.Empty() {
		return 0
	}
	return int64(u.Dx()) * int64(u.Dy())
}

// GPU LoadOpLoad + per-rect scissor) instead of live FlushPaint. Dirty layer
// bounds become TrackDamageRect entries so PresentWithAuto reports a damage
// plan (damage_union / damage_multi) far smaller than the surface.
//
// Degrades to the plain present path when the packet/target is unavailable or
// textures cannot be created (no GPU) — frame content stays correct, damage
// reporting is honest (falls back to vector replay + MSAA full clear).
func presentPacketTextured(target *render.PresentTarget, pkt *scene.FramePacket, a *PipelineApp, cr, cg, cb, ca float64, force bool, opts paintPresentTreeOpts) (render.PresentOutcome, error) {
	if target == nil || pkt == nil || a == nil || a.pipe == nil {
		return render.PresentOutcome{}, errors.New("embedder: presentPacketTextured nil")
	}
	dc := target.Context()
	if dc == nil {
		return render.PresentOutcome{}, errors.New("embedder: presentPacketTextured no context")
	}
	// The retained path's SaveLayer budget was spent while recording on the
	// UI thread (each frame builds from a fresh cloneFrameBudget); this job
	// only replays immutable recordings and never paints live objects, so it
	// must not touch any budget — resetting one here would race the UI thread.
	tex := a.pictureTex
	if tex == nil {
		tex = scene.NewPictureTextureCache(dc, 0)
		a.pictureTex = tex
	}
	// Size the texture LRU to the current frame's cacheable layer working
	// set (never shrinks). The default cap of 64 thrashes on dense scenes:
	// every eviction forces an offscreen re-record next frame (C4 measured
	// ~123 re-records/frame at 83ms raster with a 200+ layer shell+body+
	// overlay tree). +25% headroom absorbs transient scroll in/out layers.
	// Publish the live key set so eviction can never victimize an in-tree
	// layer (a live layer not yet blitted this frame looks "old" mid-phase-1).
	liveKeys, liveCount := scene.CollectCacheableKeys(pkt)
	tex.EnsureCapacity(liveCount + liveCount/4 + 16)
	tex.SetLiveKeys(liveKeys)
	// Remember the packet this job composites. Raster-thread confined like
	// pictureTex (only serialized FrameJobs write it), so RetainedSnapshot can
	// replay the exact content that reached the screen without a lock.
	a.lastTexturedPkt = pkt
	// The damage-slice repaint writes the window clear color as its backdrop
	// (Flutter partial-repaint backdrop semantics); force frames clear with
	// the same RGBA below. Raster-thread confined like the cache itself.
	tex.SetSliceBackdrop(cr, cg, cb, ca)
	var st scene.TexturedStats
	draw := func(d *render.Context) {
		// Force frames (first frame, resize, recovery) own the whole surface:
		// clear then composite every layer. Steady retained frames do not clear
		// (LoadOpLoad keeps the previous pixels) and present by damage only.
		if force {
			d.SetRGBA(cr, cg, cb, ca)
			d.DrawRectangle(0, 0, float64(d.Width()), float64(d.Height()))
			_ = d.Fill()
			d.MarkFullRedraw()
		}
		st = scene.CompositeFramePacketTextured(pkt, d, tex)
		if os.Getenv("WR_DAMAGE_DBG") == "1" {
			for _, r := range st.DamageRects {
				fmt.Fprintf(os.Stderr, "DMG %v\n", r)
			}
		}
		lastFiltersApplied.Store(int64(st.FiltersApplied))
		lastTexturePaint.Store(texturePaintSnap{
			Painted: int64(st.TexturesPainted),
			Missed:  int64(st.TexturesMissed),
		})
		for _, r := range st.DamageRects {
			// Dirty layer geometry → damage rects (logical coords; dc scales
			// to physical via deviceScale). Overlay-band dirties share the
			// union path.
			d.TrackDamageRect(r)
		}
		// Boundary metrics: texture re-record = rerecord, cached blit = skip.
		// Shell partitioning: shell-tagged BoundaryLayers report their
		// skip/rerecord via TexturedStats so a scrolling body proves the
		// shell textures never re-record under the retained path too.
		lastBoundaryFrame.Store(boundaryFrameSnap{
			Rerecord:      tex.FrameRerecord.Load(),
			Skip:          tex.FrameSkip.Load(),
			ShellRerecord: st.ShellRerecord,
			ShellSkip:     st.ShellSkip,
		})
		// No live-paint consume here: the UI thread already consumed the
		// paint flags when it built this packet (see Run). Touching them
		// from this raster job would race UI event handling.
	}
	var out render.PresentOutcome
	var err error
	if force {
		err = target.PresentWith(draw)
		out = target.LastPresentOutcome()
	} else {
		out, err = target.PresentWithAuto(draw)
	}
	snap := compositeSnap{
		LayersVisited: int64(st.LayersVisited),
		LayersCulled:  int64(st.LayersCulled),
		BlitsIssued:   int64(st.BlitsIssued),
		FullReason:    target.LastCompositeFullReason(),
	}
	a.lastComposite.Store(snap)
	if a.sched != nil {
		if m := a.sched.Metrics(); m != nil {
			m.SetCompositeStats(snap.LayersVisited, snap.LayersCulled, snap.BlitsIssued, snap.FullReason)
		}
	}
	return out, err
}

func SurfaceAreaLogical(dc *render.Context) int64 {
	if dc == nil {
		return 0
	}
	return int64(dc.Width()) * int64(dc.Height())
}

func presentTreeOpts(target *render.PresentTarget, pipe *rendering.PipelineOwner, root rendering.RenderObject, ov *overlay.State, cr, cg, cb, ca float64, force bool, opts paintPresentTreeOpts) (render.PresentOutcome, error) {
	if target == nil || pipe == nil || root == nil {
		return render.PresentOutcome{}, errors.New("embedder: presentTree nil")
	}
	// force always full-paints; retained steady uses opts.compositeOnly.
	co := opts.compositeOnly && !force
	draw := func(dc *render.Context) {
		paintPresentTreeWithOpts(dc, pipe, root, ov, cr, cg, cb, ca, force, co, opts)
	}
	if force {
		err := target.PresentWith(draw)
		return target.LastPresentOutcome(), err
	}
	return target.PresentWithAuto(draw)
}

// inFullRecovery mirrors PresentTarget.InFullRecovery for the compositeOnly
// decision (lock-protected; same effective thread as target.Resize).
func (a *PipelineApp) inFullRecovery() bool {
	return a.target != nil && a.target.InFullRecovery()
}

// noteOSPresentStats samples the target's cumulative OS-present counters and
// the retained-path texture-record byte total into metrics. Called on the
// raster thread after each real present (the swapchain counters were just
// advanced by that present); idle frames present nothing and change nothing.
func (a *PipelineApp) noteOSPresentStats(target *render.PresentTarget) {
	m := a.sched.Metrics()
	if m == nil {
		return
	}
	if target != nil {
		if p, f := target.OSPresentStats(); p > 0 || f > 0 {
			m.SetOSPresentStats(p, f)
		}
	}
	if tex := a.PictureTextures(); tex != nil {
		m.SetTextureRecordBytes(int64(tex.RecordedBytes()))
	}
}

func (a *PipelineApp) presentSyncFull() {
	if a.target == nil {
		return
	}
	var frameDraws int64
	opts := paintPresentTreeOpts{debugRepaint: a.debugRepaint.Load(), debugDraws: &frameDraws, layerStats: a.saveStats, layerBudget: a.saveBudget}
	_, _ = presentTreeOpts(a.target, a.pipe, a.root, a.opts.Overlay, a.opts.ClearR, a.opts.ClearG, a.opts.ClearB, a.opts.ClearA, true, opts)
	a.debugRepaintDraws.Add(frameDraws)
	a.noteOSPresentStats(a.target)
	// Warm-up full paint also produces boundary/shell cache stats (its very
	// first Store is the cold shell record R21 must report honestly).
	if m := a.sched.Metrics(); m != nil {
		rr, sk := LastBoundaryFrame()
		m.NoteBoundaryFrame(rr, sk)
		srr, ssk := LastShellBoundaryFrame()
		m.NoteShellBoundaryFrame(srr, ssk)
		if bind, items := rendering.LastVirtualBind(); bind > 0 || items > 0 {
			m.SetVirtualBind(bind, items)
		}
		m.SetScrollRerecord(rendering.ScrollRerecordTotal())
		m.SetCacheBudget(a.cacheEntryCount(), a.cacheEvictions())
		m.SetBudgetRefusals(a.cacheBudgetRefusals())
		if a.saveStats != nil {
			al, rj := a.saveStats.Allow.Load(), a.saveStats.Reject.Load()
			m.NoteSaveLayer(al-a.lastSaveAllow, rj-a.lastSaveReject)
			a.lastSaveAllow, a.lastSaveReject = al, rj
		}
	}
	a.frames.Add(1)
	a.presents.Add(1)
	a.recordFirstPresent()
}

// recordFirstPresent publishes the H-family first-present observation exactly
// once: wall ms from Open, whether the warm-up full paint ran, and the
// pipe paint count at that moment (>0 = first frame has content). The first
// caller wins; later frames are ignored.
func (a *PipelineApp) recordFirstPresent() {
	if a == nil || a.firstPresentRecorded.Swap(true) {
		return
	}
	ms := 0.0
	if !a.firstPresentT0.IsZero() {
		ms = time.Since(a.firstPresentT0).Seconds() * 1000
	}
	if m := a.sched.Metrics(); m != nil {
		var paintCount int64
		if p := a.pipe; p != nil {
			paintCount = p.PaintCount
		}
		m.SetFirstPresent(ms, a.opts.WarmUp, paintCount)
	}
}

// HitTestPointer runs overlay-first then main hit testing (logical coords).
func (a *PipelineApp) HitTestPointer(x, y float64) (overlay.Band, rendering.RenderObject, *overlay.Entry) {
	if a == nil {
		return overlay.BandNone, nil, nil
	}
	return overlay.HitTestStack(a.root, a.opts.Overlay, rendering.Point{X: x, Y: y})
}

// InvalidateBoundaryCache drops all Picture-backed boundary caches.
// Call after programmatic size/DPR changes that do not go through EventResize.
func (a *PipelineApp) InvalidateBoundaryCache() {
	if a == nil || a.pipe == nil {
		return
	}
	if cache := a.pipe.BoundaryCache(); cache != nil {
		cache.Clear()
	}
	if tex := a.PictureTextures(); tex != nil {
		tex.Clear()
	}
	a.cacheInvalidations.Add(1)
	if a.root != nil {
		a.root.MarkNeedsPaint()
	}
	a.forceFullPresent.Store(3)
	a.ScheduleFrame()
}

// CacheInvalidations returns the cumulative number of programmatic
// boundary-cache invalidations.
func (a *PipelineApp) CacheInvalidations() int64 {
	if a == nil {
		return 0
	}
	return a.cacheInvalidations.Load()
}

// processEvents handles one WaitEvents batch: router-owned input events,
// lifecycle latches, close requests, and raw Resize/Expose/ResizeSync.
func (a *PipelineApp) processEvents(evs []platform.Event) {
	for _, ev := range evs {
		// Resize/Expose/ResizeSync keep raw handling below (relayout and
		// frame scheduling); the rest goes through the router (dedicated
		// paths for pointer/key/text/IME, OnEvent observer for window
		// Move/Scale/Focus/StateChanged/Drop/Drag/Touch/Device/Stylus/Modifiers).
		if os.Getenv("GPUI_FRAME_DBG") == "1" && (ev.Type == platform.EventPointer || ev.Type == platform.EventKey || ev.Type == platform.EventResize) {
			fmt.Fprintf(os.Stderr, "GPUI input type=%v pointer=%v key=%d x=%.1f y=%.1f resize=%dx%d scale=%.3f scroll=(%.3f,%.3f)\n",
				ev.Type, ev.Pointer, ev.KeyCode, ev.X, ev.Y, ev.Width, ev.Height, ev.Scale, ev.ScrollX, ev.ScrollY)
		}
		if a.input != nil && (ev.Type == platform.EventPointer || ev.Type == platform.EventKey || ev.Type == platform.EventIME ||
			ev.Type == platform.EventTouch || ev.Type == platform.EventStateChanged ||
			ev.Type == platform.EventMove || ev.Type == platform.EventScale ||
			ev.Type == platform.EventFocus || ev.Type == platform.EventDrop ||
			ev.Type == platform.EventDragEnter || ev.Type == platform.EventDragOver || ev.Type == platform.EventDragLeave ||
			ev.Type == platform.EventDeviceAdded || ev.Type == platform.EventDeviceRemoved ||
			ev.Type == platform.EventStylus || ev.Type == platform.EventModifiersChanged) {
			// Minimized must still reach the lifecycle latch even when
			// the router owns the event: the router forwards to
			// observers, the latch stops/resumes frame demand.
			if ev.Type == platform.EventStateChanged {
				a.handleLifecycle(input.FromPlatform(ev, input.Modifiers{}))
			}
			// G9: stamp every routed input sample with a stream number so
			// raster completion can measure input-to-present frames.
			if ev.Type == platform.EventPointer || ev.Type == platform.EventKey || ev.Type == platform.EventTouch {
				a.NoteInputEvent()
			}
			a.input.RoutePlatform(ev)
			continue
		}
		if a.opts.OnEvent != nil {
			a.opts.OnEvent(ev)
		}
		if ev.Type == platform.EventCloseRequested && a.opts.CloseRequested != nil && !a.opts.CloseRequested() {
			continue
		}
		if EventQuits(ev) {
			a.quit.Store(true)
			continue
		}
		// Forwarded to the router as well so OnEvent observers see them.
		// StateChanged joins the trio for the minimized latch.
		if unified := input.FromPlatform(ev, input.Modifiers{}); unified.Kind == input.KindOccluded ||
			unified.Kind == input.KindHidden || unified.Kind == input.KindFramePresented ||
			unified.Kind == input.KindStateChanged {
			a.handleLifecycle(unified)
			if a.input != nil {
				a.input.Route(unified)
			}
			continue
		}
		switch ev.Type {
		case platform.EventResize:
			if ev.Width > 0 && ev.Height > 0 {
				sc := ev.Scale
				if sc <= 0 {
					sc = a.host.ScaleFactor()
				}
				// Coalesced WM resize requests repeat the final size many
				// times while dragging; a full relayout + full present per
				// request collapses fps (measured ~4x on X11/Mutter). Skip
				// requests where neither size nor DPR actually changed.
				if ev.Width == a.lastResizeW && ev.Height == a.lastResizeH && sc == a.lastResizeScale {
					continue
				}
				// Boundary Pictures survive a pure size change: tryReplay
				// re-checks each boundary's current size and content
				// fingerprint (boundary_cache.go) and only mismatches
				// re-record. DPR change is the exception (physical pixels
				// differ → old textures stale) → invalidate then.
				if sc != a.lastResizeScale {
					if cache := a.pipe.BoundaryCache(); cache != nil {
						cache.Clear()
					}
				}
				a.lastResizeW, a.lastResizeH = ev.Width, ev.Height
				a.lastResizeScale = sc
				if os.Getenv("WR_RESIZE_DBG") == "1" {
					fmt.Fprintf(os.Stderr, "DBG ev resize %dx%d sc=%v\n", ev.Width, ev.Height, sc)
				}
				// Defer the actual relayout to the render frame boundary:
				// a resize drag storm floods ConfigureNotify events; applying
				// each one synchronously here would monopolize the event
				// loop. One application per rendered frame tracks the latest
				// size while keeping frame pacing (the frame boundary reads
				// the current host size, so the swapchain is sized to the
				// window, not to a stale event).
				a.pendingResize = true
				a.lastResizeAt = time.Now()
				a.ScheduleFrame()
				if a.input != nil {
					a.input.Route(input.FromPlatform(ev, input.Modifiers{}))
				}
			}
		case platform.EventExpose:
			// Damage/full present redraws on demand. Reacting to every Expose
			// after Present causes a busy loop on X11.
			if !a.sched.Pending() {
				a.ScheduleFrame()
			}
		case platform.EventResizeSync:
			// Flutter/Skia: the WM's resize-sync request is a promise to
			// deliver a painted frame; schedule one now (the counter
			// advances when the frame is presented via FrameSync).
			// Forwarded to the router as well so KindResizeSync observers fire.
			if !a.sched.Pending() {
				a.ScheduleFrame()
			}
			if a.input != nil {
				a.input.Route(input.FromPlatform(ev, input.Modifiers{}))
			}
		}
	}
}

// snapshotFinalFrame repaints the tree into the offscreen context and writes
// the PNG snapshot (AA/pixel verification path), then stops the frame loop.
func (a *PipelineApp) snapshotFinalFrame() {
	// Final-frame snapshot (AA/pixel verification): xwd reads the X11 backing
	// store which can lag/diverge from composited GPU content, and window
	// presents are zero-readback (the context pixmap stays stale after
	// FlushGPUWithView + EndFrame releases the view). Drain the raster loop,
	// repaint the tree into the same context (the offscreen nil-view flush
	// path reads back into the pixmap with the same GPU session/MSAA), then
	// SavePNG the CPU pixmap.
	if a.opts.SnapshotPath != "" {
		// Snapshot repaint + readback run on the GL thread, queued behind
		// every present already submitted (RunSync): the readback needs the
		// context current, and it is current there. Stopping the loop first and
		// painting from the UI thread would bind-fail (0x3002) and silently
		// return a stale pixmap.
		a.runOnGL(func() {
			if a.target == nil {
				fmt.Fprintf(os.Stderr, "snapshot: target unavailable (window closed before snapshot): %s\n", a.opts.SnapshotPath)
				return
			}
			dc := a.target.Context()
			if dc == nil {
				fmt.Fprintf(os.Stderr, "snapshot: context unavailable: %s\n", a.opts.SnapshotPath)
				return
			}
			dc.BeginFrame()
			// Snapshot repaint must honor the same per-frame SaveLayer
			// budget/stats as loop frames — otherwise the captured "final
			// frame" diverges from what actually presented (C6: budgetless
			// repaint wrongly allowed the second offscreen group).
			paintPresentTreeWithOpts(dc, a.pipe, a.root, a.opts.Overlay,
				a.opts.ClearR, a.opts.ClearG, a.opts.ClearB, a.opts.ClearA, true, false,
				a.snapshotPaintOpts())
			if err := dc.SavePNG(a.opts.SnapshotPath); err != nil {
				fmt.Fprintf(os.Stderr, "snapshot: %v\n", err)
			} else {
				fmt.Fprintf(os.Stderr, "snapshot: %s\n", a.opts.SnapshotPath)
			}
		})
		a.loop.Stop() // snapshot taken: this window presents no more frames
	}
}

// rasterFrameState carries the per-frame UI-thread state handed to the async
// raster job (the job only plays immutable recordings and never touches live
// render-tree objects).
type rasterFrameState struct {
	jobFrameID                     uint64
	pkt                            *scene.FramePacket
	packetPath                     bool
	target                         *render.PresentTarget
	pipe                           *rendering.PipelineOwner
	root                           rendering.RenderObject
	ov                             *overlay.State
	clearR, clearG, clearB, clearA float64
	force                          bool
	frameRec                       *recording.Recording
	frameBoundary                  boundaryFrameSnap
	opts                           paintPresentTreeOpts
	frameDraws                     *int64
	frameVisits                    *int64
	dbgAccum                       *atomic.Int64
	metrics                        *scheduler.MetricsStore
}

// runRasterFrame executes one frame on the raster thread: dirty rasterize,
// retained composite/present, frame-sync notify, metrics, and OOM exit.
func (a *PipelineApp) runRasterFrame(fr *rasterFrameState) error {
	// T2 G5: raster-only section asserts its thread.
	if a.loop != nil {
		a.loop.AssertRasterThread()
	}
	if os.Getenv("HITCH_DIAG") == "1" {
		HitchSpanMark(fr.jobFrameID, "run_start")
	}
	// T2 G10 raster stamps: bracket draw and present on this thread
	// (build stamps were taken on UI at BuildPacket; T1 left these
	// zero until wired here).
	if fr.pkt != nil {
		fr.pkt.MarkRasterBegin()
	}
	// T2 main move: dirty walk plus NeedsRaster clear on raster only
	// (D2/D12 single writer — UI never touches NeedsRaster now,
	// shared layers stay read-only except here, serialized).
	var stats scene.RasterStats
	if fr.pkt != nil {
		stats = scene.RasterizeDirty(fr.pkt)
		a.noteRasterStats(stats)
	}
	if m := a.sched.Metrics(); m != nil {
		m.SetRasterLayerCount(int64(stats.RasterLayerCount))
		m.SetFilterLayerCount(lastFiltersApplied.Load())
	}
	// Per-frame texture-cache reset for the retained path,
	// serialized here with the composite below (see above).
	if fr.packetPath && fr.pkt != nil && a.pictureTex != nil && fr.target != nil {
		a.pictureTex.EndFrame()
	}
	var out render.PresentOutcome
	var err error
	// X12 fault-injection seam (GPUI_FAULT_OOM="after:count"):
	// substitute a synthetic OOM-class error for this submit so
	// the real Note→threshold→quit→RunErr chain is exercised in
	// tests (X12 was previously stub-only). Default off.
	fault := gpuFaultOOM.injectOOM(a.submitted.Load())
	if fault != nil {
		err = fault
		out = render.PresentOutcome{}
	} else if fr.packetPath && fr.pkt != nil {
		// Retained frame: composite the UI-thread recording. Force
		// retained frames clear first and present the full surface
		// (see presentPacketTextured); either way the raster job
		// never reads or clears RenderObject state.
		out, err = presentPacketTextured(fr.target, fr.pkt, a, fr.clearR, fr.clearG, fr.clearB, fr.clearA, fr.force, fr.opts)
	} else if fr.frameRec != nil {
		// FullPaint frame: replay the display list recorded on the
		// UI thread (see recordFullFrame).
		out, err = presentRecordedFrame(fr.target, fr.frameRec, fr.clearR, fr.clearG, fr.clearB, fr.clearA, fr.force, fr.frameBoundary)
	} else {
		out, err = presentTreeOpts(fr.target, fr.pipe, fr.root, fr.ov, fr.clearR, fr.clearG, fr.clearB, fr.clearA, fr.force, fr.opts)
	}
	// FrameSync (X11 _NET_WM_SYNC_REQUEST): the counter must advance
	// only when a frame was actually presented — the compositor
	// unstretches on the counter, so advancing it on submit
	// (while the raster thread is still rendering a previous size)
	// would release the stretched placeholder against stale
	// content. The X property write itself is deferred to the
	// event pump thread (Xlib is not thread-safe).
	if err == nil {
		if fs, ok := a.host.(platform.FrameSync); ok {
			fs.NotifyFrameDrawn(out.Idle)
		}
		// Compositor frame-presented notice (块2): request the
		// next "frame shown" notice so pacing follows the display
		// server instead of a client-side waiter. No demand → no
		// next frame → no next request → fully idle (块1).
		if fn := platform.HostFrameNotifier(a.host); fn != nil {
			fn.RequestFrameNotify()
		}
	}
	if *fr.frameDraws > 0 {
		fr.dbgAccum.Add(*fr.frameDraws)
	}
	if fr.metrics != nil {
		// Boundary/shell/save-stats accumulation does not depend on a
		// resolved PresentTarget: bootstrap warm-up frames paint into
		// the surface but may not have issued a present yet. Sampling
		// here keeps the very first cold shell record honest.
		rr, sk := LastBoundaryFrame()
		fr.metrics.NoteBoundaryFrame(rr, sk)
		srr, ssk := LastShellBoundaryFrame()
		fr.metrics.NoteShellBoundaryFrame(srr, ssk)
		if bind, items := rendering.LastVirtualBind(); bind > 0 || items > 0 {
			fr.metrics.SetVirtualBind(bind, items)
		}
		fr.metrics.SetScrollRerecord(rendering.ScrollRerecordTotal())
		fr.metrics.SetCacheBudget(a.cacheEntryCount(), a.cacheEvictions())
		fr.metrics.SetBudgetRefusals(a.cacheBudgetRefusals())
		if a.saveStats != nil {
			al, rj := a.saveStats.Allow.Load(), a.saveStats.Reject.Load()
			fr.metrics.NoteSaveLayer(al-a.lastSaveAllow, rj-a.lastSaveReject)
			a.lastSaveAllow, a.lastSaveReject = al, rj
		}
		// R16 H-family: first loop present (warm-up path already
		// recorded). Idle plans present nothing: do not let one
		// publish a first-present timestamp.
		if a.presents.Load() == 0 && !out.Idle {
			a.recordFirstPresent()
		}
	}
	if fr.metrics != nil && fr.target != nil {
		mode := out.Mode.String()
		area := fr.target.LastDamageAreaPx()
		fr.metrics.NotePresentOutcome(mode, area)
		fr.metrics.SetPaintVisits(*fr.frameVisits)
		a.noteDamage(area, fr.target.LastDamageRectSumPx(), mode)
		// Dirty-region P1: OS-present counters (④ evidence) +
		// cumulative re-record texture bytes (② upload proxy).
		a.noteOSPresentStats(fr.target)
		// M-GPU-*: float render path routing into UI JSON (no ui→gpu).
		if dc := fr.target.Context(); dc != nil {
			st := dc.RenderPathStats()
			fr.metrics.NoteGPUPathStats(st.GPUOps, st.CPUFallbackOps, st.FrameFlushes, st.LastCPUFallbackReason)
			// Upload guard: must stay 0 (see the CPU-1% replay plan §4).
			fr.metrics.NoteStagedWriteOverlaps(st.StagedWriteOverlaps)
		}
	}
	a.drainSnapshots()
	// T2 G10/G12/D5: close raster stamps, run EndFrame hooks on
	// raster, then publish the D5 completion receipt (G9 channel)
	// so UI gates MaxFrames on completed presents, not submits.
	if fr.pkt != nil {
		fr.pkt.MarkRasterEnd()
		for _, h := range fr.pkt.PostFrameHooks {
			if h != nil {
				h(fr.jobFrameID)
			}
		}
	}
	a.completedFrame.Store(fr.jobFrameID)
	a.frames.Add(1)
	// Display interval (standard): sample at present completion,
	// not submit. Submit-time sampling splits one 34ms stall
	// into two ~17ms samples and hides judder.
	// err == nil only: failed presents display nothing, and
	// coalesced jobs never run (no sample, interval spans).
	// Idle plans present nothing: counting them would report a
	// healthy 60fps for a frozen window (L1 spinner regression).
	// F期尺子：Flush(干活)/Acquire(等缓冲)/PresentWait(等显示)分开记。
	if err == nil && !out.Idle {
		a.presents.Add(1)
		m := a.sched.Metrics()
		m.NoteFrameInterval(time.Now())
		m.NoteFlushMs(render.FrameFlushMs)
		m.NotePresentWaitMs(render.FramePresentWaitMs)
		m.NoteAcquireWaitMs(render.FrameAcquireWaitMs)
	}
	if os.Getenv("HITCH_DIAG") == "1" {
		FrameDone(fr.jobFrameID)
	}
	// Persistent GPU exhaustion exits via Run instead of black-looping
	// (multiwindow 1.3: never black-screen, never crash).
	if a.oom.note(err) {
		a.quit.Store(true)
	}
	return err
}
