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

func TestFormatStatisticValue(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveStatistic(seed, StatisticProps{})
	cases := []struct {
		p    StatisticProps
		want string
	}{
		{StatisticProps{Value: 112893}, "112,893"},
		{StatisticProps{Value: 112893, Precision: 2, PrecisionSet: true}, "112,893.00"},
		{StatisticProps{Value: 11.28, Precision: 2, PrecisionSet: true}, "11.28"},
		{StatisticProps{Value: 93, GroupSeparator: ""}, "93"},
		{StatisticProps{Value: "custom"}, "custom"},
		{StatisticProps{Value: 1234.5, Precision: 2, PrecisionSet: true, GroupSeparator: " ", DecimalSeparator: ","}, "1 234,50"},
		{StatisticProps{Value: 112893, Formatter: func(v any) string { return "F" }}, "F"},
	}
	for i, c := range cases {
		cr := ResolveStatistic(seed, c.p)
		if got := FormatStatisticValue(seed, c.p, cr); got != c.want {
			t.Fatalf("case %d: got %q want %q", i, got, c.want)
		}
	}
	_ = r
}

func TestFormatStatisticTimer(t *testing.T) {
	cases := []struct {
		ms     float64
		format string
		want   string
	}{
		{3661000, "HH:mm:ss", "01:01:01"},
		{7325000, "HH:mm:ss", "02:02:05"},
		{65000, "mm:ss", "01:05"},
		{90061000, "D 天 H 时 m 分", "1 天 1 时 1 分"},
		{-5, "HH:mm:ss", "00:00:00"},
		{3661000, "", "01:01:01"},
	}
	for i, c := range cases {
		if got := FormatStatisticTimer(c.ms, c.format); got != c.want {
			t.Fatalf("case %d: got %q want %q", i, got, c.want)
		}
	}
}

func TestResolveStatistic_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveStatistic(seed, StatisticProps{})
	if r.TitleFontSize != seed.FontSize || r.ContentFontSize != seed.FontSizeHeading3 {
		t.Fatalf("fonts = %v/%v", r.TitleFontSize, r.ContentFontSize)
	}
	if r.HeaderPadBottom != seed.MarginXXS || r.PrefixMarginEnd != seed.MarginXXS {
		t.Fatalf("margins = %v/%v", r.HeaderPadBottom, r.PrefixMarginEnd)
	}
	if r.ValueColor != seed.ColorTextHeading || r.TitleColor != seed.ColorTextDescription {
		t.Fatalf("colors mismatch")
	}
	// Styles 覆盖。
	vc := theme.Hex("#1890ff")
	r = ResolveStatistic(seed, StatisticProps{Styles: StatisticStyles{ValueColor: &vc}})
	if r.ValueColor != vc {
		t.Fatalf("value color override broken")
	}
}

func TestStatisticRTLInlineEnd(t *testing.T) {
	if p := statisticAffixPad(false, true, 4); p.Right != 4 || p.Left != 0 {
		t.Fatalf("ltr prefix pad = %+v", p)
	}
	if p := statisticAffixPad(true, true, 4); p.Left != 4 || p.Right != 0 {
		t.Fatalf("rtl prefix pad = %+v", p)
	}
	if p := statisticAffixPad(false, false, 4); p.Left != 4 || p.Right != 0 {
		t.Fatalf("ltr suffix pad = %+v", p)
	}
	if p := statisticAffixPad(true, false, 4); p.Right != 4 || p.Left != 0 {
		t.Fatalf("rtl suffix pad = %+v", p)
	}
}
