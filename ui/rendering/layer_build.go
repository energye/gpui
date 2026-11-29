//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"github.com/energye/gpui/render"
	"github.com/energye/gpui/render/recording"
	"github.com/energye/gpui/ui/scene"
)

// BuildLayerTree walks the render tree and builds a retained scene.Layer tree.
// RepaintBoundary nodes become scene.BoundaryLayer units with dirty flags.
// The returned builder's Root is shared by pointer across frames (COW).
//
// Leaf nodes record their own content into PictureLayers (layer-local
// coordinates, 0-based under the ancestor offset/clip chain) so the retained
// texture-composite path (scene.CompositeFramePacketTextured) has real display
// lists to raster. CacheKey binds each picture to a stable RO identity
// (EnsureCacheID) — layer ids are per-tree and cannot key cross-frame caches.
// FrameBuildStats carries counts gathered during the single build walk
// (E2: replaces separate CountRepaintBoundaries / CountPictureOps /
// TreeMeasureCacheStats passes over the finished frame). Clearing of paint
// flags is NOT part of the build — ConsumeNeedsPaint still runs separately.
type FrameBuildStats struct {
	// BoundaryCount / BoundaryMaxDepth match CountRepaintBoundaries.
	BoundaryCount    int
	BoundaryMaxDepth int
	// PictureOpCount matches CountPictureOps on the fresh packet
	// (overlay band still empty at build time).
	PictureOpCount int
	// MeasureHits / MeasureMisses match TreeMeasureCacheStats read after
	// the build. Read post-order per node: recording a node's own text
	// warms its measure cache, so only a read after that node's content
	// is recorded equals the old post-build number.
	MeasureHits   int64
	MeasureMisses int64
}

func BuildLayerTree(root RenderObject) *scene.LayerBuilder {
	b, _ := BuildLayerTreeStats(root)
	return b
}

// BuildLayerTreeStats builds the layer tree like BuildLayerTree and also
// returns the frame counts gathered along the single walk.
func BuildLayerTreeStats(root RenderObject) (*scene.LayerBuilder, FrameBuildStats) {
	return buildLayerTreeWired(root, nil)
}

// buildWire carries the embedder-owned per-frame build environment into the
// walk: the SaveLayer budget and outcome stats charged into the OnPaint
// closures the build records (see recordLayerContent), plus the incremental
// layer cache the recording-reuse decision consults (O11; nil lc = legacy
// always-record). A node that asks for a save layer is charged where it
// asks — this frame, this thread — so no request can slip past the budget by
// being deferred to a later pass. nil wire = legacy unlimited path (tests /
// CPU builds).
type buildWire struct {
	stats  *SaveLayerStats
	budget *SaveLayerBudget
	lc     *LayerCache
}

// layerClip is the visible content-local rectangle of the nearest scrolling
// viewport. The retained layer build uses it to skip fully offscreen subtrees,
// matching the paint-walk cull introduced for large direct-scroll pages.
type layerClip struct {
	x, y, w, h float64
}

func outsideLayerClip(clip *layerClip, ox, oy float64, n RenderObject) bool {
	if clip == nil || n == nil || clip.w <= 0 || clip.h <= 0 {
		return false
	}
	sz := n.Size()
	return ox >= clip.x+clip.w || oy >= clip.y+clip.h ||
		ox+sz.Width <= clip.x || oy+sz.Height <= clip.y
}

func buildLayerTreeWired(root RenderObject, wire *buildWire) (*scene.LayerBuilder, FrameBuildStats) {
	b := scene.NewLayerBuilder()
	var st FrameBuildStats
	if root == nil {
		return b, st
	}
	if wire != nil && wire.lc != nil {
		// O11 recording reuse: the alive sets must reflect exactly this
		// build's visited layers; Prune at the end releases entries whose
		// owner left the tree (scrolled-out cells, unmounted subtrees).
		wire.lc.BeginFrame()
	}
	appendNode(root, b, wire, 0, &st, nil, 0, 0)
	if wire != nil && wire.lc != nil {
		wire.lc.Prune()
	}
	return b, st
}

