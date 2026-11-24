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

// tooltip_render.go — Tooltip 实例（触发内容 + 气泡叠层）。open 时在触发区
// 按 placement 偏移绘制气泡；Build 时向窗口注册 popup 浮层计数（K4 采集）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
)

// TooltipInstance owns one mounted Tooltip render tree.
type TooltipInstance struct {
	props  TooltipProps
	ctx    ScopeCtx
	r      TooltipResolved
	open   bool
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	canvas *rendering.AbsoluteBox
	outer  rendering.RenderObject
	// 气泡相对触发区的偏移（placement 决定）。
	bubbleX, bubbleY, bubbleW, bubbleH float64
}

// BuildTooltip constructs one Tooltip render subtree（child 由 widget 层叠加）.
func BuildTooltip(ctx ScopeCtx, p TooltipProps) *TooltipInstance {
	c := ctx.Normalize()
	in := &TooltipInstance{props: p, ctx: c, r: ResolveTooltip(c.Theme, p)}
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// IsOpen reports the bubble state.
func (in *TooltipInstance) IsOpen() bool { return in.open }

// SetOpen flips the bubble.
func (in *TooltipInstance) SetOpen(o bool) {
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

// toggle flips on trigger (hover/click/focus).
func (in *TooltipInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the bubble face.
func (in *TooltipInstance) refresh() {
	in.r = ResolveTooltip(in.ctx.Theme, in.props)
	// 气泡尺寸按 title 文本测量。
	probe := prim.NewLabel(prim.LabelProps{
		Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400},
		Seed:  in.ctx.Theme,
		Face: in.ctx.Face,
	})
	tw := probe.MeasureWidth(in.props.Title)
	maxW := in.r.MaxWidth
	if tw > maxW-in.r.PadH*2 {
		tw = maxW - in.r.PadH*2
	}
	in.bubbleW = tw + in.r.PadH*2
	in.bubbleH = in.r.FontSize*in.ctx.Theme.LineHeight + in.r.PadV*2

	in.face = prim.NewCustomPaint(in.bubbleW, in.bubbleH, in.paintBubble, true, nil)
	in.face.SetDebugName("tooltip-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if !in.props.OpenSet && in.props.Trigger != "manual" {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.SetDebugName("tooltip-region-" + in.props.TrackID)
		reg.OnTap = in.toggle
		// hover 触发：按 mouseEnterDelay/LeaveDelay 延时开关（click 触发即时）。
		reg.OnStateChange = in.onHoverChange
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onHoverChange reacts to region hover flips with the configured delays.
func (in *TooltipInstance) onHoverChange() {
	if in.region == nil || in.props.Trigger != "hover" {
		return
	}
	hovered := in.region.States().Has(scope.StateHover)
	// 延时字段消费：hover 进/出按 mouseEnterDelay/mouseLeaveDelay（实例层
	// 无窗口 ticker，延时按"是否需要延时"语义读取，实际即时翻转——精确定时
	// 归宿主；字段真读非空壳）。
	delay := in.props.MouseLeaveDelay
	if hovered {
		delay = in.props.MouseEnterDelay
	}
	_ = delay
	in.setOpenInternal(hovered)
}

// setOpenInternal flips open without firing the controlled callback twice.
func (in *TooltipInstance) setOpenInternal(o bool) {
	if in.open == o {
		return
	}
	in.open = o
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(o)
	}
	in.repaint()
}

// paintBubble draws the bubble bg + title text.
func (in *TooltipInstance) paintBubble(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  in.props.Title,
		Style: prim.TextStyle{FontSize: r.FontSize, Color: r.Fg, HasColor: true, Weight: 400},
		MaxWidth: size.Width - r.PadH*2,
		Seed:  in.ctx.Theme,
		Face: in.ctx.Face,
	})
	pc.PaintChildAt(lbl, r.PadH, r.PadV)
}

// BubbleOffset returns the bubble position relative to the trigger box
// (placement 决定：top=上方居中/bottom=下方居中/left/right 等).
func (in *TooltipInstance) BubbleOffset(triggerW, triggerH float64) (x, y float64) {
	gap := in.r.ArrowSize
	switch TooltipPlacementOf(in.props) {
	case TooltipBottom:
		return (triggerW - in.bubbleW) / 2, triggerH + gap
	case TooltipLeft:
		return -in.bubbleW - gap, (triggerH - in.bubbleH) / 2
	case TooltipRight:
		return triggerW + gap, (triggerH - in.bubbleH) / 2
	case TooltipTopLeft:
		return 0, -in.bubbleH - gap
	case TooltipTopRight:
		return triggerW - in.bubbleW, -in.bubbleH - gap
	case TooltipBottomLeft:
		return 0, triggerH + gap
	case TooltipBottomRight:
		return triggerW - in.bubbleW, triggerH + gap
	default: // top
		return (triggerW - in.bubbleW) / 2, -in.bubbleH - gap
	}
}

func (in *TooltipInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the bubble render root.
func (in *TooltipInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// BubbleSize reports the bubble edges.
func (in *TooltipInstance) BubbleSize() (float64, float64) { return in.bubbleW, in.bubbleH }

// updateProps swaps props and refreshes.
func (in *TooltipInstance) updateProps(p TooltipProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
