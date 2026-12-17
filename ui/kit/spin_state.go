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

// 实现模式：INSTANCE（State 持 *SpinInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// spin_state.go — Spin。

// Spin builds one antd Spin.
func Spin(props SpinProps) Widget { return spinWidget{props: props} }

type spinWidget struct{ props SpinProps }

func (w spinWidget) CreateState() State { return &spinState{props: w.props} }

type spinState struct {
	StateBase
	props  SpinProps
	inst   *SpinInstance
	ticker *kitMotionTicker
}

func (s *spinState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(spinWidget); ok {
		s.props = w.props
	}
}

func (s *spinState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSpin(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
		s.inst.SyncPopup()
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.motionRunning(), s.inst.advanceMotion)
	spinning := s.inst.IsSpinning()
	child := spinChildrenWidget(s.props.Children)
	if !spinning {
		if child != nil {
			return child
		}
		return SizedBox(0, 0, nil)
	}
	if s.props.Fullscreen && ctx.Window() != nil {
		// 全屏态由 PopupHost 出流；页内不占位。
		return SizedBox(0, 0, nil)
	}
	var indicator Widget = renderObjectWidget{ro: s.inst.Outer()}
	if s.props.Indicator != nil {
		indicator = s.props.Indicator
	}
	if child == nil && s.props.Indicator == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	// 包裹内容/自定义 indicator：都走同一 Stack 居中槽；Spin 实例的
	// face 仍作为 indicator 的默认实现。
	layers := []Widget{Center(indicator)}
	if child != nil {
		layers = append([]Widget{Center(child)}, layers...)
	}
	return Stack(layers...)
}

func spinChildrenWidget(children []Widget) Widget {
	if len(children) == 0 {
		return nil
	}
	return ColumnSpacing(0, children...)
}

func (s *spinState) Dispose() {
	if s.inst != nil && s.inst.popups != nil {
		s.inst.popups.Clear(s.inst.popupID)
	}
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
