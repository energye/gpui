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

// breadcrumb_render.go — Breadcrumb 实例（面包屑列表 + separator 分隔符）。
// 横向排列：项 + 分隔符交替；末项为当前页（colorText），其余 colorTextDescription；
// 点击项命中区触发 onClick（可导航项）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// BreadcrumbInstance owns one mounted Breadcrumb render tree.
type BreadcrumbInstance struct {
	props  BreadcrumbProps
	ctx    ScopeCtx
	r      BreadcrumbResolved
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	// 每项命中矩形（paint 时按布局累计写入）。
	itemRects []rendering.Rect
	// custom itemRender Widget 的预留宽度/命中矩形（state 层测量/组合）.
	itemW      map[int]float64
	customRect map[int]rendering.Rect
	w, h       float64
	// dropdown menu（官方 menu + dropdownIcon）.
	popups    *PopupRegistry
	popupID   string
	openMenu  int
	viewportW float64
	viewportH float64
	scroll    float64
	outerRO   rendering.RenderObject
}

// BuildBreadcrumb constructs one Breadcrumb render subtree.
func BuildBreadcrumb(ctx ScopeCtx, p BreadcrumbProps) *BreadcrumbInstance {
	c := ctx.Normalize()
	in := &BreadcrumbInstance{props: p, ctx: c, r: ResolveBreadcrumb(c.Theme)}
	in.refresh()
	return in
}

// ItemCount reports the crumb count (facts).
func (in *BreadcrumbInstance) ItemCount() int { return len(in.props.Items) }

// SetWindow wires the popup host for dropdown menus.
func (in *BreadcrumbInstance) SetWindow(w *Window) {
	if w == nil {
		return
	}
	in.popups = w.Popups()
	if a, b := w.Size(); a > 0 && b > 0 {
		in.viewportW, in.viewportH = float64(a), float64(b)
	}
	in.scroll = w.PageScrollY()
}

// displayText appends the dropdown caret for menu crumbs.
func (in *BreadcrumbInstance) displayText(it BreadcrumbItem) string {
	t := in.itemText(it)
	if it.Menu != nil && in.props.DropdownIcon {
		return t + " ▾"
	}
	return t
}

// SeparatorText reports the resolved separator (facts).
func (in *BreadcrumbInstance) SeparatorText() string { return BreadcrumbSeparator(in.props) }

// Size reports the breadcrumb edges.
func (in *BreadcrumbInstance) Size() (float64, float64) { return in.w, in.h }

// measure computes item widths + total width.
func (in *BreadcrumbInstance) measure() (widths []float64, sepW, h float64) {
	r := in.r
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	sep := BreadcrumbSeparator(in.props)
	sepW = probe.MeasureWidth(sep)
	for i, it := range in.props.Items {
		if w, ok := in.itemW[i]; ok {
			widths = append(widths, w)
		} else {
			widths = append(widths, probe.MeasureWidth(in.displayText(it)))
		}
	}
	h = r.FontSize * in.ctx.Theme.LineHeight
	return
}

// refresh rebuilds the paint face + hit rects.
func (in *BreadcrumbInstance) refresh() {
	in.r = ResolveBreadcrumb(in.ctx.Theme)
	widths, sepW, h := in.measure()
	total := 0.0
	n := len(in.props.Items)
	for i, w := range widths {
		total += w
		if i < n-1 {
			total += sepW + in.r.SeparatorMargin*2
		}
	}
	in.w, in.h = total, h
	in.customRect = map[int]rendering.Rect{}
	x := 0.0
	for i, w := range widths {
		if _, ok := in.props.itemWidget(i); ok {
			in.customRect[i] = rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + w, Y: h}}
		}
		x += w
		if i < n-1 {
			x += sepW + in.r.SeparatorMargin*2
		}
	}
	in.face = prim.NewCustomPaint(total, h, in.paint, true, nil)
	in.face.SetDebugName("breadcrumb-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
	in.outerRO = reg
}

// onTapAt routes a click to the crumb under the point.
func (in *BreadcrumbInstance) onTapAt(x, y float64) {
	for i, rc := range in.itemRects {
		if rectContains(rc, x, y) {
			if i < len(in.props.Items) {
				it := in.props.Items[i]
				if it.Menu != nil {
					in.toggleMenu(i)
				} else if it.OnClick != nil {
					it.OnClick()
				} else if it.Href != "" || it.Path != "" {
					// 可导航项（href/path 作为链接标识；桌面无浏览器导航）。
				}
			}
			return
		}
	}
}

