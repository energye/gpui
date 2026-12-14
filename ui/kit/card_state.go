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

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Card builds one antd Card（render 实例模式，摆位与官方几何见 card_render.go）.
func Card(props CardProps) Widget { return cardWidget{props: props} }

type cardWidget struct{ props CardProps }

func (w cardWidget) CreateState() State { return &cardState{props: w.props} }

type cardState struct {
	StateBase
	props    CardProps
	inst     *CardInstance
	bodyTree *elementTree
}

func (s *cardState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(cardWidget); ok {
		s.props = w.props
	}
}

func (s *cardState) Build(ctx BuildContext) Widget {
	p := s.props
	bodyWidget := p.Body
	if p.Loading {
		bodyWidget = Skeleton(SkeletonProps{
			Loading: true, Active: true,
			Title: false, TitleSet: true,
			Paragraph: true, ParagraphSet: true,
			ParagraphRows: 4, ParagraphRowsSet: true,
		})
	}
	if bodyWidget != nil {
		if s.bodyTree == nil {
			s.bodyTree = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), bodyWidget)
		} else {
			s.bodyTree.SetCtx(ctx.ScopeCtx())
			s.bodyTree.SetRoot(bodyWidget)
		}
		ro := s.bodyTree.RenderObject()
		if ro != nil {
			bodyW := 300.0
			if p.W > 0 {
				bodyW = p.W - 2*ResolveCard(ctx.Theme(), p).BodyPadding
			}
			sz := ro.Layout(rendering.Constraints{MinWidth: bodyW, MaxWidth: bodyW, MinHeight: 0, MaxHeight: 600})
			p.bodyW, p.bodyH = bodyW, sz.Height
		}
	} else if s.bodyTree != nil {
		s.bodyTree.Unmount()
		s.bodyTree = nil
	}
	if s.inst == nil || s.inst.props.Hoverable != p.Hoverable {
		// hoverable 决定根 region 存在性：开关变化重建实例；其余更新走油漆面。
		s.inst = BuildCard(ctx.ScopeCtx(), p, ctx.Face())
	} else {
		s.inst.updateProps(p)
	}
	if s.bodyTree == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	ro := s.bodyTree.RenderObject()
	if ro == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	rc := s.inst.BodyRect()
	sz := ro.Layout(rendering.Constraints{MinWidth: rc.Max.X - rc.Min.X, MaxWidth: rc.Max.X - rc.Min.X, MinHeight: 0, MaxHeight: 600})
	return renderObjectWidget{ro: prim.NewStackBox([]rendering.StackItem{
		{Child: s.inst.Outer()},
		{Child: ro, Positioned: true, X: rc.Min.X, Y: rc.Min.Y, Width: rc.Max.X - rc.Min.X, Height: sz.Height},
	})}
}

func (s *cardState) Dispose() {
	if s.bodyTree != nil {
		s.bodyTree.Unmount()
		s.bodyTree = nil
	}
	s.inst = nil
}

// cardHoverWidget wraps a widget-built card subtree with a hover region
// driving shadow state（CardGrid widget 版专用；Card 本体走 render 实例）.
type cardHoverWidget struct {
	child   Widget
	onHover func(bool)
}

func (w cardHoverWidget) childWidget() Widget { return w.child }

func (w cardHoverWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	r := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: "card"}, child)
	r.OnStateChange = func() {
		w.onHover(r.States().Has(scope.StateHover))
	}
	return r
}

// CardGrid builds Card.Grid（33.33% 网格单元；widget 版已绿，无 flex 行溢出问题）.
func CardGrid(props CardGridProps) Widget { return cardGridWidget{props: props} }

type cardGridWidget struct{ props CardGridProps }

func (w cardGridWidget) CreateState() State { return &cardGridState{props: w.props} }

type cardGridState struct {
	StateBase
	props CardGridProps
	hover bool
}

func (s *cardGridState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(cardGridWidget); ok {
		s.props = w.props
	}
}

func (s *cardGridState) Build(ctx BuildContext) Widget {
	p := s.props
	seed := ctx.Theme()
	r := ResolveCardGrid(seed, p)
	spec := PrimDecorSpec{
		Bg: seed.ColorBgContainer, Border: r.BorderColor, BorderWidth: r.BorderWidth,
	}
	if r.Hoverable && s.hover {
		// 官方多层 cardShadow ≈ 主层（0 1px 2px -2px rgba(0,0,0,0.16)，DIFF-007）。
		spec.ShadowColor = theme.RGBA(0, 0, 0, 0.16)
		spec.ShadowDY = 1
	}
	grid := DecoratedBox(spec, Padding(EdgeInsetsAll(r.Padding),
		Text(p.Children, TextSize(seed.FontSize), TextColor(seed.ColorText))))
	if r.Hoverable {
		return cardHoverWidget{child: grid, onHover: func(h bool) {
			if s.hover != h {
				s.hover = h
				s.SetState(func() {})
			}
		}}
	}
	return grid
}
