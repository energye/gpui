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
	"fmt"
	"strings"

	"github.com/energye/gpui/ui/theme"
)

// ResolvedStatistic is the theme-resolved Statistic face（官方
// statistic/style/index.ts）.
type ResolvedStatistic struct {
	TitleFontSize     float64 // titleFontSize = fontSize
	ContentFontSize   float64 // contentFontSize = fontSizeHeading3
	TitleColor        theme.Color
	ValueColor        theme.Color // content color = colorTextHeading
	HeaderPadBottom   float64     // marginXXS=2
	PrefixMarginEnd   float64     // marginXXS=2
	SuffixMarginStart float64     // marginXXS=2
	GroupSeparator    string
	DecimalSeparator  string
}

// ResolveStatistic merges props > theme seed.
func ResolveStatistic(seed theme.Tokens, p StatisticProps) ResolvedStatistic {
	r := ResolvedStatistic{
		TitleFontSize:     seed.FontSize,
		ContentFontSize:   seed.FontSizeHeading3,
		TitleColor:        seed.ColorTextDescription,
		ValueColor:        seed.ColorTextHeading,
		HeaderPadBottom:   seed.MarginXXS,
		PrefixMarginEnd:   seed.MarginXXS,
		SuffixMarginStart: seed.MarginXXS,
		GroupSeparator:    ",",
		DecimalSeparator:  ".",
	}
	if p.GroupSeparator != "" {
		r.GroupSeparator = p.GroupSeparator
	}
	if p.DecimalSeparator != "" {
		r.DecimalSeparator = p.DecimalSeparator
	}
	if p.Styles.ValueColor != nil {
		r.ValueColor = *p.Styles.ValueColor
	}
	if p.Styles.TitleColor != nil {
		r.TitleColor = *p.Styles.TitleColor
	}
	r.TitleFontSize = theme.ComponentTokenNumber(seed, "Statistic", "titleFontSize", r.TitleFontSize)
	r.ContentFontSize = theme.ComponentTokenNumber(seed, "Statistic", "contentFontSize", r.ContentFontSize)
	return r
}

// FormatStatisticValue renders the value face（官方 formatter 优先；number
// 走千分位分组+precision 补齐；string 原样直出）.
func FormatStatisticValue(seed theme.Tokens, p StatisticProps, r ResolvedStatistic) string {
	if p.Formatter != nil {
		return p.Formatter(p.Value)
	}
	if s, ok := p.Value.(string); ok {
		return s
	}
	num, ok := toFloat(p.Value)
	if !ok {
		return ""
	}
	precision := 0
	if p.PrecisionSet && p.Precision > 0 {
		precision = p.Precision
	}
	s := fmt.Sprintf("%.*f", precision, num)
	intPart, decPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, decPart = s[:i], s[i+1:]
	}
	intPart = groupDigits(intPart, r.GroupSeparator)
	if decPart != "" {
		return intPart + r.DecimalSeparator + decPart
	}
	return intPart
}

// FormatStatisticTimer renders the timer display（剩余/已过 ms → format
// tokens；HH/mm/ss 复用日期引擎 token 语义）.
func FormatStatisticTimer(ms float64, format string) string {
	if format == "" {
		format = "HH:mm:ss"
	}
	if ms < 0 {
		ms = 0
	}
	totalSec := int(ms / 1000)
	d := totalSec / 86400
	h := (totalSec % 86400) / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	var b strings.Builder
	i := 0
	for i < len(format) {
		switch {
		case strings.HasPrefix(format[i:], "HH"):
			fmt.Fprintf(&b, "%02d", h)
			i += 2
		case strings.HasPrefix(format[i:], "mm"):
			fmt.Fprintf(&b, "%02d", m)
			i += 2
		case strings.HasPrefix(format[i:], "ss"):
			fmt.Fprintf(&b, "%02d", s)
			i += 2
		case strings.HasPrefix(format[i:], "D"):
			fmt.Fprintf(&b, "%d", d)
			i++
		case strings.HasPrefix(format[i:], "H"):
			fmt.Fprintf(&b, "%d", h)
			i++
		case strings.HasPrefix(format[i:], "m"):
			fmt.Fprintf(&b, "%d", m)
			i++
		case strings.HasPrefix(format[i:], "s"):
			fmt.Fprintf(&b, "%d", s)
			i++
		default:
			b.WriteByte(format[i])
			i++
		}
	}
	return b.String()
}

// groupDigits inserts the separator every 3 integer digits（千分位）.
func groupDigits(s, sep string) string {
	if sep == "" || len(s) <= 3 {
		return s
	}
	var b strings.Builder
	lead := len(s) % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(s[:lead])
	for i := lead; i < len(s); i += 3 {
		b.WriteString(sep)
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// toFloat coerces any number-kind value.
func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	}
	return 0, false
}
