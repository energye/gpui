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

	ctxDisabled bool
}

// disabled reports the effective disabled state (props OR ConfigProvider ctx).
func (s *transferState) disabled() bool { return s.props.Disabled || s.ctxDisabled }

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
	if s.disabled() {
		return
	}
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
	if s.disabled() {
		return
	}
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
	if s.disabled() {
		return
	}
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
	s.ctxDisabled = ctx.Disabled()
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
	seed := ctx.Theme()
	r := ResolveTransfer(seed, p)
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
	// 操作按钮（官方 Actions 默认=箭头图标 icon-only 24×24；自定义文案则图标+文字）。
	var rightLabel, leftLabel string
	actionLabels := TransferActions(p)
	if len(actionLabels) >= 1 {
		rightLabel = actionLabels[0]
	}
	if len(actionLabels) >= 2 {
		leftLabel = actionLabels[1]
	}
	var btns []Widget
	addBtn := func(icon, label, dir string) {
		src := "left"
		if dir == "left" {
			src = "right"
		}
		enabled := len(s.sideSelected(src)) > 0 && !s.disabled()
		bp := ButtonProps{Icon: icon, Title: label, Size: ButtonSizeSmall, Color: ButtonColorPrimary, Variant: ButtonVariantSolid,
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
	addBtn("right", rightLabel, "right")
	if !p.OneWay {
		addBtn("left", leftLabel, "left")
	}
	btnsWidget := ColumnSpacing(seed.MarginXXS, btns...)
	btnH := ResolveButton(ctx.Theme(), ButtonProps{Size: ButtonSizeSmall}).Height
	totalBtnH := float64(len(btns))*btnH + float64(len(btns)-1)*seed.MarginXXS
	// 官方按钮在整栏高（listHeight）内垂直居中（含头部高度）。
	topPad := (r.ListH - totalBtnH) / 2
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
	if s.disabled() {
		bg = r.DisabledBg
	}
	lw := seed.LineWidth
	contentW := width - 2*lw                 // 边框内内容宽（180→178）
	bodyRegion := r.ListH - r.HeaderH - 2*lw // 头部下内容区高（200-40-2=158）
	searchH := 0.0
	var kids []Widget
	if p.PanelRender != nil {
		items := s.filtered(dir)
		state := TransferPanelState{
			Direction: dir,
			Items:     items,
			Selected:  s.sideSelected(dir),
			Disabled:  s.disabled(),
			OnItemSelect: func(key string, selected bool) {
				s.toggleSelect(dir, key, selected)
			},
			OnItemSelectAll: func(keys []string, selected bool) {
				for _, k := range keys {
					s.toggleSelect(dir, k, selected)
				}
			},
		}
		kids = append(kids, SizedBox(contentW, bodyRegion, p.PanelRender(state)))
	} else {
		// 头部（全选 + 下拉 + 计数 + 右对齐标题）。
		title := ""
		if dir == "left" {
			title = p.Titles[0]
		} else {
			title = p.Titles[1]
		}
		totalCount := len(s.filtered(dir))
		selectedCount := 0
		for _, it := range s.filtered(dir) {
			if !it.Disabled && s.isSelected(it.Key) {
				selectedCount++
			}
		}
		loc := TransferLocaleResolved(p, ctx.Locale())
		kids = append(kids, s.buildHeader(ctx, r, dir, title, totalCount, selectedCount, loc, contentW, seed))
		// 搜索（官方 body-search-wrapper padding=paddingSM，占 body 内一段）。
		if p.ShowSearch {
			searchH = seed.ControlHeight + 2*seed.PaddingSM
			val := s.leftSearch
			if dir == "right" {
				val = s.rightSearch
			}
			ip := tbAnchor(p.TrackID, "#search-"+dir, Input(InputProps{Value: val, ValueSet: true, Width: contentW - 2*seed.PaddingSM,
				Placeholder: localePlaceholder(p, ctx.Locale()),
				Disabled:    s.disabled(),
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
			kids = append(kids, SizedBox(contentW, searchH, Padding(EdgeInsetsAll(seed.PaddingSM), ip)))
		}
		// 列表（虚拟窗口，占 body 剩余高度）。
		contentH := bodyRegion - searchH
		if contentH < 0 {
			contentH = 0
		}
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
		win.SetHeight(contentH)
		listW := contentW
		vw := VirtualWindow{Count: len(items), Width: listW, Extent: r.ItemH, Window: win,
			Builder: func(i int) Widget { return s.itemRow(ctx, r, dir, listW, items[i]) }}
		content := SizedBox(listW, float64(len(items))*r.ItemH, vw)
		var list Widget
		list = SizedBox(contentW, contentH, ScrollViewBoth(content, contentH, func(x, y float64) {
			win.SetOffset(y)
			if p.OnScroll != nil {
				p.OnScroll(dir, y)
			}
		}, nil))
		if len(items) == 0 {
			emptyTxt := TransferLocaleResolved(p, ctx.Locale()).NotFoundContent
			if sc := ctx.ScopeCtx(); sc.RenderEmptySet && sc.RenderEmpty != nil {
				emptyTxt = sc.RenderEmpty("Transfer")
			}
			list = SizedBox(contentW, contentH, Center(Text(emptyTxt, TextSize(seed.FontSizeSM), TextColor(r.DescColor))))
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
	h := r.ListH
	if p.Footer != nil || p.Pagination {
		h = 0 // 含 footer/分页时高度自适应（官方分页在 body 内，见差异挂账）
	}
	return SizedBox(width, h, DecoratedBox(prim.DecorSpec{Bg: bg, Border: border, BorderWidth: lw, Radius: r.Radius},
		Padding(EdgeInsetsAll(lw), ColumnMin(kids...))))
}

// buildHeader renders the list header：全选勾选 + 下拉箭头 + 计数（left）+ 右对齐标题。
// 官方 Section.tsx 头部 `> *:not(:last-child){marginInlineEnd:4}` + title `marginInlineStart:auto`。
func (s *transferState) buildHeader(ctx BuildContext, r TransferResolved, dir, title string, totalCount, selectedCount int, loc TransferLocale, contentW float64, seed theme.Tokens) Widget {
	p := s.props
	innerW := contentW - 2*seed.PaddingSM
	label := fmt.Sprintf("%d %s", totalCount, loc.ItemUnit)
	if selectedCount > 0 {
		label = fmt.Sprintf("%d/%d %s", selectedCount, totalCount, loc.ItemUnit)
	}
	var selAll string
	if dir == "left" && len(p.SelectAllLabels) > 0 {
		selAll = p.SelectAllLabels[0]
	} else if dir == "right" && len(p.SelectAllLabels) > 1 {
		selAll = p.SelectAllLabels[1]
	}
	if selAll != "" {
		label = selAll
	}
	var row []Widget
	used := 0.0
	add := func(w Widget, wpx float64) {
		if len(row) > 0 {
			row = append(row, SizedBox(4, 0, nil))
			used += 4
		}
		row = append(row, w)
		used += wpx
	}
	if TransferShowSelectAll(p) {
		all, ind := s.headerState(dir)
		cb := tbAnchor(p.TrackID, "#all-"+dir, Checkbox(CheckboxProps{Checked: all, CheckedSet: true, Indeterminate: ind, Disabled: s.disabled(),
			OnChange: func(v bool) { s.toggleAll(dir, v) }}))
		add(cb, 16)
		var dd Widget = Icon(IconProps{Name: "down", Variant: "outlined", Size: seed.FontSizeIcon, SizeSet: true, Color: colorString(r.Text), ColorSet: true, Decorative: true})
		if p.SelectionsIcon != nil {
			dd = SizedBox(seed.FontSizeIcon, seed.FontSizeIcon, p.SelectionsIcon)
		}
		add(dd, seed.FontSizeIcon)
	}
	countText := Text(label, TextSize(seed.FontSize), TextColor(r.CountColor))
	add(countText, transferMeasureWidth(ctx, seed.FontSize, label))
	titleW := transferMeasureWidth(ctx, seed.FontSize, title)
	spacer := innerW - used - titleW
	if spacer < 0 {
		spacer = 0
	}
	row = append(row, SizedBox(spacer, 0, nil), Text(title, TextSize(seed.FontSize), TextColor(r.Text)))
	return SizedBox(contentW, r.HeaderH,
		DecoratedBox(prim.DecorSpec{Bg: r.Bg, Border: r.HeaderDivider, BorderBottomWidth: 1, BorderWidth: 0},
			Padding(EdgeInsets{Left: seed.PaddingSM, Right: seed.PaddingSM, Top: r.HeaderPadV - seed.LineWidth, Bottom: r.HeaderPadV},
				RowMin(row...))))
}

// transferMeasureWidth measures a text width under the current theme/face.
func transferMeasureWidth(ctx BuildContext, fontSize float64, text string) float64 {
	return measureKitText(ctx.ScopeCtx(), text, fontSize, 0)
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
	} else if s.hover && !it.Disabled && !t.disabled() {
		bg = r.ItemHoverBg
	}
	var content Widget
	if t.props.Render != nil {
		content = t.props.Render(it)
	} else {
		content = Text(it.Title, TextSize(seed.FontSize), TextColor(r.Text))
	}
	row := RowMin(
		Checkbox(CheckboxProps{Checked: checked, CheckedSet: true, Disabled: it.Disabled || t.disabled(),
			OnChange: func(v bool) { t.toggleSelect(w.dir, it.Key, v) }}),
		SizedBox(seed.MarginXS, 0, nil),
		content,
	)
	box := SizedBox(w.width, r.ItemH, DecoratedBox(prim.DecorSpec{Bg: bg},
		Padding(EdgeInsets{Left: seed.PaddingSM, Right: seed.PaddingSM, Top: r.ItemPadBlock, Bottom: r.ItemPadBlock}, row)))
	return tbAnchor(t.props.TrackID, "#item-"+w.dir+"-"+it.Key, GestureBox(box, GestureProps{Label: "transfer-item-" + it.Key, OnState: func(st WidgetState) {
		h := st.Has(StateHover)
		if h != s.hover {
			s.hover = h
			s.SetState(func() {})
		}
	}, OnTap: func() {
		if it.Disabled || t.disabled() {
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
