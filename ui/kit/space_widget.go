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

// space_widget.go — Space 间距容器。children 之间插入分隔符，走 Flex
// 布局（gap=small/middle/large，vertical/wrap/align 透传）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Space lays out children with preset gaps and optional separators.
func Space(props SpaceProps, children ...Widget) Widget {
	return spaceWidget{props: props, children: children}
}

type spaceWidget struct {
	props    SpaceProps
	children []Widget
}

// childWidgets interleaves the separator between children (2N-1 items).
func (w spaceWidget) childWidgets() []Widget {
	sep := w.props.Separator
	if sep == nil {
		sep = w.props.Split
	}
	if sep == nil || len(w.children) <= 1 {
		return w.children
	}
	out := make([]Widget, 0, len(w.children)*2-1)
	for i, ch := range w.children {
		if i > 0 {
			out = append(out, sep)
		}
		out = append(out, ch)
	}
	return out
}

func (w spaceWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	t := ctx.Theme()
	gap := ResolveSpaceGap(w.props, t.PaddingXS, t.Padding, t.PaddingLG)
	horizontal := !SpaceIsVertical(w.props)
	align := FlexAlignStart
	switch w.props.Align {
	case "center", "end":
		align = FlexAlignCenter
	case "baseline":
		align = FlexAlignStart
	}
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	f := prim.NewFlexBoxJustify(horizontal, gap, flexCrossAlign(align), rendering.FlexJustifyStart, w.props.Wrap, ctx.Dir(), items)
	// block=false：Space 收缩到内容宽（inline 语义）；block=true 铺满父宽。
	if !w.props.Block {
		f.MainMin = true
	}
	return f
}
