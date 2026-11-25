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
	"fmt"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// transfer_render.go — Transfer 双栏穿梭（头部全选/计数 + 搜索 + 虚拟列表 +
// 操作按钮 + 分页/底部 + 自定义 PanelRender）。

// Transfer builds one antd Transfer.
func Transfer(props TransferProps) Widget { return transferWidget{props: props} }

type transferWidget struct{ props TransferProps }

func (w transferWidget) CreateState() State { return &transferState{props: w.props} }

type transferState struct {
	StateBase
	props TransferProps

	internalTarget []string
	initedTarget   bool

	leftSel  map[string]bool
	rightSel map[string]bool

	leftSearch, rightSearch string
	leftPage, rightPage     int

	moveCount int
	lastDir   string

	leftWin, rightWin *ScrollWindow
	ctrl              TransferController
	wake              func()
}

func (s *transferState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(transferWidget); ok {
		s.props = w.props
	}
}

func (s *transferState) requestWake() {
	if s.wake != nil {
		s.wake()
	}
}

func (s *transferState) init() {
	if s.leftSel == nil {
		s.leftSel = map[string]bool{}
		s.rightSel = map[string]bool{}
	}
	if !s.initedTarget {
		s.internalTarget = append([]string{}, s.props.DefaultTargetKeys...)
		s.initedTarget = true
	}
	if !s.props.SelectedKeysSet {
		for _, k := range s.props.SelectedKeys {
			_ = k
		}
	}
}

func (s *transferState) targetSet() map[string]bool {
	set := map[string]bool{}
	for _, k := range s.targetKeys() {
		set[k] = true
	}
	return set
}

func (s *transferState) targetKeys() []string {
	if s.props.TargetKeysSet {
		return s.props.TargetKeys
	}
	return s.internalTarget
}

func (s *transferState) allSelected() []string {
	var out []string
	for _, it := range s.props.DataSource {
		if s.isSelected(it.Key) {
			out = append(out, it.Key)
		}
	}
	return out
}

func (s *transferState) isSelected(key string) bool {
	return s.leftSel[key] || s.rightSel[key]
}

func (s *transferState) sideSelected(dir string) []string {
	sel := s.leftSel
	if dir == "right" {
		sel = s.rightSel
	}
	ts := s.targetSet()
	var out []string
	for _, it := range s.props.DataSource {
		if !sel[it.Key] || it.Disabled {
			continue
		}
		inRight := ts[it.Key]
		if (dir == "right") == inRight {
			out = append(out, it.Key)
		}
	}
	return out
}

func (s *transferState) sideAll(dir string) []TransferItem {
	ts := s.targetSet()
	out := make([]TransferItem, 0, len(s.props.DataSource))
	for _, it := range s.props.DataSource {
		if (dir == "right") == ts[it.Key] {
			out = append(out, it)
		}
	}
	return out
}

func (s *transferState) filtered(dir string) []TransferItem {
	items := s.sideAll(dir)
	q := s.leftSearch
	if dir == "right" {
		q = s.rightSearch
	}
	if q == "" {
		return items
	}
	out := items[:0]
	for _, it := range items {
		ok := false
		if s.props.FilterOption != nil {
			ok = s.props.FilterOption(q, it, dir)
		} else {
			ok = strings.Contains(strings.ToLower(it.Title), strings.ToLower(q))
		}
		if ok {
			out = append(out, it)
		}
	}
	return out
}

func (s *transferState) page(dir string) int {
	p := s.leftPage
	if dir == "right" {
		p = s.rightPage
	}
	if p <= 0 {
		p = 1
	}
	return p
}

func (s *transferState) setPage(dir string, p int) {
	if p <= 0 {
		p = 1
	}
	if dir == "right" {
		s.rightPage = p
	} else {
		s.leftPage = p
	}
	s.requestWake()
}

