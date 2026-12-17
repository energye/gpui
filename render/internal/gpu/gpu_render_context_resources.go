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
	"errors"
	"fmt"
	"os"
	"sync"

	gpucontext "github.com/energye/gpui/gpu/context"
	"github.com/energye/gpui/gpu/hal"
	"github.com/energye/gpui/gpu/types"
	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/internal/gpu/res"
)

// effectivePipelineMode determines the actual mode for this flush.
func (rc *GPURenderContext) effectivePipelineMode() render.PipelineMode {
	mode := rc.pipelineMode
	if mode == render.PipelineModeAuto {
		rc.shared.mu.Lock()
		hasCompute := rc.shared.velloAccel != nil && rc.shared.velloAccel.CanCompute()
		rc.shared.mu.Unlock()
		mode = render.SelectPipeline(rc.sceneStats, hasCompute)
	}
	return mode
}

// IsDeviceReady reports whether the GPU device is available for texture ops,
// initializing it lazily. Queued image draws resolve only when true; callers
// (render.tryGPUDrawImage) must take the CPU fallback otherwise — otherwise
// the draw is claimed yet never lands in the pixmap (headless/CI red).
// Read-only delegate of GPUShared.IsDeviceReady; no pipeline state changes.
func (rc *GPURenderContext) IsDeviceReady() bool {
	if rc == nil || rc.shared == nil {
		return false
	}
	rc.shared.mu.Lock()
	defer rc.shared.mu.Unlock()
	if !rc.shared.deviceReady {
		if err := rc.shared.ensureGPU(); err != nil {
			return false
		}
	}
	return rc.shared.deviceReady
}

// Device returns the shared GPU device this context draws on, or nil when no
// device is attached. Video slot ownership checks use it to reject textures
// built on another device (V-3: queueing succeeds but the pixels never land).
func (rc *GPURenderContext) Device() hal.Device {
	if rc == nil || rc.shared == nil {
		return nil
	}
	return rc.shared.Device()
}

// CreateOffscreenTexture allocates a GPU texture for offscreen rendering.
// Reuses pooled textures by (w,h) through res.Cache (BudgetLayerOffscreen) to
// avoid VRAM OOM from per-layer alloc.
//
// quarantine by construction: the scene runs the returned release on its
// deferred path (≥2 composite frames after last use), so a pooled entry is
// always past any command buffer that sampled it — the exact case that forced
// the old disable (RESOURCE-sampled by an earlier CB while a re-record takes
// it as COLOR_TARGET in the same usage scope → TXFLUSHERR submit failed).
// Record paths LoadOpClear before drawing, so stale pixels never show.
// GPUI_NO_OFFSCREEN_POOL=1 restores always-fresh allocation.
// CreateOffscreenTexture is the historical 8-bit entry (BGRA8). It keeps the
// old contract: an empty view on failure, logged, never a panic. Float callers
// use CreateOffscreenTextureFormat / CreateOffscreenTextureFormatOrFallback.
func (rc *GPURenderContext) CreateOffscreenTexture(w, h int) (gpucontext.TextureView, func()) {
	view, release, err := rc.CreateOffscreenTextureFormat(w, h, defaultColorFormat)
	if err != nil {
		slogger().Warn("CreateOffscreenTexture failed", "error", err, "width", w, "height", h)
		return gpucontext.TextureView{}, nil
	}
	return view, release
}

// CreateOffscreenTextureFormat allocates/borrows a pooled layer RT in format
// (zero = BGRA8). Unsupported formats fail closed with
// ErrOffscreenFormatUnsupported before any allocation; other failures return
// the underlying error. The caller owns the returned release.
// Diagnostic double-checkout ledger (WR_POOLDBG). Keys are pooled RT pointers.
var dbgPoolOutMu sync.Mutex

var dbgPoolOut = map[*offscreenRT]int{}

