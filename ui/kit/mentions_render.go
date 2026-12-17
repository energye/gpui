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
	"math"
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
	// searchActive/lastSearchQ drive official onSearch on every measure-text
	// change (not only the open transition).
	searchActive bool
	lastSearchQ  string
	region       *behavior.InteractiveRegion
	trigger      *rendering.RenderBox
	list         *rendering.RenderBox
	canvas       *rendering.AbsoluteBox
	outer        rendering.RenderObject
	onChanged    func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
	// scrollY 为 @ 建议列表虚拟滚动偏移（仅当内容 > 250 时生效）。
	scrollY float64
	// loading spinner phase（ticker 驱动；reduced-motion 冻结）。
	loadingPhase float64
	motionOn     bool
}

// BuildMentions constructs one Mentions render subtree.
func BuildMentions(ctx ScopeCtx, p MentionsProps) *MentionsInstance {
	c := ctx.Normalize()
	in := &MentionsInstance{props: p, ctx: c, active: -1, popupID: "men-popup-" + p.TrackID}
	if p.ValueSet {
		in.search = p.Value
	} else if p.DefaultValue != "" {
		in.search = p.DefaultValue
	}
	in.r = ResolveSelect(c.Theme, SelectProps{Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet, Status: p.Status})
	in.refresh()
	return in
}

// Text returns the live input text.
func (in *MentionsInstance) Text() string { return in.search }

// IsOpen reports the popup state.
func (in *MentionsInstance) IsOpen() bool { return in.open }

// loadingRunning reports whether the async loading arc animates.
func (in *MentionsInstance) loadingRunning() bool {
	return in.props.Loading && in.open && in.motionOn
}

// advanceLoading steps the spinner phase and repaints the suggestion list.
func (in *MentionsInstance) advanceLoading(dt float64) bool {
	if !in.loadingRunning() {
		return false
	}
	in.loadingPhase += dt
	if in.list != nil {
		in.list.MarkNeedsPaint()
	}
	return true
}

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
	if in.props.AutoSize {
		rows = in.autoRows()
		minRows := in.props.MinRows
		if minRows <= 0 {
			minRows = 2
		}
		if rows < minRows {
			rows = minRows
		}
		if in.props.MaxRows > 0 && rows > in.props.MaxRows {
			rows = in.props.MaxRows
		}
	}
	return float64(rows)*in.r.FontSize*in.ctx.Theme.LineHeight + in.r.PadBlock*2
}

// autoRows resolves the content line count for autoSize (layout line count
// when available, newline fallback before the first layout).
func (in *MentionsInstance) autoRows() int {
	if in.box != nil {
		if lay := in.box.TextLayout(); lay != nil && lay.LineCount() > 0 {
			return lay.LineCount()
		}
	}
	if in.search == "" {
		return 1
	}
	return strings.Count(in.search, "\n") + 1
}

// Height reports the current trigger height (facts/tests).
func (in *MentionsInstance) Height() float64 { return in.height() }

// mentionQuery reports whether the caret sits in an active mention token and,
// if so, the text typed after the prefix (used to filter suggestions).
// Official validateSearch(text, split) decides validity; default = the text
// after the prefix does not contain the split separator yet.
func (in *MentionsInstance) mentionQuery(txt string) (bool, string, string) {
	bestIdx, hitPrefix := -1, ""
	for _, prefix := range MentionsPrefixes(in.props) {
		if idx := strings.LastIndex(txt, prefix); idx > bestIdx || (idx == bestIdx && len(prefix) > len(hitPrefix)) {
			bestIdx, hitPrefix = idx, prefix
		}
	}
	if bestIdx < 0 {
		return false, "", ""
	}
	after := txt[bestIdx+len(hitPrefix):]
	split := MentionsSplit(in.props)
	valid := !strings.Contains(after, split)
	if in.props.ValidateSearch != nil {
		valid = in.props.ValidateSearch(after, split)
	}
	if !valid {
		return false, "", ""
	}
	return true, after, hitPrefix
}

