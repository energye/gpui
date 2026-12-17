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
	"strings"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// table_render.go — Table 渲染：表头（单行/分组+排序/筛选）/ 双轴滚动表体
// （虚拟窗口）/ 固定列（ScrollStickyX）/ 页面固定表头（ScrollPinY）/
// 行选择 / 展开 / 树数据 / 合并单元格 / 汇总 / 分页 / 加载 / 空态。

func (s *tableState) buildTable(ctx BuildContext, r TableResolved) Widget {
	p := s.props
	width := FormWidthOfTable(p)
	viewW := width
	if p.Scroll.X > 0 && p.Scroll.X < width {
		viewW = p.Scroll.X
	}
	width = viewW

	headerW := s.headerSection(ctx, r, width)
	bodyW := s.bodySection(ctx, r, width)
	var kids []Widget
	topPag, bottomPag := "", ""
	if p.Pagination != nil && p.Pagination.Enabled {
		topPag, bottomPag = tablePaginationPlacements(p.Pagination.Position)
	}
	titleH := 0.0
	if p.Title != "" {
		titleH = 44
		kids = append(kids, SizedBox(width, titleH,
			Padding(EdgeInsets{Left: 16, Right: 16, Top: 12, Bottom: 8},
				Text(p.Title, TextSize(r.FontSize), TextColor(r.TextColor), TextWeight(600)))))
	}
	if topPag != "" {
		kids = append(kids, s.tablePaginationWidget(p, width, topPag))
	}
	if headerW != nil {
		kids = append(kids, headerW)
	}
	kids = append(kids, bodyW)
	if p.Summary != nil {
		rows := make([]map[string]any, 0, len(s.model.rows))
		for _, rv := range s.model.rows {
			rows = append(rows, rv.Display)
		}
		kids = append(kids, SizedBox(width, 0, DecoratedBox(
			prim.DecorSpec{Bg: r.FooterBg, Border: r.BorderColor, BorderBottomWidth: 1, BorderWidth: 0},
			Padding(EdgeInsets{Left: 16, Right: 16, Top: 12, Bottom: 12}, p.Summary(rows)))))
	}
	if p.Footer != "" {
		kids = append(kids, SizedBox(width, 0,
			Padding(EdgeInsets{Left: 16, Right: 16, Top: 12, Bottom: 12},
				Text(p.Footer, TextSize(r.FontSize), TextColor(r.TextColor)))))
	}
	if bottomPag != "" {
		kids = append(kids, s.tablePaginationWidget(p, width, bottomPag))
	}
	col := Column(kids...)
	var root Widget = SizedBox(width, 0, func() Widget {
		if p.Bordered {
			return DecoratedBox(prim.DecorSpec{Border: r.BorderColor, BorderWidth: 1, Radius: r.HeaderRadius}, col)
		}
		return col
	}())

	// Filter dropdown overlay.
	if s.openFilter != "" {
		if menu := s.filterOverlay(ctx, r, width, titleH); menu != nil {
			root = Stack(root, menu)
		}
	}
	// Loading overlay.
	if p.Loading {
		overlayH := titleH + float64(s.model.headerRows)*r.RowExtent + s.bodyHeight(r)
		bg := theme.Color{R: r.FilterMenuBg.R, G: r.FilterMenuBg.G, B: r.FilterMenuBg.B, A: 0.65}
		root = Stack(root, PositionedSize(0, 0, width, overlayH,
			DecoratedBox(prim.DecorSpec{Bg: bg}, Center(Spin(SpinProps{Spinning: true})))))
	}
	return root
}

func pp2wrap(pp PaginationProps) Widget { return Pagination(pp) }

func (s *tableState) bodyHeight(r TableResolved) float64 {
	if s.props.Scroll.Y > 0 {
		return s.props.Scroll.Y
	}
	if len(s.model.rows) == 0 {
		return 120
	}
	return s.model.bodyExtent
}

func tableCellDecor(bg, border theme.Color, right bool) prim.DecorSpec {
	// 只画下边（+可选右边）：上/左边由相邻单元格共享，避免叠双线（TRBL 跳边）。
	return prim.DecorSpec{Bg: bg, Border: border, BorderWidth: 1,
		NoSides: [4]bool{true, !right, false, true}}
}

func tbAnchor(track, suffix string, w Widget) Widget {
	if track == "" {
		return w
	}
	return TrackedRect(track+suffix, w)
}

// ---- header ----

func (s *tableState) headerSection(ctx BuildContext, r TableResolved, width float64) Widget {
	if !s.model.showHeader || len(s.model.leaves) == 0 {
		return nil
	}
	h := s.model.headerH
	content := SizedBox(s.model.contentW, h, s.headerStack(ctx, r))
	vp := ScrollViewBoth(content, h, func(x, y float64) {
		s.headerScrollX = x
		if s.bodyVP != nil {
			s.bodyVP.SetScrollOffset(x, s.bodyVP.ScrollOffset().Y)
		}
	}, func(v *rendering.RenderViewport) { s.headerVP = v })
	var head Widget = SizedBox(width, h, vp)
	if s.props.Sticky && s.props.Scroll.Y <= 0 {
		head = ScrollPinY(head, s.model.bodyExtent)
	}
	return head
}

