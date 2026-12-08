//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

import (
	"testing"

	"github.com/energye/gpui/ui/input"
)

func d(y, m, day int) DateEngineDate { return DateEngineDate{Year: y, Month: m, Day: day} }

func TestCalendarKeyNavigateMonth(t *testing.T) {
	base := d(2019, 11, 15)
	next, ok, sel := calendarKeyNavigate(CalendarModeMonth, base, input.KeyArrowRight)
	if !ok || sel || !next.SameDay(d(2019, 11, 16)) {
		t.Fatalf("right = %v/%v/%v", next, ok, sel)
	}
	next, ok, _ = calendarKeyNavigate(CalendarModeMonth, base, input.KeyArrowUp)
	if !ok || !next.SameDay(d(2019, 11, 8)) {
		t.Fatalf("up = %v/%v", next, ok)
	}
	next, ok, _ = calendarKeyNavigate(CalendarModeMonth, base, input.KeyPageDown)
	if !ok || !next.SameDay(d(2019, 12, 15)) {
		t.Fatalf("page down = %v/%v", next, ok)
	}
	next, ok, sel = calendarKeyNavigate(CalendarModeMonth, base, input.KeyEnter)
	if !ok || !sel || !next.SameDay(base) {
		t.Fatalf("enter = %v/%v/%v", next, ok, sel)
	}
}

func TestCalendarKeyNavigateCrossMonth(t *testing.T) {
	next, ok, _ := calendarKeyNavigate(CalendarModeMonth, d(2019, 11, 5), input.KeyArrowUp)
	if !ok || !next.SameDay(d(2019, 10, 29)) {
		t.Fatalf("cross up = %v/%v", next, ok)
	}
	// 31 → 30 clamp.
	next, ok, _ = calendarKeyNavigate(CalendarModeMonth, d(2019, 12, 31), input.KeyPageDown)
	if !ok || !next.SameDay(d(2020, 1, 31)) {
		t.Fatalf("year cross = %v/%v", next, ok)
	}
}

func TestCalendarKeyNavigateYearPanel(t *testing.T) {
	base := d(2019, 11, 15)
	next, ok, _ := calendarKeyNavigate(CalendarModeYear, base, input.KeyArrowLeft)
	if !ok || !next.SameDay(d(2019, 10, 1)) {
		t.Fatalf("year left = %v/%v", next, ok)
	}
	next, ok, _ = calendarKeyNavigate(CalendarModeYear, base, input.KeyArrowDown)
	if !ok || !next.SameDay(d(2020, 2, 1)) {
		t.Fatalf("year down = %v/%v", next, ok)
	}
	next, ok, _ = calendarKeyNavigate(CalendarModeYear, base, input.KeyPageUp)
	if !ok || !next.SameDay(d(2018, 11, 1)) {
		t.Fatalf("year pageup = %v/%v", next, ok)
	}
}
