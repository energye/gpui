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
		ro     rendering.RenderObject
		span   int
		offset int
		order  int
		flex   float64
		flexSet bool
	}
	entries := make([]entry, len(children))
	hasOrder := false
	for i, ch := range children {
		span, offset, order := GridColumns, 0, 0
		var flex float64
		var flexSet bool
		if cw, ok := w.children[i].(colWidget); ok {
			span = ResolveColSpan(cw.props, rowViewport(w.props))
			if span <= 0 {
				span = GridColumns
			}
			offset = cw.props.Offset
			order = cw.props.Order
			flex = cw.props.Flex
			flexSet = cw.props.FlexSet
			if cw.props.OrderSet || order != 0 {
				hasOrder = true
			}
		}
		entries[i] = entry{ro: ch, span: span, offset: offset, order: order, flex: flex, flexSet: flexSet}
	}
	if hasOrder {
		sort.SliceStable(entries, func(a, b int) bool { return entries[a].order < entries[b].order })
	}
	var items []prim.FlexItem
	total := 0
	for _, e := range entries {
		if e.offset > 0 {
			items = append(items, prim.FlexItem{Flex: e.offset, IsSpacer: true, Tight: true})
			total += e.offset
		}
		// ColProps.Flex 显式份额优先（官方 flex 属性：数字=flex:n n auto）；
		// 否则按 span 占份。
		share := e.span
		if e.flexSet && e.flex > 0 {
			share = int(e.flex)
			if share <= 0 {
				share = 1
			}
		}
		items = append(items, prim.FlexItem{Child: e.ro, Flex: share, Tight: true})
		total += share
	}
	if total < GridColumns {
		items = append(items, prim.FlexItem{Flex: GridColumns - total, IsSpacer: true, Tight: true})
	}
	f := prim.NewFlexBoxJustify(true, w.props.Gutter, flexCrossAlign(w.props.Align), w.props.Justify, RowWrap(w.props), ctx.Dir(), items)
	return f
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
