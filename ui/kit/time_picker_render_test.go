package kit

import (
	"strings"
	"testing"
)

func newTestTimePicker(p TimePickerProps) *TimePickerInstance {
	return BuildTimePicker(DefaultScopeCtx(), p)
}

func TestTimePickerScrollReachAllHours(t *testing.T) {
	p := DefaultTimePickerProps()
	p.TrackID = "t-scroll"
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Hour: 0}
	in := newTestTimePicker(p)

	// 24 小时列可滚到末行：maxScroll=(24-8)*28=448，row0 → 索引 16。
	col := 0
	in.scroll[col] = in.maxScroll(col)
	if got := in.scroll[col]; got != 448 {
		t.Fatalf("maxScroll = %g want 448", got)
	}
	in.pickValue(col, in.columnValues(col)[int((0+in.scroll[col])/in.r.TimeCellHeight)])
	if in.value.Hour != 16 {
		t.Fatalf("hour = %d want 16 (scrolled reach)", in.value.Hour)
	}
}

func TestTimePickerDisabledTimeGuard(t *testing.T) {
	p := DefaultTimePickerProps()
	p.TrackID = "t-dis"
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Hour: 0, Minute: 0, Second: 0}
	p.DisabledTime = func(now DateEngineDate) DateEngineDisabledTime {
		return DateEngineDisabledTime{Hours: []int{1, 2}}
	}
	in := newTestTimePicker(p)
	in.pickValue(0, 1) // disabled → no change
	if in.value.Hour != 0 {
		t.Fatalf("disabled hour accepted: %d", in.value.Hour)
	}
	in.pickValue(0, 5)
	if in.value.Hour != 5 {
		t.Fatalf("hour = %d want 5", in.value.Hour)
	}
	if !in.unitDisabled(in.disabledUnits(), 0, 2) {
		t.Fatal("hour 2 must render disabled")
	}
}

func TestTimePickerMeridiem(t *testing.T) {
	p := DefaultTimePickerProps()
	p.TrackID = "t-12h"
	p.Use12Hours = true
	p.Format = "h:mm:ss a"
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Hour: 13, Minute: 30, Second: 56}
	in := BuildTimePicker(DefaultScopeCtx().WithLocale("en-US"), p)

	if got := in.PanelColumns(); got != 4 {
		t.Fatalf("columns = %d want 4 (h,m,s,meridiem)", got)
	}
	if got := FormatDateEngineDate(in.value, p.Format, false, in.loc, 0); got != "1:30:56 PM" {
		t.Fatalf("display = %q want 1:30:56 PM", got)
	}
	in.pickValue(3, 0) // AM
	if in.value.Hour != 1 {
		t.Fatalf("AM hour = %d want 1", in.value.Hour)
	}
	in.pickValue(3, 1) // PM
	if in.value.Hour != 13 {
		t.Fatalf("PM hour = %d want 13", in.value.Hour)
	}
	if got := in.columnValues(0); len(got) != 12 || got[0] != 1 || got[11] != 12 {
		t.Fatalf("12h hours = %v", got)
	}
}

func TestTimePickerClear(t *testing.T) {
	cleared := 0
	p := DefaultTimePickerProps()
	p.TrackID = "t-clear"
	p.AllowClear = true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Hour: 9, Minute: 8, Second: 7}
	p.OnClear = func() { cleared++ }
	in := newTestTimePicker(p)
	in.clear()
	if in.hasVal {
		t.Fatal("clear must drop value")
	}
	if cleared != 1 {
		t.Fatalf("OnClear = %d want 1", cleared)
	}
}

func TestTimePickerFormatMeridiem(t *testing.T) {
	en := ResolveDateEngineLocale("en-US")
	zh := ResolveDateEngineLocale("zh-CN")
	d := DateEngineDate{Hour: 13, Minute: 5, Second: 9}
	if got := FormatDateEngineDate(d, "h:mm a", false, en, 0); got != "1:05 PM" {
		t.Fatalf("en = %q", got)
	}
	if got := FormatDateEngineDate(d, "h:mm a", false, zh, 0); !strings.Contains(got, "下午") {
		t.Fatalf("zh = %q want 下午", got)
	}
}
