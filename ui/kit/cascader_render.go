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

// cascader_render.go — Cascader 实例模式（触发框 paint 面 + 多列级联下拉叠层）。
// 触发框复用 Input 几何；下拉每列一栏 controlItemWidth=111，选中列高亮，
// 点击有子节点→展开下一列，点击叶子→取值。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// CascaderInstance owns one mounted Cascader render tree.
type CascaderInstance struct {
	props   CascaderProps
	ctx     ScopeCtx
	r       CascaderResolved
	live    []string // 非受控活值（选中路径）
	active  []string // 当前展开路径（非叶子）
	open    bool
	region  *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	// onChanged rebuilds the owning widget state after runtime interaction
	// (open/expand/select/clear) so the declarative host re-renders the new
	// column tree and popup size.
	onChanged func()
}

// BuildCascader constructs one Cascader render subtree.
func BuildCascader(ctx ScopeCtx, p CascaderProps) *CascaderInstance {
	c := ctx.Normalize()
	in := &CascaderInstance{props: p, ctx: c, r: ResolveCascader(c.Theme, p)}
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
	} else {
		in.live = append([]string(nil), p.DefaultValue...)
	}
	in.active = append([]string(nil), in.live...)
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// Value reports the live selected path.
func (in *CascaderInstance) Value() []string { return append([]string(nil), in.live...) }

// IsOpen reports the popup state.
func (in *CascaderInstance) IsOpen() bool { return in.open }

// SelectedLabels returns the selected path labels.
func (in *CascaderInstance) SelectedLabels() []string {
	var labels []string
	nodes := in.props.Options
	for _, v := range in.live {
		found := false
		for _, n := range nodes {
			if n.Value == v {
				labels = append(labels, n.Label)
				nodes = n.Children
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return labels
}

func (in *CascaderInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return in.r.ControlWidth
}

// columns returns the visible columns (each a list of options at a depth).
func (in *CascaderInstance) columns() [][]CascaderOption {
	cols := [][]CascaderOption{in.props.Options}
	nodes := in.props.Options
	for _, v := range in.active {
		var next []CascaderOption
		for _, n := range nodes {
			if n.Value == v {
				next = n.Children
				break
			}
		}
		if len(next) == 0 {
			break
		}
		cols = append(cols, next)
		nodes = next
	}
	return cols
}

// refresh rebuilds the render tree.
func (in *CascaderInstance) refresh() {
	in.r = ResolveCascader(in.ctx.Theme, in.props)
	w := in.width()
	h := in.r.Height

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("cascader-trigger-" + in.props.TrackID)

	totalH := h
	var listW, listH float64
	if in.open {
		cols := in.columns()
		listW = float64(len(cols)) * in.r.ControlItemWidth
		for _, col := range cols {
			ch := float64(len(col)) * in.r.OptionHeight
			if ch > listH {
				listH = ch
			}
		}
		if listH > in.r.DropdownHeight {
			listH = in.r.DropdownHeight
		}
		if listH > 0 {
			totalH = h + listH + in.r.MenuPadding*2
		}
	}
	in.canvas = rendering.NewAbsoluteBox(w, totalH)
	in.canvas.Place(in.trigger, 0, 0)

	if in.open && listH > 0 {
		in.list = prim.NewCustomPaint(listW, listH+in.r.MenuPadding*2, in.paintList, true, nil)
		in.list.SetDebugName("cascader-list-" + in.props.TrackID)
		in.canvas.Place(in.list, 0, h)
	} else {
		in.list = nil
	}

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: in.props.TrackID}, in.canvas)
		reg.SetDebugName("cascader-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		reg.OnStateChange = in.repaint
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger toggle / column option clicks.
func (in *CascaderInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y < h {
		w := in.width()
		if CascaderAllowClear(in.props) && len(in.live) > 0 && x >= w-in.r.ClearIconSize-in.r.PadInline {
			in.clear()
			return
		}
		in.toggle()
		return
	}
	// 下拉列命中：列 = (x)/itemWidth，行 = (y - h - menuPad)/optionHeight。
	ly := y - h - in.r.MenuPadding
	if ly < 0 {
		return
	}
	colIdx := int(x / in.r.ControlItemWidth)
	rowIdx := int(ly / in.r.OptionHeight)
	cols := in.columns()
	if colIdx < 0 || colIdx >= len(cols) {
		return
	}
	col := cols[colIdx]
	if rowIdx < 0 || rowIdx >= len(col) {
		return
	}
	opt := col[rowIdx]
	if opt.Disabled {
		return
	}
	// 重设 active 路径到该列深度，再追加该节点。
	if colIdx <= len(in.active) {
		in.active = append([]string(nil), in.active[:colIdx]...)
	}
	in.active = append(in.active, opt.Value)
	// 有子节点且非 changeOnSelect：点击展开下一列（不取值）。
	if len(opt.Children) > 0 && !in.props.ChangeOnSelect {
		if in.props.ExpandTrigger == "hover" {
			// hover 触发：点击父节点仅展开高亮；取值靠点击叶子。
			in.refresh()
			in.notifyChanged()
			return
		}
		// click 触发：点击有子节点展开下一列。
		in.refresh()
		in.notifyChanged()
		return
	}
	in.commit(opt.Value, len(opt.Children) == 0)
}

func (in *CascaderInstance) notifyChanged() {
	if in.onChanged != nil {
		in.onChanged()
	}
}

// commit sets the selected path; closes when a leaf is chosen.
func (in *CascaderInstance) commit(leaf string, isLeaf bool) {
	if !in.props.ValueSet {
		in.live = append([]string(nil), in.active...)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(append([]string(nil), in.active...))
	}
	if isLeaf || !in.props.ChangeOnSelect {
		in.open = false
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(false)
		}
	}
	in.refresh()
	in.notifyChanged()
}

// toggle opens/closes the popup.
func (in *CascaderInstance) toggle() {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(!in.props.Open)
		}
		return
	}
	in.open = !in.open
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
	in.notifyChanged()
}

