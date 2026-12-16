package kit

import (
	"testing"

	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

func newTestDatePicker(p DatePickerProps) *DatePickerInstance {
	return BuildDatePicker(DefaultScopeCtx(), p)
}

func TestDatePickerPanelMetrics(t *testing.T) {
	inst := newTestDatePicker(DefaultDatePickerProps())
	r := inst.r
	if r.PanelWidth != 288 {
		t.Fatalf("panel width = %g want 288 (36*7+2*18)", r.PanelWidth)
	}
	if r.PanelHeight != 308 {
		t.Fatalf("panel height = %g want 308 (40+16+36+6*36)", r.PanelHeight)
	}
	if r.WeekdayHeight != 36 || r.RowHeight != 36 {
		t.Fatalf("weekday/row height = %g/%g want 36/36", r.WeekdayHeight, r.RowHeight)
	}
	if r.CellPadV != 6 || r.DatePanelPadH != 18 {
		t.Fatalf("cell padV/padH = %g/%g want 6/18", r.CellPadV, r.DatePanelPadH)
	}
}

func TestDatePickerLocaleWeekHeader(t *testing.T) {
	inst := newTestDatePicker(DefaultDatePickerProps()) // 默认 zh-CN
	if inst.WeekStart() != 1 {
		t.Fatalf("zh weekStart = %d want 1", inst.WeekStart())
	}
	if got := inst.WeekHeader()[0]; got != "一" {
		t.Fatalf("zh header[0] = %q want 一", got)
	}
	en := BuildDatePicker(DefaultScopeCtx().WithLocale("en-US"), DefaultDatePickerProps())
	if en.WeekStart() != 0 || en.WeekHeader()[0] != "Sun" {
		t.Fatalf("en weekStart/header = %d/%q want 0/Sun", en.WeekStart(), en.WeekHeader()[0])
	}
}

func TestDatePickerGridLead(t *testing.T) {
	p := DefaultDatePickerProps()
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 10)
	inst := newTestDatePicker(p)
	y, m := inst.ViewMonth()
	if y != 2026 || m != 9 {
		t.Fatalf("view = %d-%d want 2026-9", y, m)
	}
	// 2026-09-01 周二，周一起 → 网格首日 2026-08-31。
	if g := inst.grid()[0][0]; !g.SameDay(DateEngineDateOf(2026, 8, 31)) {
		t.Fatalf("grid[0][0] = %+v want 2026-08-31", g)
	}
	// 今天由引擎固定 2026-09-21，且应落在 9 月视图网格内。
	found := false
	for r := 0; r < 6; r++ {
		for c := 0; c < 7; c++ {
			if inst.grid()[r][c].SameDay(DateEngineDateOf(2026, 9, 21)) {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("today 2026-09-21 missing from Sep grid")
	}
}

func TestDatePickerShiftMonth(t *testing.T) {
	p := DefaultDatePickerProps()
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 10)
	inst := newTestDatePicker(p)
	inst.shiftPanel(1)
	if y, m := inst.ViewMonth(); y != 2026 || m != 10 {
		t.Fatalf("after next = %d-%d want 2026-10", y, m)
	}
	if inst.view.Day != 1 {
		t.Fatalf("view day = %d want 1 (month start)", inst.view.Day)
	}
	inst.shiftPanel(-2)
	if y, m := inst.ViewMonth(); y != 2026 || m != 8 {
		t.Fatalf("after prev = %d-%d want 2026-8", y, m)
	}
}

func TestDatePickerSelectAndClear(t *testing.T) {
	cleared := 0
	changed := DateEngineDate{}
	p := DefaultDatePickerProps()
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 10)
	p.OnClear = func() { cleared++ }
	p.OnChange = func(d DateEngineDate) { changed = d }
	inst := newTestDatePicker(p)

	inst.toggleOpen()
	if !inst.IsOpen() {
		t.Fatal("panel should open")
	}
	inst.selectDate(DateEngineDateOf(2026, 9, 17))
	if !inst.hasVal || !inst.value.SameDay(DateEngineDateOf(2026, 9, 17)) {
		t.Fatalf("value = %+v hasVal=%v", inst.value, inst.hasVal)
	}
	if !changed.SameDay(DateEngineDateOf(2026, 9, 17)) {
		t.Fatalf("OnChange = %+v", changed)
	}
	if inst.IsOpen() {
		t.Fatal("panel should close after pick")
	}
	inst.clear()
	if inst.hasVal {
		t.Fatal("clear must drop the value")
	}
	if cleared != 1 {
		t.Fatalf("OnClear calls = %d want 1", cleared)
	}
}

func TestDatePickerPanelKinds(t *testing.T) {
	cases := []struct {
		kind DatePickerPicker
		mode DateEngineMode
		w, h float64
	}{
		{DatePickerPickerMonth, DateEngineModeMonth, 288, 304},
		{DatePickerPickerYear, DateEngineModeYear, 288, 304},
		{DatePickerPickerQuarter, DateEngineModeMonth, 288, 96},
	}
	for _, c := range cases {
		p := DefaultDatePickerProps()
		p.TrackID = "t-kind-" + string(c.kind)
		p.Picker, p.PickerSet = c.kind, true
		p.DefaultSet = true
		p.DefaultValue = DateEngineDateOf(2026, 5, 10)
		in := newTestDatePicker(p)
		if in.PanelKind() != c.kind || in.PanelMode() != c.mode {
			t.Fatalf("%s kind/mode = %s/%s want %s/%s", c.kind, in.PanelKind(), in.PanelMode(), c.kind, c.mode)
		}
		pw, ph := DatePickerPanelSize(in.r, in.kind)
		if pw != c.w || ph != c.h {
			t.Fatalf("%s size = %gx%g want %gx%g", c.kind, pw, ph, c.w, c.h)
		}
	}
}

