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

// dropdown_render.go — Dropdown 实例（触发内容 + 菜单列表）。
// 菜单走 F4 PopupHost 出流（12 向 placement + 视口 flip/shift，间距 4）；
// 菜单项命中在气泡内容 GestureBox 内路由；几何对齐官方 6.5.1 menu DOM 读数。

import (
	"fmt"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// DropdownInstance owns one mounted Dropdown render tree.
type DropdownInstance struct {
	props  DropdownProps
	ctx    ScopeCtx
	r      DropdownResolved
	open   bool
	face   *rendering.RenderBox
	region *behavior.InteractiveRegion
	// triggerRO is the laid-out trigger render object (anchor source).
	triggerRO    rendering.RenderObject
	menuW, menuH float64
	contentW     float64
	icons        []*rendering.RenderBox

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
}

// BuildDropdown constructs one Dropdown instance（trigger 由 widget 层包裹）.
func BuildDropdown(ctx ScopeCtx, p DropdownProps) *DropdownInstance {
	c := ctx.Normalize()
	in := &DropdownInstance{props: p, ctx: c, r: ResolveDropdown(c.Theme, p)}
	in.popupID = p.TrackID + ".popup"
	if p.TrackID == "" {
		in.popupID = fmt.Sprintf("dropdown-popup-%p", in)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the menu state.
func (in *DropdownInstance) IsOpen() bool { return in.open }

// SetOpen flips the menu (controlled props only fire the callback).
func (in *DropdownInstance) SetOpen(o bool) {
	in.cancelDelay()
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(o)
		}
		return
	}
	in.setOpenInternal(o)
}

func (in *DropdownInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the menu face + geometry.
func (in *DropdownInstance) refresh() {
	in.r = ResolveDropdown(in.ctx.Theme, in.props)
	in.measureMenu()
	in.face = prim.NewCustomPaint(in.menuW, in.menuH, in.paintMenu, true, nil)
	in.face.SetDebugName("dropdown-" + in.props.TrackID)
	in.syncPopup()
}

// measureMenu resolves menu size + per-item icon nodes（官方 DOM 读数）.
func (in *DropdownInstance) measureMenu() {
	r := in.r
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	in.icons = make([]*rendering.RenderBox, len(in.props.Items))
	maxText := 0.0
	for i, it := range in.props.Items {
		if it.Divider {
			continue
		}
		w := probe.MeasureWidth(it.Label)
		if it.Icon != "" {
			w += r.IconW + r.IconGap
			col := in.itemColor(it)
			glyph, th := PopconfirmIconName(it.Icon)
			in.icons[i] = prim.NewCustomPaint(r.IconSize, r.IconSize, func(pc *rendering.PaintContext, size rendering.Size) {
				prim.PaintAntdIcon(pc, size.Width, glyph, th, col, col, false)
			}, true, nil)
		}
		if w > maxText {
			maxText = w
		}
	}
	in.contentW = maxText + r.ItemPadH*2
	in.menuW = in.contentW + r.Pad*2
	in.menuH = r.Pad*2 + float64(len(in.props.Items))*r.ItemH
	if in.menuH < r.Pad*2+r.ItemH {
		in.menuH = r.Pad*2 + r.ItemH
	}
}

// itemColor resolves the label/icon color for one item.
func (in *DropdownInstance) itemColor(it DropdownMenuItem) theme.Color {
	switch {
	case it.Disabled:
		return in.r.DisabledColor
	case it.Danger:
		return in.r.DangerColor
	default:
		return in.r.TextColor
	}
}

// syncPopup registers/clears the out-of-flow menu in the window PopupRegistry.
func (in *DropdownInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if !in.open || in.triggerRO == nil || in.menuW <= 0 {
		in.popups.Clear(in.popupID)
		return
	}
	anchor := AbsRenderRect(in.triggerRO)
	aw := anchor.Max.X - anchor.Min.X
	if aw <= 0 && anchor.Max.Y-anchor.Min.Y <= 0 {
		return // 未布局：等下一帧再登记
	}
	// 官方菜单 min-width = 触发区宽。
	if aw > in.menuW {
		in.menuW = aw
		in.face = prim.NewCustomPaint(in.menuW, in.menuH, in.paintMenu, true, nil)
	}
	vw, vh := in.viewportW, in.viewportH
	if vw <= 0 || vh <= 0 {
		vw, vh = 1200, 800
	}
	win := popupAnchorWindow(anchor, in.scroll)
	place := tooltipOverlayPlacement(in.props.Placement)
	res := ResolvePopupPlacementGap(win, in.menuW, in.menuH, vw, vh, place, in.r.Gap)
	in.actual = res.Actual
	in.originX, in.originY = res.X, res.Y
	in.anchorCx = (win.Min.X + win.Max.X) / 2
	in.anchorCy = (win.Min.Y + win.Max.Y) / 2
	content := GestureBox(renderObjectWidget{ro: in.face}, GestureProps{Label: in.popupID, OnTapAt: in.onTapAt})
	in.popups.Set(in.popupID, PopupEntry{
		Anchor: anchor, Width: in.menuW, Height: in.menuH,
		Motion:    "slide-up",
		Placement: place, Gap: in.r.Gap, Content: content, OnDismiss: in.dismiss,
		OnHoverInside: in.cancelDelay,
	})
}

// dismiss closes the menu (outside click via window popup hook).
func (in *DropdownInstance) dismiss() {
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
func (in *DropdownInstance) onHoverChange() {
	if in.region == nil || in.props.Trigger == "click" {
		return
	}
	in.scheduleOpen(in.region.States().Has(scope.StateHover))
}

// scheduleOpen arms the enter/leave delay on the window ticker.
func (in *DropdownInstance) scheduleOpen(open bool) {
	d := in.props.MouseEnterDelay
	if !open {
		d = in.props.MouseLeaveDelay
	}
	in.delay.Schedule(d, func() { in.setOpenInternal(open) })
}

// cancelDelay unregisters a pending hover action.
func (in *DropdownInstance) cancelDelay() { in.delay.Cancel() }

// SetWindow wires the owning window (frame ticker for hover delays).
func (in *DropdownInstance) SetWindow(w *Window) {
	in.win = w
	in.delay.win = w
}

// setOpenInternal flips open once, syncing the menu registration.
func (in *DropdownInstance) setOpenInternal(o bool) {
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

// onTapAt selects the clicked menu item (menu-local coords).
func (in *DropdownInstance) onTapAt(x, y float64) {
	if x < 0 || x > in.menuW {
		return
	}
	idx := int((y - in.r.Pad) / in.r.ItemH)
	if idx < 0 || idx >= len(in.props.Items) {
		return
	}
	it := in.props.Items[idx]
	if it.Divider || it.Disabled {
		return
	}
	if in.props.OnClick != nil {
		in.props.OnClick(it)
	}
	in.SetOpen(false)
}

// paintMenu draws the menu list (items + icons + dividers + disabled/danger).
func (in *DropdownInstance) paintMenu(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	if DropdownArrowVisible(in.props) {
		in.paintArrow(pc)
	}
	for i, it := range in.props.Items {
		y := r.Pad + float64(i)*r.ItemH
		if it.Divider {
			rendering.FillRect(pc, r.Pad, y+r.ItemH/2, size.Width-r.Pad*2, 1, r.SplitColor.R, r.SplitColor.G, r.SplitColor.B, r.SplitColor.A)
			continue
		}
		x := r.Pad + r.ItemPadH
		if it.Icon != "" {
			if i < len(in.icons) && in.icons[i] != nil {
				pc.PaintChildAt(in.icons[i], x, y+(r.ItemH-r.IconSize)/2)
			}
			x += r.IconW + r.IconGap
		}
		col := in.itemColor(it)
		in.paintText(pc, it.Label, x, y+r.ItemPadV, r.FontSize, col)
	}
}

// paintArrow draws the 16×16 diamond caret at the menu edge facing the anchor.
func (in *DropdownInstance) paintArrow(pc *rendering.PaintContext) {
	x, y := PopupArrowBox(in.actual, in.menuW, in.menuH, in.anchorCx, in.anchorCy, in.originX, in.originY, in.r.ArrowSize)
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

func (in *DropdownInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	pc.PaintChildAt(lbl, x, y)
}

// DropdownArrowVisible resolves whether the caret shows（arrow 默认 false）.
func DropdownArrowVisible(p DropdownProps) bool {
	if p.ArrowSet {
		return p.Arrow
	}
	return false
}

// MenuOffset returns the menu position relative to the trigger box (shared chrome).
func (in *DropdownInstance) MenuOffset(triggerW, triggerH float64) (x, y float64) {
	gap := in.r.Gap
	switch in.props.Placement {
	case TooltipBottom:
		return (triggerW - in.menuW) / 2, triggerH + gap
	case TooltipBottomRight:
		return triggerW - in.menuW, triggerH + gap
	case TooltipTop:
		return (triggerW - in.menuW) / 2, -in.menuH - gap
	case TooltipRight:
		return triggerW + gap, 0
	case TooltipLeft:
		return -in.menuW - gap, 0
	default: // bottomLeft
		return 0, triggerH + gap
	}
}

// Outer returns the trigger render root (menu is out-of-flow via PopupHost).
func (in *DropdownInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.triggerRO
}

// MenuSize reports the menu edges.
func (in *DropdownInstance) MenuSize() (float64, float64) { return in.menuW, in.menuH }

// PopupID reports the out-of-flow menu tracked id (audit locator).
func (in *DropdownInstance) PopupID() string { return in.popupID }

// updateProps swaps props and refreshes.
func (in *DropdownInstance) updateProps(p DropdownProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
