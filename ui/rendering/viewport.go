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
	"os"

	"math"
)

// ScrollAware is implemented by content that must rebinding when the viewport scrolls
// (e.g. VirtualList). Called with content-space scroll offset and viewport height.
type ScrollAware interface {
	OnViewportScroll(offsetY, viewportH float64)
}

// RenderViewport clips painting to its bounds and applies ScrollOffset to its child.
//
// Scroll convention (Y-down):
//
//	ScrollOffset.Y increases → content moves up relative to the viewport
//	(user scrolls the list downward).
//
// SetScrollOffset / ScrollBy mark paint only (not layout), unless content's
// OnViewportScroll triggers a bind-window layout (VirtualList).
//
// Optional Physics (FScroll-PHYSICS) clamps and drives Fling/TickPhysics ballistic
// motion. Nil Physics keeps the historical hard clamp with no fling.
type RenderViewport struct {
	Base
	scrollX, scrollY float64
	// builtScrollX/Y 上次进入层构建时的滚动偏移（变化→本帧边界层 FullAreaDamage）
	builtScrollX, builtScrollY float64
	builtScrollValid           bool
	// FixedWidth/FixedHeight are optional exact sizes that override the
	// constraint-derived size when > 0. An unset height grows the viewport to
	// the constraint max (full window under an AbsoluteBox), which can overlap
	// bands placed below it — fixed sizes keep scrolled content inside bounds.
	FixedWidth  float64
	FixedHeight float64
	// maxScrollY optional clamp; if < 0, derived from content height when known.
	maxScrollY    float64
	contentHeight float64
	// AllowHorizontal enables two-axis scrolling (table wide content). Default
	// false keeps the strict vertical-viewport semantics (scrollX pinned 0).
	AllowHorizontal bool
	maxScrollX      float64
	contentWidth    float64
	ShowScrollbar bool
	// Physics applies boundary + ballistic fling (nil = hard clamp only).
	Physics ScrollPhysics
	// ballistic is the active fling simulation (vertical); nil when idle.
	ballistic BallisticSimulation
	// OnScroll notifies offset changes (component-side sync: frozen header
	// panes follow the body's horizontal scroll). Called on the UI thread.
	OnScroll func(x, y float64)
}

// NewRenderViewport creates a viewport with optional content child.
func NewRenderViewport(content RenderObject) *RenderViewport {
	v := &RenderViewport{maxScrollY: -1, maxScrollX: -1}
	v.Init(v)
	v.SetRelayoutBoundary(true)
	// The viewport is its own repaint boundary (Flutter-aligned: a scroll
	// view clips into its own layer). Without it, every SetScrollOffset
	// bubbles paint-dirty past the clip to the window root and re-records
	// the full-surface root texture each frame (C4: damage_ratio pinned at
	// 1.0, ~45 needless texture records/frame, RSS churn).
	v.SetRepaintBoundary(true)
	if content != nil {
		v.AddChild(content)
		markContentCacheUnit(content)
	}
	return v
}

// markContentCacheUnit makes the content subtree the boundary cache unit
// (Flutter ViewportLayer): its picture is scroll-independent (the viewport
// applies scroll as a canvas transform), so a clean content root replays at
// zero re-record while the viewport scrolls.
func markContentCacheUnit(c RenderObject) {
	if c == nil {
		return
	}
	if b, ok := baseOf(c); ok {
		b.SetRepaintBoundary(true)
	}
}

// Content returns the first child or nil.
func (v *RenderViewport) Content() RenderObject {
	if v == nil || len(v.children) == 0 {
		return nil
	}
	return v.children[0]
}

// SetContent replaces the single content child.
func (v *RenderViewport) SetContent(c RenderObject) {
	if v == nil {
		return
	}
	for len(v.children) > 0 {
		v.RemoveChild(v.children[0])
	}
	if c != nil {
		v.AddChild(c)
		markContentCacheUnit(c)
	}
}

// ScrollOffset returns current scroll in logical pixels.
func (v *RenderViewport) ScrollOffset() Point {
	if v == nil {
		return Point{}
	}
	return Point{X: v.scrollX, Y: v.scrollY}
}

// SetScrollOffset sets scroll offset (paint-only path for viewport itself).
// Applies Physics.AdjustPosition when set; otherwise hard-clamps to [0, maxScrollY].
// User-driven SetScrollOffset cancels an active ballistic fling.
func (v *RenderViewport) SetScrollOffset(x, y float64) {
	v.setScrollOffset(x, y, true)
}

