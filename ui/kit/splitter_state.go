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

// splitter_state.go — Splitter 声明式 Widget（Flutter W1-W7）。

import "github.com/energye/gpui/ui/rendering"

// Splitter builds one antd Splitter（面板内容按 Panels 顺序对应 children）.
func Splitter(props SplitterProps, children ...Widget) Widget {
	return splitterWidget{props: props, children: children}
}

type splitterWidget struct {
	props    SplitterProps
	children []Widget
}

func (w splitterWidget) CreateState() State {
	return &splitterState{props: w.props, children: w.children}
}

type splitterState struct {
	StateBase
	props    SplitterProps
	children []Widget
	inst     *SplitterInstance
}

func (s *splitterState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(splitterWidget); ok {
		s.props = w.props
		s.children = w.children
	}
}

func (s *splitterState) Build(ctx BuildContext) Widget {
	if len(s.props.Panels) == 0 {
		return SizedBox(0, 0, nil)
	}
	return splitterBodyWidget{st: s, props: s.props, children: s.children}
}

func (s *splitterState) Dispose() { s.inst = nil }

// splitterBodyWidget hosts panel content through SplitterInstance; drag
// updates request a rebuild so panel content re-lays with new extents.
type splitterBodyWidget struct {
	st       *splitterState
	props    SplitterProps
	children []Widget
}

func (w splitterBodyWidget) childWidgets() []Widget { return w.children }

func (w splitterBodyWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if w.st.inst == nil {
		w.st.inst = BuildSplitter(ctx.ScopeCtx(), w.props, children...)
	} else {
		w.st.inst.Update(ctx.ScopeCtx(), w.props, children)
	}
	return w.st.inst.Outer()
}
