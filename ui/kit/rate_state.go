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

// Rate builds one antd Rate（render 实例模式）.
func Rate(props RateProps) Widget { return rateWidget{props: props} }

type rateWidget struct{ props RateProps }

func (w rateWidget) CreateState() State { return &rateState{props: w.props} }

type rateState struct {
	StateBase
	props RateProps
	inst  *RateInstance
}

func (s *rateState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(rateWidget); ok {
		s.props = w.props
	}
}

func (s *rateState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildRate(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *rateState) Dispose() { s.inst = nil }
