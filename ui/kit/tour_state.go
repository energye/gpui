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

// tour_state.go — Tour 声明式 Widget（Flutter W1-W7）。open 时全屏打洞遮罩 +
// 引导卡片；Build 注册 tour 浮层计数（K4）。

// Tour builds one antd Tour（声明式入口）.
func Tour(props TourProps) Widget { return tourWidget{props: props} }

type tourWidget struct{ props TourProps }

func (w tourWidget) CreateState() State { return &tourState{props: w.props} }

type tourState struct {
	StateBase
	props TourProps
	inst  *TourInstance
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

func (s *tourState) Dispose() { s.inst = nil }