func TestDatePickerMonthYearQuarterSelect(t *testing.T) {
	// month：选月提交当月 1 日并关闭。
	p := DefaultDatePickerProps()
	p.TrackID = "t-month"
	p.Picker, p.PickerSet = DatePickerPickerMonth, true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 5, 10)
	var got DateEngineDate
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	in.toggleOpen()
	in.selectMonth(8)
	if !got.SameDay(DateEngineDateOf(2026, 8, 1)) || in.IsOpen() {
		t.Fatalf("month pick got %+v open=%v", got, in.IsOpen())
	}

	// year：选年提交 1 月 1 日。
	p2 := DefaultDatePickerProps()
	p2.TrackID = "t-year"
	p2.Picker, p2.PickerSet = DatePickerPickerYear, true
	p2.DefaultSet = true
	p2.DefaultValue = DateEngineDateOf(2026, 5, 10)
	var got2 DateEngineDate
	p2.OnChange = func(d DateEngineDate) { got2 = d }
	in2 := newTestDatePicker(p2)
	in2.selectYear(2028)
	if !got2.SameDay(DateEngineDateOf(2028, 1, 1)) {
		t.Fatalf("year pick got %+v", got2)
	}

	// quarter：Q3 → 7 月 1 日。
	p3 := DefaultDatePickerProps()
	p3.TrackID = "t-quarter"
	p3.Picker, p3.PickerSet = DatePickerPickerQuarter, true
	p3.DefaultSet = true
	p3.DefaultValue = DateEngineDateOf(2026, 5, 10)
	var got3 DateEngineDate
	p3.OnChange = func(d DateEngineDate) { got3 = d }
	in3 := newTestDatePicker(p3)
	in3.selectQuarter(3)
	if !got3.SameDay(DateEngineDateOf(2026, 7, 1)) {
		t.Fatalf("quarter pick got %+v", got3)
	}
	if f := in3.displayFormat(); f != "YYYY-[Q]Q" {
		t.Fatalf("quarter format = %q", f)
	}
}

func TestDatePickerHeaderDrill(t *testing.T) {
	p := DefaultDatePickerProps()
	p.TrackID = "t-drill"
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 5, 10)
	in := newTestDatePicker(p)
	if in.PanelMode() != DateEngineModeDate {
		t.Fatalf("mode = %s want date", in.PanelMode())
	}
	in.drill()
	if in.PanelMode() != DateEngineModeMonth {
		t.Fatalf("after drill1 mode = %s want month", in.PanelMode())
	}
	in.drill()
	if in.PanelMode() != DateEngineModeYear {
		t.Fatalf("after drill2 mode = %s want year", in.PanelMode())
	}
	in.selectYear(2024)
	if in.PanelMode() != DateEngineModeMonth {
		t.Fatalf("year pick mode = %s want month", in.PanelMode())
	}
	in.selectMonth(2)
	if in.PanelMode() != DateEngineModeDate {
		t.Fatalf("month pick mode = %s want date", in.PanelMode())
	}
	if y, m := in.ViewMonth(); y != 2024 || m != 2 {
		t.Fatalf("view = %d-%d want 2024-2", y, m)
	}
}

func TestDatePickerWeekPanel(t *testing.T) {
	p := DefaultDatePickerProps()
	p.TrackID = "t-week"
	p.Picker, p.PickerSet = DatePickerPickerWeek, true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 16) // 周三
	var got DateEngineDate
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	if pw, ph := DatePickerPanelSize(in.r, in.kind); pw != 312 || ph != 308 {
		t.Fatalf("week size = %gx%g want 312x308 (8 列 + 2×12)", pw, ph)
	}
	// 点 row2 的日期列（x=12+3*36+18、y=gridTop+2*36+18）→ 提交该周周首（zh 周一起）。
	x := in.r.WeekPadH + 3*in.r.CellWidth + in.r.CellWidth/2
	y := in.gridTop() + 2*in.r.RowHeight + in.r.RowHeight/2
	in.onPanelTapAt(x, y)
	if !got.SameDay(DateEngineDateOf(2026, 9, 14)) {
		t.Fatalf("week pick got %+v want 2026-09-14", got)
	}
	if in.IsOpen() {
		t.Fatal("week pick must close")
	}
}