// Boundary dirty check for the layer build. The former memoSubtreeNeedsPaint
// walked every non-boundary descendant under a boundary through a per-frame
// hash map (O(subtree) node visits + mapassign per node — measured 32% of a
// 60fps spin frame's CPU on the 848-icon page). The walk is redundant by the
// MarkNeedsPaint bubbling contract: paint dirt bubbles through non-boundary
// ancestors and STOPS at the nearest RepaintBoundary, marking that boundary
// itself — so a boundary's own needsPaint flag already covers every
// non-boundary dirty descendant inside it, and child-boundary dirt is
// deliberately excluded (the child re-records independently; the ancestor
// only re-composites by blitting the child texture — Flutter RepaintBoundary
// semantics). Fresh-attached subtrees keep their Init needsPaint into their
// picture layers' NeedsRaster (AddPicture(n.NeedsPaint())), which is the
// pixel-correctness driver; DirtyLayerIDs from boundary flags feed stats and
// filter fingerprints only. Paint-walk callers keep the penetrating
// SubtreeNeedsPaint (they must walk in to inspect child boundaries).
func boundaryNeedsPaint(n RenderObject) bool {
	return n.NeedsPaint()
}

// appendNode walks one render node, counting repaint boundaries and text
// measure-cache totals along the way (E2: no separate counting passes).
// Boundary depth only nests at boundaries — same rule as
// CountRepaintBoundaries. Text stats are read after the node's own content
// is recorded (see FrameBuildStats).
func appendNode(n RenderObject, b *scene.LayerBuilder, wire *buildWire, bdepth int, st *FrameBuildStats, clip *layerClip, ox, oy float64) {
	if n == nil || b == nil {
		return
	}
	// ox/oy is the parent's content-space origin; the node's own offset must
	// join it before testing against the viewport clip, otherwise nested rows
	// are tested at the parent origin and every child past the first clipped
	// screen falls out of the retained tree.
	off := n.Offset()
	if outsideLayerClip(clip, ox+off.X, oy+off.Y, n) {
		return
	}
	if st != nil && n.IsRepaintBoundary() {
		bdepth++
		st.BoundaryCount++
		if bdepth > st.BoundaryMaxDepth {
			st.BoundaryMaxDepth = bdepth
		}
	}
	appendNodeInner(n, b, wire, bdepth, st, clip, ox, oy)
	if st != nil {
		if t, ok := n.(*RenderText); ok {
			h, miss := t.MeasureCacheStats()
			st.MeasureHits += h
			st.MeasureMisses += miss
		}
	}
}