func (v *RenderViewport) setScrollOffset(x, y float64, cancelBallistic bool) {
	if v == nil {
		return
	}
	if cancelBallistic {
		v.ballistic = nil
	}
	minY, maxY := 0.0, v.maxScrollY
	if maxY < 0 {
		// Unset max: still prevent negative; allow any positive until layout.
		if v.Physics != nil {
			y = v.Physics.AdjustPosition(y, 0, math.Inf(1))
		} else if y < 0 {
			y = 0
		}
	} else if v.Physics != nil {
		y = v.Physics.AdjustPosition(y, minY, maxY)
	} else {
		if y < 0 {
			y = 0
		}
		if y > maxY {
			y = maxY
		}
	}
	if !v.AllowHorizontal {
		// 垂直视口水平滚动范围恒 0（Flutter 垂直 ScrollView 语义）。
		x = 0
	} else {
		// maxX < 0 = 尚未布局（内容宽度未知）：先允许正偏移，Layout 再按内容夹紧
		//（与 maxScrollY 的未设哨兵同语义；编辑框长单行随光标滚动即依赖此序）。
		if maxX := v.maxScrollX; maxX >= 0 {
			if x < 0 {
				x = 0
			}
			if x > maxX {
				x = maxX
			}
		} else if x < 0 {
			x = 0
		}
	}
	if x == v.scrollX && y == v.scrollY {
		return
	}
	v.scrollX, v.scrollY = x, y
	if v.OnScroll != nil {
		v.OnScroll(x, y)
	}
	v.notifyContentScroll()
	v.MarkNeedsPaint()
}

// ScrollBy adds delta to scroll offset.
func (v *RenderViewport) ScrollBy(dx, dy float64) {
	if v == nil {
		return
	}
	v.SetScrollOffset(v.scrollX+dx, v.scrollY+dy)
}

// SetPhysics installs scroll physics (may be nil to restore hard clamp only).
func (v *RenderViewport) SetPhysics(p ScrollPhysics) {
	if v == nil {
		return
	}
	v.Physics = p
	v.ballistic = nil
	// Re-clamp current offset under new physics.
	v.setScrollOffset(v.scrollX, v.scrollY, true)
}

// Fling starts a vertical ballistic simulation from velocityY (px/s in scroll space).
// No-op without Physics or when CreateBallistic returns nil. Cancels prior fling.
func (v *RenderViewport) Fling(velocityY float64) {
	if v == nil || v.Physics == nil {
		return
	}
	maxY := v.maxScrollY
	if maxY < 0 {
		maxY = math.Inf(1)
	}
	v.ballistic = v.Physics.CreateBallistic(velocityY, v.scrollY, 0, maxY)
}

// TickPhysics advances an active fling by dt seconds.
// Returns true if a ballistic simulation is still running (caller should schedule frames).
func (v *RenderViewport) TickPhysics(dt float64) bool {
	if v == nil || v.ballistic == nil {
		return false
	}
	if dt < 0 {
		dt = 0
	}
	pos, done := v.ballistic.Step(dt)
	v.setScrollOffset(v.scrollX, pos, false)
	if done {
		v.ballistic = nil
		return false
	}
	return true
}

// HasBallistic reports whether a fling is in progress.
func (v *RenderViewport) HasBallistic() bool {
	return v != nil && v.ballistic != nil
}

// ScrollToIndex scrolls so item index sits at the top of the viewport when content
// is a *VirtualList (fixed or variable extent). Uses VirtualList.ScrollOffsetForIndex
// (prefix-sum for variable rows — not index×fixedExtent). Returns false if content
// is not a VirtualList. Clamping uses the viewport max scroll after layout.
func (v *RenderViewport) ScrollToIndex(index int) bool {
	if v == nil {
		return false
	}
	list, ok := v.Content().(*VirtualList)
	if !ok || list == nil {
		return false
	}
	y := list.ScrollOffsetForIndex(index)
	v.SetScrollOffset(v.scrollX, y)
	return true
}

// SetMaxScrollY clamps vertical scroll; <0 means no explicit clamp (until Layout sets one).
func (v *RenderViewport) SetMaxScrollY(max float64) {
	if v == nil {
		return
	}
	v.maxScrollY = max
	if max >= 0 && v.scrollY > max {
		v.SetScrollOffset(v.scrollX, max)
	}
}

// MaxScrollY returns the vertical clamp. <0 means unset / unlimited for clamping purposes
// until Layout derives content-based max.
func (v *RenderViewport) MaxScrollY() float64 {
	if v == nil {
		return -1
	}
	return v.maxScrollY
}

