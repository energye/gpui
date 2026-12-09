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

// tooltip_render.go — Tooltip 实例（触发内容 + 气泡）。
//
// 气泡走 F4 PopupHost 出流（overlay.Resolve：12 向 placement + 视口 flip/shift），
// 不再 in-tree 叠在组件内（避免撑高、被父裁剪、恒贴下方）。箭头在气泡面内绘制
// （16×16 菱形，凸出气泡边缘 8），与官方 DOM 读数一致。

import (
	"fmt"
	"math"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
)

// TooltipInstance owns one mounted Tooltip render tree.
type TooltipInstance struct {
	props  TooltipProps
	ctx    ScopeCtx
	r      TooltipResolved
	open   bool
	face   *rendering.RenderBox
	region *behavior.InteractiveRegion
	// triggerRO is the laid-out trigger render object (anchor source).
	triggerRO rendering.RenderObject
	// bubble geometry (官方 DOM 读数口径).
	bubbleW, bubbleH         float64
	contentW, contentH       float64
	iconWidgetW, iconWidgetH float64
	// placement snapshot at registration (window coords).
	actual             overlay.Placement
	originX, originY   float64 // bubble origin
	anchorCx, anchorCy float64 // trigger center
	popupID            string

	popups               *PopupRegistry
	viewportW, viewportH float64
	scroll               float64
	onChanged            func()
	// delay 托管 mouseEnterDelay/mouseLeaveDelay（共享 hoverDelay）。
	win   *Window
	delay hoverDelay
	// 入场/离场动效（官方 zoom-big-fast：opacity 0→1 + scale .8→1，motionDurationFast）.
	motion        popupMotionState
	onMotionStart func()
}

// BuildTooltip constructs one Tooltip instance（trigger 由 widget 层包裹）.
func BuildTooltip(ctx ScopeCtx, p TooltipProps) *TooltipInstance {
	c := ctx.Normalize()
	in := &TooltipInstance{props: p, ctx: c, r: ResolveTooltip(c.Theme, p)}
	in.popupID = p.TrackID + ".popup"
	if p.TrackID == "" {
		in.popupID = fmt.Sprintf("tooltip-popup-%p", in)
	}
	if p.OpenSet {
		in.open = p.Open && TooltipHasContent(p)
	} else {
		in.open = p.DefaultOpen && TooltipHasContent(p)
	}
	in.motion.Progress = 1
	in.refresh()
	return in
}

// IsOpen reports the bubble state.
func (in *TooltipInstance) IsOpen() bool { return in.open && !in.motion.Closing }

// SetOpen flips the bubble (controlled props only fire the callback).
func (in *TooltipInstance) SetOpen(o bool) {
	setControlledPopupOpen(o, in.props.OpenSet, in.props.OnOpenChange, in.cancelDelay, in.setOpenInternal)
}