func (rc *GPURenderContext) CreateOffscreenTextureFormat(w, h int, format types.TextureFormat) (gpucontext.TextureView, func(), error) {
	format = normalizeOffscreenFormat(format)
	if !offscreenEngineFormats(format) {
		return gpucontext.TextureView{}, nil, unsupportedOffscreenFormat(format)
	}
	if rc.shared == nil {
		return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: shared is nil")
	}
	if !rc.shared.deviceReady {
		rc.shared.mu.Lock()
		err := rc.shared.ensureGPU()
		rc.shared.mu.Unlock()
		if err != nil {
			return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: ensureGPU: %w", err)
		}
		if !rc.shared.deviceReady {
			return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: device not ready after ensureGPU")
		}
	}
	device := rc.shared.Device()
	if device == nil {
		return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: device is nil")
	}
	// Capability probe runs only after the device is live: probing before
	// ensureGPU would cache a false negative for the whole device generation
	// (regression, full gate).
	if !rc.shared.offscreenFormatRenderable(format) {
		return gpucontext.TextureView{}, nil, unsupportedOffscreenFormat(format)
	}
	key := offscreenKey(w, h, format)
	poolOn := os.Getenv("GPUI_NO_OFFSCREEN_POOL") != "1"

	cache, owner := rc.offscreenCacheFor()
	if cache == nil {
		// No registry (bare test contexts): allocate directly and destroy on
		// release, the pre-cache contract.
		rt, err := createOffscreenRT(device, key)
		if err != nil {
			return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: allocate %dx%d %v: %w", w, h, format, err)
		}
		return packView(rt.view), rt.Release, nil
	}
	if !poolOn {
		// Always-fresh mode: retire anything parked in the pool before the
		// request; the new entry is retired on release instead of pooled.
		cache.PurgeIdle()
	}
	ref, err := cache.Acquire(key)
	if err != nil {
		return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: acquire %dx%d %v: %w", w, h, format, err)
	}
	native := owner.Registry().NativeOf(ref)
	rt, ok := native.(*offscreenRT)
	if !ok || rt == nil || rt.view == nil {
		cache.ReleaseRetire(ref)
		return gpucontext.TextureView{}, nil, fmt.Errorf("offscreen: unexpected pooled native for %dx%d %v", w, h, format)
	}
	if os.Getenv("WR_POOLDBG") == "1" {
		dbgPoolOutMu.Lock()
		dbgPoolOut[rt]++
		n := dbgPoolOut[rt]
		dbgPoolOutMu.Unlock()
		if n > 1 {
			slogger().Debug("POOL_ALIAS_ACQ", "rt", rt, "n", n, "w", w, "h", h)
		}
	}
	retire := !poolOn
	var once sync.Once
	release := func() {
		once.Do(func() {
			if os.Getenv("WR_POOLDBG") == "1" {
				dbgPoolOutMu.Lock()
				dbgPoolOut[rt]--
				n := dbgPoolOut[rt]
				dbgPoolOutMu.Unlock()
				if n < 0 {
					slogger().Debug("POOL_ALIAS_REL", "rt", rt, "n", n)
				}
			}
			// Pooled views may be handed to a different consumer on the next
			// Acquire: drop this session's cross-frame tracking so the next
			// owner does not inherit our rendered/persistent marks.
			if rc.session != nil {
				rc.session.ForgetPersistentContent(rt.view)
			}
			if retire {
				cache.ReleaseRetire(ref)
			} else {
				cache.Release(ref)
			}
		})
	}
	return packView(rt.view), release, nil //nolint:gosec // Go spec Rule 1 (ADR-018)
}

// CreateOffscreenTextureFormatOrFallback tries format and falls back to the
// historical BGRA8 target when the format is unsupported, recording one
// fallback. Other failures (OOM, device loss) do not silently degrade: they
// return an empty view and Undefined.
func (rc *GPURenderContext) CreateOffscreenTextureFormatOrFallback(w, h int, format types.TextureFormat) (gpucontext.TextureView, func(), types.TextureFormat) {
	want := normalizeOffscreenFormat(format)
	view, release, err := rc.CreateOffscreenTextureFormat(w, h, want)
	if err == nil {
		return view, release, want
	}
	if !errors.Is(err, ErrOffscreenFormatUnsupported) {
		slogger().Warn("CreateOffscreenTextureFormatOrFallback failed", "error", err, "format", want)
		return gpucontext.TextureView{}, nil, types.TextureFormatUndefined
	}
	rc.offscreenFormatFalls.Add(1)
	slogger().Warn("offscreen format unsupported, falling back to BGRA8", "format", want)
	view, release, err = rc.CreateOffscreenTextureFormat(w, h, defaultColorFormat)
	if err != nil {
		slogger().Warn("CreateOffscreenTextureFormatOrFallback: 8-bit fallback failed", "error", err)
		return gpucontext.TextureView{}, nil, types.TextureFormatUndefined
	}
	return view, release, defaultColorFormat
}

