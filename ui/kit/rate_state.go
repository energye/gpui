//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

import "github.com/energye/gpui/ui/focus"

// Rate builds one antd Rate（render 实例模式）.
func Rate(props RateProps) Widget { return rateWidget{props: props} }

type rateWidget struct{ props RateProps }

func (w rateWidget) CreateState() State { return &rateState{props: w.props} }

type rateState struct {
	StateBase
	props       RateProps
	inst        *RateInstance
	node        *focus.FocusNode
	autoFocused bool
}

func (s *rateState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(rateWidget); ok {
		s.props = w.props
	}
}

func (s *rateState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildRate(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.registerFocus(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *rateState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if n == nil {
		return
	}
	w := ctx.Window()
	if w == nil {
		return
	}
	mgr := w.FocusManager()
	if mgr == nil {
		return
	}
	if n == s.node {
		if s.props.AutoFocus && !s.autoFocused {
			s.autoFocused = true
			n.RequestFocus()
		}
		return
	}
	hadFocus := s.node != nil && s.node.HasFocus()
	if s.node != nil {
		mgr.Unregister(s.node)
	}
	mgr.Register(n)
	if hadFocus || (s.props.AutoFocus && !s.autoFocused) {
		s.autoFocused = true
		n.RequestFocus()
	}
	s.node = n
}

func (s *rateState) Dispose() {
	if s.node != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.node)
			}
		}
	}
	s.node = nil
	s.inst = nil
}
