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

// auto_complete_render.go — AutoComplete 实例模式（可输入触发框 + 建议下拉
// 叠层）。输入内核 textinput.Box；下拉选项由输入文本过滤；backfill 回填。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// AutoCompleteInstance owns one mounted AutoComplete render tree.
type AutoCompleteInstance struct {
	props  AutoCompleteProps
	ctx    ScopeCtx
	r      SelectResolved // 复用 Select 几何
	box    *textinput.Box
	open   bool
	region *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
}

// BuildAutoComplete constructs one AutoComplete render subtree.
func BuildAutoComplete(ctx ScopeCtx, p AutoCompleteProps) *AutoCompleteInstance {
	c := ctx.Normalize()
	in := &AutoCompleteInstance{props: p, ctx: c}
	in.r = ResolveSelect(c.Theme, SelectProps{
		Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet,
		Status: p.Status, Disabled: p.Disabled, ListHeight: p.ListHeight,
	})
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.refresh()
	return in
}

// Text returns the live input text.
func (in *AutoCompleteInstance) Text() string {
	if in.box == nil || in.box.Editor() == nil {
		return in.props.Value
	}
	return in.box.Editor().Text()
}

// IsOpen reports the popup state.
func (in *AutoCompleteInstance) IsOpen() bool { return in.open }

func (in *AutoCompleteInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

// filtered returns options matching the input text.
func (in *AutoCompleteInstance) filtered() []SelectOption {
	txt := in.Text()
	if txt == "" {
		return in.props.Options
	}
	var out []SelectOption
	for _, o := range in.props.Options {
		if containsFold(o.Label, txt) || containsFold(o.Value, txt) {
			out = append(out, o)
		}
	}
	return out
}

// refresh rebuilds the render tree.
func (in *AutoCompleteInstance) refresh() {
	in.r = ResolveSelect(in.ctx.Theme, SelectProps{
		Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Status: in.props.Status, Disabled: in.props.Disabled, ListHeight: in.props.ListHeight,
	})
	w := in.width()
	h := in.r.Height

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("autocomplete-trigger-" + in.props.TrackID)

	// 编辑内核。
	ed := textinput.New()
	if in.props.ValueSet {
		ed.SetTextSimple(in.props.Value)
	} else if in.props.DefaultValue != "" {
		ed.SetTextSimple(in.props.DefaultValue)
	}
	ed.OnChange = func() {
		if in.props.OnChange != nil {
			in.props.OnChange(ed.Text())
		}
		in.refresh()
	}
	in.box = textinput.NewInputBox(ed, w-in.r.PadInline*2-in.r.ShowArrowPad, h-in.r.PadBlock*2, in.r.FontSize)
	in.box.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
	if in.props.Placeholder != "" {
		in.box.SetPlaceholder(in.props.Placeholder)
	}
	in.box.SetDisabled(in.props.Disabled)

	totalH := h
	opts := in.filtered()
	if in.open && len(opts) > 0 {
		lh := float64(len(opts)) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		totalH = h + lh
	}
	in.canvas = rendering.NewAbsoluteBox(w, totalH)
	in.canvas.Place(in.trigger, 0, 0)
	in.canvas.Place(in.box, in.r.PadInline, in.r.PadBlock)
	if in.open && len(opts) > 0 {
		lh := float64(len(opts)) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		in.list = prim.NewCustomPaint(w, lh, in.paintList, true, nil)
		in.list.SetDebugName("autocomplete-list-" + in.props.TrackID)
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
		reg.SetDebugName("autocomplete-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger/list clicks.
func (in *AutoCompleteInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y < h {
		// 触发框：展开。
		if !in.open {
			in.setOpen(true)
		}
		return
	}
	idx := int((y - h) / in.r.OptionHeight)
	opts := in.filtered()
	if idx >= 0 && idx < len(opts) && !opts[idx].Disabled {
		in.selectOption(opts[idx])
	}
}

// setOpen flips the popup.
func (in *AutoCompleteInstance) setOpen(o bool) {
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
	in.refresh()
}

// selectOption picks an option (backfill fills the input).
func (in *AutoCompleteInstance) selectOption(o SelectOption) {
	if in.props.Backfill {
		if ed := in.box.Editor(); ed != nil {
			ed.SetTextSimple(o.Label)
		}
	}
	if in.props.OnSelect != nil {
		in.props.OnSelect(o.Value)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(o.Value)
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
}

// paintTrigger draws the input box chrome (arrow + clear).
func (in *AutoCompleteInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	if in.props.AllowClear && in.Text() != "" && !in.props.Disabled {
		in.paintGlyph(pc, arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	in.paintGlyph(pc, arrowX, h/2, r.ClearIconSize, r.PlaceholderColor)
}

// paintList draws filtered suggestion rows.
func (in *AutoCompleteInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	for i, o := range in.filtered() {
		oy := float64(i) * r.OptionHeight
		col := r.TextColor
		if o.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, o.Label, r.PadInline, oy+r.OptionHeight/2, r.OptionFontSize, col)
	}
}

func (in *AutoCompleteInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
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

func (in *AutoCompleteInstance) paintGlyph(pc *rendering.PaintContext, x, cy, edge float64, col theme.Color) {
	rendering.FillRect(pc, x, cy-edge/2, edge, edge, col.R, col.G, col.B, col.A*0.7)
}

// Outer returns the render root.
func (in *AutoCompleteInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges.
func (in *AutoCompleteInstance) Size() (float64, float64) {
	h := in.r.Height
	opts := in.filtered()
	if in.open && len(opts) > 0 {
		lh := float64(len(opts)) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		h += lh
	}
	return in.width(), h
}

// FocusNode returns the edit focus node.
func (in *AutoCompleteInstance) FocusNode() any {
	if in.box == nil {
		return nil
	}
	return in.box.FocusNode()
}

// updateProps swaps props and refreshes.
func (in *AutoCompleteInstance) updateProps(p AutoCompleteProps) {
	in.props = p
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
