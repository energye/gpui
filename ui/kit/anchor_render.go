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
	win    *Window
}

type anchorRow struct {
	item  AnchorItem
	level int
	y, h  float64
	href  string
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

// SetWindow wires page scrolling for click/scrollspy.
func (in *AnchorInstance) SetWindow(w *Window) { in.win = w }

// updateScroll recomputes the active link from page scroll and tracked targets.
func (in *AnchorInstance) updateScroll(y float64) {
	if in.props.CurrentAnchor != "" || in.win == nil {
		return
	}
	rects := TrackedRects(in.win.RootNode())
	offset := AnchorTargetOffset(in.props)
	targets := make([]AnchorScrollTarget, 0, len(in.rows))
	for _, row := range in.rows {
		id := AnchorTargetID(row.item)
		if rc, ok := rects[id]; ok && id != "" {
			targets = append(targets, AnchorScrollTarget{Href: row.href, Y: rc.Min.Y})
		}
	}
	next := AnchorScrollActive(y, offset, in.props.Bounds, targets)
	if next == in.active {
		return
	}
	in.active = next
	in.repaint()
	if in.props.OnChange != nil {
		in.props.OnChange(next)
	}
}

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
	lineH := in.r.FontSize * in.ctx.Theme.LineHeight
	var walk func(items []AnchorItem, level int)
	walk = func(items []AnchorItem, level int) {
		padBlock := in.r.LinkPadBlock
		if level > 0 {
			padBlock = in.r.SecondaryPadBlock
		}
		for _, it := range items {
			href := it.Href
			if href == "" {
				href = it.Key // key 兜底（官方 href 缺省时以 key 标识）
			}
			h := padBlock*2 + lineH
			if len(it.Children) > 0 {
				h += in.r.TitleMarginBlock
			}
			y := 0.0
			if in.props.Direction != "horizontal" {
				if n := len(in.rows); n > 0 {
					prev := in.rows[n-1]
					y = prev.y + prev.h
				}
			}
			in.rows = append(in.rows, anchorRow{item: it, level: level, y: y, h: h, href: href})
			if len(it.Children) > 0 {
				walk(it.Children, level+1)
			}
		}
	}
	walk(in.props.Items, 0)
	in.w = in.width()
	in.h = 0
	if n := len(in.rows); n > 0 {
		if in.props.Direction == "horizontal" {
			in.h = in.rows[0].h
		} else {
			last := in.rows[n-1]
			in.h = last.y + last.h
		}
	}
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
			target := row.item.Target
			if target == "" {
				target = in.props.Target
			}
			replace := row.item.Replace || in.props.Replace
			if in.props.OnNavigate != nil {
				in.props.OnNavigate(row.href, target, replace)
			}
			if in.props.OnClick != nil {
				in.props.OnClick(row.href)
			}
			if in.win != nil {
				in.win.ScrollToTracked(AnchorTargetID(row.item), AnchorTargetOffset(in.props))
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

// paint draws links with the official vertical line / horizontal underline and
// the active ink bar (2px primary) plus primary text.
func (in *AnchorInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	horizontal := in.props.Direction == "horizontal"
	if horizontal {
		// 水平：底部 1px 分隔线；链接横排（首个左内距 0，其余 padding）。
		rendering.FillRect(pc, 0, size.Height-1, size.Width, 1, r.LineColor.R, r.LineColor.G, r.LineColor.B, r.LineColor.A)
		cursor := 0.0
		for i, row := range in.rows {
			active := row.href == in.active && row.href != ""
			col := r.TitleColor
			if active {
				col = r.TitleActiveColor
			}
			tw := in.measure(row.item.Title, r.FontSize)
			in.paintText(pc, row.item.Title, cursor, row.h/2-r.FontSize*in.ctx.Theme.LineHeight/2, r.FontSize, col)
			if active && (!AnchorAffix(in.props) || in.props.ShowInkInFixed) {
				rendering.FillRect(pc, cursor, row.h-1-0, tw, r.LineWidth, r.InkColor.R, r.InkColor.G, r.InkColor.B, r.InkColor.A)
			}
			cursor += tw
			if i != len(in.rows)-1 {
				cursor += r.LinkPadInline
			}
		}
		return
	}
	// 垂直：左侧 2px 分隔线贯穿全高。
	rendering.FillRect(pc, 0, 0, r.LineWidth, size.Height, r.LineColor.R, r.LineColor.G, r.LineColor.B, r.LineColor.A)
	for _, row := range in.rows {
		indent := float64(row.level) * r.IndentStep
		active := row.href == in.active && row.href != ""
		col := r.TitleColor
		if active {
			col = r.TitleActiveColor
			// 官方：affix 固定时 ink 隐藏，showInkInFixed 才显示。
			if !AnchorAffix(in.props) || in.props.ShowInkInFixed {
				rendering.FillRect(pc, 0, row.y, r.LineWidth, row.h, r.InkColor.R, r.InkColor.G, r.InkColor.B, r.InkColor.A)
			}
		}
		in.paintText(pc, row.item.Title, r.LineWidth+r.LinkPadInline+indent, row.y+(row.h-r.FontSize*in.ctx.Theme.LineHeight)/2, r.FontSize, col)
	}
}

func (in *AnchorInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
}

func (in *AnchorInstance) measure(text string, fontSize float64) float64 {
	return measureKitText(in.ctx, text, fontSize, 400)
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