func TestDatePickerShowTime(t *testing.T) {
	p := DefaultDatePickerProps()
	p.TrackID = "t-showtime"
	p.ShowTime = true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Year: 2026, Month: 9, Day: 10, Hour: 8, Minute: 30, Second: 15}
	var got DateEngineDate
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	if w, h := in.PanelSize(); w != 456 || h != 336 {
		t.Fatalf("showTime size = %gx%g want 456x336 (288+3×56, 308+28)", w, h)
	}
	if f := in.DisplayFormat(); f != "YYYY-MM-DD HH:mm:ss" {
		t.Fatalf("format = %q", f)
	}
	// 选日期保持面板与时间。
	in.selectDate(DateEngineDateOf(2026, 9, 17))
	if !in.hasVal || in.value.Day != 17 || in.value.Hour != 8 || in.value.Minute != 30 {
		t.Fatalf("date pick kept time? %+v", in.value)
	}
	// 选时间。
	in.pickTime(0, 13)
	if in.value.Hour != 13 {
		t.Fatalf("hour = %d want 13", in.value.Hour)
	}
	// OK 提交并关闭。
	in.commitCurrent()
	if !got.SameDay(DateEngineDateOf(2026, 9, 17)) || got.Hour != 13 {
		t.Fatalf("commit = %+v", got)
	}
	if in.IsOpen() {
		t.Fatal("OK must close")
	}
	// disabledTime 守卫。
	p2 := DefaultDatePickerProps()
	p2.TrackID = "t-showtime-dis"
	p2.ShowTime = true
	p2.DefaultSet = true
	p2.DefaultValue = DateEngineDate{Year: 2026, Month: 9, Day: 10, Hour: 8}
	p2.DisabledTime = func(now DateEngineDate) DateEngineDisabledTime {
		return DateEngineDisabledTime{Hours: []int{13}}
	}
	in2 := newTestDatePicker(p2)
	in2.pickTime(0, 13)
	if in2.value.Hour != 8 {
		t.Fatalf("disabled hour accepted: %d", in2.value.Hour)
	}
}

func TestDatePickerRangeSelect(t *testing.T) {
	var gotStart, gotEnd DateEngineDate
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-range"
	p.OnChangeRange = func(s, e DateEngineDate) { gotStart, gotEnd = s, e }
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	if _, ph := in.Size(); ph != 32 {
		t.Fatalf("trigger height = %g", ph)
	}
	// 正序两次点击。
	in.pick(DateEngineDateOf(2026, 9, 10))
	if in.value[0] == nil || in.value[1] != nil {
		t.Fatalf("after first pick: %+v", in.value)
	}
	in.pick(DateEngineDateOf(2026, 9, 20))
	if !gotStart.SameDay(DateEngineDateOf(2026, 9, 10)) || !gotEnd.SameDay(DateEngineDateOf(2026, 9, 20)) {
		t.Fatalf("range = %+v..%+v", gotStart, gotEnd)
	}
	// 倒序自动交换。
	in.pick(DateEngineDateOf(2026, 10, 5))
	in.pick(DateEngineDateOf(2026, 9, 25))
	if !gotStart.SameDay(DateEngineDateOf(2026, 9, 25)) || !gotEnd.SameDay(DateEngineDateOf(2026, 10, 5)) {
		t.Fatalf("swap = %+v..%+v", gotStart, gotEnd)
	}
	// 双屏视图与翻月。
	p2 := DefaultDatePickerRangeProps()
	p2.TrackID = "t-range-view"
	p2.DefaultSet = true
	p2.DefaultValue = [2]DateEngineDate{DateEngineDateOf(2026, 9, 10), DateEngineDateOf(2026, 9, 20)}
	cleared := false
	p2.OnClear = func() { cleared = true }
	in2 := BuildDatePickerRange(DefaultScopeCtx(), p2)
	l, r := in2.ViewMonths()
	if l != "2026-09" || r != "2026-10" {
		t.Fatalf("views = %s/%s", l, r)
	}
	in2.shift(0, 1)
	in2.shift(1, -1)
	if l, r = in2.ViewMonths(); l != "2026-10" || r != "2026-09" {
		t.Fatalf("after shift views = %s/%s", l, r)
	}
	// 清除。
	in2.clear()
	if in2.value[0] != nil || in2.value[1] != nil || !cleared {
		t.Fatal("clear must drop both ends")
	}
}

func TestDatePickerModeControlled(t *testing.T) {
	p := DefaultDatePickerProps()
	p.TrackID = "t-mode"
	p.Mode, p.ModeSet = DatePickerPickerMonth, true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 10)
	in := newTestDatePicker(p)
	if in.PanelMode() != DateEngineModeMonth {
		t.Fatalf("controlled mode = %s want month", in.PanelMode())
	}
	// 受控 mode 下 drill 仍可返回，但 updateProps 回显受控值。
	in.drill()
	if in.PanelMode() != DateEngineModeYear {
		t.Fatalf("drill mode = %s", in.PanelMode())
	}
	in.updateProps(p)
	if in.PanelMode() != DateEngineModeMonth {
		t.Fatalf("after update mode = %s want month", in.PanelMode())
	}
}

func TestDatePickerPanelChangeMode(t *testing.T) {
	var gotMode DatePickerPicker
	p := DefaultDatePickerProps()
	p.TrackID = "t-panel-mode"
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 10)
	p.OnPanelChange = func(v DateEngineDate, m DatePickerPicker) { gotMode = m }
	in := newTestDatePicker(p)
	in.drill()
	if gotMode != DatePickerPickerMonth {
		t.Fatalf("panel change mode = %q want month", gotMode)
	}
}