func (s *tableState) headerStack(ctx BuildContext, r TableResolved) Widget {
	leaves := s.model.leaves
	rows := s.model.headerRows
	h := s.model.headerH
	rowH := r.RowExtent
	items := []Widget{SizedBox(s.model.contentW, h, nil)}
	var center, left, right []Widget
	var leftW, rightW float64
	groupStart := -1
	var groupTitle string
	groupW := 0.0
	addLeaf := func(idx int, y, cellH float64) {
		l := leaves[idx]
		w := leaves[idx].width
		cell := s.headerCell(ctx, r, l, w, cellH)
		pos := Positioned(l.x, y, cell)
		switch l.fixed {
		case "left":
			left = append(left, Positioned(leaves[idx].x, y, cell))
			if leaves[idx].x+w > leftW {
				leftW = leaves[idx].x + w
			}
		case "right":
			right = append(right, Positioned(leaves[idx].x, y, cell))
			if leaves[idx].x+w > rightW {
				rightW = leaves[idx].x + w
			}
		default:
			center = append(center, pos)
		}
	}
	for idx, l := range leaves {
		if rows == 2 && l.group {
			if groupStart < 0 {
				groupStart, groupTitle, groupW = idx, l.groupTitle, 0
			}
			if l.groupTitle != groupTitle {
				// flush previous group
				gcell := s.headerGroupCell(ctx, r, groupTitle, groupW, rowH)
				center = append(center, Positioned(leaves[groupStart].x, 0, gcell))
				groupStart, groupTitle, groupW = idx, l.groupTitle, 0
			}
			groupW += l.width
			addLeaf(idx, rowH, rowH)
			continue
		}
		if groupStart >= 0 {
			gcell := s.headerGroupCell(ctx, r, groupTitle, groupW, rowH)
			center = append(center, Positioned(leaves[groupStart].x, 0, gcell))
			groupStart = -1
		}
		if rows == 2 {
			addLeaf(idx, 0, h) // ungrouped leaf spans both rows
		} else {
			addLeaf(idx, 0, rowH)
		}
	}
	if groupStart >= 0 {
		gcell := s.headerGroupCell(ctx, r, groupTitle, groupW, rowH)
		center = append(center, Positioned(leaves[groupStart].x, 0, gcell))
	}
	items = append(items, center...)
	if len(left) > 0 {
		items = append(items, Positioned(0, 0, ScrollStickyX(SizedBox(leftW, h, Stack(
			append([]Widget{SizedBox(leftW, h, nil)}, left...)...)))))
	}
	if len(right) > 0 {
		items = append(items, Positioned(s.model.contentW-rightW, 0, ScrollStickyX(SizedBox(rightW, h, Stack(
			append([]Widget{SizedBox(rightW, h, nil)}, rebasePositioned(right, s.model.contentW-rightW)...)...)))))
	}
	return Stack(items...)
}

// rebasePositioned shifts positioned cells into a pane's local x.
func rebasePositioned(items []Widget, base float64) []Widget {
	out := make([]Widget, len(items))
	for i, it := range items {
		if pw, ok := it.(positionedWidget); ok {
			out[i] = Positioned(pw.left-base, pw.top, pw.child)
		} else {
			out[i] = it
		}
	}
	return out
}

func (s *tableState) headerGroupCell(ctx BuildContext, r TableResolved, title string, w, h float64) Widget {
	bg := tableCellDecor(r.HeaderBg, r.HeaderSplit, true)
	return GestureBox(SizedBox(w, h, DecoratedBox(bg, Center(
		Text(title, TextSize(r.FontSize), TextColor(r.HeaderColor), TextWeight(600))))),
		GestureProps{Label: "th-group-" + title})
}