func appendNodeInner(n RenderObject, b *scene.LayerBuilder, wire *buildWire, bdepth int, st *FrameBuildStats, clip *layerClip, ox, oy float64) {
	off := n.Offset()
	// One child-list fetch per node (E2): the branches below used to call
	// Children() twice (len check + range). The tree structure is not
	// mutated during the build, so a single snapshot serves both with
	// identical iteration.
	kids := n.Children()

	// Transform nodes push scene.TransformLayer.
	if tr, ok := n.(*RenderTransform); ok {
		rot, sx, sy := tr.TransformParams()
		sz := n.Size()
		cx, cy := sz.Width*0.5, sz.Height*0.5
		if n.IsRepaintBoundary() {
			b.PushBoundary(off.X, off.Y, "transform", boundaryNeedsPaint(n))
			b.PushTransform(0, 0, rot, sx, sy).SetPivot(cx, cy)
			for _, ch := range kids {
				appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
			}
			if len(kids) == 0 {
				addLeafPicture(b, n, wire)
			}
			b.Pop() // transform
			b.Pop() // boundary
			return
		}
		b.PushTransform(off.X, off.Y, rot, sx, sy).SetPivot(cx, cy)
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
		}
		b.Pop()
		return
	}

	// Opacity nodes push scene.OpacityLayer (Flutter OpacityLayer): group
	// opacity applies at composite time in the retained path; offset nests
	// children under it. op>=1 is identity (Flutter skips the layer);
	// op<=0 still emits structure so dirty bookkeeping survives, composite
	// renders nothing.
	if ro, ok := n.(*RenderOpacity); ok {
		op := ro.OpacityParams()
		pushOp := op > 0 && op < 1
		dirty := boundaryNeedsPaint(n)
		if n.IsRepaintBoundary() {
			b.PushBoundary(off.X, off.Y, "opacity", dirty)
			if pushOp {
				b.PushOpacity(op)
			}
			for _, ch := range kids {
				appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
			}
			if len(kids) == 0 {
				addLeafPicture(b, n, wire)
			}
			if pushOp {
				b.Pop() // opacity
			}
			b.Pop() // boundary
			return
		}
		b.PushOffset(off.X, off.Y)
		if pushOp {
			b.PushOpacity(op)
		}
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
		}
		if pushOp {
			b.Pop() // opacity
		}
		b.Pop() // offset
		return
	}

	// ColorFilter nodes push scene.ColorFilterLayer (Flutter ColorFilterLayer):
	// the 4×5 matrix applies to the subtree at composite time. Identity matrices
	// are omitted so steady-state layer trees stay unchanged (same rule as the
	// paint path).
	if cf, ok := n.(*RenderColorFilter); ok {
		matrix := cf.ColorMatrix()
		pushFilter := !cf.isIdentity()
		dirty := boundaryNeedsPaint(n)
		if n.IsRepaintBoundary() {
			b.PushBoundary(off.X, off.Y, "color_filter", dirty)
			if pushFilter {
				b.PushColorFilter(matrix).SetCacheKey(cf.EnsureCacheID())
			}
			for _, ch := range kids {
				appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
			}
			if len(kids) == 0 {
				addLeafPicture(b, n, wire)
			}
			if pushFilter {
				b.Pop() // color_filter
			}
			b.Pop() // boundary
			return
		}
		b.PushOffset(off.X, off.Y)
		if pushFilter {
			b.PushColorFilter(matrix).SetCacheKey(cf.EnsureCacheID())
		}
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
		}
		if pushFilter {
			b.Pop() // color_filter
		}
		b.Pop() // offset
		return
	}

	// ImageFilter nodes push scene.ImageFilterLayer (Flutter ImageFiltered):
	// uniform blur on the subtree at composite time. Radius ≤ 0 omits the layer.
	if imf, ok := n.(*RenderImageFilter); ok {
		radius := imf.BlurParams()
		pushFilter := radius > 0
		dirty := boundaryNeedsPaint(n)
		if n.IsRepaintBoundary() {
			b.PushBoundary(off.X, off.Y, "image_filter", dirty)
			if pushFilter {
				b.PushImageFilter(radius).SetCacheKey(imf.EnsureCacheID())
			}
			for _, ch := range kids {
				appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
			}
			if len(kids) == 0 {
				addLeafPicture(b, n, wire)
			}
			if pushFilter {
				b.Pop() // image_filter
			}
			b.Pop() // boundary
			return
		}
		b.PushOffset(off.X, off.Y)
		if pushFilter {
			b.PushImageFilter(radius).SetCacheKey(imf.EnsureCacheID())
		}
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
		}
		if pushFilter {
			b.Pop() // image_filter
		}
		b.Pop() // offset
		return
	}

	// ClipRRect nodes push scene.ClipRRectLayer (Flutter ClipRRectLayer / pushClipRRect).
	// Offset establishes local origin; clip is (0,0,w,h) in that space so children nest under it.
	if cr, ok := n.(*RenderClipRRect); ok {
		w, h, radius := cr.ClipRRectParams()
		dirty := boundaryNeedsPaint(n)
		if n.IsRepaintBoundary() {
			b.PushBoundary(off.X, off.Y, "clip_rrect", dirty)
			b.PushClipRRect(0, 0, w, h, radius)
			for _, ch := range kids {
				appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
			}
			if len(kids) == 0 {
				addLeafPicture(b, n, wire)
			}
			b.Pop() // clip_rrect
			b.Pop() // boundary
			return
		}
		b.PushOffset(off.X, off.Y)
		b.PushClipRRect(0, 0, w, h, radius)
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
		}
		b.Pop() // clip_rrect
		b.Pop() // offset
		return
	}

	// RenderViewport pushes boundary (it is its own repaint boundary) +
	// clip-rect so scrolled-out content is clipped at composite time and
	// never recorded into full-height textures (Flutter ViewportLayer
	// semantics). restrictive() treats the clip as restrictive: descendants
	// record into bounds-sized textures under the clip, not the surface.
	if v, ok := n.(*RenderViewport); ok {
		sz := n.Size()
		bl := b.PushBoundary(off.X, off.Y, "viewport", boundaryNeedsPaint(n))
		bl.Shell = v.IsShellBoundary()
		// 滚动偏移变化帧：视口 clip 层发全区域 damage（内容以 transform 整体
		// 位移，内容录制不重录——位移的露出区若不发会被 damage 缺口留成残影）
		scrollChanged := !v.builtScrollValid || v.builtScrollX != v.scrollX || v.builtScrollY != v.scrollY
		if scrollChanged {
			v.builtScrollX, v.builtScrollY = v.scrollX, v.scrollY
			v.builtScrollValid = true
		}
		if cl := b.PushClipRect(0, 0, sz.Width, sz.Height); cl != nil && scrollChanged {
			cl.FullAreaDamage = true
		}
		// Scroll translation (Flutter ViewportLayer): content coordinates
		// shift by -scroll inside the clip so the retained path can express
		// scroll position. Without it rows drift out of the clip and are
		// never replaced from below (C4 一行一行消失).
		so := v.ScrollOffset()
		// 滚动偏移的物理像素取整在光栅合成期做（scene/textured.go TransformLayer
		// 平移处，设备尺度只在 raster 可得；Flutter snapOffsetToPixel 语义）。
		b.PushTransform(-so.X, -so.Y, 0, 1, 1)
		addOwnContent(b, n, wire)
		vpClip := &layerClip{x: so.X, y: so.Y, w: sz.Width, h: sz.Height}
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, vpClip, 0, 0)
		}
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		b.Pop() // scroll transform
		// Scrollbar overlay (Flutter ScrollbarLayer semantics): viewport-local
		// coordinates, OUTSIDE the scroll transform, INSIDE the viewport clip —
		// the thumb follows scrollY so it must not live in the content
		// recording (which is scroll-independent by contract). CacheKey stays
		// 0 → phase 2 vector-replays it every frame (6×~800px of ops, free)
		// and the thumb can never go stale. Without this layer the scrollbar
		// NEVER reached the screen in retained mode: viewport.Paint runs only
		// in live walks, and the packet build records the content subtree only
		// (divider 滑块不显示, 2026-11-21).
		if v.ShowScrollbar && v.maxScrollY > 0 {
			pl := b.AddPicture(n.NeedsPaint())
			pl.SetRecording(recordLayerContent(sz, wire, func(pc *PaintContext, sz Size) {
				v.paintScrollbar(pc, sz)
			}))
		}
		b.Pop() // clip_rect
		b.Pop() // boundary
		return
	}

	if n.IsRepaintBoundary() {
		bl := b.PushBoundary(off.X, off.Y, typeName(n), boundaryNeedsPaint(n))
		if bse, ok := baseOf(n); ok {
			bl.Shell = bse.IsShellBoundary()
		}
		addOwnContent(b, n, wire)
		for _, ch := range kids {
			appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
		}
		// Leaf content inside boundary: ensure a picture slot when no children.
		if len(kids) == 0 {
			addLeafPicture(b, n, wire)
		}
		addOverlayPicture(b, n, wire)
		b.Pop()
		return
	}
	b.PushOffset(off.X, off.Y)
	addOwnContent(b, n, wire)
	if len(kids) == 0 {
		addLeafPicture(b, n, wire)
	}
	for _, ch := range kids {
		appendNode(ch, b, wire, bdepth, st, clip, ox+off.X, oy+off.Y)
	}
	addOverlayPicture(b, n, wire)
	b.Pop()
}

