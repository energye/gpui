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
// 单选/多选/tags + 搜索过滤 + 清除；下拉经 F4 PopupHost 出流（overlay.Resolve
// placement/flip/shift），不再在组件 canvas 内 in-flow 撑高。

import (
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
	"strconv"
)

// selRowKind distinguishes a group title row from an option row.
type selRowKind uint8

const (
	selRowGroup selRowKind = iota
	selRowOption
)

// selRow is one flattened dropdown row (group title or option). All rows are
// OptionHeight tall (official genItemStyle minHeight=optionHeight; the group
// title also clamps to optionHeight).
type selRow struct {
	kind  selRowKind
	label string       // group title
	opt   SelectOption // option (selRowOption)
	y     float64      // content-space y
}

// SelectInstance owns one mounted Select render tree.
type SelectInstance struct {
	props  SelectProps
	ctx    ScopeCtx
	r      SelectResolved
	live   []string // 非受控活值
	open   bool
	search string // 搜索过滤文本
	input  *textinput.Box
	// inputSyncing guards programmatic editor.SetTextSimple so mirroring the
	// search text during refresh/close does not re-enter onSearchText (which
	// would reopen a closing dropdown).
	inputSyncing bool
	// rows = flattened option/group list (optgroup); navSel/navRowY index the
	// selectable (non-disabled, non-group) rows for keyboard navigation.
	rows      []selRow
	navSel    []SelectOption
	navRowY   []float64
	contentH  float64 // total dropdown content height
	scrollTop float64 // virtual-scroll offset
	// active is the keyboard-highlight index into navSel (-1 = none).
	active  int
	region  *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	listH   float64
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	// onChanged rebuilds the owning widget state after the instance tree
	// changes (toggle/select/clear). Without it the rendered tree keeps the
	// old trigger-only subtree and the dropdown never appears.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
	// optionOverlay holds the state-built optionRender Widget rows (official
	// optionRender; painted above the list by the popup host).
	optionOverlay Widget
}

