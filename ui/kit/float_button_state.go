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

// 实现模式：INSTANCE（State 持 *FloatButtonInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// float_button_state.go — FloatButton。

// FloatButton builds one antd FloatButton.
func FloatButton(props FloatButtonProps) Widget {
	base := Widget(floatButtonWidget{props: props})
	if props.Tooltip != "" {
		// 官方 tooltip：悬停气泡，复用 Tooltip 组件（F4 出流）。
		return Tooltip(TooltipProps{Title: props.Tooltip, Child: base})
	}
	return base
}

type floatButtonWidget struct{ props FloatButtonProps }

func (w floatButtonWidget) CreateState() State { return &floatButtonState{props: w.props} }

type floatButtonState struct {
	StateBase
	props FloatButtonProps
	inst  *FloatButtonInstance
}

func (s *floatButtonState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(floatButtonWidget); ok {
		s.props = w.props
	}
}

func (s *floatButtonState) Build(ctx BuildContext) Widget {
	p := s.props
	if ctx.Disabled() {
		p.Disabled = true
	}
	if s.inst == nil {
		s.inst = BuildFloatButton(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *floatButtonState) Dispose() { s.inst = nil }
