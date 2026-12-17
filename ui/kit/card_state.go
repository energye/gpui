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

// 实现模式（按组件）：Card=INSTANCE；CardGrid=STATE-COMPOSE。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// Card builds one antd Card（摆位与官方几何见 card_render.go）.
// 模式：INSTANCE（State 持 *Instance，Build 返回 renderObjectWidget{ro: inst.Outer()}）.
func Card(props CardProps) Widget { return cardWidget{props: props} }

type cardWidget struct{ props CardProps }

func (w cardWidget) CreateState() State { return &cardState{props: w.props} }

type cardState struct {
	StateBase
	props    CardProps
	inst     *CardInstance
	bodyTree *elementTree
	tabsTree *elementTree
}

func (s *cardState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(cardWidget); ok {
		s.props = w.props
	}
}

func (s *cardState) Build(ctx BuildContext) Widget {
	p := s.props
	if len(p.TabList) > 0 {
		tp := DefaultTabsProps()
		if p.TabProps != nil {
			tp = *p.TabProps
		}
		tp.Items = make([]TabItem, 0, len(p.TabList))
		for _, it := range p.TabList {
			tp.Items = append(tp.Items, TabItem{Key: it.Key, Label: it.Tab, Disabled: it.Disabled})
		}
		if tp.Size == "" || p.TabProps == nil {
			if p.Size == "small" {
				tp.Size = "small"
			} else {
				tp.Size = "large"
			}
		}
		if p.W > 0 {
			tp.Width = p.W
		} else if tp.Width <= 0 {
			tp.Width = 300
		}
		tp.barOnly = true
		if p.TabBarExtraContent != nil {
			tp.TabBarExtra = &TabsBarExtra{Right: p.TabBarExtraContent}
		}
		if p.ActiveTabKeySet {
			tp.ActiveKey, tp.ActiveKeySet = p.ActiveTabKey, true
		} else {
			tp.ActiveKeySet = false
			tp.DefaultActiveKey = p.DefaultActiveTabKey
		}
		tp.OnChange = func(key string) {
			if p.OnTabChange != nil {
				p.OnTabChange(key)
			}
		}
		if tp.TrackID == "" && p.TrackID != "" {
			tp.TrackID = p.TrackID + ".head-tabs"
		}
		tabsWidget := Tabs(tp)
		if s.tabsTree == nil {
			s.tabsTree = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), tabsWidget)
		} else {
			s.tabsTree.SetCtx(ctx.ScopeCtx())
			s.tabsTree.SetRoot(tabsWidget)
		}
		if ro := s.tabsTree.RenderObject(); ro != nil {
			sz := ro.Layout(rendering.Constraints{MinWidth: p.W, MaxWidth: p.W, MinHeight: 0, MaxHeight: 200})
			p.headTabsW, p.headTabsH = sz.Width, sz.Height
		}
	} else if s.tabsTree != nil {
		s.tabsTree.Unmount()
		s.tabsTree = nil
	}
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
	if s.bodyTree == nil && s.tabsTree == nil {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	items := []rendering.StackItem{{Child: s.inst.Outer()}}
	if s.bodyTree != nil {
		if ro := s.bodyTree.RenderObject(); ro != nil {
			rc := s.inst.BodyRect()
			sz := ro.Layout(rendering.Constraints{MinWidth: rc.Max.X - rc.Min.X, MaxWidth: rc.Max.X - rc.Min.X, MinHeight: 0, MaxHeight: 600})
			items = append(items, rendering.StackItem{Child: ro, Positioned: true, X: rc.Min.X, Y: rc.Min.Y, Width: rc.Max.X - rc.Min.X, Height: sz.Height})
		}
	}
	if s.tabsTree != nil {
		if ro := s.tabsTree.RenderObject(); ro != nil {
			rc := s.inst.HeadTabsRect()
			sz := ro.Layout(rendering.Constraints{MinWidth: rc.Max.X - rc.Min.X, MaxWidth: rc.Max.X - rc.Min.X, MinHeight: 0, MaxHeight: 200})
			items = append(items, rendering.StackItem{Child: ro, Positioned: true, X: rc.Min.X, Y: rc.Min.Y, Width: rc.Max.X - rc.Min.X, Height: sz.Height})
		}
	}
	return renderObjectWidget{ro: prim.NewStackBox(items)}
}

func (s *cardState) Dispose() {
	if s.bodyTree != nil {
		s.bodyTree.Unmount()
		s.bodyTree = nil
	}
	if s.tabsTree != nil {
		s.tabsTree.Unmount()
		s.tabsTree = nil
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

// cardGridShadowWidget paints the official three-layer card shadow under the
// grid content (auto-sized to the child).
type cardGridShadowWidget struct{ child Widget }

func (w cardGridShadowWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w cardGridShadowWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	box := prim.NewCustomPaint(0, 0, func(pc *rendering.PaintContext, size rendering.Size) {
		for _, l := range cardShadowLayers {
			rendering.DrawBoxShadow(pc, 0, 0, size.Width, size.Height, 0, 0, l.offsetY, l.blur, l.spread, 0, 0, 0, l.alpha)
		}
	}, true, child)
	box.SetDebugName("card-grid-shadow")
	return box
}

// CardGrid builds Card.Grid（33.33% 网格单元；widget 版已绿，无 flex 行溢出问题）.
// 模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）.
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
	grid := DecoratedBox(spec, Padding(EdgeInsetsAll(r.Padding),
		RowSpacing(0, Text(p.Children, TextSize(seed.FontSize), TextColor(seed.ColorText)))))
	if r.Hoverable && s.hover {
		grid = cardGridShadowWidget{child: grid}
	}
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
