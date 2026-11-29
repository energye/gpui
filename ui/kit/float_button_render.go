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

// float_button_render.go — FloatButton 实例模式（Button/Switch 同款：region
// 五态机 + 状态解析油漆——圆/方底、icon、content、badge 全 paint 面读活态，
// hover/active 零重建）。

import (
	"math"
	"strconv"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// FloatButtonInstance owns one mounted FloatButton render tree.
type FloatButtonInstance struct {
	props  FloatButtonProps
	ctx    ScopeCtx
	r      FloatButtonResolved
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
}

// BuildFloatButton constructs one FloatButton render subtree.
func BuildFloatButton(ctx ScopeCtx, p FloatButtonProps) *FloatButtonInstance {
	c := ctx.Normalize()
	in := &FloatButtonInstance{props: p, ctx: c, r: ResolveFloatButton(c.Theme, p)}
	in.refresh()
	return in
}

func (in *FloatButtonInstance) hoverActive() bool {
	return in.region != nil && in.region.States().Has(scope.StateHover)
}

func (in *FloatButtonInstance) pressedActive() bool {
	return in.region != nil && in.region.States().Has(scope.StatePressed)
}

// refresh rebuilds the paint face.
func (in *FloatButtonInstance) refresh() {
	in.r = ResolveFloatButton(in.ctx.Theme, in.props)
	w, h := in.size()
	in.face = prim.NewCustomPaint(w, h, in.paint, true, nil)
	in.face.SetDebugName("float-button-" + in.props.TrackID)

	outer := rendering.RenderObject(in.face)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.face)
		reg.SetDebugName("float-button-" + in.props.TrackID)
		reg.OnTap = in.fireClick
		reg.OnStateChange = in.repaint
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

func (in *FloatButtonInstance) fireClick() {
	if in.props.OnClick != nil {
		in.props.OnClick()
	}
}

func (in *FloatButtonInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// contentLines reports the wrapped content line count at the official
// content width (size − 2×border) using the same estimator as labels.
func (in *FloatButtonInstance) contentLines() int {
	if in.props.Content == "" {
		return 0
	}
	maxW := in.r.Size - 2*in.r.BorderWidth
	if maxW <= 0 {
		maxW = in.r.Size
	}
	sz := prim.EstimateSize(in.props.Content, in.r.ContentFont, 0.55, in.r.ContentLineHeight/in.r.ContentFont, maxW, 0, false)
	lines := int(math.Round(sz.Height / in.r.ContentLineHeight))
	if lines < 1 {
		lines = 1
	}
	return lines
}

// size returns the button edge（circle=40×40；square=40 宽，content 时自动加高）.
func (in *FloatButtonInstance) size() (float64, float64) {
	r := in.r
	if in.props.Content == "" {
		return r.Size, r.Size
	}
	// 官方 content 高度：border×2 + pad×2 + (icon+gap)? + 行数×行盒；最小 40。
	iconH := 0.0
	if in.props.Icon != "" {
		iconH = r.IconSize + r.Gap
	}
	h := r.BorderWidth*2 + r.PadY*2 + iconH + float64(in.contentLines())*r.ContentLineHeight
	if h < r.Size {
		h = r.Size
	}
	return r.Size, h
}

// paint draws the button per live state.
func (in *FloatButtonInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	hover := in.hoverActive()
	pressed := in.pressedActive()

	bg := r.Bg
	fg := r.Fg
	if in.props.Disabled {
		bg = r.DisabledBg
		fg = r.DisabledFg
	} else if pressed {
		bg = r.HoverBg
		fg = r.HoverFg
	} else if hover {
		bg = r.HoverBg
		fg = r.HoverFg
	}

	// 官方 boxShadowSecondary 三层 elevation（Impeller spot 近似：三层不同
	// elevation + alpha 叠加，画在底之前，底覆盖重叠区）。
	rendering.DrawRoundRectShadow(pc, 0, 0, w, h, r.Radius, 8, 0, 0, 0, 0.08)
	rendering.DrawRoundRectShadow(pc, 0, 0, w, h, r.Radius, 4, 0, 0, 0, 0.12)
	rendering.DrawRoundRectShadow(pc, 0, 0, w, h, r.Radius, 14, 0, 0, 0, 0.05)

	// 底（圆/方）+ 1px border-box（default 有边框，primary 透明）。
	bw := r.BorderWidth
	if bw > 0 && r.BorderColor.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.BorderColor.R, r.BorderColor.G, r.BorderColor.B, r.BorderColor.A)
		innerR := r.Radius - bw
		if innerR < 0 {
			innerR = 0
		}
		if bg.A > 0 {
			rendering.FillRoundRect(pc, bw, bw, w-2*bw, h-2*bw, innerR, bg.R, bg.G, bg.B, bg.A)
		}
	} else if bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, bg.R, bg.G, bg.B, bg.A)
	}

	// icon（居中或顶部，content 存在时上移）。
	iconName := in.props.Icon
	if iconName == "" && in.props.Content == "" {
		iconName = "FileTextOutlined" // 官方默认图标
	}
	if iconName != "" {
		cy := h / 2
		if in.props.Content != "" {
			cy = bw + r.PadY + r.IconSize/2
		}
		in.paintIcon(pc, iconName, w/2, cy, r.IconSize, fg)
	}

	// content（square：icon 下方；纯 content 垂直居中）。
	if in.props.Content != "" {
		contentH := float64(in.contentLines()) * r.ContentLineHeight
		top := (h - contentH) / 2
		if in.props.Icon != "" {
			top = bw + r.PadY + r.IconSize + r.Gap
		}
		in.paintContent(pc, in.props.Content, w, top, r.ContentFont, r.ContentLineHeight, fg)
	}

	// badge（右上角）。
	if in.props.Badge != nil {
		in.paintBadge(pc, w, h)
	}
}

