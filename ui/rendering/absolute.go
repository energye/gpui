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

// AbsoluteBox is a fixed-size container that **preserves** each child's Offset
// during Layout (unlike RenderBox, which resets children to Pad).
//
// Use for HUD / demo shells where widgets are placed at absolute logical
// coordinates inside the window.
type AbsoluteBox struct {
	Base
	FixedWidth, FixedHeight float64
	// Background optional solid fill under children (nil = transparent).
	Background *Color
	// Passthrough (overlay hosts): when no child is hit, the box does NOT
	// claim the point itself, so pointer events fall through to whatever sits
	// behind the host in its parent. Use for full-window popup layers that must
	// only capture their own popups.
	Passthrough bool
}

// Color is a simple RGBA for AbsoluteBox background.
type Color struct {
	R, G, B, A float64
}

// NewAbsoluteBox creates an absolute container of the given size.
func NewAbsoluteBox(w, h float64) *AbsoluteBox {
	a := &AbsoluteBox{FixedWidth: w, FixedHeight: h}
	a.Init(a)
	return a
}

// Place adds child (if not already a child) and sets its offset.
func (a *AbsoluteBox) Place(child RenderObject, x, y float64) {
	if a == nil || child == nil {
		return
	}
	found := false
	for _, c := range a.children {
		if c == child {
			found = true
			break
		}
	}
	if !found {
		a.AddChild(child)
	}
	child.SetOffset(Point{X: x, Y: y})
}

// Layout implements RenderObject: size from Fixed*; layout each child loosely
// without clobbering Offset. Missing Fixed* fills the incoming constraints
// only when that axis is bounded — under an unbounded axis the box bounds its
// children instead of expanding to 1e9 (Flutter Stack shrink-wrap semantics;
// the old expansion sized overlay hosts to Unbounded and pushed bubbles off
// every clip).
func (a *AbsoluteBox) Layout(c Constraints) Size {
	if sz, ok := a.LayoutSkipIfClean(c); ok {
		return sz
	}
	inner := Constraints{
		MinWidth: 0, MaxWidth: c.MaxWidth,
		MinHeight: 0, MaxHeight: c.MaxHeight,
	}
	for _, ch := range a.children {
		off := ch.Offset()
		_ = ch.Layout(inner)
		ch.SetOffset(off) // critical: keep absolute placement
	}
	pref := Size{Width: a.FixedWidth, Height: a.FixedHeight}
	if pref.Width <= 0 {
		if c.MaxWidth >= Unbounded/2 {
			pref.Width = childrenExtent(a.children, true)
		} else {
			pref.Width = c.MaxWidth
		}
	}
	if pref.Height <= 0 {
		if c.MaxHeight >= Unbounded/2 {
			pref.Height = childrenExtent(a.children, false)
		} else {
			pref.Height = c.MaxHeight
		}
	}
	out := c.Tighten(pref)
	a.setSize(out)
	if out.Width != c.MaxWidth || out.Height != c.MaxHeight {
		tighter := Constraints{
			MinWidth: 0, MaxWidth: out.Width,
			MinHeight: 0, MaxHeight: out.Height,
		}
		for _, ch := range a.children {
			off := ch.Offset()
			_ = ch.Layout(tighter)
			ch.SetOffset(off)
		}
	}
	a.RememberConstraints(c)
	a.clearLayoutDirty()
	return out
}

// childrenExtent returns the right (horizontal) or bottom (vertical) edge of
// the placed children, floored at 0.
func childrenExtent(children []RenderObject, horizontal bool) float64 {
	ext := 0.0
	for _, ch := range children {
		if ch == nil {
			continue
		}
		off, sz := ch.Offset(), ch.Size()
		end := off.Y + sz.Height
		if horizontal {
			end = off.X + sz.Width
		}
		if end > ext {
			ext = end
		}
	}
	return ext
}

