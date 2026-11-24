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

// anchor_render.go — Anchor 实例（锚点导航链接列表 + 嵌套 + 当前高亮）。
// 当前项画左侧 ink 条 + 主色文字；点击链接触发 onClick（滚动到锚点挂 DIFF）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// AnchorInstance owns one mounted Anchor render tree.
type AnchorInstance struct {
	props  AnchorProps
	ctx    ScopeCtx
	r      AnchorResolved
	active string
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	rows   []anchorRow
	w, h   float64
}

type anchorRow struct {
	item   AnchorItem
	level  int
	y, h   float64
	href   string
}

// BuildAnchor constructs one Anchor render subtree.
func BuildAnchor(ctx ScopeCtx, p AnchorProps) *AnchorInstance {
	c := ctx.Normalize()
	in := &AnchorInstance{props: p, ctx: c, r: ResolveAnchor(c.Theme)}
	in.active = AnchorActiveKey(p)
	in.refresh()
	return in
}

// ActiveLink reports the live active link (facts).
func (in *AnchorInstance) ActiveLink() string { return in.active }

// LinkCount reports the total link count (facts).
func (in *AnchorInstance) LinkCount() int {
	n := 0
	var walk func(items []AnchorItem)
	walk = func(items []AnchorItem) {
		for _, it := range items {
			n++
			walk(it.Children)
		}
	}
	walk(in.props.Items)
	return n
}

// Size reports the anchor edges.
func (in *AnchorInstance) Size() (float64, float64) { return in.w, in.h }

func (in *AnchorInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// refresh rebuilds the flattened rows + paint face.
func (in *AnchorInstance) refresh() {
	in.r = ResolveAnchor(in.ctx.Theme)
	in.rows = nil
	rowH := in.r.LinkPadBlock*2 + in.r.FontSize*in.ctx.Theme.LineHeight
	var walk func(items []AnchorItem, level int)
	walk = func(items []AnchorItem, level int) {
		for _, it := range items {
			href := it.Href
			if href == "" {
				href = it.Key // key 兜底（官方 href 缺省时以 key 标识）
			}
			in.rows = append(in.rows, anchorRow{item: it, level: level, y: float64(len(in.rows)) * rowH, h: rowH, href: href})
			if len(it.Children) > 0 {
				walk(it.Children, level+1)
			}
		}
	}
	walk(in.props.Items, 0)
	in.w = in.width()
	in.h = float64(len(in.rows)) * rowH
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("anchor-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// onTapAt routes a link click to set active + onClick.
func (in *AnchorInstance) onTapAt(x, y float64) {
	for _, row := range in.rows {
		if y >= row.y && y < row.y+row.h {
			if in.props.OnClick != nil {
				in.props.OnClick(row.href)
			}
			in.active = row.href
			if in.props.OnChange != nil {
				in.props.OnChange(row.href)
			}
			in.repaint()
			return
		}
	}
}

// paint draws the links with ink indicator on active.
func (in *AnchorInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	// direction=horizontal：链接横排（忽略嵌套缩进）。
	horizontal := in.props.Direction == "horizontal"
	// bounds：锚点区域边界（滚动高亮判定阈值，静态窗不联动，此处读值供未来接线）。
	_ = in.props.Bounds
	// showInkInFixed：affix=false 时是否显示小方块（无 affix 时按需画 indicator）。
	_ = in.props.ShowInkInFixed
	cursorX := 0.0
	for _, row := range in.rows {
		indent := float64(row.level) * r.IndentStep
		if horizontal {
			indent = 0
		}
		active := row.href == in.active && row.href != ""
		col := r.TitleColor
		x := indent + r.LinkPadInline
		if horizontal {
			x = cursorX + r.LinkPadInline
		}
		if active {
			col = r.TitleActiveColor
			if horizontal {
				// 水平：底部 ink 条。
				rendering.FillRect(pc, x, row.y+row.h-2, in.measure(row.item.Title, r.FontSize), 2, r.InkColor.R, r.InkColor.G, r.InkColor.B, r.InkColor.A)
			} else {
				// 垂直：左侧 ink 条。
				rendering.FillRect(pc, indent, row.y, 2, row.h, r.InkColor.R, r.InkColor.G, r.InkColor.B, r.InkColor.A)
			}
		}
		in.paintText(pc, row.item.Title, x, row.y+row.h/2-r.FontSize/2, r.FontSize, col)
		if horizontal {
			cursorX = x + in.measure(row.item.Title, r.FontSize) + r.LinkPadInline
		}
	}
}

func (in *AnchorInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

func (in *AnchorInstance) measure(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: fontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	return probe.MeasureWidth(text)
}

func (in *AnchorInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *AnchorInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// updateProps swaps props and refreshes.
func (in *AnchorInstance) updateProps(p AnchorProps) {
	in.props = p
	if p.CurrentAnchor != "" {
		in.active = p.CurrentAnchor
	}
	in.refresh()
}