func (s *tableState) headerCell(ctx BuildContext, r TableResolved, l tableLeaf, w, h float64) Widget {
	p := s.props
	bg := r.HeaderBg
	sortActive := ""
	if e, ok := s.sort[l.key]; ok {
		sortActive = e.order
	}
	if l.col.SortOrder != "" {
		sortActive = l.col.SortOrder
	}
	if sortActive != "" {
		bg = r.SortActiveBg
	}
	var parts []Widget
	showTip, tipTarget := tableSorterTooltip(p, l.col)
	fullHeaderTip := showTip && tipTarget == "full-header" && l.col.Sorter != nil
	hdrTitle := func(s string) Widget {
		return Padding(EdgeInsets{Left: r.CellPadInline, Right: r.CellPadInline},
			Text(s, TextSize(r.FontSize), TextColor(r.HeaderColor), TextWeight(600)))
	}
	if l.selCol {
		var trigger Widget
		if p.RowSelection != nil && p.RowSelection.HideSelectAll {
			if p.RowSelection.ColumnTitle != "" {
				trigger = hdrTitle(p.RowSelection.ColumnTitle)
			} else {
				trigger = SizedBox(w, h, nil)
			}
		} else {
			checked, indeterminate := s.headerSelectState()
			cb := Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Indeterminate: indeterminate,
				OnChange: func(v bool) { s.toggleAll(v) }})
			row := []Widget{Center(cb)}
			if p.RowSelection != nil && p.RowSelection.ColumnTitle != "" {
				row = append([]Widget{hdrTitle(p.RowSelection.ColumnTitle)}, row...)
			}
			trigger = Column(row...)
		}
		// selections 自定义选择菜单项：以 Popover 承载。
		if p.RowSelection != nil && len(p.RowSelection.Selections) > 0 {
			labels := make([]string, 0, len(p.RowSelection.Selections))
			for _, sel := range p.RowSelection.Selections {
				labels = append(labels, sel.Label)
			}
			trigger = Popover(PopoverProps{
				Title:   "选择",
				Content: strings.Join(labels, "\n"),
				Trigger: "click",
				Child:   trigger,
			})
		}
		parts = append(parts, trigger)
	} else if l.expandCol {
		title := ""
		if p.Expandable != nil {
			title = p.Expandable.ColumnTitle
		}
		if title != "" {
			parts = append(parts, hdrTitle(title))
		} else {
			parts = append(parts, SizedBox(w, h, nil))
		}
	} else if l.dragCol {
		parts = append(parts, SizedBox(w, h, nil))
	} else {
		titleW := w - 2*r.CellPadInline
		title := l.col.TitleWidget
		if title == nil {
			title = Text(l.col.Title, TextSize(r.FontSize), TextColor(r.HeaderColor), TextWeight(600))
		}
		var icons []Widget
		if l.col.Sorter != nil || sortActive != "" {
			si := s.sortIcons(r, l.col.SortIcon, sortActive)
			if l.col.Sorter != nil && showTip && !fullHeaderTip {
				si = Tooltip(TooltipProps{Title: tableSorterTooltipText(ctx.Locale(), s.props.Locale, l.col, s.props.SortDirections, sortActive),
					Placement: TooltipTop, Child: si, TrackID: p.TrackID + "-sort-tip-" + l.key})
			}
			icons = append(icons, si)
		}
		if len(l.col.Filters) > 0 {
			iconName := l.col.FilterIcon
			if iconName == "" {
				iconName = "filter"
			}
			col := r.IconColor
			if len(s.filterValues(l)) > 0 {
				col = r.TextColor
			}
			fi := tbAnchor(s.props.TrackID, "#filter-"+l.key, GestureBox(Icon(IconProps{Name: iconName, Size: 12, Color: colorString(col), ColorSet: true}),
				GestureProps{Label: "filter-" + l.key, OnTap: func() {
					if s.openFilter == l.key {
						if s.filterClose != nil {
							s.filterClose()
						} else {
							s.openFilter = ""
						}
					} else {
						s.openFilter = l.key
						s.filterClose = nil
					}
					s.requestWake()
				}}))
			icons = append(icons, fi)
		}
		content := RowSpacing(4, append([]Widget{title}, icons...)...)
		align := l.col.Align
		if l.col.OnHeaderCell != nil {
			if m := l.col.OnHeaderCell(); m.Align != "" {
				align = m.Align
			}
		}
		pad := EdgeInsets{Left: r.CellPadInline, Right: r.CellPadInline}
		if align == "right" || align == "center" {
			tw := formMeasureText(ctx, l.col.Title, r.FontSize)
			avail := w - 2*r.CellPadInline
			if tw < avail {
				if align == "right" {
					pad.Left = r.CellPadInline + (avail - tw)
				} else {
					pad.Left = r.CellPadInline + (avail-tw)/2
				}
			}
		}
		parts = append(parts, Padding(pad,
			RowMin(append([]Widget{}, content)...)))
		_ = titleW
	}
	cellBg := tableCellDecor(bg, r.HeaderSplit, true)
	_ = p
	inner := Stack(SizedBox(w, h, DecoratedBox(cellBg, SizedBox(w, h, nil))),
		Positioned(0, 0, SizedBox(w, h, Padding(EdgeInsets{Left: 0, Right: 0}, parts2(parts)))))
	label := "th-" + l.key
	var gesture = GestureProps{Label: label}
	if l.col.Sorter != nil {
		leaf := l
		gesture.OnTap = func() { s.toggleSort(leaf) }
	}
	if p.OnColumnDrag != nil && !l.selCol && !l.expandCol && !l.dragCol {
		leaf := l
		gesture.DragCapture = true
		gesture.OnDragDelta = func(dx, dy float64) {
			s.dragColumnTo(leaf, leaf.x+dx)
		}
		gesture.OnDragEnd = func() { s.dropColumn(leaf) }
	}
	cell := Widget(GestureBox(inner, gesture))
	if fullHeaderTip {
		cell = Tooltip(TooltipProps{Title: tableSorterTooltipText(ctx.Locale(), s.props.Locale, l.col, s.props.SortDirections, sortActive),
			Placement: TooltipTop, Trigger: "hover", Child: cell, TrackID: p.TrackID + "-sort-tip-full-" + l.key})
	}
	return tbAnchor(p.TrackID, "#th-"+l.key, cell)
}

func parts2(parts []Widget) Widget {
	if len(parts) == 0 {
		return SizedBox(0, 0, nil)
	}
	return ColumnMin(parts...)
}

func (s *tableState) sortIcons(r TableResolved, custom, order string) Widget {
	if custom != "" {
		col := r.IconColor
		if order != "" {
			col = r.TextColor
		}
		return Icon(IconProps{Name: custom, Size: 12, Color: colorString(col), ColorSet: true})
	}
	up, down := r.IconColor, r.IconColor
	if order == "ascend" {
		up = r.TextColor
	}
	if order == "descend" {
		down = r.TextColor
	}
	return ColumnMin(
		Icon(IconProps{Name: "caret-up", Size: 8, Color: colorString(up), ColorSet: true}),
		SizedBox(0, 1, nil),
		Icon(IconProps{Name: "caret-down", Size: 8, Color: colorString(down), ColorSet: true}),
	)
}

func (s *tableState) headerSelectState() (bool, bool) {
	total, selected := 0, 0
	for _, rv := range s.model.rows {
		if cb := s.props.RowSelection.GetCheckboxProps; cb != nil && cb(rv.Data).Disabled {
			continue
		}
		total++
		if s.isSelected(rv.Key) {
			selected++
		}
	}
	return total > 0 && selected == total, selected > 0 && selected < total
}

// ---- body ----