// paint draws items + separators（官方：条目 = 文字宽，分隔符左右 marginXS）。
func (in *BreadcrumbInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	widths, sepW, _ := in.measure()
	sep := BreadcrumbSeparator(in.props)
	in.itemRects = in.itemRects[:0]
	x := 0.0
	n := len(in.props.Items)
	for i, it := range in.props.Items {
		if it.IsSeparator {
			// 独立分隔符项（type=separator）：按分隔符绘制（左右 marginXS）。
			tw := in.textWidth(it.Title)
			in.paintText(pc, in.itemText(it), x+r.SeparatorMargin, (in.h-r.FontSize*in.ctx.Theme.LineHeight)/2, r.FontSize, r.SeparatorColor)
			x += tw + r.SeparatorMargin*2
			continue
		}
		w := widths[i]
		col := r.ItemColor
		if i == n-1 {
			col = r.LastItemColor
		}
		if _, custom := in.props.itemWidget(i); !custom {
			in.paintText(pc, in.displayText(it), x, (in.h-r.FontSize*in.ctx.Theme.LineHeight)/2, r.FontSize, col)
		}
		in.itemRects = append(in.itemRects, rendering.Rect{Min: rendering.Point{X: x, Y: 0}, Max: rendering.Point{X: x + w, Y: in.h}})
		x += w
		if i < n-1 {
			in.paintText(pc, sep, x+r.SeparatorMargin, (in.h-r.FontSize*in.ctx.Theme.LineHeight)/2, r.FontSize, r.SeparatorColor)
			x += sepW + r.SeparatorMargin*2
		}
	}
}

// toggleMenu opens/closes one crumb dropdown.
func (in *BreadcrumbInstance) toggleMenu(index int) {
	if in.openMenu == index {
		in.closeMenu()
		return
	}
	in.openMenu = index
	in.syncPopup()
}

func (in *BreadcrumbInstance) closeMenu() {
	if in.openMenu >= 0 && in.popups != nil {
		in.popups.Clear(in.popupID)
	}
	in.openMenu = -1
}

// syncPopup registers the dropdown menu content through PopupHost.
func (in *BreadcrumbInstance) syncPopup() {
	if in.popups == nil || in.openMenu < 0 || in.openMenu >= len(in.props.Items) {
		return
	}
	it := in.props.Items[in.openMenu]
	if it.Menu == nil || in.outerRO == nil {
		in.closeMenu()
		return
	}
	rect, ok := in.itemRect(in.openMenu)
	if !ok {
		return
	}
	menuW := 160.0
	mp := MenuProps{Items: it.Menu.Items, Mode: MenuModeVertical, Theme: "light", Popup: true, Width: menuW}
	if it.Menu.OnClick != nil {
		mp.OnClick = func(mi MenuItem) {
			it.Menu.OnClick(mi)
			in.closeMenu()
		}
	}
	tmp := BuildMenu(in.ctx, mp)
	_, mh := tmp.Size()
	abs := AbsRenderRect(in.outerRO)
	anchor := rendering.NewRect(abs.Min.X+rect.Min.X, abs.Min.Y, rect.Max.X-rect.Min.X, rect.Max.Y-rect.Min.Y)
	in.popupID = in.props.TrackID + ".menu"
	content := Padding(EdgeInsets{Top: in.r.SeparatorMargin}, Menu(mp))
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: menuW, Height: mh + in.r.SeparatorMargin, Placement: overlay.BottomLeft, Gap: 0,
		Content: content, OnDismiss: in.closeMenu,
	})
}

// itemRect returns one crumb's local rect after layout.
func (in *BreadcrumbInstance) itemRect(index int) (rendering.Rect, bool) {
	if index < 0 || index >= len(in.itemRects) {
		return rendering.Rect{}, false
	}
	return in.itemRects[index], true
}

// itemWidget resolves one custom itemRender Widget slot.
func (p BreadcrumbProps) itemWidget(index int) (Widget, bool) {
	if p.ItemRenderWidget == nil || index < 0 || index >= len(p.Items) || p.Items[index].IsSeparator {
		return nil, false
	}
	w := p.ItemRenderWidget(p.Items[index], index)
	return w, w != nil
}

// SetItemWidgetWidths reserves measured custom item widths.
func (in *BreadcrumbInstance) SetItemWidgetWidths(widths map[int]float64) {
	if len(widths) == len(in.itemW) {
		same := true
		for k, v := range widths {
			if in.itemW[k] != v {
				same = false
				break
			}
		}
		if same {
			return
		}
	}
	in.itemW = widths
	in.refresh()
}

// ItemWidgetRect reports one custom item slot rect.
func (in *BreadcrumbInstance) ItemWidgetRect(index int) (rendering.Rect, bool) {
	rc, ok := in.customRect[index]
	return rc, ok
}

// itemText applies itemRender over the raw title (official itemRender).
func (in *BreadcrumbInstance) itemText(it BreadcrumbItem) string {
	if in.props.ItemRender != nil {
		return in.props.ItemRender(it)
	}
	return it.Title
}

// textWidth measures one run of crumb/separator text.
func (in *BreadcrumbInstance) textWidth(s string) float64 {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(s)
}

func (in *BreadcrumbInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	paintKitTextCentered(pc, in.ctx, text, x, cy, fontSize, col)
}

// Outer returns the render root.
func (in *BreadcrumbInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *BreadcrumbInstance) updateProps(p BreadcrumbProps) {
	in.props = p
	in.refresh()
}