// filteredOptions returns suggestions matching the active mention query.
// Loading swaps in the official synthetic disabled row (async demo); the
// official default filter matches the option value (case-insensitive).
func (in *MentionsInstance) filteredOptions() []SelectOption {
	if in.props.Loading {
		return []SelectOption{{Value: mentionsLoadingValue, Disabled: true}}
	}
	if !in.open {
		return in.props.Options
	}
	_, q, _ := in.mentionQuery(in.search)
	if q == "" {
		return in.props.Options
	}
	var out []SelectOption
	for _, o := range in.props.Options {
		if in.props.FilterOption != nil {
			if in.props.FilterOption(q, o) {
				out = append(out, o)
			}
			continue
		}
		if containsFold(o.Value, q) {
			out = append(out, o)
		}
	}
	return out
}

// mentionsLoadingValue marks the synthetic loading row (never selectable).
const mentionsLoadingValue = "__mentions_loading__"

// refresh rebuilds the render tree.
func (in *MentionsInstance) refresh() {
	in.r = ResolveSelect(in.ctx.Theme, SelectProps{Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet, Status: in.props.Status})
	w := in.width()
	h := in.height()

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			if rect, ok := AbsRenderRectMounted(in.trigger); ok {
				in.triggerAbs = rect
			}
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
		// 占位单源：chrome 层自绘（paintTrigger）；Box placeholder 不设，避免双画。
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
		in.box.FixedWidth = w - in.r.PadInline*2
		in.box.FixedHeight = h - in.r.PadBlock*2
	}

	if in.ed != nil {
		in.ed.SetReadOnly(in.props.ReadOnly)
	}

	opts := in.filteredOptions()
	in.list = nil
	if in.open {
		if len(opts) > 0 {
			lh := float64(len(opts)) * in.r.OptionHeight
			if lh > 250 {
				lh = 250
			}
			// 虚拟滚动：scrollY 钳制到 [0, 内容高-可见高]。
			vr := VirtualRange{Offset: in.scrollY, Viewport: lh, Extent: in.r.OptionHeight, Count: len(opts)}
			in.scrollY = vr.ClampOffset()
			in.list = prim.NewCustomPaint(w, lh, in.paintList, true, nil)
			in.list.SetDebugName("mentions-list-" + in.props.TrackID)
		} else {
			// 官方 notFoundContent：默认 renderEmpty('Select') 等价面板。
			in.list = in.buildEmptyList(w, in.emptyHeight())
			in.list.SetDebugName("mentions-empty-" + in.props.TrackID)
		}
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

// popupHeight returns the dropdown height: suggestion rows capped at 250, or
// the not-found panel when nothing matches.
func (in *MentionsInstance) popupHeight() float64 {
	if opts := in.filteredOptions(); len(opts) > 0 {
		h := float64(len(opts)) * in.r.OptionHeight
		if h > 250 {
			h = 250
		}
		return h
	}
	return in.emptyHeight()
}

// syncPopup registers/clears the out-of-flow suggestion dropdown.
func (in *MentionsInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.list != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.width(), Height: in.popupHeight(),
			Placement: in.popupPlacement(), Overflow: in.ctx.PopupOverflow, Content: in.popupContent(), OnDismiss: in.dismiss,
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
	} else {
		in.active = -1
		in.searchActive = false
		in.lastSearchQ = ""
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(o)
	}
}

// onTextChanged applies one input edit: mention detection + live filter +
// onSearch on every query change (official fires on measure text changes, not
// only on open).
func (in *MentionsInstance) onTextChanged(txt string) {
	in.search = txt
	if in.props.OnChange != nil {
		in.props.OnChange(txt)
	}
	active, q, prefix := in.mentionQuery(txt)
	if active {
		if !in.searchActive || q != in.lastSearchQ {
			in.searchActive = true
			in.lastSearchQ = q
			if in.props.OnSearch != nil {
				in.props.OnSearch(q, prefix)
			}
		}
	} else {
		in.searchActive = false
		in.lastSearchQ = ""
	}
	in.setOpen(active)
	in.refresh()
	in.notifyChanged()
}

