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

// popconfirm_state.go — Popconfirm 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Popconfirm builds one antd Popconfirm（声明式入口）.
func Popconfirm(props PopconfirmProps) Widget { return popconfirmWidget{props: props} }

type popconfirmWidget struct{ props PopconfirmProps }

func (w popconfirmWidget) CreateState() State { return &popconfirmState{props: w.props} }

type popconfirmState struct {
	StateBase
	props PopconfirmProps
	inst  *PopconfirmInstance
}

func (s *popconfirmState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(popconfirmWidget); ok {
		s.props = w.props
	}
}

func (s *popconfirmState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildPopconfirm(ctx.ScopeCtx(), s.props)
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
		if !s.props.OpenSet && !s.props.Disabled && s.props.Trigger != "manual" {
			return Interactive(child, s.toggle, false, s.props.TrackID)
		}
		return child
	}
	return popconfirmOverlayWidget{child: child, bubble: renderObjectWidget{ro: s.inst.Outer()}, inst: s.inst}
}

func (s *popconfirmState) toggle() {
	if s.inst == nil {
		return
	}
	s.inst.SetOpen(!s.inst.IsOpen())
	s.SetState(func() {})
}

func (s *popconfirmState) Dispose() { s.inst = nil }

// popconfirmOverlayWidget stacks the trigger + bubble.
type popconfirmOverlayWidget struct {
	child  Widget
	bubble Widget
	inst   *PopconfirmInstance
}

func (w popconfirmOverlayWidget) childWidgets() []Widget { return []Widget{w.child, w.bubble} }

func (w popconfirmOverlayWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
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
