//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package scene

import (
	"fmt"
	"image"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/recording"
)

var globalBlitPxLog int

// PictureTextureCache keeps offscreen GPU textures for PictureLayers across
// frames.
//
// Clean layers blit their cached texture (zero raster); dirty layers re-record
// their display list into the texture via FlushGPUWithView (offscreen RTs
// always LoadOpClear, so re-record replaces stale content). The composited
// frame therefore contains only textured-quad draws → GPU blit-only path →
// LoadOpLoad + per-rect scissor for the dirty layer rects.
//
// Persistent double-buffered layer surfaces (skia / Flutter raster-thread
// pattern): each entry owns TWO texture slots that are reused across frames.
// Every re-record alternates the write slot, so a texture is never both
// sampled (blit RESOURCE) and re-recorded (COLOR_TARGET) within the same
// usage scope — wgpu rejects exclusive-usage conflicts inside one render
// pass (observed as TXFLUSHERR "submit failed … conflicting usages
// RESOURCE/COLOR_TARGET" whenever a re-record coalesced with a stashed blit
// of the same texture). The other slot keeps serving blits while the written
// slot is refreshed; slots are reallocated only when their size changes
// (resize / recordLocal↔record switch), which keeps animated layers at
// zero GPU allocations per frame (no RSS slope from per-frame churn). The
// released view stays deferred a couple of frames so in-flight command
// buffers never see a destroyed texture.
//
// Textures are normally bounds-sized (recording content bounds + AA pad) for
// the common pure-translate case, so a large grid of small layers stays far
// below the GPU's texture budget; recordings without content bounds (filters
// that report the whole canvas) fall back to full-window textures. Each
// layer's display list is built once on the UI thread (render/recording) and
// replayed here as an immutable object — the raster thread never touches live
// render-tree state. Replay runs in the same layer-local coordinate space the
// composite walk establishes (via translate/clip), then blits back 1:1.
// Entries not used for a frame are evicted (LRU cap). Without GPU
// (CreateOffscreenTexture returns nil) every operation degrades to a no-op
// and callers fall back to direct vector replay — correctness never depends
// on the cache.
//
// Thread-safety (T3 pinned call sites, Flutter raster-thread pattern): the
// cache draws only on the raster thread — CompositeFramePacketTextured
// (phase 1 record + phase 2 blit), record/recordLocal, blit,
// BeginFrame, allocEntry, evictForNew all run serialized in the raster
// FrameJob. Frame-boundary housekeeping is record-only from any thread:
// Resize stores a pending size applied at the next raster BeginFrame, Clear
// stays mutex-guarded with deferred releases for in-flight views.
// SetLiveKeys/EnsureCapacity publish the frame working set; production
// caller is the raster job (presentPacketTextured), tests call directly
// single-threaded. Like the GPU resource cache, all map/state access is
// mutex-guarded; internal helpers (evictForNew/releaseDeferred/drainDeferred)
// must only be called while the caller already holds mu.
type PictureTextureCache struct {
	mu     sync.Mutex
	dc     *render.Context
	max    int
	width  int
	height int
	// pendingW/pendingH/hasPendingSize implement T3 record-only Resize: any
	// thread records, the raster thread applies at the next BeginFrame before
	// any record/blit of that frame, so dimensions never change mid-frame.
	pendingW       int
	pendingH       int
	hasPendingSize bool
	// filterCache caches FILTERED ColorFilter/ImageFilter subtree results
	// : unchanged frames blit instead of re-paying the CPU filter pass.
	filterCache *FilterResultCache
	// entries keyed by stable CacheKey.
	entries map[uint64]*pictureTextureEntry
	// liveKeys is the current frame's in-tree cache keys (raster job publishes
	// via SetLiveKeys before phase 1; evictForNew never victimizes a live key).
	liveKeys map[uint64]struct{}
	// stamp is a monotonically-increasing last-use counter for LRU eviction.
	stamp   uint64
	usedNow map[uint64]struct{}
	// oversized holds layer-local bounds refused this frame because they
	// exceed the surface (raster-cache miss): phase 2 damages the region
	// so the vector replay reaches the screen under LoadOpLoad present.
	oversized map[uint64]image.Rectangle
	// explicitMax is the pinned budget from SetBudget (0 = automatic sizing
	// via EnsureCapacity; the pinned value REPLACES it for eviction).
	explicitMax int
	// recordFrame is incremented per frame; entries store the frame they were
	// re-recorded in so damage rects cover exactly the refreshed layers
	// (blit also bumps lastUse, which must not count as a re-record).
	recordFrame uint64
	// slotAlloc is the slot texture factory; defaultSlotAlloc allocates a
	// real offscreen texture. Injectable in package-internal tests to observe
	// ring alternation / reallocation without a GPU.
	slotAlloc func(c *PictureTextureCache, w, h int) (*pictureTextureSlot, bool)
	// deferred holds release closures held back for a few frames so a view is
	// never destroyed while earlier frames' command buffers (and the render
	// session's view→bind-group slot cache) may still reference it.
	deferred []deferredRelease
	// FrameRerecord / FrameSkip are per-frame counters for boundary metrics
	// (texture re-record = rerecord, cached blit = skip). Atomic: raster
	// EndFrame resets them serialized with the composite below.
	FrameRerecord atomic.Int64
	FrameSkip     atomic.Int64
	// sliceBackdrop is the embedder-owned window clear color (SetSliceBackdrop)
	// the damage-slice repaint writes before drawing layers (Flutter
	// partial-repaint backdrop semantics). nil = unset (snapshot replays):
	// the slice keeps the LoadOpLoad persistence semantics. Raster-thread
	// confined like every other per-frame field on this cache.
	sliceBackdrop *[4]float64
	// Evictions is the cumulative count of entries dropped by the capacity
	// LRU in evictForNew. Guarded by mu.
	Evictions int64
	// recordedBytes is the cumulative GPU texture bytes written by re-records
	// (record = full-surface w*h*4, recordLocal = bounds w*h*4) — the honest
	// proxy for per-frame texture upload cost under the retained path (dirty
	// region ② narrowing is measured against this). Guarded by mu; read via
	// RecordedBytes.
	recordedBytes uint64
	// budgetRefusals counts EnsureCapacity growth refusals under
	// multi-window budget pressure. Guarded by mu; read via
	// BudgetRefusals.
	budgetRefusals int64
	// texDbgSeen dedups the WR_TEXDBG full-window probe: each
	// cache key logs once per process.
	texDbgSeen map[uint64]struct{}
	// rerecordBy attributes each texture re-record to its layer cache key
	// and record cause: a global FrameRerecord counter cannot
	// tell which grid keeps re-recording (HOT animation vs eviction
	// thrash). Key = PictureLayer.CacheKey, cause = "full"/"full-extra"/
	// "local". Guarded by mu; read via RerecordByKeySnapshot. Bounded
	// diagnostics (O4): dead keys are swept in BeginFrame against liveKeys,
	// and the map is hard-capped at maxRerecordAttrEntries with oldest-first
	// eviction (live keys preferred to survive) — m4 keeps measured rows in
	// the live set, so the sweep alone cannot bound it.
	rerecordBy    map[uint64]map[string]int64
	rerecordOrder []uint64 // insertion order for oldest-first eviction
	// stable counts consecutive unchanged sightings per cache key for texture
	// admission (Flutter RasterCache accesses_since_visible:
	// DisplayListRasterCacheItem::PrerollFinalize caches only when
	// accesses_since_visible > access_threshold, default 3 — changed content
	// replays vector directly). churn counts consecutive changed sightings:
	// the first dirty frame still records immediately (one-shot changes
	// keep today's record wave, which R10/R11 gates observe), only
	// sustained churn replays vector. Guarded by mu; both swept in
	// BeginFrame against liveKeys so removed layers never pin entries.
	stable map[uint64]int
	churn  map[uint64]int
	// refused holds current-bounds damage for admission-refused layers this
	// frame (same evict+damage contract as oversized: the replay must reach
	// the screen under LoadOpLoad present). Reset in BeginFrame.
	refused map[uint64]image.Rectangle
}

// maxRerecordAttrEntries hard-caps the diagnostics attribution map. The r10
// per-grid gate only needs the live grid keys (a few dozen); older scrolled
// rows are dropped oldest-first. 1024 keys ≈1.6MB measured (m4 300s reached
// 6.5MB unbounded; attribution is diagnostics, never correctness).
const maxRerecordAttrEntries = 1024

// noteRerecord attributes one re-record to (key, cause). Callers hold c.mu.
func (c *PictureTextureCache) noteRerecord(key uint64, cause string) {
	if c.rerecordBy == nil {
		c.rerecordBy = make(map[uint64]map[string]int64)
	}
	byCause := c.rerecordBy[key]
	if byCause == nil {
		for len(c.rerecordBy) >= maxRerecordAttrEntries && len(c.rerecordOrder) > 0 {
			c.evictOldestRerecord()
		}
		if len(c.rerecordBy) >= maxRerecordAttrEntries {
			// Defensive: order lost/empty; drop everything rather than grow.
			clear(c.rerecordBy)
			c.rerecordOrder = c.rerecordOrder[:0]
		}
		byCause = make(map[string]int64)
		c.rerecordBy[key] = byCause
		c.rerecordOrder = append(c.rerecordOrder, key)
	}
	byCause[cause]++
}

// evictOldestRerecord drops one attribution key, preferring the oldest key
// that is not in the current live set. Callers hold c.mu.
func (c *PictureTextureCache) evictOldestRerecord() {
	idx := -1
	for i, k := range c.rerecordOrder {
		if _, ok := c.rerecordBy[k]; !ok {
			idx = i // stale order entry
			break
		}
		if len(c.liveKeys) > 0 {
			if _, live := c.liveKeys[k]; live {
				continue
			}
		}
		idx = i
		break
	}
	if idx < 0 {
		idx = 0 // every tracked key is live: hard cap wins, drop the oldest
	}
	k := c.rerecordOrder[idx]
	delete(c.rerecordBy, k)
	c.rerecordOrder = append(c.rerecordOrder[:idx], c.rerecordOrder[idx+1:]...)
}

// RerecordByKeySnapshot returns a copy of the per-key re-record attribution
// (key → cause → cumulative count), for window-side per-grid gates.
func (c *PictureTextureCache) RerecordByKeySnapshot() map[uint64]map[string]int64 {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[uint64]map[string]int64, len(c.rerecordBy))
	for k, byCause := range c.rerecordBy {
		m := make(map[string]int64, len(byCause))
		for cause, n := range byCause {
			m[cause] = n
		}
		out[k] = m
	}
	return out
}

type pictureTextureSlot struct {
	view    render.TextureView
	release func()
	// w, h are the texture extent in LOGICAL pixels (blit size at identity).
	// The backing texture is w×h physical (deviceScale applied at creation).
	w, h int
	// lastWriteFrame is the recordFrame of the slot's most recent write
	// (ring alternation — the write target must not be in flight).
	lastWriteFrame uint64
}

type pictureTextureEntry struct {
	// slots are the layer's persistent GPU surfaces (double-buffer ring).
	slots [2]pictureTextureSlot
	// contentSlot is the slot holding the current content for blit.
	contentSlot int
	lastUse     uint64
	bounds      image.Rectangle
	// prevBounds carries the geometry bounds from before this frame's
	// re-record (Flutter/Skia damage = union of previous + current layer
	// bounds). Only meaningful when recordedIn == the current recordFrame;
	// a shrink re-record must still damage the cleared tail or a LoadOpLoad
	// present keeps stale pixels there (IME backspace stall).
	prevBounds image.Rectangle
	// recordedIn is the recordFrame in which the texture was last re-recorded.
	recordedIn uint64
	// off is the layer-local blit offset (bounds.Min of the recorded geometry,
	// nonzero for text bounds whose Min may be negative above the baseline).
	off image.Point
	// lastBlit is the previous frame's surface-logical blit footprint for
	// this entry (transformBounds of bounds under the composite CTM).
	// A pure offset move reuses the cached texture without re-record, so
	// the re-record damage path stays silent — without old ∪ new damage
	// the old pixels survive under LoadOpLoad (ghost/tear). blit damages
	// the union when the footprint moves; static entries damage nothing.
	lastBlit image.Rectangle
	hasBlit  bool
}