// OffscreenFormatFallbacks reports how many offscreen requests fell back to
// 8-bit because the requested format was unsupported (diagnostics).
func (rc *GPURenderContext) OffscreenFormatFallbacks() uint64 {
	return rc.offscreenFormatFalls.Load()
}

// offscreenKey maps (w,h,format) to the pooled layer-RT cache key. RoleLayerRT
// keeps these entries distinct from same-size surface trios; Format keeps an
// 8-bit target from being handed to a float request.
func offscreenKey(w, h int, f types.TextureFormat) res.CacheKey {
	return res.CacheKey{W: uint32(w), H: uint32(h), Format: uint32(f), Samples: 1, Role: res.RoleLayerRT}
}

// offscreenCacheFor returns this context's offscreen RT cache, creating the
// (empty) cache and its registry owner on first use. No native allocation
// happens here: res.Cache runs create from Acquire, outside this lock. A
// context built without a shared registry (bare unit-test fixtures) gets nil
// and falls back to direct allocation.
func (rc *GPURenderContext) offscreenCacheFor() (*res.Cache, res.Owner) {
	rc.offscreenCacheMu.Lock()
	defer rc.offscreenCacheMu.Unlock()
	if rc.offscreenCache != nil {
		return rc.offscreenCache, rc.offscreenOwner
	}
	if rc.shared == nil || rc.shared.resReg == nil {
		return nil, res.Owner{}
	}
	owner := rc.shared.resReg.NewOwner()
	bo := render.DefaultBudget(render.BudgetLayerOffscreen)
	cache := res.NewCache(owner, rc.createOffscreenNative, res.CacheOptions{
		Name:      "layer-offscreen",
		Budget:    uint64(bo.MaxBytes),
		SizeFn:    offscreenRTBytes,
		MaxPerKey: bo.MaxEntries,
	})
	rc.offscreenOwner = owner
	rc.offscreenCache = cache
	return cache, owner
}

// createOffscreenNative is the res.Cache CreateFn. It runs without the cache
// lock (the OOM purge chain re-enters the cache through PurgeIdle).
func (rc *GPURenderContext) createOffscreenNative(key res.CacheKey) (res.Native, error) {
	device := rc.shared.Device()
	if device == nil {
		return nil, fmt.Errorf("offscreen cache: device is nil")
	}
	return createOffscreenRT(device, key)
}

// createOffscreenRT allocates one layer/effect render target (texture then
// view) in the key's format; zero Format keeps the historical BGRA8 target.
func createOffscreenRT(device hal.Device, key res.CacheKey) (*offscreenRT, error) {
	format := types.TextureFormat(key.Format)
	if format == types.TextureFormatUndefined {
		format = defaultColorFormat
	}
	tex, err := device.CreateTexture(&hal.TextureDescriptor{
		Label:         "offscreen_cache",
		Size:          hal.Extent3D{Width: key.W, Height: key.H, DepthOrArrayLayers: 1},
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     types.TextureDimension2D,
		Format:        format,
		Usage:         types.TextureUsageRenderAttachment | types.TextureUsageCopySrc | types.TextureUsageCopyDst | types.TextureUsageTextureBinding,
	})
	if err != nil {
		return nil, fmt.Errorf("CreateTexture failed: %w", err)
	}
	view, err := device.CreateTextureView(tex, &hal.TextureViewDescriptor{
		Label:         "offscreen_cache_view",
		Format:        format,
		Dimension:     types.TextureViewDimension2D,
		Aspect:        types.TextureAspectAll,
		MipLevelCount: 1,
	})
	if err != nil {
		tex.Destroy()
		return nil, fmt.Errorf("CreateTextureView failed: %w", err)
	}
	return &offscreenRT{tex: tex, view: view}, nil
}

