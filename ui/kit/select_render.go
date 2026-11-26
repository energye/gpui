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
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/textinput"
	"github.com/energye/gpui/ui/theme"
)

// SelectInstance owns one mounted Select render tree.
type SelectInstance struct {
	props   SelectProps
	ctx     ScopeCtx
	r       SelectResolved
	live    []string // 非受控活值
	open    bool
	search  string // 搜索过滤文本
	input   *textinput.Box
	active  int
	region  *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	list    *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
	// onChanged rebuilds the owning widget state after the instance tree
	// changes (toggle/select/clear). Without it the rendered tree keeps the
	// old trigger-only subtree and the dropdown never appears.
	onChanged func()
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

// FocusNode returns the search edit focus node (nil when ShowSearch is off).
func (in *SelectInstance) FocusNode() any {
	if in == nil || in.input == nil {
		return nil
	}
	return in.input.FocusNode()
}

func (in *SelectInstance) notifyChanged() {
	if in.onChanged != nil {
		in.onChanged()
	}
}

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

	opts := in.filteredOptions()
	totalH := h
	if in.open {
		if len(opts) == 0 {
			totalH = h + in.emptyHeight()
		} else {
			lh := in.r.ListHeight
			if float64(len(opts))*in.r.OptionHeight < lh {
				lh = float64(len(opts)) * in.r.OptionHeight
			}
			totalH = h + lh
		}
	}
	in.canvas = rendering.NewAbsoluteBox(w, totalH)
	in.canvas.Place(in.trigger, 0, 0)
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
			if in.props.Placeholder != "" {
				in.input.SetPlaceholder(in.props.Placeholder)
			}
			in.input.SetDisabled(in.props.Disabled)
			// 保留 box 自身文本 sync 再叠加搜索回调（覆盖会丢键入的画面更新）。
			boxSync := ed.OnChange
			ed.OnChange = func() {
				if boxSync != nil {
					boxSync()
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
				ed.SetTextSimple(want)
			}
		}
		in.canvas.Place(in.input, in.r.PadInline+prefixW, in.r.PadBlock)
	}

	in.list = nil
	if in.open && len(opts) > 0 {
		lh := float64(len(opts)) * in.r.OptionHeight
		if lh > in.r.ListHeight {
			lh = in.r.ListHeight
		}
		in.list = prim.NewCustomPaint(w, lh, in.paintList, true, nil)
		in.list.SetDebugName("select-list-" + in.props.TrackID)
		in.canvas.Place(in.list, 0, h)
	} else if in.open {
		if eh := in.emptyHeight(); eh > 0 {
			in.list = in.buildEmptyList(w, eh)
			in.list.SetDebugName("select-empty-" + in.props.TrackID)
			in.canvas.Place(in.list, 0, h)
		}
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
		// 触发框点击：清除区 / 搜索聚焦 / 展开切换。
		w := in.width()
		if in.props.AllowClear && len(in.Value()) > 0 && x >= w-in.r.ClearIconSize-in.r.PadInline {
			in.clear()
			return
		}
		if in.props.ShowSearch && in.input != nil {
			in.input.FocusNode().RequestFocus()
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
// onSearchText applies live search filtering (official showSearch).
func (in *SelectInstance) onSearchText(text string) {
	in.search = text
	in.open = true
	in.active = 0
	if in.props.OnSearch != nil {
		in.props.OnSearch(text)
	}
	in.refresh()
	in.notifyChanged()
}

// onSearchKey handles dropdown navigation while typing (official keyboard).
func (in *SelectInstance) onSearchKey(ev input.KeyEvent) bool {
	opts := in.filteredOptions()
	switch ev.Key {
	case input.KeyArrowDown:
		if len(opts) > 0 {
			in.active++
			if in.active >= len(opts) {
				in.active = 0
			}
			in.repaint()
		}
		return true
	case input.KeyArrowUp:
		if len(opts) > 0 {
			in.active--
			if in.active < 0 {
				in.active = len(opts) - 1
			}
			in.repaint()
		}
		return true
	case input.KeyEnter:
		if in.active >= 0 && in.active < len(opts) && !opts[in.active].Disabled {
			in.selectOption(opts[in.active])
		}
		return true
	case input.KeyEscape:
		in.open = false
		in.search = ""
		if in.input != nil {
			if ed := in.input.Editor(); ed != nil {
				ed.SetTextSimple("")
			}
		}
		in.refresh()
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
	if !in.open {
		in.search = ""
		in.active = 0
		if in.input != nil {
			if ed := in.input.Editor(); ed != nil {
				ed.SetTextSimple("")
			}
		}
	}
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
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
	in.refresh()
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
	in.refresh()
	in.notifyChanged()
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
			in.paintText(pc, "+"+itoaInt(len(vals)-len(shown)), cx, h/2, r.FontSize, r.PlaceholderColor)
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
	// 箭头 / 自定义 suffixIcon（右侧）。
	if in.props.SuffixIcon != "" {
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
	in.paintListBg(pc, size)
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
	lbl := prim.NewLabel(prim.LabelProps{
		Text:     selectNotFoundText(in.props, in.ctx.Locale),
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
		Face:  in.ctx.Face,
	})
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

func (in *SelectInstance) paintGlyph(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: iconPaintTheme(name), Main: col}
	pc.Save()
	pc.Translate(x, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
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
	if in.open {
		if opts := in.filteredOptions(); len(opts) > 0 {
			lh := float64(len(opts)) * in.r.OptionHeight
			if lh > in.r.ListHeight {
				lh = in.r.ListHeight
			}
			h += lh
		} else {
			h += in.emptyHeight()
		}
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
