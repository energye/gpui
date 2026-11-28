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
	bubbleW, bubbleH float64
	// placement snapshot at registration (window coords).
	actual             overlay.Placement
	originX, originY   float64 // bubble origin
	anchorCx, anchorCy float64 // trigger center
	popupID            string

	popups                 *PopupRegistry
	viewportW, viewportH   float64
	scroll                 float64
	onChanged              func()
	// win drives mouseEnterDelay/mouseLeaveDelay through the frame ticker.
	win                   *Window
	delay                 *tooltipDelayTicker
	pendingOpen           bool
	pendingDelay, elapsed float64
}

// tooltipDelayTicker fires the pending hover open/close after the configured
// mouseEnterDelay/mouseLeaveDelay（官方默认 0.1s）.
type tooltipDelayTicker struct{ inst *TooltipInstance }

func (t *tooltipDelayTicker) Tick(dt float64) bool {
	in := t.inst
	in.elapsed += dt
	if in.elapsed < in.pendingDelay {
		return true
	}
	in.setOpenInternal(in.pendingOpen)
	return false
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
		in.open = p.Open && p.Title != ""
	} else {
		in.open = p.DefaultOpen && p.Title != ""
	}
	in.refresh()
	return in
}

// IsOpen reports the bubble state.
func (in *TooltipInstance) IsOpen() bool { return in.open }

// SetOpen flips the bubble (controlled props only fire the callback).
func (in *TooltipInstance) SetOpen(o bool) {
	in.cancelDelay()
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(o)
		}
		return
	}
	in.setOpenInternal(o)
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
	lines := 1
	if inner > 0 && tw > inner {
		lines = int(math.Ceil(tw / inner))
		tw = inner
	}
	contentH := float64(lines) * in.r.FontSize * in.ctx.Theme.LineHeight
	h := contentH + in.r.PadV*2
	if h < in.r.MinHeight {
		h = in.r.MinHeight
	}
	if in.props.Title == "" {
		in.bubbleW, in.bubbleH = 0, 0
		return
	}
	in.bubbleW = tw + in.r.PadH*2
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
		Placement: place, Content: renderObjectWidget{ro: in.face},
		OnDismiss: in.dismiss,
	})
}

// dismiss closes the bubble (outside click via window popup hook).
func (in *TooltipInstance) dismiss() {
	in.cancelDelay()
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(false)
		}
		return
	}
	in.setOpenInternal(false)
}

// onHoverChange reacts to region hover flips (hover trigger, 延时托管).
func (in *TooltipInstance) onHoverChange() {
	if in.region == nil || in.props.Trigger == "click" {
		return
	}
	in.scheduleOpen(in.region.States().Has(scope.StateHover))
}

// scheduleOpen arms the enter/leave delay on the window ticker.
func (in *TooltipInstance) scheduleOpen(open bool) {
	if open && in.props.Title == "" {
		return
	}
	d := in.props.MouseEnterDelay
	if !open {
		d = in.props.MouseLeaveDelay
	}
	if d <= 0 {
		in.cancelDelay()
		in.setOpenInternal(open)
		return
	}
	in.pendingOpen = open
	in.pendingDelay = d
	in.elapsed = 0
	if in.win != nil {
		if in.delay == nil {
			in.delay = &tooltipDelayTicker{inst: in}
		}
		in.win.AddTicker(in.delay)
	}
}

// cancelDelay unregisters a pending hover action.
func (in *TooltipInstance) cancelDelay() {
	if in.win != nil && in.delay != nil {
		in.win.RemoveTicker(in.delay)
	}
}

// SetWindow wires the owning window (frame ticker for hover delays).
func (in *TooltipInstance) SetWindow(w *Window) { in.win = w }

// setOpenInternal flips open once, syncing the popup registration.
func (in *TooltipInstance) setOpenInternal(o bool) {
	if in.props.Title == "" {
		o = false
	}
	if in.open == o {
		return
	}
	in.open = o
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(o)
	}
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// paintBubble draws the bubble bg + optional arrow + title text.
func (in *TooltipInstance) paintBubble(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	if TooltipArrowVisible(in.props) {
		in.paintArrow(pc)
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  in.props.Title,
		Style: prim.TextStyle{FontSize: r.FontSize, Color: r.Fg, HasColor: true, Weight: 400},
		MaxWidth: size.Width - r.PadH*2,
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	pc.PaintChildAt(lbl, r.PadH, r.PadV)
}

// paintArrow draws the 16×16 diamond caret at the bubble edge facing the anchor.
func (in *TooltipInstance) paintArrow(pc *rendering.PaintContext) {
	x, y := in.arrowBox()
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

// arrowBox resolves the caret box in bubble-local coords (官方 DOM 读数：
// 顶/底族盒边贴气泡边凸出 16；角位水平 12 / 垂直 8 内缩；居中对齐触发中心）。
func (in *TooltipInstance) arrowBox() (x, y float64) {
	b := in.r.ArrowSize
	w, h := in.bubbleW, in.bubbleH
	cx := in.anchorCx - in.originX
	cy := in.anchorCy - in.originY
	clampF := func(v, lo, hi float64) float64 {
		if hi < lo {
			hi = lo
		}
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	switch in.actual {
	case overlay.Top, overlay.TopLeft, overlay.TopRight:
		y = h
		switch in.actual {
		case overlay.TopLeft:
			x = 12
		case overlay.TopRight:
			x = w - b - 12
		default:
			x = clampF(cx-b/2, 12, w-b-12)
		}
	case overlay.Bottom, overlay.BottomLeft, overlay.BottomRight:
		y = -b
		switch in.actual {
		case overlay.BottomLeft:
			x = 12
		case overlay.BottomRight:
			x = w - b - 12
		default:
			x = clampF(cx-b/2, 12, w-b-12)
		}
	case overlay.Left, overlay.LeftTop, overlay.LeftBottom:
		x = w
		switch in.actual {
		case overlay.LeftTop:
			y = 8
		case overlay.LeftBottom:
			y = h - b - 8
		default:
			y = clampF(cy-b/2, 8, h-b-8)
		}
	case overlay.Right, overlay.RightTop, overlay.RightBottom:
		x = -b
		switch in.actual {
		case overlay.RightTop:
			y = 8
		case overlay.RightBottom:
			y = h - b - 8
		default:
			y = clampF(cy-b/2, 8, h-b-8)
		}
	}
	return x, y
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
