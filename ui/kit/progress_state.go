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

// 实现模式：INSTANCE（State 持 *ProgressInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// progress_state.go — Progress。

// Progress builds one antd Progress.
func Progress(props ProgressProps) Widget { return progressWidget{props: props} }

type progressWidget struct{ props ProgressProps }

func (w progressWidget) CreateState() State { return &progressState{props: w.props} }

type progressState struct {
	StateBase
	props  ProgressProps
	inst   *ProgressInstance
	ticker *kitMotionTicker
}

func (s *progressState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(progressWidget); ok {
		s.props = w.props
	}
}

func (s *progressState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildProgress(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.motionRunning(), s.inst.advanceMotion)
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *progressState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