// BuildSelect constructs one Select render subtree.
func BuildSelect(ctx ScopeCtx, p SelectProps) *SelectInstance {
	c := ctx.Normalize()
	in := &SelectInstance{props: p, ctx: c, r: ResolveSelect(c.Theme, p), popupID: "sel-popup-" + p.TrackID}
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

// RowCount reports the flattened dropdown row count (group titles + options).
func (in *SelectInstance) RowCount() int { return len(in.rows) }

// NavCount reports the keyboard-navigable (selectable, non-disabled) row count.
func (in *SelectInstance) NavCount() int { return len(in.navSel) }

// ContentHeight reports the full dropdown content height (pre-clamp).
func (in *SelectInstance) ContentHeight() float64 { return in.contentH }

// ScrollTop reports the virtual-scroll offset.
func (in *SelectInstance) ScrollTop() float64 { return in.scrollTop }

// FocusNode returns the search edit focus node (nil when ShowSearch is off).
func (in *SelectInstance) FocusNode() any {
	if in == nil || in.input == nil {
		return nil
	}
	return in.input.FocusNode()
}

func (in *SelectInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow dropdown panel in the window
// popup registry (F4 PopupHost renders it with placement/flip/shift).
func (in *SelectInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.list != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.popupWidth(), Height: in.listH,
			Motion:    "slide-up",
			Placement: selectPlacement(in.props.Placement), Overflow: in.ctx.PopupOverflow, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

// selectPlacement maps the official placement prop to the overlay placement.
func selectPlacement(p SelectPlacement) overlay.Placement {
	switch p {
	case SelectPlacementBottomRight:
		return overlay.BottomRight
	case SelectPlacementTopLeft:
		return overlay.TopLeft
	case SelectPlacementTopRight:
		return overlay.TopRight
	default:
		return overlay.BottomLeft
	}
}

func (in *SelectInstance) popupContent() Widget {
	base := GestureBox(renderObjectWidget{ro: in.list},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnWheel: in.onWheel})
	if in.optionOverlay != nil {
		return Stack(base, in.optionOverlay)
	}
	return base
}

// OptionOverlayRects computes visible optionRender slots from live rows/scroll.
func (in *SelectInstance) OptionOverlayRects() []OptionOverlayRect {
	if in.props.OptionRender == nil || !in.open || in.list == nil || in.listH <= 0 {
		return nil
	}
	h := in.r.OptionHeight
	w := in.popupWidth()
	out := make([]OptionOverlayRect, 0, len(in.rows))
	flatIndex := 0
	for _, row := range in.rows {
		if row.kind != selRowOption {
			continue
		}
		idx := flatIndex
		flatIndex++
		oy := row.y - in.scrollTop
		if oy+h <= 0 || oy >= in.listH {
			continue
		}
		out = append(out, OptionOverlayRect{Option: row.opt, Index: idx, X: 0, Y: oy, W: w, H: h})
	}
	return out
}

// SetOptionOverlay installs the state-built optionRender layer.
func (in *SelectInstance) SetOptionOverlay(w Widget) {
	in.optionOverlay = w
}

// dismiss closes the dropdown on outside-click (official popup dismiss).
func (in *SelectInstance) dismiss() {
	if !in.open {
		return
	}
	in.open = false
	in.search = ""
	if in.input != nil {
		in.setInputText(in.input.Editor(), "")
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.notifyChanged()
}

// buildRows flattens options into group-title + option rows, applying the live
// search (official filterOption; default label contains-fold). Group titles are
// kept only while they have at least one matching child. navSel/navRowY index
// the selectable (non-disabled, non-group) rows for keyboard navigation.
func (in *SelectInstance) buildRows() {
	in.rows = nil
	in.navSel = nil
	in.navRowY = nil
	h := in.r.OptionHeight
	match := func(o SelectOption) bool {
		if in.search == "" {
			return true
		}
		if in.props.FilterOption != nil {
			return in.props.FilterOption(in.search, o)
		}
		return containsFold(o.Label, in.search)
	}
	pushOption := func(o SelectOption) {
		y := float64(len(in.rows)) * h
		in.rows = append(in.rows, selRow{kind: selRowOption, opt: o, y: y})
		if !o.Disabled {
			in.navSel = append(in.navSel, o)
			in.navRowY = append(in.navRowY, y)
		}
	}
	for _, o := range in.props.Options {
		if len(o.Options) > 0 {
			var kids []SelectOption
			for _, c := range o.Options {
				if match(c) {
					kids = append(kids, c)
				}
			}
			if len(kids) == 0 {
				continue
			}
			y := float64(len(in.rows)) * h
			in.rows = append(in.rows, selRow{kind: selRowGroup, label: o.Label, y: y})
			for _, c := range kids {
				pushOption(c)
			}
		} else if match(o) {
			pushOption(o)
		}
	}
}

// clampScroll clamps scrollTop into [0, contentH-listH] after a rebuild.
func (in *SelectInstance) clampScroll() {
	r := VirtualRange{Offset: in.scrollTop, Viewport: in.listH, Extent: in.r.OptionHeight, Count: len(in.rows)}
	in.scrollTop = r.ClampOffset()
}

// clampActive keeps the keyboard-highlight index valid.
func (in *SelectInstance) clampActive() {
	if len(in.navSel) == 0 {
		in.active = -1
		return
	}
	if in.active < 0 {
		in.active = 0
	}
	if in.active >= len(in.navSel) {
		in.active = len(in.navSel) - 1
	}
}

// ensureActiveVisible scrolls the active row into the visible window.
func (in *SelectInstance) ensureActiveVisible() {
	if in.active < 0 || in.active >= len(in.navRowY) {
		return
	}
	y := in.navRowY[in.active]
	h := in.r.OptionHeight
	if y < in.scrollTop {
		in.scrollTop = y
	} else if y+h > in.scrollTop+in.listH {
		in.scrollTop = y + h - in.listH
	}
	in.clampScroll()
}

// onWheel scrolls the virtual dropdown window (official onPopupScroll).
func (in *SelectInstance) onWheel(ev input.PointerEvent) bool {
	if !in.open || in.contentH <= in.listH {
		return false
	}
	before := in.scrollTop
	in.scrollTop += ev.ScrollY
	in.clampScroll()
	if in.scrollTop != before {
		in.repaint()
		if in.props.OnPopupScroll != nil {
			in.props.OnPopupScroll()
		}
		return true
	}
	return false
}

// width returns the trigger width.
func (in *SelectInstance) popupWidth() float64 {
	w := in.width()
	if !ScopePopupMatchWidth(in.ctx, true) {
		if cw := in.contentPopupWidth(); cw > 0 {
			w = cw
		}
	}
	return w
}

// contentPopupWidth measures the natural option width when popupMatchWidth=false.
func (in *SelectInstance) contentPopupWidth() float64 {
	maxW := 0.0
	for _, row := range in.rows {
		text := row.label
		fs := in.r.GroupTitleFontSize
		if row.kind == selRowOption {
			text = row.opt.Label
			fs = in.r.OptionFontSize
		}
		tw := measureKitText(in.ctx, text, fs, 400) + in.r.PadInline*2 + in.r.ShowArrowPad
		if tw > maxW {
			maxW = tw
		}
	}
	if maxW < 120 {
		maxW = 120
	}
	return maxW
}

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

	if in.props.ShowSearch {
		prefixW := 0.0
		if in.props.Prefix != "" {
			prefixW = AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Prefix, in.r.FontSize) + in.r.AffixPadding
		}
		arrowW := in.ctx.Theme.FontSizeIcon + in.r.AffixPadding
		bw := w - in.r.PadInline*2 - prefixW - arrowW
		if in.props.AllowClear && len(in.Value()) > 0 {
			bw -= in.r.ClearIconSize + in.r.AffixPadding
		}
		if bw < 0 {
			bw = 0
		}
		if in.input == nil {
			ed := textinput.New()
			in.input = textinput.NewInputBox(ed, bw, h-in.r.PadBlock*2, in.r.FontSize)
			in.input.SetOwnChrome(false)
			in.input.SetFace(in.ctx.Face)
			in.input.SetTextColor(in.r.TextColor.R, in.r.TextColor.G, in.r.TextColor.B, in.r.TextColor.A)
			// 占位单源：chrome 层自绘（paintTrigger）；Box placeholder 不设，避免双画。
			in.input.SetDisabled(in.props.Disabled)
			// 保留 box 自身文本 sync 再叠加搜索回调（覆盖会丢键入的画面更新）。
			boxSync := ed.OnChange
			ed.OnChange = func() {
				if boxSync != nil {
					boxSync()
				}
				if in.inputSyncing {
					return
				}
				in.onSearchText(ed.Text())
			}
			in.input.SetKeyHook(in.onSearchKey)
		}
		if ed := in.input.Editor(); ed != nil {
			want := in.search
			if want == "" && !SelectIsMultiple(in.props) {
				if vals := in.Value(); len(vals) > 0 {
					want = in.labelFor(vals[0])
				}
			}
			if ed.Text() != want {
				in.setInputText(ed, want)
			}
		}
		in.canvas = rendering.NewAbsoluteBox(w, h)
		in.canvas.Place(in.trigger, 0, 0)
		in.canvas.Place(in.input, in.r.PadInline+prefixW, in.r.PadBlock)
	} else {
		in.canvas = rendering.NewAbsoluteBox(w, h)
		in.canvas.Place(in.trigger, 0, 0)
	}

	// 下拉是出流弹层：只算高度，不放进组件 canvas（PopupHost 渲染）。
	in.buildRows()
	in.contentH = float64(len(in.rows)) * in.r.OptionHeight
	in.list = nil
	in.listH = 0
	if in.open {
		if len(in.rows) == 0 {
			in.contentH = 0
			in.listH = in.emptyHeight()
			if in.listH > 0 {
				in.list = in.buildEmptyList(in.popupWidth(), in.listH)
				in.list.SetDebugName("select-empty-" + in.props.TrackID)
			}
		} else {
			view := in.contentH
			if view > in.r.ListHeight {
				view = in.r.ListHeight
			}
			in.listH = view
			in.list = prim.NewCustomPaint(in.popupWidth(), view, in.paintList, true, nil)
			in.list.SetDebugName("select-list-" + in.props.TrackID)
		}
	}
	in.clampScroll()
	in.clampActive()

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

// onTapAt routes trigger clicks (clear / focus / toggle). The dropdown rows are
// handled by onPanelTapAt inside the out-of-flow popup content.
func (in *SelectInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return // trigger-only canvas: below-trigger hits belong to the popup layer
	}
	w := in.width()
	if in.props.AllowClear && len(in.Value()) > 0 && x >= w-in.r.ClearIconSize-in.r.PadInline {
		in.clear()
		return
	}
	if in.props.ShowSearch && in.input != nil {
		if n := in.input.FocusNode(); n != nil {
			n.RequestFocus()
		}
	}
	in.toggle()
}

// onPanelTapAt routes a click inside the dropdown row area (popup content).
func (in *SelectInstance) onPanelTapAt(x, y float64) {
	idx := (VirtualRange{Extent: in.r.OptionHeight, Count: len(in.rows)}).IndexAt(y + in.scrollTop)
	if idx >= 0 && idx < len(in.rows) && in.rows[idx].kind == selRowOption && !in.rows[idx].opt.Disabled {
		in.selectOption(in.rows[idx].opt)
	}
}

// toggle opens/closes the popup.
// onSearchText applies live search filtering (official showSearch) and, in
// multiple/tags mode with tokenSeparators, splits completed tokens into values.
func (in *SelectInstance) onSearchText(text string) {
	if SelectIsMultiple(in.props) && len(in.props.TokenSeparators) > 0 {
		toks, rest := splitTokenText(text, in.props.TokenSeparators)
		if len(toks) > 0 {
			for _, t := range toks {
				in.addTagValue(t)
			}
			text = rest
			if in.input != nil {
				in.setInputText(in.input.Editor(), text)
			}
		}
	}
	in.search = text
	in.open = true
	in.active = 0
	if in.props.OnSearch != nil {
		in.props.OnSearch(text)
	}
	in.notifyChanged()
}

// onSearchKey handles dropdown navigation while typing (official keyboard).
func (in *SelectInstance) onSearchKey(ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyArrowDown:
		if len(in.navSel) > 0 {
			in.active = (in.active + 1) % len(in.navSel)
			in.ensureActiveVisible()
			in.repaint()
		}
		return true
	case input.KeyArrowUp:
		if len(in.navSel) > 0 {
			in.active--
			if in.active < 0 {
				in.active = len(in.navSel) - 1
			}
			in.ensureActiveVisible()
			in.repaint()
		}
		return true
	case input.KeyEnter:
		if in.active >= 0 && in.active < len(in.navSel) {
			in.selectOption(in.navSel[in.active])
		}
		return true
	case input.KeyEscape:
		in.open = false
		in.search = ""
		if in.input != nil {
			in.setInputText(in.input.Editor(), "")
		}
		in.notifyChanged()
		return true
	}
	return false
}

