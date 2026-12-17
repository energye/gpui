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

import (
	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// Descriptions builds one antd Descriptions（官方 table fixed
// 布局桌面等价为等分 flex 行——span 占 flex 份；bordered 网格由 decor 边框
// 带 + label 列 bg 组成）.
func Descriptions(props DescriptionsProps) Widget { return descriptionsWidget{props: props} }

type descriptionsWidget struct{ props DescriptionsProps }

func (w descriptionsWidget) CreateState() State { return &descriptionsState{props: w.props} }

type descriptionsState struct {
	StateBase
	props DescriptionsProps
}

func (s *descriptionsState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(descriptionsWidget); ok {
		s.props = w.props
	}
}

func (s *descriptionsState) Build(ctx BuildContext) Widget {
	p := s.props
	p.Screens = screensFor(ctx, p.Screens)
	seed := ctx.Theme()
	r := ResolveDescriptions(seed, p)
	column := DescriptionsColumn(p)

	var items []Widget
	// header（title + extra；flex center marginBottom titleMarginBottom）
	if p.Title != "" || p.Extra != nil {
		header := []Widget{}
		if p.Title != "" {
			header = append(header, Text(p.Title, TextSize(r.TitleFontSize),
				TextColor(r.TitleColor), TextWeight(text.FontWeight(seed.FontWeightStrong))))
		}
		if p.Extra != nil {
			header = append(header, p.Extra)
		}
		var h Widget
		if len(header) == 1 {
			h = header[0]
		} else {
			h = descriptionsHeaderWidget{children: header}
		}
		items = append(items, Padding(EdgeInsets{Bottom: r.TitleMarginBottom}, h))
	}

	rows := splitDescriptionsRows(p.Items, column, p.Screens)
	rtl := ctx.Dir() == ScopeDirRTL
	for ri, row := range rows {
		last := ri == len(rows)-1
		if r.Vertical {
			// label 行在上、content 行在下（同列等分）。
			items = append(items, s.rowWidgets(row, column, true, last, r, seed, rtl)...)
			continue
		}
		items = append(items, s.rowWidgets(row, column, false, last, r, seed, rtl)...)
	}

	var root Widget = descriptionsRootWidget{children: items}
	if r.Bordered {
		root = DecoratedBox(PrimDecorSpec{
			Border: r.SplitColor, BorderWidth: r.LineWidth, Radius: r.Radius,
		}, root)
	}
	return root
}

// rowWidgets builds one visual row（horizontal：label+content 同单元；
// vertical：label 行与 content 行两条）.
func (s *descriptionsState) rowWidgets(row []int, column int, labelRow, last bool,
	r ResolvedDescriptions, seed theme.Tokens, rtl bool) []Widget {
	var cellWidgets []Widget
	var flexes []int
	p := s.props
	spans := descriptionsRowSpans(row, p.Items, column, p.Screens)
	for ri, idx := range row {
		it := p.Items[idx]
		span := spans[ri]
		if labelRow {
			labelColor := colorFor(r, true)
			if it.LabelStyle != nil && it.LabelStyle.Color != nil {
				labelColor = *it.LabelStyle.Color
			}
			w := Text(descriptionsColonLabel(it.Label, r), TextSize(r.FontSize),
				TextColor(labelColor))
			if it.LabelStyle != nil && it.LabelStyle.Bg != nil {
				w = DecoratedBox(PrimDecorSpec{Bg: *it.LabelStyle.Bg}, w)
			}
			cellWidgets = append(cellWidgets, descriptionsCell(w, true, last, r, rtl))
			flexes = append(flexes, span)
		} else {
			var body Widget
			if it.ContentWidget != nil {
				body = it.ContentWidget
			} else {
				body = Text(it.Content, TextSize(r.FontSize), TextColor(colorFor(r, false)))
			}
			body = descriptionsCell(body, false, last, r, rtl)
			if !r.Bordered && r.ContentBg.A > 0 {
				body = DecoratedBox(PrimDecorSpec{Bg: r.ContentBg}, body)
			}
			cellWidgets = append(cellWidgets, body)
			flexes = append(flexes, span)
		}
	}
	return []Widget{descriptionsRowWidget{widgets: cellWidgets, flexes: flexes}}
}

// colorFor picks the per-cell text color.
func colorFor(r ResolvedDescriptions, label bool) theme.Color {
	if label && r.Bordered {
		return r.BorderedLabelColor
	}
	if label {
		return r.LabelColor
	}
	return r.ContentColor
}

// descriptionsCell wraps one cell content with its paddings/borders.
func descriptionsCell(content Widget, label, last bool, r ResolvedDescriptions, rtl bool) Widget {
	pad := EdgeInsets{
		Top:    r.CellPadV,
		Bottom: r.CellPadV,
		Left:   r.CellPadH,
		Right:  r.CellPadH,
	}
	var w Widget = Padding(pad, content)
	if r.Bordered {
		// bordered：label 列 bg + 列间 borderInlineEnd（末列无）+ 行
		// borderBottom（外层 view 边框承担外缘）。
		spec := PrimDecorSpec{Bg: theme.Color{}}
		if label {
			spec.Bg = r.LabelBg
		}
		if !last {
			spec.Border = r.SplitColor
			spec.BorderWidth = r.LineWidth
			if rtl {
				spec.NoSides = [4]bool{true, true, true, false} // RTL 仅左竖线
			} else {
				spec.NoSides = [4]bool{true, false, true, true} // 仅右竖线
			}
		}
		w = DecoratedBox(spec, w)
	} else {
		// 非 bordered：行底 padding + 行间分隔由行距承担（官方无分隔线）。
		bottom := r.ItemPaddingBottom
		if last {
			bottom = 0
		}
		padEnd := r.ItemPaddingEnd
		if last {
			padEnd = 0
		}
		if rtl {
			w = Padding(EdgeInsets{Bottom: bottom, Left: padEnd}, content)
		} else {
			w = Padding(EdgeInsets{Bottom: bottom, Right: padEnd}, content)
		}
	}
	return w
}

// descriptionsHeaderWidget lays title + extra at the two ends（官方
// header flex center + extra marginInlineStart auto）.
type descriptionsHeaderWidget struct{ children []Widget }

func (w descriptionsHeaderWidget) childWidgets() []Widget { return w.children }

func (w descriptionsHeaderWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	items := []prim.FlexItem{
		{Child: children[0], Flex: 1},
		{Child: children[1]},
	}
	return prim.NewFlexBoxItems(true, 0, prim.CrossCenter, ctx.Dir(), items)
}

// descriptionsRowWidget lays cells with flex span weights（官方 table fixed
// 等分语义）.
type descriptionsRowWidget struct {
	widgets []Widget
	flexes  []int
}

func (w descriptionsRowWidget) childWidgets() []Widget { return w.widgets }

func (w descriptionsRowWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	items := make([]prim.FlexItem, 0, len(w.flexes))
	for i, flex := range w.flexes {
		items = append(items, prim.FlexItem{Child: children[i], Flex: flex})
	}
	return prim.NewFlexBoxItems(true, 0, prim.CrossStart, ctx.Dir(), items)
}

// descriptionsRootWidget is a shrink-height start-aligned column.
type descriptionsRootWidget struct{ children []Widget }

func (w descriptionsRootWidget) childWidgets() []Widget { return w.children }

func (w descriptionsRootWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	return prim.NewFlexBoxMin(false, 0, prim.CrossStart, ctx.Dir(), children)
}
