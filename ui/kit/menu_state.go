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

// menu_state.go — Menu 声明式 Widget（Flutter W1-W7）。

// Menu builds one antd Menu（声明式入口）.
func Menu(props MenuProps) Widget { return menuWidget{props: props} }

type menuWidget struct{ props MenuProps }

func (w menuWidget) CreateState() State { return &menuState{props: w.props} }

type menuState struct {
	StateBase
	props MenuProps
	inst  *MenuInstance
}

func (s *menuState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(menuWidget); ok {
		s.props = w.props
	}
}

func (s *menuState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildMenu(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *menuState) Dispose() { s.inst = nil }
