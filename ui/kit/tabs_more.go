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

// tabs_more.go — Tabs overflow collapse menu + indicator geometry.

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// inkRectCurrent resolves the indicator rect for the active tab（官方
// indicator.size/align；vertical 时条在导航内侧）。
func (in *TabsInstance) inkRectCurrent() rendering.Rect {
	rc, ok := in.tabRects[in.active]
	if !ok {
		return rendering.Rect{}
	}
	size := in.r.InkBarHeight
	align := ""
	if p := in.props.Indicator; p != nil {
		if p.SizeSet && p.Size > 0 {
			size = p.Size
		}
		align = p.Align
	}
	if in.vertical() {
		h := rc.Max.Y - rc.Min.Y
		if size < h {
			h = size
		}
		y := rc.Min.Y
		switch align {
		case "center":
			y = rc.Min.Y + (rc.Max.Y-rc.Min.Y-h)/2
		case "end":
			y = rc.Max.Y - h
		}
		x := rc.Max.X - size
		if in.placement == "right" {
			x = rc.Min.X
		}
		return rendering.Rect{Min: rendering.Point{X: x, Y: y}, Max: rendering.Point{X: x + size, Y: y + h}}
	}
	w := rc.Max.X - rc.Min.X
	if size < 0 {
		size = 2
	}
	barH := in.barHeight()
	barY := 0.0
	if in.placement == "bottom" {
		barY = in.h - barH
	}
	y := barY + barH - size
	if size > w {
		size = w
	}
	_ = size
	x := rc.Min.X
	iw := w
	if p := in.props.Indicator; p != nil && p.SizeSet && p.Size > 0 {
		iw = p.Size
		if iw > w {
			iw = w
		}
		switch align {
		case "center":
			x = rc.Min.X + (w-iw)/2
		case "end":
			x = rc.Max.X - iw
		}
	}
	return rendering.Rect{Min: rendering.Point{X: x, Y: y}, Max: rendering.Point{X: x + iw, Y: y + in.r.InkBarHeight}}
}

// buildMoreRegion builds the nav-more button（全文可点 + 图标）。
func (in *TabsInstance) buildMoreRegion(barH float64) *behavior.InteractiveRegion {
	w := in.moreRect.Max.X - in.moreRect.Min.X
	if w <= 0 {
		return nil
	}
	name := "ellipsis"
	trigger := "hover"
	if in.props.More != nil {
		if in.props.More.Icon != "" {
			name = in.props.More.Icon
		}
		if in.props.More.Trigger != "" {
			trigger = in.props.More.Trigger
		}
	}
	iconSize := in.r.TitleFontSize
	colorFn := func() theme.Color {
		if in.moreOpen {
			return in.r.ItemSelColor
		}
		return in.r.ItemColor
	}
	bg := prim.NewCustomPaint(w, barH, func(pc *rendering.PaintContext, size rendering.Size) {}, true, nil)
	canvas := rendering.NewAbsoluteBox(w, barH)
	canvas.Place(bg, 0, 0)
	var content rendering.RenderObject
	if isIconName(name) {
		box := tagIconPaint(in.ctx, name, iconSize, colorFn)
		canvas.Place(box, (w-iconSize)/2, (barH-iconSize)/2)
		content = box
	} else {
		lbl := prim.NewLabel(prim.LabelProps{
			Text: name, Style: prim.TextStyle{FontSize: iconSize, Color: colorFn(), HasColor: true, Weight: 400, LineMult: in.ctx.Theme.LineHeight},
			Seed: in.ctx.Theme, Face: in.ctx.Face,
		})
		lw := lbl.MeasureWidth(name)
		canvas.Place(lbl, (w-lw)/2, (barH-iconSize*in.ctx.Theme.LineHeight)/2)
		content = lbl
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: "more", Role: "button"}, canvas)
	reg.SetDebugName("tabs-more")
	reg.OnTap = func() { in.toggleMore(!in.moreOpen) }
	reg.OnHoverPoint = func(x, y float64) {
		if trigger == "hover" && !in.moreOpen {
			in.toggleMore(true)
		}
	}
	reg.OnStateChange = func() { content.MarkNeedsPaint(); bg.MarkNeedsPaint() }
	return reg
}

// toggleMore opens/closes the overflow menu via the state rebuild hook.
func (in *TabsInstance) toggleMore(open bool) {
	if in.moreOpen == open {
		return
	}
	in.moreOpen = open
	if in.props.OnMoreOpenChange != nil {
		in.props.OnMoreOpenChange(open)
	}
	if in.onChanged != nil {
		in.onChanged()
	}
}