// addOwnContent records a node's own visual content (its background / custom
// paint) into a PictureLayer under the node's offset/boundary, so retained
// texture compositing does not depend on LoadOpLoad pixel leftovers for
// container backgrounds or OnPaint-only boxes (Flutter paint semantics: every
// node's own paint is part of its display list). No-op for nodes with nothing
// of their own to draw.
func addOwnContent(b *scene.LayerBuilder, n RenderObject, wire *buildWire) {
	if n == nil || b == nil {
		return
	}
	switch t := n.(type) {
	case *AbsoluteBox:
		if t.Background == nil {
			return
		}
		sz := n.Size()
		bg := t.Background
		addOwnPicture(b, n, n.NeedsPaint(), sz, wire, func(pc *PaintContext, sz Size) {
			fillRectOn(pc.DC, 0, 0, sz.Width, sz.Height, bg.R, bg.G, bg.B, bg.A)
		})
	default:
		// OnPaint-only leaves are handled by addLeafPicture (single cache key);
		// a box with BOTH OnPaint and children gets its own paint layer here.
		// ownBoxPaint covers RenderBox and wrappers embedding it (InputBox
		// family sets OnPaint on the embedded box); a type case would only
		// match exact *RenderBox and miss the wrappers.
		onPaint, ok := ownBoxPaint(n)
		if !ok || len(n.Children()) == 0 {
			return
		}
		addOwnPicture(b, n, n.NeedsPaint(), n.Size(), wire, func(pc *PaintContext, sz Size) {
			onPaint(pc, sz)
		})
	}
}