func (in *SelectInstance) toggle() {
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(!in.props.Open)
		}
		return
	}
	in.open = !in.open
	in.scrollTop = 0
	in.active = 0
	if !in.open {
		in.search = ""
		if in.input != nil {
			in.setInputText(in.input.Editor(), "")
		}
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.notifyChanged()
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
	if in.props.LabelInValue && in.props.OnChangeLabeled != nil {
		in.props.OnChangeLabeled(in.labeled(vals))
	}
	in.notifyChanged()
}

// clear empties the selection.
func (in *SelectInstance) clear() {
	if !in.props.ValueSet {
		in.live = nil
	}
	if in.props.OnChange != nil {
		in.props.OnChange(nil)
	}
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	if in.props.LabelInValue && in.props.OnChangeLabeled != nil {
		in.props.OnChangeLabeled(nil)
	}
	in.notifyChanged()
}

// paintTrigger draws the trigger box per live state.
func (in *SelectInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	// 布局后捕获触发器绝对锚点：paint 时触发器已挂载且已布局，滚动只是绘制
	// 平移不改布局坐标——出流弹层锚点在事件时刻读它稳定（新建但未布局的
	// 触发器会读成 (0,0)，正是弹层错位到视口顶部的根因）。
	if in.trigger != nil {
		if rect, ok := AbsRenderRectMounted(in.trigger); ok {
			in.triggerAbs = rect
		}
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
	// 前缀（左侧图标/文本，内容右移）。
	contentX := r.PadInline
	if in.props.Prefix != "" {
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, in.props.Prefix, r.PadInline, h/2, r.FontSize, r.FontSize, r.PlaceholderColor, r.TextColor, true)
		contentX += AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Prefix, r.FontSize) + r.AffixPadding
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
			in.paintText(pc, "+"+strconv.Itoa(len(vals)-len(shown)), cx, h/2, r.FontSize, r.PlaceholderColor)
		}
		if len(vals) == 0 && in.props.Placeholder != "" {
			in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
		}
	} else {
		if in.input != nil {
			// 真搜索输入框在 canvas 上绘制。
		} else if in.props.ShowSearch && in.search != "" {
			in.paintText(pc, in.search, contentX, h/2, r.FontSize, r.TextColor)
		} else if len(vals) > 0 {
			in.paintText(pc, in.labelFor(vals[0]), contentX, h/2, r.FontSize, r.TextColor)
		} else if in.props.Placeholder != "" {
			in.paintText(pc, in.props.Placeholder, contentX, h/2, r.FontSize, r.PlaceholderColor)
		}
	}
	// 清除图标（allowClear + 有值）。
	if in.props.AllowClear && len(vals) > 0 && !in.props.Disabled {
		in.paintGlyph(pc, "CloseCircleFilled", arrowX-r.ClearIconSize-r.AffixPadding, h/2, r.ClearIconSize-2, r.PlaceholderColor)
	}
	// loading / 自定义 suffixIcon / 默认箭头（右侧）。
	if in.props.Loading {
		name := in.props.LoadingIcon
		if name == "" {
			name = "loading"
		}
		in.paintGlyph(pc, name, arrowX, h/2, in.ctx.Theme.FontSizeIcon, r.PlaceholderColor)
	} else if in.props.SuffixIcon != "" {
		in.paintGlyph(pc, in.props.SuffixIcon, arrowX, h/2, in.ctx.Theme.FontSizeIcon, r.PlaceholderColor)
	} else {
		in.paintGlyph(pc, "DownOutlined", arrowX, h/2, in.ctx.Theme.FontSizeIcon, r.PlaceholderColor)
	}
}

