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

// 实现模式：INSTANCE（State 持 *TourInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// tour_state.go — Tour。open 时全屏打洞遮罩 +
// 引导卡片；Build 注册 tour 浮层计数（K4）。

// Tour builds one antd Tour.
func Tour(props TourProps) Widget { return tourWidget{props: props} }

type tourWidget struct{ props TourProps }

func (w tourWidget) CreateState() State { return &tourState{props: w.props} }

type tourState struct {
	StateBase
	props  TourProps
	inst   *TourInstance
	ticker *kitMotionTicker
}

func (s *tourState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tourWidget); ok {
		s.props = w.props
	}
}

func (s *tourState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTour(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() {
		syncKitMotionTicker(ctx, &s.ticker, true, s.inst.advanceMotion)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.motionRunning(), s.inst.advanceMotion)
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("tour", n)
	}
	if !s.inst.IsOpen() {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *tourState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
