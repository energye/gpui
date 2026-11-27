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

// time_picker_render.go — TimePicker 实例模式（触发框 + 时/分/秒(/上下午)列）。
// 列几何复用 DatePicker time token（timeColumnWidth=56、timeCellHeight=28、
// 可视 8 行）；每列独立滚动（滚轮/点击映射带偏移），选中项在首行对齐。

import (
	"time"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

const timePanelRows = 8

// TimePickerInstance owns one mounted TimePicker render tree.
type TimePickerInstance struct {
	props        TimePickerProps
	ctx          ScopeCtx
	r            DatePickerResolved
	loc          DateEngineLocaleText
	tm           timeColumnsModel
	tin          *typedInput
	committed    DateEngineDate
	committedHas bool
	value        DateEngineDate
	hasVal       bool
	open         bool
	scroll       [4]float64
	region       *behavior.InteractiveRegion
	trigger      *rendering.RenderBox
	panel        *rendering.RenderBox
	canvas       *rendering.AbsoluteBox
	outer        rendering.RenderObject
	// onChanged rebuilds the owning widget state after open toggle so the
	// declarative host re-renders the new panel size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

// BuildTimePicker constructs one TimePicker render subtree.
func BuildTimePicker(ctx ScopeCtx, p TimePickerProps) *TimePickerInstance {
	c := ctx.Normalize()
	in := &TimePickerInstance{props: p, ctx: c, popupID: "tp-popup-" + p.TrackID}
	in.loc = ResolveDateEngineLocale(in.localeName(c.Locale, p))
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.committed, in.committedHas = in.value, in.hasVal
	in.refresh()
	in.centerScroll()
	return in
}

// Value reports the selected time + whether set.
func (in *TimePickerInstance) Value() (DateEngineDate, bool) { return in.value, in.hasVal }

// IsOpen reports the panel state.
func (in *TimePickerInstance) IsOpen() bool { return in.open }

// ScrollOffset reports one column's scroll offset (tests/facts).
func (in *TimePickerInstance) ScrollOffset(col int) float64 {
	if col < 0 || col >= len(in.scroll) {
		return 0
	}
	return in.scroll[col]
}

// PanelColumns reports the visible column count (2/3 base + meridiem).
func (in *TimePickerInstance) PanelColumns() int { return in.columnCount() }

// PanelSize reports the out-of-flow panel width/height.
func (in *TimePickerInstance) PanelSize() (float64, float64) {
	return in.panelWidth(), in.panelHeight()
}

func (in *TimePickerInstance) rtl() bool { return in.ctx.Dir == ScopeDirRTL }

// colX returns the x of one logical column (RTL mirrored).
func (in *TimePickerInstance) colX(c int) float64 {
	v := c
	if in.rtl() {
		v = in.columnCount() - 1 - c
	}
	return float64(v) * in.r.TimeColumnWidth
}

func (in *TimePickerInstance) colFromX(x float64) int {
	v := int(x / in.r.TimeColumnWidth)
	if in.rtl() {
		v = in.columnCount() - 1 - v
	}
	return v
}

func (in *TimePickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

func (in *TimePickerInstance) hasSeconds() bool {
	f := in.props.Format
	if f == "" {
		return true
	}
	return containsFold(f, "ss")
}

// columnCount returns the visible columns: hour, minute, [second], [meridiem].
func (in *TimePickerInstance) columnCount() int { return in.tm.count() }

// columnValues returns the selectable values for one column
// (hideDisabledOptions filters disabled units out).
func (in *TimePickerInstance) columnValues(col int) []int {
	vals := in.tm.values(col)
	if !in.props.HideDisabledOptions {
		return vals
	}
	dis := in.disabledUnits()
	out := make([]int, 0, len(vals))
	for _, v := range vals {
		if !in.tm.disabled(dis, col, v, in.value) {
			out = append(out, v)
		}
	}
	return out
}

// selectedIndex returns the row index of the current value in one column.
func (in *TimePickerInstance) selectedIndex(col int) int {
	return in.tm.indexIn(in.columnValues(col), col, in.value)
}

// contentX is the left content origin (after inline padding + optional prefix).
func (in *TimePickerInstance) contentX() float64 {
	x := in.r.PadInline
	if in.props.Prefix != "" {
		x += AffixWidth(in.ctx.Theme, in.ctx.Face, in.props.Prefix, in.r.FontSize) + in.r.AffixPadding
	}
	return x
}

// maxScroll returns the max offset for one column.
func (in *TimePickerInstance) maxScroll(col int) float64 {
	n := float64(len(in.columnValues(col)))
	max := (n - timePanelRows) * in.r.TimeCellHeight
	if max < 0 {
		max = 0
	}
	return max
}

func (in *TimePickerInstance) clampScroll(col int, v float64) float64 {
	if v < 0 {
		v = 0
	}
	if m := in.maxScroll(col); v > m {
		v = m
	}
	return v
}

// centerScroll aligns each column's selected row to the first visible row.
func (in *TimePickerInstance) centerScroll() {
	for c := 0; c < in.columnCount(); c++ {
		in.scroll[c] = in.clampScroll(c, float64(in.selectedIndex(c))*in.r.TimeCellHeight)
	}
}

// panelHeight returns the column panel height (+footer when ShowNow).
func (in *TimePickerInstance) panelHeight() float64 {
	h := in.r.TimeCellHeight * timePanelRows
	if in.props.ShowNow {
		h += in.r.TimeCellHeight
	}
	if TimePickerNeedConfirm(in.props) {
		h += in.r.TimeCellHeight
	}
	return h
}

// extraFooter reports the optional bottom slot height (28).
func (in *TimePickerInstance) extraFooterHeight() float64 {
	if in.props.RenderExtraFooter == nil {
		return 0
	}
	return in.r.TimeCellHeight
}

func (in *TimePickerInstance) panelWidth() float64 {
	return in.r.TimeColumnWidth * float64(in.columnCount())
}

// disabledUnits returns the disabled clock units (official disabledTime).
func (in *TimePickerInstance) disabledUnits() DateEngineDisabledTime {
	if in.props.DisabledTime == nil {
		return DateEngineDisabledTime{}
	}
	return in.props.DisabledTime(in.value)
}

func timeDisabled(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// refresh rebuilds the render tree.
func (in *TimePickerInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, DatePickerProps{
		Size: in.props.Size, Variant: in.props.Variant, VariantSet: in.props.VariantSet,
		Status: in.props.Status, Disabled: in.props.Disabled,
	})
	in.loc = ResolveDateEngineLocale(in.localeName(in.ctx.Locale, in.props))
	in.tm = newTimeColumnsModel(in.hasSeconds(), in.props.Use12Hours, in.props.HourStep, in.props.MinuteStep, in.props.SecondStep, in.loc)
	w := in.width()
	h := in.r.Height

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("timepicker-trigger-" + in.props.TrackID)

	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if !in.props.Disabled {
		reserve := in.r.PadInline + in.r.FontSize + in.r.AffixPadding
		if in.props.AllowClear && in.hasVal {
			reserve += in.r.FontSize + in.r.AffixPadding
		}
		iw := w - in.contentX() - reserve
		if iw < 0 {
			iw = 0
		}
		ih := h - in.r.PadBlock*2
		if in.tin == nil {
			in.tin = newTypedInput(in.ctx, iw, ih, in.r.FontSize, in.r.TextColor, false,
				in.onInputKey, func(on bool) {
					if on {
						if !in.open {
							in.open = true
							if in.props.OnOpenChange != nil {
								in.props.OnOpenChange(true)
							}
							in.centerScroll()
							in.refresh()
							in.notifyChanged()
						}
						return
					}
					in.setInputText(in.displayValue())
				})
		} else {
			in.tin.Resize(iw, ih)
		}
		in.setInputText(in.displayValue())
		in.tin.Place(in.canvas, in.contentX(), in.r.PadBlock)
	}
	if in.open {
		in.panel = prim.NewCustomPaint(in.panelWidth(), in.panelHeight(), in.paintPanel, true, nil)
		in.panel.SetDebugName("timepicker-panel-" + in.props.TrackID)
	} else {
		in.panel = nil
	}
	// 面板由窗口 PopupHost 出流渲染（不再放进本组件 canvas，避免撑高/裁剪）。

	outer := rendering.RenderObject(in.canvas)
	in.region = nil
	if !in.props.Disabled {
		reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{
			Label: in.props.TrackID,
		}, in.canvas)
		reg.SetDebugName("timepicker-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger clear / toggle (panel clicks come via PopupHost).
func (in *TimePickerInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	w := in.width()
	suffixX := w - in.r.PadInline - in.r.FontSize
	clearX := suffixX - in.r.FontSize - in.r.AffixPadding
	if in.props.AllowClear && in.hasVal && !in.props.Disabled && x >= clearX && x < clearX+in.r.FontSize {
		in.clear()
		return
	}
	if in.tin != nil && x < w-in.r.PadInline-in.r.FontSize-in.r.AffixPadding {
		if in.tin.FocusNode() != nil {
			in.tin.FocusNode().RequestFocus()
			in.tin.SelectAll()
		}
		if !in.open {
			in.open = true
			if in.props.OnOpenChange != nil {
				in.props.OnOpenChange(true)
			}
			in.centerScroll()
			in.refresh()
			in.notifyChanged()
		}
		return
	}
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
	if in.open {
		in.centerScroll()
	}
	in.refresh()
	in.notifyChanged()
}

// onPanelTapAt routes a click inside the columns (panel via PopupHost).
func (in *TimePickerInstance) onPanelTapAt(x, y float64) {
	// 页脚区（Now / 确定）。
	baseH := in.r.TimeCellHeight * timePanelRows
	if y >= in.panelHeight() {
		return // extraFooter 区不参与面板点击
	}
	if in.props.ShowNow && y >= baseH && y < baseH+in.r.TimeCellHeight && !TimePickerNeedConfirm(in.props) {
		in.setNow()
		return
	}
	if TimePickerNeedConfirm(in.props) && y >= baseH {
		// 左半=Now（若有）、右半=确定。
		if in.props.ShowNow && x < in.panelWidth()/2 {
			in.setNow()
			return
		}
		in.commitPending()
		return
	}
	col := in.colFromX(x)
	if col < 0 || col >= in.columnCount() {
		return
	}
	idx := int((y + in.scroll[col]) / in.r.TimeCellHeight)
	vals := in.columnValues(col)
	if idx < 0 || idx >= len(vals) {
		return
	}
	in.pickValue(col, vals[idx])
}

// onPanelWheel scrolls the column under the pointer.
func (in *TimePickerInstance) onPanelWheel(ev input.PointerEvent) bool {
	if ev.ScrollY == 0 {
		return false
	}
	// router 的 wheel 通道给的是屏幕坐标；面板只做竖直滚动（页面水平偏移
	// 恒 0 的宿主语义），用弹层锚点的绝对 X 换算列局部 X。
	lx := ev.X
	if n := TrackedNode(in.popupID); n != nil {
		if sz := n.Size(); sz.Width > 0 {
			lx = ev.X - AbsRenderRect(n).Min.X
		}
	}
	col := int(lx / in.r.TimeColumnWidth)
	if col < 0 || col >= in.columnCount() {
		col = 0
	}
	in.scroll[col] = in.clampScroll(col, in.scroll[col]+ev.ScrollY)
	if in.props.ChangeOnScroll {
		vals := in.columnValues(col)
		if len(vals) > 0 {
			idx := int((in.scroll[col] + in.r.TimeCellHeight/2) / in.r.TimeCellHeight)
			if idx < 0 {
				idx = 0
			}
			if idx >= len(vals) {
				idx = len(vals) - 1
			}
			in.scroll[col] = float64(idx) * in.r.TimeCellHeight
			in.applyWheelValue(col, vals[idx])
		}
	}
	in.repaint()
	return true
}

// applyWheelValue applies a column value from wheel scrolling (keeps offset).
func (in *TimePickerInstance) applyWheelValue(col, v int) {
	dis := in.disabledUnits()
	if in.tm.disabled(dis, col, v, in.value) {
		return
	}
	if !in.hasVal {
		in.value, in.hasVal = DateEngineDate{}, true
	}
	in.value = in.tm.apply(col, v, in.value)
	if !TimePickerNeedConfirm(in.props) && in.props.OnChange != nil {
		in.props.OnChange(in.value)
	}
	in.refresh()
	in.notifyChanged()
}

// pickValue applies one column pick (guard disabled units).
func (in *TimePickerInstance) pickValue(col, v int) {
	dis := in.disabledUnits()
	if in.tm.disabled(dis, col, v, in.value) {
		return
	}
	if !in.hasVal {
		in.value, in.hasVal = DateEngineDate{}, true
	}
	in.value = in.tm.apply(col, v, in.value)
	if !TimePickerNeedConfirm(in.props) && in.props.OnChange != nil && in.hasVal {
		in.props.OnChange(in.value)
	}
	in.centerScroll()
	in.refresh()
	in.notifyChanged()
}

// setNow picks the wall-clock time (official showNow).
func (in *TimePickerInstance) setNow() {
	n := time.Now()
	if !in.props.ValueSet {
		in.value.Hour, in.value.Minute, in.value.Second = n.Hour(), n.Minute(), n.Second()
		in.hasVal = true
	}
	if !TimePickerNeedConfirm(in.props) && in.props.OnChange != nil && in.hasVal {
		in.props.OnChange(in.value)
	}
	in.centerScroll()
	in.refresh()
	in.notifyChanged()
}

// commitPending commits the draft (OK footer) and closes.
func (in *TimePickerInstance) commitPending() {
	if in.props.OnChange != nil && in.hasVal {
		in.props.OnChange(in.value)
	}
	in.committed, in.committedHas = in.value, in.hasVal
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// clear empties the selection (allowClear).
func (in *TimePickerInstance) clear() {
	if !in.props.ValueSet {
		in.hasVal = false
		in.value = DateEngineDate{}
	}
	if in.props.OnClear != nil {
		in.props.OnClear()
	}
	in.refresh()
	in.notifyChanged()
}

func (in *TimePickerInstance) localeName(scope string, p TimePickerProps) string {
	if p.Locale != "" {
		return p.Locale
	}
	return scope
}

// OKText / PlaceholderText expose locale copy (tests/facts).
func (in *TimePickerInstance) OKText() string { return in.loc.Ok }

func (in *TimePickerInstance) PlaceholderText() string {
	if in.props.Placeholder != "" {
		return in.props.Placeholder
	}
	return in.loc.TimePlaceholder
}

// InputText / InputFocusNode expose the typed editor.
func (in *TimePickerInstance) InputText() string { return in.tin.Text() }

func (in *TimePickerInstance) InputFocusNode() *focus.FocusNode { return in.tin.FocusNode() }

func (in *TimePickerInstance) displayValue() string {
	if !in.hasVal {
		return ""
	}
	f := in.props.Format
	if f == "" {
		f = "HH:mm:ss"
	}
	return FormatDateEngineDate(in.value, f, false, in.loc, 0)
}

func (in *TimePickerInstance) setInputText(t string) { in.tin.SetText(t) }

func (in *TimePickerInstance) onInputKey(ev input.KeyEvent) bool {
	switch ev.Key {
	case input.KeyEscape:
		in.setInputText(in.displayValue())
		if in.open {
			in.open = false
			if in.props.OnOpenChange != nil {
				in.props.OnOpenChange(false)
			}
			in.refresh()
			in.notifyChanged()
		}
		return true
	case input.KeyEnter:
		in.parseCommit(in.tin.Text())
		return true
	}
	return false
}

// parseCommit parses typed time text and commits (official typing).
func (in *TimePickerInstance) parseCommit(text string) bool {
	f := in.props.Format
	if f == "" {
		f = "HH:mm:ss"
	}
	d, ok := ParseDateEngineDate(text, []string{f, "HH:mm:ss", "HH:mm"}, false, in.loc)
	if !ok {
		in.setInputText(in.displayValue())
		return false
	}
	if !in.hasVal {
		in.value, in.hasVal = DateEngineDate{}, true
	}
	in.value.Hour, in.value.Minute, in.value.Second = d.Hour, d.Minute, d.Second
	if in.props.OnChange != nil {
		in.props.OnChange(in.value)
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.centerScroll()
	in.refresh()
	in.notifyChanged()
	in.setInputText(in.displayValue())
	return true
}

// paintTrigger draws the input box + selected time text.
func (in *TimePickerInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
	txt := in.props.Placeholder
	if txt == "" {
		txt = in.loc.TimePlaceholder
	}
	col := r.PlaceholderColor
	if in.hasVal {
		format := in.props.Format
		if format == "" {
			format = "HH:mm:ss"
		}
		txt = FormatDateEngineDate(in.value, format, false, in.loc, 0)
		col = r.TextColor
	}
	if in.props.Prefix != "" {
		PaintAffix(pc, in.ctx.Theme, in.ctx.Face, in.props.Prefix, r.PadInline, h/2, r.FontSize, r.FontSize, r.PlaceholderColor, r.TextColor, true)
	}
	if !(in.tin != nil && in.hasVal) {
		in.paintText(pc, txt, in.contentX(), h/2, r.FontSize, col)
	}
	suffixX := w - r.PadInline - r.FontSize
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		in.paintIcon(pc, "CloseCircleFilled", suffixX-r.FontSize-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	in.paintIcon(pc, "ClockCircleOutlined", suffixX, h/2, r.FontSize, r.PlaceholderColor)
}

// paintPanel draws the scrollable columns (+ optional Now footer).
func (in *TimePickerInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	rendering.FillRoundRect(pc, 0, 0, size.Width, size.Height, r.PanelRadius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)
	dis := in.disabledUnits()
	for col := 0; col < in.columnCount(); col++ {
		cx := in.colX(col)
		vals := in.columnValues(col)
		sel := in.selectedIndex(col)
		for i, v := range vals {
			cy := float64(i)*r.TimeCellHeight - in.scroll[col]
			if cy+r.TimeCellHeight <= 0 || cy >= r.TimeCellHeight*timePanelRows {
				continue
			}
			if i == sel {
				highlight := r.CellHoverBg
				rendering.FillRect(pc, cx, cy, r.TimeColumnWidth, r.TimeCellHeight, highlight.R, highlight.G, highlight.B, highlight.A)
			}
			col2 := r.TextColor
			if in.unitDisabled(dis, col, v) {
				col2 = r.CellOutViewColor
			}
			if i == sel {
				col2 = r.CellSelectedBg
			}
			label := in.tm.label(col, v)
			tw := in.measureText(label, r.FontSize)
			in.paintText(pc, label, cx+(r.TimeColumnWidth-tw)/2, cy+r.TimeCellHeight/2, r.FontSize, col2)
		}
	}
	if in.props.ShowNow && !TimePickerNeedConfirm(in.props) {
		fy := r.TimeCellHeight*timePanelRows + r.TimeCellHeight/2
		tw := in.measureText(in.loc.Now, r.FontSize-1)
		in.paintText(pc, in.loc.Now, size.Width-r.PadInline-tw, fy, r.FontSize-1, r.CellSelectedBg)
	}
	if TimePickerNeedConfirm(in.props) {
		fy := r.TimeCellHeight*timePanelRows + r.TimeCellHeight/2
		if in.props.ShowNow {
			in.paintText(pc, in.loc.Now, r.PadInline, fy, r.FontSize-1, r.CellSelectedBg)
		}
		ok := in.loc.Ok
		ow := in.measureText(ok, r.FontSize)
		in.paintText(pc, ok, size.Width-r.PadInline-ow, fy, r.FontSize, r.CellSelectedBg)
	}
}

// unitDisabled reports whether one column value is disabled.
func (in *TimePickerInstance) unitDisabled(dis DateEngineDisabledTime, col, v int) bool {
	return in.tm.disabled(dis, col, v, in.value)
}

func (in *TimePickerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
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

func (in *TimePickerInstance) label(text string, fontSize float64, col theme.Color) *rendering.RenderText {
	return prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
}

func (in *TimePickerInstance) measureText(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	return in.label(text, fontSize, in.ctx.Theme.ColorText).MeasureWidth(text)
}

// paintIcon draws a named icon glyph centered vertically at cy, left at x.
func (in *TimePickerInstance) paintIcon(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: iconPaintTheme(name), Main: col}
	pc.Save()
	pc.Translate(x, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

func (in *TimePickerInstance) repaint() {
	if in.trigger != nil {
		in.trigger.MarkNeedsPaint()
	}
	if in.panel != nil {
		in.panel.MarkNeedsPaint()
	}
}

func (in *TimePickerInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow time column panel.
func (in *TimePickerInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.panelWidth(), Height: in.panelHeight() + in.extraFooterHeight(),
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *TimePickerInstance) popupContent() Widget {
	inner := Widget(renderObjectWidget{ro: in.panel})
	if in.props.RenderExtraFooter != nil {
		inner = SizedBox(in.panelWidth(), in.panelHeight()+in.extraFooterHeight(),
			Column(renderObjectWidget{ro: in.panel}, in.props.RenderExtraFooter))
	}
	return GestureBox(inner,
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnWheel: in.onPanelWheel})
}

// dismiss closes the panel on outside-click.
func (in *TimePickerInstance) dismiss() {
	if !in.open {
		return
	}
	if TimePickerNeedConfirm(in.props) {
		in.value, in.hasVal = in.committed, in.committedHas
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// Outer returns the render root.
func (in *TimePickerInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (panel is out-of-flow via PopupHost).
func (in *TimePickerInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *TimePickerInstance) updateProps(p TimePickerProps) {
	in.props = p
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.r = ResolveDatePicker(in.ctx.Theme, DatePickerProps{Size: p.Size, Variant: p.Variant, VariantSet: p.VariantSet, Status: p.Status, Disabled: p.Disabled})
	in.refresh()
	if p.ValueSet {
		in.centerScroll()
	}
}
