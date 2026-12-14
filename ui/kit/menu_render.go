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

// menu_render.go — Menu 实例（横向/纵向/内嵌三模式）。
// 纵向/横向的子菜单走 F4 PopupHost 浮层（右开/下开，间隙 0，朝向侧 padding 8）；
// 内嵌模式子菜单就地展开。几何对齐官方 6.5.1 menu DOM 读数。

import (
	"fmt"
	"math"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// MenuInstance owns one mounted Menu render tree.
type MenuInstance struct {
	props    MenuProps
	ctx      ScopeCtx
	r        MenuResolved
	selected []string
	open     []string
	region   *behavior.InteractiveRegion
	face     *rendering.RenderBox
	outer    rendering.RenderObject
	rows     []menuRow
	icons    []*rendering.RenderBox
	subBg    []rendering.Rect
	w, h     float64

	triggerRO            rendering.RenderObject
	popups               *PopupRegistry
	viewportW, viewportH float64
	scroll               float64
	activeKey, activeID  string
	delay                hoverDelay
	onChanged            func()
}

type menuRow struct {
	item     MenuItem
	kind     MenuItemKind
	depth    int
	x, y, w  float64
	h        float64
	padH     float64
	isParent bool
}

// BuildMenu constructs one Menu render subtree.
func BuildMenu(ctx ScopeCtx, p MenuProps) *MenuInstance {
	c := ctx.Normalize()
	in := &MenuInstance{props: p, ctx: c, r: ResolveMenu(c.Theme, p)}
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

// RowHeight reports the root row height (public for facts).
func (in *MenuInstance) RowHeight() float64 { return in.r.ItemH }

func (in *MenuInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return in.w
}

// refresh rebuilds layout + paint face.
func (in *MenuInstance) refresh() {
	in.r = ResolveMenu(in.ctx.Theme, in.props)
	in.layout()
	in.buildIcons()
	in.face = prim.NewCustomPaint(in.w, in.h, in.paint, true, nil)
	in.face.SetDebugName("menu-" + in.props.TrackID)
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID, OnHoverPoint: in.onHoverPoint}, in.face)
	reg.OnTapAt = in.onTapAt
	reg.OnStateChange = in.onStateChange
	in.region = reg
	in.outer = reg
}