func (s *tableState) bodySection(ctx BuildContext, r TableResolved, width float64) Widget {
	p := s.props
	bodyH := s.bodyHeight(r)
	if len(s.model.rows) == 0 && !p.Loading {
		empty := p.EmptyWidget
		if empty == nil {
			sc := ctx.ScopeCtx()
			switch {
			case p.Locale != nil && p.Locale.EmptyText != "":
				empty = Empty(EmptyProps{Description: p.Locale.EmptyText, DescriptionSet: true})
			case sc.RenderEmptySet && sc.RenderEmpty != nil:
				empty = Empty(EmptyProps{Description: sc.RenderEmpty("Table"), DescriptionSet: true})
			default:
				empty = Empty(DefaultEmptyProps())
			}
		}
		return SizedBox(width, bodyH, Center(empty))
	}
	content := s.bodyContent(ctx, r)
	vp := ScrollViewBoth(content, bodyH, func(x, y float64) {
		s.headerScrollX = x
		if s.headerVP != nil {
			s.headerVP.SetScrollOffset(x, 0)
		}
		if s.window != nil {
			s.window.SetOffset(y)
		}
		if s.props.OnScroll != nil {
			s.props.OnScroll(x, y)
		}
	}, func(v *rendering.RenderViewport) { s.bodyVP = v })
	return SizedBox(width, bodyH, vp)
}

func (s *tableState) bodyContent(ctx BuildContext, r TableResolved) Widget {
	p := s.props
	rows := s.model.rows
	virtual := p.Scroll.Virtual && p.Scroll.Y > 0
	if virtual {
		if s.window == nil {
			s.window = NewScrollWindow(r.RowExtent)
		}
		s.window.Extent = r.RowExtent
		s.window.SetHeight(p.Scroll.Y)
		count := len(rows)
		vw := VirtualWindow{Count: count, Width: s.model.contentW, Extent: r.RowExtent, Window: s.window,
			Builder: func(i int) Widget { return s.rowWidget(ctx, r, rows[i]) }}
		return SizedBox(s.model.contentW, float64(count)*r.RowExtent, vw)
	}
	items := []Widget{SizedBox(s.model.contentW, s.model.bodyExtent, nil)}
	for i := range rows {
		items = append(items, Positioned(0, s.model.offsets[i], s.rowWidget(ctx, r, rows[i])))
	}
	return Stack(items...)
}

func (s *tableState) rowWidget(ctx BuildContext, r TableResolved, rv tableRowView) Widget {
	return tableRowWidget{table: s, rv: rv, res: r}
}

type tableRowWidget struct {
	table *tableState
	rv    tableRowView
	res   TableResolved
}

func (w tableRowWidget) CreateState() State { return &tableRowState{w: w} }

type tableRowState struct {
	StateBase
	w     tableRowWidget
	hover bool
}

func (s *tableRowState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tableRowWidget); ok {
		s.w = w
	}
}

func (s *tableRowState) Build(ctx BuildContext) Widget {
	w := s.w
	t, r, rv := w.table, w.res, w.rv
	selected := t.isSelected(rv.Key)
	bg := theme.RGBA(0, 0, 0, 0)
	switch {
	case selected && s.hover:
		bg = r.RowSelectedHoverBg
	case selected:
		bg = r.RowSelectedBg
	case s.hover && TableRowHoverable(t.props):
		bg = r.RowHoverBg
	case rv.Expanded:
		bg = r.RowExpandedBg
		if t.props.Expandable != nil && t.props.Expandable.ExpandedRowClassName != nil &&
			t.props.Expandable.ExpandedRowClassName(rv.Data) != "" {
			bg = r.RowExpandedBg // 类名钩子：桌面等价为展开行底色
		}
	}
	content := t.rowContent(ctx, r, rv, bg)
	gesture := GestureProps{Label: "row-" + rv.Key, OnState: func(st WidgetState) {
		h := st.Has(StateHover)
		if h != s.hover {
			s.hover = h
			s.SetState(func() {})
		}
	}}
	gesture.OnTap = func() {
		if t.props.OnRow != nil {
			if h := t.props.OnRow(rv.Data, rv.Index); h.OnClick != nil {
				h.OnClick()
			}
		}
		if t.props.Expandable != nil && t.props.Expandable.ExpandedRowByClick && rv.HasChildren {
			t.toggleExpand(rv.Data, rv.Index, !rv.Expanded)
		}
	}
	return tbAnchor(t.props.TrackID, "#row-"+rv.Key, GestureBox(SizedBox(t.model.contentW, rv.Extent, content), gesture))
}

func (s *tableState) rowContent(ctx BuildContext, r TableResolved, rv tableRowView, bg theme.Color) Widget {
	leaves := s.model.leaves
	h := rv.Extent
	base := DecoratedBox(tableCellDecor(bg, r.BorderColor, false), SizedBox(s.model.contentW, h, nil))
	items := []Widget{base}
	var left, right []Widget
	var leftW, rightW float64
	for j, l := range leaves {
		span := s.model.spans[rv.Index][j]
		if span.Covered {
			continue
		}
		cellH := h
		if span.RowSpan > 1 {
			cellH = 0
			for k := 0; k < span.RowSpan && rv.Index+k < len(s.model.rows); k++ {
				cellH += s.model.rows[rv.Index+k].Extent
			}
		}
		cellW := l.width
		if span.ColSpan > 1 {
			cellW = 0
			for k := 0; k < span.ColSpan && j+k < len(leaves); k++ {
				cellW += leaves[j+k].width
			}
		}
		cell := s.bodyCell(ctx, r, l, rv, cellW, cellH, span)
		switch l.fixed {
		case "left":
			left = append(left, Positioned(l.x, 0, cell))
			if l.x+cellW > leftW {
				leftW = l.x + cellW
			}
		case "right":
			right = append(right, Positioned(l.x, 0, cell))
			if l.x+cellW > rightW {
				rightW = l.x + cellW
			}
		default:
			if bg.A > 0 {
				// 合并单元格跨到固定列区时用普通层绘制，避免被冻结层重复。
			}
			items = append(items, Positioned(l.x, 0, cell))
		}
	}
	if rv.Expanded && s.props.Expandable != nil && s.props.Expandable.ExpandedRowRender != nil {
		extra := s.props.Expandable.ExpandedExtraHeight
		cell := SizedBox(s.model.contentW, extra, Padding(EdgeInsets{Left: r.CellPadInline, Right: r.CellPadInline, Top: 8, Bottom: 8},
			s.props.Expandable.ExpandedRowRender(rv.Data, rv.Index)))
		offset := r.RowExtent
		if s.props.Expandable.ExpandedRowOffset > 0 {
			offset = s.props.Expandable.ExpandedRowOffset
		}
		items = append(items, Positioned(0, offset, cell))
	}
	stack := Stack(items...)
	// frozen overlays（含同底色，盖住居中内容）。
	if len(left) > 0 {
		lpane := Stack(append([]Widget{DecoratedBox(tableCellDecor(bg, r.BorderColor, false), SizedBox(leftW, h, nil))}, left...)...)
		stack = Stack(stack, Positioned(0, 0, ScrollStickyX(SizedBox(leftW, h, lpane))))
	}
	if len(right) > 0 {
		baseX := s.model.contentW - rightW
		rel := rebasePositioned(right, baseX)
		rpane := Stack(append([]Widget{DecoratedBox(tableCellDecor(bg, r.BorderColor, false), SizedBox(rightW, h, nil))}, rel...)...)
		stack = Stack(stack, Positioned(baseX, 0, ScrollStickyX(SizedBox(rightW, h, rpane))))
	}
	return stack
}