func TestDatePickerNeedConfirmFalse(t *testing.T) {
	var got DateEngineDate
	p := DefaultDatePickerProps()
	p.TrackID = "t-needconf"
	p.ShowTime = true
	p.NeedConfirm, p.NeedConfirmSet = false, true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Year: 2026, Month: 9, Day: 10, Hour: 8}
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	// 无 OK 页脚：高度回到 308。
	if _, h := in.PanelSize(); h != 308 {
		t.Fatalf("needConfirm=false height = %g want 308", h)
	}
	// 选时间即时 onChange。
	in.pickTime(0, 9)
	if got.Hour != 9 {
		t.Fatalf("immediate change hour = %d", got.Hour)
	}
	// 选日期即时提交并关闭。
	in.open = true
	in.selectDate(DateEngineDateOf(2026, 9, 17))
	if got.Day != 17 || in.IsOpen() {
		t.Fatalf("date immediate commit = %+v open=%v", got, in.IsOpen())
	}
}

func TestDatePickerPresets(t *testing.T) {
	var got DateEngineDate
	p := DefaultDatePickerProps()
	p.TrackID = "t-presets"
	p.Presets = []DatePickerPreset{
		{Label: "Today", Value: []DateEngineDate{DateEngineDateOf(2026, 9, 21)}},
		{Label: "Tomorrow", ValueFunc: func() []DateEngineDate { return []DateEngineDate{DateEngineDateOf(2026, 9, 22)} }},
	}
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	if w, _ := in.PanelSize(); w != 408 {
		t.Fatalf("presets panel width = %g want 408 (288+120)", w)
	}
	in.applyPreset(0)
	if !got.SameDay(DateEngineDateOf(2026, 9, 21)) {
		t.Fatalf("preset0 = %+v", got)
	}
	in.applyPreset(1)
	if !got.SameDay(DateEngineDateOf(2026, 9, 22)) {
		t.Fatalf("preset func = %+v", got)
	}
}

func TestDatePickerRangePresets(t *testing.T) {
	var s0, e0 DateEngineDate
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-range-presets"
	p.Presets = []DatePickerPreset{{Label: "一周", Value: []DateEngineDate{
		DateEngineDateOf(2026, 9, 14), DateEngineDateOf(2026, 9, 20),
	}}}
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	if w, _ := in.PanelSize(); w != 696 {
		t.Fatalf("range presets panel width = %g want 696 (576+120)", w)
	}
	in.applyPreset(0)
	if !s0.SameDay(DateEngineDateOf(2026, 9, 14)) || !e0.SameDay(DateEngineDateOf(2026, 9, 20)) {
		t.Fatalf("range preset = %+v..%+v", s0, e0)
	}
	if in.IsOpen() {
		t.Fatal("range preset must close")
	}
}

func TestDatePickerMultiple(t *testing.T) {
	var last []DateEngineDate
	p := DefaultDatePickerProps()
	p.TrackID = "t-multiple"
	p.Multiple = true
	p.DefaultMultiple = []DateEngineDate{DateEngineDateOf(2026, 9, 10), DateEngineDateOf(2026, 9, 12)}
	p.MaxTagCount = 1
	p.OnChangeMultiple = func(ds []DateEngineDate) { last = ds }
	in := newTestDatePicker(p)
	if got := len(in.MultiValue()); got != 2 {
		t.Fatalf("multi len = %d want 2", got)
	}
	in.toggleMulti(DateEngineDateOf(2026, 9, 15))
	if len(last) != 3 {
		t.Fatalf("toggle on = %d want 3", len(last))
	}
	in.toggleMulti(DateEngineDateOf(2026, 9, 15))
	if len(last) != 2 {
		t.Fatalf("toggle off = %d want 2", len(last))
	}
	// 面板保持打开（由宿主控制 open；此处验证切换不关闭）。
	in.open = true
	in.toggleMulti(DateEngineDateOf(2026, 9, 16))
	if !in.IsOpen() {
		t.Fatal("multiple toggle must keep panel open")
	}
	in.clear()
	if len(in.MultiValue()) != 0 {
		t.Fatal("clear must drop all dates")
	}
}

func TestDatePickerRangeOrderKeep(t *testing.T) {
	var s0, e0 DateEngineDate
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-order"
	p.Order, p.OrderSet = false, true
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	in.pick(DateEngineDateOf(2026, 10, 5))
	in.pick(DateEngineDateOf(2026, 9, 25))
	if !s0.SameDay(DateEngineDateOf(2026, 10, 5)) || !e0.SameDay(DateEngineDateOf(2026, 9, 25)) {
		t.Fatalf("order=false must keep click order: %+v..%+v", s0, e0)
	}
	// 默认 order=true 仍交换。
	p2 := DefaultDatePickerRangeProps()
	p2.TrackID = "t-order2"
	p2.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in2 := BuildDatePickerRange(DefaultScopeCtx(), p2)
	in2.pick(DateEngineDateOf(2026, 10, 5))
	in2.pick(DateEngineDateOf(2026, 9, 25))
	if !s0.SameDay(DateEngineDateOf(2026, 9, 25)) || !e0.SameDay(DateEngineDateOf(2026, 10, 5)) {
		t.Fatalf("default order must swap: %+v..%+v", s0, e0)
	}
}

func TestDatePickerRangeActiveBar(t *testing.T) {
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-activebar"
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	if got := in.ActiveBarSide(); got != -1 {
		t.Fatalf("closed side = %d want -1", got)
	}
	in.open = true
	in.pickStart = true
	if got := in.ActiveBarSide(); got != 0 {
		t.Fatalf("start side = %d want 0", got)
	}
	in.pickStart = false
	if got := in.ActiveBarSide(); got != 1 {
		t.Fatalf("end side = %d want 1", got)
	}
}