// NewPictureTextureCache creates a cache bound to dc (logical size) with a
// max-entry LRU cap. max <= 0 defaults to 64.
func NewPictureTextureCache(dc *render.Context, max int) *PictureTextureCache {
	if max <= 0 {
		max = 64
	}
	w, h := 0, 0
	if dc != nil {
		w, h = dc.Width(), dc.Height()
	}
	c := &PictureTextureCache{
		dc:          dc,
		max:         max,
		width:       w,
		height:      h,
		entries:     make(map[uint64]*pictureTextureEntry),
		usedNow:     make(map[uint64]struct{}),
		filterCache: NewFilterResultCache(),
	}
	if dc != nil {
		c.slotAlloc = defaultSlotAlloc
	}
	render.RegisterPurgeEvictable("picture-texture", c)
	return c
}

// EnsureCapacity grows the LRU cap to cover n entries (never shrinks — a
// shrink mid-run would thrash evict→record every frame). Callers size the cap
// from the current frame's cacheable picture-layer count so scenes with more
// layers than the default 64 keep their whole working set cached instead of
// cycling through the LRU (each eviction forces an offscreen re-record).
//
// SetLiveKeys records the current frame's cache keys so evictForNew never
// picks a live-tree layer as its victim (a live layer not yet blitted this
// frame would otherwise look "old" during phase 1 and get evicted mid-frame,
// forcing a re-record next frame).
func (c *PictureTextureCache) EnsureCapacity(n int) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if n <= c.max {
		return
	}
	// R0-5: N windows share one process VRAM budget, but every window used
	// to grow its own cap to its full working set — the sum exceeds the
	// budget with nobody refusing until native alloc fails on all windows
	// at once. Clamp automatic growth to the per-window fair share and
	// refuse it past the process waterline; evicted layers re-record
	// (correctness never depends on the cache). Explicit SetBudget pins
	// are user intent and keep their R14 semantics (checked at eviction).
	if fair := render.PictureCacheFairMax(c.avgEntryBytesLocked(), c.fallbackEntryBytesLocked()); fair > 0 && n > fair {
		n = fair
		if n <= c.max {
			c.budgetRefusals++
			return
		}
	}
	if render.SharedWindowCount() > 1 && render.VramPressureHigh() {
		c.budgetRefusals++
		return
	}
	c.max = n
}

// BudgetRefusals reports cumulative EnsureCapacity growth refusals under
// multi-window budget pressure. Lock-guarded (unlike the legacy
// bare Evictions read — do not add new bare reads).
func (c *PictureTextureCache) BudgetRefusals() int64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.budgetRefusals
}

// EvictionCount reports cumulative LRU evictions. Lock-guarded: read this,
// not the bare Evictions field, off the owner thread.
func (c *PictureTextureCache) EvictionCount() int64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Evictions
}

// RecordedBytes reports the cumulative GPU texture bytes written by
// re-records (full-surface + bounds-local, w*h*4 each). Lock-guarded: read
// this, not the bare recordedBytes field, off the owner thread.
func (c *PictureTextureCache) RecordedBytes() uint64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.recordedBytes
}

// avgEntryBytesLocked estimates one entry from live entries (caller holds
// mu); 0 when the cache is still empty.
func (c *PictureTextureCache) avgEntryBytesLocked() uint64 {
	if len(c.entries) == 0 {
		return 0
	}
	var sum, n uint64
	for _, e := range c.entries {
		if e == nil {
			continue
		}
		if w, h := e.bounds.Dx(), e.bounds.Dy(); w > 0 && h > 0 {
			sum += uint64(w) * uint64(h) * 4
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / n
}

// fallbackEntryBytesLocked estimates one entry from the window size when
// the cache is still empty (caller holds mu); 0 when unknown.
func (c *PictureTextureCache) fallbackEntryBytesLocked() uint64 {
	if c.width > 0 && c.height > 0 {
		return uint64(c.width) * uint64(c.height) * 4
	}
	return 0
}

// SetBudget pins an explicit entry budget. 0 = automatic (default: the
// composite path sizes the LRU to the live working set via EnsureCapacity).
// When set, the pinned value REPLACES the automatic cap for eviction purposes.
//
// Correctness note: evictForNew never victimizes an entry used in the current
// frame, so a budget BELOW the per-frame live working set cannot bind — entry
// count floats up to the per-frame distinct-key count instead (same-frame
// eviction would thrash re-records). A budget ABOVE the working set bounds the
// cross-frame accumulation (scroll-in/out churn) and is the honest stress
// configuration. Either way correctness never depends on the cache: an
// evicted layer re-records (vector replay fallback).
func (c *PictureTextureCache) SetBudget(n int) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.explicitMax = n
}

// Budget returns the pinned explicit budget (0 = automatic sizing).
func (c *PictureTextureCache) Budget() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.explicitMax
}

// effMaxLocked is the effective LRU cap for eviction: the pinned budget when
// set, otherwise the automatic working-set size.
func (c *PictureTextureCache) effMaxLocked() int {
	if c.explicitMax > 0 {
		return c.explicitMax
	}
	return c.max
}

// SetLiveKeys publishes the frame's live cache-key set (raster job, before
// phase 1 record runs). Guarded by mu like every other cross-thread field.
func (c *PictureTextureCache) SetLiveKeys(keys []uint64) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.liveKeys == nil {
		c.liveKeys = make(map[uint64]struct{}, len(keys))
	}
	for k := range c.liveKeys {
		delete(c.liveKeys, k)
	}
	for _, k := range keys {
		c.liveKeys[k] = struct{}{}
	}
}

func (c *PictureTextureCache) isLive(id uint64) bool {
	if len(c.liveKeys) == 0 {
		return false // no live info yet: behave as before
	}
	_, ok := c.liveKeys[id]
	return ok
}

// CountCacheablePictureLayers walks pkt and counts picture layers that would
// occupy a texture-cache entry (CacheKey != 0, main + overlay bands). Used to
// size the texture cache to the frame's working set.
func CountCacheablePictureLayers(pkt *FramePacket) int {
	_, n := CollectCacheableKeys(pkt)
	return n
}

// CollectCacheableKeys returns every cacheable picture-layer key in pkt
// (main + overlay bands) plus its count — the frame's live working set.
func CollectCacheableKeys(pkt *FramePacket) ([]uint64, int) {
	if pkt == nil {
		return nil, 0
	}
	var keys []uint64
	n := 0
	Walk(pkt.Root, func(l Layer) {
		if pl, ok := l.(*PictureLayer); ok && pl.CacheKey != 0 {
			keys = append(keys, pl.CacheKey)
			n++
		}
	})
	Walk(pkt.Overlay, func(l Layer) {
		if pl, ok := l.(*PictureLayer); ok && pl.CacheKey != 0 {
			keys = append(keys, pl.CacheKey)
			n++
		}
	})
	return keys, n
}

// defaultSlotAlloc allocates a fresh offscreen texture via the render context.
func defaultSlotAlloc(c *PictureTextureCache, w, h int) (*pictureTextureSlot, bool) {
	view, release := c.dc.CreateOffscreenTexture(w, h)
	if view.IsNil() || release == nil {
		return nil, false
	}
	return &pictureTextureSlot{view: view, release: release, w: w, h: h}, true
}

// Resize records the full-window texture budget (record-only, T3). Any thread
// may call; the size is applied at the next raster BeginFrame before any
// record/blit of that frame. Entries are NOT cleared: record/
// recordLocal rebuild a view when its recorded size no longer matches,
// so unchanged layers keep their textures across a resize and only affected
// layers re-record. Record-only keeps dimensions from changing mid-frame
// under a concurrent raster record.
func (c *PictureTextureCache) Resize(w, h int) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pendingW, c.pendingH = w, h
	c.hasPendingSize = true
}

// Clear releases all cached textures (force frame / resize / cache drop).
// Releases are deferred a couple of frames so in-flight command buffers that
// reference the views are never left dangling.
func (c *PictureTextureCache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ClearLocked()
	c.filterCache.Clear()
}

// Close releases all cached textures and executes every queued deferred
// release immediately. Call after the raster loop drained with the GPU idle
// (PipelineApp.Close waits via PresentTarget.WaitIdle first): after Close no
// frames run, so BeginFrame never drains again — without this every entry
// and queued release leaks until device death. Shares the deferredFrames
// hazard discipline with drainDeferred: callers must ensure no submission
// still references the views (loop stopped + WaitIdle), else destruction
// races in-flight GPU reads. Idempotent; nil-safe.
func (c *PictureTextureCache) Close() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ClearLocked()
	c.filterCache.Clear()
	for _, d := range c.deferred {
		if d.release != nil {
			d.release()
		}
	}
	c.deferred = nil
}

func (c *PictureTextureCache) ClearLocked() {
	for id, e := range c.entries {
		if e != nil {
			c.releaseEntryLocked(e)
		}
		delete(c.entries, id)
	}
	c.usedNow = make(map[uint64]struct{})
	c.FrameRerecord.Store(0)
	c.FrameSkip.Store(0)
}

type deferredRelease struct {
	release func()
	frame   uint64
}

// releaseDeferred queues a texture release until deferredFrames frames have
// passed. The render session's view→bind-group slot cache and in-flight
// command buffers may still reference the view; destroying it immediately can
// panic the wgpu backend ("invalid bind group entry"). Keeping the view alive
// a couple of frames past its last use makes destruction always safe.
func (c *PictureTextureCache) releaseDeferred(release func(), frame uint64) {
	if release == nil {
		return
	}
	c.deferred = append(c.deferred, deferredRelease{release: release, frame: frame})
	if len(c.deferred) > c.effMaxLocked()*3 {
		c.drainDeferred(c.recordFrame)
	}
}

// drainDeferred executes queued releases whose frame is at least
// deferredFrames behind the current frame.
func (c *PictureTextureCache) drainDeferred(current uint64) {
	const deferredFrames = 2
	keep := c.deferred[:0]
	for _, d := range c.deferred {
		if current >= d.frame+deferredFrames {
			d.release()
			continue
		}
		keep = append(keep, d)
	}
	c.deferred = keep
}

// BeginFrame marks the start of a composite frame (raster thread via
// CompositeFramePacketTextured): applies any pending Resize first so the
// whole frame records/blits at one size, then increments the record frame
// counter used by RecordedThisFrame and drains releases safe to execute now.
func (c *PictureTextureCache) BeginFrame() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hasPendingSize {
		c.width, c.height = c.pendingW, c.pendingH
		c.hasPendingSize = false
	}
	c.recordFrame++
	c.stamp++ // advance the LRU clock once per composite frame
	c.oversized = nil
	c.refused = nil
	if len(c.liveKeys) > 0 {
		// O4 bookkeeping sweeps need no dc: admission counters and the
		// diagnostics attribution map are pure per-key state. They used to
		// sit inside the dc-gated block below, which skipped them entirely
		// for dc-less caches (unit tests) and let dead keys grow forever.
		for k := range c.stable {
			if _, ok := c.liveKeys[k]; !ok {
				delete(c.stable, k)
			}
		}
		for k := range c.churn {
			if _, ok := c.liveKeys[k]; !ok {
				delete(c.churn, k)
			}
		}
		// O4: diagnostics attribution is per cache key; a virtual list visits
		// a new key per scrolled row. Sweep dead keys here like stable/churn,
		// then compact the eviction order so it cannot grow stale.
		for k := range c.rerecordBy {
			if _, ok := c.liveKeys[k]; !ok {
				delete(c.rerecordBy, k)
			}
		}
		if len(c.rerecordOrder) > 0 {
			kept := c.rerecordOrder[:0]
			for _, k := range c.rerecordOrder {
				if _, ok := c.rerecordBy[k]; ok {
					kept = append(kept, k)
				}
			}
			c.rerecordOrder = kept
		}
		if c.dc != nil {
			// P6 damage completeness: a cached layer that leaves the tree (or is
			// replaced under a new cache key) leaves its last painted footprint on
			// a persistent composite surface. The逐层事件 model emits no damage
			// for a layer that is no longer drawn, so without this report the old
			// pixels survive every later damage-scissored frame (ghost labels when
			// a virtual list rebinds/repositions cards). Flutter's DiffContext
			// covers layer removal via the prev-vs-current tree diff; mirror the
			// same effect by reporting each gone entry's lastBlit once, then
			// dropping hasBlit so the report is not repeated forever.
			for id, e := range c.entries {
				if e == nil || !e.hasBlit || e.lastBlit.Empty() {
					if e != nil && os.Getenv("WR_GONE") == "1" {
						if _, live := c.liveKeys[id]; !live && !e.bounds.Empty() {
							fmt.Fprintf(os.Stderr, "GONE_SKIP key=%d hasBlit=%v lastBlit=%v bounds=%v recFrame=%d\n",
								id, e.hasBlit, e.lastBlit, e.bounds, e.recordedIn)
						}
					}
					continue
				}
				if _, ok := c.liveKeys[id]; ok {
					continue
				}
				if os.Getenv("WR_GONE") == "1" {
					fmt.Fprintf(os.Stderr, "GONE key=%d lastBlit=%v bounds=%v recFrame=%d\n",
						id, e.lastBlit, e.bounds, e.recordedIn)
				}
				c.dc.TrackDamageRect(e.lastBlit)
				e.hasBlit = false
			}
		}
	}
	c.drainDeferred(c.recordFrame)
}

