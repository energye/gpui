package kit

import (
	"testing"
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
	inst.shiftMonth(1)
	if y, m := inst.ViewMonth(); y != 2026 || m != 10 {
		t.Fatalf("after next = %d-%d want 2026-10", y, m)
	}
	if inst.view.Day != 1 {
		t.Fatalf("view day = %d want 1 (month start)", inst.view.Day)
	}
	inst.shiftMonth(-2)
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
