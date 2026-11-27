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

// date_picker_render.go — DatePicker 实例模式（触发框 + 日历面板）。
// 面板几何按官方 date-picker/style/panel.ts：header=textHeight、body 上下
// paddingXS、weekday 行 = cellHeight+2*pickerCellPaddingVertical、6 行单元格。
// 网格/今天/周起由 G4 日期引擎（MonthDateEngineMatrix/DateEngineToday/
// ResolveDateEngineWeekStart）生成；文案走 DateEngineLocaleText。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/overlay"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// DatePickerInstance owns one mounted DatePicker render tree.
type DatePickerInstance struct {
	props     DatePickerProps
	ctx       ScopeCtx
	r         DatePickerResolved
	loc       DateEngineLocaleText
	weekStart int
	value     DateEngineDate
	hasVal    bool
	open      bool
	view      DateEngineDate // 当前面板显示的年月（当月首日）
	region    *behavior.InteractiveRegion
	trigger   *rendering.RenderBox
	panel     *rendering.RenderBox
	canvas    *rendering.AbsoluteBox
	outer     rendering.RenderObject
	// onChanged rebuilds the owning widget state after runtime interaction
	// (open/select) so the declarative host re-renders the new panel size.
	onChanged func()
	// F4 out-of-flow popup: registry handle + id + trigger absolute anchor.
	popups     *PopupRegistry
	popupID    string
	triggerAbs rendering.Rect
}

// BuildDatePicker constructs one DatePicker render subtree.
func BuildDatePicker(ctx ScopeCtx, p DatePickerProps) *DatePickerInstance {
	c := ctx.Normalize()
	in := &DatePickerInstance{props: p, ctx: c, r: ResolveDatePicker(c.Theme, p), popupID: "dp-popup-" + p.TrackID}
	in.loc = ResolveDateEngineLocale(c.Locale)
	in.weekStart = ResolveDateEngineWeekStart(DateEngineProps{}, c.Locale)
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
	} else if p.DefaultSet {
		in.value, in.hasVal = p.DefaultValue, true
	}
	gen := DefaultDateEngineGenerateConfig()
	if in.hasVal {
		in.view = gen.StartOfMonth(in.value)
	} else {
		in.view = gen.StartOfMonth(DateEngineToday(gen))
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
	return in
}

// Value reports the selected date + whether set.
func (in *DatePickerInstance) Value() (DateEngineDate, bool) { return in.value, in.hasVal }

// IsOpen reports the panel state.
func (in *DatePickerInstance) IsOpen() bool { return in.open }

// ViewMonth reports the panel year/month (panel header source).
func (in *DatePickerInstance) ViewMonth() (int, int) { return in.view.Year, in.view.Month }

// WeekStart reports the resolved first weekday (locale default).
func (in *DatePickerInstance) WeekStart() int { return in.weekStart }

// WeekHeader returns the visible weekday header labels.
func (in *DatePickerInstance) WeekHeader() [7]string { return in.loc.WeekHeader(in.weekStart) }

func (in *DatePickerInstance) width() float64 {
	if in.props.Width > 0 {
		return in.props.Width
	}
	return 200
}

func (in *DatePickerInstance) gen() DateEngineGenerateConfig {
	return DefaultDateEngineGenerateConfig()
}

// grid returns the 6x7 date matrix for the visible month.
func (in *DatePickerInstance) grid() [6][7]DateEngineDate {
	return MonthDateEngineMatrix(in.gen(), in.view.Year, in.view.Month, in.weekStart)
}

// gridTop is the y of the first cell row (after header, body padding, weekday row).
func (in *DatePickerInstance) gridTop() float64 {
	return in.r.TextHeight + in.r.BodyPadV + in.r.WeekdayHeight
}