// EndFrame resets per-frame counters and the usedNow scratch set. It does NOT
// evict: usedNow is filled by the raster thread's composite of the *previous*
// job, so any UI-side eviction decision races the raster thread (whenever UI
// runs ahead, every entry looks unused → full-band re-record bursts, measured
// in C4). Eviction is handled solely by the capacity LRU in evictForNew
// (oldest lastUse wins), which consults the stamp clock advanced by BeginFrame.
func (c *PictureTextureCache) EndFrame() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.usedNow = make(map[uint64]struct{})
	c.FrameRerecord.Store(0)
	c.FrameSkip.Store(0)
}

// allocEntry returns a usable cache entry for id at size (w, h), reusing the
// entry's persistent double-buffered slots. Re-records (dirty layers) must
// never target a texture that is still referenced by in-flight or stashed
// commands: an earlier submission may be sampling it (blit RESOURCE) while
// the re-record takes it as COLOR_TARGET — wgpu rejects conflicting exclusive
// usages within one usage scope (observed as TXFLUSHERR "submit failed …
// conflicting usages" whenever a re-record coalesced with a stashed blit of
// the same texture). The ring alternates the write slot per frame, so the
// write target is by construction the slot last written two frames ago —
// never the one the previous submission sampled. Slots are reallocated only
// when their size changes; the replaced view is deferred-released, so it
// stays alive until every in-flight submission referencing it has completed.
func (c *PictureTextureCache) allocEntry(id uint64, w, h int) *pictureTextureEntry {
	e := c.entries[id]
	if e == nil {
		if !c.evictForNew() {
			return nil
		}
		e = &pictureTextureEntry{contentSlot: -1}
		c.entries[id] = e
	}
	// Ring selection: any slot not written this frame; among those the one
	// with the oldest lastWriteFrame (the least likely to be in flight).
	slot := -1
	for i := range e.slots {
		if e.slots[i].lastWriteFrame == c.recordFrame {
			continue
		}
		if slot < 0 || e.slots[i].lastWriteFrame < e.slots[slot].lastWriteFrame {
			slot = i
		}
	}
	if slot < 0 {
		// Pathological double-record within one frame (both slots written):
		// reuse slot 0 — two writes of the same texture are both COLOR_TARGET
		// (same usage, no blit between them), so no conflict.
		slot = 0
	}
	s := &e.slots[slot]
	if s.w != w || s.h != h {
		if s.release != nil {
			c.releaseDeferred(s.release, c.recordFrame)
		}
		ns, ok := c.slotAlloc(c, w, h)
		if !ok {
			// no GPU (or alloc failure): keep the slot's stale content and
			// let callers fall back to direct vector replay this frame.
			// A brand-new entry (no live slot yet) is dropped so the failed
			// first alloc doesn't leave a husk that blocks later attempts.
			if e.contentSlot < 0 {
				delete(c.entries, id)
			}
			return nil
		}
		*s = *ns
	}
	s.lastWriteFrame = c.recordFrame
	e.contentSlot = slot
	// T3 pinned LRU: a fresh entry must carry the current stamp so eviction
	// order is insertion order, not map-iteration luck. Record paths below
	// re-stamp after replay; direct allocEntry users (tests) still evict
	// oldest-first deterministically.
	e.lastUse = c.stamp
	return e
}

// releaseEntryLocked deferred-releases every slot view of an entry. The
// caller must already hold mu.
func (c *PictureTextureCache) releaseEntryLocked(e *pictureTextureEntry) {
	if e == nil {
		return
	}
	for i := range e.slots {
		if e.slots[i].release != nil {
			c.releaseDeferred(e.slots[i].release, c.recordFrame)
			e.slots[i].view = render.TextureView{}
			e.slots[i].release = nil
		}
	}
}

// dropTransparentLocked discards the cached texture for a re-record whose
// replay queues no work: a no-op flush encodes no pass, so the reused slot
// would keep stale pixels (stuck caret). A discarded live texture leaves a
// viewless shell carrying the stale region for phase-2 damage; with no
// cached texture the entry is just removed. Caller must hold c.mu.
func (c *PictureTextureCache) dropTransparentLocked(id uint64, fallback image.Rectangle) {
	e := c.entries[id]
	if e == nil {
		return
	}
	hadView := e.contentSlot >= 0 && e.contentSlot < len(e.slots) && !e.slots[e.contentSlot].view.IsNil()
	b := e.bounds
	if b.Empty() {
		b = fallback
	}
	c.releaseEntryLocked(e)
	if !hadView {
		delete(c.entries, id)
		return
	}
	e.contentSlot = -1
	// Keep previous bounds for the damage union (shrink must repaint the
	// cleared tail; uniform with record/recordLocal).
	e.prevBounds = e.bounds
	e.bounds = b
	e.lastUse = c.stamp
	e.recordedIn = c.recordFrame
	c.usedNow[id] = struct{}{}
}

// passScratchRect maps a layer-local rect into Context device pixels through
// the CURRENT user matrix plus an about-to-be-pushed translation (tx,ty):
// the device coordinate of layer-local q is TransformPoint(q.X+tx, q.Y+ty).
// Corners are bboxed (rotation-safe) and padded like texture allocations.
// It tells BeginPassScratch exactly which pixmap bytes a pass may CPU-touch,
// under any scale/origin (the retained path must not assume scale 1).
func passScratchRect(dc *render.Context, b image.Rectangle, tx, ty float64, pad int) image.Rectangle {
	if dc == nil || b.Empty() {
		return image.Rectangle{}
	}
	type fpt struct{ x, y float64 }
	corners := [4]fpt{
		{float64(b.Min.X) + tx, float64(b.Min.Y) + ty},
		{float64(b.Max.X) + tx, float64(b.Min.Y) + ty},
		{float64(b.Min.X) + tx, float64(b.Max.Y) + ty},
		{float64(b.Max.X) + tx, float64(b.Max.Y) + ty},
	}
	var x0, y0, x1, y1 float64
	for i, cn := range corners {
		dx, dy := dc.TransformPoint(cn.x, cn.y)
		if i == 0 || dx < x0 {
			x0 = dx
		}
		if i == 0 || dy < y0 {
			y0 = dy
		}
		if i == 0 || dx > x1 {
			x1 = dx
		}
		if i == 0 || dy > y1 {
			y1 = dy
		}
	}
	return image.Rect(int(math.Floor(x0))-pad, int(math.Floor(y0))-pad,
		int(math.Ceil(x1))+pad, int(math.Ceil(y1))+pad)
}