// layout flattens rows per mode（官方读数：横向 46；纵向/内嵌 40+4；组标题 38）.
func (in *MenuInstance) layout() {
	r := in.r
	probe := prim.NewLabel(prim.LabelProps{Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	textW := func(s string) float64 { return probe.MeasureWidth(s) }
	iconW := func(it MenuItem) float64 {
		if it.Icon != "" {
			return r.IconSize + r.IconGap
		}
		return 0
	}
	in.rows = nil
	in.subBg = nil

	switch {
	case in.props.Mode == MenuModeHorizontal:
		x := 0.0
		var rows []menuRow
		for _, it := range in.props.Items {
			if it.Kind == MenuItemKindDivider {
				x += 8
				continue
			}
			w := r.ItemPadH*2 + iconW(it) + textW(it.Label)
			rows = append(rows, menuRow{item: it, kind: it.Kind, x: x, y: 0, w: w, h: r.ItemH, padH: r.ItemPadH, isParent: it.Kind == MenuItemKindSubMenu})
			x += w
		}
		// 官方水平 overflow：空间不足时末尾收纳为 ... 子菜单。
		if in.props.Width > 0 && x > in.props.Width {
			overflowText := "..."
			overflowW := r.ItemPadH*2 + textW(overflowText)
			var hidden []MenuItem
			total := x
			for len(rows) > 0 && total+overflowW > in.props.Width {
				last := rows[len(rows)-1]
				rows = rows[:len(rows)-1]
				total -= last.w
				hidden = append([]MenuItem{last.item}, hidden...)
			}
			if len(hidden) > 0 {
				ov := MenuItem{Kind: MenuItemKindSubMenu, Key: "__menu_overflow__", Label: overflowText, Children: hidden}
				rows = append(rows, menuRow{item: ov, kind: MenuItemKindSubMenu, x: total, y: 0, w: overflowW, h: r.ItemH, padH: r.ItemPadH, isParent: true})
				total += overflowW
			}
			x = total
		}
		in.rows = rows
		in.w = x
		if in.props.Width > 0 {
			in.w = in.props.Width
		}
		in.h = r.ItemH
	case in.props.Popup:
		// 浮层纵向菜单：分组标题 + 组内条目（左内距 28、条目圆角 4、块内距 4）。
		maxW := 160.0
		var walk func(items []MenuItem, depth int, inGroup bool) float64
		walk = func(items []MenuItem, depth int, inGroup bool) float64 {
			y := 0.0
			for _, it := range items {
				switch it.Kind {
				case MenuItemKindDivider:
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 4, y: y, w: 0, h: 9, padH: 0})
					y += 9
				case MenuItemKindGroup:
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 0, y: y, w: 0, h: r.GroupH, padH: r.GroupPadH})
					y += r.GroupH
					cy := walk(it.Children, depth+1, true)
					y += cy
				default:
					padH := r.ItemPadH
					if inGroup {
						padH = r.PopupPadL
					}
					cw := padH*2 + iconW(it) + textW(it.Label)
					if cw > maxW {
						maxW = cw
					}
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 4, y: y + 4, w: 0, h: r.ItemH, padH: padH})
					y += r.ItemH + 4
				}
			}
			return y
		}
		in.w = maxW
		in.h = 8 + walk(in.props.Items, 0, false)
		in.w = math.Max(in.w, 160)
		for i := range in.rows {
			if in.rows[i].kind == MenuItemKindGroup {
				in.rows[i].w = in.w
			} else {
				in.rows[i].w = in.w - 8
			}
		}
	case in.props.Mode == MenuModeVertical:
		y := 4.0
		for _, it := range in.props.Items {
			if it.Kind == MenuItemKindDivider {
				in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, x: 4, y: y, w: in.props.Width - 8, h: 9, padH: 0})
				y += 9
				continue
			}
			in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, x: 4, y: y, w: in.props.Width - 8, h: r.ItemH, padH: r.ItemPadH, isParent: it.Kind == MenuItemKindSubMenu})
			y += r.ItemH + 4
		}
		in.w = in.props.Width
		in.h = y
	default: // inline
		y := 4.0
		var walk func(items []MenuItem, depth int)
		walk = func(items []MenuItem, depth int) {
			for _, it := range items {
				switch it.Kind {
				case MenuItemKindDivider:
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 4, y: y, w: in.props.Width - 8, h: 9})
					y += 9
				case MenuItemKindGroup:
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 0, y: y, w: in.props.Width, h: r.GroupH, padH: in.r.MenuGroupPadHAt(depth)})
					y += r.GroupH
					walk(it.Children, depth+1)
				case MenuItemKindSubMenu:
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 4, y: y, w: in.props.Width - 8, h: r.ItemH, padH: in.r.MenuItemPadHAt(depth), isParent: true})
					y += r.ItemH + 4
					if menuContainsStr(in.open, it.Key) {
						start := y
						walk(it.Children, depth+1)
						in.subBg = append(in.subBg, rendering.Rect{Min: rendering.Point{X: 0, Y: start}, Max: rendering.Point{X: in.props.Width, Y: y}})
					}
				default:
					in.rows = append(in.rows, menuRow{item: it, kind: it.Kind, depth: depth, x: 4, y: y, w: in.props.Width - 8, h: r.ItemH, padH: in.r.MenuItemPadHAt(depth)})
					y += r.ItemH + 4
				}
			}
		}
		walk(in.props.Items, 0)
		in.w = in.props.Width
		in.h = y + 4
	}
}

// buildIcons creates per-row icon paint nodes.
func (in *MenuInstance) buildIcons() {
	in.icons = make([]*rendering.RenderBox, len(in.rows))
	for i, row := range in.rows {
		if row.item.Icon == "" || row.kind == MenuItemKindGroup || row.kind == MenuItemKindDivider {
			continue
		}
		col := in.itemColor(row)
		glyph, th := PopconfirmIconName(row.item.Icon)
		in.icons[i] = prim.NewCustomPaint(in.r.IconSize, in.r.IconSize, func(pc *rendering.PaintContext, size rendering.Size) {
			prim.PaintAntdIcon(pc, size.Width, glyph, th, col, col, false)
		}, true, nil)
	}
}

// itemColor resolves text color for one row.
func (in *MenuInstance) itemColor(row menuRow) theme.Color {
	if row.item.Disabled {
		return in.r.Disabled
	}
	if menuContainsStr(in.selected, row.item.Key) {
		return in.r.SelectedFg
	}
	return in.r.TextColor
}