// buildMoreFace prepares the hidden-tab menu face.
func (in *TabsInstance) buildMoreFace() rendering.Rect {
	items := in.hiddenItems()
	if len(items) == 0 {
		in.morePopupW, in.morePopupH = 0, 0
		in.moreFace = nil
		return rendering.Rect{}
	}
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.r.TitleFontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	maxW := 0.0
	for _, it := range items {
		if w := probe.MeasureWidth(it.Label); w > maxW {
			maxW = w
		}
	}
	pad := 4.0
	rowH := in.ctx.Theme.ControlHeight
	in.morePopupW = maxW + 24
	in.morePopupH = pad*2 + float64(len(items))*rowH
	in.moreFace = prim.NewCustomPaint(in.morePopupW, in.morePopupH, func(pc *rendering.PaintContext, size rendering.Size) {
		in.paintMore(pc, size, items)
	}, true, nil)
	in.moreFace.SetDebugName("tabs-more-popup-" + in.props.TrackID)
	return rendering.NewRect(0, 0, in.morePopupW, in.morePopupH)
}

// hiddenItems maps moreHidden keys back to items.
func (in *TabsInstance) hiddenItems() []TabItem {
	out := make([]TabItem, 0, len(in.moreHidden))
	for _, key := range in.moreHidden {
		for _, it := range in.props.Items {
			if it.Key == key {
				out = append(out, it)
				break
			}
		}
	}
	return out
}

// paintMore draws the collapse menu（dropdown-like row list）.
func (in *TabsInstance) paintMore(pc *rendering.PaintContext, size rendering.Size, items []TabItem) {
	if pc == nil || pc.DC == nil {
		return
	}
	seed := in.ctx.Theme
	bg := seed.ColorBgElevated
	radius := seed.RadiusLG
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, radius, bg.R, bg.G, bg.B, bg.A)
	pad := 4.0
	rowH := seed.ControlHeight
	for i, it := range items {
		y := pad + float64(i)*rowH
		col := seed.ColorText
		if it.Disabled {
			col = seed.ColorTextDisabled
		}
		in.paintText(pc, it.Label, 16, y+(rowH-in.r.TitleFontSize*seed.LineHeight)/2, in.r.TitleFontSize, col)
	}
}

// onMoreTap activates one hidden tab from the collapse menu.
func (in *TabsInstance) onMoreTap(x, y float64) {
	items := in.hiddenItems()
	pad := 4.0
	rowH := in.ctx.Theme.ControlHeight
	idx := int((y - pad) / rowH)
	if idx < 0 || idx >= len(items) || items[idx].Disabled {
		return
	}
	in.moreOpen = false
	in.selectItem(items[idx])
	if in.popups != nil {
		in.popups.Clear(in.morePopupID)
	}
	if in.onChanged != nil {
		in.onChanged()
	}
}

// SyncMorePopup registers/clears the overflow menu in the PopupHost.
func (in *TabsInstance) SyncMorePopup() {
	if in.popups == nil {
		return
	}
	if !in.moreOpen || !in.moreVisible || in.face == nil {
		in.popups.Clear(in.morePopupID)
		return
	}
	abs := AbsRenderRect(in.face)
	if abs.Max.X-abs.Min.X <= 0 {
		return
	}
	in.buildMoreFace()
	if in.moreFace == nil {
		return
	}
	barH := in.barHeight()
	barY := 0.0
	if in.placement == "bottom" {
		barY = in.h - barH
	}
	anchor := rendering.Rect{
		Min: rendering.Point{X: abs.Min.X + in.moreRect.Min.X, Y: abs.Min.Y + barY},
		Max: rendering.Point{X: abs.Min.X + in.moreRect.Max.X, Y: abs.Min.Y + barY + barH},
	}
	place := overlay.Bottom
	if in.placement == "bottom" {
		place = overlay.Top
	}
	content := GestureBox(renderObjectWidget{ro: in.moreFace}, GestureProps{Label: in.morePopupID, OnTapAt: in.onMoreTap})
	in.popups.Set(in.morePopupID, PopupEntry{
		Anchor: anchor, Width: in.morePopupW, Height: in.morePopupH,
		Placement: place, Gap: 4, Overflow: in.ctx.PopupOverflow,
		Content: content,
		OnDismiss: func() {
			in.moreOpen = false
			if in.onChanged != nil {
				in.onChanged()
			}
		},
	})
}
