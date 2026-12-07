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

// collapse_state.go — Collapse 声明式 Widget（Flutter W1-W7）。

// Collapse builds one antd Collapse（声明式入口）.
func Collapse(props CollapseProps) Widget { return collapseWidget{props: props} }

type collapseWidget struct{ props CollapseProps }

func (w collapseWidget) CreateState() State { return &collapseState{props: w.props} }

type collapseState struct {
	StateBase
	props  CollapseProps
	inst   *CollapseInstance
	ticker *kitMotionTicker
}

func (s *collapseState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(collapseWidget); ok {
		s.props = w.props
	}
}

func (s *collapseState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildCollapse(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() {
		syncKitMotionTicker(ctx, &s.ticker, true, s.advanceMotion)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.motionRunning(), s.advanceMotion)
	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

// advanceMotion steps the body/arrow transition and re-layouts the face.
func (s *collapseState) advanceMotion(dt float64) bool {
	active := s.inst.advanceMotion(dt)
	s.SetState(func() {})
	return active
}

func (s *collapseState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