// onTapAt routes select / inline expand / popup open.
func (in *MenuInstance) onTapAt(x, y float64) {
	for _, row := range in.rows {
		if x < 0 || x > row.x+row.w || y < row.y || y >= row.y+row.h {
			continue
		}
		switch row.kind {
		case MenuItemKindDivider, MenuItemKindGroup:
			return
		}
		if row.item.Disabled {
			return
		}
		if row.kind == MenuItemKindSubMenu {
			if in.props.Mode == MenuModeInline {
				if menuContainsStr(in.open, row.item.Key) {
					in.open = menuRemoveStr(in.open, row.item.Key)
				} else {
					in.open = append(in.open, row.item.Key)
				}
				if in.props.OnOpenChange != nil {
					in.props.OnOpenChange(append([]string(nil), in.open...))
				}
				in.refresh()
				return
			}
			in.openPopup(row)
			return
		}
		if MenuSelectable(in.props) {
			if in.props.Multiple {
				if menuContainsStr(in.selected, row.item.Key) {
					in.selected = menuRemoveStr(in.selected, row.item.Key)
				} else {
					in.selected = append(in.selected, row.item.Key)
				}
			} else {
				in.selected = []string{row.item.Key}
			}
			if in.props.OnSelect != nil {
				in.props.OnSelect(append([]string(nil), in.selected...))
			}
		}
		if in.props.OnClick != nil {
			in.props.OnClick(row.item)
		}
		if row.item.Href != "" && in.props.OnLinkClick != nil {
			in.props.OnLinkClick(row.item.Href)
		}
		in.face.MarkNeedsPaint()
		return
	}
}

// onHoverPoint opens submenu popups (vertical/horizontal) on hover.
func (in *MenuInstance) onHoverPoint(x, y float64) {
	if in.props.Mode == MenuModeInline || in.props.Popup {
		return
	}
	for _, row := range in.rows {
		if x >= row.x && x <= row.x+row.w && y >= row.y && y < row.y+row.h {
			if row.kind == MenuItemKindSubMenu && !row.item.Disabled {
				in.openPopup(row)
			}
			return
		}
	}
}

// onStateChange closes the popup when the pointer leaves the menu.
func (in *MenuInstance) onStateChange() {
	if in.region == nil || in.activeKey == "" {
		return
	}
	if !in.region.States().Has(scope.StateHover) {
		in.delay.Schedule(0.1, func() { in.closePopup(true) })
	}
}

// openPopup registers the submenu popup (PopupHost out-of-flow).
func (in *MenuInstance) openPopup(row menuRow) {
	if in.popups == nil || in.triggerRO == nil {
		return
	}
	if row.item.Key == in.activeKey {
		in.delay.Cancel()
		return
	}
	in.closePopup(false)
	pp := MenuProps{
		Items: row.item.Children, Mode: MenuModeVertical, Theme: in.props.Theme, Popup: true,
		Selectable: in.props.Selectable, SelectableSet: in.props.SelectableSet, Multiple: in.props.Multiple,
		SelectedKeys: append([]string(nil), in.selected...), SelectedSet: true,
		OnSelect: in.props.OnSelect, OnClick: in.props.OnClick,
		TrackID: in.props.TrackID + ".sub." + row.item.Key,
	}
	tmp := BuildMenu(in.ctx, pp)
	iw, ih := tmp.Size()
	// 官方浮层只在朝向侧留 padding（下开→顶部 8；右开→左侧 8）。
	padX, padY := 0.0, in.r.PopupPad
	place := overlay.BottomLeft
	if in.props.Mode == MenuModeVertical {
		padX, padY = in.r.PopupPad, 0
		place = overlay.RightTop
	}
	w := iw + padX
	h := ih + padY
	menuAbs := AbsRenderRect(in.triggerRO)
	anchorLeft := menuAbs.Min.X + row.x + in.r.ItemPadH
	anchorW := math.Max(1, row.w-2*in.r.ItemPadH)
	if in.props.Mode == MenuModeVertical {
		anchorLeft = menuAbs.Min.X + row.x + in.r.ItemPadH
		anchorW = math.Max(1, row.x+row.w-anchorLeft)
	}
	anchor := rendering.NewRect(anchorLeft, menuAbs.Min.Y+row.y, anchorW, row.h)
	id := in.popupIDFor(row.item.Key)
	content := Padding(EdgeInsets{Top: padY, Left: padX}, Menu(pp))
	in.popups.Set(id, PopupEntry{
		Anchor: anchor, Width: w, Height: h, Placement: place, Gap: 0,
		Motion:        "slide-up",
		Content:       content,
		OnDismiss:     func() { in.closePopup(true) },
		OnHoverInside: in.delay.Cancel,
	})
	in.activeKey = row.item.Key
	in.activeID = id
	if !menuContainsStr(in.open, row.item.Key) {
		in.open = append(in.open, row.item.Key)
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(append([]string(nil), in.open...))
		}
	}
	if in.onChanged != nil {
		in.onChanged()
	}
}