// refresh rebuilds the render tree.
func (in *DatePickerInstance) refresh() {
	in.r = ResolveDatePicker(in.ctx.Theme, in.props)
	in.loc = ResolveDateEngineLocale(in.ctx.Locale)
	in.weekStart = ResolveDateEngineWeekStart(DateEngineProps{}, in.ctx.Locale)
	w := in.width()
	h := in.r.Height

	// 重建触发器前，从上一帧已布局的触发器捕获窗口绝对锚点（滚动正确）。
	if in.trigger != nil {
		if sz := in.trigger.Size(); sz.Width > 0 && sz.Height > 0 {
			in.triggerAbs = AbsRenderRect(in.trigger)
		}
	}

	in.trigger = prim.NewCustomPaint(w, h, in.paintTrigger, true, nil)
	in.trigger.SetDebugName("datepicker-trigger-" + in.props.TrackID)

	in.canvas = rendering.NewAbsoluteBox(w, h)
	in.canvas.Place(in.trigger, 0, 0)
	if in.open {
		in.panel = prim.NewCustomPaint(in.r.PanelWidth, in.r.PanelHeight, in.paintPanel, true, nil)
		in.panel.SetDebugName("datepicker-panel-" + in.props.TrackID)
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
		reg.SetDebugName("datepicker-" + in.props.TrackID)
		reg.OnTapAt = in.onTapAt
		in.region = reg
		outer = reg
	}
	in.outer = outer
}

// onTapAt routes trigger clear / toggle (panel clicks come via PopupHost).
func (in *DatePickerInstance) onTapAt(x, y float64) {
	h := in.r.Height
	if y >= h {
		return
	}
	w := in.width()
	suffixX := w - in.r.PadInline - in.r.FontSize
	clearX := suffixX - in.r.FontSize - in.r.AffixPadding
	if in.props.AllowClear && in.hasVal && !in.props.Disabled &&
		x >= clearX && x < clearX+in.r.FontSize {
		in.clear()
		return
	}
	if in.props.OpenSet {
		if in.props.OnOpenChange != nil {
			in.props.OnOpenChange(!in.props.Open)
		}
		return
	}
	in.toggleOpen()
}

// toggleOpen flips the panel and rebuilds.
func (in *DatePickerInstance) toggleOpen() {
	in.open = !in.open
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(in.open)
	}
	in.refresh()
	in.notifyChanged()
}

// shiftMonth moves the visible month by delta (+1 next).
func (in *DatePickerInstance) shiftMonth(delta int) {
	in.view = in.gen().AddMonths(in.viewStart(), delta)
	if in.props.OnPanelChange != nil {
		in.props.OnPanelChange(in.view)
	}
	in.refresh()
	in.notifyChanged()
}

func (in *DatePickerInstance) viewStart() DateEngineDate {
	return DateEngineDateOf(in.view.Year, in.view.Month, 1)
}

// onPanelTapAt routes a click inside the panel (header nav / date cells).
func (in *DatePickerInstance) onPanelTapAt(x, y float64) {
	w := in.r.PanelWidth
	if y < in.r.TextHeight {
		// header：左右导航（chevron 区 32 宽）。
		const nav = 32.0
		switch {
		case x < nav:
			in.shiftMonth(-1)
		case x > w-nav:
			in.shiftMonth(1)
		}
		return
	}
	gy := y - in.gridTop()
	if gy < 0 {
		return // weekday row
	}
	row := int(gy / in.r.RowHeight)
	col := int((x - in.r.DatePanelPadH) / in.r.CellWidth)
	if row < 0 || row > 5 || col < 0 || col > 6 {
		return
	}
	d := in.grid()[row][col]
	if DatePickerIsDateDisabled(in.props, d) {
		return
	}
	in.selectDate(d)
}

// selectDate picks a date and closes the panel.
func (in *DatePickerInstance) selectDate(d DateEngineDate) {
	if !in.props.ValueSet {
		in.value, in.hasVal = d, true
	}
	if in.props.OnChange != nil {
		in.props.OnChange(d)
	}
	in.open = false
	if in.props.OnOpenChange != nil {
		in.props.OnOpenChange(false)
	}
	in.refresh()
	in.notifyChanged()
}

