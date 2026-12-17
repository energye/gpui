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

// popover_render.go — Popover 实例（title 行 + 可选分隔线 + content）。
// 气泡走 F4 PopupHost 出流（12 向 placement + 视口 flip/shift），箭头 16×16
// 菱形在气泡面内绘制；几何对齐官方 6.5.1 DOM 读数（普通/线框两套内距）。

import (
	"fmt"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// PopoverInstance owns one mounted Popover render tree.
type PopoverInstance struct {
	props  PopoverProps
	ctx    ScopeCtx
	r      PopoverResolved
	open   bool
	face   *rendering.RenderBox
	region *behavior.InteractiveRegion
	// triggerRO is the laid-out trigger render object (anchor source).
	triggerRO          rendering.RenderObject
	bubbleW, bubbleH   float64
	contentLines       []string
	contentW, contentH float64
	titleW, titleH     float64

	actual             overlay.Placement
	originX, originY   float64
	anchorCx, anchorCy float64
	popupID            string

	popups               *PopupRegistry
	viewportW, viewportH float64
	scroll               float64
	onChanged            func()
	win                  *Window
	delay                hoverDelay
	// 入场/离场 zoom-big-fast（opacity+scale；motionDurationFast）.
	motion        popupMotionState
	onMotionStart func()
}

// BuildPopover constructs one Popover instance（trigger 由 widget 层包裹）.
func BuildPopover(ctx ScopeCtx, p PopoverProps) *PopoverInstance {
	c := ctx.Normalize()
	in := &PopoverInstance{props: p, ctx: c, r: ResolvePopover(c.Theme, p)}
	in.popupID = p.TrackID + ".popup"
	if p.TrackID == "" {
		in.popupID = fmt.Sprintf("popover-popup-%p", in)
	}
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.motion.Progress = 1
	in.refresh()
	return in
}

// IsOpen reports the bubble state.
func (in *PopoverInstance) IsOpen() bool { return in.open && !in.motion.Closing }

// SetOpen flips the bubble (controlled props only fire the callback).
func (in *PopoverInstance) SetOpen(o bool) {
	setControlledPopupOpen(o, in.props.OpenSet, in.props.OnOpenChange, in.cancelDelay, in.setOpenInternal)
}

// toggle flips on trigger.
func (in *PopoverInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the bubble face + geometry.
func (in *PopoverInstance) refresh() {
	in.r = ResolvePopover(in.ctx.Theme, in.props)
	in.contentLines = splitLines(in.props.Content)
	in.measureBubble()
	in.face = prim.NewCustomPaint(in.bubbleW, in.bubbleH, in.paintBubble, true, nil)
	in.face.SetDebugName("popover-" + in.props.TrackID)
	in.syncPopup()
}

// measureBubble resolves bubble size（普通/线框两套官方内距）.
func (in *PopoverInstance) measureBubble() {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.ContentFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	titleW := probe.MeasureWidth(in.props.Title)
	contentW := 0.0
	for _, ln := range in.contentLines {
		if w := probe.MeasureWidth(ln); w > contentW {
			contentW = w
		}
	}
	inner := contentW
	if titleW > inner {
		inner = titleW
	}
	if inner < in.r.TitleMinWidth {
		inner = in.r.TitleMinWidth
	}
	lineH := in.r.ContentFontSize * in.r.LineHeight
	lines := float64(len(in.contentLines))
	contentH := lines * lineH
	if in.props.ContentWidget != nil {
		if in.contentW > inner {
			inner = in.contentW
		}
		contentH = in.contentH
	}
	hasTitle := in.props.Title != "" || in.props.TitleWidget != nil
	titleBoxW, titleBoxH := 0.0, 0.0
	if in.props.TitleWidget != nil {
		titleBoxW, titleBoxH = in.titleW, in.titleH
		if titleBoxW > inner {
			inner = titleBoxW
		}
	}
	if in.props.Wireframe {
		titleH := 0.0
		if hasTitle {
			titleH = in.r.TitlePadTop + lineH + in.r.TitlePadBottom + in.r.BorderWidth
			if titleBoxH > lineH {
				titleH += titleBoxH - lineH
			}
		}
		in.bubbleW = inner + in.r.TitlePadH*2
		in.bubbleH = titleH + in.r.ContentPadV*2 + contentH
		return
	}
	titleH := 0.0
	if hasTitle {
		titleH = lineH + in.r.TitleMarginBottom
		if titleBoxH > lineH {
			titleH += titleBoxH - lineH
		}
	}
	in.bubbleW = inner + in.r.InnerPadding*2
	in.bubbleH = in.r.InnerPadding*2 + titleH + contentH
}

// syncPopup registers/clears the out-of-flow bubble in the window PopupRegistry.
func (in *PopoverInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if !in.open || in.triggerRO == nil || in.bubbleW <= 0 {
		in.popups.Clear(in.popupID)
		return
	}
	anchor := AbsRenderRect(in.triggerRO)
	if anchor.Max.X-anchor.Min.X <= 0 && anchor.Max.Y-anchor.Min.Y <= 0 {
		return // 未布局：等下一帧再登记
	}
	vw, vh := in.viewportW, in.viewportH
	if vw <= 0 || vh <= 0 {
		vw, vh = 1200, 800
	}
	win := popupAnchorWindow(anchor, in.scroll)
	place := tooltipOverlayPlacement(TooltipPlacementOf(TooltipProps{Placement: in.props.Placement}))
	res := ResolvePopupPlacement(win, in.bubbleW, in.bubbleH, vw, vh, place)
	in.actual = res.Actual
	in.originX, in.originY = res.X, res.Y
	in.anchorCx = (win.Min.X + win.Max.X) / 2
	in.anchorCy = (win.Min.Y + win.Max.Y) / 2
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: in.bubbleW, Height: in.bubbleH,
		Placement: place, Content: in.popupContentWidget(),
		OnDismiss: in.dismiss,
	})
}