// paintList draws the dropdown option rows.
// paintListBg draws the dropdown surface (shared by option list and empty state).
func (in *SelectInstance) paintListBg(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.Radius, r.SelectorBg.R, r.SelectorBg.G, r.SelectorBg.B, r.SelectorBg.A)
}

func (in *SelectInstance) paintList(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	h := r.OptionHeight
	view := size.Height
	in.paintListBg(pc, size)
	vals := in.Value()
	activeVal := ""
	if in.active >= 0 && in.active < len(in.navSel) {
		activeVal = in.navSel[in.active].Value
	}
	useVirtual := in.ctx.Virtual
	if in.props.VirtualSet {
		useVirtual = in.props.Virtual
	}
	start, end := 0, len(in.rows)
	if useVirtual {
		r := VirtualRange{Offset: in.scrollTop, Viewport: view, Extent: h, Count: len(in.rows)}
		start, end = r.Bounds(1)
		if end < start {
			end = start
		}
	}
	for i := start; i < end; i++ {
		row := in.rows[i]
		oy := row.y - in.scrollTop
		if oy+h <= 0 || oy >= view {
			continue
		}
		if row.kind == selRowGroup {
			in.paintText(pc, row.label, r.PadInline, oy+h/2, r.GroupTitleFontSize, r.GroupTitleColor)
			continue
		}
		selected := SelectHas(vals, row.opt.Value)
		active := activeVal != "" && row.opt.Value == activeVal && !row.opt.Disabled
		switch {
		case selected && active:
			rendering.FillRect(pc, 0, oy, w, h, r.OptionActiveBg.R, r.OptionActiveBg.G, r.OptionActiveBg.B, r.OptionActiveBg.A)
		case selected:
			rendering.FillRect(pc, 0, oy, w, h, r.OptionSelectedBg.R, r.OptionSelectedBg.G, r.OptionSelectedBg.B, r.OptionSelectedBg.A)
		case active:
			rendering.FillRect(pc, 0, oy, w, h, r.OptionActiveBg.R, r.OptionActiveBg.G, r.OptionActiveBg.B, r.OptionActiveBg.A)
		}
		if in.props.OptionRender != nil {
			continue
		}
		col := r.TextColor
		if row.opt.Disabled {
			col = r.DisabledColor
		}
		in.paintText(pc, row.opt.Label, r.PadInline, oy+h/2, r.OptionFontSize, col)
		if selected && in.props.MenuItemSelectedIcon != "" {
			edge := in.ctx.Theme.FontSizeIcon
			in.paintGlyph(pc, in.props.MenuItemSelectedIcon, w-r.PadInline-edge, oy+h/2, edge, r.TextColor)
		}
	}
}

