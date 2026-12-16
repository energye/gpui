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

// pagination_render.go — Pagination 实例（页码列表 + prev/next + 省略号）。
// 页码计算：当前页 ±1，首末页常显，中间用省略号。点击项命中区切页。

import (
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// PaginationInstance owns one mounted Pagination render tree.
type PaginationInstance struct {
	props       PaginationProps
	ctx         ScopeCtx
	r           PaginationResolved
	current     int
	region      *behavior.InteractiveRegion
	face        *rendering.RenderBox
	outer       rendering.RenderObject
	items       []paginationItem
	customItems []bool
	sizeChip    rendering.Rect
	// quick jumper（跳至 [input] 页）。
	jumper        *textinput.Box
	jumperRect    rendering.Rect
	jumperLabelX  float64
	jumperSuffixX float64
	w, h          float64
}

type paginationItem struct {
	label    string
	page     int    // 0 = 非页码（prev/next/ellipsis）
	kind     string // prev | page | next | ellipsis
	active   bool
	disabled bool
	rect     rendering.Rect
}

// BuildPagination constructs one Pagination render subtree.
func BuildPagination(ctx ScopeCtx, p PaginationProps) *PaginationInstance {
	c := ctx.Normalize()
	in := &PaginationInstance{props: p, ctx: c, r: ResolvePagination(c.Theme)}
	in.current = PaginationCurrent(p)
	in.refresh()
	return in
}

// Current reports the live current page.
func (in *PaginationInstance) Current() int { return in.current }

// PageCount reports the total page count (facts).
func (in *PaginationInstance) PageCount() int { return PaginationPageCount(in.props) }

// Size reports the pagination edges.
func (in *PaginationInstance) Size() (float64, float64) { return in.w, in.h }

// SetCustomItems marks which built-in items are replaced by ItemRender
// overlays (paint skips those items; nil = all built-in).
func (in *PaginationInstance) SetCustomItems(custom []bool) {
	in.customItems = custom
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// buildItems computes the visible page items.
func (in *PaginationInstance) buildItems() []paginationItem {
	pages := PaginationPageCount(in.props)
	if pages <= 0 {
		return nil
	}
	cur := in.current
	if cur > pages {
		cur = pages
	}
	// simple 模式：只画 prev + "cur / pages" + next。
	if in.props.Simple {
		return []paginationItem{
			{label: "‹", kind: "prev", page: cur - 1, disabled: cur <= 1},
			{label: strconv.Itoa(cur) + " / " + strconv.Itoa(pages), kind: "page", page: cur, active: true},
			{label: "›", kind: "next", page: cur + 1, disabled: cur >= pages},
		}
	}
	var items []paginationItem
	items = append(items, paginationItem{label: "‹", kind: "prev", page: cur - 1, disabled: cur <= 1})
	addPage := func(pg int, active bool) {
		items = append(items, paginationItem{label: strconv.Itoa(pg), page: pg, kind: "page", active: active})
	}
	addEllipsis := func() {
		items = append(items, paginationItem{label: "•••", kind: "ellipsis", disabled: true})
	}
	// showLessItems：中间窗口更小。
	window := 1
	if in.props.ShowLessItems {
		window = 0
	}
	if pages <= 7 {
		for i := 1; i <= pages; i++ {
			addPage(i, i == cur)
		}
	} else {
		addPage(1, cur == 1)
		if cur-window > 3 {
			addEllipsis()
		}
		start := cur - window
		if start < 2 {
			start = 2
		}
		end := cur + window
		if end > pages-1 {
			end = pages - 1
		}
		for i := start; i <= end; i++ {
			addPage(i, i == cur)
		}
		if cur+window < pages-2 {
			addEllipsis()
		}
		addPage(pages, cur == pages)
	}
	items = append(items, paginationItem{label: "›", kind: "next", page: cur + 1, disabled: cur >= pages})
	return items
}

// refresh rebuilds the paint face + item rects.
func (in *PaginationInstance) refresh() {
	in.r = ResolvePagination(in.ctx.Theme)
	in.items = in.buildItems()
	size := PaginationItemSize(in.props, in.r.ItemSize, in.r.ItemSizeSM, in.r.ItemSizeLG)
	in.h = size
	// align：left/right 偏移（center 用容器居中的语义，画布内不偏移）。
	offset := 0.0
	if in.props.Align == "end" {
		offset = 0 // 由父容器对齐；画布内容右对齐由宿主 SizedBox 控制
	}
	_ = offset
	x := 0.0
	// showTotal：左侧总数文本占位宽度。
	if in.props.ShowTotal {
		x += in.showTotalWidth()
	}
	for i := range in.items {
		in.items[i].rect = rendering.Rect{
			Min: rendering.Point{X: x, Y: 0},
			Max: rendering.Point{X: x + size, Y: size},
		}
		x += size + in.r.ItemGap
	}
	// pageSizeOptions + showSizeChanger：末尾追加每页条数切换 chip。
	if PaginationShowSizeChanger(in.props) && len(in.props.PageSizeOptions) > 0 {
		chipW := size * 2
		in.sizeChip = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + chipW, Y: size}}
		x += chipW
	} else {
		in.sizeChip = rendering.Rect{}
	}
	// quick jumper：跳至 [input] 页。
	in.jumper = nil
	in.jumperRect = rendering.Rect{}
	in.jumperLabelX, in.jumperSuffixX = 0, 0
	if in.props.ShowQuickJumper {
		const inputW = 44.0
		labelW := in.measureText("跳至") + in.r.ItemGap
		in.jumperLabelX = x + in.measureText("跳至")/2
		x += labelW
		jh := size - 2
		if jh < 16 {
			jh = 16
		}
		jy := (size - jh) / 2
		in.jumperRect = rendering.Rect{Min: rendering.Point{X: x, Y: jy}, Max: rendering.Point{X: x + inputW, Y: jy + jh}}
		x += inputW + in.r.ItemGap
		in.jumperSuffixX = x + in.measureText("页")/2
		x += in.measureText("页")
		ed := textinput.New()
		ed.OnChange = func() {
			s := strings.TrimSpace(ed.Text())
			if n, err := strconv.Atoi(s); err == nil && n >= 1 {
				in.gotoPage(n)
			}
		}
		in.jumper = textinput.NewInputBox(ed, inputW, jh, in.r.FontSize)
		in.jumper.SetOwnChrome(true)
		in.jumper.SetFace(in.ctx.Face)
		in.jumper.SetTextColor(in.r.Text.R, in.r.Text.G, in.r.Text.B, in.r.Text.A)
	}
	if len(in.items) > 0 || in.props.ShowTotal {
		x -= in.r.ItemGap
	}
	if x < 0 {
		x = 0
	}
	in.w = x
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("pagination-" + in.props.TrackID)
	canvas := rendering.NewAbsoluteBox(in.w, in.h)
	canvas.Place(in.face, 0, 0)
	if in.jumper != nil {
		canvas.Place(in.jumper, in.jumperRect.Min.X, in.jumperRect.Min.Y)
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID, Disabled: in.props.Disabled}, canvas)
	reg.OnTapAt = in.onTapAt
	reg.OnPointerForward = func(ev input.PointerEvent) {
		if in.jumper != nil {
			in.jumper.OnPointer(ev)
		}
	}
	in.region = reg
	in.outer = reg
}

