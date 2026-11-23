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

// size returns the button edge（circle=40×40；square=40 宽，content 时加高）.
func (in *FloatButtonInstance) size() (float64, float64) {
	r := in.r
	if in.props.Content == "" {
		return r.Size, r.Size
	}
	// square + content：宽 40、高=icon+gap+content 行 + 上下 pad。
	h := r.PadY*2 + r.IconSize + r.Gap + r.ContentFont*in.ctx.Theme.LineHeight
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

	// 底（圆/方）+ 阴影。
	if bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, bg.R, bg.G, bg.B, bg.A)
	}

	// icon（居中或顶部，content 存在时上移）。
	iconName := in.props.Icon
	if iconName == "" && in.props.Content == "" {
		iconName = "file-text" // 官方默认 FileTextOutlined
	}
	if iconName != "" {
		cy := h / 2
		if in.props.Content != "" {
			cy = r.PadY + r.IconSize/2
		}
		in.paintIcon(pc, iconName, w/2, cy, r.IconSize, fg)
	}

	// content（square 时在 icon 下方）。
	if in.props.Content != "" {
		ty := r.PadY + r.IconSize + r.Gap + r.ContentFont*in.ctx.Theme.LineHeight/2
		in.paintLabel(pc, in.props.Content, w/2, ty, r.ContentFont, fg)
	}

	// badge（右上角）。
	if in.props.Badge != nil {
		in.paintBadge(pc, w, h)
	}
}

// paintIcon draws a simple glyph placeholder（禁图资产：图标名→色块占位）.
func (in *FloatButtonInstance) paintIcon(pc *rendering.PaintContext, name string, cx, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, cx-edge/2, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.9)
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
	})
	tw := lbl.MeasureWidth(text)
	th := fontSize * in.ctx.Theme.LineHeight
	lbl.SetOffset(rendering.Point{X: cx - tw/2, Y: cy - th/2})
	lbl.Paint(pc)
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