func (s *transferState) visibleItems(dir string) []TransferItem {
	items := s.filtered(dir)
	if !s.props.Pagination {
		return items
	}
	size := s.props.PageSize
	if size <= 0 {
		size = 10
	}
	start := (s.page(dir) - 1) * size
	if start > len(items) {
		start = len(items)
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

func (s *transferState) toggleSelect(dir, key string, selected bool) {
	sel := s.leftSel
	if dir == "right" {
		sel = s.rightSel
	}
	if selected {
		sel[key] = true
	} else {
		delete(sel, key)
	}
	s.notifySelect()
	s.requestWake()
}

func (s *transferState) toggleAll(dir string, selected bool) {
	items := s.filtered(dir)
	for _, it := range items {
		if it.Disabled {
			continue
		}
		sel := s.leftSel
		if dir == "right" {
			sel = s.rightSel
		}
		if selected {
			sel[it.Key] = true
		} else {
			delete(sel, it.Key)
		}
	}
	s.notifySelect()
	s.requestWake()
}

func (s *transferState) notifySelect() {
	if s.props.OnSelectChange == nil {
		return
	}
	s.props.OnSelectChange(s.sideSelected("left"), s.sideSelected("right"))
}

func (s *transferState) headerState(dir string) (bool, bool) {
	items := s.filtered(dir)
	total, selected := 0, 0
	for _, it := range items {
		if it.Disabled {
			continue
		}
		total++
		if s.isSelected(it.Key) {
			selected++
		}
	}
	return total > 0 && selected == total, selected > 0 && selected < total
}

func (s *transferState) move(dir string) {
	src := "left"
	if dir == "left" {
		src = "right"
	}
	keys := s.sideSelected(src)
	if len(keys) == 0 {
		return
	}
	old := append([]string{}, s.targetKeys()...)
	var next []string
	if dir == "right" {
		next = append(old, keys...)
	} else {
		mv := map[string]bool{}
		for _, k := range keys {
			mv[k] = true
		}
		for _, k := range old {
			if !mv[k] {
				next = append(next, k)
			}
		}
	}
	if !s.props.TargetKeysSet {
		s.internalTarget = next
	}
	for _, k := range keys {
		delete(s.leftSel, k)
		delete(s.rightSel, k)
	}
	s.moveCount++
	s.lastDir = dir
	if s.props.OnChange != nil {
		s.props.OnChange(append([]string{}, next...), dir, append([]string{}, keys...))
	}
	s.notifySelect()
	s.requestWake()
}

func (s *transferState) Build(ctx BuildContext) Widget {
	s.wake = func() { s.SetState(func() {}) }
	s.init()
	s.ctrl.state = s
	if s.props.Controller != nil {
		s.props.Controller.state = s
	}
	// controlled selected keys：以 props 为准初始化显示集合（每帧对齐）。
	if s.props.SelectedKeysSet {
		s.leftSel = map[string]bool{}
		s.rightSel = map[string]bool{}
		for _, k := range s.props.SelectedKeys {
			s.leftSel[k] = true
		}
	}
	return s.buildRoot(ctx)
}

func (s *transferState) buildRoot(ctx BuildContext) Widget {
	p := s.props
	r := ResolveTransfer(ctx.Theme(), p)
	leftW := r.ListW
	rightW := r.ListW
	if p.Pagination {
		leftW, rightW = r.ListWLG, r.ListWLG
	}
	if p.PanelRender != nil {
		w := p.Width
		if w <= 0 {
			w = 900
		}
		leftW = (w - r.ActionGap*2 - 48) / 2
		rightW = leftW
	}
	left := s.panel(ctx, r, "left", leftW)
	right := s.panel(ctx, r, "right", rightW)
	// 操作按钮。
	labels := p.Actions
	if len(labels) == 0 {
		labels = []string{">", "<"}
	}
	var btns []Widget
	addBtn := func(label string, dir string) {
		src := "left"
		if dir == "left" {
			src = "right"
		}
		enabled := len(s.sideSelected(src)) > 0 && !p.Disabled
		bp := ButtonProps{Title: label, Size: ButtonSizeSmall, Color: ButtonColorPrimary, Variant: ButtonVariantSolid,
			OnTap: func() {
				if enabled {
					s.move(dir)
				}
			}}
		if !enabled {
			bp.Disabled = true
		}
		btns = append(btns, tbAnchor(p.TrackID, "#move-"+dir, Button(bp)))
	}
	if len(labels) > 0 {
		addBtn(labels[0], "right")
	}
	if !p.OneWay && len(labels) > 1 {
		addBtn(labels[1], "left")
	}
	btnsWidget := ColumnSpacing(r.ActionGap, btns...)
	topPad := r.HeaderH + (r.ListH-float64(len(btns))*24-float64(len(btns)-1)*r.ActionGap)/2
	if topPad < 0 {
		topPad = 0
	}
	actions := Padding(EdgeInsets{Top: topPad}, ColumnMin(btnsWidget))
	return RowMin(left, SizedBox(r.ActionGap, 0, nil), actions, SizedBox(r.ActionGap, 0, nil), right)
}

func (s *transferState) panel(ctx BuildContext, r TransferResolved, dir string, width float64) Widget {
	p := s.props
	seed := ctx.Theme()
	border := r.Border
	if r.StatusColor.A > 0 {
		border = r.StatusColor
	}
	bg := r.Bg
	if p.Disabled {
		bg = r.DisabledBg
	}
	var kids []Widget
	if p.PanelRender != nil {
		items := s.filtered(dir)
		state := TransferPanelState{
			Direction: dir,
			Items:     items,
			Selected:  s.sideSelected(dir),
			Disabled:  p.Disabled,
			OnItemSelect: func(key string, selected bool) {
				s.toggleSelect(dir, key, selected)
			},
			OnItemSelectAll: func(keys []string, selected bool) {
				for _, k := range keys {
					s.toggleSelect(dir, k, selected)
				}
			},
		}
		kids = append(kids, SizedBox(width, r.ListH, p.PanelRender(state)))
	} else {
		// 头部（全选 + 标题 + 计数）。
		title := ""
		if dir == "left" {
			title = p.Titles[0]
		} else {
			title = p.Titles[1]
		}
		count := len(s.sideAll(dir))
		loc := TransferLocaleResolved(p, ctx.Locale())
		var head []Widget
		if TransferShowSelectAll(p) {
			checked, ind := s.headerState(dir)
			cb := tbAnchor(p.TrackID, "#all-"+dir, Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Indeterminate: ind, Disabled: p.Disabled,
				OnChange: func(v bool) { s.toggleAll(dir, v) }}))
			label := ""
			if dir == "left" {
				label = p.SelectAllLabels[0]
			} else {
				label = p.SelectAllLabels[1]
			}
			if label != "" {
				head = append(head, cb, SizedBox(8, 0, nil), Text(label, TextSize(seed.FontSizeSM), TextColor(r.Text)))
			} else {
				head = append(head, cb)
			}
		}
		head = append(head, Text(title, TextSize(seed.FontSize), TextColor(r.Text), TextWeight(600)))
		countText := Text(fmt.Sprintf("%d %s", count, loc.ItemUnit), TextSize(seed.FontSizeSM), TextColor(r.CountColor))
		header := SizedBox(width, r.HeaderH, DecoratedBox(prim.DecorSpec{Bg: r.Bg, Border: r.HeaderDivider, BorderBottomWidth: 1, BorderWidth: 0},
			Padding(EdgeInsets{Left: 8, Right: 8, Top: r.HeaderPadV, Bottom: r.HeaderPadV},
				RowMin(append(head, SizedBox(12, 0, nil), countText)...))))
		kids = append(kids, header)
		// 搜索。
		if p.ShowSearch {
			val := s.leftSearch
			if dir == "right" {
				val = s.rightSearch
			}
			ip := tbAnchor(p.TrackID, "#search-"+dir, Input(InputProps{Value: val, ValueSet: true, Width: width - r.SearchPad*2,
				Placeholder: localePlaceholder(p, ctx.Locale()),
				Disabled:    p.Disabled,
				OnChange: func(v string) {
					if dir == "right" {
						s.rightSearch = v
					} else {
						s.leftSearch = v
					}
					if p.OnSearch != nil {
						p.OnSearch(dir, v)
					}
					s.requestWake()
				}}))
			kids = append(kids, Padding(EdgeInsetsAll(r.SearchPad), ip))
		}
		// 列表（虚拟窗口）。
		items := s.visibleItems(dir)
		win := s.leftWin
		if dir == "right" {
			win = s.rightWin
		}
		if win == nil {
			win = NewScrollWindow(r.ItemH)
			if dir == "right" {
				s.rightWin = win
			} else {
				s.leftWin = win
			}
		}
		win.Extent = r.ItemH
		win.SetHeight(r.ListH)
		listW := width
		vw := VirtualWindow{Count: len(items), Width: listW, Extent: r.ItemH, Window: win,
			Builder: func(i int) Widget { return s.itemRow(ctx, r, dir, listW, items[i]) }}
		content := SizedBox(listW, float64(len(items))*r.ItemH, vw)
		var list Widget
		list = SizedBox(width, r.ListH, ScrollViewBoth(content, r.ListH, func(x, y float64) {
			win.SetOffset(y)
		}, nil))
		if len(items) == 0 {
			list = SizedBox(width, r.ListH, Center(Text(TransferLocaleResolved(p, ctx.Locale()).NotFoundContent, TextSize(seed.FontSizeSM), TextColor(r.DescColor))))
		}
		kids = append(kids, list)
		if p.Footer != nil {
			kids = append(kids, p.Footer(dir))
		}
		if p.Pagination {
			filtered := s.filtered(dir)
			pg := PaginationProps{Total: len(filtered), Current: s.page(dir), CurrentSet: true,
				PageSize: p.PageSize, PageSizeSet: true, Simple: true, ShowSizeChanger: p.ShowSizeChanger,
				OnChange: func(page, size int) { s.setPage(dir, page) }}
			kids = append(kids, Padding(EdgeInsetsAll(8), Pagination(pg)))
		}
	}
	return SizedBox(width, 0, DecoratedBox(prim.DecorSpec{Bg: bg, Border: border, BorderWidth: 1, Radius: r.Radius},
		ColumnMin(kids...)))
}

