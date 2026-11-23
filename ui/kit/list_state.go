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

// list_state.go — List 声明式 Widget（Flutter W1-W7）。

// List builds one antd List（声明式入口）.
func List(props ListProps) Widget { return listWidget{props: props} }

type listWidget struct{ props ListProps }

func (w listWidget) CreateState() State { return &listState{props: w.props} }

type listState struct {
	StateBase
	props ListProps
	inst  *ListInstance
}

func (s *listState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(listWidget); ok {
		s.props = w.props
	}
}

func (s *listState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildList(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *listState) Dispose() { s.inst = nil }
