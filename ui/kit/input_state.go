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

// input_state.go — Input 声明式 Widget（Flutter W1-W7）。编辑内核走
// textinput.Box；焦点节点在 Build 时注册到窗口 FocusManager，Dispose 注销。

import (
	"github.com/energye/gpui/ui/focus"
)

// Input builds one antd Input（声明式入口）.
func Input(props InputProps) Widget { return inputWidget{props: props} }

type inputWidget struct{ props InputProps }

func (w inputWidget) CreateState() State { return &inputState{props: w.props} }

type inputState struct {
	StateBase
	props    InputProps
	inst     *InputInstance
	registered bool
}

func (s *inputState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputWidget); ok {
		s.props = w.props
	}
}

func (s *inputState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildInput(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	// 焦点节点注册（首建一次；重投递不重复）。
	if !s.registered {
		if fm := ctx.Window(); fm != nil {
			if mgr := fm.FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Register(n)
					s.registered = true
				}
			}
		}
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *inputState) Dispose() {
	if s.inst != nil && s.registered {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Unregister(n)
				}
			}
		}
	}
	s.registered = false
	s.inst = nil
}
