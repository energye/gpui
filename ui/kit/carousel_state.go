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

// carousel_state.go — Carousel 声明式 Widget（Flutter W1-W7）。

// Carousel builds one antd Carousel（声明式入口）.
func Carousel(props CarouselProps) Widget { return carouselWidget{props: props} }

type carouselWidget struct{ props CarouselProps }

func (w carouselWidget) CreateState() State { return &carouselState{props: w.props} }

type carouselState struct {
	StateBase
	props CarouselProps
	inst  *CarouselInstance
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
	if len(s.props.Panels) == 0 {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *carouselState) Dispose() { s.inst = nil }
