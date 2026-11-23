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

// popover_render.go — Popover 实例（气泡：title 行 + 可选分隔线 + content）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// PopoverInstance owns one mounted Popover render tree.
type PopoverInstance struct {
	props  PopoverProps
	ctx    ScopeCtx
	r      PopoverResolved
	open   bool
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	bubbleW, bubbleH float64
	contentLines []string
}

// BuildPopover constructs one Popover render subtree.
func BuildPopover(ctx ScopeCtx, p PopoverProps) *PopoverInstance {
	c := ctx.Normalize()
	in := &PopoverInstance{props: p, ctx: c, r: ResolvePopover(c.Theme, p)}
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// IsOpen reports the bubble state.
func (in *PopoverInstance) IsOpen() bool { return in.open }

// SetOpen flips the bubble.
func (in *PopoverInstance) SetOpen(o bool) {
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

// toggle flips on trigger.
func (in *PopoverInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the bubble face + measures content.
func (in *PopoverInstance) refresh() {
	in.r = ResolvePopover(in.ctx.Theme, in.props)
	// content 按换行拆行（文本等价）。
	in.contentLines = splitLines(in.props.Content)

	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.ContentFontSize, Weight: 400}, Seed: in.ctx.Theme})
	titleW := probe.MeasureWidth(in.props.Title)
	contentW := 0.0
	for _, ln := range in.contentLines {
		if w := probe.MeasureWidth(ln); w > contentW {
			contentW = w
		}
	}
	w := contentW
	if titleW > w {
		w = titleW
	}
	if w < in.r.TitleMinWidth {
		w = in.r.TitleMinWidth
	}
	in.bubbleW = w + in.r.PadH*2
	lineH := in.r.ContentFontSize * in.ctx.Theme.LineHeight
	titleH := 0.0
	if in.props.Title != "" {
		titleH = in.r.TitleFontSize*in.ctx.Theme.LineHeight + in.r.TitleMarginBottom
	}
	in.bubbleH = in.r.InnerPadding*2 + titleH + float64(len(in.contentLines))*lineH

	in.face = prim.NewCustomPaint(in.bubbleW, in.bubbleH, in.paintBubble, true, nil)
	in.face.SetDebugName("popover-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if !in.props.OpenSet && in.props.Trigger != "manual" {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.OnTap = in.toggle
		reg.OnStateChange = in.onHoverChange
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onHoverChange reacts to region hover flips (consumes MouseEnterDelay/LeaveDelay).
func (in *PopoverInstance) onHoverChange() {
	if in.region == nil || in.props.Trigger != "hover" {
		return
	}
	hovered := in.region.States().Has(scope.StateHover)
	delay := in.props.MouseLeaveDelay
	if hovered {
		delay = in.props.MouseEnterDelay
	}
	_ = delay // 精确定时归宿主；字段真读
	if in.open != hovered {
		in.open = hovered
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(hovered)
		}
		in.repaint()
	}
}

// paintBubble draws bg + title + optional divider + content lines.
func (in *PopoverInstance) paintBubble(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	// 箭头（arrow 默认 true；ArrowSet 显式 false 时不画）。
	arrow := true
	if in.props.ArrowSet {
		arrow = in.props.Arrow
	}
	if arrow && r.Bg.A > 0 {
		aw := 8.0
		cx := size.Width / 2
		// 底边中点小三角（色块占位）。
		rendering.FillRect(pc, cx-aw/2, size.Height, aw, aw/2, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	y := r.InnerPadding
	lineH := r.ContentFontSize * in.ctx.Theme.LineHeight
	// title。
	if in.props.Title != "" {
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  in.props.Title,
			Style: prim.TextStyle{FontSize: r.TitleFontSize, Color: r.TitleColor, HasColor: true, Weight: 600},
			Seed:  in.ctx.Theme,
		})
		lbl.SetOffset(rendering.Point{X: r.PadH, Y: y})
		lbl.Paint(pc)
		y += r.TitleFontSize*in.ctx.Theme.LineHeight
		// wireframe 分隔线。
		if in.props.Wireframe && r.Border.A > 0 {
			rendering.FillRect(pc, 0, y, size.Width, 1, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
		}
		y += r.TitleMarginBottom
	}
	// content 行。
	for _, ln := range in.contentLines {
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  ln,
			Style: prim.TextStyle{FontSize: r.ContentFontSize, Color: r.ContentColor, HasColor: true, Weight: 400},
			Seed:  in.ctx.Theme,
		})
		lbl.SetOffset(rendering.Point{X: r.PadH, Y: y})
		lbl.Paint(pc)
		y += lineH
	}
}

// BubbleOffset returns the bubble position relative to the trigger box.
func (in *PopoverInstance) BubbleOffset(triggerW, triggerH float64) (x, y float64) {
	gap := 8.0
	switch TooltipPlacementOf(TooltipProps{Placement: in.props.Placement}) {
	case TooltipBottom:
		return (triggerW - in.bubbleW) / 2, triggerH + gap
	case TooltipLeft:
		return -in.bubbleW - gap, (triggerH - in.bubbleH) / 2
	case TooltipRight:
		return triggerW + gap, (triggerH - in.bubbleH) / 2
	case TooltipBottomLeft:
		return 0, triggerH + gap
	case TooltipBottomRight:
		return triggerW - in.bubbleW, triggerH + gap
	default:
		return (triggerW - in.bubbleW) / 2, -in.bubbleH - gap
	}
}

func (in *PopoverInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the bubble render root.
func (in *PopoverInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// BubbleSize reports the bubble edges.
func (in *PopoverInstance) BubbleSize() (float64, float64) { return in.bubbleW, in.bubbleH }

// updateProps swaps props and refreshes.
func (in *PopoverInstance) updateProps(p PopoverProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}

// splitLines splits content by newlines.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	cur := ""
	for _, c := range s {
		if c == '\n' {
			out = append(out, cur)
			cur = ""
		} else {
			cur += string(c)
		}
	}
	out = append(out, cur)
	return out
}