func (s *tableState) bodyCell(ctx BuildContext, r TableResolved, l tableLeaf, rv tableRowView, w, h float64, span tableCellSpan) Widget {
	p := s.props
	if l.selCol {
		key := rv.Key
		row := rv.Data
		idx := rv.Index
		checked := s.isSelected(key)
		var disabled bool
		if cb := p.RowSelection.GetCheckboxProps; cb != nil {
			disabled = cb(row).Disabled
		}
		var cbW Widget
		if p.RowSelection.RenderCell != nil {
			custom := p.RowSelection.RenderCell(checked, row, idx)
			// 自定义内容可能为空（未选中时零尺寸）：锚点必须包成整格尺寸，
			// 否则审计/点击落在空处（假绿）；禁用行自定义面同样拒点。
			cbW = SizedBox(w, h, Center(GestureBox(custom, GestureProps{
				Label: "sel-" + key, Disabled: disabled,
				OnTap: func() { s.toggleRow(row, idx, !checked) },
			})))
		} else if p.RowSelection.Type == "radio" {
			cbW = Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Disabled: disabled,
				OnChange: func(v bool) { s.toggleRow(row, idx, v) }})
		} else {
			cbW = Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Disabled: disabled,
				OnChange: func(v bool) { s.toggleRow(row, idx, v) }})
		}
		decor := tableCellDecor(theme.RGBA(0, 0, 0, 0), r.BorderColor, s.props.Bordered)
		return SizedBox(w, h, DecoratedBox(decor, Center(tbAnchor(s.props.TrackID, "#sel-"+rv.Key, cbW))))
	}
	if l.expandCol {
		decor := tableCellDecor(theme.RGBA(0, 0, 0, 0), r.BorderColor, s.props.Bordered)
		if !rv.HasChildren {
			return SizedBox(w, h, DecoratedBox(decor, SizedBox(w, h, nil)))
		}
		toggle := func() {
			if p.Expandable != nil {
				s.toggleExpand(rv.Data, rv.Index, !rv.Expanded)
			}
		}
		var icon Widget
		if p.Expandable != nil && p.Expandable.ExpandIcon != nil {
			icon = p.Expandable.ExpandIcon(rv.Expanded, rv.Data, toggle)
		} else {
			name := "caret-right"
			if rv.Expanded {
				name = "caret-down"
			}
			icon = Icon(IconProps{Name: name, Size: 12, Color: colorString(r.IconColor), ColorSet: true})
		}
		icon = GestureBox(icon, GestureProps{Label: "expand-" + rv.Key, OnTap: toggle})
		return SizedBox(w, h, DecoratedBox(decor, Center(tbAnchor(s.props.TrackID, "#exp-"+rv.Key, icon))))
	}
	if l.dragCol {
		handle := GestureBox(Icon(IconProps{Name: "holder", Size: 12, Color: colorString(r.IconColor), ColorSet: true}),
			GestureProps{
				Label:       "drag-" + rv.Key,
				DragCapture: true,
				OnDragDelta: func(dx, dy float64) {
					if !s.sortable.Active {
						s.sortable.Start(rv.Index)
					}
					s.sortable.UpdateBy(dy, r.RowExtent, len(s.model.rows))
				},
				OnDragEnd: func() {
					from, to, moved := s.sortable.End()
					if moved && s.props.OnRowDrag != nil {
						s.props.OnRowDrag(from, to)
					}
					s.sortable.Cancel()
				},
			})
		decor := tableCellDecor(theme.RGBA(0, 0, 0, 0), r.BorderColor, p.Bordered)
		return SizedBox(w, h, DecoratedBox(decor, Center(tbAnchor(s.props.TrackID, "#drag-"+rv.Key, handle))))
	}
	// data cell
	value := tablePathGet(rv.Display, l.col.DataIndex)
	var content Widget
	if l.col.ShouldCellUpdate != nil && !l.col.ShouldCellUpdate(value, rv.Display, l.col) {
		content = SizedBox(0, 0, nil) // 跳过内容更新
	} else if l.col.Render != nil {
		content = l.col.Render(value, rv.Display, rv.Index)
	} else {
		opts := []TextOption{TextSize(r.FontSize), TextColor(r.TextColor)}
		if l.col.Ellipsis {
			opts = append(opts, TextMaxWidth(w-2*r.CellPadInline), TextEllipsis())
		}
		content = Text(tableValueString(value), opts...)
	}
	// tree switcher + indent in first data column
	if rv.Level > 0 || rv.HasChildren && s.props.Expandable == nil {
		if l.key == s.firstDataKey() {
			indentStep := r.TreeIndent
			if p.Expandable != nil && p.Expandable.IndentSize > 0 {
				indentStep = p.Expandable.IndentSize
			}
			indent := float64(rv.Level) * indentStep
			var kids []Widget
			if indent > 0 {
				kids = append(kids, SizedBox(indent, 0, nil))
			}
			if rv.HasChildren && s.props.Expandable == nil {
				name := "caret-right"
				if s.isTreeExpanded(rv.Key) {
					name = "caret-down"
				}
				key, row, idx := rv.Key, rv.Data, rv.Index
				kids = append(kids, tbAnchor(s.props.TrackID, "#tree-"+key, GestureBox(Icon(IconProps{Name: name, Size: 12, Color: colorString(r.IconColor), ColorSet: true}),
					GestureProps{Label: "tree-" + key, OnTap: func() { s.toggleTree(row, idx) }})), SizedBox(4, 0, nil))
			}
			kids = append(kids, content)
			content = RowMin(kids...)
		}
	}
	align := l.col.Align
	if l.col.OnCell != nil {
		if m := l.col.OnCell(rv.Display, rv.Index); m.Align != "" {
			align = m.Align
		}
	}
	wrapper := Padding(EdgeInsets{Left: r.CellPadInline, Right: r.CellPadInline}, content)
	if align == "right" || align == "center" {
		// 用测量宽度做靠右/居中垫片（文本节点仍为真字）。
		tw := formMeasureText(ctx, tableValueString(value), r.FontSize)
		if l.col.Render != nil {
			tw = 0
		}
		avail := w - 2*r.CellPadInline
		pad := 0.0
		if tw < avail {
			if align == "right" {
				pad = avail - tw
			} else {
				pad = (avail - tw) / 2
			}
		}
		wrapper = Padding(EdgeInsets{Left: r.CellPadInline + pad, Right: r.CellPadInline},
			content)
		if l.col.Render != nil {
			wrapper = Padding(EdgeInsets{Left: r.CellPadInline, Right: r.CellPadInline}, content)
		}
	}
	decor := tableCellDecor(theme.RGBA(0, 0, 0, 0), r.BorderColor, p.Bordered || span.RowSpan > 1 || span.ColSpan > 1)
	return SizedBox(w, h, DecoratedBox(decor, SizedBox(w, h, Center(tbAnchor(s.props.TrackID, "#cell-"+rv.Key+"-"+l.key, wrapper)))))
}

