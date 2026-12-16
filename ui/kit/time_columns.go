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

import "slices"

// time_columns.go — 时间列共享模型（时/分/秒/上下午的取值、选中行、文案、
// 禁用与落值）。TimePicker 与 DatePicker showTime 共用这一份，避免第二份
// 列语义实现。

type timeColumnsModel struct {
	use12   bool
	seconds bool
	hStep   int
	mStep   int
	sStep   int
	loc     DateEngineLocaleText
}

func newTimeColumnsModel(seconds, use12 bool, hStep, mStep, sStep int, loc DateEngineLocaleText) timeColumnsModel {
	return timeColumnsModel{
		use12: use12, seconds: seconds,
		hStep: TimePickerStep(hStep), mStep: TimePickerStep(mStep), sStep: TimePickerStep(sStep),
		loc: loc,
	}
}

func (m timeColumnsModel) count() int {
	n := 2
	if m.seconds {
		n++
	}
	if m.use12 {
		n++
	}
	return n
}

func (m timeColumnsModel) meridianCol() int {
	if m.use12 {
		return m.count() - 1
	}
	return -1
}

func (m timeColumnsModel) values(col int) []int {
	switch {
	case col == m.meridianCol():
		return []int{0, 1} // 0=AM, 1=PM
	case col == 0:
		step := m.hStep
		n, base := 24, 0
		if m.use12 {
			n, base = 12, 1
		}
		var out []int
		for v := base; v < base+n; v += step {
			out = append(out, v)
		}
		return out
	case col == 1:
		var out []int
		for v := 0; v < 60; v += m.mStep {
			out = append(out, v)
		}
		return out
	default:
		var out []int
		for v := 0; v < 60; v += m.sStep {
			out = append(out, v)
		}
		return out
	}
}

// indexOf returns the row index of the current value in one column.
func (m timeColumnsModel) indexOf(col int, d DateEngineDate) int { return m.indexIn(m.values(col), col, d) }

// indexIn resolves the row index within an explicit value list (hideDisabledOptions).
func (m timeColumnsModel) indexIn(vals []int, col int, d DateEngineDate) int {
	if len(vals) == 0 {
		return 0
	}
	var want int
	switch {
	case col == m.meridianCol():
		if d.Hour >= 12 {
			want = 1
		}
	case col == 0:
		want = d.Hour
		if m.use12 {
			want = d.Hour % 12
			if want == 0 {
				want = 12
			}
		}
	case col == 1:
		want = d.Minute
	default:
		want = d.Second
	}
	best, bestD := 0, -1
	for i, v := range vals {
		dd := v - want
		if dd < 0 {
			dd = -dd
		}
		if bestD < 0 || dd < bestD {
			best, bestD = i, dd
		}
	}
	return best
}

func (m timeColumnsModel) label(col, v int) string {
	if col == m.meridianCol() {
		if v == 0 {
			return m.loc.MeridiemAM
		}
		return m.loc.MeridiemPM
	}
	return pad2(v)
}

func (m timeColumnsModel) disabled(dis DateEngineDisabledTime, col, v int, cur DateEngineDate) bool {
	if col == m.meridianCol() {
		return false
	}
	switch col {
	case 0:
		h := v
		if m.use12 {
			h = v % 12
			if cur.Hour >= 12 {
				h += 12
			}
		}
		return slices.Contains(dis.Hours, h)
	case 1:
		return slices.Contains(dis.Minutes, v)
	default:
		if m.seconds {
			return slices.Contains(dis.Seconds, v)
		}
		return slices.Contains(dis.Minutes, v)
	}
}

// apply writes one column value into cur (meridian keeps the 12h base).
func (m timeColumnsModel) apply(col, v int, cur DateEngineDate) DateEngineDate {
	switch {
	case col == m.meridianCol():
		base := cur.Hour % 12
		if v == 1 {
			cur.Hour = base + 12
		} else {
			cur.Hour = base
		}
	case col == 0:
		if m.use12 {
			if cur.Hour < 12 {
				cur.Hour = v % 12
			} else {
				cur.Hour = v%12 + 12
			}
			if v == 12 {
				cur.Hour -= 12
			}
		} else {
			cur.Hour = v
		}
	case col == 1:
		cur.Minute = v
	default:
		cur.Second = v
	}
	return cur
}