// closePopup clears the active submenu popup.
func (in *MenuInstance) closePopup(notify bool) {
	if in.activeID != "" && in.popups != nil {
		in.popups.Clear(in.activeID)
	}
	if in.activeKey != "" {
		in.open = menuRemoveStr(in.open, in.activeKey)
		if notify && in.props.OnOpenChange != nil {
			in.props.OnOpenChange(append([]string(nil), in.open...))
		}
	}
	in.activeKey = ""
	in.activeID = ""
	if notify && in.onChanged != nil {
		in.onChanged()
	}
}

func (in *MenuInstance) popupIDFor(key string) string {
	base := in.props.TrackID
	if base == "" {
		base = fmt.Sprintf("menu-%p", in)
	}
	return base + ".sub." + key
}

// paint draws menu bg + rows.
func (in *MenuInstance) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	if in.props.Popup {
		rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.PopupRadius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	} else {
		rendering.FillRect(pc, 0, 0, size.Width, size.Height, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
		if in.props.Mode == MenuModeHorizontal && r.Split.A > 0 {
			rendering.FillRect(pc, 0, size.Height-1, size.Width, 1, r.Split.R, r.Split.G, r.Split.B, r.Split.A)
		}
	}
	for _, bg := range in.subBg {
		rendering.FillRect(pc, bg.Min.X, bg.Min.Y, bg.Max.X-bg.Min.X, bg.Max.Y-bg.Min.Y, r.SubBg.R, r.SubBg.G, r.SubBg.B, 1)
	}
	for i, row := range in.rows {
		switch row.kind {
		case MenuItemKindDivider:
			rendering.FillRect(pc, row.x+4, row.y+4, row.w-8, 1, r.Split.R, r.Split.G, r.Split.B, r.Split.A)
			continue
		case MenuItemKindGroup:
			in.paintText(pc, row.item.Label, row.padH, row.y+r.GroupPadV, r.FontSize, r.GroupColor)
			continue
		}
		selected := menuContainsStr(in.selected, row.item.Key)
		if selected {
			if in.props.Mode == MenuModeHorizontal {
				rendering.FillRect(pc, row.x, row.y+row.h-2, row.w, 2, r.SelectedFg.R, r.SelectedFg.G, r.SelectedFg.B, r.SelectedFg.A)
			} else if r.ItemRadius > 0 {
				rendering.FillRoundRect(pc, row.x, row.y, row.w, row.h, r.ItemRadius, r.SelectedBg.R, r.SelectedBg.G, r.SelectedBg.B, r.SelectedBg.A)
			} else {
				rendering.FillRect(pc, row.x, row.y, row.w, row.h, r.SelectedBg.R, r.SelectedBg.G, r.SelectedBg.B, r.SelectedBg.A)
			}
		}
		x := row.x + row.padH
		if row.item.Icon != "" {
			if i < len(in.icons) && in.icons[i] != nil {
				pc.PaintChildAt(in.icons[i], x, row.y+(row.h-r.IconSize)/2)
			}
			x += r.IconSize + r.IconGap
		}
		col := in.itemColor(row)
		if row.item.LabelWidget == nil {
			in.paintText(pc, row.item.Label, x, row.y+(row.h-r.FontSize*r.LineHeight)/2, r.FontSize, col)
		}
		if row.isParent && in.props.Mode != MenuModeHorizontal {
			in.paintChevron(pc, row.x+row.w-14, row.y+row.h/2, col)
		}
	}
}

// paintChevron draws the submenu caret (▸).
func (in *MenuInstance) paintChevron(pc *rendering.PaintContext, x, cy float64, col theme.Color) {
	path := rendering.NewPath()
	path.MoveTo(x, cy-3)
	path.LineTo(x+4, cy)
	path.LineTo(x, cy+3)
	path.Close()
	rendering.FillPath(pc, path, col.R, col.G, col.B, col.A)
}

func (in *MenuInstance) paintText(pc *rendering.PaintContext, text string, x, y, fontSize float64, col theme.Color) {
	paintKitText(pc, in.ctx, text, x, y, fontSize, col)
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

// SetWindow wires the owning window (popup registry + hover-close delay).
func (in *MenuInstance) SetWindow(w *Window) {
	in.delay.win = w
}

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
