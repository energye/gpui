//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// tooltip_state.go — Tooltip 声明式 Widget（Flutter W1-W7）。open 时在触发
// 内容上按 placement 叠气泡；Build 时向窗口注册 popup 浮层计数（K4 采集）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Tooltip builds one antd Tooltip（声明式入口）.
func Tooltip(props TooltipProps) Widget { return tooltipWidget{props: props} }

type tooltipWidget struct{ props TooltipProps }

func (w tooltipWidget) CreateState() State { return &tooltipState{props: w.props} }

type tooltipState struct {
	StateBase
	props      TooltipProps
	inst       *TooltipInstance
	registered bool
}

func (s *tooltipState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tooltipWidget); ok {
		s.props = w.props
	}
}

func (s *tooltipState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTooltip(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	// K4：open 时注册 popup 浮层计数，关闭时清零。
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("popup", n)
	}

	child := s.props.Child
	if child == nil {
		child = SizedBox(0, 0, nil)
	}
	if !s.inst.IsOpen() {
		// 收起时触发区仍可点击/hover 展开（Interactive 包 child）。
		if !s.props.OpenSet && s.props.Trigger != "manual" {
			return Interactive(child, s.toggle, false, s.props.TrackID)
		}
		return child
	}
	// 触发内容 + 气泡叠层：用 Stack 包裹，气泡绝对定位在触发区上方/下方。
	return tooltipOverlayWidget{
		child:  child,
		bubble: renderObjectWidget{ro: s.inst.Outer()},
		inst:   s.inst,
	}
}

func (s *tooltipState) Dispose() { s.inst = nil }

// toggle flips the bubble and rebuilds so the overlay layer re-stacks.
func (s *tooltipState) toggle() {
	if s.inst == nil {
		return
	}
	s.inst.SetOpen(!s.inst.IsOpen())
	s.SetState(func() {})
}

// tooltipOverlayWidget stacks the trigger + bubble with absolute placement.
type tooltipOverlayWidget struct {
	child  Widget
	bubble Widget
	inst   *TooltipInstance
}

func (w tooltipOverlayWidget) childWidgets() []Widget { return []Widget{w.child, w.bubble} }

func (w tooltipOverlayWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	// 触发内容布局后取尺寸，气泡按 placement 偏移叠放。
	box := rendering.NewAbsoluteBox(0, 0)
	if len(children) > 0 && children[0] != nil {
		box.Place(children[0], 0, 0)
	}
	if len(children) > 1 && children[1] != nil {
		bw, _ := w.inst.BubbleSize()
		// 触发宽未知时按气泡宽近似（气泡居中对齐触发区）。
		_, by := w.inst.BubbleOffset(bw, 0)
		bx := 0.0
		if tw, _ := w.inst.BubbleOffset(bw, 0); tw != 0 {
			bx = 0
		}
		box.Place(children[1], bx, by)
	}
	return box
}
