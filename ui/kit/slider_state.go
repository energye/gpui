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

// Slider builds one antd Slider（render 实例模式）.
func Slider(props SliderProps) Widget { return sliderWidget{props: props} }

type sliderWidget struct{ props SliderProps }

func (w sliderWidget) CreateState() State { return &sliderState{props: w.props} }

type sliderState struct {
	StateBase
	props SliderProps
	inst  *SliderInstance
}

func (s *sliderState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(sliderWidget); ok {
		s.props = w.props
	}
}

func (s *sliderState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSlider(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *sliderState) Dispose() { s.inst = nil }