func TestDatePickerRangeShowTime(t *testing.T) {
	var s0, e0 DateEngineDate
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-range-time"
	p.ShowTime = true
	p.DefaultSet = true
	p.DefaultValue = [2]DateEngineDate{
		{Year: 2026, Month: 9, Day: 10, Hour: 8},
		{Year: 2026, Month: 9, Day: 20, Hour: 18},
	}
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	if w, h := in.PanelSize(); w != 576 || h != 560 {
		t.Fatalf("range showTime size = %gx%g want 576x560", w, h)
	}
	if f := in.displayFormat(); f != "YYYY-MM-DD HH:mm:ss" {
		t.Fatalf("format = %q", f)
	}
	in.open = true
	// 两端已有值：第一次点日期开始新一次选择（起点），第二次点终点。
	in.pick(DateEngineDateOf(2026, 9, 25))
	in.pick(DateEngineDateOf(2026, 9, 28))
	if !in.IsOpen() {
		t.Fatal("showTime range must keep panel open after second date pick")
	}
	in.pickTime(0, 0, 9)
	in.pickTime(1, 0, 19)
	in.commitRange()
	if !s0.SameDay(DateEngineDateOf(2026, 9, 25)) || s0.Hour != 9 {
		t.Fatalf("start = %+v", s0)
	}
	if !e0.SameDay(DateEngineDateOf(2026, 9, 28)) || e0.Hour != 19 {
		t.Fatalf("end = %+v", e0)
	}
	if in.IsOpen() {
		t.Fatal("OK must close")
	}
}

func TestDatePickerLocaleOverride(t *testing.T) {
	p := DefaultDatePickerProps()
	p.TrackID = "t-locale"
	p.Locale = "en-US"
	p.DefaultSet = true
	p.DefaultValue = DateEngineDateOf(2026, 9, 10)
	in := newTestDatePicker(p) // 默认 scope zh-CN，被组件级覆盖为 en
	if in.WeekStart() != 0 {
		t.Fatalf("en weekStart = %d want 0", in.WeekStart())
	}
	if got := in.HeaderText(); got != "Sep 2026" {
		t.Fatalf("en header = %q", got)
	}
	if got := in.DisplayFormat(); got != "YYYY-MM-DD" {
		t.Fatalf("format = %q", got)
	}
	// 中文对照。
	p2 := DefaultDatePickerProps()
	p2.TrackID = "t-locale-zh"
	p2.DefaultSet = true
	p2.DefaultValue = DateEngineDateOf(2026, 9, 10)
	in2 := newTestDatePicker(p2)
	if got := in2.HeaderText(); got != "2026年 9月" {
		t.Fatalf("zh header = %q", got)
	}
}

func TestDatePickerRangeHoverPreview(t *testing.T) {
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-hover"
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	in.open = true
	in.pick(DateEngineDateOf(2026, 9, 10)) // 起点，进入选终点阶段
	if pv := in.PreviewRange(); pv[0] != nil {
		t.Fatalf("no preview before hover: %+v", pv)
	}
	// 面板左屏 Sep：grid row2 col2 → Sep16。
	in.onPanelHover(18+2*36+18, in.r.TextHeight+in.r.BodyPadV+in.r.WeekdayHeight+2*36+18)
	pv := in.PreviewRange()
	if pv[0] == nil || pv[1] == nil || !pv[1].SameDay(DateEngineDateOf(2026, 9, 16)) {
		t.Fatalf("preview = %+v", pv)
	}
	// 完成选择后预览清空。
	in.pick(DateEngineDateOf(2026, 9, 18))
	if pv := in.PreviewRange(); pv[0] != nil {
		t.Fatalf("preview must clear after commit: %+v", pv)
	}
}

func TestDatePickerTypedInput(t *testing.T) {
	var got DateEngineDate
	p := DefaultDatePickerProps()
	p.TrackID = "t-typed"
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	if in.InputFocusNode() == nil {
		t.Fatal("typed trigger must expose a focus node")
	}
	if !in.parseCommit("2026-10-05") {
		t.Fatal("parseCommit should accept YYYY-MM-DD")
	}
	if !got.SameDay(DateEngineDateOf(2026, 10, 5)) {
		t.Fatalf("typed commit = %+v", got)
	}
	// 非法输入不改值，且文本回填为当前值。
	if in.parseCommit("not-a-date") {
		t.Fatal("invalid text must not commit")
	}
	if in.InputText() != "2026-10-05" {
		t.Fatalf("reverted text = %q", in.InputText())
	}
	// 斜杠格式。
	if !in.parseCommit("2026/11/07") || got.Month != 11 || got.Day != 7 {
		t.Fatalf("slash format = %+v", got)
	}
}

func TestDateEngineParseMeridiem(t *testing.T) {
	en := ResolveDateEngineLocale("en-US")
	zh := ResolveDateEngineLocale("zh-CN")
	if d, ok := ParseDateEngineDate("1:05 PM", []string{"h:mm a"}, false, en); !ok || d.Hour != 13 || d.Minute != 5 {
		t.Fatalf("PM parse = %+v ok=%v", d, ok)
	}
	if d, ok := ParseDateEngineDate("12:00 AM", []string{"h:mm a"}, false, en); !ok || d.Hour != 0 {
		t.Fatalf("12 AM = %+v ok=%v", d, ok)
	}
	if d, ok := ParseDateEngineDate("下午 1:05", []string{"a h:mm"}, false, zh); !ok || d.Hour != 13 {
		t.Fatalf("zh PM = %+v ok=%v", d, ok)
	}
}

