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
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/theme"
)

// DateEngineLocaleText carries picker copy (antd locale/example.json).
type DateEngineLocaleText struct {
	Locale          string
	Placeholder     string
	RangePlace      [2]string
	Today           string
	Now             string
	Ok              string
	Clear           string
	MonthBeforeYear bool
	ShortWeekDays   [7]string
	ShortMonths     [12]string
	FullMonths      [12]string
	// TimePlaceholder 时间选择器占位；MeridiemAM/PM 12 小时制上下午文案。
	TimePlaceholder string
	MeridiemAM      string
	MeridiemPM      string
}

// ResolveDateEngineLocale pulls picker copy from the unified locale packs
// (DatePicker.lang / TimePicker.lang). Unknown tags fall back to the zh-CN
// table via LocaleText; week/month name arrays stay on the builtin fallback
// when a pack does not spell them (antd defers those to dayjs locales).
func ResolveDateEngineLocale(locale string) DateEngineLocaleText {
	lang := normalizeLocale(locale)
	loc := DateEngineLocaleText{
		Locale:          strings.ReplaceAll(lang, "-", "_"),
		Placeholder:     LocaleText(lang, "DatePicker.lang.placeholder"),
		RangePlace:      [2]string{LocaleText(lang, "DatePicker.lang.rangePlaceholder.0"), LocaleText(lang, "DatePicker.lang.rangePlaceholder.1")},
		Today:           LocaleText(lang, "DatePicker.lang.today"),
		Now:             LocaleText(lang, "DatePicker.lang.now"),
		Ok:              LocaleText(lang, "DatePicker.lang.ok"),
		Clear:           LocaleText(lang, "DatePicker.lang.clear"),
		MonthBeforeYear: LocaleText(lang, "DatePicker.lang.monthBeforeYear") == "true",
		ShortWeekDays:   [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		ShortMonths:     [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		FullMonths:      [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		TimePlaceholder: LocaleText(lang, "TimePicker.placeholder"),
		MeridiemAM:      "AM",
		MeridiemPM:      "PM",
	}
	if lang == "zh-CN" {
		loc.ShortWeekDays = [7]string{"日", "一", "二", "三", "四", "五", "六"}
		loc.ShortMonths = [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
		loc.FullMonths = loc.ShortMonths
		loc.MeridiemAM = "上午"
		loc.MeridiemPM = "下午"
	}
	loc.loadCalendarNames(lang)
	return loc
}

// loadCalendarNames overlays the week/month arrays packs that spell them
// themselves (e.g. ja_JP); zh uses stroke-order day names and localized month
// numerals, which antd also supplies through dayjs rather than its locale file.
func (l *DateEngineLocaleText) loadCalendarNames(lang string) {
	read := func(prefix string, i int) (string, bool) {
		return localeRawText(lang, prefix+"."+strconv.Itoa(i))
	}
	var days [7]string
	okDays := false
	for _, prefix := range []string{"DatePicker.lang.shortWeekDays", "Calendar.lang.shortWeekDays"} {
		ok := true
		for i := 0; i < 7; i++ {
			v, has := read(prefix, i)
			if !has {
				ok = false
				break
			}
			days[i] = v
		}
		if ok {
			okDays = true
			break
		}
	}
	if okDays {
		l.ShortWeekDays = days
	}
	var months [12]string
	okMonths := false
	for _, prefix := range []string{"DatePicker.lang.shortMonths", "Calendar.lang.shortMonths"} {
		ok := true
		for i := 0; i < 12; i++ {
			v, has := read(prefix, i)
			if !has {
				ok = false
				break
			}
			months[i] = v
		}
		if ok {
			okMonths = true
			break
		}
	}
	if okMonths {
		l.ShortMonths = months
		l.FullMonths = months
	}
}

// WeekHeader rotates short weekdays by weekStart.
func (l DateEngineLocaleText) WeekHeader(weekStart int) [7]string {
	var out [7]string
	for i := 0; i < 7; i++ {
		out[i] = l.ShortWeekDays[(weekStart+i)%7]
	}
	return out
}

// ShortMonth returns the month abbreviation (1-based).
func (l DateEngineLocaleText) ShortMonth(m int) string {
	if m < 1 || m > 12 {
		return ""
	}
	return l.ShortMonths[m-1]
}

// FullMonth returns the full month name (1-based).
func (l DateEngineLocaleText) FullMonth(m int) string {
	if m < 1 || m > 12 {
		return ""
	}
	return l.FullMonths[m-1]
}

// MonthByName matches short or full month names case-insensitively.
func (l DateEngineLocaleText) MonthByName(s string) int {
	for i := 0; i < 12; i++ {
		if strings.EqualFold(l.ShortMonths[i], s) || strings.EqualFold(l.FullMonths[i], s) {
			return i + 1
		}
	}
	return 0
}

// PanelTitle renders the header copy for a panel.
func (l DateEngineLocaleText) PanelTitle(mode DateEngineMode, year, month int) string {
	switch mode {
	case DateEngineModeMonth:
		return strconv.Itoa(year)
	case DateEngineModeYear:
		return strconv.Itoa(DecadeStartOf(year)) + "-" + strconv.Itoa(DecadeStartOf(year)+9)
	case DateEngineModeDecade:
		return strconv.Itoa(CenturyStartOf(year)) + "-" + strconv.Itoa(CenturyStartOf(year)+99)
	default:
		m := l.FullMonth(month)
		if l.MonthBeforeYear {
			return m + " " + strconv.Itoa(year)
		}
		return strconv.Itoa(year) + " " + m
	}
}

// DateEngineResolved carries panel chrome from seed.
type DateEngineResolved struct {
	PanelBg  theme.Color
	Text     theme.Color
	Selected theme.Color
	OnSelect theme.Color
	Disabled theme.Color
	InRange  theme.Color
	Focus    scope.FocusRing
}

// ResolveDateEngine resolves panel chrome (props > ctx theme > seed).
func ResolveDateEngine(seed theme.Tokens) DateEngineResolved {
	bg := seed.ColorBgElevated
	if bg.A <= 0 {
		bg = seed.ColorBgContainer
	}
	return DateEngineResolved{
		PanelBg:  bg,
		Text:     seed.ColorText,
		Selected: seed.ColorPrimary,
		OnSelect: theme.Hex("#ffffff"),
		Disabled: seed.ColorTextDisabled,
		InRange:  seed.ColorPrimaryBg,
		Focus:    scope.ResolveFocusRing(seed),
	}
}
