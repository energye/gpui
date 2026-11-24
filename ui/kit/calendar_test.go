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

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func newCalState(p CalendarProps) *calendarState {
	s := &calendarState{props: p}
	s.ensure()
	return s
}

// TestCalendarDefaultSelect pins default value + panel + zero counters.
func TestCalendarDefaultSelect(t *testing.T) {
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	s := newCalState(p)
	c := &CalendarController{state: s}
	if c.SelectedDay() != 20191104 {
		t.Fatalf("selected day = %d, want 20191104", c.SelectedDay())
	}
	if c.Mode() != CalendarModeMonth || c.PanelYear() != 2019 || c.PanelMonth() != 11 {
		t.Fatalf("mode/panel = %v %d-%d", c.Mode(), c.PanelYear(), c.PanelMonth())
	}
	if c.SelectCount() != 0 || c.ChangeCount() != 0 {
		t.Fatalf("counts = %d/%d", c.SelectCount(), c.ChangeCount())
	}
}

// TestCalendarSelectSameMonth pins same-month selection + callbacks.
func TestCalendarSelectSameMonth(t *testing.T) {
	var sel, chg, pch int
	var src string
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	p.OnSelect = func(d DateEngineDate, info CalendarSelectInfo) { sel++; src = info.Source }
	p.OnChange = func(d DateEngineDate) { chg++ }
	p.OnPanelChange = func(d DateEngineDate, m CalendarMode) { pch++ }
	s := newCalState(p)
	s.selectDateWithSource(DateEngineDate{Year: 2019, Month: 11, Day: 15}, "date")
	c := &CalendarController{state: s}
	if c.SelectedDay() != 20191115 {
		t.Fatalf("selected = %d", c.SelectedDay())
	}
	if sel != 1 || chg != 1 || pch != 0 || src != "date" {
		t.Fatalf("cb = sel%d chg%d pch%d src%q", sel, chg, pch, src)
	}
}

// TestCalendarSelectCrossMonth pins panel follow on cross-month selection.
func TestCalendarSelectCrossMonth(t *testing.T) {
	var pch int
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	p.OnPanelChange = func(d DateEngineDate, m CalendarMode) { pch++ }
	s := newCalState(p)
	s.selectDateWithSource(DateEngineDate{Year: 2019, Month: 12, Day: 20}, "date")
	c := &CalendarController{state: s}
	if c.PanelMonth() != 12 || pch != 1 {
		t.Fatalf("panel=%d pch=%d", c.PanelMonth(), pch)
	}
}

// TestCalendarDisabledSkips pins disabledDate/validRange no-op（CAL-S3）.
func TestCalendarDisabledSkips(t *testing.T) {
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	p.DisabledDate = func(d DateEngineDate) bool { return d.Day == 15 }
	p.ValidRange = [2]DateEngineDate{{Year: 2019, Month: 11, Day: 1}, {Year: 2019, Month: 11, Day: 30}}
	p.ValidRangeSet = true
	s := newCalState(p)
	s.selectDateWithSource(DateEngineDate{Year: 2019, Month: 11, Day: 15}, "date") // disabled by callback
	s.selectDateWithSource(DateEngineDate{Year: 2019, Month: 12, Day: 2}, "date")  // out of range
	c := &CalendarController{state: s}
	if c.SelectedDay() != 20191104 || c.SelectCount() != 0 {
		t.Fatalf("should skip; selday=%d selcount=%d", c.SelectedDay(), c.SelectCount())
	}
}

// TestCalendarMonthCell pins year→month selection（CAL-S2）.
func TestCalendarMonthCell(t *testing.T) {
	var src string
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	p.Mode = CalendarModeYear
	p.ModeSet = true
	p.OnSelect = func(d DateEngineDate, info CalendarSelectInfo) { src = info.Source }
	s := newCalState(p)
	if s.mode != CalendarModeYear {
		t.Fatalf("initial mode = %v", s.mode)
	}
	s.selectMonthCell(DateEngineDate{Year: 2019, Month: 6, Day: 1})
	c := &CalendarController{state: s}
	if c.Mode() != CalendarModeMonth {
		t.Fatalf("mode after month pick = %v", c.Mode())
	}
	if c.SelectedDay() != 20190604 {
		t.Fatalf("selected = %d, want 20190604", c.SelectedDay())
	}
	if c.PanelMonth() != 6 || src != "month" {
		t.Fatalf("panel=%d src=%q", c.PanelMonth(), src)
	}
}

// TestCalendarChangeYear pins header year change preserving day/month（CAL-S6）.
func TestCalendarChangeYear(t *testing.T) {
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	s := newCalState(p)
	s.changeYear(2020)
	c := &CalendarController{state: s}
	if c.SelectedDay() != 20201104 {
		t.Fatalf("selected = %d, want 20201104", c.SelectedDay())
	}
	if c.PanelYear() != 2020 {
		t.Fatalf("panel year = %d", c.PanelYear())
	}
}

// BenchmarkCalendarLayout measures one calendar's pure layout cost
// (geometry resolve + 6×7 matrix + cell decoration) without GPU.
func BenchmarkCalendarLayout(b *testing.B) {
	seed := theme.DefaultTokens()
	p := DefaultCalendarProps()
	p.DefaultValue = DateEngineDate{Year: 2019, Month: 11, Day: 4}
	p.DefaultSet = true
	p.CellRender = func(d DateEngineDate, info CalendarCellInfo) Widget { return nil }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := ResolveCalendar(seed, p)
		ws := CalendarWeekStart(p)
		m := MonthDateEngineMatrix(DefaultDateEngineGenerateConfig(), 2019, 11, ws)
		n := 0
		for ri := 0; ri < 6; ri++ {
			for ci := 0; ci < 7; ci++ {
				if m[ri][ci].Month == 11 {
					n++
				}
			}
		}
		_ = r.Width + float64(n)
	}
}