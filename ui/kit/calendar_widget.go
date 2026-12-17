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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// calendar_widget.go — Calendar：头部
// （年/月选择 + 月·年模式切换）+ 日面板 6×7 网格 / 年面板 12 月格。
// 网格与周编号复用 G4 日期引擎（MonthDateEngineMatrix / WeekNumber）。

import (
	"fmt"
	"strconv"

	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// Calendar builds one antd Calendar.
func Calendar(props CalendarProps) Widget { return calendarWidget{props: props} }

type calendarWidget struct{ props CalendarProps }

func (w calendarWidget) CreateState() State { return &calendarState{props: w.props} }

type calendarState struct {
	StateBase
	props CalendarProps

	inited bool
	value  DateEngineDate
	hasVal bool
	mode   CalendarMode
	panel  DateEngineDate // 面板显示的年月（mode=month）或年（mode=year）

	selectCount, changeCount, panelChangeCount int
	lastSource                                 string

	// keyboard/focus（单节点 roving focus）。
	node           *focus.FocusNode
	registeredNode *focus.FocusNode
	autoFocused    bool
	focused        DateEngineDate
	focusInited    bool

	res  CalendarResolved
	ctrl CalendarController
	wake func()
}

func (s *calendarState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(calendarWidget); ok {
		s.props = w.props
	}
}

func (s *calendarState) requestWake() {
	if s.wake != nil {
		s.wake()
	}
}

func (s *calendarState) ensure() {
	if s.inited {
		return
	}
	gen := DefaultDateEngineGenerateConfig()
	today := DateEngineToday(gen)
	if s.props.ValueSet {
		s.value, s.hasVal = s.props.Value, true
	} else if s.props.DefaultSet {
		s.value, s.hasVal = s.props.DefaultValue, true
	} else {
		s.value, s.hasVal = today, true
	}
	s.mode = CalendarModeMonth
	if s.props.ModeSet {
		s.mode = s.props.Mode
	}
	s.panel = s.panelStart(s.value, s.mode)
	s.inited = true
}

func (s *calendarState) panelStart(d DateEngineDate, mode CalendarMode) DateEngineDate {
	gen := DefaultDateEngineGenerateConfig()
	if mode == CalendarModeYear {
		return gen.StartOfYear(d)
	}
	return gen.StartOfMonth(d)
}

// displayValue returns the date currently shown/selected (受控优先).
func (s *calendarState) displayValue() DateEngineDate {
	if s.props.ValueSet {
		return s.props.Value
	}
	return s.value
}

func (s *calendarState) Build(ctx BuildContext) Widget {
	s.ensure()
	s.wake = func() { s.SetState(func() {}) }
	s.setupFocus(ctx)
	s.ctrl.state = s
	if s.props.Controller != nil {
		s.props.Controller.state = s
	}
	r := ResolveCalendar(ctx.Theme(), s.props)
	s.res = r

	headerH := r.ControlH + 2*r.HeaderPadV
	var grid Widget
	var gridH float64
	if s.mode == CalendarModeYear {
		grid, gridH = s.monthPanel(ctx, r)
	} else {
		grid, gridH = s.datePanel(ctx, r)
	}
	totalH := headerH + gridH + 2*r.BodyPadV

	deco := prim.DecorSpec{Bg: r.Bg, FixedW: r.Width, FixedH: totalH}
	if !r.Fullscreen {
		deco.Border = r.BorderColor
		deco.BorderWidth = 1
		deco.Radius = r.RadiusL
	}
	body := Padding(EdgeInsetsOnly(0, r.BodyPadV, 0, r.BodyPadV), grid)
	return SizedBox(r.Width, totalH, DecoratedBox(deco, ColumnMin(s.header(ctx, r, headerH), body)))
}

// localeName resolves the calendar locale: explicit LocaleName wins over
// ConfigProvider ctx.Locale (empty falls back to zh-CN via the locale table).
func (s *calendarState) localeName(ctx BuildContext) string {
	if s.props.LocaleName != "" {
		return s.props.LocaleName
	}
	return ctx.Locale()
}

// ---- 头部 ----

func (s *calendarState) header(ctx BuildContext, r CalendarResolved, headerH float64) Widget {
	if s.props.HeaderRender != nil {
		cfg := CalendarHeaderConfig{
			Value: s.displayValue(),
			Type:  s.mode,
			OnChange: func(d DateEngineDate) {
				s.selectDateWithSource(d, "customize")
			},
			OnTypeChange: func(m CalendarMode) { s.setMode(m) },
		}
		return s.props.HeaderRender(cfg)
	}

	size := InputSizeMedium
	segSize := SegmentedSize("")
	if !r.Fullscreen {
		size = InputSizeSmall
		segSize = SegmentedSizeSmall
	}
	cur := s.displayValue()
	localeName := s.localeName(ctx)
	loc := ResolveDateEngineLocale(localeName)
	toggle := CalendarLocaleResolved(s.props)
	yearSuffix := ""
	if len(localeName) >= 2 && (localeName[0] == 'z' || localeName[0] == 'Z') {
		yearSuffix = "年"
	}

	// 年选择范围：validRange 裁剪，否则 cur.Year±10（20 项）。
	yStart, yEnd := cur.Year-10, cur.Year+9
	if s.props.ValidRangeSet {
		yStart = s.props.ValidRange[0].Year
		yEnd = s.props.ValidRange[1].Year
	}
	var yOpts []SelectOption
	for y := yStart; y <= yEnd; y++ {
		yOpts = append(yOpts, SelectOption{Label: fmt.Sprintf("%d%s", y, yearSuffix), Value: strconv.Itoa(y)})
	}
	yearSel := tbAnchor(s.props.TrackID, "#year", Select(SelectProps{
		Options: yOpts, Value: []string{strconv.Itoa(cur.Year)}, ValueSet: true,
		Size: size, Width: r.YearSelectW, Disabled: s.props.Disabled,
		OnChange: func(v []string) {
			if len(v) > 0 {
				if y, err := strconv.Atoi(v[0]); err == nil {
					s.changeYear(y)
				}
			}
		},
	}))
	items := []Widget{yearSel}

	if s.mode == CalendarModeMonth {
		mStart, mEnd := 1, 12
		if s.props.ValidRangeSet {
			if s.props.ValidRange[0].Year == cur.Year {
				mStart = s.props.ValidRange[0].Month
			}
			if s.props.ValidRange[1].Year == cur.Year {
				mEnd = s.props.ValidRange[1].Month
			}
		}
		var mOpts []SelectOption
		for m := mStart; m <= mEnd; m++ {
			mOpts = append(mOpts, SelectOption{Label: loc.ShortMonth(m), Value: strconv.Itoa(m)})
		}
		monthSel := tbAnchor(s.props.TrackID, "#month", Select(SelectProps{
			Options: mOpts, Value: []string{strconv.Itoa(cur.Month)}, ValueSet: true,
			Size: size, Width: r.MonthSelectW, Disabled: s.props.Disabled,
			OnChange: func(v []string) {
				if len(v) > 0 {
					if m, err := strconv.Atoi(v[0]); err == nil {
						s.changeMonth(m)
					}
				}
			},
		}))
		items = append(items, SizedBox(r.HeaderGap, 0, nil), monthSel)
	}

	seg := tbAnchor(s.props.TrackID, "#mode", Segmented(SegmentedProps{
		Options: []SegmentedOption{
			{Label: toggle.Month, Value: string(CalendarModeMonth)},
			{Label: toggle.Year, Value: string(CalendarModeYear)},
		},
		Value: string(s.mode), ValueSet: true, Size: segSize, Disabled: s.props.Disabled,
		OnChange: func(v SegmentedValue) {
			if m, ok := v.(string); ok {
				s.setMode(CalendarMode(m))
			}
		},
	}))
	items = append(items, SizedBox(r.HeaderGap, 0, nil), seg)

	// 头部 justifyContent flex-end：用前置占位把控件推到右侧（近似）。
	const segEstimate = 96.0
	contentW := r.YearSelectW + r.HeaderGap + segEstimate
	if s.mode == CalendarModeMonth {
		contentW += r.HeaderGap + r.MonthSelectW
	}
	spacer := r.Width - contentW
	if spacer < 0 {
		spacer = 0
	}
	row := RowMin(append([]Widget{SizedBox(spacer, 0, nil)}, items...)...)
	return SizedBox(r.Width, headerH, Padding(EdgeInsetsOnly(0, r.HeaderPadV, 0, r.HeaderPadV), row))
}

// ---- 日面板（mode=month）----

func (s *calendarState) datePanel(ctx BuildContext, r CalendarResolved) (Widget, float64) {
	localeName := s.localeName(ctx)
	gen := DefaultDateEngineGenerateConfig()
	ws := ResolveDateEngineWeekStart(DefaultDateEngineProps(), localeName)
	matrix := MonthDateEngineMatrix(gen, s.panel.Year, s.panel.Month, ws)
	cellH := CalendarCellHeight(r)
	weekW := 0.0
	if s.props.ShowWeek {
		weekW = r.WeekColW
	}
	cellW := (r.Width - weekW) / 7.0
	loc := ResolveDateEngineLocale(localeName)
	wh := loc.WeekHeader(ws)

	var hdr []Widget
	if s.props.ShowWeek {
		hdr = append(hdr, SizedBox(weekW, r.WeekRowH, nil))
	}
	for i := 0; i < 7; i++ {
		hdr = append(hdr, SizedBox(cellW, r.WeekRowH, Padding(EdgeInsetsOnly(0, 0, 0, r.CellPadTop*2), Center(Text(wh[i], TextSize(r.FontSize), TextColor(r.Text))))))
	}
	rows := []Widget{SizedBox(r.Width, r.WeekRowH, RowMin(hdr...))}
	today := DateEngineToday(gen)

	for ri := 0; ri < 6; ri++ {
		var cells []Widget
		if s.props.ShowWeek {
			wk := gen.WeekNumber(matrix[ri][0], ws)
			cells = append(cells, SizedBox(weekW, cellH, Center(Text(strconv.Itoa(wk), TextSize(r.FontSizeSM), TextColor(r.TextSecondary)))))
		}
		for ci := 0; ci < 7; ci++ {
			d := matrix[ri][ci]
			cells = append(cells, calendarDateCell{table: s, res: r, d: d, inView: d.Month == s.panel.Month && d.Year == s.panel.Year, today: today, w: cellW, h: cellH, row: ri, col: ci})
		}
		rows = append(rows, SizedBox(r.Width, cellH, RowMin(cells...)))
	}
	return ColumnMin(rows...), r.WeekRowH + 6*cellH
}

// ---- 年面板（mode=year，12 月格 3×4）----

func (s *calendarState) monthPanel(ctx BuildContext, r CalendarResolved) (Widget, float64) {
	cellW := r.Width / 3.0
	cellH := CalendarCellHeight(r)
	gen := DefaultDateEngineGenerateConfig()
	today := DateEngineToday(gen)
	loc := ResolveDateEngineLocale(s.localeName(ctx))
	var rows []Widget
	for ri := 0; ri < 4; ri++ {
		var cells []Widget
		for ci := 0; ci < 3; ci++ {
			m := ri*3 + ci + 1
			cells = append(cells, calendarMonthCell{table: s, res: r, year: s.panel.Year, month: m, label: loc.ShortMonth(m),
				isToday: today.Year == s.panel.Year && today.Month == m, w: cellW, h: cellH, row: ri, col: ci})
		}
		rows = append(rows, SizedBox(r.Width, cellH, RowMin(cells...)))
	}
	return ColumnMin(rows...), 4 * cellH
}

// ---- 交互 ----

func (s *calendarState) selectDateWithSource(d DateEngineDate, source string) {
	if s.props.Disabled || s.props.Loading {
		return
	}
	if CalendarIsDisabled(s.props, d) {
		return
	}
	s.requestFocus()
	if s.node != nil && s.node.HasFocus() {
		s.focused, s.focusInited = d, true
	}
	old := s.displayValue()
	if !s.props.ValueSet {
		s.value, s.hasVal = d, true
	}
	s.selectCount++
	s.lastSource = source
	if s.props.OnSelect != nil {
		s.props.OnSelect(d, CalendarSelectInfo{Source: source})
	}
	if !old.SameDay(d) {
		s.changeCount++
		if s.props.OnChange != nil {
			s.props.OnChange(d)
		}
	}
	crossing := d.Year != s.panel.Year || (s.mode == CalendarModeMonth && d.Month != s.panel.Month)
	if crossing {
		s.panel = s.panelStart(d, s.mode)
		s.panelChangeCount++
		if s.props.OnPanelChange != nil {
			s.props.OnPanelChange(d, s.mode)
		}
	}
	s.requestWake()
}

func (s *calendarState) selectMonthCell(d DateEngineDate) {
	if s.props.Disabled || s.props.Loading {
		return
	}
	gen := DefaultDateEngineGenerateConfig()
	cur := s.displayValue()
	nd := DateEngineDate{Year: d.Year, Month: d.Month, Day: cur.Day}
	if dim := gen.DaysInMonth(nd.Year, nd.Month); nd.Day > dim {
		nd.Day = dim
	}
	if CalendarIsDisabled(s.props, nd) {
		return
	}
	s.requestFocus()
	if s.node != nil && s.node.HasFocus() {
		s.focused, s.focusInited = nd, true
	}
	if !s.props.ValueSet {
		s.value, s.hasVal = nd, true
	}
	s.selectCount++
	s.lastSource = "month"
	if s.props.OnSelect != nil {
		s.props.OnSelect(nd, CalendarSelectInfo{Source: "month"})
	}
	if !cur.SameDay(nd) {
		s.changeCount++
		if s.props.OnChange != nil {
			s.props.OnChange(nd)
		}
	}
	s.mode = CalendarModeMonth
	s.panel = s.panelStart(nd, CalendarModeMonth)
	s.panelChangeCount++
	if s.props.OnPanelChange != nil {
		s.props.OnPanelChange(nd, CalendarModeMonth)
	}
	s.requestWake()
}

func (s *calendarState) changeYear(y int) {
	gen := DefaultDateEngineGenerateConfig()
	cur := s.displayValue()
	d := DateEngineDate{Year: y, Month: cur.Month, Day: cur.Day}
	if dim := gen.DaysInMonth(d.Year, d.Month); d.Day > dim {
		d.Day = dim
	}
	s.selectDateWithSource(d, "year")
}

func (s *calendarState) changeMonth(m int) {
	gen := DefaultDateEngineGenerateConfig()
	cur := s.displayValue()
	d := DateEngineDate{Year: cur.Year, Month: m, Day: cur.Day}
	if dim := gen.DaysInMonth(d.Year, d.Month); d.Day > dim {
		d.Day = dim
	}
	s.selectDateWithSource(d, "month")
}

func (s *calendarState) setMode(m CalendarMode) {
	if s.props.Disabled || s.props.Loading {
		return
	}
	s.mode = m
	s.panel = s.panelStart(s.displayValue(), m)
	s.panelChangeCount++
	if s.props.OnPanelChange != nil {
		s.props.OnPanelChange(s.displayValue(), m)
	}
	s.requestWake()
}

// Dispose clears the controller wiring（视图卸载）.
func (s *calendarState) setupFocus(ctx BuildContext) {
	if s.node == nil {
		s.node = focus.NewFocusNode("calendar-" + s.props.TrackID)
		s.node.OnKey = s.onKey
		s.node.OnFocusChange = func(focused bool) {
			if focused {
				s.focused = s.displayValue()
				s.focusInited = true
			}
			s.SetState(func() {})
		}
	}
	n, _ := syncFocusRegistration(ctx, s.node, s.registeredNode, false, s.autoFocused)
	s.registeredNode = n
}

func (s *calendarState) requestFocus() {
	if s.node != nil {
		s.node.RequestFocus()
	}
}

func (s *calendarState) focusVisible() bool {
	return s.node != nil && s.node.HasFocus() && !s.props.Disabled && !s.props.Loading
}

// onKey navigates the focused cell（Left/Right 日、Up/Down 周、PageUp/Down 月；
// Month mode Left/Right 月、Up/Down 3 月、PageUp/Down 年；Enter/Space 选中）.
func (s *calendarState) onKey(e focus.KeyEvent) bool {
	ie := inputKeyFromFocus(e)
	if !ie.Pressed || s.props.Disabled || s.props.Loading || s.node == nil || !s.node.HasFocus() {
		return false
	}
	if !s.focusInited {
		s.focused = s.displayValue()
		s.focusInited = true
	}
	next, consumed, selectIt := calendarKeyNavigate(s.mode, s.focused, ie.Key)
	if !consumed {
		return false
	}
	s.focused = next
	crossing := next.Year != s.panel.Year || next.Month != s.panel.Month
	if crossing {
		s.panel = s.panelStart(next, s.mode)
		s.panelChangeCount++
		if s.props.OnPanelChange != nil {
			s.props.OnPanelChange(next, s.mode)
		}
	}
	if selectIt {
		if s.mode == CalendarModeYear {
			s.selectMonthCell(next)
		} else {
			s.selectDateWithSource(next, "date")
		}
	}
	s.requestWake()
	return true
}

// calendarKeyNavigate resolves one keyboard step (pure; unit-testable).
func calendarKeyNavigate(mode CalendarMode, focused DateEngineDate, key input.Key) (DateEngineDate, bool, bool) {
	gen := DefaultDateEngineGenerateConfig()
	d := focused
	switch mode {
	case CalendarModeYear:
		switch key {
		case input.KeyArrowLeft:
			d = calendarAddMonths(d, -1)
		case input.KeyArrowRight:
			d = calendarAddMonths(d, 1)
		case input.KeyArrowUp:
			d = calendarAddMonths(d, -3)
		case input.KeyArrowDown:
			d = calendarAddMonths(d, 3)
		case input.KeyPageUp:
			d = calendarAddMonths(d, -12)
		case input.KeyPageDown:
			d = calendarAddMonths(d, 12)
		case input.KeyEnter, input.KeySpace:
			return d, true, true
		default:
			return d, false, false
		}
		d.Day = 1
		return d, true, false
	}
	switch key {
	case input.KeyArrowLeft:
		d = gen.AddDays(d, -1)
	case input.KeyArrowRight:
		d = gen.AddDays(d, 1)
	case input.KeyArrowUp:
		d = gen.AddDays(d, -7)
	case input.KeyArrowDown:
		d = gen.AddDays(d, 7)
	case input.KeyPageUp:
		d = calendarAddMonths(d, -1)
	case input.KeyPageDown:
		d = calendarAddMonths(d, 1)
	case input.KeyEnter, input.KeySpace:
		return d, true, true
	default:
		return d, false, false
	}
	return d, true, false
}

func calendarAddMonths(d DateEngineDate, delta int) DateEngineDate {
	gen := DefaultDateEngineGenerateConfig()
	m := d.Month - 1 + delta
	d.Year += m / 12
	d.Month = m%12 + 1
	if d.Month < 1 {
		d.Month += 12
		d.Year--
	}
	if dim := gen.DaysInMonth(d.Year, d.Month); d.Day > dim {
		d.Day = dim
	}
	return d
}

func (s *calendarState) Dispose() {
	unregisterFocusNode(s.Context(), s.registeredNode)
	s.node = nil
	s.registeredNode = nil
	s.wake = nil
}

// ---- 单元格 ----

type calendarDateCell struct {
	table  *calendarState
	res    CalendarResolved
	d      DateEngineDate
	inView bool
	today  DateEngineDate
	w, h   float64
	row    int
	col    int
}

func (w calendarDateCell) CreateState() State { return &calendarDateCellState{w: w} }

type calendarDateCellState struct {
	StateBase
	w     calendarDateCell
	hover bool
}

func (s *calendarDateCellState) DidUpdateWidget(old, next Widget) {
	if x, ok := next.(calendarDateCell); ok {
		s.w = x
	}
}

func (s *calendarDateCellState) Build(ctx BuildContext) Widget {
	w := s.w
	t := w.table
	r := w.res

	sel := t.hasVal && t.displayValue().SameDay(w.d)
	today := w.d.SameDay(w.today)
	dis := CalendarIsDisabled(t.props, w.d) || t.props.Disabled || t.props.Loading
	focused := t.focusVisible() && t.focused.SameDay(w.d)
	info := CalendarCellInfo{Type: "date", InView: w.inView, IsToday: today, Selected: sel, Focused: focused}
	anchor := fmt.Sprintf("#d-%d-%d", w.row, w.col)

	if t.props.FullCellRender != nil {
		cell := tbAnchor(t.props.TrackID, anchor, GestureBox(t.props.FullCellRender(w.d, info), GestureProps{Label: "cal-cell", OnTap: func() {
			t.selectDateWithSource(w.d, "date")
		}}))
		return SizedBox(w.w, w.h, cell)
	}

	bg := theme.RGBA(0, 0, 0, 0)
	if sel {
		bg = r.ItemActiveBg
	} else if s.hover && !dis {
		bg = r.HoverBg
	}
	// 官方：日期格顶边 2px（常态 colorSplit；今天/选中 colorPrimary）。
	border := r.Split
	bw := r.LineWidthBold
	if today || sel {
		border = r.TodayColor
	}
	if focused {
		border, bw = r.FocusColor, r.FocusWidth
	}

	dayColor := r.Text
	if !w.inView {
		dayColor = r.TextDisabled
	}
	if dis {
		dayColor = r.TextDisabled
	}
	if today || sel {
		dayColor = r.SelectedText
	}

	innerW := w.w - 8 - r.CellPadInline*2
	contentH := 0.0
	if r.Fullscreen {
		contentH = r.DateContentH
	}
	var content Widget = SizedBox(0, 0, nil)
	if t.props.CellRender != nil {
		content = t.props.CellRender(w.d, info)
	}
	body := ColumnMin(
		SizedBox(innerW, r.DateValueHeight, Text(pad2(w.d.Day), TextSize(r.FontSize), TextColor(dayColor))),
		SizedBox(innerW, contentH, content),
	)
	deco := prim.DecorSpec{FixedW: w.w - 8, FixedH: w.h, Bg: bg, Border: border, BorderWidth: bw}
	box := SizedBox(w.w, w.h, Padding(EdgeInsetsOnly(4, 0, 4, 0), DecoratedBox(deco,
		Padding(EdgeInsetsOnly(r.CellPadInline, r.CellPadTop, r.CellPadInline, 0), body))))
	return tbAnchor(t.props.TrackID, anchor, GestureBox(box, GestureProps{Label: "cal-cell",
		OnState: func(st WidgetState) {
			h := st.Has(StateHover)
			if h != s.hover {
				s.hover = h
				s.SetState(func() {})
			}
		},
		OnTap: func() { t.selectDateWithSource(w.d, "date") },
	}))
}

type calendarMonthCell struct {
	table   *calendarState
	res     CalendarResolved
	year    int
	month   int
	label   string
	isToday bool
	w, h    float64
	row     int
	col     int
}

func (w calendarMonthCell) CreateState() State { return &calendarMonthCellState{w: w} }

type calendarMonthCellState struct {
	StateBase
	w     calendarMonthCell
	hover bool
}

func (s *calendarMonthCellState) DidUpdateWidget(old, next Widget) {
	if x, ok := next.(calendarMonthCell); ok {
		s.w = x
	}
}

func (s *calendarMonthCellState) Build(ctx BuildContext) Widget {
	w := s.w
	t := w.table
	r := w.res
	d := DateEngineDate{Year: w.year, Month: w.month, Day: 1}
	cur := t.displayValue()
	sel := t.hasVal && cur.Year == w.year && cur.Month == w.month
	isToday := w.isToday
	dis := t.props.Disabled || t.props.Loading
	focused := t.focusVisible() && t.focused.Year == w.year && t.focused.Month == w.month
	info := CalendarCellInfo{Type: "month", InView: true, IsToday: isToday, Selected: sel, Focused: focused}
	anchor := fmt.Sprintf("#m-%d-%d", w.row, w.col)

	if t.props.FullCellRender != nil {
		cell := tbAnchor(t.props.TrackID, anchor, GestureBox(t.props.FullCellRender(d, info), GestureProps{Label: "cal-month-cell", OnTap: func() {
			t.selectMonthCell(d)
		}}))
		return SizedBox(w.w, w.h, cell)
	}

	bg := theme.RGBA(0, 0, 0, 0)
	if sel {
		bg = r.ItemActiveBg
	} else if s.hover && !dis {
		bg = r.HoverBg
	}
	border := theme.RGBA(0, 0, 0, 0)
	bw := 0.0
	if isToday && !sel {
		border = r.TodayColor
		bw = r.LineWidth
	}
	if focused {
		border, bw = r.FocusColor, r.FocusWidth
	}
	col := r.Text
	if sel {
		col = r.SelectedText
	}
	dec := prim.DecorSpec{FixedW: w.w, FixedH: w.h, Bg: bg, Border: border, BorderWidth: bw}
	box := SizedBox(w.w, w.h, DecoratedBox(dec, Center(Text(w.label, TextSize(r.FontSize), TextColor(col)))))
	return tbAnchor(t.props.TrackID, anchor, GestureBox(box, GestureProps{Label: "cal-month-cell",
		OnState: func(st WidgetState) {
			h := st.Has(StateHover)
			if h != s.hover {
				s.hover = h
				s.SetState(func() {})
			}
		},
		OnTap: func() { t.selectMonthCell(d) },
	}))
}