// SetContentSize feeds the measured custom content extent into bubble math.
func (in *PopoverInstance) SetContentSize(w, h float64) {
	if w == in.contentW && h == in.contentH {
		return
	}
	in.contentW, in.contentH = w, h
	in.measureBubble()
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	in.syncPopup()
}

// SetTitleSize feeds the measured custom title extent into bubble math.
func (in *PopoverInstance) SetTitleSize(w, h float64) {
	if w == in.titleW && h == in.titleH {
		return
	}
	in.titleW, in.titleH = w, h
	in.measureBubble()
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	in.syncPopup()
}

// titleRect returns the card header area in bubble-local coordinates.
func (in *PopoverInstance) titleRect() (x, y, w, h float64) {
	r := in.r
	lineH := r.ContentFontSize * r.LineHeight
	if in.props.Wireframe {
		return r.TitlePadH, r.TitlePadTop, in.bubbleW - r.TitlePadH*2, lineH
	}
	return r.InnerPadding, r.InnerPadding, in.bubbleW - r.InnerPadding*2, lineH
}

// contentRect returns the card body area in bubble-local coordinates.
func (in *PopoverInstance) contentRect() (x, y, w, h float64) {
	r := in.r
	lineH := r.ContentFontSize * r.LineHeight
	hasTitle := in.props.Title != "" || in.props.TitleWidget != nil
	titleBoxH := 0.0
	if in.props.TitleWidget != nil {
		titleBoxH = in.titleH
	}
	if in.props.Wireframe {
		titleH := 0.0
		if hasTitle {
			titleH = r.TitlePadTop + lineH + r.TitlePadBottom + r.BorderWidth
			if titleBoxH > lineH {
				titleH += titleBoxH - lineH
			}
		}
		return r.ContentPadH, titleH + r.ContentPadV, in.bubbleW - r.ContentPadH*2, in.bubbleH - titleH - r.ContentPadV*2
	}
	titleH := 0.0
	if hasTitle {
		titleH = lineH + r.TitleMarginBottom
		if titleBoxH > lineH {
			titleH += titleBoxH - lineH
		}
	}
	return r.InnerPadding, r.InnerPadding + titleH, in.bubbleW - r.InnerPadding*2, in.bubbleH - r.InnerPadding*2 - titleH
}