// MaxScrollX returns the horizontal clamp (0 unless AllowHorizontal; unset
// before first Layout reads as 0 for scrollbar/caller purposes).
func (v *RenderViewport) MaxScrollX() float64 {
	if v == nil || !v.AllowHorizontal || v.maxScrollX < 0 {
		return 0
	}
	return v.maxScrollX
}

func (v *RenderViewport) notifyContentScroll() {
	c := v.Content()
	if c == nil {
		return
	}
	if sa, ok := c.(ScrollAware); ok {
		sa.OnViewportScroll(v.scrollY, v.size.Height)
	}
}

// Layout implements RenderObject: viewport size from constraints; content laid out loosely.
func (v *RenderViewport) Layout(c Constraints) Size {
	if sz, ok := v.LayoutSkipIfClean(c); ok {
		return sz
	}
	out := c.Tighten(Size{Width: c.MaxWidth, Height: c.MaxHeight})
	if v.FixedWidth > 0 {
		out.Width = v.FixedWidth
	}
	if v.FixedHeight > 0 {
		out.Height = v.FixedHeight
	}
	if out.Width >= Unbounded/2 {
		out.Width = c.MinWidth
	}
	if out.Height >= Unbounded/2 {
		out.Height = c.MinHeight
	}
	v.setSize(out)
	if ch := v.Content(); ch != nil {
		// Content may be taller (and wider when AllowHorizontal) than viewport.
		inner := Constraints{
			MinWidth: out.Width, MaxWidth: out.Width,
			MinHeight: 0, MaxHeight: Unbounded,
		}
		if v.AllowHorizontal {
			inner.MinWidth, inner.MaxWidth = 0, Unbounded
		}
		csz := ch.Layout(inner)
		v.contentHeight = csz.Height
		v.contentWidth = csz.Width
		ch.SetOffset(Point{}) // paint applies scroll
		// Auto max scroll from content.
		maxY := csz.Height - out.Height
		if maxY < 0 {
			maxY = 0
		}
		v.maxScrollY = maxY
		if v.scrollY > maxY {
			v.scrollY = maxY
		}
		maxX := 0.0
		if v.AllowHorizontal {
			maxX = csz.Width - out.Width
			if maxX < 0 {
				maxX = 0
			}
		}
		v.maxScrollX = maxX
		if v.scrollX > maxX {
			v.scrollX = maxX
		}
		if os.Getenv("GPUI_SCROLL_DBG") == "1" {
			fmt.Fprintf(os.Stderr, "DBG viewport layout size=%vx%v content=%v max=%v\n", out.Width, out.Height, csz.Height, v.maxScrollY)
		}
		v.notifyContentScroll()
	}
	v.RememberConstraints(c)
	v.clearLayoutDirty()
	return out
}

// structuralNode marks the viewport as never-its-own-cache-unit (see
// structuralNode in record.go): the content boundary is the cache unit.
func (v *RenderViewport) structuralNode() {}

// maxViewportContentCacheHeight caps the content-boundary cache: a picture
// taller than this is not worth a full-content recording (memory + upload),
// so the content subtree falls back to live paint. Virtual lists are not
// recordable roots and are unaffected (their mounted content is viewport-sized).
const maxViewportContentCacheHeight = 8192.0

