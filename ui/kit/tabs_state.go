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

// tabs_state.go — Tabs 声明式 Widget（Flutter W1-W7）。

// Tabs builds one antd Tabs（声明式入口）.
func Tabs(props TabsProps) Widget { return tabsWidget{props: props} }

type tabsWidget struct{ props TabsProps }

func (w tabsWidget) CreateState() State { return &tabsState{props: w.props} }

type tabsState struct {
	StateBase
	props  TabsProps
	inst   *TabsInstance
	ticker *kitMotionTicker
}

func (s *tabsState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tabsWidget); ok {
		s.props = w.props
	}
}

func (s *tabsState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTabs(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() {
		syncKitMotionTicker(ctx, &s.ticker, true, s.advanceMotion)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.swechRunning(), s.advanceMotion)
	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *tabsState) advanceMotion(dt float64) bool {
	return s.inst.advanceSwech(dt)
}

func (s *tabsState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
