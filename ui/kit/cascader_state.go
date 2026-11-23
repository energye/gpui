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

// cascader_state.go — Cascader 声明式 Widget（Flutter W1-W7）。

// Cascader builds one antd Cascader（声明式入口）.
func Cascader(props CascaderProps) Widget { return cascaderWidget{props: props} }

type cascaderWidget struct{ props CascaderProps }

func (w cascaderWidget) CreateState() State { return &cascaderState{props: w.props} }

type cascaderState struct {
	StateBase
	props CascaderProps
	inst  *CascaderInstance
}

func (s *cascaderState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(cascaderWidget); ok {
		s.props = w.props
	}
}

func (s *cascaderState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildCascader(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("cascader", n)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *cascaderState) Dispose() { s.inst = nil }