func localePlaceholder(p TransferProps, lang string) string {
	loc := TransferLocaleResolved(p, lang)
	if p.SearchPlaceholder != "" {
		return p.SearchPlaceholder
	}
	return loc.SearchPlaceholder
}

func (s *transferState) itemRow(ctx BuildContext, r TransferResolved, dir string, width float64, it TransferItem) Widget {
	return transferItemWidget{table: s, res: r, dir: dir, width: width, item: it}
}

type transferItemWidget struct {
	table *transferState
	res   TransferResolved
	dir   string
	width float64
	item  TransferItem
}

func (w transferItemWidget) CreateState() State { return &transferItemState{w: w} }

type transferItemState struct {
	StateBase
	w     transferItemWidget
	hover bool
}

func (s *transferItemState) DidUpdateWidget(old, next Widget) {
	if x, ok := next.(transferItemWidget); ok {
		s.w = x
	}
}

func (s *transferItemState) Build(ctx BuildContext) Widget {
	w := s.w
	t, r, it := w.table, w.res, w.item
	seed := ctx.Theme()
	checked := t.isSelected(it.Key)
	bg := theme.RGBA(0, 0, 0, 0)
	if checked {
		bg = r.ItemHoverBg
	} else if s.hover && !it.Disabled && !t.props.Disabled {
		bg = r.ItemHoverBg
	}
	var content Widget
	if t.props.Render != nil {
		content = t.props.Render(it)
	} else {
		content = Text(it.Title, TextSize(seed.FontSize), TextColor(r.Text))
	}
	row := RowMin(
		Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Disabled: it.Disabled || t.props.Disabled,
			OnChange: func(v bool) { t.toggleSelect(w.dir, it.Key, v) }}),
		SizedBox(8, 0, nil),
		content,
	)
	box := SizedBox(w.width, r.ItemH, DecoratedBox(prim.DecorSpec{Bg: bg},
		Padding(EdgeInsets{Left: 8, Right: 8, Top: r.ItemPadBlock, Bottom: r.ItemPadBlock}, row)))
	return tbAnchor(t.props.TrackID, "#item-"+w.dir+"-"+it.Key, GestureBox(box, GestureProps{Label: "transfer-item-" + it.Key, OnState: func(st WidgetState) {
		h := st.Has(StateHover)
		if h != s.hover {
			s.hover = h
			s.SetState(func() {})
		}
	}, OnTap: func() {
		if it.Disabled || t.props.Disabled {
			return
		}
		t.toggleSelect(w.dir, it.Key, !checked)
	}}))
}


// Dispose clears window controllers（视图卸载）.
func (s *transferState) Dispose() {
	s.leftWin, s.rightWin = nil, nil
	s.wake = nil
}

var _ = rendering.Size{}