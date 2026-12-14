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
	props        RateProps
	inst         *RateInstance
	node         *focus.FocusNode
	autoFocused  bool
	motionTicker *kitMotionTicker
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
	s.inst.onMotionStart = func() { s.syncMotionTicker(ctx) }
	s.syncMotionTicker(ctx)
	s.registerFocus(ctx)
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncMotionTicker starts/stops the star hover-scale ticker.
func (s *rateState) syncMotionTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.motionTicker, s.inst != nil && s.inst.motionRunning() && ctx.ScopeCtx().Motion.MotionEnabled() && !ctx.ScopeCtx().Motion.ReducedMotion, s.inst.advanceMotion)
}

func (s *rateState) registerFocus(ctx BuildContext) {
	n, focused := syncFocusRegistration(ctx, s.inst.FocusNode(), s.node, s.props.AutoFocus, s.autoFocused)
	s.node, s.autoFocused = n, focused
	bindRateFocus(n, s.props)
}

// bindRateFocus wires the official onFocus/onBlur callbacks.
func bindRateFocus(n *focus.FocusNode, p RateProps) {
	if n == nil {
		return
	}
	n.OnFocusChange = func(focused bool) {
		if focused {
			if p.OnFocus != nil {
				p.OnFocus()
			}
		} else if p.OnBlur != nil {
			p.OnBlur()
		}
	}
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
	if s.motionTicker != nil {
		removeStateTicker(s.Context(), s.motionTicker)
		s.motionTicker = nil
	}
	if s.inst != nil {
		s.inst.ClearPopup()
	}
	s.inst = nil
}
