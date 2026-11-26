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

// mentions_render.go — Mentions 实例模式（多行输入内核 + 前缀触发建议下拉
// 叠层）。输入内核 textinput.Box（持久编辑器，复用 AutoComplete/Select 的
// ShowSearch 接线）；前缀（默认 @）触发建议，输入对建议实时过滤，键盘
// ↑↓ 高亮 / Enter 选中插入 / Esc 关闭。

import (
	"strings"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// MentionsInstance owns one mounted Mentions render tree.
type MentionsInstance struct {
	props  MentionsProps
	ctx    ScopeCtx
	r      SelectResolved // 复用 Select 几何（optionHeight 等）
	ed     *textinput.Editor
	box    *textinput.Box
	search string // 当前文本（真源；编辑器同步到它）
	open   bool
	active int // 高亮建议序号
	region *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
	// scrollY 为 @ 建议列表虚拟滚动偏移（仅当内容 > 250 时生效）。
	scrollY float64
}

// BuildMentions constructs one Mentions render subtree.
func BuildMentions(ctx ScopeCtx, p MentionsProps) *MentionsInstance {
	c := ctx.Normalize()
	in := &MentionsInstance{props: p, ctx: c, active: -1, popupID: "men-popup-" + p.TrackID}
	in.r = ResolveSelect(c.Theme, SelectProps{Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet, Status: p.Status})
	in.refresh()
	return in
}

// Text returns the live input text.
func (in *MentionsInstance) Text() string { return in.search }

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

// mentionQuery reports whether the caret sits in an active mention token and,
// if so, the text typed after the prefix (used to filter suggestions).
func (in *MentionsInstance) mentionQuery(txt string) (bool, string) {
	prefix := MentionsPrefix(in.props)
	idx := strings.LastIndex(txt, prefix)
	if idx < 0 {
		return false, ""
	}
	after := txt[idx+len(prefix):]
	// 建议 token 内不含空白/换行（出现即视为 token 结束）。
	if strings.ContainsAny(after, " \t\n\r") {
		return false, ""
	}
	return true, after
}

// filteredOptions returns suggestions matching the active mention query.
func (in *MentionsInstance) filteredOptions() []SelectOption {
	if !in.open {
		return in.props.Options
	}
	_, q := in.mentionQuery(in.search)
	if q == "" {
		return in.props.Options
	}
	var out []SelectOption
	for _, o := range in.props.Options {
		if containsFold(o.Label, q) || containsFold(o.Value, q) {
			out = append(out, o)
		}
	}
	return out
}

// refresh rebuilds the render tree.
func (in *MentionsInstance) refresh() {
	in.r = ResolveSelect(in.ctx.Theme, SelectProps{Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet, Status: in.props.Status})
	w := in.width()
	h := in.height()

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("mentions-trigger-" + in.props.TrackID)

	// 编辑内核只建一次（持久编辑器）；刷新不重建，否则每次键入文本归零。
	if in.box == nil {
		in.ed = textinput.New()
		in.box = textinput.NewMultiLineInputBox(in.ed, w-in.r.PadInline*2, h-in.r.PadBlock*2, in.r.FontSize)
		in.box.SetOwnChrome(false)
		in.box.SetFace(in.ctx.Face)
		in.box.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
		if in.props.Placeholder != "" {
			in.box.SetPlaceholder(in.props.Placeholder)
		}
		in.box.SetDisabled(in.props.Disabled)
		// 保留 box 的文本 sync，再叠加组件回调（建盒后再设，避免被 b.sync 覆盖）。
		boxSync := in.ed.OnChange
		in.ed.OnChange = func() {
			if boxSync != nil {
				boxSync()
			}
			in.onTextChanged(in.ed.Text())
		}
		in.box.SetKeyHook(in.onKey)
		if in.props.ValueSet {
			in.search = in.props.Value
		} else if in.props.DefaultValue != "" {
			in.search = in.props.DefaultValue
		}
		if in.search != "" {
			in.ed.SetTextSimple(in.search)
		}
	} else {
		in.box.SetDisabled(in.props.Disabled)
		if in.props.ValueSet && in.ed.Text() != in.props.Value {
			in.search = in.props.Value
			in.ed.SetTextSimple(in.search)
		}
	}

	if in.ed != nil {
		in.ed.SetReadOnly(in.props.ReadOnly)
	}

	opts := in.filteredOptions()
	in.list = nil
	if in.open && len(opts) > 0 {
		lh := float64(len(opts)) * in.r.OptionHeight
		if lh > 250 {
			lh = 250
		}
		// 虚拟滚动：scrollY 钳制到 [0, 内容高-可见高]。
		contentH := float64(len(opts)) * in.r.OptionHeight
		maxScroll := contentH - lh
		if maxScroll < 0 {
			maxScroll = 0
		}
		if in.scrollY > maxScroll {
			in.scrollY = maxScroll
		}
		if in.scrollY < 0 {
			in.scrollY = 0
		}
		in.list = prim.NewCustomPaint(w, lh, in.paintList, true, nil)
		in.list.SetDebugName("mentions-list-" + in.props.TrackID)
	}
	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	in.canvas.Place(in.box, in.r.PadInline, in.r.PadBlock)
	// 建议下拉由窗口 PopupHost 出流渲染（不再放进本组件 canvas）。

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

func (in *MentionsInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow suggestion dropdown.
func (in *MentionsInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.list != nil {
		lh := float64(len(in.filteredOptions())) * in.r.OptionHeight
		if lh > 250 {
			lh = 250
		}
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.width(), Height: lh,
			Placement: in.popupPlacement(), Content: in.popupContent(), OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *MentionsInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.list},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnWheel: in.onListWheel})
}

// popupPlacement maps the official placement prop to overlay.Placement.
func (in *MentionsInstance) popupPlacement() overlay.Placement {
	if in.props.Placement != "" {
		return overlay.Placement(in.props.Placement)
	}
	return overlay.Bottom
}

// dismiss closes the dropdown on outside-click.
func (in *MentionsInstance) dismiss() {
	if !in.open {
		return
	}
	in.setOpen(false)
	in.refresh()
	in.notifyChanged()
}

// setOpen updates the popup state and fires OnOpenChange on change.
func (in *MentionsInstance) setOpen(o bool) {
	if in.open == o {
		return
	}
	in.open = o
	if o {
		in.active = 0
		prefix := MentionsPrefix(in.props)
		_, q := in.mentionQuery(in.search)
		if in.props.OnSearch != nil {
			in.props.OnSearch(q, prefix)
		}
	} else {
		in.active = -1
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(o)
	}
}

// onTextChanged applies one input edit: mention detection + live filter.
func (in *MentionsInstance) onTextChanged(txt string) {
	in.search = txt
	if in.props.OnChange != nil {
		in.props.OnChange(txt)
	}
	active, _ := in.mentionQuery(txt)
	in.setOpen(active)
	in.refresh()
	in.notifyChanged()
}

// onKey handles suggestion navigation (typing falls through to the editor).
func (in *MentionsInstance) onKey(ev input.KeyEvent) bool {
	opts := in.filteredOptions()
	switch ev.Key {
	case input.KeyArrowDown:
		if in.open && len(opts) > 0 {
			in.active++
			if in.active >= len(opts) {
				in.active = 0
			}
			in.refresh()
			in.notifyChanged()
			return true
		}
		return false
	case input.KeyArrowUp:
		if in.open && len(opts) > 0 {
			in.active--
			if in.active < 0 {
				in.active = len(opts) - 1
			}
			in.refresh()
			in.notifyChanged()
			return true
		}
		return false
	case input.KeyEnter:
		if in.open && in.active >= 0 && in.active < len(opts) && !opts[in.active].Disabled {
			in.selectOption(opts[in.active])
			return true
		}
		return false
	case input.KeyEscape:
		if in.open {
			in.setOpen(false)
			in.refresh()
			in.notifyChanged()
			return true
		}
		return false
	}
	return false
}

// onTapAt routes trigger（clear）/ list（pick） clicks.
func (in *MentionsInstance) onTapAt(x, y float64) {
	w := in.width()
	h := in.height()
	if y >= h {
		return
	}
	// 清除图标区（右上角，allowClear + 有文本）。
	if in.props.AllowClear && in.search != "" && !in.props.Disabled {
		sz := in.r.FontSize
		if x >= w-in.r.PadInline-sz {
			in.clear()
			return
		}
	}
	// 聚焦编辑框（键入路由到焦点节点）。
	if in.box != nil && !in.props.Disabled {
		in.box.FocusNode().RequestFocus()
	}
}

// onPanelTapAt routes a click inside the suggestion list (rendered by the window
// PopupHost; receives local list coords).
func (in *MentionsInstance) onPanelTapAt(x, y float64) {
	if !in.open {
		return
	}
	opts := in.filteredOptions()
	idx := int((y + in.scrollY) / in.r.OptionHeight)
	if idx >= 0 && idx < len(opts) && !opts[idx].Disabled {
		in.selectOption(opts[idx])
	}
}

// onListWheel scrolls the virtual suggestion list (only when content > viewport).
func (in *MentionsInstance) onListWheel(ev input.PointerEvent) bool {
	if !in.open || in.list == nil {
		return false
	}
	lh := float64(len(in.filteredOptions())) * in.r.OptionHeight
	if lh > 250 {
		lh = 250
	}
	contentH := float64(len(in.filteredOptions())) * in.r.OptionHeight
	maxScroll := contentH - lh
	if maxScroll <= 0 {
		return false
	}
	in.scrollY += ev.ScrollY
	if in.scrollY < 0 {
		in.scrollY = 0
	}
	if in.scrollY > maxScroll {
		in.scrollY = maxScroll
	}
	in.refresh()
	in.notifyChanged()
	return true
}

// clear empties the input.
func (in *MentionsInstance) clear() {
	in.search = ""
	if in.ed != nil {
		in.ed.SetTextSimple("")
	}
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	if in.props.OnChange != nil {
		in.props.OnChange("")
	}
	in.setOpen(false)
	in.refresh()
	in.notifyChanged()
}

// selectOption inserts the chosen name after the prefix (replacing the token).
func (in *MentionsInstance) selectOption(o SelectOption) {
	if !in.open {
		return
	}
	prefix := MentionsPrefix(in.props)
	split := MentionsSplit(in.props)
	txt := in.search
	idx := strings.LastIndex(txt, prefix)
	if idx < 0 {
		return
	}
	base := txt[:idx]
	newTxt := base + o.Label + split
	in.search = newTxt
	if in.ed != nil {
		in.ed.SetTextSimple(newTxt)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(newTxt)
	}
	if in.props.OnSelect != nil {
		in.props.OnSelect(o, prefix)
	}
	in.setOpen(false)
	in.refresh()
	in.notifyChanged()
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
	// 占位提示（空值时由组件自绘；多行 Box 的 placeholder 在真窗不渲染，改由
	// 组件在 chrome 层画，与 Input/Select 的 placeholder 绘制一致）。
	if in.search == "" && in.props.Placeholder != "" {
		ph := r.PadBlock + r.FontSize*in.ctx.Theme.LineHeight/2
		in.paintText(pc, in.props.Placeholder, r.PadInline, ph, r.FontSize, r.PlaceholderColor)
	}
	// 清除图标（allowClear + 有文本：右上角）。
	if in.props.AllowClear && in.search != "" && !in.props.Disabled {
		sz := r.FontSize
		rendering.FillRect(pc, w-r.PadInline-sz, r.PadBlock, sz, sz, r.PlaceholderColor.R, r.PlaceholderColor.G, r.PlaceholderColor.B, r.PlaceholderColor.A*0.7)
	}
}

// paintList draws the suggestion rows with the active row highlighted
// (virtualized: only rows inside [scrollY, scrollY+visible) are drawn).
func (in *MentionsInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	oh := r.OptionHeight
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	for i, o := range in.filteredOptions() {
		oy := float64(i)*oh - in.scrollY
		if oy >= size.Height {
			break
		}
		if oy+oh <= 0 {
			continue
		}
		if i == in.active {
			rendering.FillRect(pc, 0, oy, w, oh, r.OptionActiveBg.R, r.OptionActiveBg.G, r.OptionActiveBg.B, r.OptionActiveBg.A)
		}
		col := r.TextColor
		if o.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, o.Label, r.PadInline, oy+oh/2, r.OptionFontSize, col)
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
		Face: in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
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
	return in.width(), in.height()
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
