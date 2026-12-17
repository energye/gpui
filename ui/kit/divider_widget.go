//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// dividerWidget adapts the component Build to the Widget tree.
type dividerWidget struct{ props DividerProps }

// Divider builds an antd Divider as a Widget.
func Divider(props DividerProps) Widget { return dividerWidget{props: props} }

func (w dividerWidget) CreateState() State { return &dividerState{props: w.props} }

type dividerState struct {
	StateBase
	props DividerProps
}

func (s *dividerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(dividerWidget); ok {
		s.props = w.props
	}
}

func (s *dividerState) Build(ctx BuildContext) Widget {
	p := s.props
	if p.Face == nil {
		p.Face = ctx.Face()
	}
	res := ResolveDivider(ctx.Theme(), p)
	if p.ChildrenWidget != nil && res.Orientation == DividerHorizontal && res.Title == "" {
		return dividerRichWidget{res: res, child: p.ChildrenWidget}
	}
	return renderObjectWidget{ro: BuildDividerNode(ctx.ScopeCtx(), p)}
}

// dividerRichWidget lays out a custom children Widget between the two rails
// （官方 children ReactNode 的桌面等价；几何复用 buildDividerWithText 的
// title padding / rail flex）。
type dividerRichWidget struct {
	res   DividerResolved
	child Widget
}

func (w dividerRichWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w dividerRichWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 {
		return prim.NewSizedBox(0, w.res.LineWidth, nil)
	}
	content := prim.NewPaddingBox(prim.EdgeInsets{
		Left: w.res.TitlePadLeft + w.res.TitleMarginLeft, Right: w.res.TitlePadRight + w.res.TitleMarginRight,
	}, children[0])
	start := buildDividerRail(w.res, w.res.RailStartFlex)
	end := buildDividerRail(w.res, w.res.RailEndFlex)
	flex := prim.NewFlexBoxItems(true, 0, prim.CrossCenter, ctx.Dir(), []prim.FlexItem{
		{Child: start, Flex: w.res.RailStartFlex, Tight: true},
		{Child: content},
		{Child: end, Flex: w.res.RailEndFlex, Tight: true},
	})
	return prim.NewPaddingBox(prim.EdgeInsets{Top: w.res.MarginBlock, Bottom: w.res.MarginBlock}, flex)
}
