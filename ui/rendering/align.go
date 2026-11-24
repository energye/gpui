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

// RenderAlignBox is a Flutter-style Align: it fills the incoming constraints
// and positions its child by fractional alignment of the leftover space
// (Flutter FractionalOffset semantics). Positioning is layout-driven — on
// parent resize the child offset is recomputed by Layout, so animated blocks
// follow the parent size without imperative coordinates or clamping.
type RenderAlignBox struct {
	Base
	// AlignX/AlignY are fractional alignment in 0..1 (0 = left/top,
	// 0.5 = center, 1 = right/bottom).
	AlignX, AlignY float64
	// FixedWidth/Height 0 = fill parent max constraints.
	FixedWidth, FixedHeight float64

	child RenderObject
}

// NewRenderAlignBox builds an align box with one child. The child is laid out
// with loose constraints and offset by the fractional alignment.
func NewRenderAlignBox(child RenderObject, ax, ay float64) *RenderAlignBox {
	a := &RenderAlignBox{AlignX: ax, AlignY: ay, child: child}
	a.Init(a)
	if child != nil {
		a.AddChild(child)
	}
	return a
}

// SetAlignment changes the fractional alignment and repositions the child
// directly (no layout pass: the parent size is unchanged, only the offset
// moves). Pure offset move marks nothing — like AbsoluteBox.Place, the
// retained textured path reuses the child's cached texture and damages
// old ∪ new footprints via blit (see PictureTextureCache.blit, d75dfe86).
// Content changes still need an explicit MarkNeedsPaint by the caller.
// Layout still recomputes the offset on parent resize.
func (a *RenderAlignBox) SetAlignment(ax, ay float64) {
	if a == nil {
		return
	}
	if a.AlignX == ax && a.AlignY == ay {
		return
	}
	a.AlignX, a.AlignY = ax, ay
	if sz := a.Size(); a.child != nil && sz.Width > 0 && sz.Height > 0 {
		csz := a.child.Size()
		a.child.SetOffset(Point{
			X: (sz.Width - csz.Width) * a.AlignX,
			Y: (sz.Height - csz.Height) * a.AlignY,
		})
		return
	}
	a.MarkNeedsLayout()
}

// Layout implements RenderObject: size from constraints, child laid out loose,
// child offset = leftover space * alignment.
//
// Flutter RenderPositionedBox semantics: a missing factor fills the incoming
// constraints only when that axis is bounded; under an unbounded axis the box
// shrink-wraps to the child. (Before this, Align under unbounded height
// expanded to 1e9 and pushed the child out of every clip — Result/notification
// style composition painted nothing.)
func (a *RenderAlignBox) Layout(c Constraints) Size {
	if sz, ok := a.LayoutSkipIfClean(c); ok {
		return sz
	}
	loose := Constraints{
		MinWidth: 0, MaxWidth: c.MaxWidth,
		MinHeight: 0, MaxHeight: c.MaxHeight,
	}
	var csz Size
	if a.child != nil {
		csz = a.child.Layout(loose)
	}
	pref := Size{Width: a.FixedWidth, Height: a.FixedHeight}
	shrinkW, shrinkH := false, false
	if pref.Width <= 0 {
		if c.MaxWidth >= Unbounded/2 {
			pref.Width, shrinkW = csz.Width, true
		} else {
			pref.Width = c.MaxWidth
		}
	}
	if pref.Height <= 0 {
		if c.MaxHeight >= Unbounded/2 {
			pref.Height, shrinkH = csz.Height, true
		} else {
			pref.Height = c.MaxHeight
		}
	}
	out := c.Tighten(pref)
	a.setSize(out)
	if a.child != nil {
		// 收缩轴已按子尺寸定尺寸；其余轴若被 min/固定值收得比父级松约束更紧，重排子节点。
		if (!shrinkW && out.Width != c.MaxWidth) || (!shrinkH && out.Height != c.MaxHeight) {
			csz = a.child.Layout(Constraints{
				MinWidth: 0, MaxWidth: out.Width,
				MinHeight: 0, MaxHeight: out.Height,
			})
		}
		a.child.SetOffset(Point{
			X: (out.Width - csz.Width) * a.AlignX,
			Y: (out.Height - csz.Height) * a.AlignY,
		})
	}
	a.RememberConstraints(c)
	a.clearLayoutDirty()
	return out
}

// Record implements Recordable: no own content; the child (and its
// non-boundary descendants) at its laid-out offset. Alignment is already
// reflected by that offset.
func (a *RenderAlignBox) Record(rec render.Canvas, ox, oy, scale float64) {
	if rec == nil || a == nil {
		return
	}
	recordChildrenInto(rec, a, ox, oy, scale)
}

// Paint implements RenderObject: only the child is drawn (no own content).
func (a *RenderAlignBox) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !a.NeedsPaint() && !SubtreeNeedsPaint(a) {
		return
	}
	pc.NotePaintVisit()
	if a.child != nil {
		off := a.child.Offset()
		a.child.Paint(pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y))
	}
	a.clearPaintDirty()
}

// HitTest implements RenderObject (child offset relative to this box).
func (a *RenderAlignBox) HitTest(p Point) RenderObject {
	if a.child != nil {
		off := a.child.Offset()
		if hit := a.child.HitTest(Point{X: p.X - off.X, Y: p.Y - off.Y}); hit != nil {
			return hit
		}
	}
	return nil
}