// purgeOffscreenCache retires the context's idle layer RTs (OOM / surface
// purge outlet). Checked-out entries keep their normal release path.
func (rc *GPURenderContext) purgeOffscreenCache() {
	if rc == nil {
		return
	}
	rc.offscreenCacheMu.Lock()
	cache := rc.offscreenCache
	rc.offscreenCacheMu.Unlock()
	if cache != nil {
		cache.PurgeIdle()
	}
}

// offscreenStats snapshots this context's layer RT domain for the pool probe.
// Never builds the cache — an unused domain reports an empty snapshot.
func (rc *GPURenderContext) offscreenStats() res.CacheStats {
	if rc == nil {
		return res.CacheStats{}
	}
	rc.offscreenCacheMu.Lock()
	cache := rc.offscreenCache
	rc.offscreenCacheMu.Unlock()
	return cache.Stats()
}

// releaseOffscreenCache force-releases every pooled or checked-out layer RT
// and drops the context's registry entries (Close path, device still alive).
func (rc *GPURenderContext) releaseOffscreenCache() {
	if rc == nil {
		return
	}
	rc.offscreenCacheMu.Lock()
	cache, owner := rc.offscreenCache, rc.offscreenOwner
	rc.offscreenCache = nil
	rc.offscreenOwner = res.Owner{}
	rc.offscreenCacheMu.Unlock()
	if cache != nil {
		cache.ReleaseAll()
	}
	owner.ReleaseOwned()
}

// abandonOffscreenCache drops this context's layer RTs during a device switch.
// Healthy switch: force-release natives before the device goes away. Device
// loss: drop bookkeeping only — the abandon flow owns native teardown.
// Runs under GPUShared.mu, so it must not allocate or wait on GPU work.
func (rc *GPURenderContext) abandonOffscreenCache(deviceLost bool) {
	if rc == nil {
		return
	}
	rc.offscreenCacheMu.Lock()
	cache := rc.offscreenCache
	rc.offscreenCacheMu.Unlock()
	if cache == nil {
		return
	}
	if deviceLost {
		cache.InvalidateAll()
	} else {
		cache.ReleaseAll()
	}
}

// PurgeSurfaceResources drops surface-sized GPU attachments and offscreen
// pools without unregistering the context or destroying shared pipelines.
func (rc *GPURenderContext) PurgeSurfaceResources() {
	if rc == nil {
		return
	}
	if rc.session != nil {
		rc.session.PurgeSurfaceTextures()
	}
	rc.purgeOffscreenCache()
	rc.releaseBrushCoverResults()
}

// Close releases this context's GPU resources. Shared resources are NOT
// released — they are owned by GPUShared.
func (rc *GPURenderContext) Close() {
	rc.destroyTonemap()
	if rc.shared != nil {
		rc.shared.unregisterContext(rc)
	}
	if rc.session != nil {
		rc.session.Destroy()
		rc.session = nil
	}
	// Layer offscreen cache (CreateOffscreenTexture "offscreen_cache") pins
	// device VRAM across AutoRecover if not released — measured 3×tex+view
	// after abandon.
	rc.releaseOffscreenCache()
	if rc.frameScratchView != nil {
		rc.frameScratchView.Destroy()
		rc.frameScratchView = nil
	}
	if rc.frameScratchTex != nil {
		rc.frameScratchTex.Destroy()
		rc.frameScratchTex = nil
	}
	rc.frameScratchW, rc.frameScratchH = 0, 0
	if rc.compSurfaceView != nil {
		rc.compSurfaceView.Destroy()
		rc.compSurfaceView = nil
	}
	if rc.compSurfaceTex != nil {
		rc.compSurfaceTex.Destroy()
		rc.compSurfaceTex = nil
	}
	rc.compSurfaceW, rc.compSurfaceH = 0, 0
	rc.pendingShapes = nil
	rc.pendingConvexCommands = nil
	rc.pendingStencilPaths = nil
	rc.pendingImageCommands = nil
	rc.pendingGPUTextureCommands = nil
	rc.releaseBrushCoverResults()
	rc.baseLayer = nil
	rc.pendingTextBatches = nil
	rc.pendingGlyphMaskBatches = nil
	rc.glyphMaskQuadStore = nil
	rc.hasPendingTarget = false
	rc.clipRect = nil
	rc.clipRRect = nil
	rc.clipPath = nil
	rc.clipFillRule = render.FillRuleNonZero
	rc.scissorSegments = nil
	rc.scissorGroups = nil
	rc.scissorRects = nil
	rc.scissorClips = nil
	rc.textBatchSealed = false
	rc.glyphBatchSealed = false
	rc.sceneStats = render.SceneStats{}
}