// addOverlayPicture appends a node's post-child overlay paint as its OWN
// picture layer AFTER the child layers, so it composites on top and enters the
// frame packet (present + retained snapshot). Mirrors the viewport scrollbar
// overlay: the recording is always fresh (no reuse key) because overlay paint
// typically animates; NeedsPaint drives the texture re-record. No-op for nodes
// without OverlayPaint (or when it returns nil, e.g. reduced-motion hides it).
func addOverlayPicture(b *scene.LayerBuilder, n RenderObject, wire *buildWire) {
	if n == nil || b == nil {
		return
	}
	h, ok := n.(OverlayPainter)
	if !ok || h == nil {
		return
	}
	paint := h.OverlayPaint()
	if paint == nil {
		return
	}
	sz := n.Size()
	pl := b.AddPicture(n.NeedsPaint())
	pl.SetRecording(recordLayerContent(sz, wire, func(pc *PaintContext, s Size) {
		paint(pc, s)
	}))
}

// addOwnPicture adds a PictureLayer holding n's own content and binds n's
// stable cache key (own content and leaf share the identity — a node never
// appears twice, so keys cannot collide).
func addOwnPicture(b *scene.LayerBuilder, n RenderObject, needsRaster bool, sz Size, wire *buildWire, draw func(pc *PaintContext, sz Size)) *scene.PictureLayer {
	pl := b.AddPicture(needsRaster)
	if base, ok := baseOf(n); ok {
		pl.SetCacheKey(base.EnsureCacheID())
	}
	pl.SetRecording(buildLayerRecording(wire, n, sz, draw))
	if os.Getenv("WR_LAYERID") == "1" {
		if base, ok := baseOf(n); ok && base != nil && strings.Contains(base.DebugName(), "f1-icon-glyph") {
			fmt.Fprintf(os.Stderr, "LAYERID own name=%s key=%d size=%.0fx%.0f ops=%d rec=%p\n",
				base.DebugName(), pl.CacheKey, sz.Width, sz.Height, pl.Recording.PaintOpCount(), pl.Recording)
		}
	}
	return pl
}

// buildLayerRecording decides reuse-vs-record for one picture layer (O11 ①
// 层录制复用): a layer whose cached display list still matches size and
// content fingerprint reuses the previous recording by pointer — the Flutter
// paint-phase contract (object.dart repaintCompositedChild: layers and
// pictures are re-used for subtrees that don't need repaint). Cache misses
// record fresh and store, so the next frame can reuse. nil cache or key-less
// nodes (no Base) record fresh every time — previous behavior, byte-identical.
//
// Trust contract: for types whose recording is a pure function of the
// fingerprinted inputs (complete fingerprint: AbsoluteBox background,
// ColorBox) the fingerprint is authoritative — a NeedsPaint flag that arrived
// via descendant propagation (MarkNeedsPaint marks up to the boundary) must
// not re-record unchanged own content. For incomplete fingerprints (Text
// hashes only a prefix; custom paint reads arbitrary state) NeedsPaint stays
// authoritative — the same trust the raster texture admission already
// exercises on these exact recordings (scene/textured.go: changed :=
// dirtyID || NeedsRaster); the fingerprint is the safety net that makes a
// silent mutation self-heal within one frame instead of freezing.
// Recordings are immutable post-seal, so pointer sharing across frames is the
// scene COW contract (scene/layer.go).
func buildLayerRecording(wire *buildWire, n RenderObject, sz Size, draw func(pc *PaintContext, sz Size)) *recording.Recording {
	if wire == nil || wire.lc == nil || n == nil {
		return recordLayerContent(sz, wire, draw)
	}
	base, ok := baseOf(n)
	if !ok {
		return recordLayerContent(sz, wire, draw)
	}
	key := base.EnsureCacheID()
	w := int(math.Ceil(sz.Width))
	h := int(math.Ceil(sz.Height))
	fp, complete := ownLayerFingerprint(n, sz.Width, sz.Height)
	if complete || !n.NeedsPaint() {
		if rec := wire.lc.ReuseRecording(key, fp, w, h); rec != nil {
			return rec
		}
	}
	rec := recordLayerContent(sz, wire, draw)
	wire.lc.StoreRecording(key, fp, rec, w, h)
	return rec
}

