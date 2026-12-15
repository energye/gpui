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
	// 官方 12hours demo 第二例用大写 A 令牌（dayjs A=AM/PM）。
	if got := FormatDateEngineDate(d, "h:mm A", false, en, 0); got != "1:05 PM" {
		t.Fatalf("A token = %q want 1:05 PM", got)
	}
	if parsed, ok := ParseDateEngineDate("1:05 PM", []string{"h:mm A"}, false, en); !ok || parsed.Hour != 13 || parsed.Minute != 5 {
		t.Fatalf("A parse = %+v ok=%v", parsed, ok)
	}
}

// TestTimePickerUse12HoursDefaultFormat：官方 use12Hours=true 时 format 默认
// h:mm:ss a（TP-08）；显示与键入都必须走 12 小时制。
func TestTimePickerUse12HoursDefaultFormat(t *testing.T) {
	p := DefaultTimePickerProps()
	p.TrackID = "t-12h-default"
	p.Use12Hours = true
	p.DefaultSet = true
	p.DefaultValue = DateEngineDate{Hour: 15, Minute: 30, Second: 56}
	in := BuildTimePicker(DefaultScopeCtx().WithLocale("en-US"), p)
	if got := in.DisplayFormat(); got != "h:mm:ss a" {
		t.Fatalf("default format = %q want h:mm:ss a", got)
	}
	if got := in.displayValue(); got != "3:30:56 PM" {
		t.Fatalf("display = %q want 3:30:56 PM", got)
	}
	if !in.parseCommit("3:30:56 PM") {
		t.Fatal("typed 12h time must commit")
	}
	if in.value.Hour != 15 || in.value.Minute != 30 {
		t.Fatalf("typed value = %+v want 15:30", in.value)
	}
}

// TestTimePickerRangeUse12HoursDefaultFormat：区间选择同源默认格式与键入。
func TestTimePickerRangeUse12HoursDefaultFormat(t *testing.T) {
	p := DefaultTimePickerRangeProps()
	p.TrackID = "t-tpr-12h"
	p.Use12Hours = true
	p.DefaultSet = true
	p.DefaultValue = [2]DateEngineDate{{Hour: 9}, {Hour: 21}}
	in := BuildTimePickerRange(DefaultScopeCtx().WithLocale("en-US"), p)
	if got := in.displayFormat(); got != "h:mm:ss a" {
		t.Fatalf("range default format = %q want h:mm:ss a", got)
	}
	if got := in.displaySide(1); got != "9:00:00 PM" {
		t.Fatalf("range display = %q want 9:00:00 PM", got)
	}
	if !in.parseSide(0, "9:15:00 AM") {
		t.Fatal("typed 12h range start must parse")
	}
	if h := in.value[0].Hour; h != 9 {
		t.Fatalf("range start hour = %d want 9", h)
	}
}