// Draw-order tiers match GPURenderSession.recordGroupDraws pass order.
// Within a scissor group, lower tiers always draw before higher tiers. When a
// later API call queues a lower tier while higher-tier work is already pending,
// seal a scissor segment so the new work becomes a later group (painter order).
const (
	drawTierSDF     = 1
	drawTierConvex  = 2
	drawTierStencil = 3
	drawTierImage   = 4
	drawTierGPUTex  = 5
	drawTierText    = 6
	drawTierGlyph   = 7
)

func (rc *GPURenderContext) maxPendingDrawTier() int {
	if rc == nil {
		return 0
	}
	switch {
	case len(rc.pendingGlyphMaskBatches) > 0:
		return drawTierGlyph
	case len(rc.pendingTextBatches) > 0:
		return drawTierText
	case len(rc.pendingGPUTextureCommands) > 0:
		return drawTierGPUTex
	case len(rc.pendingImageCommands) > 0:
		return drawTierImage
	case len(rc.pendingStencilPaths) > 0:
		return drawTierStencil
	case len(rc.pendingConvexCommands) > 0:
		return drawTierConvex
	case len(rc.pendingShapes) > 0:
		return drawTierSDF
	default:
		return 0
	}
}

// ensureDrawOrder seals the current timeline when queueing tier would otherwise
// be drawn under already-pending higher-tier geometry.
func (rc *GPURenderContext) ensureDrawOrder(tier int) {
	if rc == nil || tier <= 0 {
		return
	}
	if rc.maxPendingDrawTier() > tier {
		rc.recordScissorSegment(rc.clipRect)
	}
}

// recordScissorSegment records a scissor state change in the timeline.
// It seals both text tiers so the next QueueGlyphMask/QueueText starts
// a new batch instead of merging across the scissor boundary.
func (rc *GPURenderContext) recordScissorSegment(rect *[4]uint32) {
	rc.textBatchSealed = true
	rc.glyphBatchSealed = true
	seg := scissorSegment{
		sdfCount:     len(rc.pendingShapes),
		convexCount:  len(rc.pendingConvexCommands),
		stencilCount: len(rc.pendingStencilPaths),
		imageCount:   len(rc.pendingImageCommands),
		gpuTexCount:  len(rc.pendingGPUTextureCommands),
		textCount:    len(rc.pendingTextBatches),
		glyphCount:   len(rc.pendingGlyphMaskBatches),
	}
	if rect != nil {
		seg.rect = *rect
		seg.hasRect = true
	}
	if rc.clipRRect != nil {
		seg.clipRRect = *rc.clipRRect
		seg.hasClipRRect = true
	}
	seg.clipPath = rc.clipPath
	seg.clipFillRule = rc.clipFillRule
	rc.scissorSegments = append(rc.scissorSegments, seg)
}

