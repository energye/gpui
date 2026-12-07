//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package rendering

// height_transition.go — 内容高度过渡节点（Alert smooth-closed 等）：
// 子内容按自然高布局，节点只报 Progress×自然高并裁剪绘制。结构节点，
// 子内容边界仍是缓存单元。

// RenderHeightTransition clips a naturally laid-out child to a fractional height.
type RenderHeightTransition struct {
	Base
	Progress float64
	// OffsetTop shifts the child up as the transition closes（padding-top
	// collapse approximation）；0 keeps content top-aligned.
	OffsetTop float64
	child     RenderObject
}

// NewHeightTransition wraps child at the given height progress (0..1).
func NewHeightTransition(child RenderObject, progress float64) *RenderHeightTransition {
	h := &RenderHeightTransition{Progress: progress, child: child}
	h.Init(h)
	if child != nil {
		h.AddChild(child)
	}
	return h
}

// structuralNode marks the node as never its own cache unit.
func (h *RenderHeightTransition) structuralNode() {}

func (h *RenderHeightTransition) Content() RenderObject { return h.child }

// Layout lays the child unbounded vertically, then reports progress×height.
func (h *RenderHeightTransition) Layout(c Constraints) Size {
	if sz, ok := h.LayoutSkipIfClean(c); ok {
		return sz
	}
	inner := Constraints{MinWidth: c.MinWidth, MaxWidth: c.MaxWidth, MinHeight: 0, MaxHeight: Unbounded}
	var csz Size
	if h.child != nil {
		csz = h.child.Layout(inner)
		h.child.SetOffset(Point{})
	}
	p := h.Progress
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	out := c.Tighten(Size{Width: csz.Width, Height: csz.Height * p})
	h.setSize(out)
	h.RememberConstraints(c)
	h.clearLayoutDirty()
	return out
}

// Paint clips the child subtree to the current animated height.
func (h *RenderHeightTransition) Paint(pc *PaintContext) {
	if pc == nil || h.child == nil || h.Progress <= 0 {
		return
	}
	if pc.CompositeOnly && !h.NeedsPaint() && !SubtreeNeedsPaint(h) {
		return
	}
	pc.NotePaintVisit()
	paintSelf := !pc.CompositeOnly || h.NeedsPaint()
	if paintSelf || h.child.NeedsPaint() || SubtreeNeedsPaint(h.child) {
		pushClipRect(pc, 0, 0, h.size.Width, h.size.Height)
		off := h.child.Offset()
		shift := 0.0
		if h.OffsetTop > 0 {
			shift = h.OffsetTop * (1 - h.Progress)
		}
		childPC := pc.WithOrigin(pc.OriginX+off.X, pc.OriginY+off.Y-shift)
		childPC.ViewportClipX, childPC.ViewportClipY = 0, 0
		childPC.ViewportClipW, childPC.ViewportClipH = h.size.Width, h.size.Height
		childPC.HasViewportClip = true
		if paintSelf {
			childPC.CompositeOnly = false
		}
		h.child.Paint(childPC)
		popClip(pc)
	}
	if paintSelf {
		h.clearPaintDirty()
	}
}

// HitTest limits hits to the current animated height.
func (h *RenderHeightTransition) HitTest(p Point) RenderObject {
	if p.X < 0 || p.Y < 0 || p.X >= h.size.Width || p.Y >= h.size.Height {
		return nil
	}
	if h.child != nil {
		shift := 0.0
		if h.OffsetTop > 0 {
			shift = h.OffsetTop * (1 - h.Progress)
		}
		if hit := h.child.HitTest(Point{X: p.X, Y: p.Y + shift}); hit != nil {
			return hit
		}
	}
	return h
}