func (s *tableState) firstDataKey() string {
	for _, l := range s.model.leaves {
		if !l.selCol && !l.expandCol {
			return l.key
		}
	}
	return ""
}

func boolPtr(v bool) *bool { return &v }

// ---- column drag ----

func (s *tableState) columnIndex(l tableLeaf) int {
	for i, leaf := range s.model.leaves {
		if leaf.key == l.key {
			return i
		}
	}
	return -1
}

func (s *tableState) dragColumnTo(l tableLeaf, x float64) {
	target := 0
	acc := 0.0
	for i, leaf := range s.model.leaves {
		if leaf.selCol || leaf.expandCol {
			continue
		}
		if x < acc+leaf.width/2 {
			target = i
			break
		}
		acc += leaf.width
		target = i
	}
	if !s.sortable.Active {
		if from := s.columnIndex(l); from >= 0 {
			s.sortable.Start(from)
		}
	}
	s.sortable.Update(target, len(s.model.leaves))
}

func (s *tableState) dropColumn(l tableLeaf) {
	from, to, moved := s.sortable.End()
	if moved && s.props.OnColumnDrag != nil {
		s.props.OnColumnDrag(from, to)
	}
	s.sortable.Cancel()
}

// ---- filter overlay ----

func (s *tableState) filterOverlay(ctx BuildContext, r TableResolved, width, titleH float64) Widget {
	var leaf *tableLeaf
	for i := range s.model.leaves {
		if s.model.leaves[i].key == s.openFilter {
			leaf = &s.model.leaves[i]
			break
		}
	}
	if leaf == nil || len(leaf.col.Filters) == 0 {
		s.openFilter = ""
		return nil
	}
	col := leaf.col
	mode := tableFilterMode(col)
	menuW := 220.0
	var fdp *TableFilterDropdownProps
	placement := "bottomLeft"
	if leaf.col.FilterDropdownProps != nil {
		fdp = leaf.col.FilterDropdownProps
		if fdp.Placement != "" {
			placement = fdp.Placement
		}
	}
	anchorX := leaf.x - s.headerScrollX
	x := anchorX
	if strings.Contains(placement, "Right") {
		x = anchorX + leaf.width - menuW
	}
	if x+menuW > width {
		x = width - menuW
	}
	if x < 0 {
		x = 0
	}
	y := titleH + s.model.headerH
	if strings.HasPrefix(placement, "top") {
		y -= tableFilterMenuApproxHeight(leaf.col, mode)
		if y < 0 {
			y = 0
		}
	}
	onClose := tableFilterOnClose(col)
	st := TableFilterState{
		Column:     &col,
		TrackID:    s.props.TrackID,
		Values:     append([]string{}, s.filterValues(*leaf)...),
		Mode:       mode,
		Search:     col.FilterSearch,
		SearchFunc: col.FilterSearchFunc,
		Locale:     s.props.Locale,
		OnClose:    onClose,
		SetValues: func(vals []string) {
			s.setFilterValues(leaf.key, vals)
		},
		SetCloseCommit: func(commit func()) {
			s.filterClose = commit
		},
		Confirm: func() {
			s.openFilter = ""
			s.filterClose = nil
			s.requestWake()
		},
		Clear: func() {
			s.setFilterValues(leaf.key, nil)
			s.openFilter = ""
			s.filterClose = nil
			s.requestWake()
		},
		Close: func() {
			s.openFilter = ""
			s.filterClose = nil
			s.requestWake()
		},
	}
	var menu Widget
	if leaf.col.FilterDropdown != nil {
		menu = leaf.col.FilterDropdown(st)
	} else {
		menu = tableFilterMenu{st: st}
	}
	if fdp != nil && fdp.DropdownRender != nil {
		menu = fdp.DropdownRender(menu)
	}
	return Positioned(x, y, SizedBox(menuW, 0,
		DecoratedBox(prim.DecorSpec{Bg: r.FilterMenuBg, Border: r.BorderColor, BorderWidth: 1, Radius: r.RadiusSM},
			Padding(EdgeInsetsAll(8), menu))))
}

