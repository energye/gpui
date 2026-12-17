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

// grid_widget.go — Grid 栅格（Row 容器 + Col 列）。Col 宽 = span/24 × 行宽，
// 用 flex 份额（Col 占 span 份 + 尾部 spacer 补足 24）实现，复用引擎 Flex；
// offset 用前置 spacer、order 用稳定排序。push/pull（相对 transform）挂 DIFF。

import (
	"sort"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// GridRow lays out GridCol children on a 24-column grid (antd Row).
func GridRow(props RowProps, children ...Widget) Widget {
	return rowWidget{props: props, children: children}
}

type rowWidget struct {
	props    RowProps
	children []Widget
}

func (w rowWidget) childWidgets() []Widget { return w.children }

func (w rowWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	// children[i] 与 w.children[i] 同序（element 管线保证），可回读每个 Col 的
	// span/offset/order 来拼 flex 份额与间隔。
	type entry struct {
		ro      rendering.RenderObject
		span    int
		offset  int
		order   int
		push    int
		pull    int
		flex    float64
		flexSet bool
	}
	entries := make([]entry, len(children))
	hasOrder := false
	for i, ch := range children {
		span, offset, order, push, pull := GridColumns, 0, 0, 0, 0
		var flex float64
		var flexSet bool
		if cw, ok := w.children[i].(colWidget); ok {
			span = ResolveColSpan(cw.props, rowViewport(w.props))
			if span <= 0 {
				span = GridColumns
			}
			offset = cw.props.Offset
			order = cw.props.Order
			push = cw.props.Push
			pull = cw.props.Pull
			flex = cw.props.Flex
			flexSet = cw.props.FlexSet
			if cw.props.OrderSet || order != 0 {
				hasOrder = true
			}
		}
		entries[i] = entry{ro: ch, span: span, offset: offset, order: order, push: push, pull: pull, flex: flex, flexSet: flexSet}
	}
	if hasOrder {
		sort.SliceStable(entries, func(a, b int) bool { return entries[a].order < entries[b].order })
	}
	// 官方 gutter 模型（useGutter）：Row 负外边距 −g/2 + 每列 padding g/2；
	// 这里用列内距等价（内容间距 = gutter），外缘不做出血（DIFF-004）。
	g := w.props.Gutter
	if g < 0 {
		g = 0
	}
	gv := w.props.GutterV
	if gv < 0 {
		gv = 0
	}
	rowW := rowViewport(w.props)
	unit := rowW / GridColumns
	var items []prim.FlexItem
	for _, e := range entries {
		if e.offset > 0 {
			sp := prim.NewSizedBox(unit*float64(e.offset), 0, nil)
			items = append(items, prim.FlexItem{Child: sp, IsSpacer: true})
		}
		share := e.span
		if e.flexSet && e.flex > 0 {
			share = int(e.flex)
			if share <= 0 {
				share = 1
			}
		}
		child := e.ro
		if e.push != 0 || e.pull != 0 {
			tr := rendering.NewRenderTransform(child)
			tr.SetTranslation(gridPushPullDX(unit, e.push, e.pull), 0)
			child = tr
		}
		if g > 0 || gv > 0 {
			child = prim.NewPaddingBox(prim.EdgeInsets{Top: gv / 2, Bottom: gv / 2, Left: g / 2, Right: g / 2}, child)
		}
		col := prim.NewSizedBox(unit*float64(share), 0, child)
		items = append(items, prim.FlexItem{Child: col})
	}
	f := prim.NewFlexBoxJustify(true, 0, flexCrossAlign(w.props.Align), w.props.Justify, RowWrap(w.props), ctx.Dir(), items)
	return f
}

// gridPushPullDX converts push/pull column units to a parent-space offset.
func gridPushPullDX(unit float64, push, pull int) float64 {
	return unit * float64(push-pull)
}

// GridCol is one grid column (antd Col).
func GridCol(props ColProps, children ...Widget) Widget {
	return colWidget{props: props, children: children}
}

type colWidget struct {
	props    ColProps
	children []Widget
}

func (w colWidget) childWidgets() []Widget { return w.children }

func (w colWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 1 {
		return children[0]
	}
	return prim.NewFlexBoxJustify(false, 0, prim.CrossStretch, rendering.FlexJustifyStart, false, ctx.Dir(), toFlexItems(children))
}

// rowViewport resolves the viewport width used for responsive span (Row.Width
// else 1200 default desktop).
func rowViewport(p RowProps) float64 {
	if p.Width > 0 {
		return p.Width
	}
	return 1200
}

func toFlexItems(children []rendering.RenderObject) []prim.FlexItem {
	items := make([]prim.FlexItem, len(children))
	for i, ch := range children {
		items[i] = prim.FlexItem{Child: ch}
	}
	return items
}