// buildScissorGroups builds scissor groups from the pending commands and timeline.
func (rc *GPURenderContext) buildScissorGroups() []ScissorGroup {
	needed := len(rc.scissorSegments) + 1
	if cap(rc.scissorGroups) < needed {
		rc.scissorGroups = make([]ScissorGroup, 0, needed)
	}
	if cap(rc.scissorRects) < needed {
		rc.scissorRects = make([][4]uint32, 0, needed)
	}
	if cap(rc.scissorClips) < needed {
		rc.scissorClips = make([]ClipParams, 0, needed)
	}
	clear(rc.scissorGroups)
	clear(rc.scissorRects)
	clear(rc.scissorClips)
	groups := rc.scissorGroups[:0]
	rects := rc.scissorRects[:0]
	clips := rc.scissorClips[:0]

	if len(rc.scissorSegments) == 0 {
		groups = append(groups, ScissorGroup{
			Rect:               nil,
			SDFShapes:          rc.pendingShapes,
			ConvexCommands:     rc.pendingConvexCommands,
			StencilPaths:       rc.pendingStencilPaths,
			ImageCommands:      rc.pendingImageCommands,
			GPUTextureCommands: rc.pendingGPUTextureCommands,
			TextBatches:        rc.pendingTextBatches,
			GlyphMaskBatches:   rc.pendingGlyphMaskBatches,
		})
		rc.scissorGroups = groups
		rc.scissorRects = rects
		rc.scissorClips = clips
		return groups
	}

	firstSeg := rc.scissorSegments[0]
	if firstSeg.sdfCount > 0 || firstSeg.convexCount > 0 || firstSeg.stencilCount > 0 ||
		firstSeg.imageCount > 0 || firstSeg.gpuTexCount > 0 || firstSeg.textCount > 0 || firstSeg.glyphCount > 0 {
		clampEnd := func(n, e int) int {
			if e < 0 {
				return 0
			}
			if e > n {
				return n
			}
			return e
		}
		groups = append(groups, ScissorGroup{
			Rect:               nil,
			SDFShapes:          rc.pendingShapes[:clampEnd(len(rc.pendingShapes), firstSeg.sdfCount)],
			ConvexCommands:     rc.pendingConvexCommands[:clampEnd(len(rc.pendingConvexCommands), firstSeg.convexCount)],
			StencilPaths:       rc.pendingStencilPaths[:clampEnd(len(rc.pendingStencilPaths), firstSeg.stencilCount)],
			ImageCommands:      rc.pendingImageCommands[:clampEnd(len(rc.pendingImageCommands), firstSeg.imageCount)],
			GPUTextureCommands: rc.pendingGPUTextureCommands[:clampEnd(len(rc.pendingGPUTextureCommands), firstSeg.gpuTexCount)],
			TextBatches:        rc.pendingTextBatches[:clampEnd(len(rc.pendingTextBatches), firstSeg.textCount)],
			GlyphMaskBatches:   rc.pendingGlyphMaskBatches[:clampEnd(len(rc.pendingGlyphMaskBatches), firstSeg.glyphCount)],
		})
	}

	for i, seg := range rc.scissorSegments {
		var endSDF, endConvex, endStencil, endImage, endGPUTex, endText, endGlyph int
		if i+1 < len(rc.scissorSegments) {
			next := rc.scissorSegments[i+1]
			endSDF = next.sdfCount
			endConvex = next.convexCount
			endStencil = next.stencilCount
			endImage = next.imageCount
			endGPUTex = next.gpuTexCount
			endText = next.textCount
			endGlyph = next.glyphCount
		} else {
			endSDF = len(rc.pendingShapes)
			endConvex = len(rc.pendingConvexCommands)
			endStencil = len(rc.pendingStencilPaths)
			endImage = len(rc.pendingImageCommands)
			endGPUTex = len(rc.pendingGPUTextureCommands)
			endText = len(rc.pendingTextBatches)
			endGlyph = len(rc.pendingGlyphMaskBatches)
		}

		if seg.sdfCount == endSDF && seg.convexCount == endConvex &&
			seg.stencilCount == endStencil && seg.imageCount == endImage &&
			seg.gpuTexCount == endGPUTex && seg.textCount == endText && seg.glyphCount == endGlyph {
			continue
		}

		var groupRect *[4]uint32
		if seg.hasRect {
			rects = append(rects, seg.rect)
			groupRect = &rects[len(rects)-1]
		}
		var groupClip *ClipParams
		if seg.hasClipRRect {
			clips = append(clips, seg.clipRRect)
			groupClip = &clips[len(clips)-1]
		}
		// Defensive clamp: corrupted scissor timelines (stash merge bugs) must
		// not panic the frame — empty the inverted range instead.
		clampRange := func(n, a, b int) (int, int) {
			if a < 0 {
				a = 0
			}
			if b < 0 {
				b = 0
			}
			if a > n {
				a = n
			}
			if b > n {
				b = n
			}
			if a > b {
				a, b = b, a
			}
			return a, b
		}
		s0, s1 := clampRange(len(rc.pendingShapes), seg.sdfCount, endSDF)
		c0, c1 := clampRange(len(rc.pendingConvexCommands), seg.convexCount, endConvex)
		t0, t1 := clampRange(len(rc.pendingStencilPaths), seg.stencilCount, endStencil)
		i0, i1 := clampRange(len(rc.pendingImageCommands), seg.imageCount, endImage)
		g0, g1 := clampRange(len(rc.pendingGPUTextureCommands), seg.gpuTexCount, endGPUTex)
		x0, x1 := clampRange(len(rc.pendingTextBatches), seg.textCount, endText)
		y0, y1 := clampRange(len(rc.pendingGlyphMaskBatches), seg.glyphCount, endGlyph)
		groups = append(groups, ScissorGroup{
			Rect:               groupRect,
			ClipRRect:          groupClip,
			ClipPath:           seg.clipPath,
			ClipFillRule:       seg.clipFillRule,
			SDFShapes:          rc.pendingShapes[s0:s1],
			ConvexCommands:     rc.pendingConvexCommands[c0:c1],
			StencilPaths:       rc.pendingStencilPaths[t0:t1],
			ImageCommands:      rc.pendingImageCommands[i0:i1],
			GPUTextureCommands: rc.pendingGPUTextureCommands[g0:g1],
			TextBatches:        rc.pendingTextBatches[x0:x1],
			GlyphMaskBatches:   rc.pendingGlyphMaskBatches[y0:y1],
		})
	}

	rc.scissorGroups = groups
	rc.scissorRects = rects
	rc.scissorClips = clips
	return groups
}

