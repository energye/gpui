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
	w, h      float64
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
	for _, it := range in.props.Items {
		widths = append(widths, probe.MeasureWidth(it.Title))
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
		total += w + in.r.PaddingXXS*2
		if i < n-1 {
			total += sepW + in.r.SeparatorMargin*2
		}
	}
	in.w, in.h = total, h
	in.face = prim.NewCustomPaint(total, h, in.paint, true, nil)
	in.face.SetDebugName("breadcrumb-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// onTapAt routes a click to the crumb under the point.
func (in *BreadcrumbInstance) onTapAt(x, y float64) {
	for i, rc := range in.itemRects {
		if rectContains(rc, x, y) {
			if i < len(in.props.Items) && in.props.Items[i].OnClick != nil {
				in.props.Items[i].OnClick()
			}
			return
		}
	}
}

// paint draws items + separators.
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
		// 自定义分隔符项（type=separator）：该项整体渲染成分隔符。
		if it.IsSeparator {
			sw := in.r.FontSize * 2
			in.paintText(pc, it.Title, x+in.r.SeparatorMargin, in.h/2, r.FontSize, r.SeparatorColor)
			x += sw + r.SeparatorMargin*2
			continue
		}
		w := widths[i] + r.PaddingXXS*2
		col := r.ItemColor
		if i == n-1 {
			col = r.LastItemColor
		}
		// 有 href/path 的项为可导航链接（hover 色语义，静态取 linkColor 基准）。
		if it.Href != "" || it.Path != "" {
			col = r.LinkColor
		}
		txt := it.Title
		if in.props.ItemRender != nil {
			txt = in.props.ItemRender(it)
		}
		in.paintText(pc, txt, x+r.PaddingXXS, in.h/2, r.FontSize, col)
		// 带 menu 的项追加下拉标记（dropdownIcon 开关控制）。
		if it.Menu && in.props.DropdownIcon {
			in.paintText(pc, "▾", x+w, in.h/2, in.r.IconFontSize, col)
			w += in.r.IconFontSize
		}
		in.itemRects = append(in.itemRects, rendering.Rect{
			Min: rendering.Point{X: x, Y: 0},
			Max: rendering.Point{X: x + w, Y: in.h},
		})
		x += w
		if i < n-1 {
			scol := r.SeparatorColor
			in.paintText(pc, sep, x+r.SeparatorMargin, in.h/2, r.FontSize, scol)
			x += sepW + r.SeparatorMargin*2
		}
	}
}

func (in *BreadcrumbInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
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