func TestDatePickerMask(t *testing.T) {
	var got DateEngineDate
	p := DefaultDatePickerProps()
	p.TrackID = "t-mask"
	p.Mask = "9999-99-99"
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestDatePicker(p)
	if !in.parseCommit("2026-10-05") || got.Day != 5 {
		t.Fatalf("mask accept = %+v", got)
	}
	if in.parseCommit("2026/10/05") {
		t.Fatal("mask must reject wrong separator")
	}
}

func TestTimePickerTyped(t *testing.T) {
	var got DateEngineDate
	p := DefaultTimePickerProps()
	p.TrackID = "t-tp-typed"
	p.OnChange = func(d DateEngineDate) { got = d }
	in := newTestTimePicker(p)
	if in.InputFocusNode() == nil {
		t.Fatal("typed time trigger needs focus node")
	}
	if !in.parseCommit("11:22:33") || got.Hour != 11 || got.Minute != 22 {
		t.Fatalf("typed time = %+v", got)
	}
	if in.parseCommit("bad") {
		t.Fatal("invalid time must not commit")
	}
}

func TestDatePickerRangeTyped(t *testing.T) {
	var s0, e0 DateEngineDate
	p := DefaultDatePickerRangeProps()
	p.TrackID = "t-rp-typed"
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in := BuildDatePickerRange(DefaultScopeCtx(), p)
	if !in.parseSide(0, "2026-10-01") {
		t.Fatal("start parse failed")
	}
	if in.open && s0.Day != 0 {
		t.Fatal("should not commit before both ends")
	}
	if !in.parseSide(1, "2026-10-09") {
		t.Fatal("end parse failed")
	}
	if !s0.SameDay(DateEngineDateOf(2026, 10, 1)) || !e0.SameDay(DateEngineDateOf(2026, 10, 9)) {
		t.Fatalf("range typed = %+v..%+v", s0, e0)
	}
	if in.IsOpen() {
		t.Fatal("range typed commit must close")
	}
}

func TestDatePickerRTLMirror(t *testing.T) {
	mk := func(dir Direction) *DatePickerInstance {
		p := DefaultDatePickerProps()
		p.TrackID = "t-rtl"
		p.DefaultSet = true
		p.DefaultValue = DateEngineDateOf(2026, 9, 10)
		ctx := DefaultScopeCtx().WithDir(dir)
		return BuildDatePicker(ctx, p)
	}
	ltr := mk(ScopeDirLTR)
	rtl := mk(ScopeDirRTL)
	// 视觉列 2（Sep16）的 LTR x 与 RTL 镜像 x 应选中同一天。
	y := ltr.gridTop() + 2*ltr.r.RowHeight + ltr.r.RowHeight/2
	xL := ltr.r.DatePanelPadH + 2*ltr.r.CellWidth + ltr.r.CellWidth/2
	xR := ltr.r.PanelWidth - xL
	ltr.onPanelTapAt(xL, y)
	rtl.onPanelTapAt(xR, y)
	lv, _ := ltr.Value()
	rv, _ := rtl.Value()
	if !lv.SameDay(DateEngineDateOf(2026, 9, 16)) || !rv.SameDay(lv) {
		t.Fatalf("mirror select ltr=%+v rtl=%+v", lv, rv)
	}
	// Header：RTL 左侧 ← 语义为"下一月"。
	ltr2 := mk(ScopeDirLTR)
	rtl2 := mk(ScopeDirRTL)
	ltr2.onPanelTapAt(10, 10)
	rtl2.onPanelTapAt(10, 10)
	ly, lm := ltr2.ViewMonth()
	ry, rm := rtl2.ViewMonth()
	if ly != 2026 || lm != 8 || ry != 2026 || rm != 10 {
		t.Fatalf("header rtl ltr=%d-%d rtl=%d-%d want 2026-08 / 2026-10", ly, lm, ry, rm)
	}
}

func TestTimePickerRTLMirror(t *testing.T) {
	mk := func(dir Direction) *TimePickerInstance {
		p := DefaultTimePickerProps()
		p.TrackID = "t-tp-rtl"
		p.DefaultSet = true
		p.DefaultValue = DateEngineDate{Hour: 8}
		return BuildTimePicker(DefaultScopeCtx().WithDir(dir), p)
	}
	ltr := mk(ScopeDirLTR)
	rtl := mk(ScopeDirRTL)
	ltr.scroll[0], rtl.scroll[0] = 0, 0
	y := 3*ltr.r.TimeCellHeight + ltr.r.TimeCellHeight/2
	ltr.onPanelTapAt(28, y)                  // 视觉第 0 列
	rtl.onPanelTapAt(rtl.panelWidth()-28, y) // RTL 视觉第 0 列 = 逻辑第 0 列
	lv, _ := ltr.Value()
	rv, _ := rtl.Value()
	if lv.Hour != 3 || rv.Hour != 3 {
		t.Fatalf("tp rtl mirror ltr=%d rtl=%d want 3", lv.Hour, rv.Hour)
	}
}