// syncTextAtlases uploads dirty MSDF atlas pages. Must be called with shared.mu held.
func (rc *GPURenderContext) syncTextAtlases() error {
	s := rc.shared
	dirtyIndices := s.textEngine.DirtyAtlases()
	if len(dirtyIndices) == 0 {
		return nil
	}

	for _, idx := range dirtyIndices {
		rgbaData, size, _ := s.textEngine.AtlasRGBAData(idx)
		if rgbaData == nil || size == 0 {
			continue
		}

		atlasSize := uint32(size) //nolint:gosec // atlas size always fits uint32

		// Persistent per-page texture: create once, then update data on the
		// same handle. Each page (Latin 0.., CJK cjkAtlasOffset..) keeps its
		// own texture so MSDF batches bind the page matching their
		// AtlasIndex — a single shared view was overwritten by the last
		// uploaded page and shadowed the other script's text.
		tex := s.msdfAtlasTexes[idx]
		if tex == nil {
			var err error
			tex, err = s.device.CreateTexture(&hal.TextureDescriptor{
				Label:         fmt.Sprintf("msdf_atlas_%d", idx),
				Size:          hal.Extent3D{Width: atlasSize, Height: atlasSize, DepthOrArrayLayers: 1},
				MipLevelCount: 1,
				SampleCount:   1,
				Dimension:     types.TextureDimension2D,
				Format:        types.TextureFormatRGBA8Unorm,
				Usage:         types.TextureUsageTextureBinding | types.TextureUsageCopyDst,
			})
			if err != nil {
				return fmt.Errorf("create atlas texture %d: %w", idx, err)
			}

			view, err := s.device.CreateTextureView(tex, &hal.TextureViewDescriptor{
				Label:         fmt.Sprintf("msdf_atlas_%d_view", idx),
				Format:        types.TextureFormatRGBA8Unorm,
				Dimension:     types.TextureViewDimension2D,
				Aspect:        types.TextureAspectAll,
				MipLevelCount: 1,
			})
			if err != nil {
				tex.Destroy()
				return fmt.Errorf("create atlas texture view %d: %w", idx, err)
			}
			s.msdfAtlasTexes[idx] = tex
			s.msdfAtlasViews[idx] = view
		}

		if err := s.queue.WriteTexture(
			&hal.ImageCopyTexture{Texture: tex, MipLevel: 0},
			rgbaData,
			&hal.ImageDataLayout{
				Offset:       0,
				BytesPerRow:  atlasSize * 4,
				RowsPerImage: atlasSize,
			},
			&hal.Extent3D{Width: atlasSize, Height: atlasSize, DepthOrArrayLayers: 1},
		); err != nil {
			return fmt.Errorf("upload atlas texture %d: %w", idx, err)
		}

		s.textEngine.MarkClean(idx)
	}
	return nil
}

