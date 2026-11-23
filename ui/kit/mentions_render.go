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

// mentions_render.go — Mentions 实例模式（多行输入内核 + @ 触发建议下拉叠层）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// MentionsInstance owns one mounted Mentions render tree.
type MentionsInstance struct {
	props  MentionsProps
	ctx    ScopeCtx
	r      SelectResolved // 复用 Select 几何（optionHeight 等）
	box    *textinput.Box
	open   bool
	region *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
}

// BuildMentions constructs one Mentions render subtree.
func BuildMentions(ctx ScopeCtx, p MentionsProps) *MentionsInstance {
	c := ctx.Normalize()
	in := &MentionsInstance{props: p, ctx: c}
	in.r = ResolveSelect(c.Theme, SelectProps{Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet, Status: p.Status})
	in.refresh()
	return in
}

// Text returns the live input text.
func (in *MentionsInstance) Text() string {
	if in.box == nil || in.box.Editor() == nil {
		return in.props.Value
	}
	return in.box.Editor().Text()
}

// IsOpen reports the popup state.
func (in *MentionsInstance) IsOpen() bool { return in.open }

func (in *MentionsInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 240
}

func (in *MentionsInstance) height() float64 {
	rows := in.props.Rows
	if rows <= 0 {
		rows = 3
	}
	return float64(rows)*in.r.FontSize*in.ctx.Theme.LineHeight + in.r.PadBlock*2
}

// refresh rebuilds the render tree.
func (in *MentionsInstance) refresh() {
	in.r = ResolveSelect(in.ctx.Theme, SelectProps{Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet, Status: in.props.Status})
	w := in.width()
	h := in.height()

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("mentions-trigger-" + in.props.TrackID)

	ed := textinput.New()
	if in.props.ValueSet {
		ed.SetTextSimple(in.props.Value)
	} else if in.props.DefaultValue != "" {
		ed.SetTextSimple(in.props.DefaultValue)
	}
	ed.OnChange = func() {
		txt := ed.Text()
		if in.props.OnChange != nil {
			in.props.OnChange(txt)
		}
		// 检测 @ 触发。
		in.detectTrigger(txt)
	}
	in.box = textinput.NewMultiLineInputBox(ed, w-in.r.PadInline*2, h-in.r.PadBlock*2, in.r.FontSize)
	in.box.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
	if in.props.Placeholder != "" {
		in.box.SetPlaceholder(in.props.Placeholder)
	}
	in.box.SetDisabled(in.props.Disabled)

	totalH := h
	if in.open && len(in.props.Options) > 0 {
		lh := float64(len(in.props.Options)) * in.r.OptionHeight
		if lh > 250 {
			lh = 250
		}
		totalH = h + lh
	}
	in.canvas = rendering.NewAbsoluteBox(w, totalH)
	in.canvas.Place(in.trigger, 0, 0)
	in.canvas.Place(in.box, in.r.PadInline, in.r.PadBlock)
	if in.open && len(in.props.Options) > 0 {
		lh := float64(len(in.props.Options)) * in.r.OptionHeight
		if lh > 250 {
			lh = 250
		}
		in.list = prim.NewCustomPaint(w, lh, in.paintList, true, nil)
		in.list.SetDebugName("mentions-list-" + in.props.TrackID)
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
		reg.SetDebugName("mentions-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// detectTrigger opens the popup when the text ends with the prefix.
func (in *MentionsInstance) detectTrigger(txt string) {
	prefix := MentionsPrefix(in.props)
	if len(txt) >= len(prefix) && txt[len(txt)-len(prefix):] == prefix {
		in.open = true
		if in.props.OnSearch != nil {
			in.props.OnSearch("", prefix)
		}
	} else {
		in.open = false
	}
}

// onTapAt routes list clicks.
func (in *MentionsInstance) onTapAt(x, y float64) {
	h := in.height()
	if y < h || !in.open {
		return
	}
	idx := int((y - h) / in.r.OptionHeight)
	if idx >= 0 && idx < len(in.props.Options) && !in.props.Options[idx].Disabled {
		in.selectOption(in.props.Options[idx])
	}
}

// selectOption inserts the selected option after the prefix.
func (in *MentionsInstance) selectOption(o SelectOption) {
	prefix := MentionsPrefix(in.props)
	split := MentionsSplit(in.props)
	ed := in.box.Editor()
	if ed != nil {
		txt := ed.Text()
		// 去掉末尾 prefix，拼 name + split。
		if len(txt) >= len(prefix) && txt[len(txt)-len(prefix):] == prefix {
			txt = txt[:len(txt)-len(prefix)]
		}
		txt += o.Label + split
		ed.SetTextSimple(txt)
		if in.props.OnChange != nil {
			in.props.OnChange(txt)
		}
	}
	if in.props.OnSelect != nil {
		in.props.OnSelect(o, prefix)
	}
	in.open = false
	in.refresh()
}

// paintTrigger draws the textarea chrome.
func (in *MentionsInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	// 清除图标（allowClear + 有文本：右上角）。
	if in.props.AllowClear && in.Text() != "" && !in.props.Disabled {
		sz := r.FontSize
		rendering.FillRect(pc, w-r.PadInline-sz, r.PadBlock, sz, sz, r.PlaceholderColor.R, r.PlaceholderColor.G, r.PlaceholderColor.B, r.PlaceholderColor.A*0.7)
	}
}

// paintList draws the @ suggestion rows.
func (in *MentionsInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	for i, o := range in.props.Options {
		oy := float64(i) * r.OptionHeight
		col := r.TextColor
		if o.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, o.Label, r.PadInline, oy+r.OptionHeight/2, r.OptionFontSize, col)
	}
}

func (in *MentionsInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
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

// Outer returns the render root.
func (in *MentionsInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges.
func (in *MentionsInstance) Size() (float64, float64) {
	h := in.height()
	if in.open && len(in.props.Options) > 0 {
		lh := float64(len(in.props.Options)) * in.r.OptionHeight
		if lh > 250 {
			lh = 250
		}
		h += lh
	}
	return in.width(), h
}

// FocusNode returns the edit focus node.
func (in *MentionsInstance) FocusNode() any {
	if in.box == nil {
		return nil
	}
	return in.box.FocusNode()
}

// updateProps swaps props and refreshes.
func (in *MentionsInstance) updateProps(p MentionsProps) {
	in.props = p
	in.refresh()
}