// clear empties the selection (allowClear).
func (in *DatePickerInstance) clear() {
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

func (in *DatePickerInstance) notifyChanged() {
	in.syncPopup()
	if in.onChanged != nil {
		in.onChanged()
	}
}

// syncPopup registers/clears the out-of-flow calendar panel.
func (in *DatePickerInstance) syncPopup() {
	if in.popups == nil {
		return
	}
	if in.open && in.panel != nil {
		in.popups.Set(in.popupID, PopupEntry{
			Anchor: in.triggerAbs, Width: in.r.PanelWidth, Height: in.r.PanelHeight,
			Placement: overlay.Bottom, Content: in.popupContent(),
			OnDismiss: in.dismiss,
		})
	} else {
		in.popups.Clear(in.popupID)
	}
}

func (in *DatePickerInstance) popupContent() Widget {
	return GestureBox(renderObjectWidget{ro: in.panel},
		GestureProps{Label: in.popupID, OnTapAt: in.onPanelTapAt})
}

// dismiss closes the panel on outside-click.
func (in *DatePickerInstance) dismiss() {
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

// paintTrigger draws the input box + selected date text.
func (in *DatePickerInstance) paintTrigger(pc *rendering.PaintContext, size rendering.Size) {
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
		txt = in.loc.Placeholder
	}
	col := r.PlaceholderColor
	if in.hasVal {
		format := in.props.Format
		if format == "" {
			format = "YYYY-MM-DD"
		}
		txt = FormatDateEngineDate(in.value, format, false, in.loc, in.weekStart)
		col = r.TextColor
	}
	in.paintText(pc, txt, r.PadInline, h/2, r.FontSize, col)
	suffixX := w - r.PadInline - r.FontSize
	if in.props.AllowClear && in.hasVal && !in.props.Disabled {
		in.paintIcon(pc, "CloseCircleFilled", suffixX-r.FontSize-r.AffixPadding, h/2, r.FontSize, r.PlaceholderColor)
	}
	in.paintIcon(pc, "CalendarOutlined", suffixX, h/2, r.FontSize, r.PlaceholderColor)
}

// paintPanel draws the panel header, weekday row and 6×7 date grid.
func (in *DatePickerInstance) paintPanel(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil {
		return
	}
	r := in.r
	w := size.Width
	rendering.FillRoundRect(pc, 0, 0, w, size.Height, r.PanelRadius, r.PanelBg.R, r.PanelBg.G, r.PanelBg.B, r.PanelBg.A)

	// header：‹ [标题] ›。
	arrowCol := in.ctx.Theme.ColorText
	in.paintIcon(pc, "LeftOutlined", in.ctx.Theme.PaddingXS, r.TextHeight/2, in.ctx.Theme.FontSizeIcon, arrowCol)
	in.paintIcon(pc, "RightOutlined", w-in.ctx.Theme.PaddingXS-in.ctx.Theme.FontSizeIcon, r.TextHeight/2, in.ctx.Theme.FontSizeIcon, arrowCol)
	title := in.headerTitle()
	tw := in.measureText(title, r.FontSize)
	in.paintText(pc, title, (w-tw)/2, r.TextHeight/2, r.FontSize, in.ctx.Theme.ColorTextHeading)

	// weekday 行。
	wh := in.loc.WeekHeader(in.weekStart)
	wy := r.TextHeight + r.BodyPadV + r.WeekdayHeight/2
	for c := 0; c < 7; c++ {
		cx := r.DatePanelPadH + float64(c)*r.CellWidth
		label := wh[c]
		tw := in.measureText(label, r.FontSize)
		in.paintText(pc, label, cx+(r.CellWidth-tw)/2, wy, r.FontSize, r.CellInViewColor)
	}

	// 日期网格。
	gen := in.gen()
	matrix := in.grid()
	today := DateEngineToday(gen)
	top := in.gridTop()
	for row := 0; row < 6; row++ {
		for col := 0; col < 7; col++ {
			d := matrix[row][col]
			cx := r.DatePanelPadH + float64(col)*r.CellWidth
			cy := top + float64(row)*r.RowHeight
			innerX := cx + (r.CellWidth-r.CellHeight)/2
			innerY := cy + r.CellPadV
			selected := in.hasVal && gen.Compare(d, in.value) == 0
			isToday := d.SameDay(today)
			disabled := DatePickerIsDateDisabled(in.props, d)
			inView := d.Month == in.view.Month && d.Year == in.view.Year

			if selected {
				rendering.FillRoundRect(pc, innerX, innerY, r.CellHeight, r.CellHeight, r.RadiusSM, r.CellSelectedBg.R, r.CellSelectedBg.G, r.CellSelectedBg.B, r.CellSelectedBg.A)
			} else if isToday {
				bw := in.ctx.Theme.LineWidth
				rendering.StrokeRoundRect(pc, innerX, innerY, r.CellHeight, r.CellHeight, r.RadiusSM, bw, r.TodayBorder.R, r.TodayBorder.G, r.TodayBorder.B, r.TodayBorder.A)
			}
			col2 := r.CellInViewColor
			if !inView {
				col2 = r.CellOutViewColor
			}
			if disabled {
				col2 = r.CellOutViewColor
			}
			if selected {
				col2 = r.CellSelectedColor
			}
			dayTxt := itoaInt(d.Day)
			tw := in.measureText(dayTxt, r.FontSize)
			in.paintText(pc, dayTxt, cx+(r.CellWidth-tw)/2, cy+r.RowHeight/2, r.FontSize, col2)
		}
	}
}

// headerTitle renders the header copy (official locale words):
// en "Nov 2026" / zh "2026年 11月".
func (in *DatePickerInstance) headerTitle() string {
	if in.loc.Locale == "zh_CN" {
		return itoaInt(in.view.Year) + "年 " + itoaInt(in.view.Month) + "月"
	}
	return in.loc.ShortMonth(in.view.Month) + " " + itoaInt(in.view.Year)
}

func (in *DatePickerInstance) paintText(pc *rendering.PaintContext, text string, x, cy, fontSize float64, col theme.Color) {
	if text == "" {
		return
	}
	lbl := in.label(text, fontSize, col)
	th := fontSize * in.ctx.Theme.LineHeight
	pc.PaintChildAt(lbl, x, cy-th/2)
}

func (in *DatePickerInstance) label(text string, fontSize float64, col theme.Color) *rendering.RenderText {
	return prim.NewLabel(prim.LabelProps{
		Text:  text,
		Style: prim.TextStyle{FontSize: fontSize, Color: col, HasColor: true, Weight: 400},
		Seed:  in.ctx.Theme,
		Face:  in.ctx.Face,
	})
}

func (in *DatePickerInstance) measureText(text string, fontSize float64) float64 {
	if text == "" {
		return 0
	}
	return in.label(text, fontSize, in.ctx.Theme.ColorText).MeasureWidth(text)
}

// paintIcon draws a named icon glyph centered vertically at cy, left at x.
func (in *DatePickerInstance) paintIcon(pc *rendering.PaintContext, name string, x, cy, edge float64, col theme.Color) {
	spec := prim.IconPaintSpec{Name: name, Theme: iconPaintTheme(name), Main: col}
	pc.Save()
	pc.Translate(x, cy-edge/2)
	prim.PaintIconGlyph(pc, rendering.Size{Width: edge, Height: edge}, edge, spec)
	pc.RestoreCanvas()
}

// Outer returns the render root.
func (in *DatePickerInstance) Outer() rendering.RenderObject {
	if in == nil {
		return nil
	}
	return in.outer
}

// Size reports the trigger edges (panel is out-of-flow via PopupHost).
func (in *DatePickerInstance) Size() (float64, float64) {
	return in.width(), in.r.Height
}

// updateProps swaps props and refreshes.
func (in *DatePickerInstance) updateProps(p DatePickerProps) {
	in.props = p
	if p.ValueSet {
		in.value, in.hasVal = p.Value, true
		in.view = in.gen().StartOfMonth(p.Value)
	}
	if p.OpenSet {
		in.open = p.Open
	}
	in.refresh()
}