// emptyHeight returns the empty dropdown height. Default content mirrors
// official renderEmpty('Select') = <Empty image={SIMPLE} className="ant-empty-small"/>:
// marginXS×2 + emptyImgHeightSM(0.875×controlHeightLG) + gap marginXS +
// description line. An explicit notFoundContent replaces the whole content
// (no illustration).
func (in *SelectInstance) emptyHeight() float64 {
	seed := in.ctx.Theme
	h := seed.MarginXS*2 + seed.FontSize*seed.LineHeight
	if !in.props.NotFoundContentSet {
		h += seed.ControlHeightLG*0.875 + seed.MarginXS
	}
	return h
}

// buildEmptyList composes the empty dropdown: background + (optional small
// illustration) + locale/explicit text; the text is a real Label node so
// audit text assertions can read it.
func (in *SelectInstance) buildEmptyList(w, h float64) *rendering.RenderBox {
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
	emptyText := selectNotFoundText(in.props, in.ctx.Locale)
	if !in.props.NotFoundContentSet && in.ctx.RenderEmptySet && in.ctx.RenderEmpty != nil {
		emptyText = in.ctx.RenderEmpty("Select")
	}
	lbl := prim.NewLabel(prim.LabelProps{
		Text:     emptyText,
		Style:    prim.TextStyle{FontSize: seed.FontSize, Color: seed.ColorTextDescription, HasColor: true, Weight: 400},
		MaxWidth: w - pad*2,
		Seed:     seed,
		Face:     in.ctx.Face,
	})
	children = append(children, lbl)
	col := prim.NewFlexBoxMin(false, 0, prim.CrossCenter, in.ctx.Dir, children)
	return prim.NewCustomPaint(w, h, in.paintListBg, true, prim.NewSizedBox(w, h, prim.Center(col)))
}

