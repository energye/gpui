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

// modal_state.go — Modal 声明式 Widget（Flutter W1-W7）。open 时全屏叠遮罩+面板；
// Build 注册 modal 浮层计数（K4）。

import (
)

// Modal builds one antd Modal（声明式入口）.
func Modal(props ModalProps) Widget { return modalWidget{props: props} }

type modalWidget struct{ props ModalProps }

func (w modalWidget) CreateState() State { return &modalState{props: w.props} }

type modalState struct {
	StateBase
	props ModalProps
	inst  *ModalInstance
}

func (s *modalState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(modalWidget); ok {
		s.props = w.props
	}
}

func (s *modalState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildModal(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("modal", n)
	}
	if !s.inst.IsOpen() {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *modalState) Dispose() { s.inst = nil }