// toggle flips on trigger (click trigger).
func (in *TooltipInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the bubble face + geometry.
func (in *TooltipInstance) refresh() {
	in.r = ResolveTooltip(in.ctx.Theme, in.props)
	in.measureBubble()
	in.face = prim.NewCustomPaint(in.bubbleW, in.bubbleH, in.paintBubble, true, nil)
	in.face.SetDebugName("tooltip-" + in.props.TrackID)
	in.syncPopup()
}

// measureBubble resolves the bubble size: text width capped at maxWidth, height =
// max(minHeight, lines*lineHeight + 2*padV)（官方 DOM 读数）。
func (in *TooltipInstance) measureBubble() {
	inner := in.r.MaxWidth - in.r.PadH*2
	probe := prim.NewLabel(prim.LabelProps{
		Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	tw := probe.MeasureWidth(in.props.Title)
	contentH := float64(1) * in.r.FontSize * in.ctx.Theme.LineHeight
	if in.props.ContentWidget != nil {
		tw = in.contentW
		contentH = in.contentH
	} else if inner > 0 && tw > inner {
		lines := int(math.Ceil(tw / inner))
		tw = inner
		contentH = float64(lines) * in.r.FontSize * in.ctx.Theme.LineHeight
	}
	iconW, iconH := 0.0, 0.0
	if in.props.IconWidget != nil {
		iconW, iconH = in.iconWidgetW, in.iconWidgetH
		if iconW <= 0 {
			iconW = in.r.FontSize
		}
		if iconH <= 0 {
			iconH = in.r.FontSize
		}
		if iconW > 0 {
			iconW += in.ctx.Theme.MarginXS
		}
	}
	if iconH > contentH {
		contentH = iconH
	}
	h := contentH + in.r.PadV*2
	if h < in.r.MinHeight {
		h = in.r.MinHeight
	}
	if !TooltipHasContent(in.props) {
		in.bubbleW, in.bubbleH = 0, 0
		return
	}
	in.bubbleW = tw + iconW + in.r.PadH*2
	in.bubbleH = h
}

// syncPopup registers/clears the out-of-flow bubble in the window PopupRegistry.
func (in *TooltipInstance) syncPopup() {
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
	place := tooltipOverlayPlacement(TooltipPlacementOf(in.props))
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

// dismiss closes the bubble (outside click via window popup hook).
func (in *TooltipInstance) dismiss() { in.SetOpen(false) }

// onHoverChange reacts to region hover flips (hover trigger, 延时托管).
func (in *TooltipInstance) onHoverChange() {
	if in.region == nil || in.props.Trigger == "click" {
		return
	}
	in.scheduleOpen(in.region.States().Has(scope.StateHover))
}

// scheduleOpen arms the enter/leave delay on the window ticker.
func (in *TooltipInstance) scheduleOpen(open bool) {
	if open && !TooltipHasContent(in.props) {
		return
	}
	d := in.props.MouseEnterDelay
	if !open {
		d = in.props.MouseLeaveDelay
	}
	in.delay.Schedule(d, func() { in.setOpenInternal(open) })
}

// cancelDelay unregisters a pending hover action.
func (in *TooltipInstance) cancelDelay() { in.delay.Cancel() }

// SetWindow wires the owning window (frame ticker for hover delays).
func (in *TooltipInstance) SetWindow(w *Window) {
	in.win = w
	in.delay.win = w
}

// setOpenInternal flips open once, syncing the popup registration.
func (in *TooltipInstance) setOpenInternal(o bool) {
	if !TooltipHasContent(in.props) {
		o = false
	}
	if in.open == o {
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
	} else {
		if in.motion.BeginClose(in.motionOn()) {
			if in.onMotionStart != nil {
				in.onMotionStart()
			}
		} else {
			in.finishClose()
		}
	}
	if in.onChanged != nil {
		in.onChanged()
	}
}

// finishClose removes the bubble after the leave fade.
func (in *TooltipInstance) finishClose() {
	finishPopupWithSync(&in.open, &in.motion, in.syncPopup, in.props.OnOpenChange, in.onChanged)
}

// motionOn reports the global motion gate.
func (in *TooltipInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

// advanceMotion steps the zoom/fade（官方 zoom-big-fast ~0.1s）.
func (in *TooltipInstance) advanceMotion(dt float64) bool {
	dur := motionSeconds(in.ctx.Theme.MotionDurationFast)
	if dur <= 0 {
		dur = 0.1
	}
	done := in.motion.Step(dt, dur, in.motionOn())
	if done && in.motion.Closing {
		in.finishClose()
		return false
	}
	if in.motion.Progress >= 1 {
		in.motion.Animating = false
	}
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	return in.motion.Running(in.motionOn())
}

// motionRunning reports an active enter/leave transition.
func (in *TooltipInstance) motionRunning() bool {
	return in.motion.Running(in.motionOn())
}

// paintBubble draws the bubble bg + optional arrow + title text.
func (in *TooltipInstance) paintBubble(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	p := in.motion.Progress
	if p <= 0 {
		return
	}
	if p < 1 {
		cx, cy := size.Width/2, size.Height/2
		s := 0.8 + 0.2*p
		pc.DC.Push()
		pc.DC.Translate(cx, cy)
		pc.DC.Scale(s, s)
		pc.DC.Translate(-cx, -cy)
		defer pc.DC.Pop()
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A*p)
	}
	if TooltipArrowVisible(in.props) {
		in.paintArrow(pc, p)
	}
	if in.props.ContentWidget != nil {
		return
	}
	col := r.Fg
	col.A *= p
	lbl := prim.NewLabel(prim.LabelProps{
		Text:     in.props.Title,
		Style:    prim.TextStyle{FontSize: r.FontSize, Color: col, HasColor: true, Weight: 400},
		MaxWidth: size.Width - r.PadH*2,
		Seed:     in.ctx.Theme,
		Face:     in.ctx.Face,
	})
	pc.PaintChildAt(lbl, r.PadH, r.PadV)
}

// SetContentSize feeds measured custom content/icon extents into bubble math.
func (in *TooltipInstance) SetContentSize(contentW, contentH, iconW, iconH float64) {
	if in.contentW == contentW && in.contentH == contentH && in.iconWidgetW == iconW && in.iconWidgetH == iconH {
		return
	}
	in.contentW, in.contentH = contentW, contentH
	in.iconWidgetW, in.iconWidgetH = iconW, iconH
	in.measureBubble()
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
	in.syncPopup()
}

// popupContentWidget composes the painted bubble with optional slots.
func (in *TooltipInstance) popupContentWidget() Widget {
	base := renderObjectWidget{ro: in.face}
	var layers []Widget
	if in.props.IconWidget != nil {
		w, h := in.iconWidgetW, in.iconWidgetH
		if w <= 0 {
			w, h = in.r.FontSize, in.r.FontSize
		}
		layers = append(layers, PositionedSize(in.r.PadH, in.r.PadV, w, h, in.props.IconWidget))
	}
	if in.props.ContentWidget != nil {
		x := in.r.PadH
		if in.props.IconWidget != nil {
			x += in.iconWidgetW + in.ctx.Theme.MarginXS
		}
		layers = append(layers, PositionedSize(x, in.r.PadV, in.contentW, in.contentH, in.props.ContentWidget))
	}
	if len(layers) == 0 {
		return base
	}
	return Stack(append([]Widget{base}, layers...)...)
}

// paintArrow draws the 16×16 diamond caret at the bubble edge facing the anchor.
func (in *TooltipInstance) paintArrow(pc *rendering.PaintContext, alpha float64) {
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
	rendering.FillPath(pc, path, col.R, col.G, col.B, col.A*alpha)
}

// tooltipOverlayPlacement maps the public placement onto overlay.Placement.
func tooltipOverlayPlacement(p TooltipPlacement) overlay.Placement {
	switch p {
	case TooltipBottom:
		return overlay.Bottom
	case TooltipLeft:
		return overlay.Left
	case TooltipRight:
		return overlay.Right
	case TooltipTopLeft:
		return overlay.TopLeft
	case TooltipTopRight:
		return overlay.TopRight
	case TooltipBottomLeft:
		return overlay.BottomLeft
	case TooltipBottomRight:
		return overlay.BottomRight
	case TooltipLeftTop:
		return overlay.LeftTop
	case TooltipLeftBottom:
		return overlay.LeftBottom
	case TooltipRightTop:
		return overlay.RightTop
	case TooltipRightBottom:
		return overlay.RightBottom
	default:
		return overlay.Top
	}
}

// BubbleOffset returns the bubble position relative to the trigger box
// (kept for Popover/Popconfirm shared placement chrome).
func (in *TooltipInstance) BubbleOffset(triggerW, triggerH float64) (x, y float64) {
	gap := 12.0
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

// Outer returns the trigger render root (bubble is out-of-flow via PopupHost).
func (in *TooltipInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.triggerRO
}

// BubbleSize reports the bubble edges.
func (in *TooltipInstance) BubbleSize() (float64, float64) { return in.bubbleW, in.bubbleH }

// PopupID reports the out-of-flow bubble tracked id (audit locator).
func (in *TooltipInstance) PopupID() string { return in.popupID }

// updateProps swaps props and refreshes.
func (in *TooltipInstance) updateProps(p TooltipProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open && p.Title != ""
	}
	in.refresh()
}