// ownLayerFingerprint fingerprints one picture layer's own recording content
// — not the node's whole subtree: AbsoluteBox's own layer is the background
// only (children are separate layers with their own keys), so the node-level
// aggregate key would over-invalidate. The second result reports whether the
// fingerprint COMPLETELY determines the recording (reuse may then override a
// propagated NeedsPaint); types whose paint reads state the hash does not
// cover return complete=false (NeedsPaint authoritative). Types without any
// fingerprint return (0, false).
func ownLayerFingerprint(n RenderObject, w, h float64) (uint64, bool) {
	if a, ok := n.(*AbsoluteBox); ok {
		if a.Background == nil {
			return 0, false
		}
		bg := a.Background
		return colorKey(bg.R, bg.G, bg.B, bg.A, w, h), true
	}
	switch n.(type) {
	case *RenderColorBox:
		// fillRect(R,G,B,A,w,h): the fingerprint inputs are the recording's
		// whole input set.
		return contentKeyOf(n, w, h), true
	default:
		// Text (prefix hash), image (identity+placeholder), custom paint:
		// NeedsPaint authoritative.
		return contentKeyOf(n, w, h), false
	}
}

// addLeafPicture records a leaf node's own content into a PictureLayer and
// binds its stable cache key. Layer-local coordinates (0-based): the ancestor
// offset/clip/transform chain positions the recording at composite time.
// Leaves with neither capturable content nor an OnPaint hook keep an empty
// recording and a zero cache key (vector replay paints nothing — the RO type
// has no layer-tree representation, consistent with Flutter layer semantics).
func addLeafPicture(b *scene.LayerBuilder, n RenderObject, wire *buildWire) {
	if n == nil {
		return
	}
	// Live-texture leaves (video) have no display-list representation: the node
	// hands the tree an id + quad and the raster thread resolves the source at
	// paint time. Providers that currently have nothing to show (no upload yet,
	// source closed) fall through to the ordinary picture leaf, which records
	// empty and keeps the tree shape stable.
	if tp, ok := n.(TextureLeafProvider); ok && addTextureLeaves(b, tp) {
		return
	}
	pl := b.AddPicture(n.NeedsPaint())
	if base, ok := baseOf(n); ok {
		pl.SetCacheKey(base.EnsureCacheID())
	} else {
		pl.SetCacheKey(0)
	}
	onPaint, hasOwnPaint := ownBoxPaint(n)
	pl.SetRecording(buildLayerRecording(wire, n, n.Size(), func(pc *PaintContext, sz Size) {
		recordLeafContent(pc.DC, n)
		// The capturable types and OnPaint providers are disjoint (OwnPaint
		// only exists on RenderBox and its wrappers, never on the color /
		// text / image / picture leaves above), so at most one of the two
		// contributes content for any node.
		if hasOwnPaint {
			onPaint(pc, sz)
		}
	}))
	if os.Getenv("WR_LAYERID") == "1" {
		if base, ok := baseOf(n); ok && base != nil && strings.Contains(base.DebugName(), "f1-icon-glyph") {
			sz := n.Size()
			fmt.Fprintf(os.Stderr, "LAYERID leaf name=%s key=%d size=%.0fx%.0f ops=%d rec=%p\n",
				base.DebugName(), pl.CacheKey, sz.Width, sz.Height, pl.Recording.PaintOpCount(), pl.Recording)
		}
	}
}

// TextureLeaf is one live-texture quad a node hands the retained layer tree, in
// layer-local coordinates (the ancestor offset/clip/transform chain places it).
type TextureLeaf struct {
	// TextureID is the render texture-source registry id of the producer.
	// 0 = nothing to show, which the builder treats as "no leaf".
	TextureID uint64
	X, Y      float64
	W, H      float64
	// DrawIndex selects which view of the producer this quad shows, in layer-tree
	// paint order (0 = first). One producer feeding a main view plus a
	// picture-in-picture overlay emits one leaf per view so "did the second view
	// draw" stays observable per view instead of collapsing into one counter.
	DrawIndex int
}

// TextureLeafProvider is implemented by render objects whose content is a GPU
// texture that a display list cannot describe (video). The producer rewrites the
// texture in place, so the retained tree names it by id and repaints it every
// frame instead of caching pixels that are already stale (Flutter TextureLayer).
type TextureLeafProvider interface {
	// TextureLeaves returns this node's quads for the frame being built (nil =
	// show nothing). Called on the UI thread during the layer build.
	TextureLeaves() []TextureLeaf
}

