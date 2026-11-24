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

// dropdown_render.go — Dropdown 实例（触发内容 + 菜单列表弹层）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// DropdownInstance owns one mounted Dropdown render tree.
type DropdownInstance struct {
	props  DropdownProps
	ctx    ScopeCtx
	open   bool
	region *behavior.InteractiveRegion
	face   *rendering.RenderBox
	outer  rendering.RenderObject
	menuW, menuH float64
	rowH         float64
}

// BuildDropdown constructs one Dropdown render subtree.
func BuildDropdown(ctx ScopeCtx, p DropdownProps) *DropdownInstance {
	c := ctx.Normalize()
	in := &DropdownInstance{props: p, ctx: c}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// IsOpen reports the menu state.
func (in *DropdownInstance) IsOpen() bool { return in.open }

// SetOpen flips the menu.
func (in *DropdownInstance) SetOpen(o bool) {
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

func (in *DropdownInstance) toggle() { in.SetOpen(!in.open) }

// refresh rebuilds the menu face.
func (in *DropdownInstance) refresh() {
	in.rowH = 32
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: in.ctx.Theme.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	maxW := 120.0
	for _, it := range in.props.Items {
		if it.Divider {
			continue
		}
		w := probe.MeasureWidth(it.Label)
		if it.Icon != "" {
			w += 14 + 8
		}
		if w+24 > maxW {
			maxW = w + 24
		}
	}
	in.menuW = maxW
	in.menuH = float64(len(in.props.Items)) * in.rowH
	if in.menuH < in.rowH {
		in.menuH = in.rowH
	}

	in.face = prim.NewCustomPaint(in.menuW, in.menuH, in.paintMenu, true, nil)
	in.face.SetDebugName("dropdown-" + in.props.TrackID)
	outer := rendering.RenderObject(in.face)
	if !in.props.OpenSet && !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt selects the clicked menu item.
func (in *DropdownInstance) onTapAt(x, y float64) {
	idx := int(y / in.rowH)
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

// paintMenu draws the menu list (items + dividers + disabled).
func (in *DropdownInstance) paintMenu(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	t := in.ctx.Theme
	// 菜单底（elevated + 圆角 + 阴影近似）。
	bg := t.ColorBgElevated
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, t.Radius, bg.R, bg.G, bg.B, bg.A)
	// 箭头（ArrowSet 显式 false 时不画）。
	arrow := true
	if in.props.ArrowSet {
		arrow = in.props.Arrow
	}
	if arrow {
		aw := 8.0
		cx := size.Width / 2
		rendering.FillRect(pc, cx-aw/2, -aw/2, aw, aw/2, bg.R, bg.G, bg.B, bg.A)
	}
	for i, it := range in.props.Items {
		y := float64(i) * in.rowH
		if it.Divider {
			rendering.FillRect(pc, 0, y+in.rowH/2, size.Width, 1, t.ColorSplit.R, t.ColorSplit.G, t.ColorSplit.B, t.ColorSplit.A)
			continue
		}
		x := 12.0
		if it.Icon != "" {
			rendering.FillRect(pc, x, y+in.rowH/2-7, 14, 14, t.ColorText.R, t.ColorText.G, t.ColorText.B, t.ColorText.A*0.6)
			x += 14 + 8
		}
		col := t.ColorText
		if it.Disabled {
			col = t.ColorTextDisabled
		}
		in.paintText(pc, it.Label, x, y+in.rowH/2, t.FontSize, col)
	}
}

func (in *DropdownInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

// MenuOffset returns the menu position relative to the trigger box.
func (in *DropdownInstance) MenuOffset(triggerW, triggerH float64) (x, y float64) {
	gap := 4.0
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

func (in *DropdownInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the menu render root.
func (in *DropdownInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// MenuSize reports the menu edges.
func (in *DropdownInstance) MenuSize() (float64, float64) { return in.menuW, in.menuH }

// updateProps swaps props and refreshes.
func (in *DropdownInstance) updateProps(p DropdownProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