// tableFilterMenuApproxHeight estimates the filter menu height for top
// placements（menu 在 Stack 内自适应，无桥接高度时可用的保守上界）.
func tableFilterMenuApproxHeight(col TableColumn, mode string) float64 {
	h := 16.0 + 32.0 // padding + OK/Reset row
	if col.FilterSearch {
		h += 32
	}
	n := len(col.Filters)
	if mode == "tree" {
		n = len(col.Filters) + 2
	}
	h += float64(n) * 32
	if h < 80 {
		h = 80
	}
	return h
}

// tableFilterMenu is the default filter dropdown（勾选列表 + OK/Reset）.
type tableFilterMenu struct{ st TableFilterState }

func (w tableFilterMenu) CreateState() State { return &tableFilterMenuState{st: w.st} }

type tableFilterMenuState struct {
	StateBase
	st     TableFilterState
	values map[string]bool
	query  string
}

func (s *tableFilterMenuState) Build(ctx BuildContext) Widget {
	if s.values == nil {
		s.values = map[string]bool{}
		for _, v := range s.st.Values {
			s.values[v] = true
		}
	}
	commitClose := func() {
		if s.st.OnClose {
			s.st.SetValues(s.checkedValues())
		}
		s.st.Close()
	}
	s.st.SetCloseCommit(commitClose)
	var menu []Widget
	if s.st.Search {
		menu = append(menu, Input(InputProps{
			Value: s.query, ValueSet: true, Placeholder: TableLocaleText(ctx.Locale(), s.st.Locale, "Table.filterSearchPlaceholder"),
			Width: 190,
			OnChange: func(v string) {
				s.query = v
				s.SetState(func() {})
			},
		}))
	}
	if s.st.Mode == "tree" {
		menu = append(menu, s.treeRows(ctx, s.st.Column.Filters, 0)...)
	} else {
		for _, f := range s.st.Column.Filters {
			f := f
			if !s.matchFilter(f) {
				continue
			}
			menu = append(menu, s.filterCheckbox(f, 0))
		}
	}
	ok := tbAnchor(s.st.TrackID, "#fok-"+s.st.Column.Key, Button(ButtonProps{Title: TableLocaleText(ctx.Locale(), s.st.Locale, "Table.filterConfirm"), Color: ButtonColorPrimary, Variant: ButtonVariantSolid, Size: ButtonSizeSmall,
		OnTap: func() {
			s.st.SetValues(s.checkedValues())
			s.st.Confirm()
		}}))
	reset := Button(ButtonProps{Title: TableLocaleText(ctx.Locale(), s.st.Locale, "Table.filterReset"), Color: ButtonColorDefault, Variant: ButtonVariantOutlined, Size: ButtonSizeSmall,
		OnTap: func() {
			s.values = map[string]bool{}
			s.query = ""
			s.st.SetValues(nil)
			s.st.Confirm()
		}})
	body := ColumnSpacingMin(4, menu...)
	return ColumnSpacing(8, body,
		RowMin(SizedBox(8, 0, nil), ok, SizedBox(8, 0, nil), reset))
}

func (s *tableFilterMenuState) checkedValues() []string {
	vals := make([]string, 0, len(s.values))
	for k := range s.values {
		vals = append(vals, k)
	}
	return vals
}

func (s *tableFilterMenuState) matchFilter(f TableFilter) bool {
	if s.query == "" {
		return true
	}
	if s.st.SearchFunc != nil {
		return s.st.SearchFunc(s.query, f)
	}
	return containsFold(f.Text, s.query) || containsFold(f.Value, s.query)
}

func (s *tableFilterMenuState) filterCheckbox(f TableFilter, depth int) Widget {
	val := f.Value
	cb := Checkbox(CheckboxProps{Checked: s.values[val], CheckedSet: true, Label: f.Text,
		OnChange: func(v bool) {
			if s.st.Column.FilterMultiple == nil || *s.st.Column.FilterMultiple {
				if v {
					s.values[val] = true
				} else {
					delete(s.values, val)
				}
			} else {
				s.values = map[string]bool{}
				if v {
					s.values[val] = true
				}
			}
			s.SetState(func() {})
		}})
	if depth > 0 {
		return Padding(EdgeInsets{Left: float64(depth) * 16}, cb)
	}
	return cb
}

