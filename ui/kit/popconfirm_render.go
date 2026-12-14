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

// popconfirm_render.go — Popconfirm 实例（图标 + title + description + 取消/确认）。
// 气泡走 F4 PopupHost 出流（12 向 placement + 视口 flip/shift）；按钮命中在
// 气泡内容 GestureBox 内路由（OnTapAt 分区）；几何对齐官方 6.5.1 DOM 读数。

import (
	"fmt"
	"math"

	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// PopconfirmInstance owns one mounted Popconfirm render tree.
type PopconfirmInstance struct {
	props  PopconfirmProps
	ctx    ScopeCtx
	r      PopconfirmResolved
	open   bool
	face   *rendering.RenderBox
	region *behavior.InteractiveRegion
	// triggerRO is the laid-out trigger render object (anchor source).
	triggerRO        rendering.RenderObject
	bubbleW, bubbleH float64
	// 按钮区几何（paint + 命中共用，局部坐标）。
	cancelRect, okRect       rendering.Rect
	okText, cancelText       string
	icon                     *rendering.RenderBox
	contentW, contentH       float64
	iconWidgetW, iconWidgetH float64

	actual             overlay.Placement
	originX, originY   float64
	anchorCx, anchorCy float64
	popupID            string

	popups               *PopupRegistry
	viewportW, viewportH float64
	scroll               float64
	onChanged            func()
	win                  *Window
	// 入场/离场 zoom-big-fast（opacity+scale；motionDurationFast）.
	motion        popupMotionState
	onMotionStart func()
	// async confirm（官方 onConfirm Promise）：通道未关时 OK 按钮 loading。
	asyncPending <-chan struct{}
	asyncLoading bool
	asyncPhase   float64
}

// BuildPopconfirm constructs one Popconfirm instance（trigger 由 widget 层包裹）.
func BuildPopconfirm(ctx ScopeCtx, p PopconfirmProps) *PopconfirmInstance {
	c := ctx.Normalize()
	in := &PopconfirmInstance{props: p, ctx: c, r: ResolvePopconfirm(c.Theme, p)}
	in.popupID = p.TrackID + ".popup"
	if p.TrackID == "" {
		in.popupID = fmt.Sprintf("popconfirm-popup-%p", in)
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
func (in *PopconfirmInstance) IsOpen() bool { return in.open && !in.motion.Closing }

// SetOpen flips the bubble (controlled props only fire the callback).
func (in *PopconfirmInstance) SetOpen(o bool) {
	setControlledPopupOpen(o, in.props.OpenSet, in.props.OnOpenChange, nil, in.setOpenInternal)
}

// toggle flips on trigger.
func (in *PopconfirmInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the bubble face + button geometry.
func (in *PopconfirmInstance) refresh() {
	in.r = ResolvePopconfirm(in.ctx.Theme, in.props)
	in.okText, in.cancelText = ResolvePopconfirmLocale(in.ctx.Locale)
	if in.props.OkText != "" {
		in.okText = in.props.OkText
	}
	if in.props.CancelText != "" {
		in.cancelText = in.props.CancelText
	}
	in.measureBubble()
	if !in.props.NoIcon && in.props.IconWidget == nil {
		glyph, th := PopconfirmIconName(in.props.Icon)
		iconColor := in.r.IconColor
		in.icon = prim.NewCustomPaint(in.r.FontSize, in.r.FontSize, func(pc *rendering.PaintContext, size rendering.Size) {
			prim.PaintAntdIcon(pc, size.Width, glyph, th, iconColor, iconColor, false)
		}, true, nil)
	} else {
		in.icon = nil
	}
	in.face = prim.NewCustomPaint(in.bubbleW, in.bubbleH, in.paintBubble, true, nil)
	in.face.SetDebugName("popconfirm-" + in.props.TrackID)
	in.syncPopup()
}

// measureBubble resolves bubble size + button rects（官方 DOM 读数）.
func (in *PopconfirmInstance) measureBubble() {
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	lineH := in.r.FontSize * in.r.LineHeight
	textW := probe.MeasureWidth(in.props.Title)
	if w := probe.MeasureWidth(in.props.Description); w > textW {
		textW = w
	}
	showCancel := PopconfirmShowCancel(in.props)
	okW := probe.MeasureWidth(in.okText) + in.r.BtnPadX*2
	canW := 0.0
	if showCancel {
		canW = probe.MeasureWidth(in.cancelText) + in.r.BtnPadX*2
	}
	btnW := okW
	if showCancel {
		btnW += in.r.BtnGap + canW
	}
	inner := in.r.IconW + textW
	if btnW > inner {
		inner = btnW
	}
	iconW := in.r.IconW
	if in.props.IconWidget != nil && in.iconWidgetW > iconW {
		iconW = in.iconWidgetW
	}
	if in.props.IconWidget != nil && iconW > 0 {
		inner = iconW + textW
	}
	msgH := lineH
	if in.props.ContentWidget != nil {
		if in.contentW > textW {
			textW = in.contentW
			if btnW > textW {
				textW = btnW - in.r.IconW
			}
		}
		inner = iconW + textW
		msgH = in.contentH
	} else if in.props.Description != "" {
		msgH += in.r.DescGap + lineH
	}
	in.bubbleW = inner + in.r.Pad*2
	in.bubbleH = in.r.Pad*2 + msgH + in.r.MsgGap + in.r.BtnH

	by := in.r.Pad + msgH + in.r.MsgGap
	okX := in.bubbleW - in.r.Pad - okW
	in.okRect = rendering.Rect{Min: rendering.Point{X: okX, Y: by}, Max: rendering.Point{X: okX + okW, Y: by + in.r.BtnH}}
	if showCancel {
		canX := okX - in.r.BtnGap - canW
		in.cancelRect = rendering.Rect{Min: rendering.Point{X: canX, Y: by}, Max: rendering.Point{X: canX + canW, Y: by + in.r.BtnH}}
	} else {
		in.cancelRect = rendering.Rect{}
	}
}

// syncPopup registers/clears the out-of-flow bubble in the window PopupRegistry.
func (in *PopconfirmInstance) syncPopup() {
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
	place := tooltipOverlayPlacement(in.props.Placement)
	res := ResolvePopupPlacement(win, in.bubbleW, in.bubbleH, vw, vh, place)
	in.actual = res.Actual
	in.originX, in.originY = res.X, res.Y
	in.anchorCx = (win.Min.X + win.Max.X) / 2
	in.anchorCy = (win.Min.Y + win.Max.Y) / 2
	content := GestureBox(in.popupContentWidget(), GestureProps{Label: in.popupID, OnTapAt: in.onTapAt})
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: in.bubbleW, Height: in.bubbleH,
		Placement: place, Content: content, OnDismiss: in.dismiss,
	})
}

// SetWidgetSizes feeds measured custom content/icon extents into bubble math.
func (in *PopconfirmInstance) SetWidgetSizes(contentW, contentH, iconW, iconH float64) {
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

// popupContentWidget composes the painted bubble with custom slots.
func (in *PopconfirmInstance) popupContentWidget() Widget {
	var base Widget = renderObjectWidget{ro: in.face}
	if in.props.IconWidget != nil || in.props.ContentWidget != nil {
		base = popupZoomContent(in.face, in.motion.Progress)
	}
	var layers []Widget
	if in.props.IconWidget != nil {
		x, y := in.r.Pad, in.r.Pad
		w, h := in.iconWidgetW, in.iconWidgetH
		if w <= 0 {
			w, h = in.r.IconW, in.r.IconH
		}
		layers = append(layers, PositionedSize(x, y, w, h, in.props.IconWidget))
	}
	if in.props.ContentWidget != nil {
		x := in.r.Pad + in.r.IconW
		if in.iconWidgetW > in.r.IconW {
			x = in.r.Pad + in.iconWidgetW
		}
		layers = append(layers, PositionedSize(x, in.r.Pad, in.contentW, in.contentH, in.props.ContentWidget))
	}
	if len(layers) == 0 {
		return base
	}
	return Stack(append([]Widget{base}, layers...)...)
}

// dismiss closes the bubble (outside click via window popup hook).
func (in *PopconfirmInstance) dismiss() { in.SetOpen(false) }

// setOpenInternal flips open once, syncing the popup registration.
func (in *PopconfirmInstance) setOpenInternal(o bool) {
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

func (in *PopconfirmInstance) finishClose() {
	finishPopupWithSync(&in.open, &in.motion, in.syncPopup, in.props.OnOpenChange, in.onChanged)
}

func (in *PopconfirmInstance) motionOn() bool {
	return in.ctx.Motion.MotionEnabled() && !in.ctx.Motion.ReducedMotion
}

func (in *PopconfirmInstance) advanceMotion(dt float64) bool {
	if in.asyncPending != nil {
		in.asyncPhase += dt * 6
		select {
		case <-in.asyncPending:
			in.asyncPending = nil
			in.asyncLoading = false
			if in.face != nil {
				in.face.MarkNeedsPaint()
			}
			in.SetOpen(false)
			return in.motionRunning()
		default:
			if in.face != nil {
				in.face.MarkNeedsPaint()
			}
		}
	}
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
	in.syncPopup()
	return in.motion.Running(in.motionOn())
}

func (in *PopconfirmInstance) motionRunning() bool {
	return in.motion.Running(in.motionOn()) || in.asyncPending != nil
}

// onTapAt routes confirm/cancel button clicks (bubble-local coords).
func (in *PopconfirmInstance) onTapAt(x, y float64) {
	if rectContains(in.okRect, x, y) {
		if in.props.OnConfirmAsync != nil {
			in.asyncPending = in.props.OnConfirmAsync()
			in.asyncLoading = in.asyncPending != nil
			if in.asyncPending == nil {
				in.SetOpen(false)
			} else if in.onMotionStart != nil {
				in.onMotionStart()
			}
			if in.face != nil {
				in.face.MarkNeedsPaint()
			}
			return
		}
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
		in.asyncPending = nil
		in.asyncLoading = false
		in.SetOpen(false)
	}
}

// paintBubble draws bg + arrow + icon + title + description + buttons.
func (in *PopconfirmInstance) paintBubble(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	if PopconfirmArrowVisible(in.props) {
		in.paintArrow(pc)
	}
	lineH := r.FontSize * r.LineHeight
	if in.icon != nil {
		pc.PaintChildAt(in.icon, r.Pad, r.Pad)
	}
	x := r.Pad + r.IconW
	if in.props.ContentWidget != nil {
		return
	}
	if in.props.Title != "" {
		weight := text.FontWeight(400)
		if in.props.Description != "" {
			weight = text.FontWeight(600)
		}
		lbl := prim.NewLabel(prim.LabelProps{Text: in.props.Title, Style: prim.TextStyle{FontSize: r.FontSize, Color: r.TitleColor, HasColor: true, Weight: weight}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		pc.PaintChildAt(lbl, x, r.Pad)
	}
	if in.props.Description != "" {
		lbl := prim.NewLabel(prim.LabelProps{Text: in.props.Description, Style: prim.TextStyle{FontSize: r.FontSize, Color: r.DescColor, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
		pc.PaintChildAt(lbl, x, r.Pad+lineH+r.DescGap)
	}
	if PopconfirmShowCancel(in.props) {
		in.paintButton(pc, in.cancelRect, in.cancelText, in.r.DescColor, in.r.CancelBg, in.r.Border)
	}
	if in.props.OkType == "default" {
		in.paintButton(pc, in.okRect, in.okText, in.r.DescColor, in.r.CancelBg, in.r.Border)
	} else {
		in.paintButton(pc, in.okRect, in.okText, in.r.OkFg, in.r.Primary, in.r.Primary)
	}
}

// paintArrow draws the 16×16 diamond caret at the bubble edge facing the anchor.
func (in *PopconfirmInstance) paintArrow(pc *rendering.PaintContext) {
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

// paintButton draws one button rect + centered label.
func (in *PopconfirmInstance) paintButton(pc *rendering.PaintContext, rc rendering.Rect, text string, fg, bg, border theme.Color) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	if bg.A > 0 {
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, in.r.BtnRadius, bg.R, bg.G, bg.B, bg.A)
	}
	if border.A > 0 {
		rendering.StrokeRectBorder(pc, rc.Min.X, rc.Min.Y, w, h, in.r.BtnRadius, 1, border.R, border.G, border.B, border.A)
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	tw := probe.MeasureWidth(text)
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: in.r.FontSize, Color: fg, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, rc.Min.X+(w-tw)/2, rc.Min.Y+(h-in.r.FontSize*in.r.LineHeight)/2)
}

// paintLoadingButton draws the OK button with an indeterminate arc spinner.
func (in *PopconfirmInstance) paintLoadingButton(pc *rendering.PaintContext, rc rendering.Rect, fg, bg theme.Color) {
	w := rc.Max.X - rc.Min.X
	h := rc.Max.Y - rc.Min.Y
	if bg.A > 0 {
		rendering.FillRoundRect(pc, rc.Min.X, rc.Min.Y, w, h, in.r.BtnRadius, bg.R, bg.G, bg.B, bg.A)
	}
	cx := rc.Min.X + w/2
	cy := rc.Min.Y + h/2
	radius := in.r.FontSize * 0.32
	start := in.asyncPhase
	rendering.StrokeArc(pc, cx, cy, radius, start, start+math.Pi*1.5, 2, fg.R, fg.G, fg.B, fg.A)
}

func rectContains(r rendering.Rect, x, y float64) bool {
	return x >= r.Min.X && x <= r.Max.X && y >= r.Min.Y && y <= r.Max.Y
}

// BubbleOffset returns the bubble position relative to the trigger box (shared chrome).
func (in *PopconfirmInstance) BubbleOffset(triggerW, triggerH float64) (x, y float64) {
	gap := 12.0
	switch in.props.Placement {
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
func (in *PopconfirmInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.triggerRO
}

// BubbleSize reports the bubble edges.
func (in *PopconfirmInstance) BubbleSize() (float64, float64) { return in.bubbleW, in.bubbleH }

// PopupID reports the out-of-flow bubble tracked id (audit locator).
func (in *PopconfirmInstance) PopupID() string { return in.popupID }

// SetWindow wires the owning window.
func (in *PopconfirmInstance) SetWindow(w *Window) { in.win = w }

// updateProps swaps props and refreshes.
func (in *PopconfirmInstance) updateProps(p PopconfirmProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
