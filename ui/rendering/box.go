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

import "github.com/energye/gpui/render"

// RenderBox is a minimal box with optional fixed size and children stacked from top-left.
// Y-down: first child at (pad, pad), subsequent children not auto-positioned (caller SetOffset).
type RenderBox struct {
	Base
	// FixedWidth/Height if >0 force preferred size before constraints.
	FixedWidth, FixedHeight float64
	// MinContentH 是"内容最小高"（CSS min-height 语义）：不固定盒尺寸，只在
	// 子内容更矮时抬高自身；0=不设。
	MinContentH float64
	// Pad is logical padding when laying out a single expanding child.
	Pad float64
	// TightChild forces the child to exactly the fixed size minus padding
	// during layout (Flutter SizedBox tighten semantics). Opt-in: default
	// boxes stay loosened so nested viewports/flex hosts keep their
	// available-space semantics.
	TightChild bool
	// FillParent expands a childless box to the incoming bounded constraints
	// (Flutter RenderProxyBox no-child = constraints.smallest with a tight
	// parent; DecoratedBox needs it to show a background without a sized
	// child). Unbounded axes stay 0 — nothing to fill toward.
	FillParent bool
	// OnPaint optional custom paint under children.
	OnPaint func(pc *PaintContext, size Size)
}

// OwnPaint exposes OnPaint for layer-tree capture. Wrappers embedding
// *RenderBox promote it, so ownBoxPaint recognizes them without a type-list
// entry (same pattern as Base.base for baseOf).
func (b *RenderBox) OwnPaint() func(*PaintContext, Size) {
	if b == nil {
		return nil
	}
	return b.OnPaint
}

// ownBoxPaint returns the OnPaint callback for boxes carrying custom paint
// (RenderBox and wrappers embedding it via promotion, e.g. the InputBox
// family). False when there is no custom paint to capture.
func ownBoxPaint(n RenderObject) (func(*PaintContext, Size), bool) {
	type ownPainter interface {
		OwnPaint() func(*PaintContext, Size)
	}
	if h, ok := n.(ownPainter); ok && h != nil {
		if fn := h.OwnPaint(); fn != nil {
			return fn, true
		}
	}
	return nil, false
}

// NewRenderBox constructs a box.
func NewRenderBox(children ...RenderObject) *RenderBox {
	b := &RenderBox{}
	b.Init(b)
	for _, c := range children {
		b.AddChild(c)
	}
	return b
}

// Layout implements RenderObject.
func (b *RenderBox) Layout(c Constraints) Size {
	if sz, ok := b.LayoutSkipIfClean(c); ok {
		return sz
	}
	pref := Size{Width: b.FixedWidth, Height: b.FixedHeight}
	// Layout children with inner constraints (loosened by default). Boxes
	// with TightChild set force the child to exactly the fixed size minus
	// padding (Flutter RenderConstrainedBox.tighten / SizedBox semantics) —
	// opt-in because nested viewports/flex hosts rely on the loosened max
	// (K6: block-level fill is expressed by the tight variant, not here).
	inner := Constraints{
		MinWidth:  0,
		MaxWidth:  c.MaxWidth,
		MinHeight: 0,
		MaxHeight: c.MaxHeight,
	}
	if b.Pad > 0 && c.MaxWidth < Unbounded/2 {
		inner.MaxWidth = c.MaxWidth - 2*b.Pad
		if inner.MaxWidth < 0 {
			inner.MaxWidth = 0
		}
	}
	if b.Pad > 0 && c.MaxHeight < Unbounded/2 {
		inner.MaxHeight = c.MaxHeight - 2*b.Pad
		if inner.MaxHeight < 0 {
			inner.MaxHeight = 0
		}
	}
	if b.TightChild {
		if b.FixedWidth > 0 {
			tw := b.FixedWidth - 2*b.Pad
			if tw < 0 {
				tw = 0
			}
			inner.MinWidth, inner.MaxWidth = tw, tw
		}
		if b.FixedHeight > 0 {
			th := b.FixedHeight - 2*b.Pad
			if th < 0 {
				th = 0
			}
			inner.MinHeight, inner.MaxHeight = th, th
		}
	}
	var maxW, maxH float64
	for _, ch := range b.children {
		// Owner-managed geometry (e.g. text selection highlight) keeps its
		// MoveTo position and built size; it must not stretch auto-size.
		if ManualLayoutOf(ch) {
			continue
		}
		sz := ch.Layout(inner)
		// Default offset: padding top-left (Y-down).
		ch.SetOffset(Point{X: b.Pad, Y: b.Pad})
		if sz.Width > maxW {
			maxW = sz.Width
		}
		if sz.Height > maxH {
			maxH = sz.Height
		}
	}
	if pref.Width <= 0 {
		pref.Width = maxW + 2*b.Pad
	}
	if pref.Height <= 0 {
		pref.Height = maxH + 2*b.Pad
	}
	if b.FixedHeight <= 0 && b.MinContentH > 0 && pref.Height < b.MinContentH {
		pref.Height = b.MinContentH
	}
	if b.FillParent {
		if pref.Width <= 0 && c.MaxWidth < Unbounded/2 {
			pref.Width = c.MaxWidth
		}
		if pref.Height <= 0 && c.MaxHeight < Unbounded/2 {
			pref.Height = c.MaxHeight
		}
	}
	out := c.Tighten(pref)
	b.setSize(out)
	b.RememberConstraints(c)
	b.clearLayoutDirty()
	return out
}

