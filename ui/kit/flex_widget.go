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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// flex_widget.go — Flex 布局容器。children 走 FlexBox（justify/wrap
// 由引擎 ui/rendering/flex.go 提供）；gap 取 paddingXS/padding/paddingLG。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Flex lays out children with main-axis distribution and optional wrap.
func Flex(props FlexProps, children ...Widget) Widget {
	return flexLayoutWidget{props: props, children: children}
}

type flexLayoutWidget struct {
	props    FlexProps
	children []Widget
}

func (w flexLayoutWidget) childWidgets() []Widget { return w.children }

func (w flexLayoutWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	t := ctx.Theme()
	gap := ResolveFlexGap(w.props, t.PaddingXS, t.Padding, t.PaddingLG)
	horizontal := !FlexIsVertical(w.props)
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	f := prim.NewFlexBoxJustify(horizontal, gap, flexCrossAlign(w.props.Align), w.props.Justify, w.props.Wrap, ctx.Dir(), items)
	if w.props.Width > 0 {
		return prim.NewSizedBox(w.props.Width, 0, f)
	}
	return f
}

// flexCrossAlign maps a kit FlexAlign to the prim cross-align enum (shared by
// Flex/Grid/Space — single conversion, AGENTS 收敛纪律).
func flexCrossAlign(a FlexAlign) prim.CrossAlign {
	switch a {
	case FlexAlignCenter:
		return prim.CrossCenter
	case FlexAlignStretch:
		return prim.CrossStretch
	}
	return prim.CrossStart
}
