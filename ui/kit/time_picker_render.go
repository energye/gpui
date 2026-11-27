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
	props   TimePickerProps
	ctx     ScopeCtx
	r       DatePickerResolved
	loc     DateEngineLocaleText
	value   DateEngineDate
	hasVal  bool
	open    bool
	scroll  [4]float64
	region  *behavior.InteractiveRegion
	trigger *rendering.RenderBox
	panel   *rendering.RenderBox
	canvas  *rendering.AbsoluteBox
	outer   rendering.RenderObject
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
	in.loc = ResolveDateEngineLocale(c.Locale)
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	if p.OpenSet {
		in.open = p.Open
	}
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
func (in *TimePickerInstance) columnCount() int {
	n := 2
	if in.hasSeconds() {
		n++
	}
	if in.props.Use12Hours {
		n++
	}
	return n
}

// columnValues returns the selectable values for one column.
func (in *TimePickerInstance) columnValues(col int) []int {
	meridian := in.props.Use12Hours && col == in.columnCount()-1
	secondCol := in.hasSeconds() && col == 2
	switch {
	case meridian:
		return []int{0, 1} // 0=AM, 1=PM
	case col == 0:
		step := TimePickerStep(in.props.HourStep)
		n := 24
		base := 0
		if in.props.Use12Hours {
			n, base = 12, 1
		}
		var out []int
		for v := base; v < base+n; v += step {
			out = append(out, v)
		}
		return out
	case secondCol:
		step := TimePickerStep(in.props.SecondStep)
		var out []int
		for v := 0; v < 60; v += step {
			out = append(out, v)
		}
		return out
	default:
		step := TimePickerStep(in.props.MinuteStep)
		var out []int
		for v := 0; v < 60; v += step {
			out = append(out, v)
		}
		return out
	}
}

// selectedIndex returns the row index of the current value in one column.
func (in *TimePickerInstance) selectedIndex(col int) int {
	vals := in.columnValues(col)
	if len(vals) == 0 {
		return 0
	}
	var want int
	meridian := in.props.Use12Hours && col == in.columnCount()-1
	switch {
	case meridian:
		if in.value.Hour >= 12 {
			want = 1
		}
	case col == 0:
		want = in.value.Hour
		if in.props.Use12Hours {
			want = in.value.Hour % 12
			if want == 0 {
				want = 12
			}
		}
	case col == 1:
		want = in.value.Minute
	default:
		want = in.value.Second
	}
	best, bestD := 0, -1
	for i, v := range vals {
		d := v - want
		if d < 0 {
			d = -d
		}
		if bestD < 0 || d < bestD {
			best, bestD = i, d
		}
	}
	return best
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
	return h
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
	in.loc = ResolveDateEngineLocale(in.ctx.Locale)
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
	// footer（Now）行。
	if in.props.ShowNow && y >= in.r.TimeCellHeight*timePanelRows {
		in.setNow()
		return
	}
	col := int(x / in.r.TimeColumnWidth)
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
		return false
	}
	in.scroll[col] = in.clampScroll(col, in.scroll[col]+ev.ScrollY)
	in.repaint()
	return true
}

// pickValue applies one column pick (guard disabled units).
func (in *TimePickerInstance) pickValue(col, v int) {
	dis := in.disabledUnits()
	meridian := in.props.Use12Hours && col == in.columnCount()-1
	switch {
	case meridian:
		if !in.hasVal {
			in.value, in.hasVal = DateEngineDate{}, true
		}
		base := in.value.Hour % 12
		if v == 1 {
			in.value.Hour = base + 12
		} else {
			in.value.Hour = base
		}
	case col == 0:
		if timeDisabled(dis.Hours, v) {
			return
		}
		if !in.hasVal {
			in.value, in.hasVal = DateEngineDate{}, true
		}
		if in.props.Use12Hours {
			base := in.value.Hour
			if base < 12 {
				in.value.Hour = v % 12
			} else {
				in.value.Hour = (v % 12) + 12
			}
			if in.value.Hour == 12 && v == 12 {
				in.value.Hour = 0
			}
		} else {
			in.value.Hour = v
		}
	case col == 1:
		mi := v
		if timeDisabled(dis.Minutes, mi) {
			return
		}
		if !in.hasVal {
			in.value, in.hasVal = DateEngineDate{}, true
		}
		in.value.Minute = mi
	default:
		if timeDisabled(dis.Seconds, v) {
			return
		}
		if !in.hasVal {
			in.value, in.hasVal = DateEngineDate{}, true
		}
		in.value.Second = v
	}
	if in.props.OnChange != nil && in.hasVal {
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
	if in.props.OnChange != nil && in.hasVal {
		in.props.OnChange(in.value)
	}
	in.centerScroll()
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
	in.paintText(pc, txt, r.PadInline, h/2, r.FontSize, col)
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
		cx := float64(col) * r.TimeColumnWidth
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
			label := pad2(v)
			if in.props.Use12Hours && col == in.columnCount()-1 {
				if v == 0 {
					label = in.loc.MeridiemAM
				} else {
					label = in.loc.MeridiemPM
				}
			}
			tw := in.measureText(label, r.FontSize)
			in.paintText(pc, label, cx+(r.TimeColumnWidth-tw)/2, cy+r.TimeCellHeight/2, r.FontSize, col2)
		}
	}
	if in.props.ShowNow {
		fy := r.TimeCellHeight*timePanelRows + r.TimeCellHeight/2
		tw := in.measureText(in.loc.Now, r.FontSize-1)
		in.paintText(pc, in.loc.Now, size.Width-r.PadInline-tw, fy, r.FontSize-1, r.CellSelectedBg)
	}
}

// unitDisabled reports whether one column value is disabled.
func (in *TimePickerInstance) unitDisabled(dis DateEngineDisabledTime, col, v int) bool {
	if in.props.Use12Hours && col == in.columnCount()-1 {
		return false
	}
	switch col {
	case 0:
		h := v
		if in.props.Use12Hours {
			h = v % 12
			if in.value.Hour >= 12 {
				h += 12
			}
		}
		return timeDisabled(dis.Hours, h)
	case 1:
		return timeDisabled(dis.Minutes, v)
	default:
		if in.hasSeconds() {
			return timeDisabled(dis.Seconds, v)
		}
		return timeDisabled(dis.Minutes, v)
	}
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
			Anchor: in.triggerAbs, Width: in.panelWidth(), Height: in.panelHeight(),
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *TimePickerInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt, OnWheel: in.onPanelWheel})
}

// dismiss closes the panel on outside-click.
func (in *TimePickerInstance) dismiss() {
	if !in.open {
		return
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