// popupContentWidget composes the painted card with optional title/content slots.
func (in *PopoverInstance) popupContentWidget() Widget {
	base := popupZoomContent(in.face, in.motion.Progress)
	if in.props.TitleWidget == nil && in.props.ContentWidget == nil {
		return base
	}
	layers := []Widget{base}
	if in.props.TitleWidget != nil {
		x, y, w, h := in.titleRect()
		layers = append(layers, PositionedSize(x, y, w, h, in.props.TitleWidget))
	}
	if in.props.ContentWidget != nil {
		x, y, w, h := in.contentRect()
		layers = append(layers, PositionedSize(x, y, w, h, in.props.ContentWidget))
	}
	return Stack(layers...)
}

// dismiss closes the bubble (outside click via window popup hook).
func (in *PopoverInstance) dismiss() { in.SetOpen(false) }

// onHoverChange reacts to region hover flips (hover trigger, 延时托管).
func (in *PopoverInstance) onHoverChange() {
	if in.region == nil || in.props.Trigger == "click" {
		return
	}
	in.scheduleOpen(in.region.States().Has(scope.StateHover))
}

// scheduleOpen arms the enter/leave delay on the window ticker.
func (in *PopoverInstance) scheduleOpen(open bool) {
	d := in.props.MouseEnterDelay
	if !open {
		d = in.props.MouseLeaveDelay
	}
	in.delay.Schedule(d, func() { in.setOpenInternal(open) })
}

// cancelDelay unregisters a pending hover action.
func (in *PopoverInstance) cancelDelay() { in.delay.Cancel() }

// SetWindow wires the owning window (frame ticker for hover delays).
func (in *PopoverInstance) SetWindow(w *Window) {
	in.win = w
	in.delay.win = w
}

// setOpenInternal flips open once, syncing the popup registration.
func (in *PopoverInstance) setOpenInternal(o bool) {
	if in.open == o && !in.motion.Closing {
		return
	}
	if o {
		in.open = true
		in.motion.BeginOpen(in.motionOn())
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(true)
		}
		in.syncPopup()
		if in.onMotionStart != nil {
			in.onMotionStart()
		}
	} else if in.motion.BeginClose(in.motionOn()) {
		if in.onMotionStart != nil {
			in.onMotionStart()
		}
	} else {
		in.finishClose()
	}
	if in.onChanged != nil {
		in.onChanged()
	}
}

func (in *PopoverInstance) finishClose() {
	finishPopupWithSync(&in.open, &in.motion, in.syncPopup, in.props.OnOpenChange, in.onChanged)
}