// syncGlyphMaskAtlases uploads dirty R8 atlas pages. Must be called with shared.mu held.
func (rc *GPURenderContext) syncGlyphMaskAtlases(batches []GlyphMaskBatch) error {
	s := rc.shared
	if err := s.glyphMaskEngine.SyncAtlasTextures(s.device, s.queue); err != nil {
		// Positive reclaim: free the device-level shared pools then retry
		// once. Under resize churn those pools can hold tens of MB and starve
		// glyph_mask_atlas_0.
		s.dualTexBlend.releasePooledVRAM()
		s.filterGPU.releasePooledVRAM()
		if s.device != nil {
			_ = s.device.WaitIdle()
		}
		if err2 := s.glyphMaskEngine.SyncAtlasTextures(s.device, s.queue); err2 != nil {
			return err2
		}
	}

	hasLCD := false
	for i := range batches {
		if batches[i].IsLCD {
			hasLCD = true
			break
		}
	}

	if err := rc.session.ensureGlyphMaskPipeline(hasLCD); err != nil {
		return err
	}

	hasColor := false
	for i := range batches {
		if batches[i].IsColor {
			hasColor = true
			break
		}
	}
	if hasColor {
		s.ensureColorGlyphEngine()
		if err := s.colorGlyphEngine.SyncColorAtlasTextures(s.device, s.queue); err != nil {
			return err
		}
		if err := rc.session.ensureColorGlyphPipeline(); err != nil {
			return err
		}
	}

	for i, batch := range batches {
		if batch.IsColor {
			view := s.colorGlyphEngine.PageTextureView(batch.AtlasPageIndex)
			if view == nil {
				slogger().Warn("color glyph atlas page not synced — text skipped",
					"pageIndex", batch.AtlasPageIndex, "batchIndex", i, "quads", len(batch.Quads))
				continue
			}
			rc.session.SetColorGlyphAtlasView(i, view)
			continue
		}
		view := s.glyphMaskEngine.PageTextureView(batch.AtlasPageIndex)
		if view == nil {
			slogger().Warn("glyph mask atlas page not synced — text skipped",
				"pageIndex", batch.AtlasPageIndex, "batchIndex", i, "quads", len(batch.Quads))
			continue
		}
		rc.session.SetGlyphMaskAtlasView(i, view, batch.IsLCD)
	}
	return nil
}

// tryFillMaskedConvexInline routes solid convex fills through the convex cover
// pipeline withR8 mask sampling in the fragment shader (true cover-inline).
// Returns true when the draw was queued (caller must not fall back).
func (rc *GPURenderContext) tryFillMaskedConvexInline(target render.GPURenderTarget, path *render.Path, paint *render.Paint) bool {
	// Temporarily prefer fillMaskedAsImage (SetMask+layer correctness).
	// Cover-inline R8 path can skip mask sampling on layer RTs (WithSetMask).
	// The inline body (convex cover pipeline +R8 mask sampling) stays
	// parked until that correctness gap closes — see git history for the
	// full implementation (unreachable-code cleanup).
	return false
}

// tryFillMaskedSDFInline routes solid SDF shapes through the SDF cover pipeline
// withR8 mask sampling in the fragment shader (true cover-inline).
func (rc *GPURenderContext) tryFillMaskedSDFInline(target render.GPURenderTarget, shape render.DetectedShape, paint *render.Paint) bool {
	// Temporarily prefer fillMaskedAsImage (SetMask+layer correctness).
	// Cover-inline R8 path can skip mask sampling on layer RTs (WithSetMask).
	// The inline body (SDF cover pipeline +R8 mask sampling) stays
	// parked until that correctness gap closes — see git history for the
	// full implementation (unreachable-code cleanup).
	return false
}
