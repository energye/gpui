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

// list_render.go — List 实例（header + items + footer）。分割线 / 边框 / 尺寸 /
// 网格列。itemLayout vertical 时 title 与 description 上下排。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// ListInstance owns one mounted List render tree.
type ListInstance struct {
	props ListProps
	ctx   ScopeCtx
	r     ListResolved
	face  *rendering.RenderBox
	outer rendering.RenderObject
	w, h  float64
}

// BuildList constructs one List render subtree.
func BuildList(ctx ScopeCtx, p ListProps) *ListInstance {
	c := ctx.Normalize()
	in := &ListInstance{props: p, ctx: c, r: ResolveList(c.Theme, p)}
	in.refresh()
	return in
}

// ItemCount reports the item count (facts).
func (in *ListInstance) ItemCount() int { return len(in.props.Items) }

// Size reports the list edges.
func (in *ListInstance) Size() (float64, float64) { return in.w, in.h }

func (in *ListInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 400
}

// refresh rebuilds the paint face + size.
func (in *ListInstance) refresh() {
	in.r = ResolveList(in.ctx.Theme, in.props)
	in.w = in.width()
	h := 0.0
	if in.props.Header != "" {
		h += in.r.ItemHeight
	}
	// 网格列：column>1 时行高按每行 ceil(n/col) 计。
	col := in.props.GridColumn
	if col <= 0 {
		col = 1
	}
	rows := (len(in.props.Items) + col - 1) / col
	h += float64(rows) * in.r.ItemHeight
	if len(in.props.Items) == 0 {
		h += in.r.ItemHeight
	}
	footerH := in.r.ItemHeight
	if ListSplit(in.props) {
		footerH -= in.r.SplitLine
	}
	if in.props.Footer != "" {
		h += footerH
	}
	if in.props.LoadMore != "" {
		h += in.r.ItemHeight
	}
	in.h = h
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("list-" + in.props.TrackID)
	in.outer = in.face
}

// paint draws header + items + footer.
func (in *ListInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	// loading：加载态画骨架占位（灰条）。
	if in.props.Loading {
		y := 0.0
		for i := 0; i < 3; i++ {
			rendering.FillRect(pc, r.ItemPadH, y+r.ItemPadV+4, size.Width-r.ItemPadH*2, r.FontSize, r.DescColor.R, r.DescColor.G, r.DescColor.B, r.DescColor.A*0.2)
			y += r.ItemHeight
		}
		return
	}
	bordered := in.props.Bordered
	y := 0.0
	// header。
	if in.props.Header != "" {
		rendering.FillRect(pc, 0, y, size.Width, r.ItemHeight, r.HeaderBg.R, r.HeaderBg.G, r.HeaderBg.B, r.HeaderBg.A)
		in.paintText(pc, in.props.Header, r.ItemPadH, y+r.ItemHeight/2-r.FontSize/2, r.FontSize, r.Text)
		y += r.ItemHeight
		if ListSplit(in.props) {
			rendering.FillRect(pc, 0, y-1, size.Width, 1, r.Split.R, r.Split.G, r.Split.B, r.Split.A)
		}
	}
	// items。
	col := in.props.GridColumn
	if col <= 0 {
		col = 1
	}
	// gutter：网格列间距。
	gutter := in.props.GridGutter
	cellW := (size.Width - gutter*float64(col-1)) / float64(col)
	itemH := r.ItemHeight
	if len(in.props.Items) == 0 {
		in.paintText(pc, ListEmptyText(in.props, in.ctx.Locale), r.ItemPadH, y+itemH/2-r.FontSize/2, r.FontSize, r.DescColor)
		y += itemH
	}
	for i, it := range in.props.Items {
		cx := float64(i%col) * (cellW + gutter)
		cy := y + float64(i/col)*itemH
		in.paintItem(pc, it, cx, cy, cellW, itemH)
		// 分割线（非网格时逐项）。
		if col == 1 && ListSplit(in.props) && i < len(in.props.Items)-1 {
			rendering.FillRect(pc, 0, cy+itemH-1, size.Width, 1, r.Split.R, r.Split.G, r.Split.B, r.Split.A)
		}
	}
	if len(in.props.Items) > 0 {
		y += float64(rowsOf(len(in.props.Items), col)) * itemH
	}
	// loadMore。
	if in.props.LoadMore != "" {
		in.paintText(pc, in.props.LoadMore, r.ItemPadH, y+itemH/2-r.FontSize/2, r.FontSize, r.DescColor)
		y += itemH
	}
	// footer。
	if in.props.Footer != "" {
		footerH := r.ItemHeight
		if ListSplit(in.props) {
			footerH -= r.SplitLine
		}
		rendering.FillRect(pc, 0, y, size.Width, footerH, r.FooterBg.R, r.FooterBg.G, r.FooterBg.B, r.FooterBg.A)
		in.paintText(pc, in.props.Footer, r.ItemPadH, y+footerH/2-r.FontSize/2, r.FontSize, r.Text)
	}
	// 边框。
	if bordered {
		radius := 0.0
		if bordered {
			radius = r.Radius
		}
		rendering.StrokeRectBorder(pc, 0, 0, size.Width, size.Height, radius, r.SplitLine, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
	}
}

func (in *ListInstance) paintItem(pc *rendering.PaintContext, it ListItem, x, y, w, h float64) {
	r := in.r
	cx := x + r.ItemPadH + 8
	// avatar 占位。
	if it.Avatar {
		rendering.FillCircle(pc, cx+12, y+h/2, 12, r.DescColor.R, r.DescColor.G, r.DescColor.B, r.DescColor.A*0.4)
		cx += 32
	}
	// 标题 + 描述（vertical 上下排 / horizontal 描述在标题右侧）。
	if in.props.ItemLayout == "vertical" {
		in.paintText(pc, it.Title, cx, y+r.ItemPadV, r.FontSize, r.Text)
		if it.Description != "" {
			in.paintText(pc, it.Description, cx, y+r.ItemPadV+r.FontSize+2, r.DescFontSize, r.DescColor)
		}
	} else {
		in.paintText(pc, it.Title, cx, y+h/2-r.FontSize/2, r.FontSize, r.Text)
		if it.Description != "" {
			tw := in.measure(it.Title, r.FontSize)
			in.paintText(pc, it.Description, cx+tw+12, y+h/2-r.DescFontSize/2, r.DescFontSize, r.DescColor)
		}
	}
	// extra（右侧）。
	if it.Extra != "" {
		ew := in.measure(it.Extra, r.FontSize)
		in.paintText(pc, it.Extra, x+w-r.ItemPadH-ew, y+h/2-r.FontSize/2, r.FontSize, r.DescColor)
	}
	// actions：项底部操作链接（horizontal 行尾 / 竖直行末）。
	if len(it.Actions) > 0 {
		ax := cx
		for _, act := range it.Actions {
			in.paintText(pc, act, ax, y+h-r.ItemPadV-r.DescFontSize, r.DescFontSize, r.DescColor)
			ax += in.measure(act, r.DescFontSize) + 12
		}
	}
}

func rowsOf(n, col int) int { return (n + col - 1) / col }

func (in *ListInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *ListInstance) measure(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

// Outer returns the render root.
func (in *ListInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *ListInstance) updateProps(p ListProps) {
	in.props = p
	in.refresh()
}
