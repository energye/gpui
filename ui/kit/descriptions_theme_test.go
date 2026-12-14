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

func TestSplitDescriptionsRows(t *testing.T) {
	items := make([]DescriptionsItem, 5)
	for i := range items {
		items[i] = DescriptionsItem{Label: "l", Content: "c"}
	}
	rows := splitDescriptionsRows(items, 3, nil)
	if len(rows) != 2 || len(rows[0]) != 3 || len(rows[1]) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	// span 3 独占一行。
	items2 := []DescriptionsItem{
		{Label: "a", Content: "1"},
		{Label: "b", Content: "2", Span: 3},
		{Label: "c", Content: "3"},
	}
	rows2 := splitDescriptionsRows(items2, 3, nil)
	// 官方 useRow：span 溢出时该项并入当前行并 clamp 到剩余列 → [a,b(clamp2)] / [c]。
	if len(rows2) != 2 || len(rows2[0]) != 2 || len(rows2[1]) != 1 {
		t.Fatalf("span rows = %v", rows2)
	}
	if spans := descriptionsRowSpans(rows2[0], items2, 3, nil); spans[1] != 2 {
		t.Fatalf("overflow span clamp = %v, want 2", spans)
	}
	// span 2 + span 1 装满一行。
	items3 := []DescriptionsItem{
		{Label: "a", Content: "1", Span: 2},
		{Label: "b", Content: "2"},
		{Label: "c", Content: "3"},
	}
	rows3 := splitDescriptionsRows(items3, 3, nil)
	if len(rows3) != 2 || len(rows3[0]) != 2 {
		t.Fatalf("mixed rows = %v", rows3)
	}
}

func TestDescriptionsSpanFilledAndScreen(t *testing.T) {
	items := []DescriptionsItem{
		{Label: "a", Content: "1"},
		{Label: "b", Content: "2", SpanFilled: true},
		{Label: "c", Content: "3", SpanMap: map[string]int{"xs": 1, "lg": 2}},
		{Label: "d", Content: "4"},
	}
	rows := splitDescriptionsRows(items, 3, nil)
	if len(rows) != 2 || len(rows[0]) != 2 || len(rows[1]) != 2 {
		t.Fatalf("filled rows = %v", rows)
	}
	spans := descriptionsRowSpans(rows[0], items, 3, nil)
	if spans[0] != 1 || spans[1] != 2 {
		t.Fatalf("filled spans = %v, want 1/2", spans)
	}
	// responsive span: lg screens pick 2.
	wide := ScreensOf(1100)
	spans = descriptionsRowSpans(rows[1], items, 3, wide)
	if spans[0] != 2 || spans[1] != 1 {
		t.Fatalf("screen spans = %v, want 2/1", spans)
	}
	narrow := descriptionsRowSpans(rows[1], items, 3, ScreensOf(500))
	if narrow[0] != 1 || narrow[1] != 2 {
		t.Fatalf("narrow spans = %v, want 1/2", narrow)
	}
}

func TestResolveDescriptions_Tokens(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveDescriptions(seed, DescriptionsProps{})
	if r.LabelBg != seed.ColorFillAlter || r.LabelColor != seed.ColorTextTertiary {
		t.Fatalf("label face mismatch")
	}
	if r.TitleFontSize != seed.FontSizeLG {
		t.Fatalf("titleFontSize = %v", r.TitleFontSize)
	}
	// titleMarginBottom = fontSizeSM×lineHeightSM；itemPadding = padding。
	if r.TitleMarginBottom != seed.FontSizeSM*seed.LineHeightSM {
		t.Fatalf("titleMarginBottom = %v", r.TitleMarginBottom)
	}
	if r.ItemPaddingBottom != seed.Padding || r.ItemPaddingEnd != seed.Padding {
		t.Fatalf("itemPadding = %v/%v", r.ItemPaddingBottom, r.ItemPaddingEnd)
	}
	// colon 默认开；bordered 恒关。
	if !r.Colon {
		t.Fatalf("colon default off")
	}
	rb := ResolveDescriptions(seed, DescriptionsProps{Bordered: true})
	if rb.Colon {
		t.Fatalf("bordered colon must be off")
	}
	// ColonSet=false 显式关。
	rc := ResolveDescriptions(seed, DescriptionsProps{ColonSet: true})
	if rc.Colon {
		t.Fatalf("colon=false override broken")
	}
	// size 阶梯：medium paddingSM / small paddingXS。
	rm := ResolveDescriptions(seed, DescriptionsProps{Size: DescriptionsSizeMedium})
	if rm.ItemPaddingBottom != seed.PaddingSM {
		t.Fatalf("medium pad = %v", rm.ItemPaddingBottom)
	}
	rs := ResolveDescriptions(seed, DescriptionsProps{Size: DescriptionsSizeSmall})
	if rs.ItemPaddingBottom != seed.PaddingXS || rs.CellPadH != seed.Padding {
		t.Fatalf("small pad = %v/%v", rs.ItemPaddingBottom, rs.CellPadH)
	}
	// vertical。
	rv := ResolveDescriptions(seed, DescriptionsProps{Layout: DescriptionsLayoutVertical})
	if !rv.Vertical {
		t.Fatalf("vertical broken")
	}
	// Styles 覆盖。
	bg := theme.Hex("#f9f0ff")
	rst := ResolveDescriptions(seed, DescriptionsProps{Styles: DescriptionsStyles{LabelBg: &bg}})
	if rst.LabelBg != bg {
		t.Fatalf("labelBg override broken")
	}
}

func TestDescriptionsRTLInlineEnd(t *testing.T) {
	seed := theme.DefaultTokens()
	r := ResolveDescriptions(seed, DescriptionsProps{})
	ltr := descriptionsCell(Text("c"), false, false, r, false).(paddingWidget)
	if ltr.insets.Right != r.ItemPaddingEnd || ltr.insets.Left != 0 {
		t.Fatalf("ltr pad = %+v", ltr.insets)
	}
	rtl := descriptionsCell(Text("c"), false, false, r, true).(paddingWidget)
	if rtl.insets.Left != r.ItemPaddingEnd || rtl.insets.Right != 0 {
		t.Fatalf("rtl pad = %+v", rtl.insets)
	}
	rb := ResolveDescriptions(seed, DescriptionsProps{Bordered: true})
	rtlCell := descriptionsCell(Text("c"), true, false, rb, true).(decoratedBoxWidget)
	if !rtlCell.spec.NoSides[1] || rtlCell.spec.NoSides[3] {
		t.Fatalf("rtl border sides = %v", rtlCell.spec.NoSides)
	}
	ltrCell := descriptionsCell(Text("c"), true, false, rb, false).(decoratedBoxWidget)
	if ltrCell.spec.NoSides[1] || !ltrCell.spec.NoSides[3] {
		t.Fatalf("ltr border sides = %v", ltrCell.spec.NoSides)
	}
}
