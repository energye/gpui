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

// 实现模式：INSTANCE（State 持 *CarouselInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// carousel_state.go — Carousel。

// Carousel builds one antd Carousel.
func Carousel(props CarouselProps) Widget { return carouselWidget{props: props} }

type carouselWidget struct{ props CarouselProps }

func (w carouselWidget) CreateState() State { return &carouselState{props: w.props} }

type carouselState struct {
	StateBase
	props  CarouselProps
	inst   *CarouselInstance
	ticker *kitMotionTicker
}

func (s *carouselState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(carouselWidget); ok {
		s.props = w.props
	}
}

func (s *carouselState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildCarousel(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() {
		syncKitMotionTicker(ctx, &s.ticker, true, s.advanceMotion)
	}
	syncKitMotionTicker(ctx, &s.ticker, s.inst.needsTicker(), s.advanceMotion)
	if len(s.props.Panels) == 0 {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *carouselState) advanceMotion(dt float64) bool {
	return s.inst.advanceMotion(dt)
}

func (s *carouselState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