// record re-records a recording's content into the cached full-window
// texture for id (or creates the texture on first use). Returns the recorded
// content bounds. Degrades to a no-op returning false when GPU textures are
// unavailable.
func (c *PictureTextureCache) record(id uint64, rec *recording.Recording) (image.Rectangle, bool) {
	if c == nil || c.dc == nil || id == 0 {
		return image.Rectangle{}, false
	}
	// A transparent re-record must not keep stale slot pixels: fall back to
	// (correctly empty) vector replay, keeping damage for the cleared region.
	// A recording with no draw commands is transparent by construction.
	if !rec.HasVisiblePaint() {
		c.mu.Lock()
		c.dropTransparentLocked(id, rec.Bounds())
		c.mu.Unlock()
		return image.Rectangle{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.allocEntry(id, c.width, c.height)
	if e == nil {
		return image.Rectangle{}, false
	}
	// Replay into the offscreen RT (FlushGPUWithView resolves queued ops and
	// offscreen RTs LoadOpClear first — stale content is replaced). The replay
	// targets the offscreen view, so its Fill/Stroke must not register damage
	// on the surface dc (otherwise every re-record would add layer-local
	// rects at the origin to the present damage union).
	//
	// Isolated sub-pass: same pass-ownership suspension as recordLocal —
	// the record's commands/flush must not touch the suspended main stream
	// (C8 root-cause fix; see the longer comment in recordLocal).
	defer c.dc.BeginOffscreenPass()()
	// Retained-record CPU scratch (render.ContextPassScratch): image
	// CPU fallbacks inside this pass land in a scratch pixmap; commit uploads
	// them into the view before the closing flush. Skipped for provably
	// GPU-only recordings (zero behavior change, hot path free).
	restoreScratch := func() {}
	scratchOK := false
	if rec.NeedsCPUPassScratch() {
		restoreScratch, scratchOK = c.dc.BeginPassScratch(
			passScratchRect(c.dc, image.Rect(0, 0, c.width, c.height), 0, 0, 2))
	}
	defer restoreScratch()
	c.dc.SetDamageTracking(false)
	_ = rec.Playback(recording.NewCanvasBackend(c.dc))
	if scratchOK {
		if _, err := c.dc.CommitPassScratchToView(e.slots[e.contentSlot].view); err != nil {
			fmt.Fprintf(os.Stderr, "TXSCRATCHERR id=%d w=%d h=%d err=%#v\n", id, c.width, c.height, err)
			c.releaseEntryLocked(e)
			delete(c.entries, id)
			return image.Rectangle{}, false
		}
	}
	err := c.dc.FlushGPUWithViewOffscreen(e.slots[e.contentSlot].view, uint32(c.width), uint32(c.height))
	c.dc.SetDamageTracking(true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "TXFLUSHERR id=%d w=%d h=%d err=%#v\n", id, c.width, c.height, err)
		// The fresh view may hold undefined content; drop the entry so later
		// blits replay vector instead of showing garbage.
		c.releaseEntryLocked(e)
		delete(c.entries, id)
		return image.Rectangle{}, false
	}
	// Damage must cover the cleared tail on shrink (previous ∪ current).
	e.prevBounds = e.bounds
	e.bounds = rec.Bounds()
	if os.Getenv("WR_RESIZE_DBG") == "1" {
		fmt.Fprintf(os.Stderr, "DBG record full id=%d w=%d h=%d\n", id, c.width, c.height)
	}
	e.lastUse = c.stamp
	e.recordedIn = c.recordFrame
	c.usedNow[id] = struct{}{}
	c.noteRerecord(id, "full")
	c.recordedBytes += uint64(c.width) * uint64(c.height) * 4
	c.FrameRerecord.Add(1)
	return e.bounds, true
}

// logFullWindow names one full-window (bounds-less) record for the
// WR_TEXDBG=1 probe: each cache key logs once per process — recording length,
// visibility and content bounds. The why tag tells the phase-1 decision
// ("full-record" = ~4MB double-buffered texture). Zero cost unless the
// env var is set.
func (c *PictureTextureCache) logFullWindow(pl *PictureLayer, why string) {
	if c == nil || pl == nil || os.Getenv("WR_TEXDBG") != "1" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.texDbgSeen == nil {
		c.texDbgSeen = make(map[uint64]struct{})
	}
	if _, ok := c.texDbgSeen[pl.CacheKey]; ok {
		return
	}
	c.texDbgSeen[pl.CacheKey] = struct{}{}
	fmt.Fprintf(os.Stderr, "TEXDBG why=%s key=%d paintOps=%d visible=%v bounds=%v\n",
		why, pl.CacheKey, pl.Recording.PaintOpCount(), pl.Recording.HasVisiblePaint(), pl.Recording.Bounds())
}

// pictureRecordBounds resolves the geometry a bounds-sized record of pl
// would use: the recording's content footprint (measured on the UI thread at
// FinishRecording, text included). False when the recording carries no
// geometry (full-surface record).
func pictureRecordBounds(pl *PictureLayer) (image.Rectangle, bool) {
	if pl == nil {
		return image.Rectangle{}, false
	}
	b := pl.Recording.Bounds()
	return b, !b.Empty()
}

// BoundsMismatch reports whether the cached entry's recorded geometry no
// longer matches the layer's live bounds. A match means the blit shows what
// a re-record would; a mismatch (e.g. a resize the retained path never
// re-recorded) must re-record instead of blitting stale content.
//
// Only the SIZE (Dx/Dy) is compared, never the position: scrolling shifts a
// band's layer-local origin while the margin-covered content stays valid
// (repositioned blit, no re-record by design), whereas a resize changes the
// size of every affected layer. Comparing positions would turn every small
// scroll step into a re-record and kill the margin optimization.
func (c *PictureTextureCache) BoundsMismatch(id uint64, b image.Rectangle) bool {
	if c == nil || b.Empty() {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[id]
	if e == nil || e.bounds.Empty() {
		return false
	}
	return e.bounds.Dx() != b.Dx() || e.bounds.Dy() != b.Dy()
}

// recordLocal records a display list into a texture sized to its content
// bounds (plus AA pad) instead of the full window — the common retained case
// (a cell or block) then costs a tiny RT instead of a full-surface one. The
// caller must be at a pure-translate CTM (no clips, rotation or scale): the
// layer-local origin is cancelled with a translate so commands land in the RT
// starting at b.Min (text bounds may start above the baseline, hence the
// offset).
func (c *PictureTextureCache) recordLocal(id uint64, rec *recording.Recording, b image.Rectangle) (image.Rectangle, bool) {
	if c == nil || c.dc == nil || id == 0 {
		return image.Rectangle{}, false
	}
	// Same stale-slot guards as record (bounds-sized variant): a transparent
	// re-record drops the texture and keeps damage for the cleared region.
	if !rec.HasVisiblePaint() {
		c.mu.Lock()
		c.dropTransparentLocked(id, b)
		c.mu.Unlock()
		return image.Rectangle{}, false
	}
	if b.Empty() {
		return image.Rectangle{}, false
	}
	// R1-2: width/height are cache state (BeginFrame rewrites them) — read
	// under mu like every other state access per the struct contract.
	c.mu.Lock()
	defer c.mu.Unlock()
	w := b.Dx() + 2
	h := b.Dy() + 2
	// The recording's footprint already carries the conservative AA/stroke
	// outset the UI-thread summary adds (a full-width 1px hairline measures
	// 2px past each edge), so a layer covering the surface legitimately
	// measures a few pixels over it. Refusing that footprint replays vector
	// every frame — C11's HUD band measured 1204×76 on a 1200×800 window and
	// never cached. Admit it at its exact size: the texture is allocated to
	// the full footprint and the copy is shifted by -b.Min, so no painted
	// pixel is cut (an earlier clamp to the surface dropped the far edge).
	// Footprints beyond oversizeSurfaceMultiple× the surface are refused:
	// they cost a multiple of the surface for content mostly off-screen, and
	// a scroll band taller than the window must replay its visible part
	// (85f7c1db stale-texture-baked-wrong-offset fix).
	if b.Dx() > oversizeSurfaceMultiple*c.width || b.Dy() > oversizeSurfaceMultiple*c.height {
		if c.oversized == nil {
			c.oversized = make(map[uint64]image.Rectangle)
		}
		c.oversized[id] = b
		// The refused band replaces whatever an earlier fitting band left:
		// keep the old entry and phase 2 blits it at its recorded offset
		// (content baked for another scroll position), so a scrolled text
		// band shows stale rows or blank instead of replaying vector.
		// Evict here — same contract as the flush-error path below — so a
		// miss always means vector replay of the current picture.
		if e := c.entries[id]; e != nil {
			c.releaseEntryLocked(e)
			delete(c.entries, id)
		}
		return image.Rectangle{}, false
	}
	if w <= 0 || h <= 0 {
		return image.Rectangle{}, false
	}
	e := c.allocEntry(id, w, h)
	if e == nil {
		return image.Rectangle{}, false
	}
	// Cancel the layer-local origin (device coords → user translate by /scale)
	// and shift by -b.Min so the picture replays into the RT starting at (0,0).
	scale := c.dc.DeviceScale()
	if scale <= 0 {
		scale = 1
	}
	// Isolated sub-pass: suspend the main frame stream so this record's
	// commands and flush never interleave with (or stash away) the surface's
	// queued ops — Skia per-surface GrRenderTargetContext ownership. Without
	// it, the mid-frame flush triggered prepareTarget to stash the mixed
	// queue and the texture recorded black (C8 root cause).
	defer c.dc.BeginOffscreenPass()()
	ox, oy := c.dc.TransformPoint(0, 0)
	tx, ty := -ox/scale-float64(b.Min.X), -oy/scale-float64(b.Min.Y)
	// Retained-record CPU scratch (render.ContextPassScratch): image CPU
	// fallbacks inside this pass land in a scratch pixmap; commit uploads
	// them into the view before the closing flush. Skipped for provably
	// GPU-only recordings (zero behavior change, hot path free).
	restoreScratch := func() {}
	scratchOK := false
	if rec.NeedsCPUPassScratch() {
		restoreScratch, scratchOK = c.dc.BeginPassScratch(passScratchRect(c.dc, b, tx, ty, 2))
	}
	defer restoreScratch()
	c.dc.Push()
	c.dc.Translate(tx, ty)
	c.dc.SetDamageTracking(false)
	_ = rec.Playback(recording.NewCanvasBackend(c.dc))
	if os.Getenv("WR_RECDBG") == "1" && w <= 80 && h <= 80 {
		clip, has := c.dc.ClipDeviceBoundsForDebug()
		viewPtr := uintptr(0)
		if e.contentSlot >= 0 && e.contentSlot < len(e.slots) {
			viewPtr = uintptr(unsafe.Pointer(e.slots[e.contentSlot].view.Pointer()))
		}
		fmt.Fprintf(os.Stderr, "RECL id=%d b=%v w=%d h=%d ox=%.1f oy=%.1f tx=%.1f ty=%.1f scale=%.2f clip=%v has=%v ops=%d pending=%d rec=%p view=%#x\n",
			id, b, w, h, ox, oy, tx, ty, scale, clip, has, rec.PaintOpCount(), c.dc.PendingGPUCount(), rec, viewPtr)
	}
	if scratchOK {
		if _, err := c.dc.CommitPassScratchToView(e.slots[e.contentSlot].view); err != nil {
			fmt.Fprintf(os.Stderr, "TXSCRATCHERR id=%d w=%d h=%d err=%v\n", id, w, h, err)
			c.releaseEntryLocked(e)
			delete(c.entries, id)
			return image.Rectangle{}, false
		}
	}
	err := c.dc.FlushGPUWithViewOffscreen(e.slots[e.contentSlot].view, uint32(w), uint32(h))
	c.dc.SetDamageTracking(true)
	c.dc.Pop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "TXFLUSHERR id=%d w=%d h=%d err=%v\n", id, w, h, err)
		// The fresh view may hold undefined content; drop the entry so later
		// blits replay vector instead of showing garbage.
		c.releaseEntryLocked(e)
		delete(c.entries, id)
		return image.Rectangle{}, false
	}
	// Damage must cover the cleared tail on shrink (previous ∪ current).
	e.prevBounds = e.bounds
	e.bounds = b
	e.off = b.Min
	if os.Getenv("WR_RESIZE_DBG") == "1" {
		fmt.Fprintf(os.Stderr, "DBG record local id=%d w=%d h=%d b=%v\n", id, w, h, b)
	}
	e.lastUse = c.stamp
	e.recordedIn = c.recordFrame
	c.usedNow[id] = struct{}{}
	c.noteRerecord(id, "local")
	c.recordedBytes += uint64(w) * uint64(h) * 4
	c.FrameRerecord.Add(1)
	return e.bounds, true
}

// evictForNew makes room for a new texture entry when the LRU cap is reached.
// NEVER victimizes a live-tree key (see SetLiveKeys): a live layer not yet
// blitted this frame looks "old" during phase 1 (lastUse = previous frame's
// stamp), and evicting it forces a needless re-record next frame — measured
// as sporadic single-layer shell rerecords in C4 at popup close. Victims come
// from non-live entries first (dismissed popups' orphans); if none exist the
// cache is genuinely over capacity with live content, so fall back to the
// oldest entry (correctness never depends on the cache). Always returns true.
func (c *PictureTextureCache) evictForNew() bool {
	max := c.effMaxLocked()
	if max <= 0 || len(c.entries) < max {
		return true
	}
	pick := func(skipLive bool) uint64 {
		var victim uint64
		var oldest uint64 = ^uint64(0)
		for id, e := range c.entries {
			if e == nil {
				continue
			}
			if _, used := c.usedNow[id]; used {
				continue
			}
			if skipLive && c.isLive(id) {
				continue
			}
			if e.lastUse < oldest {
				oldest = e.lastUse
				victim = id
			}
		}
		return victim
	}
	victim := pick(true)
	if victim == 0 {
		victim = pick(false)
	}
	if victim != 0 {
		if e := c.entries[victim]; e != nil {
			// The victim may be a layer that just left the tree (hover fades
			// churn one new key per tick). Its last painted footprint is the
			// only record of the pixels it left on the persistent surface;
			// BeginFrame's gone sweep cannot report it once the entry is
			// gone. Report it now, in this frame's damage, or the old glyph
			// survives under LoadOpLoad forever.
			if e.hasBlit && !e.lastBlit.Empty() && c.dc != nil {
				if os.Getenv("WR_GONE") == "1" {
					fmt.Fprintf(os.Stderr, "EVICT_DMG key=%d lastBlit=%v bounds=%v recFrame=%d\n",
						victim, e.lastBlit, e.bounds, e.recordedIn)
				}
				c.dc.TrackDamageRect(e.lastBlit)
				e.hasBlit = false
			}
			c.releaseEntryLocked(e)
		}
		delete(c.entries, victim)
		c.Evictions++
	}
	return true
}

// PurgeEvictable drops every cached layer texture that is neither in-flight
// this frame (usedNow) nor live in the current tree (liveKeys) for the
// texture-OOM recovery round. Releases are deferred so in-flight submissions
// keep sampling valid views; misses replay vector content on next blit.
func (c *PictureTextureCache) PurgeEvictable() (freed int64) {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for {
		victim := c.purgeVictimLocked()
		if victim == 0 {
			return freed
		}
		if e := c.entries[victim]; e != nil {
			c.releaseEntryLocked(e)
		}
		delete(c.entries, victim)
		c.Evictions++
		freed++
	}
}

// purgeVictimLocked picks the oldest entry outside the in-flight set and the
// live tree. 0 means only live/in-flight entries remain (kept: evicting them
// would force immediate re-records without relieving steady pressure).
func (c *PictureTextureCache) purgeVictimLocked() uint64 {
	var victim uint64
	var oldest uint64 = ^uint64(0)
	for id, e := range c.entries {
		if e == nil {
			continue
		}
		if _, used := c.usedNow[id]; used {
			continue
		}
		if c.isLive(id) {
			continue
		}
		if e.lastUse < oldest {
			oldest = e.lastUse
			victim = id
		}
	}
	return victim
}

