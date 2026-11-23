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

// select_render.go — Select 实例模式（触发框 paint 面 + 下拉列表叠层）。
// 单选/多选/tags + 搜索过滤 + 清除；下拉用组件内 AbsoluteBox 叠层（不依赖
// F4 overlay 栈，audit 用 exists/geometry 定位）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// SelectInstance owns one mounted Select render tree.
type SelectInstance struct {
	props  SelectProps
	ctx    ScopeCtx
	r      SelectResolved
	live   []string // 非受控活值
	open   bool
	search string // 搜索过滤文本
	region *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
}

// BuildSelect constructs one Select render subtree.
func BuildSelect(ctx ScopeCtx, p SelectProps) *SelectInstance {
	c := ctx.Normalize()
	in := &SelectInstance{props: p, ctx: c, r: ResolveSelect(c.Theme, p)}
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
	} else {
		in.live = append([]string(nil), p.DefaultValue...)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// Value reports the live selected values.
func (in *SelectInstance) Value() []string { return SelectResolveValue(in.props, in.live) }

// IsOpen reports the popup state.
func (in *SelectInstance) IsOpen() bool { return in.open }

// filteredOptions returns the visible options (search filter).
func (in *SelectInstance) filteredOptions() []SelectOption {
	if in.search == "" {
		return in.props.Options
	}
	var out []SelectOption
	for _, o := range in.props.Options {
		if containsFold(o.Label, in.search) {
			out = append(out, o)
		}
	}
	return out
}

// width returns the trigger width.
func (in *SelectInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// refresh rebuilds the render tree.
func (in *SelectInstance) refresh() {
	in.r = ResolveSelect(in.ctx.Theme, in.props)
	w := in.width()
	h := in.r.Height

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("select-trigger-" + in.props.TrackID)

	totalH := h
	if in.open {
		lh := in.r.ListHeight
		if float64(len(in.filteredOptions()))*in.r.OptionHeight < lh {
			lh = float64(len(in.filteredOptions())) * in.r.OptionHeight
		}
		if lh > 0 {
			totalH = h + lh
		}
	}
	in.canvas = rendering.NewAbsoluteBox(w, totalH)
	in.canvas.Place(in.trigger, 0, 0)

	if in.open && len(in.filteredOptions()) > 0 {
		lh := float64(len(in.filteredOptions())) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		in.list = prim.NewCustomPaint(w, lh, in.paintList, true, nil)
		in.list.SetDebugName("select-list-" + in.props.TrackID)
		in.canvas.Place(in.list, 0, h)
	} else {
		in.list = nil
	}

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.canvas)
		reg.SetDebugName("select-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		reg.OnStateChange = in.repaint
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger (toggle) / list (select option) clicks.
func (in *SelectInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y < h {
		// 触发框点击：清除区 / 展开切换。
		w := in.width()
		if in.props.AllowClear && len(in.Value()) > 0 && x >= w-in.r.ClearIconSize-in.r.PadInline {
			in.clear()
			return
		}
		in.toggle()
		return
	}
	// 下拉列表点击：按行选选项。
	idx := int((y - h) / in.r.OptionHeight)
	opts := in.filteredOptions()
	if idx >= 0 && idx < len(opts) && !opts[idx].Disabled {
		in.selectOption(opts[idx])
	}
}

// toggle opens/closes the popup.
func (in *SelectInstance) toggle() {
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
}

// selectOption selects/deselects one option (mode-aware).
func (in *SelectInstance) selectOption(o SelectOption) {
	vals := append([]string(nil), in.Value()...)
	if SelectIsMultiple(in.props) {
		if SelectHas(vals, o.Value) {
			vals = removeStr(vals, o.Value)
			if in.props.OnDeselect != nil {
				in.props.OnDeselect(o.Value)
			}
		} else {
			if in.props.MaxCount > 0 && len(vals) >= in.props.MaxCount {
				return
			}
			vals = append(vals, o.Value)
			if in.props.OnSelect != nil {
				in.props.OnSelect(o.Value)
			}
		}
	} else {
		vals = []string{o.Value}
		if in.props.OnSelect != nil {
			in.props.OnSelect(o.Value)
		}
		in.open = false
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(false)
		}
	}
	if !in.props.ValueSet {
		in.live = vals
	}
	if in.props.OnChange != nil {
		in.props.OnChange(vals)
	}
	in.refresh()
}

// clear empties the selection.
func (in *SelectInstance) clear() {
	if !in.props.ValueSet {
		in.live = nil
	}
	if in.props.OnChange != nil {
		in.props.OnChange(nil)
	}
	in.refresh()
}

// paintTrigger draws the trigger box per live state.
func (in *SelectInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w, h := size.Width, size.Height
	variant := InputResolveVariant(InputProps{Variant: in.props.Variant, VariantSet: in.props.VariantSet})

	// 底 + 边框（复用 Input 边框规则）。
	if r.Bg.A > 0 {
		rendering.FillRoundRect(pc, 0, 0, w, h, r.Radius, r.Bg.R, r.Bg.G, r.Bg.B, r.Bg.A)
	}
	border := InputBorderColor(r.InputResolved, InputProps{Status: in.props.Status}, variant)
	if variant != InputVariantBorderless && border.A > 0 {
		bw := in.ctx.Theme.LineWidth
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
	}

	// 内容：单选=选中 label / 占位；多选=tag 列表。
	vals := in.Value()
	arrowX := w - r.PadInline - r.ShowArrowPad
	// 前缀（左侧图标占位，内容右移）。
	contentX := r.PadInline
	if in.props.Prefix != "" {
		in.paintGlyph(pc, r.PadInline, h/2, r.ClearIconSize, r.PlaceholderColor)
		contentX += r.ClearIconSize + r.AffixPadding
	}
	if SelectIsMultiple(in.props) {
		// 多选：左侧横向 tag（maxTagCount 截断）。
		cx := contentX
		shown := vals
		truncated := false
		if in.props.MaxTagCount > 0 && len(vals) > in.props.MaxTagCount {
			shown = vals[:in.props.MaxTagCount]
			truncated = true
		}
		for _, v := range shown {
			label := in.labelFor(v)
			tw := float64(len([]rune(label)))*r.FontSize*0.6 + r.AffixPadding*2
			th := r.MultipleItemHeight
			ty := (h - th) / 2
			rendering.FillRoundRect(pc, cx, ty, tw, th, r.RadiusSM, r.MultipleItemBg.R, r.MultipleItemBg.G, r.MultipleItemBg.B, r.MultipleItemBg.A)
			in.paintText(pc, label, cx+r.AffixPadding, h/2, r.FontSize, r.TextColor)
			cx += tw + r.AffixPadding
		}
		if truncated {
			in.paintText(pc, "+"+itoaInt(len(vals)-len(shown)), cx, h/2, r.FontSize, r.PlaceholderColor)
		}
		if len(vals) == 0 && in.props.Placeholder != "" {
			in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
		}
	} else {
		if in.props.ShowSearch && in.search != "" {
			in.paintText(pc, in.search, contentX, h/2, r.FontSize, r.TextColor)
		} else if len(vals) > 0 {
			in.paintText(pc, in.labelFor(vals[0]), contentX, h/2, r.FontSize, r.TextColor)
		} else if in.props.Placeholder != "" {
			in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
		}
	}
	// 清除图标（allowClear + 有值）。
	if in.props.AllowClear && len(vals) > 0 && !in.props.Disabled {
		in.paintGlyph(pc, arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	// 箭头（下三角占位）。
	in.paintGlyph(pc, arrowX, h/2, r.ClearIconSize, r.PlaceholderColor)
}

// paintList draws the dropdown option rows.
func (in *SelectInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	// 下拉底（selectorBg + 边框 + 阴影近似）。
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	vals := in.Value()
	opts := in.filteredOptions()
	for i, o := range opts {
		oy := float64(i) * r.OptionHeight
		selected := SelectHas(vals, o.Value)
		if selected {
			rendering.FillRect(pc, 0, oy, w, r.OptionHeight, r.OptionSelectedBg.R, r.OptionSelectedBg.G, r.OptionSelectedBg.B, r.OptionSelectedBg.A)
		}
		col := r.TextColor
		if o.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, o.Label, r.PadInline, oy+r.OptionHeight/2, r.OptionFontSize, col)
	}
}

func (in *SelectInstance) labelFor(v string) string {
	for _, o := range in.props.Options {
		if o.Value == v {
			return o.Label
		}
	}
	return v
}

func (in *SelectInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	lbl.SetOffset(rendering.Point{X: x, Y: cy - th/2})
	lbl.Paint(pc)
}

func (in *SelectInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

func (in *SelectInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.list != nil {
		in.list.MarkNeedsPaint()
	}
}

// Outer returns the render root.
func (in *SelectInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges.
func (in *SelectInstance) Size() (float64, float64) {
	h := in.r.Height
	if in.open && len(in.filteredOptions()) > 0 {
		lh := float64(len(in.filteredOptions())) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		h += lh
	}
	return in.width(), h
}

// updateProps swaps props and refreshes.
func (in *SelectInstance) updateProps(p SelectProps) {
	in.props = p
	if p.ValueSet {
		in.live = append([]string(nil), p.Value...)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveSelect(in.ctx.Theme, p)
	in.refresh()
}

func containsFold(s, sub string) bool {
	if sub == "" {
		return true
	}
	ls := toLower(s)
	lsub := toLower(sub)
	for i := 0; i+len(lsub) <= len(ls); i++ {
		if ls[i:i+len(lsub)] == lsub {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 32
		}
	}
	return string(b)
}

func removeStr(vs []string, v string) []string {
	var out []string
	for _, x := range vs {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}