// addTextureLeaves appends tp's leaves under the current container and reports
// whether any were added.
func addTextureLeaves(b *scene.LayerBuilder, tp TextureLeafProvider) bool {
	added := false
	for _, lf := range tp.TextureLeaves() {
		if lf.TextureID == 0 || lf.W <= 0 || lf.H <= 0 {
			continue
		}
		tl := b.AddTexture(lf.TextureID, lf.X, lf.Y, lf.W, lf.H)
		tl.DrawIndex = lf.DrawIndex
		added = true
	}
	return added
}

// recordLayerContent runs a node's own draw into a fresh layer-local recorder
// and returns the sealed recording. The canvas is sized to the node's paint
// size (ceiled to whole pixels), which is what lets the retained path record a
// bounds-sized texture instead of a full-window one.
//
// The PaintContext carries the embedder's per-frame SaveLayer budget and stats
// through the wire (see saveLayerWire): the budget is charged where the
// SaveLayer is recorded — on this thread, in this pass — so a request can never
// bypass it by arriving from a later raster pass.
func recordLayerContent(sz Size, wire *buildWire, draw func(pc *PaintContext, sz Size)) *recording.Recording {
	w := int(math.Ceil(sz.Width))
	h := int(math.Ceil(sz.Height))
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	rec := recording.NewRecorder(w, h)
	pc := &PaintContext{DC: rec, Scale: 1, LayerStats: wireStats(wire), LayerBudget: wireBudget(wire)}
	if draw != nil {
		draw(pc, sz)
	}
	return rec.FinishRecording()
}

// recordLeafContent records a leaf node's own content in layer-local
// coordinates. Fast paths keep the common capturable types byte-stable; every
// other leaf records through its own Paint so custom RenderObjects are not
// silently dropped (an empty recording has no bounds/damage, which freezes
// retained animation and strands queued draws on idle presents).
func recordLeafContent(dc render.Canvas, n RenderObject) {
	if dc == nil || n == nil {
		return
	}
	sz := n.Size()
	switch t := n.(type) {
	case *RenderColorBox:
		cw, chh := sz.Width, sz.Height
		if cw <= 0 {
			cw = t.Width
		}
		if chh <= 0 {
			chh = t.Height
		}
		fillRectOn(dc, 0, 0, cw, chh, t.R, t.G, t.B, t.A)
	case *RenderPictureBox:
		// The box's own closure runs straight into the layer's recording, so
		// the packet path and the FullPaint path execute the same code and
		// cannot produce two different display lists for one box.
		if t.RecordContent != nil {
			t.RecordContent(dc, 0, 0)
		}
	case *RenderText:
		recordRenderText(dc, t, 0, 0)
	case *RenderImage:
		dw, dh := sz.Width, sz.Height
		if dw <= 0 {
			dw = t.Width
		}
		if dh <= 0 {
			dh = t.Height
		}
		if t.Img != nil && !t.Img.Disposed() {
			drawImageOn(dc, t.Img, 0, 0, dw, dh)
		} else {
			fillRectOn(dc, 0, 0, dw, dh, t.PR, t.PG, t.PB, 1)
		}
	default:
		// addLeafPicture draws OwnPaint after this call; generic Paint would
		// double-draw those. Only unhandled leaves without an OwnPaint hook
		// need (and get) the generic path.
		if _, hasOwn := ownBoxPaint(n); !hasOwn {
			// Leaf Paint implementations clear their own needsPaint flag
			// (full-paint semantics). Building a packet must be read-only
			// for the tree: the retained path clears dirt separately
			// (PipelineOwner.ConsumeNeedsPaint), and a second build with the
			// same dirty set must see the same layers.
			if base, ok := baseOf(n); ok {
				dirty := base.needsPaint
				n.Paint(NewPaintContext(dc, 1))
				base.needsPaint = dirty
				return
			}
			n.Paint(NewPaintContext(dc, 1))
		}
	}
}

func typeName(n RenderObject) string {
	switch n.(type) {
	case *RenderColorBox:
		return "color"
	case *RenderPictureBox:
		return "picture"
	case *RenderBox:
		return "box"
	case *RenderTransform:
		return "transform"
	case *RenderClipRRect:
		return "clip_rrect"
	default:
		return "node"
	}
}