// blit draws the cached texture for id at the current CTM (layer-local
// position). Returns false when the texture is absent (caller replays vector).
func (c *PictureTextureCache) blit(id uint64) bool {
	if c == nil || id == 0 || c.dc == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[id]
	if e == nil || e.contentSlot < 0 {
		return false // cache miss: caller replays vector
	}
	s := &e.slots[e.contentSlot]
	if s.view.IsNil() {
		return false
	}
	if os.Getenv("WR_VIEWDBG") == "1" && s.w <= 64 && s.h <= 64 {
		fmt.Fprintf(os.Stderr, "VIEW id=%d ptr=%p slot=%d w=%d h=%d off=%v\n", id, s.view.Pointer(), e.contentSlot, s.w, s.h, e.off)
	}
	// Device-pixel snap: a fractional blit origin
	// resamples the whole texture through the linear filter, smearing every
	// glyph of a scrolled text band. Rounding the destination keeps the baked
	// subpixel glyph layout intact while placing the quad texel-aligned (a
	// ≤0.5px global shift). Translate-only CTMs only; anything else draws at
	// the live origin (always correct, possibly resampled).
	ox, oy := float64(e.off.X), float64(e.off.Y)
	dx, dy := c.dc.TransformPoint(ox, oy)
	xx, xy := c.dc.TransformPoint(ox+1, oy)
	yx, yy := c.dc.TransformPoint(ox, oy+1)
	kx, ky := xx-dx, yy-dy
	const eps = 1e-9
	if math.Abs(xy-dy) < eps && math.Abs(yx-dx) < eps &&
		math.Abs(kx-ky) < eps*math.Max(1, math.Abs(kx)) && math.Abs(kx) > 1e-12 {
		ox += (math.Round(dx) - dx) / kx
		oy += (math.Round(dy) - dy) / ky
	}
	if os.Getenv("WR_BLIT_PROBE") == "1" && s.w <= 64 && s.h <= 64 {
		if px, py := c.dc.TransformPoint(ox, oy); px >= 280 && px <= 340 && py >= 495 && py <= 565 {
			// Card 0 icon: x-only and y-only probe copies, plus the
			// diagonal one that is known to render.
			c.dc.DrawGPUTexture(s.view, ox+70, oy, s.w, s.h)
			c.dc.DrawGPUTexture(s.view, ox, oy+40, s.w, s.h)
			c.dc.DrawGPUTexture(s.view, ox+70, oy+40, s.w, s.h)
			c.dc.SetRGBA(0, 1, 1, 1)
			c.dc.DrawRectangle(ox+69, oy+39, float64(s.w)+2, 1)
			_ = c.dc.Fill()
		}
	}
	c.dc.DrawGPUTexture(s.view, ox, oy, s.w, s.h)
	if os.Getenv("WR_BLIT_PX") == "1" && s.w <= 64 && s.h <= 64 && globalBlitPxLog < 12 {
		globalBlitPxLog++
		px, py := c.dc.TransformPoint(ox, oy)
		fmt.Fprintf(os.Stderr, "BLITPX id=%d px=%.1f py=%.1f w=%d h=%d\n", id, px, py, s.w, s.h)
	}
	if os.Getenv("WR_BLIT_MARK") == "1" && s.w <= 64 && s.h <= 64 {
		// Diagnostic: prove the quad reached the surface even when the
		// texture content is blank.
		c.dc.SetRGBA(1, 0, 1, 1)
		c.dc.DrawRectangle(ox+2, oy+2, 3, 3)
		_ = c.dc.Fill()
	}
	// Offset-only move damage (Flutter layer-diff semantics): the texture
	// is reused without re-record, so phase-2 re-record damage stays empty.
	// Damage old ∪ new footprints or the old pixels survive under LoadOpLoad.
	// The damaged rect must be the ACTUAL drawn texture quad (s.w×s.h at the
	// device-snapped origin), not e.bounds: the texture carries a 1px AA
	// outset on each side and, once rotated, its four-corner AABB is larger
	// than the tighter recording bounds. Reporting the smaller rect leaves
	// stale glyph shards at the corners when the composite scissors to
	// damage (P1 persistent surface) — P0's full repaint and the OS 4-frame
	// buffer-age union both masked it.
	if s.w > 0 && s.h > 0 {
		q := image.Rect(int(math.Floor(ox)), int(math.Floor(oy)),
			int(math.Floor(ox))+s.w, int(math.Floor(oy))+s.h)
		cur := transformBounds4(c.dc, q)
		// Rotating blits move continuously: integer-AABB equality misses
		// sub-pixel motion (stuck-then-jump frames), so a rotated blit
		// always damages old ∪ new. Static rotation still converges: with
		// no motion the union equals the footprint and later frames carry
		// no new damage once the ticker stops demanding frames.
		rotating := math.Abs(xy-dy) >= eps || math.Abs(yx-dx) >= eps
		if e.hasBlit && (rotating || cur != e.lastBlit) {
			u := cur.Union(e.lastBlit)
			if !u.Empty() {
				if os.Getenv("WR_P2CHK") == "1" && int64(u.Dx())*int64(u.Dy()) >= 4*int64(c.width)*int64(c.height)/5 {
					fmt.Fprintf(os.Stderr, "P2CHK blitmove id=%d rotating=%v cur=%v last=%v w=%d h=%d off=%v\n",
						id, rotating, cur, e.lastBlit, s.w, s.h, e.off)
				}
				c.dc.TrackDamageRect(u)
			}
		}
		e.lastBlit, e.hasBlit = cur, true
	}
	if os.Getenv("WR_RESIZE_DBG") == "1" {
		fmt.Fprintf(os.Stderr, "DBG blit id=%d w=%d h=%d off=%v\n", id, s.w, s.h, e.off)
	}
	e.lastUse = c.stamp
	c.usedNow[id] = struct{}{}
	c.FrameSkip.Add(1)
	return true
}