// Paint implements RenderObject.
func (a *AbsoluteBox) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	// own-content Picture Replay. Nested RepaintBoundary children are not
	// baked into this Picture — always walk them after a successful tryReplay
	// so each child can skip/rerecord independently (no stale outer bake).
	if pc.BoundaryCache != nil && a.IsRepaintBoundary() && pc.BoundaryCache.tryReplay(pc, a) {
		a.paintNestedRepaintBoundaries(pc)
		return
	}
	if pc.CompositeOnly && !a.NeedsPaint() && !SubtreeNeedsPaint(a) {
		return
	}
	pc.NotePaintVisit()
	selfDirty := a.NeedsPaint()
	paintSelf := !pc.CompositeOnly || selfDirty
	if paintSelf {
		if a.Background != nil {
			bg := a.Background
			fillRect(pc, 0, 0, a.size.Width, a.size.Height, bg.R, bg.G, bg.B, bg.A)
		}
		for _, ch := range a.children {
			off := ch.Offset()
			if pc.CompositeOnly && ch.IsRepaintBoundary() && !ch.NeedsPaint() && !SubtreeNeedsPaint(ch) {
				continue
			}
			ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
		}
		a.clearPaintDirty()
		// Re-store own-content Picture only when this boundary itself was dirty
		// or had no entry. Inner-only dirty must not bump outer boundary_rerecord.
		if pc.BoundaryCache != nil && a.IsRepaintBoundary() && (selfDirty || !pc.BoundaryCache.HasValid(a)) {
			pc.BoundaryCache.Store(pc, a)
		}
		return
	}
	// Only descendants dirty (CompositeOnly): walk dirty paths; do not re-store.
	for _, ch := range a.children {
		if !ch.NeedsPaint() && !SubtreeNeedsPaint(ch) {
			continue
		}
		off := ch.Offset()
		ch.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
}

// Record implements Recordable: background then non-boundary children at
// their absolute offsets (same own-content scope Paint stores).
func (a *AbsoluteBox) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || a == nil {
		return
	}
	sz := a.size
	if a.Background != nil {
		bg := a.Background
		fillRectOn(rec, ox, oy, sz.Width, sz.Height, bg.R, bg.G, bg.B, bg.A)
	}
	recordChildrenInto(rec, a, ox, oy, scale)
}

// paintNestedRepaintBoundaries paints IsRepaintBoundary children (and RB
// descendants under non-RB wrappers) after this box's own content was Replayed.
// Non-RB visual content is already in the parent Picture and must not be redrawn.
func (a *AbsoluteBox) paintNestedRepaintBoundaries(pc *PaintContext) {
	if a == nil || pc == nil {
		return
	}
	for _, ch := range a.children {
		if ch == nil {
			continue
		}
		off := ch.Offset()
		childPC := pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y)
		if ch.IsRepaintBoundary() {
			ch.Paint(childPC)
			continue
		}
		// Non-RB wrapper: do not re-paint its own content; only reach nested RBs.
		paintRepaintBoundaryDescendants(ch, childPC)
	}
}

// paintRepaintBoundaryDescendants walks n without painting n itself, invoking
// Paint on every IsRepaintBoundary descendant (for post-tryReplay of parents).
func paintRepaintBoundaryDescendants(n RenderObject, pc *PaintContext) {
	if n == nil || pc == nil {
		return
	}
	for _, ch := range n.Children() {
		if ch == nil {
			continue
		}
		off := ch.Offset()
		childPC := pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y)
		if ch.IsRepaintBoundary() {
			ch.Paint(childPC)
			continue
		}
		paintRepaintBoundaryDescendants(ch, childPC)
	}
}

// HitTest implements RenderObject (children front-to-back reverse).
func (a *AbsoluteBox) HitTest(p Point) RenderObject {
	kids := a.children
	for i := len(kids) - 1; i >= 0; i-- {
		ch := kids[i]
		off := ch.Offset()
		local := Point{X: p.X - off.X, Y: p.Y - off.Y}
		if hit := ch.HitTest(local); hit != nil {
			return hit
		}
	}
	if a.Passthrough {
		return nil
	}
	sz := a.size
	if p.X >= 0 && p.Y >= 0 && p.X < sz.Width && p.Y < sz.Height {
		return a
	}
	return nil
}
