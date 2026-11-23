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

// segmented_state.go — Segmented 声明式 Widget（Flutter W1-W7：Widget 不可变
// 配置 + CreateState + Build 纯函数）。实例产单 paint 面，切换选中零重建。

// Segmented builds one antd Segmented（声明式入口）.
func Segmented(props SegmentedProps) Widget { return segmentedWidget{props: props} }

type segmentedWidget struct{ props SegmentedProps }

func (w segmentedWidget) CreateState() State { return &segmentedState{props: w.props} }

type segmentedState struct {
	StateBase
	props SegmentedProps
	inst  *SegmentedInstance
}

func (s *segmentedState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(segmentedWidget); ok {
		s.props = w.props
	}
}

func (s *segmentedState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSegmented(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *segmentedState) Dispose() { s.inst = nil }
