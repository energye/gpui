//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// popconfirm_render.go — Popconfirm 实例（气泡：图标+title+description+
// 取消/确认按钮）。确认/取消按钮命中区走 OnTapAt 分区。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// PopconfirmInstance owns one mounted Popconfirm render tree.
type PopconfirmInstance struct {
	props  PopconfirmProps
	ctx    ScopeCtx
	r      PopoverResolved
	open   bool
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	bubbleW, bubbleH float64
	// 按钮区几何（paint + 命中共用）。
	cancelRect, okRect rendering.Rect
}

// BuildPopconfirm constructs one Popconfirm render subtree.
func BuildPopconfirm(ctx ScopeCtx, p PopconfirmProps) *PopconfirmInstance {
	c := ctx.Normalize()
	in := &PopconfirmInstance{props: p, ctx: c}
	in.r = ResolvePopover(c.Theme, PopoverProps{Placement: p.Placement, Wireframe: false})
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// IsOpen reports the bubble state.
func (in *PopconfirmInstance) IsOpen() bool { return in.open }

// SetOpen flips the bubble.
func (in *PopconfirmInstance) SetOpen(o bool) {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(o)
		}
		return
	}
	in.open = o
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(o)
	}
	in.repaint()
}

func (in *PopconfirmInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the bubble face + button geometry.
func (in *PopconfirmInstance) refresh() {
	in.r = ResolvePopover(in.ctx.Theme, PopoverProps{Placement: in.props.Placement})
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.ContentFontSize, Weight: 400}, Seed: in.ctx.Theme})
	titleW := probe.MeasureWidth(in.props.Title)
	descW := probe.MeasureWidth(in.props.Description)
	w := titleW
	if descW > w {
		w = descW
	}
	// 按钮区宽（取消+确认）。
	btnW := 0.0
	showCancel := PopconfirmShowCancel(in.props)
	if showCancel {
		btnW += probe.MeasureWidth(in.props.CancelText) + 24 + 8
	}
	btnW += probe.MeasureWidth(in.props.OkText) + 24
	if btnW > w {
		w = btnW
	}
	if w < 200 {
		w = 200
	}
	in.bubbleW = w + in.r.PadH*2
	lineH := in.r.ContentFontSize * in.ctx.Theme.LineHeight
	titleH := 0.0
	if in.props.Title != "" {
		titleH = lineH
	}
	descH := 0.0
	if in.props.Description != "" {
		descH = lineH + 4
	}
	btnH := 32.0 + 12
	in.bubbleH = in.r.InnerPadding*2 + titleH + descH + btnH

	// 按钮矩形（底部右对齐）。
	by := in.bubbleH - in.r.InnerPadding - 32
	okW := probe.MeasureWidth(in.props.OkText) + 24
	okX := in.bubbleW - in.r.PadH - okW
	in.okRect = rendering.Rect{Min: rendering.Point{X: okX, Y: by}, Max: rendering.Point{X: okX + okW, Y: by + 32}}
	if showCancel {
		canW := probe.MeasureWidth(in.props.CancelText) + 24
		canX := okX - 8 - canW
		in.cancelRect = rendering.Rect{Min: rendering.Point{X: canX, Y: by}, Max: rendering.Point{X: canX + canW, Y: by + 32}}
	}

	in.face = prim.NewCustomPaint(in.bubbleW, in.bubbleH, in.paintBubble, true, nil)
	in.face.SetDebugName("popconfirm-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if !in.props.OpenSet {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes confirm/cancel button clicks.
func (in *PopconfirmInstance) onTapAt(x, y float64) {
	if rectContains(in.okRect, x, y) {
		if in.props.OnConfirm != nil {
			in.props.OnConfirm()
		}
		in.SetOpen(false)
		return
	}
	if PopconfirmShowCancel(in.props) && rectContains(in.cancelRect, x, y) {
		if in.props.OnCancel != nil {
			in.props.OnCancel()
		}
		in.SetOpen(false)
	}
}

// paintBubble draws icon + title + description + buttons.
func (in *PopconfirmInstance) paintBubble(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	lineH := r.ContentFontSize * in.ctx.Theme.LineHeight
	y := r.InnerPadding
	x := r.PadH
	// 图标（左，警示色占位）。
	if in.props.Icon != "" {
		rendering.FillRect(pc, x, y+2, 14, 14, 0.98, 0.73, 0.01, 1)
		x += 14 + 8
	}
	// title。
	if in.props.Title != "" {
		lbl := prim.NewLabel(prim.LabelProps{Text: in.props.Title, Style: prim.TextStyle{FontSize: r.ContentFontSize, Color: r.TitleColor, HasColor: true, Weight: 600}, Seed: in.ctx.Theme})
		lbl.SetOffset(rendering.Point{X: x, Y: y})
		lbl.Paint(pc)
		y += lineH
	}
	// description。
	if in.props.Description != "" {
		lbl := prim.NewLabel(prim.LabelProps{Text: in.props.Description, Style: prim.TextStyle{FontSize: r.ContentFontSize, Color: r.ContentColor, HasColor: true, Weight: 400}, Seed: in.ctx.Theme})
		lbl.SetOffset(rendering.Point{X: r.PadH, Y: y + 4})
		lbl.Paint(pc)
	}
	// 取消按钮（默认样式）。
	if PopconfirmShowCancel(in.props) {
		in.paintButton(pc, in.cancelRect, in.props.CancelText, r.ContentColor, theme.RGBA(0, 0, 0, 0), r.Border)
	}
	// 确认按钮（okType=primary 默认；default 用描边样式）。
	if in.props.OkType == "default" {
		in.paintButton(pc, in.okRect, in.props.OkText, r.ContentColor, theme.RGBA(0,0,0,0), r.Border)
	} else {
		in.paintButton(pc, in.okRect, in.props.OkText, theme.Hex("#ffffff"), in.ctx.Theme.ColorPrimary, in.ctx.Theme.ColorPrimary)
	}
}

// paintButton draws one button rect + centered label.
func (in *PopconfirmInstance) paintButton(pc *rendering.PaintContext, rc rendering.Rect, text string, fg, bg, border theme.Color) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	if bg.A > 0 {
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, in.r.Radius-2, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 {
		rendering.StrokeRectBorder(pc, rc.Min.X, rc.Min.Y, w, h, in.r.Radius-2, 1, border.R, border.G, border.B, border.A)
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.ContentFontSize, Weight: 400}, Seed: in.ctx.Theme})
	tw := probe.MeasureWidth(text)
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: in.r.ContentFontSize, Color: fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme})
	lbl.SetOffset(rendering.Point{X: rc.Min.X + (w-tw)/2, Y: rc.Min.Y + (h-in.r.ContentFontSize*in.ctx.Theme.LineHeight)/2})
	lbl.Paint(pc)
}

// BubbleOffset returns the bubble position relative to the trigger box.
func (in *PopconfirmInstance) BubbleOffset(triggerW, triggerH float64) (x, y float64) {
	gap := 8.0
	switch in.props.Placement {
	case TooltipBottom:
		return (triggerW - in.bubbleW) / 2, triggerH + gap
	case TooltipLeft:
		return -in.bubbleW - gap, (triggerH - in.bubbleH) / 2
	case TooltipRight:
		return triggerW + gap, (triggerH - in.bubbleH) / 2
	default:
		return (triggerW - in.bubbleW) / 2, -in.bubbleH - gap
	}
}

func rectContains(r rendering.Rect, x, y float64) bool {
	return x >= r.Min.X && x <= r.Max.X && y >= r.Min.Y && y <= r.Max.Y
}

func (in *PopconfirmInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the bubble render root.
func (in *PopconfirmInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// BubbleSize reports the bubble edges.
func (in *PopconfirmInstance) BubbleSize() (float64, float64) { return in.bubbleW, in.bubbleH }

// updateProps swaps props and refreshes.
func (in *PopconfirmInstance) updateProps(p PopconfirmProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
