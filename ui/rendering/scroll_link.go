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

// scroll_link.go — 滚动联动装饰节点（表头固定 / 冻结列）。
//
// FollowX: 子节点在绘制/命中时加回祖先视口的累计水平滚动（水平滚动视口
// 已把内容左移 scrollX，补回后视觉冻结在列位）。
// PinY: 子节点在内容滚动越过自身内容位置后钉在可视顶（钳制 MaxShift，到
// 表格底部为止）。
// 两个偏移都在 Paint 读 ScrollChain（祖先视口的累计偏移）并在每次绘制后
// 记录，HitTest 用同一偏移逆变换——绘制与命中同源。节点是独立重绘边界，
// 外层内容录制会把它当嵌套边界跳过，滚动期只重绘自身（表头/冻结列）。

// RenderScrollLink wraps one decoration child with scroll-follow behavior.
type RenderScrollLink struct {
	Base
	child    RenderObject
	FollowX  bool
	PinY     bool
	MaxShift float64
	lastDX   float64
	lastDY   float64
}

// NewRenderScrollLink builds a scroll-linked decoration node.
func NewRenderScrollLink(child RenderObject, followX, pinY bool, maxShift float64) *RenderScrollLink {
	l := &RenderScrollLink{child: child, FollowX: followX, PinY: pinY, MaxShift: maxShift}
	l.Init(l)
	l.SetRepaintBoundary(true)
	if child != nil {
		l.AddChild(child)
	}
	return l
}

// Layout implements RenderObject: size follows the child at its natural spot.
func (l *RenderScrollLink) Layout(c Constraints) Size {
	if sz, ok := l.LayoutSkipIfClean(c); ok {
		return sz
	}
	if l.child != nil {
		sz := l.child.Layout(c)
		l.setSize(sz)
		l.child.SetOffset(Point{})
	} else {
		l.setSize(c.Tighten(Size{}))
	}
	l.RememberConstraints(c)
	l.clearLayoutDirty()
	return l.size
}

// Paint implements RenderObject.
func (l *RenderScrollLink) Paint(pc *PaintContext) {
	if pc == nil {
		return
	}
	if pc.CompositeOnly && !l.NeedsPaint() && !SubtreeNeedsPaint(l) {
		return
	}
	pc.NotePaintVisit()
	dx, dy := 0.0, 0.0
	if l.FollowX {
		dx = pc.ScrollChainX
	}
	if l.PinY {
		shift := pc.ScrollChainY - pc.OriginY
		if shift < 0 {
			shift = 0
		}
		if l.MaxShift > 0 && shift > l.MaxShift {
			shift = l.MaxShift
		}
		dy = shift
	}
	l.lastDX, l.lastDY = dx, dy
	if l.child != nil {
		l.child.Paint(pc.WithOrigin(pc.OriginX+dx, pc.OriginY+dy))
	}
	l.clearPaintDirty()
}

// HitTest implements RenderObject: inverse of the last-painted shift.
func (l *RenderScrollLink) HitTest(p Point) RenderObject {
	if l.child == nil {
		return nil
	}
	local := Point{X: p.X - l.lastDX, Y: p.Y - l.lastDY}
	if hit := l.child.HitTest(local); hit != nil {
		return hit
	}
	return nil
}

// Volatile implements Volatile: the painted offset follows ancestor scroll,
// so the node must live-paint instead of baking a stale picture.
func (l *RenderScrollLink) Volatile() bool { return true }

var _ Volatile = (*RenderScrollLink)(nil)