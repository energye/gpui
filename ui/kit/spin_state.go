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

// spin_state.go — Spin 声明式 Widget（Flutter W1-W7）。

// Spin builds one antd Spin（声明式入口）.
func Spin(props SpinProps) Widget { return spinWidget{props: props} }

type spinWidget struct{ props SpinProps }

func (w spinWidget) CreateState() State { return &spinState{props: w.props} }

type spinState struct {
	StateBase
	props SpinProps
	inst  *SpinInstance
}

func (s *spinState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(spinWidget); ok {
		s.props = w.props
	}
}

func (s *spinState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSpin(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if !s.inst.IsSpinning() {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *spinState) Dispose() { s.inst = nil }