func (in *SelectInstance) labelFor(v string) string {
	if l, ok := findOptionLabel(in.props.Options, v); ok {
		return l
	}
	return v
}

func findOptionLabel(opts []SelectOption, v string) (string, bool) {
	for _, o := range opts {
		if o.Value == v {
			return o.Label, true
		}
		if len(o.Options) > 0 {
			if l, ok := findOptionLabel(o.Options, v); ok {
				return l, true
			}
		}
	}
	return "", false
}

// labeled builds {value,label} pairs for labelInValue (official labelInValue).
func (in *SelectInstance) labeled(vals []string) []SelectLabeledValue {
	out := make([]SelectLabeledValue, 0, len(vals))
	for _, v := range vals {
		out = append(out, SelectLabeledValue{Value: v, Label: in.labelFor(v)})
	}
	return out
}

// addTagValue adds one tokenized value (tags/multiple tokenSeparators).
func (in *SelectInstance) addTagValue(v string) bool {
	if v == "" {
		return false
	}
	vals := append([]string(nil), in.Value()...)
	if SelectHas(vals, v) {
		return false
	}
	if in.props.MaxCount > 0 && len(vals) >= in.props.MaxCount {
		return false
	}
	vals = append(vals, v)
	if !in.props.ValueSet {
		in.live = vals
	}
	if in.props.OnSelect != nil {
		in.props.OnSelect(v)
	}
	if in.props.OnChange != nil {
		in.props.OnChange(vals)
	}
	if in.props.LabelInValue && in.props.OnChangeLabeled != nil {
		in.props.OnChangeLabeled(in.labeled(vals))
	}
	return true
}

// splitTokenText splits text on the first-level separators; the trailing
// segment (after the last separator) is returned as rest (still being typed).
func splitTokenText(text string, seps []string) (tokens []string, rest string) {
	if len(seps) == 0 {
		return nil, text
	}
	cur := ""
	for _, r := range text {
		s := string(r)
		isSep := false
		for _, sep := range seps {
			if sep == s {
				isSep = true
				break
			}
		}
		if isSep {
			if cur != "" {
				tokens = append(tokens, cur)
				cur = ""
			}
			continue
		}
		cur += s
	}
	return tokens, cur
}

func (in *SelectInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	paintKitTextCentered(pc, in.ctx, text, x, cy, fontSize, col)
}

func (in *SelectInstance) paintGlyph(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	paintKitGlyph(pc, name, x, cy, edge, iconPaintTheme(name), col)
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

// Size reports the trigger edges (the dropdown is out-of-flow via PopupHost).
func (in *SelectInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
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

// setInputText mirrors search text into the editor without re-entering
// onSearchText (programmatic sync must not reopen a closing dropdown).
func (in *SelectInstance) setInputText(ed *textinput.Editor, s string) {
	if ed == nil {
		return
	}
	in.inputSyncing = true
	ed.SetTextSimple(s)
	in.inputSyncing = false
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