// onKey handles suggestion navigation (typing falls through to the editor).
func (in *MentionsInstance) onKey(ev input.KeyEvent) bool {
	// 官方 loading（silent）：方向键/Enter 被消费但不改高亮、不选中。
	if in.props.Loading {
		switch ev.Key {
		case input.KeyArrowDown, input.KeyArrowUp, input.KeyEnter:
			return true
		}
	}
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
	idx := (VirtualRange{Extent: in.r.OptionHeight, Count: len(opts)}).IndexAt(y + in.scrollY)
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
	vr := VirtualRange{Offset: in.scrollY, Viewport: lh, Extent: in.r.OptionHeight, Count: len(in.filteredOptions())}
	if vr.ContentHeight() <= lh {
		return false
	}
	in.scrollY += ev.ScrollY
	vr.Offset = in.scrollY
	in.scrollY = vr.ClampOffset()
	if in.props.OnPopupScroll != nil {
		in.props.OnPopupScroll(in.scrollY)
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
	active, _, prefix := in.mentionQuery(in.search)
	if !active {
		return
	}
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
// (virtualized: only rows inside [scrollY, scrollY+visible) are drawn). The
// synthetic loading row draws a static spinner arc instead of a label.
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
		if o.Value == mentionsLoadingValue {
			// 官方 Spin size=small：旋转圆弧（reduced-motion 冻结相位）。
			cx := r.PadInline + r.OptionFontSize/2
			cy := oy + oh/2
			rad := r.OptionFontSize * 0.5
			col := in.ctx.Theme.ColorPrimary
			start := in.loadingPhase * 2 * math.Pi
			rendering.StrokeArc(pc, cx, cy, rad, start, start+5.4, math.Max(1.5, in.ctx.Theme.LineWidth*1.5), col.R, col.G, col.B, col.A)
			continue
		}
		col := r.TextColor
		if o.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, o.Label, r.PadInline, oy+oh/2, r.OptionFontSize, col)
	}
}

// emptyHeight returns the not-found panel height. Default content mirrors
// official renderEmpty('Select') = <Empty image={SIMPLE} />: marginXS×2 +
// emptyImgHeightSM(0.875×controlHeightLG) + gap marginXS + description line;
// an explicit notFoundContent replaces the illustration (text only).
func (in *MentionsInstance) emptyHeight() float64 {
	seed := in.ctx.Theme
	h := seed.MarginXS*2 + seed.FontSize*seed.LineHeight
	if !in.props.NotFoundContentSet {
		h += seed.ControlHeightLG*0.875 + seed.MarginXS
	}
	return h
}

// mentionsNotFoundText resolves the empty-suggestion text (official
// notFoundContent; default = Empty locale description).
func (in *MentionsInstance) mentionsNotFoundText() string {
	if in.props.NotFoundContentSet {
		return in.props.NotFoundContent
	}
	if in.ctx.RenderEmptySet && in.ctx.RenderEmpty != nil {
		return in.ctx.RenderEmpty("Select")
	}
	return LocaleText(in.ctx.Locale, "Empty.description")
}

// buildEmptyList composes the not-found dropdown panel: background + optional
// small illustration (reuses Empty's SIMPLE image) + locale/explicit text; the
// text is a real Label node so audit text assertions can read it.
func (in *MentionsInstance) buildEmptyList(w, h float64) *rendering.RenderBox {
	seed := in.ctx.Theme
	pad := seed.MarginXS
	var children []rendering.RenderObject
	if !in.props.NotFoundContentSet {
		imgH := seed.ControlHeightLG * 0.875
		imgW := 64.0 / 41.0 * imgH
		pal := emptyPaletteFor(seed)
		img := prim.NewCustomPaint(imgW, imgH, func(pc *rendering.PaintContext, size rendering.Size) {
			paintEmptySimple(pc, size, pal)
		}, false, nil)
		children = append(children, prim.NewPaddingBox(prim.EdgeInsets{Bottom: pad}, img))
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:     in.mentionsNotFoundText(),
		Style:    prim.TextStyle{FontSize: seed.FontSize, Color: seed.ColorTextDescription, HasColor: true, Weight: 400},
		MaxWidth: w - pad*2,
		Seed:     seed,
		Face:     in.ctx.Face,
	})
	children = append(children, lbl)
	col := prim.NewFlexBoxMin(false, 0, prim.CrossCenter, in.ctx.Dir, children)
	r := in.r
	return prim.NewCustomPaint(w, h, func(pc *rendering.PaintContext, size rendering.Size) {
		rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
	}, true, prim.NewSizedBox(w, h, prim.Center(col)))
}

func (in *MentionsInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	paintKitTextCentered(pc, in.ctx, text, x, cy, fontSize, col)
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
