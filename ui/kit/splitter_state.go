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

// splitter_state.go — Splitter 声明式 Widget（Flutter W1-W7）。

// Splitter builds one antd Splitter（声明式入口）.
func Splitter(props SplitterProps) Widget { return splitterWidget{props: props} }

type splitterWidget struct{ props SplitterProps }

func (w splitterWidget) CreateState() State { return &splitterState{props: w.props} }

type splitterState struct {
	StateBase
	props SplitterProps
	inst  *SplitterInstance
}

func (s *splitterState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(splitterWidget); ok {
		s.props = w.props
	}
}

func (s *splitterState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSplitter(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if len(s.props.Panels) == 0 {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *splitterState) Dispose() { s.inst = nil }