// Bounds returns the last recorded geometry bounds for id.
func (c *PictureTextureCache) Bounds(id uint64) image.Rectangle {
	if c == nil {
		return image.Rectangle{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[id]; e != nil {
		return e.bounds
	}
	return image.Rectangle{}
}

// PrevBounds returns the geometry bounds from before this frame's
// re-record (empty unless recorded in the current frame). Damage for a
// re-recorded layer is the union of previous and current bounds so
// shrunk-away pixels are repainted (Flutter damage semantics).
func (c *PictureTextureCache) PrevBounds(id uint64) image.Rectangle {
	if c == nil {
		return image.Rectangle{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[id]; e != nil && e.recordedIn == c.recordFrame {
		return e.prevBounds
	}
	return image.Rectangle{}
}

// admissionThreshold mirrors Flutter RasterCache access_threshold default
// (flow/raster_cache.h): a picture earns its texture only after more than
// this many consecutive unchanged sightings; changed content replays vector
// directly (DisplayListRasterCacheItem::PrerollFinalize ... else kNone).
const admissionThreshold = 3

// oversizeSurfaceMultiple bounds a bounds-sized layer texture to this many
// times the surface in each dimension (see recordLocal). The recording pad
// only puts a full-surface layer a few pixels over; beyond 2× the surface a
// texture stops buying anything — the content is mostly off-screen and a
// scroll band must replay its visible part instead.
const oversizeSurfaceMultiple = 2

// markChanged restarts stability and counts consecutive changed frames.
// Returns the churn count including this frame: 1 means first-dirty
// (record immediately — one-shot changes keep today's wave), 2+ means
// sustained churn (refuse the texture, replay vector with damage).
func (c *PictureTextureCache) markChanged(id uint64) int {
	if c == nil || id == 0 {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stable == nil {
		c.stable = make(map[uint64]int)
	}
	if c.churn == nil {
		c.churn = make(map[uint64]int)
	}
	c.stable[id] = 0
	n := c.churn[id] + 1
	c.churn[id] = n
	return n
}

// markStableSight counts one unchanged sighting (and ends any churn);
// reports true once the count passes admissionThreshold
// (Flutter accesses_since_visible > threshold).
func (c *PictureTextureCache) markStableSight(id uint64) bool {
	if c == nil || id == 0 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stable == nil {
		c.stable = make(map[uint64]int)
	}
	if c.churn == nil {
		c.churn = make(map[uint64]int)
	}
	c.churn[id] = 0
	n := c.stable[id] + 1
	c.stable[id] = n
	return n > admissionThreshold
}

// refuseChanged drops any stale entry (a later clean blit would paint it
// over correct screen content) and notes current bounds for phase-2 damage
// so the vector replay reaches the screen under LoadOpLoad present. Same
// evict+damage contract as the oversized refusal: never a hole.
func (c *PictureTextureCache) refuseChanged(id uint64, b image.Rectangle) {
	if c == nil || id == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[id]; e != nil {
		// Flutter/Skia damage = previous ∪ current: a refusal often follows a
		// SHRINK of the layer content, and the dropped entry's old bounds are
		// the only record of the cleared tail — current bounds alone leave
		// the tail unpainted under a LoadOpLoad present (ghost glyphs).
		if !e.bounds.Empty() {
			b = b.Union(e.bounds)
		}
		c.releaseEntryLocked(e)
		delete(c.entries, id)
	}
	if !b.Empty() {
		if c.refused == nil {
			c.refused = make(map[uint64]image.Rectangle)
		}
		c.refused[id] = b
	}
}

// RefusedBounds returns the damage bounds noted for an admission-refused
// layer this frame (empty when the layer recorded normally).
func (c *PictureTextureCache) RefusedBounds(id uint64) image.Rectangle {
	if c == nil {
		return image.Rectangle{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.refused[id]
}

// OversizedBounds returns the bounds refused this frame for exceeding the
// surface (empty when the layer cached normally).
func (c *PictureTextureCache) OversizedBounds(id uint64) image.Rectangle {
	if c == nil {
		return image.Rectangle{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.oversized[id]
}

// Has reports whether a live texture entry exists for id.
func (c *PictureTextureCache) Has(id uint64) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[id]
	return e != nil && e.contentSlot >= 0 && !e.slots[e.contentSlot].view.IsNil()
}

// RecordedThisFrame reports whether id was re-recorded in the current frame
// (recordedIn matches the current recordFrame). Used to emit damage rects for
// exactly the layers whose textures were refreshed — blits do NOT count.
func (c *PictureTextureCache) RecordedThisFrame(id uint64) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[id]
	return e != nil && e.recordedIn == c.recordFrame
}

// Len returns the number of live texture entries (tests).
func (c *PictureTextureCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// RecordForTest is the exported record for unit tests (no-GPU degrades).
func (c *PictureTextureCache) RecordForTest(id uint64, rec *recording.Recording) (image.Rectangle, bool) {
	return c.record(id, rec)
}

// TexturedStats mirrors RasterStats for the textured composite path.
type TexturedStats struct {
	RasterLayerCount  int
	SkippedLayerCount int
	ReplayedOps       int
	// LayersVisited counts every layer walked by the phase-2 composite walk
	// (containers included). LayersCulled counts subtrees skipped by damage
	// culling; P0 has no culling yet, so it stays 0 until P2.
	LayersVisited int
	LayersCulled  int
	// BlitsIssued counts cached texture blits issued by phase 2 (picture
	// textures + texture layers). Filter-result DrawImage calls are not
	// texture blits and do not increment it.
	BlitsIssued int
	// RejectedUnsealed marks a refused composite: the packet never sealed
	// (R2-1 — every BuildPacket seals, so this only fires on hand-rolled
	// packets bypassing the builders). Fail closed with zero counts.
	RejectedUnsealed bool
	// FiltersApplied counts color/image filter layers applied this frame
	FiltersApplied int
	// ShellSkip / ShellRerecord are the shell-partition portions of this
	// frame's blits / texture re-records.
	ShellSkip     int64
	ShellRerecord int64
	// TexturesPainted counts texture layers whose source drew pixels this
	// frame; TexturesMissed counts the ones that resolved to nothing
	// (unregistered producer / no device). A retained video window with
	// painted==0 and visited>0 is a hole, not a skip.
	TexturesPainted int
	TexturesMissed  int
	// DamageRects are the dirty layer geometry rects (logical coords) for
	// PresentFrameDamageRects / TrackDamageRect.
	DamageRects []image.Rectangle
}

// CompositeFramePacketTextured composites a packet via the retained texture
// path: dirty PictureLayers re-record into cached offscreen textures (phase 1,
// same CTM/clip walk as composite so picture ops land correctly), then the
// tree is composited with texture blits only (phase 2) so the frame is GPU
// blit-only and damage rects (dirty layer bounds) drive LoadOpLoad scissor.
//
// Layers without a cacheable texture (CacheKey==0, no GPU, filter/backdrop
// layers) fall back to direct vector replay in phase 2 — the frame may then
// leave blit-only (honest degradation: MSAA full clear, content still correct).
func CompositeFramePacketTextured(pkt *FramePacket, dc *render.Context, tex *PictureTextureCache) TexturedStats {
	return compositeFramePacketTextured(pkt, dc, tex, false)
}

// CompositeFramePacketTexturedFullVector composites with texture blits
// disabled — every picture layer vector-replays its recording. The snapshot
// evidence channel uses this for byte-stable, AA-identical captures that do
// not depend on GPU texture sampling state. The GPU blit→pixmap readback path
// is independently verified (TestCompositeTexturedGPUBlitToPixmap, K1-②).
// Snapshots are one-shot captures with a 3s budget, so vector cost is fine.
func CompositeFramePacketTexturedFullVector(pkt *FramePacket, dc *render.Context, tex *PictureTextureCache) TexturedStats {
	return compositeFramePacketTextured(pkt, dc, tex, true)
}

func compositeFramePacketTextured(pkt *FramePacket, dc *render.Context, tex *PictureTextureCache, forceVector bool) TexturedStats {
	st := TexturedStats{}
	if pkt == nil || dc == nil || tex == nil {
		return st
	}
	// R2-1: the handoff is sealed packets only. Unsealed input means a
	// builder was bypassed — refuse instead of rasterizing a half-built
	// packet (no draw, honest flag).
	if !pkt.Sealed {
		st.RejectedUnsealed = true
		return st
	}
	tex.BeginFrame()
	if tex.filterCache != nil {
		tex.filterCache.BeginFrame()
	}
	dirty := map[uint64]struct{}{}
	for _, id := range pkt.DirtyLayerIDs {
		dirty[id] = struct{}{}
	}
	// Shell partitioning: shell-tagged boundaries report their
	// skip/rerecord separately from the totals.
	var frameShellSkip, frameShellRerecord atomic.Int64

	// P6 P2: predict this frame's damage while phase 1 makes its record
	// decisions (composite_damage.go). Rules mirror phase 2's emission sites
	// one-to-one so the union stays a SUPERSET; it seeds from the
	// pre-composite FrameDamage — MarkFullRedraw full rects (force frames),
	// the gone/evict lastBlit sweeps, direct draws the embedder made first.
	acc := &damageAccumulator{}
	acc.addSeed(dc.FrameDamage(), dc.DeviceScale())

	// Phase 1: re-record every dirty / NeedsRaster PictureLayer into its
	// texture, walking the same CTM/clip chain as the composite below so
	// layer-local picture ops land at the correct surface position. Layers
	// without a cached texture yet (first retained frame after a warm-up /
	// resize full paint, or cache eviction) re-record too — otherwise the
	// phase-2 fallback would vector-replay them every frame (blit-only lost).
	// Under a pure-translate CTM (no clip / rotate / scale) a picture with
	// geometry records into a bounds-sized texture (recordLocal) instead of a
	// full-surface one — that is what keeps a big grid within the GPU's
	// texture budget.
	// underShell tracks whether the current walk path is inside a
	// Shell-tagged boundary — re-records/blits there count into the shell
	// partition instead of the main totals only.
	//
	// Rotation / non-1 scale do NOT disqualify a picture: phase 1 records
	// the untransformed content (pushRecordCTM strips rotation/scale) into
	// a bounds texture, and phase 2 blits it through the live CTM
	// (DrawGPUTexture full quad), so one recording serves every transform
	// frame. Only a clip under a rotating/scaling ancestor falls back to
	// vector replay (the record holds untransformed content while the
	// composite clip would rotate, so the shapes would mismatch) — decided
	// at the same place the raster cache decides it
	// (RasterCache::CanRasterCachePicture).
	// Clip-only chains stay CACHEABLE: a clip does not bend coordinates
	// (the CTM stays a pure translate), so recordLocal's translation
	// cancel is exact and the composite-time clip crops the bounds texture
	// back — this keeps viewport-clipped list cells on cheap textures (C4).
	var rasterWalk func(l Layer, rotDepth int, noCache bool, underShell bool, compM render.Matrix)
	rasterWalk = func(l Layer, rotDepth int, noCache bool, underShell bool, compM render.Matrix) {
		if l == nil {
			return
		}
		pl, isPic := l.(*PictureLayer)
		// P6 P2: mirror the COMPOSITE transform (pushCompositeCTM) as a pure
		// matrix for damage prediction — this walk pushes the record CTM on
		// the dc (rotation/scale stripped), so phase-2 quads under rotating
		// ancestors are predicted through compM instead of dc.TransformPoint.
		childCompM := compositeLayerMatrix(compM, l)
		if bl, isBnd := l.(*BoundaryLayer); isBnd && bl.Shell {
			underShell = true
		}
		// Clip under a rotating/scaling ancestor stays on vector replay:
		// the record holds untransformed content while the composite clip
		// would rotate, so the shapes would mismatch.
		childNoCache := noCache
		if rotDepth > 0 {
			if cr, ok := l.(*ClipRectLayer); ok && cr.W > 0 && cr.H > 0 {
				childNoCache = true
			}
			if crr, ok := l.(*ClipRRectLayer); ok && crr.W > 0 && crr.H > 0 {
				childNoCache = true
			}
		}
		childRot := rotDepth + nonTranslating(l)
		pushCtx := pushRecordCTM(dc, l)
		// P6 P2 phase-1 damage prediction (superset of phase-2 emission; the
		// rules sit next to the mirror sites in composite_damage.go).
		if !isPic {
			switch t := l.(type) {
			case *TextureLayer:
				if t.W > 0 && t.H > 0 {
					r := image.Rect(int(math.Floor(t.X)), int(math.Floor(t.Y)),
						int(math.Ceil(t.X+t.W)), int(math.Ceil(t.Y+t.H)))
					acc.add(transformRectByMatrix(compM, r))
				}
			case *ColorFilterLayer, *ImageFilterLayer:
				predictFilterDamage(l, acc, tex, dirty, compM)
			case *BackdropFilterLayer:
				// Backdrop samples the whole parent canvas — output depends
				// on pixels outside any provable bound (P6 doc P2-4:
				// backdrop 全量).
				acc.markUnbounded()
			case *ClipRectLayer:
				if t.FullAreaDamage && t.W > 0 && t.H > 0 {
					// 滚动位移帧：视口 clip 全区域计入 damage 预测（内容以
					// transform 整体位移、录制不重录——位移露出区不发会被
					// damage 缺口留成残影，2026-11-21）
					r := image.Rect(int(math.Floor(t.X)), int(math.Floor(t.Y)),
						int(math.Ceil(t.X+t.W)), int(math.Ceil(t.Y+t.H)))
					acc.add(transformRectByMatrix(compM, r))
				}
			default:
				switch l.(type) {
				case *ContainerLayer, *OffsetLayer, *BoundaryLayer,
					*ClipRectLayer, *ClipRRectLayer, *TransformLayer, *OpacityLayer:
					// phase 2 recurses normally — children predict themselves
				default:
					// Unknown kinds and DirtyLayer take phase 2's isolated
					// compositeLayer path (sprites repaint dynamically):
					// bounds unprovable → full composite this frame.
					acc.markUnbounded()
				}
			}
		}
		if isPic && (noCache || pl.CacheKey == 0) {
			// Key-less / noCache pictures: phase 2 vector-replays them every
			// frame with self-tracking damage, but the P2 gate plans from
			// THIS phase's accumulator — without a prediction here the gate
			// union misses the replay region and an active gate clips the
			// replay out (scrollbar invisible under an active gate,
			// 2026-11-21 滑块不显示根因之二).
			if b, haveBounds := pictureRecordBounds(pl); haveBounds && !b.Empty() {
				acc.add(transformRectByMatrix(compM, b))
			}
		}
		if isPic && !noCache && pl.CacheKey != 0 {
			_, dirtyID := dirty[pl.LayerID()]
			record := dirtyID || pl.NeedsRaster || !tex.Has(pl.CacheKey)
			refusedNow := false
			b, haveBounds := pictureRecordBounds(pl)
			mismatch := false
			if !record && haveBounds && tex.BoundsMismatch(pl.CacheKey, b) {
				// Geometry moved without dirt: a resize recovery frame
				// direct-paints the new sizes live but never refreshes
				// retained records (nor marks them — the paint already
				// happened). Blitting the old entry would show stale
				// rows/rects at the recorded offset, so re-record here.
				// Only clean layers pay the bounds computation, and only
				// truly moved layers re-record (static content still skips).
				record = true
				mismatch = true
			}
			changed := dirtyID || pl.NeedsRaster
			admit := true
			if !mismatch && haveBounds && !b.Empty() &&
				pl.Recording.PaintOpCount() > 0 {
				// Texture admission (see admissionThreshold): the first
				// dirty frame records immediately (one-shot changes keep
				// today's record wave); sustained churn replays vector
				// instead; only unchanged sightings past the threshold may
				// (re)establish the texture. Bounds-less and empty recordings
				// keep the legacy immediate record (nothing to damage).
				//
				// Count EVERY sighting, cached or not — Flutter's
				// RasterCache::MarkSeen runs in PrerollFinalize each frame
				// and UpdateCacheEntry only rasterizes when needed. Gating
				// the accounting on `record` left churn unreset on clean
				// blit frames, so a layer that changes once every few frames
				// (a 10 Hz HUD) hit count 2 on its second change and was
				// refused as sustained churn.
				if changed {
					admit = tex.markChanged(pl.CacheKey) < 2
				} else {
					admit = tex.markStableSight(pl.CacheKey)
				}
			}
			if record && !admit && changed {
				// Refused: stale entry (if any) must go — a later clean
				// frame would blit it over correct screen content.
				// Phase 2 replays vector with current-bounds damage.
				tex.refuseChanged(pl.CacheKey, b)
				refusedNow = true
				pl.NeedsRaster = false
			} else if record && admit {
				var ok bool
				// Bounds-sized recordLocal also under clip/rotate CTM
				// (restr > 0): the texture only covers the recording
				// geometry; the composite-time scissor/clip crops it back,
				// identical to what a full-surface texture would show. This
				// keeps scrolled list cells (viewport clip → restr=1) off
				// full-window textures — 200+ of those exhaust GPU memory
				// (C4 measured "Not enough memory left" + endless shell
				// re-records).
				if !b.Empty() {
					_, ok = tex.recordLocal(pl.CacheKey, pl.Recording, b)
				} else {
					// R6-1 probe: full-window records are ~4MB each
					// double-buffered; log each key's shape once so a debug
					// run names the layers that need bounds. A recording
					// with no geometry AND no visible paint (zero-size
					// OnPaint baked empty) is refused inside record: it
					// takes no texture and phase 2 vector-replays it, which
					// paints nothing either — same no-hole contract the
					// bounds-less OnPaint skip upheld.
					tex.logFullWindow(pl, "full-record")
					_, ok = tex.record(pl.CacheKey, pl.Recording)
				}
				if ok {
					st.RasterLayerCount++
					if underShell {
						frameShellRerecord.Add(1)
						if os.Getenv("WR_SHELL_DBG") == "1" {
							fmt.Fprintf(os.Stderr, "SHELLDBG rr id=%d dirty=%v has=%v t=%v\n",
								pl.CacheKey, dirtyID, tex.Has(pl.CacheKey), time.Now().Format("15:04:05.000"))
						}
					}
				}
				pl.NeedsRaster = false
			}
			// P6 P2: additive superset of the phase-2 damage this layer will
			// emit (mirror sites: 1832 re-record prev∪current, 1799 refused
			// bounds, 1809 replay four-corner, blit()'s move quad ∪ lastBlit).
			if tex.RecordedThisFrame(pl.CacheKey) {
				if q, ok := tex.BlitQuad(pl.CacheKey); ok {
					acc.add(transformRectByMatrix(compM, q))
				}
				if lb, ok := tex.BlitFootprint(pl.CacheKey); ok {
					acc.add(lb)
				}
				if pb := tex.PrevBounds(pl.CacheKey); !pb.Empty() {
					acc.add(transformRectByMatrix(compM, pb))
				}
			} else {
				// Vector replay (refused / record failed / noCache / no cache
				// key): the replayed Fill/Stroke/Text ops self-track damage
				// via the dc (context_draw.go Fill → trackDamage), so the
				// whole recording footprint must be predicted regardless of
				// the 1809 emission gate.
				willReplay := refusedNow || record
				if willReplay && haveBounds && !b.Empty() {
					acc.add(transformRectByMatrix(compM, b))
				}
				if !willReplay && haveBounds && !b.Empty() {
					// Blitting unchanged content: move damage superset —
					// exactly blit()'s rule: rotating blits move continuously
					// (always damage cur ∪ lastBlit); translate-only blits
					// compare the device-snapped quad so a frozen frame
					// reports no motion. The rotating quad is layer-local and
					// must go through the composite matrix before unioning
					// with the surface-coords footprint.
					if rotDepth > 0 {
						if q, ok := tex.BlitQuad(pl.CacheKey); ok {
							qSurf := transformRectByMatrix(compM, q)
							if lb, has := tex.BlitFootprint(pl.CacheKey); has {
								acc.add(qSurf.Union(lb))
							} else {
								acc.add(qSurf)
							}
						}
					} else if q, ok := tex.SnappedBlitQuad(dc, pl.CacheKey); ok {
						if lb, has := tex.BlitFootprint(pl.CacheKey); has {
							if q != lb {
								acc.add(q.Union(lb))
							}
						} else {
							acc.add(q)
						}
					}
				}
			}
		} else if isPic {
			// noCache / no cache key: phase 2 vector-replays every frame and
			// the replayed ops self-track damage via the dc, so the whole
			// recording footprint is predicted unconditionally.
			if !pl.Recording.Bounds().Empty() {
				acc.add(transformRectByMatrix(compM, pl.Recording.Bounds()))
			}
		}
		for _, ch := range l.Children() {
			rasterWalk(ch, childRot, childNoCache, underShell, childCompM)
		}
		popCompositeCTM(dc, pushCtx)
	}
	// forceVector（快照证据通道）强制全矢量重放；WR_NOCACHE 保留为调试开关。
	allNoCache := forceVector || os.Getenv("WR_NOCACHE") == "1"
	rasterWalk(pkt.Root, 0, allNoCache, false, render.Identity())
	rasterWalk(pkt.Overlay, 0, allNoCache, false, render.Identity())

	// Phase 2: composite paint order — texture blits for cached pictures,
	// vector replay fallback otherwise, attribute layers via canvas state.
	// Damage rects for re-recorded layers are emitted here under the composite
	// CTM (bounds are layer-local; TrackDamageRect needs surface coords).
	// Rotated cached layers blit their untransformed texture through the
	// live CTM (DrawGPUTexture full-quad); transformBounds maps all four
	// corners so a rotated blit dirties its rotated footprint. Only clips
	// under rotation fall back to vector replay (record/composite clip
	// shapes would mismatch).
	//
	// P6 P2: when the clip gate holds (persistent surface + validity, damage
	// < 85% coverage, no unbounded effect), the composite is clipped to the
	// predicted damage union and subtrees whose footprints miss it are
	// skipped entirely — Flutter Preroll(clip_rect) + canvas.ClipRect parity.
	// Intersecting layers are ALL painted (never dirty-only).
	gate := planCompositeClip(dc, acc)
	// Gate inactive = the composite drew EVERY layer uncapped; the swapchain
	// FBO is fully correct even where the tracked damage has holes. The
	// present must copy the full window (a partial scissored copy strands
	// mid-scroll content in the window buffer — the scroll ghost).
	if !gate.active {
		dc.MarkCompositeFull()
	} else if !gate.union.Empty() {
		// P6 P2 damage-slice repaint (Flutter partial-repaint contract): the
		// clipped slice is repainted from scratch — backdrop write first, then
		// every layer intersecting the slice. Two invariants this upholds:
		//
		//  1. The slice ends up holding EXACTLY this frame's content, even
		//     where the tree paints no opaque backdrop: under LoadOpLoad the
		//     pixels a layer vacated used to keep their old content (alpha
		//     text/icons never wash them), so the surface accumulated
		//     mixed-offset copies — the scroll ghost.
		//  2. The present damage must be a SUPERSET of the surface change
		//     set. The change set is the slice (phase 2 never draws outside
		//     the clip), but per-layer emissions have holes: the full-window
		//     backdrop blit and layers that left the viewport clip and
		//     returned at the same device position both see cur == lastBlit
		//     and emit no move damage. Tracking the slice closes those holes;
		//     the GL/EGL present unions it with the buffer-age history, so a
		//     holed history can no longer strand stale back-buffer regions.
		//
		// The backdrop write replaces pixels (opaque: source-over with A=1;
		// translucent: BlendCopy) so the slice never blends against stale
		// content. Embedder windows set the color via SetSliceBackdrop;
		// unset (snapshot replays) keeps the old persistence semantics.
		//
		// The repaint covers the union bbox (clip below is the union), but the
		// present damage is reported per predicted rect: disjoint dirty regions
		// (two distant hot spots) keep independent slices, so the present plan
		// can still pick damage_multi instead of collapsing them into one union
		// scissor. The backdrop Fill itself would auto-track the union bbox, so
		// damage tracking is suspended across it (same pattern as recordLocal)
		// and the slices are reported explicitly.
		dc.SetDamageTracking(false)
		tex.writeSliceBackdrop(dc, gate.union)
		dc.SetDamageTracking(true)
		for _, s := range gate.slices {
			dc.TrackDamageRect(s)
		}
	}
	if os.Getenv("WR_P2DBG") == "1" {
		fmt.Fprintf(os.Stderr, "P2DBG unbounded=%v rects=%d union=%v clipSafe=%v projId=%v win=%dx%d gate=%v\n",
			acc.unbounded, len(acc.rects), acc.union, dc.CompositeClipSafe(),
			dc.Projection().IsIdentity(), dc.Width(), dc.Height(), gate.active)
	}
	wrP2CHK := os.Getenv("WR_P2CHK") == "1"
	var p2chkPre []image.Rectangle
	clipPushed := false
	if gate.active {
		if wrP2CHK {
			p2chkPre = append(p2chkPre, dc.FrameDamage()...)
		}
		if !gate.union.Empty() {
			dc.Push()
			dc.ClipRect(float64(gate.union.Min.X), float64(gate.union.Min.Y),
				float64(gate.union.Dx()), float64(gate.union.Dy()))
			clipPushed = true
		}
	}
	var compositeWalk func(l Layer, rotDepth int, noCache bool, underShell bool)
	compositeWalk = func(l Layer, rotDepth int, noCache bool, underShell bool) {
		if l == nil {
			return
		}
		st.LayersVisited++
		// P6 P2: skip layers whose painted footprint provably misses the
		// damage union — the persistent surface already holds their pixels.
		// A culled container skips its whole subtree.
		if gate.active && compositeCullable(l, dc, gate.union, tex, dirty) {
			st.LayersCulled++
			return
		}
		if bl, isBnd := l.(*BoundaryLayer); isBnd && bl.Shell {
			underShell = true
		}
		childNoCache := noCache
		if rotDepth > 0 {
			if cr, ok := l.(*ClipRectLayer); ok && cr.W > 0 && cr.H > 0 {
				childNoCache = true
			}
			if crr, ok := l.(*ClipRRectLayer); ok && crr.W > 0 && crr.H > 0 {
				childNoCache = true
			}
		}
		childRot := rotDepth + nonTranslating(l)
		if pl, ok := l.(*PictureLayer); ok {
			blitOK := false
			if pl.Recording.PaintOpCount() > 0 {
				if !noCache && pl.CacheKey != 0 {
					if underShell && tex.blit(pl.CacheKey) {
						frameShellSkip.Add(1)
						blitOK = true
					} else {
						blitOK = tex.blit(pl.CacheKey)
					}
					if blitOK {
						st.BlitsIssued++
					}
				}
				if os.Getenv("WR_CARD_NOCACHE") == "1" {
					// Diagnostic: force vector replay for the catalog band and
					// damage the replay footprint.
					if r := transformBounds(dc, pl.Recording.Bounds()); r.Min.Y < 640 && r.Max.Y > 460 {
						blitOK = false
						st.DamageRects = append(st.DamageRects, transformBounds4(dc, pl.Recording.Bounds()))
					}
				}
				if !blitOK {
					// cache miss / no cache key / clip under rotation:
					// vector replay fallback. OnPaint content is part of
					// the recording (built on the UI thread), so replay
					// alone leaves no hole.
					st.ReplayedOps += pl.Recording.PaintOpCount()
					_ = pl.Recording.Playback(recording.NewCanvasBackend(dc))
					// Oversized layers replay vector every frame only while the
					// replay actually paints inside the surface: stashing the
					// layer-local bounds would damage the union of the
					// visible window plus the (possibly huge) off-surface
					// tail, and a tall scroll list flapping between cached
					// bands reports near-full-surface damage on steady
					// spin-only frames. Damage is reported by the replayed
					// picture bounds below (RecordedThisFrame), clipped to
					// the surface by PresentWithAuto.
					// Admission-refused layers replay vector the same
					// way: damage current bounds or the replay never
					// reaches the screen.
					if rb := tex.RefusedBounds(pl.CacheKey); !rb.Empty() {
						st.DamageRects = append(st.DamageRects, transformBounds(dc, rb))
					}
				}
				// Vector fallback under rotation/scale or clip-under-rotation:
				// the recording's footprint is the four-corner CTM transform
				// of its bounds — an axis-aligned bounds transform would
				// under-dirty the corners and leave stale shards on screen.
				// Cached rotated blits skip this: blit() already emits
				// old∪new move damage via four-corner transformBounds.
				if !blitOK && (rotDepth > 0 || noCache) && !pl.Recording.Bounds().Empty() {
					st.DamageRects = append(st.DamageRects,
						transformBounds4(dc, pl.Recording.Bounds()))
				}
			}
			if os.Getenv("WR_FORCE_RERECORD") == "1" {
				if rr := transformBounds(dc, pl.Recording.Bounds()); rr.Min.Y >= 480 && rr.Max.Y <= 620 {
					pl.NeedsRaster = true
				}
			}
			if os.Getenv("WR_CARD_DBG") == "1" {
				r := transformBounds(dc, pl.Recording.Bounds())
				if r.Min.Y < 640 && r.Max.Y > 460 {
					fmt.Fprintf(os.Stderr, "CARDL f=%d id=%d ops=%d rec=%v blit=%v bounds=%v dmgN=%d recPtr=%p\n",
						tex.recordFrame, pl.CacheKey, pl.Recording.PaintOpCount(),
						tex.RecordedThisFrame(pl.CacheKey), blitOK, r, len(st.DamageRects), pl.Recording)
				}
			}
			// Re-recorded layers damage previous ∪ current bounds. This
			// sits outside the empty-picture gate above on purpose: a layer
			// cleared to empty keeps a viewless shell carrying its previous
			// region (dropTransparent), and skipping damage here leaves the
			// stale pixels until an incidental full repaint
			// (second-backspace ghost).
			if pl.CacheKey != 0 && tex.RecordedThisFrame(pl.CacheKey) {
				b := tex.Bounds(pl.CacheKey).Union(tex.PrevBounds(pl.CacheKey))
				if !b.Empty() {
					st.DamageRects = append(st.DamageRects, transformBounds(dc, b))
				}
			}
			return // leaf
		}
		if tl, ok := l.(*TextureLayer); ok {
			// Texture leaves never enter the raster cache and damage whenever
			// they paint: the producer rewrites the texture in place with no
			// UI-tree change, so there is no dirty flag to wait on — a cached
			// blit would freeze the frame (Flutter texture_layer.cc paints and
			// adds its frame every pass). A miss (source gone) damages its rect
			// only if this layer painted before: steady retained frames do not
			// clear, so a previously painted region must be repainted after the
			// producer closes; a layer that never painted covers nothing and
			// must not dirty the surface. The layers underneath repaint it.
			_, drawn := paintTextureLayer(tl, dc)
			if drawn {
				st.TexturesPainted++
				st.BlitsIssued++
			} else {
				st.TexturesMissed++
			}
			if drawn || tl.painted {
				if r := textureLayerDamage(dc, tl); !r.Empty() {
					st.DamageRects = append(st.DamageRects, r)
				}
			}
			return // leaf
		}
		pushCtx := pushCompositeCTM(dc, l)
		switch t := l.(type) {
		case *ContainerLayer:
			for _, ch := range l.Children() {
				compositeWalk(ch, rotDepth, childNoCache, underShell)
			}
		case *OffsetLayer, *BoundaryLayer, *ClipRectLayer, *ClipRRectLayer,
			*TransformLayer:
			for _, ch := range l.Children() {
				compositeWalk(ch, childRot, childNoCache, underShell)
			}
		case *OpacityLayer:
			op := t.Opacity
			if op < 0 {
				op = 0
			}
			if op > 1 {
				op = 1
			}
			if op >= 1-1e-9 {
				for _, ch := range l.Children() {
					compositeWalk(ch, rotDepth, childNoCache, underShell)
				}
				break
			}
			if op <= 1e-9 {
				break
			}
			// Normal opacity group is a paint-alpha fast path (no RT, no
			// vector draws) — keeps the frame blit-only.
			dc.PushLayer(render.BlendNormal, op)
			for _, ch := range l.Children() {
				compositeWalk(ch, rotDepth, childNoCache, underShell)
			}
			dc.PopLayer()
		case *ColorFilterLayer, *ImageFilterLayer:
			// R20 filtered-subtree result cache: unchanged frames blit the
			// previous result (DrawImage genID keeps the GPU image-cache
			// entry warm → blit-only); only parameter changes or dirty
			// subtrees re-pay the CPU filter pass. Transform subtrees keep
			// the honest per-frame isolated path (bounds under rotation is
			// not approximated here).
			if compositeFilterCached(l, dc, tex, dirty, &st) {
				break
			}
			// Filter layers on the cache-miss / unsupported path, plus
			// backdrop / unknown layers: isolated vector path (honest
			// blit-only fallback per layer).
			fst := CompositeStats{}
			compositeLayer(l, dc, &fst)
			st.FiltersApplied += fst.FiltersApplied
		default:
			// Unknown layer kinds: isolated vector path.
			fst := CompositeStats{}
			compositeLayer(l, dc, &fst)
			st.FiltersApplied += fst.FiltersApplied
		}
		popCompositeCTM(dc, pushCtx)
	}
	compositeWalk(pkt.Root, 0, allNoCache, false)
	compositeWalk(pkt.Overlay, 0, allNoCache, false)
	if clipPushed {
		dc.Pop()
	}
	checkP2CHK(dc, gate, p2chkPre, &st, acc)
	st.ShellSkip = frameShellSkip.Load()
	st.ShellRerecord = frameShellRerecord.Load()
	return st
}

// nonTranslating reports whether a layer applies a NON-translation transform
// (rotation, or scale ≠ 1) to its subtree. Callers use it to track rotation
// depth: record replays untransformed content (pushRecordCTM strips rotation)
// while composite blits through the live CTM (DrawGPUTexture full-quad), so
// rotated subtrees stay cached (Flutter TransformLayer parity). Only clips
// under rotation fall back to vector replay (record/composite clip shapes
// would mismatch). Clips alone stay cacheable.
// the raster cache makes the same call at the same place
// (RasterCache::CanRasterCachePicture).
func nonTranslating(l Layer) int {
	switch t := l.(type) {
	case *TransformLayer:
		if t.Rotation != 0 {
			return 1
		}
		sx, sy := t.EffectiveScale()
		if sx != 1 || sy != 1 {
			return 1
		}
	}
	return 0
}

// pushCompositeCTM applies the layer's canvas-state effect (translate / clip /
// transform) for the textured walks. Returns a restore func. Leaf layers apply
// nothing.

// snapTranslateX/Y 把纯平移取整到物理像素格（Flutter snapOffsetToPixel 语义）：
// 层偏移是分数时（内容高度累加、滚动偏移），落在该层内的全部已对齐描边/字形
// 会被整体挪动小数余量 → AA 半覆盖糊化（表格线 234/241、文字发虚，
// 2026-11-21）。旋转/缩放层不取整（保角度，由调用方分支保证）。
func snapTranslateX(dc *render.Context, v float64) float64 {
	ds := dc.DeviceScale()
	if ds <= 0 {
		return v
	}
	return math.Floor(v*ds+0.5) / ds
}

func snapTranslateY(dc *render.Context, v float64) float64 {
	ds := dc.DeviceScale()
	if ds <= 0 {
		return v
	}
	return math.Floor(v*ds+0.5) / ds
}

func pushCompositeCTM(dc *render.Context, l Layer) func() {
	if dc == nil || l == nil {
		return func() {}
	}
	switch t := l.(type) {
	case *OffsetLayer:
		dc.Push()
		dc.Translate(snapTranslateX(dc, t.DX), snapTranslateY(dc, t.DY))
		return dc.Pop
	case *BoundaryLayer:
		dc.Push()
		dc.Translate(snapTranslateX(dc, t.DX), snapTranslateY(dc, t.DY))
		return dc.Pop
	case *ClipRectLayer:
		if t.W > 0 && t.H > 0 {
			dc.Push()
			dc.ClipRect(t.X, t.Y, t.W, t.H)
			return dc.Pop
		}
	case *ClipRRectLayer:
		if t.W > 0 && t.H > 0 {
			dc.Push()
			if t.Radius > 0 {
				dc.ClipRoundRect(t.X, t.Y, t.W, t.H, t.Radius)
			} else {
				dc.ClipRect(t.X, t.Y, t.W, t.H)
			}
			return dc.Pop
		}
	case *TransformLayer:
		sx, sy := t.EffectiveScale()
		dc.Push()
		if t.TX != 0 || t.TY != 0 {
			// 纯平移按物理像素取整（Flutter snapOffsetToPixel）：分数滚动偏移
			// 会把全部已对齐的描边/字形挪动小数余量 → AA 半覆盖糊化（表格线
			// 234/241、文字发虚，2026-11-21）。带旋转/缩放的平移不动（保角度）。
			if t.Rotation == 0 && sx == 1 && sy == 1 {
				dc.Translate(snapTranslateX(dc, t.TX), snapTranslateY(dc, t.TY))
			} else {
				dc.Translate(t.TX, t.TY)
			}
		}
		// Pivot rotation/scale around the subtree center (CX,CY) — identical
		// to RenderTransform.Paint's vector path. Rotating about the layer
		// origin instead makes retained frames spin around the top-left
		// corner while vector repaints (post-resize) spin around the center.
		if t.Rotation != 0 || sx != 1 || sy != 1 {
			dc.Translate(t.CX, t.CY)
			if t.Rotation != 0 {
				dc.Rotate(t.Rotation)
			}
			if sx != 1 || sy != 1 {
				dc.Scale(sx, sy)
			}
			dc.Translate(-t.CX, -t.CY)
		}
		return dc.Pop
	}
	return func() {}
}

// pushRecordCTM applies the layer's position-only effect for the record
// walk: rotation/scale ride the composite-time blit quad (DrawGPUTexture
// full-CTM four corners), so the cached texture holds untransformed
// content (Flutter TransformLayer parity: content cached once, transform
// applied at composite). Translate-only for TransformLayer; all other
// layers identical to pushCompositeCTM.
func pushRecordCTM(dc *render.Context, l Layer) func() {
	if dc == nil || l == nil {
		return func() {}
	}
	if t, ok := l.(*TransformLayer); ok {
		dc.Push()
		if t.TX != 0 || t.TY != 0 {
			sx0, sy0 := t.EffectiveScale()
			if t.Rotation == 0 && sx0 == 1 && sy0 == 1 {
				dc.Translate(snapTranslateX(dc, t.TX), snapTranslateY(dc, t.TY))
			} else {
				dc.Translate(t.TX, t.TY)
			}
		}
		return dc.Pop
	}
	return pushCompositeCTM(dc, l)
}

// popCompositeCTM restores state after a pushCompositeCTM call.
func popCompositeCTM(dc *render.Context, restore func()) {
	if restore != nil {
		restore()
	}
}

// transformBounds maps a layer-local rect through the current CTM into logical
// surface coordinates (TrackDamageRect expects logical). c.matrix carries only
// user transforms — SetDeviceScale keeps device scale out of it and applies it
// at draw time — so TransformPoint already returns logical; dividing by
// DeviceScale here would shrink damage to 1/scale at high DPI (under-damage).
func transformBounds(dc *render.Context, b image.Rectangle) image.Rectangle {
	if dc == nil || b.Empty() {
		return b
	}
	var minX, minY, maxX, maxY float64
	first := true
	apply := func(x, y float64) {
		x, y = dc.TransformPoint(x, y)
		if first {
			minX, maxX, minY, maxY = x, x, y, y
			first = false
			return
		}
		if x < minX {
			minX = x
		}
		if x > maxX {
			maxX = x
		}
		if y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
	}
	apply(float64(b.Min.X), float64(b.Min.Y))
	apply(float64(b.Max.X), float64(b.Min.Y))
	apply(float64(b.Max.X), float64(b.Max.Y))
	apply(float64(b.Min.X), float64(b.Max.Y))
	// Damage rects must be conservative outward: int() truncates max toward
	// zero, under-dirtying the far edge by up to 1px and leaving AA shards
	// when the composite scissors to damage (rotating-icon corner trails).
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)),
		int(math.Ceil(maxX)), int(math.Ceil(maxY)))
}

// transformBounds4 is transformBounds with an explicit four-corner transform
// (same math today, kept separate so call sites document WHY the damage rect
// is computed: rotated/scaled replay footprints need all four corners mapped,
// not just bounds corners — which are identical here but semantically
// distinct from a blit-bounds rect).
func transformBounds4(dc *render.Context, b image.Rectangle) image.Rectangle {
	return transformBounds(dc, b)
}

// DebugDumpEntries logs every cache entry (id, size, offset) — C8 live-probe
// diagnostics only, guarded by the caller.
func (c *PictureTextureCache) DebugDumpEntries(tag string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, e := range c.entries {
		if e == nil {
			continue
		}
		s := &e.slots[e.contentSlot]
		fmt.Fprintf(os.Stderr, "%s: id=%d tex=%dx%d off=(%d,%d) recordedIn=%d\n",
			tag, id, s.w, s.h, e.off.X, e.off.Y, e.recordedIn)
	}
}

// DebugDumpEntryTexture renders one cache entry's current content into a PNG
// (C8 live-probe diagnostics).
func (c *PictureTextureCache) DebugDumpEntryTexture(dc *render.Context, path string, id uint64) {
	if c == nil || dc == nil {
		return
	}
	c.mu.Lock()
	e := c.entries[id]
	if e == nil {
		c.mu.Unlock()
		fmt.Fprintf(os.Stderr, "dump %s: id=%d not in cache\n", path, id)
		return
	}
	s := &e.slots[e.contentSlot]
	w, h := s.w, s.h
	view := s.view
	c.mu.Unlock()
	out := render.NewContext(w, h)
	defer out.Close()
	out.ClearWithColor(render.Black)
	out.DrawGPUTexture(view, 0, 0, w, h)
	_ = out.FlushGPU()
	if path != "" {
		_ = out.SavePNG(path)
	}
	img := out.Image()
	cc := map[[3]uint32]int{}
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			r, g, b, _ := img.At(x, y).RGBA()
			cc[[3]uint32{r >> 8, g >> 8, b >> 8}]++
		}
	}
	top := 0
	var topc [3]uint32
	for c, n := range cc {
		if n > top {
			top = n
			topc = c
		}
	}
	fmt.Fprintf(os.Stderr, "dump %s: id=%d %dx%d dominant rgb=%d,%d,%d count=%d\n",
		path, id, w, h, topc[0], topc[1], topc[2], top)
}

// DebugEntryIDs lists live cache entry ids for diagnostics (accept-window
// texture dumps). Order undefined.
func (c *PictureTextureCache) DebugEntryIDs() []uint64 {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]uint64, 0, len(c.entries))
	for id := range c.entries {
		out = append(out, id)
	}
	return out
}

// DebugEntrySlot exposes one entry's current content slot dimensions for
// GPU-pixel diagnostics (gpupixel test package). Returns ok=false when the
// entry is absent.
func (c *PictureTextureCache) DebugEntrySlot(id uint64) (w, h int, ok bool) {
	if c == nil {
		return 0, 0, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[id]
	if e == nil || e.contentSlot < 0 {
		return 0, 0, false
	}
	s := &e.slots[e.contentSlot]
	return s.w, s.h, !s.view.IsNil()
}

// compositeFilterCached handles a ColorFilterLayer/ImageFilterLayer through
// the R20 filtered-subtree result cache: cache hit or freshly rendered subtree
// result is blitted via DrawImage and reports true; otherwise returns false
// (caller falls through to the isolated vector path).
func compositeFilterCached(l Layer, dc *render.Context, tex *PictureTextureCache, dirty map[uint64]struct{}, st *TexturedStats) bool {
	fc := tex.filterCache
	if fc == nil || l.LayerID() == 0 {
		return false
	}
	switch fl := l.(type) {
	case *ColorFilterLayer:
		if fl.CacheKey == 0 || subtreeHasTransform(l) {
			return false
		}
		key := fl.CacheKey
		fp := filterFingerprint(l, dirty, fc.seed)
		if e := fc.get(key, fp); e != nil {
			dc.DrawImage(e.buf, float64(e.offX), float64(e.offY))
			return true
		}
		b, okB := filterSubtreeBounds(l)
		if !okB {
			return false
		}
		const pad = 16
		w, h := b.Dx()+2*pad, b.Dy()+2*pad
		tmp := render.NewContext(w, h)
		tmp.Translate(float64(-b.Min.X+pad), float64(-b.Min.Y+pad))
		fst := CompositeStats{}
		for _, ch := range l.Children() {
			compositeLayer(ch, tmp, &fst)
		}
		tmp.ApplyColorMatrix(fl.Matrix)
		var buf *render.ImageBuf
		exported := tmp.ExportImageBuf(&buf)
		tmp.Close()
		if !exported {
			return false
		}
		fc.put(key, fp, buf, b.Min.X-pad, b.Min.Y-pad, w, h)
		dc.DrawImage(buf, float64(b.Min.X-pad), float64(b.Min.Y-pad))
		st.FiltersApplied += fst.FiltersApplied + 1
		return true
	case *ImageFilterLayer:
		if fl.CacheKey == 0 || subtreeHasTransform(l) {
			return false
		}
		key := fl.CacheKey
		fp := filterFingerprint(l, dirty, fc.seed)
		if e := fc.get(key, fp); e != nil {
			dc.DrawImage(e.buf, float64(e.offX), float64(e.offY))
			return true
		}
		b, okB := filterSubtreeBounds(l)
		if !okB {
			return false
		}
		const pad = 16
		w, h := b.Dx()+2*pad, b.Dy()+2*pad
		tmp := render.NewContext(w, h)
		tmp.Translate(float64(-b.Min.X+pad), float64(-b.Min.Y+pad))
		fst := CompositeStats{}
		for _, ch := range l.Children() {
			compositeLayer(ch, tmp, &fst)
		}
		if fl.BlurRadius > 0 {
			tmp.ApplyBlur(fl.BlurRadius)
		}
		var buf *render.ImageBuf
		exported := tmp.ExportImageBuf(&buf)
		tmp.Close()
		if !exported {
			return false
		}
		fc.put(key, fp, buf, b.Min.X-pad, b.Min.Y-pad, w, h)
		dc.DrawImage(buf, float64(b.Min.X-pad), float64(b.Min.Y-pad))
		st.FiltersApplied += fst.FiltersApplied + 1
		return true
	}
	return false
}