// measureText measures one label width with the pagination face.
func (in *PaginationInstance) measureText(s string) float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(s)
}

// JumperFocusNode exposes the quick-jumper focus node for window registration.
func (in *PaginationInstance) JumperFocusNode() any {
	if in == nil || in.jumper == nil {
		return nil
	}
	return in.jumper.FocusNode()
}

// showTotalWidth measures the "共 N 条" prefix (showTotal).
func (in *PaginationInstance) showTotalWidth() float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(in.showTotalText()) + in.r.ItemGap
}

func (in *PaginationInstance) showTotalText() string {
	return LocaleText(in.ctx.Locale, "Pagination.totalText", "total", in.props.Total)
}

// onTapAt routes a click to a page item.
func (in *PaginationInstance) onTapAt(x, y float64) {
	if in.props.Disabled {
		return
	}
	// 每页条数切换 chip：循环 pageSizeOptions，触发 onShowSizeChange。
	if in.sizeChip.Max.X > in.sizeChip.Min.X && rectContains(in.sizeChip, x, y) {
		in.cyclePageSize()
		return
	}
	for _, it := range in.items {
		if !rectContains(it.rect, x, y) || it.disabled {
			continue
		}
		switch it.kind {
		case "prev":
			in.gotoPage(in.current - 1)
		case "next":
			in.gotoPage(in.current + 1)
		case "page":
			in.gotoPage(it.page)
		}
		return
	}
}