func (s *tableFilterMenuState) treeRows(ctx BuildContext, filters []TableFilter, depth int) []Widget {
	var rows []Widget
	for _, f := range filters {
		f := f
		if len(f.Children) > 0 {
			leaves := tableFilterLeaves(f.Children)
			visible := false
			for _, leaf := range leaves {
				if s.matchFilter(leaf) {
					visible = true
					break
				}
			}
			if !visible {
				continue
			}
			group := Padding(EdgeInsets{Left: float64(depth) * 16},
				Text(f.Text, TextSize(12), TextWeight(600)))
			rows = append(rows, group)
			if f.Value != "" {
				rows = append(rows, s.treeParentCheckbox(f, leaves, depth))
			}
			rows = append(rows, s.treeRows(ctx, f.Children, depth+1)...)
			continue
		}
		if !s.matchFilter(f) {
			continue
		}
		rows = append(rows, s.filterCheckbox(f, depth))
	}
	return rows
}

func (s *tableFilterMenuState) treeParentCheckbox(f TableFilter, leaves []TableFilter, depth int) Widget {
	checked := len(leaves) > 0
	selected := 0
	for _, leaf := range leaves {
		if s.values[leaf.Value] {
			selected++
		}
	}
	if selected == 0 {
		checked = false
	}
	indeterminate := selected > 0 && selected < len(leaves)
	cb := Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Indeterminate: indeterminate, Label: f.Text,
		OnChange: func(v bool) {
			for _, leaf := range leaves {
				if v {
					s.values[leaf.Value] = true
				} else {
					delete(s.values, leaf.Value)
				}
			}
			s.SetState(func() {})
		}})
	if depth > 0 {
		return Padding(EdgeInsets{Left: float64(depth) * 16}, cb)
	}
	return cb
}

func tableFilterLeaves(filters []TableFilter) []TableFilter {
	var leaves []TableFilter
	for _, f := range filters {
		if len(f.Children) > 0 {
			leaves = append(leaves, tableFilterLeaves(f.Children)...)
			continue
		}
		leaves = append(leaves, f)
	}
	return leaves
}

var _ = theme.RGBA

// tablePaginationPlacements resolves top/bottom placements (official
// pagination.position supports at most one top + one bottom; empty defaults
// bottomRight; "none" hides; invalid falls back bottomRight).
func tablePaginationPlacements(position []string) (top, bottom string) {
	if len(position) == 0 {
		return "", TablePaginationBottomRight
	}
	invalid := false
	for _, pos := range position {
		switch pos {
		case TablePaginationTopLeft, TablePaginationTopStart:
			top = TablePaginationTopLeft
		case TablePaginationTopCenter:
			top = TablePaginationTopCenter
		case TablePaginationTopRight, TablePaginationTopEnd:
			top = TablePaginationTopRight
		case TablePaginationBottomLeft, TablePaginationBottomStart:
			bottom = TablePaginationBottomLeft
		case TablePaginationBottomCenter:
			bottom = TablePaginationBottomCenter
		case TablePaginationBottomRight, TablePaginationBottomEnd:
			bottom = TablePaginationBottomRight
		case TablePaginationNone:
		default:
			invalid = true
		}
	}
	if invalid && top == "" && bottom == "" {
		bottom = TablePaginationBottomRight
	}
	return
}

func tablePaginationJustify(pos string) FlexJustify {
	switch pos {
	case TablePaginationTopCenter, TablePaginationBottomCenter:
		return FlexJustifyCenter
	case TablePaginationTopRight, TablePaginationBottomRight:
		return FlexJustifyEnd
	}
	return FlexJustifyStart
}

func (s *tableState) tablePaginationWidget(p TableProps, width float64, pos string) Widget {
	pp := DefaultPaginationProps()
	pp.Total = s.model.totalRows
	pp.Current, pp.CurrentSet = s.currentPage(), true
	pp.PageSize, pp.PageSizeSet = s.pageSize(), true
	pp.ShowSizeChanger = p.Pagination.ShowSizeChanger
	pp.ShowQuickJumper = p.Pagination.ShowQuickJumper
	pp.ShowTotal = p.Pagination.ShowTotal
	pp.OnChange = func(page, size int) { s.setPage(page, size) }
	return SizedBox(width, 0, Padding(EdgeInsets{Left: 16, Right: 16, Top: 16, Bottom: 16},
		Flex(FlexProps{Justify: tablePaginationJustify(pos), Width: width - 32}, pp2wrap(pp))))
}

// tableSorterTooltip resolves showSorterTooltip (column overrides table;
// default true, target full-header).
func tableSorterTooltip(p TableProps, col TableColumn) (show bool, target string) {
	show, target = true, "full-header"
	if p.ShowSorterTooltip != nil {
		show = *p.ShowSorterTooltip
	}
	if col.ShowSorterTooltip != nil {
		show = *col.ShowSorterTooltip
	}
	if p.SorterTooltipTarget != "" {
		target = p.SorterTooltipTarget
	}
	if col.SorterTooltipTarget != "" {
		target = col.SorterTooltipTarget
	}
	return
}

// tableSorterTooltipText returns the next-action copy（官方 triggerAsc/
// triggerDesc/cancelSort locale）.
func tableSorterTooltipText(locale string, loc *TableLocale, col TableColumn, tableDirs []string, current string) string {
	dirs := col.SortDirections
	if len(dirs) == 0 {
		dirs = tableDirs
	}
	if len(dirs) == 0 {
		dirs = []string{"ascend", "descend"}
	}
	next := ""
	switch current {
	case "":
		next = dirs[0]
	default:
		idx := -1
		for i, d := range dirs {
			if d == current {
				idx = i
				break
			}
		}
		if idx >= 0 && idx+1 < len(dirs) {
			next = dirs[idx+1]
		}
	}
	switch next {
	case "ascend":
		return TableLocaleText(locale, loc, "Table.triggerAsc")
	case "descend":
		return TableLocaleText(locale, loc, "Table.triggerDesc")
	}
	return TableLocaleText(locale, loc, "Table.cancelSort")
}