// paintIcon draws the real antd glyph (official 848-icon paths via prim).
func (in *FloatButtonInstance) paintIcon(pc *rendering.PaintContext, name string, cx, cy, edge float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: "outlined", Main: col}
	pc.Save()
	pc.Translate(cx-edge/2, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

// paintContent draws the wrapped content block centered at top.
func (in *FloatButtonInstance) paintContent(pc *rendering.PaintContext, text string, w, top, font, lineH float64, col theme.Color) {
	maxW := w - 2*in.r.BorderWidth
	if maxW <= 0 {
		maxW = w
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:     text,
		Style:    prim.TextStyle{FontSize: font, Color: col, HasColor: true, Weight: 400},
		MaxWidth: maxW,
		LineMult: lineH / font,
		Seed:     in.ctx.Theme,
		Face:     in.ctx.Face,
	})
	tw := lbl.MeasureWidth(text)
	if tw > maxW {
		tw = maxW
	}
	pc.PaintChildAt(lbl, (w-tw)/2, top)
}

// paintLabel draws centered text.
func (in *FloatButtonInstance) paintLabel(pc *rendering.PaintContext, text string, cx, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
	tw := lbl.MeasureWidth(text)
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, cx-tw/2, cy-th/2)
}

// paintBadge draws the corner badge (count or dot).
func (in *FloatButtonInstance) paintBadge(pc *rendering.PaintContext, w, h float64) {
	b := in.props.Badge
	col := in.ctx.Theme.ColorError
	if b.Color != "" {
		if c := theme.Hex(b.Color); c.A > 0 {
			col = c
		}
	}
	text := ""
	if !b.Dot {
		overflow := b.OverflowCount
		if overflow == 0 {
			overflow = 99
		}
		if b.Count > overflow {
			text = strconv.Itoa(overflow) + "+"
		} else {
			text = strconv.Itoa(b.Count)
		}
		if b.Count == 0 {
			return // 官方 count=0 隐藏
		}
	}
	// 右上角（circle 偏移 sqrt(2) 校正近似：用 size/2*(1-1/√2)）。
	off := in.r.Size / 2 * (1 - 1/1.41421356)
	cx := w - off
	cy := off
	rad := 8.0
	if !b.Dot {
		rad = 9.0
	}
	rendering.FillCircle(pc, cx, cy, rad, col.R, col.G, col.B, col.A)
	if text != "" {
		in.paintLabel(pc, text, cx, cy, 12, theme.Hex("#ffffff"))
	}
}

// Outer returns the render root.
func (in *FloatButtonInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the button edges.
func (in *FloatButtonInstance) Size() (float64, float64) { return in.size() }

// updateProps swaps props and refreshes.
func (in *FloatButtonInstance) updateProps(p FloatButtonProps) {
	in.props = p
	in.r = ResolveFloatButton(in.ctx.Theme, p)
	in.refresh()
}
