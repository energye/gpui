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

// tree_select_state.go — TreeSelect 声明式 Widget（Flutter W1-W7）。

// TreeSelect builds one antd TreeSelect（声明式入口）.
func TreeSelect(props TreeSelectProps) Widget { return treeSelectWidget{props: props} }

type treeSelectWidget struct{ props TreeSelectProps }

func (w treeSelectWidget) CreateState() State { return &treeSelectState{props: w.props} }

type treeSelectState struct {
	StateBase
	props TreeSelectProps
	inst  *TreeSelectInstance
}

func (s *treeSelectState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(treeSelectWidget); ok {
		s.props = w.props
	}
}

func (s *treeSelectState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTreeSelect(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("tree-select", n)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *treeSelectState) Dispose() { s.inst = nil }