// Paint implements RenderObject.
//
// Flutter PaintingContext paintChild walk (FPC-COMPOSITE-ONLY, FRO-REPAINT-B):
//  1. Skip node entirely if neither it nor any descendant needs paint.
//  2. If this node NeedsPaint: draw self and recurse into ALL children that
//     are not clean RepaintBoundaries (a dirty ancestor repaints its
//     non-isolated children; clean boundaries replay/skip).
//  3. If only descendants need paint (self clean): do not draw self; recurse
//     only into dirty paths (paint isolation — sibling subtrees untouched).
//
// The walk never re-paints a clean RepaintBoundary subtree unless the
// boundary itself is dirty, so paint_count/visits stay explainable.
func (b *RenderBox) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !b.NeedsPaint() && !SubtreeNeedsPaint(b) {
		return
	}
	pc.NotePaintVisit()
	if !pc.CompositeOnly || b.NeedsPaint() {
		// Self dirty (or full paint): draw self, then children.
		if b.OnPaint != nil {
			if pc.DC != nil {
				// OnPaint is a leaf drawing callback: isolate its DC state
				// (CTM/clip) so a Transform/Translate inside the callback does
				// not leak into sibling paints drawn afterwards (R5 picture
				// replay regression: Translate leaked to grid + labels).
				pc.DC.Push()
			}
			b.OnPaint(pc, b.size)
			if pc.DC != nil {
				pc.DC.Pop()
			}
		}
		b.paintChildren(pc)
		b.clearPaintDirty()
		return
	}
	// Self clean, descendants dirty: descend only into dirty paths.
	b.paintDirtyDescendants(pc)
}

// Record implements Recordable: own content is OnPaint under an isolated
// Push/Pop (Paint does the same so a Translate/Transform inside the callback
// cannot leak into siblings), then non-boundary children at their offsets.
// OnPaint is a caller closure, so the node has no content fingerprint —
// invalidation is MarkNeedsPaint (the closure owner's contract).
func (b *RenderBox) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || b == nil {
		return
	}
	if b.OnPaint != nil {
		rec.Push()
		b.OnPaint(&PaintContext{DC: rec, OriginX: ox, OriginY: oy, Scale: scale}, b.size)
		rec.Pop()
	}
	recordChildrenInto(rec, b, ox, oy, scale)
}