// Paint implements RenderObject.
//
// RenderViewport is deliberately NOT Recordable: it is a structural scroll
// node, not a cache unit. Its content subtree is the cache unit (the viewport
// layer is Boundary+ClipRect+scroll Transform in BuildLayerTree), so baking
// the viewport itself would bake the scroll offset and go stale on every
// scroll step.
//
// Scroll is applied as a CANVAS TRANSFORM around content-local (0,0), never by
// shifting the content origin. That keeps a content boundary's stored anchor
// scroll-independent: a clean recording replays at zero re-record while the
// viewport scrolls, and a dirty content re-records in content-local coordinates
// (record-time scroll never baked in — scroll anchoring would shift the picture
// and corrupt pixels at other offsets, as the divider session measured).
func (v *RenderViewport) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !v.NeedsPaint() && !SubtreeNeedsPaint(v) {
		return
	}
	pc.NotePaintVisit()
	paintSelf := !pc.CompositeOnly || v.NeedsPaint()
	sz := v.size
	// Always clip when drawing content; scroll dirties the viewport so paintSelf is true.
	if ch := v.Content(); ch != nil && (paintSelf || ch.NeedsPaint() || SubtreeNeedsPaint(ch)) {
		pushClipRect(pc, 0, 0, sz.Width, sz.Height)
		// Move the canvas to the content's local origin, then by -scroll so
		// positive scrollY moves content up. Children paint in content-local
		// coordinates (origin 0,0), so their recordings never contain scroll.
		if pc.DC != nil {
			pc.DC.Push()
			// 滚动偏移按物理像素取整（同 layer_build，Flutter snapOffsetToPixel）
			s := pc.Scale
			if s <= 0 {
				s = 1
			}
			pc.DC.Translate(pc.OriginX-math.Floor(v.scrollX*s+0.5)/s, pc.OriginY-math.Floor(v.scrollY*s+0.5)/s)
		}
		childPC := pc.WithOrigin(0, 0)
		childPC.ViewportClipX, childPC.ViewportClipY = v.scrollX, v.scrollY
		childPC.ViewportClipW, childPC.ViewportClipH = sz.Width, sz.Height
		childPC.HasViewportClip = true
		childPC.ScrollChainX = pc.ScrollChainX + v.scrollX
		childPC.ScrollChainY = pc.ScrollChainY + v.scrollY
		if paintSelf {
			// Content must redraw at the new scroll position even if its
			// NeedsPaint was false (the transform moved it).
			childPC.CompositeOnly = false
		}
		// Oversized content: drop the boundary entry and fall back to live
		// paint for this subtree (honest cost, no giant picture).
		if childPC.UseBoundaryCache && ch.IsRepaintBoundary() && recordableNode(ch) &&
			ch.Size().Height > maxViewportContentCacheHeight {
			if childPC.BoundaryCache != nil {
				childPC.BoundaryCache.Invalidate(ch)
			}
			childPC.UseBoundaryCache = false
		}
		ch.Paint(childPC)
		if pc.DC != nil {
			pc.DC.Pop()
		}
		popClip(pc)
	}
	if v.ShowScrollbar {
		v.paintScrollbar(pc, sz)
	}
	if paintSelf {
		v.clearPaintDirty()
	}
}

// paintScrollbar draws a lightweight vertical scrollbar overlay. The wheel and
// drag adapters remain the interaction path; this only makes overflow visible.
func (v *RenderViewport) paintScrollbar(pc *PaintContext, sz Size) {
	if pc == nil || pc.DC == nil || v.contentHeight <= sz.Height+1 || sz.Height < 24 {
		return
	}
	trackX, trackW := sz.Width-10, 6
	trackY, trackH := 4, int(sz.Height-8)
	FillRoundRect(pc, float64(trackX), float64(trackY), float64(trackW), float64(trackH), 3, 0, 0, 0, 0.08)
	maxY := v.maxScrollY
	if maxY <= 0 {
		return
	}
	thumbH := int(float64(trackH) * sz.Height / v.contentHeight)
	if thumbH < 24 {
		thumbH = 24
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	maxThumbY := trackH - thumbH
	thumbY := trackY + int(float64(maxThumbY)*(v.scrollY/maxY))
	FillRoundRect(pc, float64(trackX), float64(thumbY), float64(trackW), float64(thumbH), 3, 0, 0, 0, 0.25)
	// 水平滚动条（双轴视口）：底缘 10px 带，thumb 按 scrollX 比例。
	if v.AllowHorizontal && v.contentWidth > sz.Width+1 && sz.Width >= 24 && v.maxScrollX > 0 {
		trackY2, trackH2 := sz.Height-10, 6
		trackX2, trackW2 := 4, int(sz.Width-8)
		FillRoundRect(pc, float64(trackX2), float64(trackY2), float64(trackW2), float64(trackH2), 3, 0, 0, 0, 0.08)
		thumbW := int(float64(trackW2) * sz.Width / v.contentWidth)
		if thumbW < 24 {
			thumbW = 24
		}
		if thumbW > trackW2 {
			thumbW = trackW2
		}
		maxThumbX := trackW2 - thumbW
		thumbX := trackX2 + int(float64(maxThumbX)*(v.scrollX/v.maxScrollX))
		FillRoundRect(pc, float64(thumbX), float64(trackY2), float64(thumbW), float64(trackH2), 3, 0, 0, 0, 0.25)
	}
}

// HitTest implements RenderObject.
func (v *RenderViewport) HitTest(p Point) RenderObject {
	sz := v.size
	if p.X < 0 || p.Y < 0 || p.X >= sz.Width || p.Y >= sz.Height {
		return nil
	}
	if ch := v.Content(); ch != nil {
		// Transform into content space.
		cp := Point{X: p.X + v.scrollX, Y: p.Y + v.scrollY}
		if hit := ch.HitTest(cp); hit != nil {
			return hit
		}
	}
	return v
}