func (in *PopoverInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// advanceMotion steps the zoom/fade; refreshes the popup content each frame.
func (in *PopoverInstance) advanceMotion(dt float64) bool {
	return advancePopupMotion(&in.motion, dt, motionSeconds(in.ctx.Theme.MotionDurationFast), 0.1, in.motionOn(), in.finishClose, in.syncPopup)
}

func (in *PopoverInstance) motionRunning() bool {
	return in.motion.Running(in.motionOn())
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
	if PopoverArrowVisible(in.props) {
		in.paintArrow(pc)
	}
	lineH := r.ContentFontSize * r.LineHeight
	hasTitle := in.props.Title != "" || in.props.TitleWidget != nil
	titleBoxH := 0.0
	if in.props.TitleWidget != nil {
		titleBoxH = in.titleH
	}
	titleExtra := 0.0
	if titleBoxH > lineH {
		titleExtra = titleBoxH - lineH
	}
	if in.props.Wireframe {
		if in.props.Title != "" && in.props.TitleWidget == nil {
			lbl := prim.NewLabel(prim.LabelProps{
				Text:  in.props.Title,
				Style: prim.TextStyle{FontSize: r.TitleFontSize, Color: r.TitleColor, HasColor: true, Weight: 600},
				Seed:  in.ctx.Theme, Face: in.ctx.Face,
			})
			pc.PaintChildAt(lbl, r.TitlePadH, r.TitlePadTop)
		}
		titleH := 0.0
		if hasTitle {
			titleH = r.TitlePadTop + lineH + r.TitlePadBottom + titleExtra
			if r.Border.A > 0 {
				rendering.FillRect(pc, 0, titleH, size.Width, r.BorderWidth, r.Border.R, r.Border.G, r.Border.B, r.Border.A)
			}
			titleH += r.BorderWidth
		}
		y := titleH + r.ContentPadV
		if in.props.ContentWidget != nil {
			return
		}
		for _, ln := range in.contentLines {
			lbl := prim.NewLabel(prim.LabelProps{
				Text:  ln,
				Style: prim.TextStyle{FontSize: r.ContentFontSize, Color: r.ContentColor, HasColor: true, Weight: 400},
				Seed:  in.ctx.Theme, Face: in.ctx.Face,
			})
			pc.PaintChildAt(lbl, r.ContentPadH, y)
			y += lineH
		}
		return
	}
	y := r.InnerPadding
	if in.props.Title != "" && in.props.TitleWidget == nil {
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  in.props.Title,
			Style: prim.TextStyle{FontSize: r.TitleFontSize, Color: r.TitleColor, HasColor: true, Weight: 600},
			Seed:  in.ctx.Theme, Face: in.ctx.Face,
		})
		pc.PaintChildAt(lbl, r.InnerPadding, y)
	}
	if hasTitle {
		y += lineH + r.TitleMarginBottom + titleExtra
	}
	if in.props.ContentWidget != nil {
		return
	}
	for _, ln := range in.contentLines {
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  ln,
			Style: prim.TextStyle{FontSize: r.ContentFontSize, Color: r.ContentColor, HasColor: true, Weight: 400},
			Seed:  in.ctx.Theme, Face: in.ctx.Face,
		})
		pc.PaintChildAt(lbl, r.InnerPadding, y)
		y += lineH
	}
}

// paintArrow draws the 16×16 diamond caret at the bubble edge facing the anchor.
func (in *PopoverInstance) paintArrow(pc *rendering.PaintContext) {
	x, y := PopupArrowBoxPoint(in.actual, in.bubbleW, in.bubbleH, in.anchorCx, in.anchorCy, in.originX, in.originY, in.r.ArrowSize, in.props.ArrowPointAtCenter)
	b := in.r.ArrowSize
	half := b / 2
	path := rendering.NewPath()
	path.MoveTo(x+half, y)
	path.LineTo(x+b, y+half)
	path.LineTo(x+half, y+b)
	path.LineTo(x, y+half)
	path.Close()
	col := in.r.Bg
	rendering.FillPath(pc, path, col.R, col.G, col.B, col.A)
}

// PopoverArrowVisible resolves whether the caret shows（arrow 默认 true）.
func PopoverArrowVisible(p PopoverProps) bool {
	if p.ArrowSet {
		return p.Arrow
	}
	return true
}

// BubbleOffset returns the bubble position relative to the trigger box
// (kept for shared placement chrome).
func (in *PopoverInstance) BubbleOffset(triggerW, triggerH float64) (x, y float64) {
	gap := 12.0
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

// Outer returns the trigger render root (bubble is out-of-flow via PopupHost).
func (in *PopoverInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.triggerRO
}

// BubbleSize reports the bubble edges.
func (in *PopoverInstance) BubbleSize() (float64, float64) { return in.bubbleW, in.bubbleH }

// PopupID reports the out-of-flow bubble tracked id (audit locator).
func (in *PopoverInstance) PopupID() string { return in.popupID }

// updateProps swaps props and refreshes.
func (in *PopoverInstance) updateProps(p PopoverProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}

// splitLines splits content by newlines, dropping a trailing empty line.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	out := strings.Split(s, "\n")
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}