// BuildFramePacket layouts are assumed already flushed; builds a packet for raster.
// Overlay band is an empty F13 reserve; use overlay.State.AttachToPacket to fill it.
//
// D3 inline mode: this is the synchronous inline path for unit tests (no
// raster Loop involved). Windows go through the async embedder+raster Loop;
// the packet shape is identical on both paths.
func BuildFramePacket(root RenderObject, frameID uint64, dpr, w, h float64) *scene.FramePacket {
	begin := time.Now().UnixNano()
	b := BuildLayerTree(root)
	pkt := b.BuildPacket(frameID, dpr, w, h)
	sealBuiltPacket(pkt, begin)
	return pkt
}

// BuildFramePacketWithSaveLayer builds the packet like BuildFramePacket while
// wiring the embedder-owned per-frame SaveLayer budget and outcome stats into
// raster-time OnPaint callbacks. Retained mode defers RenderBox.OnPaint to
// texture-record time; without this wiring a configured budget (PipelineOptions
// SaveLayerMaxOps/MaxArea) never sees those requests. stats/budget/lc may be
// nil (= BuildFramePacket behavior; nil lc records every display list fresh).
func BuildFramePacketWithSaveLayer(root RenderObject, frameID uint64, dpr, w, h float64, stats *SaveLayerStats, budget *SaveLayerBudget, lc *LayerCache) *scene.FramePacket {
	pkt, _ := BuildFramePacketWithSaveLayerStats(root, frameID, dpr, w, h, stats, budget, lc)
	return pkt
}

// BuildFramePacketWithSaveLayerStats builds the packet like
// BuildFramePacketWithSaveLayer and also returns the frame counts gathered
// along the single build walk (boundary discovery, picture op total, text
// measure-cache totals). Old standalone counters stay for other callers.
// Non-nil lc enables the O11 recording-reuse decision: clean layers whose
// cached display list still matches size and content fingerprint reuse the
// previous recording by pointer instead of re-recording.
func BuildFramePacketWithSaveLayerStats(root RenderObject, frameID uint64, dpr, w, h float64, stats *SaveLayerStats, budget *SaveLayerBudget, lc *LayerCache) (*scene.FramePacket, FrameBuildStats) {
	begin := time.Now().UnixNano()
	b, st := buildLayerTreeWired(root, &buildWire{stats: stats, budget: budget, lc: lc})
	pkt := b.BuildPacket(frameID, dpr, w, h)
	st.PictureOpCount = b.PictureOpCount()
	sealBuiltPacket(pkt, begin)
	return pkt, st
}

// sealBuiltPacket stamps the G10 build pair, tags the G1 producer, and
// seals the EndFrame point (G3). Raster stamps stay zero until the raster
// thread marks them (T2). Nil-safe for empty builds.
//
// BuildBeginNs is assigned directly (not via MarkBuildBegin) on purpose:
// the stamp must be the build START, but the packet only exists at seal time
// — re-stamping at seal would measure the wrong instant. End uses the Mark
// method since its instant IS seal time.
func sealBuiltPacket(pkt *scene.FramePacket, beginNs int64) {
	if pkt == nil {
		return
	}
	pkt.BuildBeginNs = beginNs
	pkt.MarkBuildEnd()
	pkt.Producer = scene.ProducerUI
	pkt.Seal()
}

func wireStats(w *buildWire) *SaveLayerStats {
	if w == nil {
		return nil
	}
	return w.stats
}

func wireBudget(w *buildWire) *SaveLayerBudget {
	if w == nil {
		return nil
	}
	return w.budget
}

// BuildFramePacketOverlay builds the main packet then attaches ov to pkt.Overlay.
// ov may be nil (empty band). Main DirtyLayerIDs are preserved and overlay dirties appended.
// The attach callback is the EndFrame tail: it runs before the seal so the
// handed-off packet already carries both bands.
func BuildFramePacketOverlay(root RenderObject, frameID uint64, dpr, w, h float64, attach func(pkt *scene.FramePacket)) *scene.FramePacket {
	begin := time.Now().UnixNano()
	b := BuildLayerTree(root)
	pkt := b.BuildPacket(frameID, dpr, w, h)
	if attach != nil && pkt != nil {
		attach(pkt)
	}
	sealBuiltPacket(pkt, begin)
	return pkt
}
