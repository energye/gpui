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
// 叠层）。输入内核 textinput.Box（持久编辑器，复用 Select 的 ShowSearch 接线）；
// 建议由输入实时过滤（filterOption），支持一层分组（options 嵌套）+ 右侧 Extra
// 文案（custom certain-category）；键盘 ↑↓ 高亮 / Enter 选中回填 / Esc 关闭。

import (
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// AutoCompleteInstance owns one mounted AutoComplete render tree.
type AutoCompleteInstance struct {
	props  AutoCompleteProps
	ctx    ScopeCtx
	r      SelectResolved // 复用 Select 几何
	ed     *textinput.Editor
	box    *textinput.Box
	search string // 当前输入文本（真源；编辑器同步到它）
	open   bool
	active int // 高亮选项序号（仅数选项行，跳过分组标题）
	// scrollY 为虚拟滚动偏移（仅当行数×行高 > ListHeight 时生效；小列表恒 0）。
	scrollY float64
	region  *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	// onChanged rebuilds the owning widget state after the instance tree
	// changes (open/select/clear) so the declarative host re-renders.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor
	// (recorded in paintTrigger from pc.Origin). When open the suggestion list
	// is rendered by the window PopupHost, not inside this widget's canvas.
	popups        *PopupRegistry
	popupID       string
	triggerAbs    rendering.Rect
	optionOverlay Widget
}

// acRowKind marks one flattened dropdown row: a group title or an option.
type acRowKind int

const (
	acRowGroup acRowKind = iota
	acRowOption
)

type acRow struct {
	kind  acRowKind
	title string
	opt   SelectOption
}

// BuildAutoComplete constructs one AutoComplete render subtree.
func BuildAutoComplete(ctx ScopeCtx, p AutoCompleteProps) *AutoCompleteInstance {
	c := ctx.Normalize()
	in := &AutoCompleteInstance{props: p, ctx: c, popupID: "ac-popup-" + p.TrackID}
	in.r = ResolveSelect(c.Theme, SelectProps{
		Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet,
		Status: p.Status, Disabled: p.Disabled, ListHeight: p.ListHeight,
	})
	if p.OpenSet {
		in.open = p.Open
	} else {
		in.open = p.DefaultOpen
	}
	in.active = -1
	if in.defaultActiveFirst() {
		in.active = 0
	}
	in.refresh()
	return in
}

// Text returns the live input text.
func (in *AutoCompleteInstance) Text() string { return in.search }

// IsOpen reports the popup state.
func (in *AutoCompleteInstance) IsOpen() bool { return in.open }

// ScrollY reports the virtual-scroll offset of the suggestion list.
func (in *AutoCompleteInstance) ScrollY() float64 { return in.scrollY }

// NotifyInputKey forwards a pressed key to the official onInputKeyDown callback.
// The focus-node hook (state layer) calls it for every key delivered to the
// focused trigger — printable runes are inserted by the input router before
// Box.OnKey runs, so the focus hook is the only channel covering all keys.
func (in *AutoCompleteInstance) NotifyInputKey(ev input.KeyEvent) {
	if in.props.OnInputKeyDown != nil {
		in.props.OnInputKeyDown(ev)
	}
}

func (in *AutoCompleteInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

func (in *AutoCompleteInstance) popupWidth() float64 {
	w := in.width()
	if !ScopePopupMatchWidth(in.ctx, true) {
		if cw := in.contentPopupWidth(); cw > 0 {
			w = cw
		}
	}
	if in.props.PopupWidth > w {
		w = in.props.PopupWidth
	}
	return w
}

// contentPopupWidth measures the natural option width when popupMatchWidth=false.
func (in *AutoCompleteInstance) contentPopupWidth() float64 {
	maxW := 0.0
	for _, row := range in.rows() {
		text := row.title
		if row.kind == acRowOption {
			text = row.opt.Label
		}
		tw := measureKitText(in.ctx, text, in.r.OptionFontSize, 400) + in.r.PadInline*2
		if tw > maxW {
			maxW = tw
		}
	}
	if maxW < 120 {
		maxW = 120
	}
	return maxW
}

// triggerH is the trigger height: TextArea-style custom height in MultiLine
// mode, otherwise controlHeight.
func (in *AutoCompleteInstance) triggerH() float64 {
	if in.props.MultiLine && in.props.TriggerHeight > 0 {
		return in.props.TriggerHeight
	}
	return in.r.Height
}

func (in *AutoCompleteInstance) filterOption() bool {
	if in.props.FilterOptionSet {
		return in.props.FilterOption
	}
	return true
}

func (in *AutoCompleteInstance) defaultActiveFirst() bool {
	if in.props.DefaultActiveFirstOptionSet {
		return in.props.DefaultActiveFirstOption
	}
	return true
}

// rows flattens options (with one-level groups) after applying the input
// filter; empty groups drop entirely (official uncertain-category).
func (in *AutoCompleteInstance) rows() []acRow {
	q := in.search
	doFilter := in.filterOption()
	match := func(o SelectOption) bool {
		if !doFilter || q == "" {
			return true
		}
		return containsFold(o.Label, q) || containsFold(o.Value, q)
	}
	var out []acRow
	for _, o := range in.props.Options {
		if len(o.Options) > 0 {
			var kids []acRow
			for _, ch := range o.Options {
				if match(ch) {
					kids = append(kids, acRow{kind: acRowOption, opt: ch})
				}
			}
			if len(kids) > 0 {
				out = append(out, acRow{kind: acRowGroup, title: o.Label})
				out = append(out, kids...)
			}
			continue
		}
		if match(o) {
			out = append(out, acRow{kind: acRowOption, opt: o})
		}
	}
	return out
}

// optionsFlat returns the option rows only (selection order, skipping headers).
func (in *AutoCompleteInstance) optionsFlat() []SelectOption {
	rows := in.rows()
	out := make([]SelectOption, 0, len(rows))
	for _, r := range rows {
		if r.kind == acRowOption {
			out = append(out, r.opt)
		}
	}
	return out
}

// popupHeight returns the dropdown height and whether it should render.
func (in *AutoCompleteInstance) popupHeight() (float64, bool) {
	rows := in.rows()
	if len(rows) > 0 {
		lh := float64(len(rows)) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		return lh, true
	}
	if in.props.NotFoundContentSet {
		return in.r.OptionHeight, true
	}
	return 0, false
}

// refresh rebuilds the render tree.
func (in *AutoCompleteInstance) refresh() {
	in.r = ResolveSelect(in.ctx.Theme, SelectProps{
		Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Status: in.props.Status, Disabled: in.props.Disabled, ListHeight: in.props.ListHeight,
	})
	trigW := in.width()
	popW := in.popupWidth()
	h := in.triggerH()

	// 重建触发器前，从"上一帧已布局的触发器"捕获窗口绝对锚点（滚动正确；
	// 重建后的新触发器在事件时刻尚未布局，读不到坐标）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			if rect, ok := AbsRenderRectMounted(in.trigger); ok {
				in.triggerAbs = rect
			}
		}
	}

	in.trigger = prim.NewCustomPaint(trigW, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("autocomplete-trigger-" + in.props.TrackID)

	// 编辑内核只建一次（持久编辑器）。刷新不重建，否则每键入一次文本归零。
	if in.box == nil {
		in.ed = textinput.New()
		contentW := trigW - in.r.PadInline*2 - in.r.ShowArrowPad
		if contentW < 0 {
			contentW = 0
		}
		contentH := h - in.r.PadBlock*2
		if contentH < 0 {
			contentH = 0
		}
		if in.props.MultiLine {
			in.box = textinput.NewMultiLineInputBox(in.ed, contentW, contentH, in.r.FontSize)
		} else {
			in.box = textinput.NewInputBox(in.ed, contentW, contentH, in.r.FontSize)
		}
		in.box.SetOwnChrome(false)
		in.box.SetFace(in.ctx.Face)
		in.box.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
		// 占位单源：chrome 层自绘（paintTrigger）；Box placeholder 不设，避免双画。
		in.box.SetDisabled(in.props.Disabled)
		// 保留 box 自身的文本 sync（b.sync），再叠加组件回调。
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

	in.list = nil
	if in.open {
		if lh, show := in.popupHeight(); show {
			// 虚拟滚动：把 scrollY 钳制到 [0, 内容高-可见高]。
			vr := VirtualRange{Offset: in.scrollY, Viewport: lh, Extent: in.r.OptionHeight, Count: len(in.rows())}
			in.scrollY = vr.ClampOffset()
			in.list = prim.NewCustomPaint(popW, lh, in.paintList, true, nil)
			in.list.SetDebugName("autocomplete-list-" + in.props.TrackID)
		}
	}

	in.canvas = rendering.NewAbsoluteBox(in.width(), h)
	in.canvas.Place(in.trigger, 0, 0)
	in.canvas.Place(in.box, in.r.PadInline, in.r.PadBlock)
	// 弹层由窗口 PopupHost 出流渲染（不再放进本组件 canvas，避免撑高/裁剪）。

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

func (in *AutoCompleteInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears this dropdown's out-of-flow popup in the window
// registry so the PopupHost renders it with overlay.Resolve placement/flip.
func (in *AutoCompleteInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.list != nil {
		lh := float64(len(in.rows())) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.popupWidth(), Height: lh,
			Placement: overlay.Bottom, Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *AutoCompleteInstance) popupContent() Widget {
	base := GestureBox(renderObjectWidget{ro: in.list},
		GestureProps{Label: in.popupID, OnTapAt: in.onListTapAt, OnWheel: in.onListWheel})
	content := Widget(base)
	if in.optionOverlay != nil {
		content = Stack(base, in.optionOverlay)
	}
	if in.props.PopupRender != nil {
		return in.props.PopupRender(content)
	}
	return content
}

// OptionOverlayRect is one optionRender slot position in popup coords.
type OptionOverlayRect struct {
	Option SelectOption
	Index  int
	X, Y   float64
	W, H   float64
}

// OptionOverlayRects computes visible optionRender slots from live rows/scroll.
func (in *AutoCompleteInstance) OptionOverlayRects() []OptionOverlayRect {
	if in.props.OptionRender == nil || !in.open {
		return nil
	}
	rows := in.rows()
	if len(rows) == 0 {
		return nil
	}
	height, ok := in.popupHeight()
	if !ok || height <= 0 {
		return nil
	}
	w := in.popupWidth()
	oh := in.r.OptionHeight
	flatIndex := 0
	out := make([]OptionOverlayRect, 0, len(rows))
	for i, row := range rows {
		if row.kind != acRowOption {
			continue
		}
		idx := flatIndex
		flatIndex++
		y := float64(i)*oh - in.scrollY
		if y+oh <= 0 || y >= height {
			continue
		}
		out = append(out, OptionOverlayRect{Option: row.opt, Index: idx, X: 0, Y: y, W: w, H: oh})
	}
	return out
}

// SetOptionOverlay installs the state-built optionRender layer.
func (in *AutoCompleteInstance) SetOptionOverlay(w Widget) {
	in.optionOverlay = w
}

// dismiss closes the popup on outside-click (window pointer hook).
func (in *AutoCompleteInstance) dismiss() {
	dismissPopupState(&in.open, in.props.OnOpenChange, in.refresh, in.notifyChanged)
}

func (in *AutoCompleteInstance) onListTapAt(x, y float64) {
	rows := in.rows()
	idx := (VirtualRange{Extent: in.r.OptionHeight, Count: len(in.rows())}).IndexAt(y + in.scrollY)
	if idx >= 0 && idx < len(rows) && rows[idx].kind == acRowOption && !rows[idx].opt.Disabled {
		in.selectOption(rows[idx].opt, false)
	}
}

// onListWheel scrolls the virtual list (only when content taller than viewport).
func (in *AutoCompleteInstance) onListWheel(ev input.PointerEvent) bool {
	if !in.open || in.list == nil {
		return false
	}
	lh, show := in.popupHeight()
	vr := VirtualRange{Offset: in.scrollY, Viewport: lh, Extent: in.r.OptionHeight, Count: len(in.rows())}
	if !show || vr.ContentHeight() <= lh {
		return false
	}
	in.scrollY += ev.ScrollY // 滚轮下滚(ScrollY>0) → 可见区下移
	vr.Offset = in.scrollY
	in.scrollY = vr.ClampOffset()
	if in.props.OnPopupScroll != nil {
		in.props.OnPopupScroll(in.scrollY)
	}
	in.refresh()
	in.notifyChanged()
	return true
}

// onTextChanged applies one input edit: live filter + onSearch/onChange.
func (in *AutoCompleteInstance) onTextChanged(text string) {
	in.search = text
	in.open = true
	in.active = -1
	if in.defaultActiveFirst() {
		in.active = 0
	}
	if in.props.OnSearch != nil {
		in.props.OnSearch(text)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(text)
	}
	in.refresh()
	in.notifyChanged()
}

// onKey handles dropdown navigation/commit (official keyboard; typing falls
// through to the editor).
func (in *AutoCompleteInstance) onKey(ev input.KeyEvent) bool {
	// TextArea 触发器：方向键移光标、Enter 换行由编辑器处理，不用键盘选建议。
	if in.props.MultiLine {
		return false
	}
	opts := in.optionsFlat()
	switch ev.Key {
	case input.KeyArrowDown:
		if !in.open && len(opts) > 0 {
			in.open = true
		}
		if len(opts) > 0 {
			in.active++
			if in.active >= len(opts) {
				in.active = 0
			}
			in.refresh()
			in.notifyChanged()
		}
		return true
	case input.KeyArrowUp:
		if len(opts) > 0 {
			in.active--
			if in.active < 0 {
				in.active = len(opts) - 1
			}
			in.refresh()
			in.notifyChanged()
		}
		return true
	case input.KeyEnter:
		if in.open && in.active >= 0 && in.active < len(opts) && !opts[in.active].Disabled {
			in.selectOption(opts[in.active], true)
			return true
		}
		return false
	case input.KeyEscape:
		if in.open {
			in.open = false
			if in.props.OnOpenChange != nil {
				in.props.OnOpenChange(false)
			}
			in.refresh()
			in.notifyChanged()
			return true
		}
		return false
	}
	return false
}

// onTapAt routes trigger/list clicks.
func (in *AutoCompleteInstance) onTapAt(x, y float64) {
	h := in.triggerH()
	if y < h {
		if x > in.width() {
			return
		}
		// 清除区（allowClear + 有值）。
		if in.props.AllowClear && in.search != "" && !in.props.Disabled {
			arrowX := in.width() - in.r.PadInline - in.r.ShowArrowPad
			clearL := arrowX - in.r.ClearIconSize - in.r.AffixPadding
			if x >= clearL && x <= arrowX-in.r.AffixPadding {
				in.clear()
				return
			}
		}
		if in.box != nil {
			in.box.FocusNode().RequestFocus()
		}
		if !in.open {
			in.setOpen(true)
		}
		return
	}
	rows := in.rows()
	idx := int((y - h) / in.r.OptionHeight)
	if idx >= 0 && idx < len(rows) && rows[idx].kind == acRowOption && !rows[idx].opt.Disabled {
		in.selectOption(rows[idx].opt, false)
	}
}

// setOpen flips the popup (text kept; official AC keeps input on close).
func (in *AutoCompleteInstance) setOpen(o bool) {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(o)
		}
		return
	}
	in.open = o
	if o && in.defaultActiveFirst() {
		in.active = 0
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(o)
	}
	in.refresh()
	in.notifyChanged()
}

// clear empties the input (official allowClear / onClear).
func (in *AutoCompleteInstance) clear() {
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
	in.refresh()
	in.notifyChanged()
}

// selectOption picks an option and fires onSelect/onChange, then closes.
// Official backfill: mouse click always writes the chosen value into the input;
// keyboard (Enter) writes it only when Backfill is on.
func (in *AutoCompleteInstance) selectOption(o SelectOption, keyboard bool) {
	chosen := o.Value
	if chosen == "" {
		chosen = o.Label
	}
	if !keyboard || in.props.Backfill {
		in.search = chosen
		if in.ed != nil {
			in.ed.SetTextSimple(chosen)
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
	in.notifyChanged()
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
	border := InputBorderColor(in.r.InputResolved, InputProps{Status: in.props.Status}, variant)
	if variant != InputVariantBorderless && border.A > 0 {
		bw := in.ctx.Theme.LineWidth
		rendering.StrokeRectBorder(pc, 0, 0, w, h, r.Radius, bw, border.R, border.G, border.B, border.A)
	}
	// 占位提示（空值时组件自绘；Box placeholder 真窗不渲染）。
	if in.search == "" && in.props.Placeholder != "" {
		in.paintText(pc, in.props.Placeholder, r.PadInline, h/2, r.FontSize, r.PlaceholderColor)
	}
	arrowX := w - r.PadInline - r.ShowArrowPad
	if in.props.AllowClear && in.search != "" && !in.props.Disabled {
		in.paintGlyph(pc, arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize, r.PlaceholderColor)
	}
	in.paintGlyph(pc, arrowX, h/2, r.ClearIconSize, r.PlaceholderColor)
}

// paintList draws filtered suggestion rows (group titles + options + Extra).
func (in *AutoCompleteInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)

	rows := in.rows()
	if len(rows) == 0 {
		if in.props.NotFoundContentSet {
			in.paintText(pc, in.props.NotFoundContent, r.PadInline, r.OptionHeight/2, r.OptionFontSize, in.ctx.Theme.ColorTextSecondary)
		}
		return
	}
	// 虚拟滚动：只画落在 [scrollY, scrollY+可见高) 的行；组标题与选项同高。
	y0 := -in.scrollY
	optIndex := -1
	oh := r.OptionHeight
	for i := range rows {
		row := rows[i]
		y := y0 + float64(i)*oh
		if row.kind == acRowGroup {
			if y >= size.Height {
				break
			}
			if y+oh > 0 {
				in.paintText(pc, row.title, r.PadInline, y+oh/2, r.OptionFontSize, in.ctx.Theme.ColorTextSecondary)
			}
			continue
		}
		optIndex++
		if y >= size.Height {
			break
		}
		if y+oh <= 0 {
			continue
		}
		if optIndex == in.active {
			rendering.FillRect(pc, 0, y, w, oh, r.OptionActiveBg.R, r.OptionActiveBg.G, r.OptionActiveBg.B, r.OptionActiveBg.A)
		}
		if in.props.OptionRender != nil {
			continue
		}
		col := r.TextColor
		if row.opt.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, row.opt.Label, r.PadInline, y+oh/2, r.OptionFontSize, col)
		if row.opt.Extra != "" {
			ew := textWidth(row.opt.Extra, r.OptionFontSize)
			in.paintText(pc, row.opt.Extra, w-r.PadInline-ew, y+oh/2, r.OptionFontSize, in.ctx.Theme.ColorTextSecondary)
		}
	}
}

// textWidth approximates rendered text width for right-aligned Extra.
// Kept as an estimate (not measureKitText): switching to true measurement
// would shift the Extra x-position and change the visual layout.
func textWidth(s string, fontSize float64) float64 {
	return float64(len([]rune(s))) * fontSize * 0.6
}

func (in *AutoCompleteInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	paintKitTextCentered(pc, in.ctx, text, x, cy, fontSize, col)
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

// Size reports the trigger edges (popup is out-of-flow via PopupHost).
func (in *AutoCompleteInstance) Size() (float64, float64) {
	return in.width(), in.triggerH()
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
