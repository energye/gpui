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

// Slider builds one antd Slider（render 实例模式）.
func Slider(props SliderProps) Widget { return sliderWidget{props: props} }

type sliderWidget struct{ props SliderProps }

func (w sliderWidget) CreateState() State { return &sliderState{props: w.props} }

type sliderState struct {
	StateBase
	props        SliderProps
	inst         *SliderInstance
	node         *focus.FocusNode
	autoFocused  bool
	retryPending bool
}

func (s *sliderState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(sliderWidget); ok {
		s.props = w.props
	}
}

func (s *sliderState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSlider(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.registerFocus(ctx)
	// tooltip 值气泡：窗口 popup 注册（与 Tooltip 同机制）。首帧 build 时 track
	// 尚未布局（AbsRenderRect=0），lockOpen/defaultOpen 需在首帧布局后 Post 一次
	// 再登记；hover/focus/drag 在事件期（已布局）由实例直接同步。
	if w := ctx.Window(); w != nil {
		s.inst.onChanged = func() { s.SetState(func() {}) }
		s.inst.SetWindow(w)
		if s.inst.tipShouldShow() && !s.inst.tipAnchored && !s.retryPending {
			s.retryPending = true
			w.Post(func() {
				s.retryPending = false
				s.inst.syncTooltipNow()
			})
		}
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *sliderState) registerFocus(ctx BuildContext) {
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

func (s *sliderState) Dispose() {
	if s.inst != nil {
		s.inst.ClearPopup()
	}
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
