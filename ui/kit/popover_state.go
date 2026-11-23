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

// popover_state.go — Popover 声明式 Widget（Flutter W1-W7）。open 时叠气泡；
// Build 时向窗口注册 popup 浮层计数（K4 采集）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Popover builds one antd Popover（声明式入口）.
func Popover(props PopoverProps) Widget { return popoverWidget{props: props} }

type popoverWidget struct{ props PopoverProps }

func (w popoverWidget) CreateState() State { return &popoverState{props: w.props} }

type popoverState struct {
	StateBase
	props PopoverProps
	inst  *PopoverInstance
}

func (s *popoverState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(popoverWidget); ok {
		s.props = w.props
	}
}

func (s *popoverState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildPopover(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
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
		if !s.props.OpenSet && s.props.Trigger != "manual" {
			return Interactive(child, s.toggle, false, s.props.TrackID)
		}
		return child
	}
	return popoverOverlayWidget{child: child, bubble: renderObjectWidget{ro: s.inst.Outer()}, inst: s.inst}
}

func (s *popoverState) toggle() {
	if s.inst == nil {
		return
	}
	s.inst.SetOpen(!s.inst.IsOpen())
	s.SetState(func() {})
}

func (s *popoverState) Dispose() { s.inst = nil }

// popoverOverlayWidget stacks the trigger + bubble.
type popoverOverlayWidget struct {
	child  Widget
	bubble Widget
	inst   *PopoverInstance
}

func (w popoverOverlayWidget) childWidgets() []Widget { return []Widget{w.child, w.bubble} }

func (w popoverOverlayWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	box := rendering.NewAbsoluteBox(0, 0)
	if len(children) > 0 && children[0] != nil {
		box.Place(children[0], 0, 0)
	}
	if len(children) > 1 && children[1] != nil {
		bw, _ := w.inst.BubbleSize()
		_, by := w.inst.BubbleOffset(bw, 0)
		box.Place(children[1], 0, by)
	}
	return box
}