// cyclePageSize advances to the next pageSizeOption and fires onShowSizeChange.
func (in *PaginationInstance) cyclePageSize() {
	opts := in.props.PageSizeOptions
	if len(opts) == 0 {
		return
	}
	cur := PaginationPageSize(in.props)
	next := opts[0]
	for i, o := range opts {
		if o == cur {
			next = opts[(i+1)%len(opts)]
			break
		}
	}
	if !in.props.PageSizeSet {
		in.props.PageSize = next
		in.props.PageSizeSet = true
	}
	if in.props.OnShowSizeChange != nil {
		in.props.OnShowSizeChange(in.current, next)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(in.current, next)
	}
	in.refresh()
}

func (in *PaginationInstance) gotoPage(pg int) {
	pages := PaginationPageCount(in.props)
	if pg < 1 {
		pg = 1
	}
	if pg > pages {
		pg = pages
	}
	if pg == in.current {
		return
	}
	if !in.props.CurrentSet {
		in.current = pg
	}
	if in.props.OnChange != nil {
		in.props.OnChange(pg, PaginationPageSize(in.props))
	}
	in.refresh()
}

// paint draws the page items（官方：页码项白底+选中主色描边；prev/next 无边框图标）。
func (in *PaginationInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if in.props.ShowTotal {
		txt := in.showTotalText()
		probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		tw := probe.MeasureWidth(txt)
		in.paintText(pc, txt, tw/2, r.FontSize, r.Text)
	}
	for i, it := range in.items {
		if i < len(in.customItems) && in.customItems[i] {
			continue
		}
		rc := it.rect
		w := rc.Max.X - rc.Min.X
		switch it.kind {
		case "prev", "next":
			icon := "left"
			if it.kind == "next" {
				icon = "right"
			}
			col := r.Text
			if it.disabled {
				col = r.TextDisabled
			}
			gs := 12.0
			if prim.IsKnownAntdIcon(icon, "outlined") {
				pc.Save()
				pc.Translate(rc.Min.X+(w-gs)/2, rc.Min.Y+(in.h-gs)/2)
				prim.PaintAntdIcon(pc, gs, icon, "outlined", col, col, false)
				pc.RestoreCanvas()
			} else {
				lbl := "‹"
				if it.kind == "next" {
					lbl = "›"
				}
				in.paintText(pc, lbl, rc.Min.X+w/2, r.FontSize, col)
			}
		case "ellipsis":
			in.paintText(pc, "•••", rc.Min.X+w/2, r.FontSize, r.Text)
		default: // page
			rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, in.h, r.Radius, r.ItemBg.R, r.ItemBg.G, r.ItemBg.B, r.ItemBg.A)
			if it.active {
				rendering.StrokeRoundRect(pc, rc.Min.X, rc.Min.Y, w, in.h, r.Radius, 1, r.ItemActiveColor.R, r.ItemActiveColor.G, r.ItemActiveColor.B, r.ItemActiveColor.A)
			}
			col := r.Text
			if it.active {
				col = r.ItemActiveColor
			}
			in.paintText(pc, it.label, rc.Min.X+w/2, r.FontSize, col)
		}
	}
	if in.sizeChip.Max.X > in.sizeChip.Min.X {
		rc := in.sizeChip
		w := rc.Max.X - rc.Min.X
		rendering.StrokeRoundRect(pc, rc.Min.X, rc.Min.Y, w, in.h, r.Radius, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		txt := strconv.Itoa(PaginationPageSize(in.props)) + " 条/页"
		in.paintText(pc, txt, rc.Min.X+w/2, r.FontSize, r.Text)
	}
	if in.jumper != nil {
		in.paintText(pc, "跳至", in.jumperLabelX, r.FontSize, r.Text)
		in.paintText(pc, "页", in.jumperSuffixX, r.FontSize, r.Text)
	}
}

// paintText centers text horizontally at cx (vertical center in.h/2).
func (in *PaginationInstance) paintText(pc *rendering.PaintContext, text string, cx, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	tw := probe.MeasureWidth(text)
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, cx-tw/2, in.h/2-th/2)
}

// Outer returns the render root.
func (in *PaginationInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *PaginationInstance) updateProps(p PaginationProps) {
	in.props = p
	if p.CurrentSet {
		in.current = p.Current
	}
	in.refresh()
}
