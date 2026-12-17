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

// 实现模式：INSTANCE（State 持 *SkeletonInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// Skeleton builds one antd Skeleton.
func Skeleton(props SkeletonProps) Widget { return skeletonWidget{props: props} }

type skeletonWidget struct{ props SkeletonProps }

func (w skeletonWidget) CreateState() State { return &skeletonState{props: w.props} }

type skeletonState struct {
	StateBase
	props  SkeletonProps
	inst   *SkeletonInstance
	ticker *kitMotionTicker
}

func (s *skeletonState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(skeletonWidget); ok {
		s.props = w.props
	}
}

func (s *skeletonState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSkeleton(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.motionRunning() && (s.props.Loading || s.props.Children == nil), s.inst.advanceMotion)
	// loading=false 且有 children：直出内容面。
	if !s.props.Loading && s.props.Children != nil {
		return s.props.Children
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *skeletonState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