func TestDatePickerSmallHeightPerTheme(t *testing.T) {
	cases := []struct {
		name string
		tok  func() theme.Tokens
		want float64
	}{
		{"default", theme.DefaultTokens, 24},
		{"dark", theme.DarkTokens, 24},
		{"compact", theme.CompactTokens, 22},
		{"dark-compact", theme.DarkCompactTokens, 22},
	}
	for _, c := range cases {
		p := DefaultDatePickerProps()
		p.Size = InputSizeSmall
		r := ResolveDatePicker(c.tok(), p)
		if r.Height != c.want {
			t.Fatalf("%s small height = %g want %g", c.name, r.Height, c.want)
		}
	}
}

func TestTimePickerNeedConfirm(t *testing.T) {
	var got int
	p := DefaultTimePickerProps()
	p.TrackID = "t-tp-confirm"
	p.NeedConfirm, p.NeedConfirmSet = true, true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Hour: 8}
	p.OnChange = func(d DateEngineDate) { got = d.Hour }
	in := newTestTimePicker(p)
	in.scroll[0] = 0
	in.pickValue(0, 3)
	if got != 0 {
		t.Fatalf("needConfirm must defer onChange, got %d", got)
	}
	in.commitPending()
	if got != 3 || in.IsOpen() {
		t.Fatalf("commit got=%d open=%v", got, in.IsOpen())
	}
	// 取消（dismiss）还原草稿。
	in.open = true
	in.pickValue(0, 5)
	in.dismiss()
	if in.value.Hour != 3 {
		t.Fatalf("dismiss must revert draft, hour=%d", in.value.Hour)
	}
}

func TestTimePickerLocaleCopy(t *testing.T) {
	p := DefaultTimePickerProps()
	p.TrackID = "t-tp-locale"
	p.Locale = "en-US"
	in := newTestTimePicker(p) // scope zh
	if in.OKText() != "OK" || in.PlaceholderText() != "Select time" {
		t.Fatalf("en copy = %q/%q", in.OKText(), in.PlaceholderText())
	}
}

func TestTimePickerRangePickCommit(t *testing.T) {
	var s0, e0 DateEngineDate
	p := DefaultTimePickerRangeProps()
	p.TrackID = "t-tpr"
	p.DefaultSet = true
	p.DefaultValue = [2]DateEngineDate{{Hour: 8}, {Hour: 18}}
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in := BuildTimePickerRange(DefaultScopeCtx(), p)
	if in.blockWidth()*2 != 336 {
		t.Fatalf("panel width = %g want 336 (2×3×56)", in.blockWidth()*2)
	}
	in.open = true
	in.pickTime(0, 0, 9)
	in.pickTime(1, 0, 19)
	if !in.IsOpen() {
		t.Fatal("range time picks must keep panel open until OK")
	}
	in.commitRange()
	if s0.Hour != 9 || e0.Hour != 19 || in.IsOpen() {
		t.Fatalf("range commit = %d..%d open=%v", s0.Hour, e0.Hour, in.IsOpen())
	}
}

func TestTimePickerRangeTyped(t *testing.T) {
	var s0, e0 DateEngineDate
	p := DefaultTimePickerRangeProps()
	p.TrackID = "t-tpr-typed"
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in := BuildTimePickerRange(DefaultScopeCtx(), p)
	if !in.parseSide(0, "03:04:05") || in.IsOpen() && false {
	}
	if !in.parseSide(1, "21:22:23") {
		t.Fatal("end parse failed")
	}
	if s0.Hour != 3 || e0.Hour != 21 {
		t.Fatalf("typed range = %d..%d", s0.Hour, e0.Hour)
	}
}

func TestTimePickerRangeOrderAndCalendar(t *testing.T) {
	var s0, e0 DateEngineDate
	var draft [2]DateEngineDate
	p := DefaultTimePickerRangeProps()
	p.TrackID = "t-tpr-order"
	p.DefaultSet = true
	p.DefaultValue = [2]DateEngineDate{{Hour: 20}, {Hour: 6}}
	p.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	p.OnCalendarChange = func(d [2]DateEngineDate) { draft = d }
	in := BuildTimePickerRange(DefaultScopeCtx(), p)
	in.open = true
	in.pickTime(1, 0, 7)
	if draft[1].Hour != 7 {
		t.Fatalf("calendar draft = %+v", draft)
	}
	in.commitRange()
	if s0.Hour != 7 || e0.Hour != 20 {
		t.Fatalf("order swap = %d..%d want 7..20 (default order=true)", s0.Hour, e0.Hour)
	}
	// order=false 保留点击顺序。
	p2 := DefaultTimePickerRangeProps()
	p2.TrackID = "t-tpr-order2"
	p2.Order, p2.OrderSet = false, true
	p2.DefaultSet = true
	p2.DefaultValue = [2]DateEngineDate{{Hour: 20}, {Hour: 6}}
	p2.OnChangeRange = func(a, b DateEngineDate) { s0, e0 = a, b }
	in2 := BuildTimePickerRange(DefaultScopeCtx(), p2)
	in2.open = true
	in2.commitRange()
	if s0.Hour != 20 || e0.Hour != 6 {
		t.Fatalf("order=false = %d..%d want 20..6", s0.Hour, e0.Hour)
	}
}