// clear empties the selection.
func (in *CascaderInstance) clear() {
	if !in.props.ValueSet {
		in.live = nil
	}
	in.active = nil
	if in.props.OnChange != nil {
		in.props.OnChange(nil)
	}
	in.refresh()
	in.notifyChanged()
}

// paintTrigger draws the trigger box (reuses Input border geometry).
func (in *CascaderInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	variant := InputResolveVariant(InputProps{Variant: in.props.Variant, VariantSet: in.props.VariantSet})
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	border := InputBorderColor(r.InputResolved, InputProps{Status: in.props.Status}, variant)
	if variant != InputVariantBorderless && border.A > 0 {
		bw := in.ctx.Theme.LineWidth
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
	}
	arrowX := w - r.PadInline - r.ShowArrowPad
	contentX := r.PadInline
	if in.props.Prefix != "" {
		in.paintGlyph(pc, r.PadInline, h/2, r.ClearIconSize, r.PlaceholderColor)
		contentX += r.ClearIconSize + r.AffixPadding
	}
	labels := in.SelectedLabels()
	if len(labels) > 0 {
		in.paintText(pc, CascaderResolveDisplay(in.props, labels), contentX, h/2, r.FontSize, r.TextColor)
	} else if in.props.Placeholder != "" {
		in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
	}
	if CascaderAllowClear(in.props) && len(in.live) > 0 && !in.props.Disabled {
		in.paintGlyph(pc, arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	in.paintGlyph(pc, arrowX, h/2, r.ClearIconSize, r.PlaceholderColor)
}

// paintList draws the multi-column cascade menu.
func (in *CascaderInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	// 下拉底（白底 + 圆角）。
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	cols := in.columns()
	for ci, col := range cols {
		cx := float64(ci) * r.ControlItemWidth
		for ri, opt := range col {
			oy := r.MenuPadding + float64(ri)*r.OptionHeight
			selected := ci < len(in.active) && in.active[ci] == opt.Value
			if selected {
				rendering.FillRect(pc, cx, oy, r.ControlItemWidth, r.OptionHeight, r.OptionSelectedBg.R, r.OptionSelectedBg.G, r.OptionSelectedBg.B, r.OptionSelectedBg.A)
			}
			col2 := r.OptionSelectedColor
			weight := 400
			if selected {
				weight = 600
			}
			if opt.Disabled {
				col2 = r.DisabledColor
			}
			in.paintTextW(pc, opt.Label, cx+r.OptionPadH, oy+r.OptionHeight/2, r.OptionFontSize, col2, weight)
			// 有子节点：右侧展开箭头。
			if len(opt.Children) > 0 {
				ax := cx + r.ControlItemWidth - r.OptionPadH - 6
				in.paintGlyph(pc, ax, oy+r.OptionHeight/2, 8, r.PlaceholderColor)
			}
		}
		// 列分隔线。
		if ci < len(cols)-1 {
			rendering.FillRect(pc, cx+r.ControlItemWidth-1, 0, 1, size.Height, in.ctx.Theme.ColorSplit.R, in.ctx.Theme.ColorSplit.G, in.ctx.Theme.ColorSplit.B, in.ctx.Theme.ColorSplit.A)
		}
	}
}

func (in *CascaderInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	in.paintTextW(pc, text, x, cy, fontSize, col, 400)
}

func (in *CascaderInstance) paintTextW(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color, weight int) {
	if text == "" {
		return
	}
	w := 400
	if weight > 400 {
		w = 600
	}
	lbl := prim.NewLabel(prim.LabelProps{Text: text, Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: prim.FontWeight(w)}, Seed: in.ctx.Theme, Face: in.ctx.Face})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy - th/2)
}

func (in *CascaderInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

func (in *CascaderInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.list != nil {
		in.list.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *CascaderInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the outer edges.
func (in *CascaderInstance) Size() (float64, float64) {
	h := in.r.Height
	if in.open {
		cols := in.columns()
		lh := 0.0
		for _, col := range cols {
			ch := float64(len(col)) * in.r.OptionHeight
			if ch > lh {
				lh = ch
			}
		}
		if lh > in.r.DropdownHeight {
			lh = in.r.DropdownHeight
		}
		if lh > 0 {
			h += lh + in.r.MenuPadding*2
		}
	}
	return in.width(), h
}

// updateProps swaps props and refreshes.
func (in *CascaderInstance) updateProps(p CascaderProps) {
	in.props = p
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
		in.active = append([]string(nil), p.Value...)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveCascader(in.ctx.Theme, p)
	in.refresh()
}