// paintChildren paints every child; clean RepaintBoundary children are
// skipped when in CompositeOnly mode (their Picture replays elsewhere).
func (b *RenderBox) paintChildren(pc *PaintContext) {
	for _, ch := range b.children {
		off := ch.Offset()
		if pc.CompositeOnly && ch.IsRepaintBoundary() && !ch.NeedsPaint() && !SubtreeNeedsPaint(ch) {
			continue
		}
		ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
}

// paintDirtyDescendants recurses only into paths that actually need paint.
func (b *RenderBox) paintDirtyDescendants(pc *PaintContext) {
	for _, ch := range b.children {
		if !ch.NeedsPaint() && !SubtreeNeedsPaint(ch) {
			continue
		}
		off := ch.Offset()
		ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
}

// HitTest implements RenderObject (Y-down local coords relative to this box).
func (b *RenderBox) HitTest(p Point) RenderObject {
	if b.hitTransparent {
		return nil
	}
	// Children front-to-back reverse order.
	kids := b.children
	for i := len(kids) - 1; i >= 0; i-- {
		ch := kids[i]
		off := ch.Offset()
		local := Point{X: p.X - off.X, Y: p.Y - off.Y}
		if hit := ch.HitTest(local); hit != nil {
			return hit
		}
	}
	sz := b.size
	if p.X >= 0 && p.Y >= 0 && p.X < sz.Width && p.Y < sz.Height {
		return b
	}
	return nil
}

// RenderColorBox is a solid color rectangle (logical size).
type RenderColorBox struct {
	Base
	Width, Height float64
	R, G, B, A    float64
}

// NewRenderColorBox creates a colored box; A defaults to 1 if all zero alpha with color.
func NewRenderColorBox(w, h, r, g, b, a float64) *RenderColorBox {
	c := &RenderColorBox{Width: w, Height: h, R: r, G: g, B: b, A: a}
	if c.A == 0 && (r != 0 || g != 0 || b != 0) {
		c.A = 1
	}
	c.Init(c)
	return c
}

// MoveTo repositions the box and dirties paint — the runtime-safe way to
// move an absolutely-placed child (Base.SetOffset writes the field only;
// without a dirty flag retained/CompositeOnly frames never repaint it).
func (c *RenderColorBox) MoveTo(x, y float64) {
	if c.Offset().X == x && c.Offset().Y == y {
		return
	}
	c.SetOffset(Point{X: x, Y: y})
	c.MarkNeedsPaint()
}

// SetAlpha updates opacity and dirties paint (same rationale as MoveTo).
func (c *RenderColorBox) SetAlpha(a float64) {
	if c.A == a {
		return
	}
	c.A = a
	c.MarkNeedsPaint()
}

// Layout implements RenderObject.
func (c *RenderColorBox) Layout(cons Constraints) Size {
	if sz, ok := c.LayoutSkipIfClean(cons); ok {
		return sz
	}
	out := cons.Tighten(Size{Width: c.Width, Height: c.Height})
	c.setSize(out)
	c.RememberConstraints(cons)
	c.clearLayoutDirty()
	return out
}

// Paint implements RenderObject.
// If Paint is invoked, always draw — CompositeOnly skipping is the caller's job
// (parent omits clean RepaintBoundary children). Leaves must redraw when a
// scrolling ancestor repaints.
//
// with UseBoundaryCache, a clean RepaintBoundary ColorBox Replays its
// Picture instead of re-recording (boundary_skip); dirty path re-records.
func (c *RenderColorBox) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.BoundaryCache != nil && pc.BoundaryCache.tryReplay(pc, c) {
		return // clean Replay is not a "repaint" for R12b overlay
	}
	pc.NotePaintVisit()
	sz := c.size
	w, h := sz.Width, sz.Height
	if w <= 0 {
		w = c.Width
	}
	if h <= 0 {
		h = c.Height
	}
	fillRect(pc, 0, 0, w, h, c.R, c.G, c.B, c.A)
	// R12b: mark live re-paints (dirty path / first record), not cache hits.
	pc.NoteDebugRepaint(w, h)
	c.clearPaintDirty()
	if pc.BoundaryCache != nil && c.IsRepaintBoundary() {
		pc.BoundaryCache.Store(pc, c)
	}
}

// Record implements Recordable: the solid fill at the absolute origin,
// identical to Paint's fillRect.
func (c *RenderColorBox) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || c == nil {
		return
	}
	sz := c.size
	w, h := sz.Width, sz.Height
	if w <= 0 {
		w = c.Width
	}
	if h <= 0 {
		h = c.Height
	}
	fillRectOn(rec, ox, oy, w, h, c.R, c.G, c.B, c.A)
}

// SubtreeNeedsPaint reports whether n or any descendant needs paint.
func SubtreeNeedsPaint(n RenderObject) bool {
	if n == nil {
		return false
	}
	if n.NeedsPaint() {
		return true
	}
	for _, c := range n.Children() {
		if SubtreeNeedsPaint(c) {
			return true
		}
	}
	return false
}

// HitTest implements RenderObject.
func (c *RenderColorBox) HitTest(p Point) RenderObject {
	sz := c.size
	if p.X >= 0 && p.Y >= 0 && p.X < sz.Width && p.Y < sz.Height {
		return c
	}
	return nil
}