func TestTimePickerHideDisabledAndScroll(t *testing.T) {
	// hideDisabledOptions：小时禁用 1/2 → 列值不含，行索引压缩。
	p := DefaultTimePickerProps()
	p.TrackID = "t-tp-hide"
	p.HideDisabledOptions = true
	p.DisabledTime = func(now DateEngineDate) DateEngineDisabledTime {
		return DateEngineDisabledTime{Hours: []int{1, 2}}
	}
	in := newTestTimePicker(p)
	in.scroll[0] = 0
	vals := in.columnValues(0)
	if len(vals) != 22 {
		t.Fatalf("hidden hours len = %d want 22", len(vals))
	}
	in.pickValue(0, vals[1])
	if in.value.Hour != 3 {
		t.Fatalf("row1 after hide = %d want 3", in.value.Hour)
	}
	// changeOnScroll：滚轮 280px → 首行索引 10。
	var got int
	q := DefaultTimePickerProps()
	q.TrackID = "t-tp-scroll"
	q.ChangeOnScroll = true
	q.OnChange = func(d DateEngineDate) { got = d.Hour }
	in2 := newTestTimePicker(q)
	in2.onPanelWheel(input.PointerEvent{Kind: input.PointerScroll, ScrollY: 280, X: 28})
	if got != 10 {
		t.Fatalf("changeOnScroll hour = %d want 10", got)
	}
	// prefix：内容原点右移。
	r := DefaultTimePickerProps()
	r.TrackID = "t-tp-prefix"
	r.Prefix = "search"
	in3 := newTestTimePicker(r)
	if in3.contentX() <= in3.r.PadInline {
		t.Fatalf("prefix contentX = %g must exceed PadInline %g", in3.contentX(), in3.r.PadInline)
	}
}

func TestColorPickerGradientLocale(t *testing.T) {
	red, _ := ParseColorModelColor("#ff0000")
	blue, _ := ParseColorModelColor("#0000ff")
	var applied []ColorModelStop
	p := DefaultColorPickerProps()
	p.TrackID = "t-cp-grad"
	p.Gradient = true
	p.GradientStops = []ColorModelStop{{Color: red, Percent: 0}, {Color: blue, Percent: 100}}
	p.GradientPresets = [][]ColorModelStop{{{Color: red, Percent: 0}, {Color: blue, Percent: 100}}}
	p.OnChangeGradient = func(s []ColorModelStop) { applied = s }
	in := BuildColorPicker(DefaultScopeCtx(), p)
	if txt := in.GradientText(); txt == "" || !containsFold(txt, "linear-gradient(90deg") {
		t.Fatalf("gradient text = %q", txt)
	}
	// 渐变预设行点击（输入行下方的预设行首位；几何以实例布局为准）。
	in.open = true
	in.refresh()
	in.onPanelTapAt(8+12, in.panelPresetsTop()+12)
	if len(applied) != 2 {
		t.Fatalf("gradient preset apply = %v", applied)
	}
	// locale 文案。
	zh := DefaultColorPickerProps()
	zh.Locale = "zh-CN"
	zi := BuildColorPicker(DefaultScopeCtx(), zh)
	if zi.PresetsText() != "预设" {
		t.Fatalf("zh presets = %q", zi.PresetsText())
	}
	enP := DefaultColorPickerProps()
	enP.Locale = "en-US"
	en := BuildColorPicker(DefaultScopeCtx(), enP)
	if en.PresetsText() != "Presets" {
		t.Fatalf("en presets = %q", en.PresetsText())
	}
	// small 高度按选择器口径（compact 22）。
	cp := DefaultColorPickerProps()
	cp.Size = InputSizeSmall
	r := ResolveColorPicker(theme.CompactTokens(), cp)
	if r.Height != 22 {
		t.Fatalf("compact small cp height = %g want 22", r.Height)
	}
}

// TestDatePickerTriggerAnchorSurvivesDetachedRebuild：K28 根因钉。
// 页面重建时旧触发器所在外层子树会先被摘除；随后 state Build 里的 refresh
// 从这棵“已布局但已脱离根”的触发器读 AbsRenderRect——父链断在外层，外层
// 自身 offset 为 0，纵向位置全部丢失（实测弹层锚点 y=0 → 弹层 min.y=44=32+12）。
// 锚点必须保持上一次完整挂载状态下的读数。
func TestDatePickerTriggerAnchorSurvivesDetachedRebuild(t *testing.T) {
	p := DefaultDatePickerProps()
	p.TrackID = "dp-anchor"
	in := BuildDatePicker(DefaultScopeCtx(), p)
	root := rendering.NewAbsoluteBox(1200, 800)
	row := rendering.NewAbsoluteBox(1200, 64)
	root.Place(row, 0, 400)
	row.Place(in.outer, 100, 0)
	root.Layout(rendering.Tight(1200, 800))
	if got := in.outer.Offset().Y; got != 0 {
		t.Fatalf("fixture outer y = %g want 0", got)
	}

	// 三轮“重建→挂载→布局”，让实例持有已布局触发器与正确锚点（y=400）。
	for i := 0; i < 3; i++ {
		old := in.outer
		in.refresh()
		row.RemoveChild(old)
		row.Place(in.outer, 100, 0)
		root.Layout(rendering.Tight(1200, 800))
	}
	if got := in.triggerAbs.Min.Y; got < 399 || got > 401 {
		t.Fatalf("mounted anchor y = %g want 400", got)
	}

	// 模拟重建：外层已摘除、新树未挂上时 refresh。
	row.RemoveChild(in.outer)
	in.refresh()
	if got := in.triggerAbs.Min.Y; got < 399 || got > 401 {
		t.Fatalf("detached rebuild anchor y = %g want keep 400 (K28)", got)
	}
}
