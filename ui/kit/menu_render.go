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

// menu_render.go — Menu 实例（垂直/内嵌/水平菜单列表 + 子菜单展开 + 选中高亮）。
// 弹出态（horizontal 子菜单浮层）挂 F4 overlay。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// MenuInstance owns one mounted Menu render tree.
type MenuInstance struct {
	props    MenuProps
	ctx      ScopeCtx
	selected []string
	open     []string
	region   *behavior.InteractiveRegion
	face     *rendering.RenderBox
	outer    rendering.RenderObject
	// 展平后的可见行（key→y 区间），paint + 命中共用。
	rows []menuRow
	h    float64
}

type menuRow struct {
	item     MenuItem
	y, h     float64
	indent   float64
	isParent bool // SubMenu 头行
}

// BuildMenu constructs one Menu render subtree.
func BuildMenu(ctx ScopeCtx, p MenuProps) *MenuInstance {
	c := ctx.Normalize()
	in := &MenuInstance{props: p, ctx: c}
	if p.SelectedSet {
		in.selected = append([]string(nil), p.SelectedKeys...)
	} else {
		in.selected = append([]string(nil), p.DefaultSelectedKeys...)
	}
	if p.OpenSet {
		in.open = append([]string(nil), p.OpenKeys...)
	} else {
		in.open = append([]string(nil), p.DefaultOpenKeys...)
	}
	in.refresh()
	return in
}

// SelectedKeys reports the live selection.
func (in *MenuInstance) SelectedKeys() []string { return append([]string(nil), in.selected...) }

// OpenKeys reports the live expanded submenus.
func (in *MenuInstance) OpenKeys() []string { return append([]string(nil), in.open...) }

func (in *MenuInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

func (in *MenuInstance) rowHeight() float64 { return 40 }

// RowHeight reports the row height (public for facts).
func (in *MenuInstance) RowHeight() float64 { return in.rowHeight() }

// refresh rebuilds the flattened rows + paint face.
func (in *MenuInstance) refresh() {
	in.rows = nil
	rh := in.rowHeight()
	var walk func(items []MenuItem, indent float64)
	walk = func(items []MenuItem, indent float64) {
		for _, it := range items {
			if it.Kind == MenuItemKindDivider {
				in.rows = append(in.rows, menuRow{item: it, y: float64(len(in.rows)) * rh, h: 1, indent: indent})
				continue
			}
			in.rows = append(in.rows, menuRow{item: it, y: float64(len(in.rows)) * rh, h: rh, indent: indent, isParent: it.Kind == MenuItemKindSubMenu})
			if it.Kind == MenuItemKindSubMenu && menuContainsStr(in.open, it.Key) {
				childIndent := indent + float64(in.props.InlineIndent)
				if in.props.Mode == MenuModeVertical {
					childIndent = indent // vertical 不缩进
				}
				walk(it.Children, childIndent)
			} else if it.Kind == MenuItemKindGroup {
				walk(it.Children, indent)
			}
		}
	}
	walk(in.props.Items, 12)
	in.h = float64(len(in.rows)) * rh

	in.face = prim.NewCustomPaint(in.width(), in.h, in.paint, true, nil)
	in.face.SetDebugName("menu-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.face)
	reg.OnTapAt = in.onTapAt
	in.region = reg
	in.outer = reg
}

// onTapAt routes item select / submenu expand.
func (in *MenuInstance) onTapAt(x, y float64) {
	for _, r := range in.rows {
		if y >= r.y && y < r.y+r.h && r.item.Kind != MenuItemKindDivider && r.item.Kind != MenuItemKindGroup {
			if r.item.Disabled {
				return
			}
			if r.item.Kind == MenuItemKindSubMenu {
				// 切换展开。
				if menuContainsStr(in.open, r.item.Key) {
					in.open = menuRemoveStr(in.open, r.item.Key)
				} else {
					in.open = append(in.open, r.item.Key)
				}
				if in.props.OnOpenChange != nil {
					in.props.OnOpenChange(append([]string(nil), in.open...))
				}
				in.refresh()
				return
			}
			// 普通项：选中。
			if MenuSelectable(in.props) {
				if in.props.Multiple {
					if menuContainsStr(in.selected, r.item.Key) {
						in.selected = menuRemoveStr(in.selected, r.item.Key)
					} else {
						in.selected = append(in.selected, r.item.Key)
					}
				} else {
					in.selected = []string{r.item.Key}
				}
				if in.props.OnSelect != nil {
					in.props.OnSelect(append([]string(nil), in.selected...))
				}
			}
			if in.props.OnClick != nil {
				in.props.OnClick(r.item)
			}
			in.repaint()
			return
		}
	}
}

// paint draws the menu rows.
func (in *MenuInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	t := in.ctx.Theme
	// 菜单底。
	rendering.FillRect(pc, 0, 0, size.Width, size.Height, t.ColorBgContainer.R, t.ColorBgContainer.G, t.ColorBgContainer.B, t.ColorBgContainer.A)
	for _, r := range in.rows {
		switch r.item.Kind {
		case MenuItemKindDivider:
			rendering.FillRect(pc, 8, r.y, size.Width-16, 1, t.ColorSplit.R, t.ColorSplit.G, t.ColorSplit.B, t.ColorSplit.A)
			continue
		case MenuItemKindGroup:
			in.paintText(pc, r.item.Label, r.indent, r.y+r.h/2, t.FontSizeSM, t.ColorTextSecondary)
			continue
		}
		selected := menuContainsStr(in.selected, r.item.Key)
		if selected {
			rendering.FillRect(pc, 0, r.y, size.Width, r.h, t.ColorPrimaryBg.R, t.ColorPrimaryBg.G, t.ColorPrimaryBg.B, t.ColorPrimaryBg.A)
			// 左指示条。
			rendering.FillRect(pc, 0, r.y, 3, r.h, t.ColorPrimary.R, t.ColorPrimary.G, t.ColorPrimary.B, t.ColorPrimary.A)
		}
		col := t.ColorText
		if selected {
			col = t.ColorPrimary
		}
		if r.item.Disabled {
			col = t.ColorTextDisabled
		}
		x := r.indent
		if r.item.Icon != "" {
			rendering.FillRect(pc, x, r.y+r.h/2-7, 14, 14, col.R, col.G, col.B, col.A*0.7)
			x += 14 + 8
		}
		in.paintText(pc, r.item.Label, x, r.y+r.h/2, t.FontSize, col)
		// SubMenu 展开箭头（右）。
		if r.isParent {
			in.paintText(pc, "▾", size.Width-20, r.y+r.h/2, t.FontSizeSM, col)
		}
	}
}

func (in *MenuInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400}, Seed: in.ctx.Theme})
	th := fontSize * in.ctx.Theme.LineHeight
	lbl.SetOffset(rendering.Point{X: x, Y: cy - th/2})
	lbl.Paint(pc)
}

func (in *MenuInstance) repaint() {
	if in.face != nil {
		in.face.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *MenuInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the menu edges.
func (in *MenuInstance) Size() (float64, float64) { return in.width(), in.h }

// updateProps swaps props and refreshes.
func (in *MenuInstance) updateProps(p MenuProps) {
	in.props = p
	if p.SelectedSet {
		in.selected = append([]string(nil), p.SelectedKeys...)
	}
	if p.OpenSet {
		in.open = append([]string(nil), p.OpenKeys...)
	}
	in.refresh()
}

func menuContainsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func menuRemoveStr(s []string, v string) []string {
	var out []string
	for _, x := range s {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}
