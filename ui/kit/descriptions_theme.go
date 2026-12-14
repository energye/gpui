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
	"github.com/energye/gpui/render/text"
	"github.com/energye/gpui/ui/theme"
)

// ResolvedDescriptions is the theme-resolved Descriptions face（官方
// descriptions/style/index.ts prepareComponentToken verbatim）.
type ResolvedDescriptions struct {
	LabelBg            theme.Color // colorFillAlter
	LabelColor         theme.Color // colorTextTertiary
	TitleColor         theme.Color // colorText
	ContentColor       theme.Color // colorText
	ExtraColor         theme.Color // colorText
	BorderedLabelColor theme.Color // colorTextSecondary

	TitleFontSize      float64 // fontSizeLG
	TitleMarginBottom  float64 // fontSizeSM×lineHeightSM
	ItemPaddingBottom  float64 // padding（medium paddingSM / small paddingXS）
	ItemPaddingEnd     float64 // padding
	CellPadV, CellPadH float64 // bordered：padding/paddingLG（medium 8/24，small 4/16）
	ColonMarginLeft    float64 // marginXXS/2=2
	ColonMarginRight   float64 // marginXS=8
	LineWidth          float64
	SplitColor         theme.Color
	ContentBg          theme.Color
	Radius             float64
	FontSize           float64
	LineHeight         float64
	Colon              bool
	Bordered           bool
	Vertical           bool
}

// ResolveDescriptions merges props > theme seed.
func ResolveDescriptions(seed theme.Tokens, p DescriptionsProps) ResolvedDescriptions {
	r := ResolvedDescriptions{
		LabelBg:            seed.ColorFillAlter,
		LabelColor:         seed.ColorTextTertiary,
		TitleColor:         seed.ColorText,
		ContentColor:       seed.ColorText,
		ExtraColor:         seed.ColorText,
		BorderedLabelColor: seed.ColorTextSecondary,

		TitleFontSize:     seed.FontSizeLG,
		TitleMarginBottom: seed.FontSizeSM * seed.LineHeightSM,
		ItemPaddingBottom: seed.Padding,
		ItemPaddingEnd:    seed.Padding,
		CellPadV:          seed.Padding,
		CellPadH:          seed.PaddingLG,
		ColonMarginLeft:   seed.MarginXXS / 2,
		ColonMarginRight:  seed.MarginXS,
		LineWidth:         seed.LineWidth,
		SplitColor:        seed.ColorSplit,
		Radius:            seed.RadiusLG,
		FontSize:          seed.FontSize,
		LineHeight:        seed.LineHeight,
		Bordered:          p.Bordered,
		Vertical:          p.Layout == DescriptionsLayoutVertical,
	}
	switch p.Size {
	case DescriptionsSizeMedium:
		r.ItemPaddingBottom = seed.PaddingSM
		r.CellPadV = seed.PaddingSM
	case DescriptionsSizeSmall:
		r.ItemPaddingBottom = seed.PaddingXS
		r.CellPadV = seed.PaddingXS
		r.CellPadH = seed.Padding
	}
	if p.Styles.LabelBg != nil {
		r.LabelBg = *p.Styles.LabelBg
	}
	if p.Styles.LabelColor != nil {
		r.LabelColor = *p.Styles.LabelColor
		r.BorderedLabelColor = *p.Styles.LabelColor
	}
	if p.Styles.ContentBg != nil {
		r.ContentBg = *p.Styles.ContentBg
	}
	if p.Styles.ContentColor != nil {
		r.ContentColor = *p.Styles.ContentColor
	}
	if p.Styles.TitleColor != nil {
		r.TitleColor = *p.Styles.TitleColor
	}
	r.Colon = true
	if p.ColonSet {
		r.Colon = p.Colon
	}
	if p.Bordered {
		// 官方 bordered 下 label::after 无 colon（display none）。
		r.Colon = false
	}
	r.LabelBg = theme.ComponentTokenColor(seed, "Descriptions", "labelBg", r.LabelBg)
	r.LabelColor = theme.ComponentTokenColor(seed, "Descriptions", "labelColor", r.LabelColor)
	r.TitleColor = theme.ComponentTokenColor(seed, "Descriptions", "titleColor", r.TitleColor)
	r.ContentColor = theme.ComponentTokenColor(seed, "Descriptions", "contentColor", r.ContentColor)
	r.TitleMarginBottom = theme.ComponentTokenNumber(seed, "Descriptions", "titleMarginBottom", r.TitleMarginBottom)
	r.ItemPaddingBottom = theme.ComponentTokenNumber(seed, "Descriptions", "itemPaddingBottom", r.ItemPaddingBottom)
	r.ItemPaddingEnd = theme.ComponentTokenNumber(seed, "Descriptions", "itemPaddingEnd", r.ItemPaddingEnd)
	r.ColonMarginLeft = theme.ComponentTokenNumber(seed, "Descriptions", "colonMarginLeft", r.ColonMarginLeft)
	r.ColonMarginRight = theme.ComponentTokenNumber(seed, "Descriptions", "colonMarginRight", r.ColonMarginRight)
	return r
}

// splitDescriptionsRows lays items into rows of `column` cells（span 占位
// 累计；span>column 按 column 处理——官方 span 语义）.
func splitDescriptionsRows(items []DescriptionsItem, column int, screens ScreenMap) [][]int {
	if column < 1 {
		column = 1
	}
	var rows [][]int
	var cur []int
	filled := 0
	for i := range items {
		span := descriptionsItemSpan(items[i], screens)
		if items[i].SpanFilled {
			span = column - filled
			if span <= 0 {
				span = 1
			}
		}
		if span > column {
			span = column
		}
		cur = append(cur, i)
		filled += span
		if items[i].SpanFilled || filled >= column {
			rows = append(rows, cur)
			cur, filled = nil, 0
		}
	}
	if len(cur) > 0 {
		rows = append(rows, cur)
	}
	return rows
}

// descriptionsItemSpan resolves one item span: explicit Span wins; responsive
// SpanMap matched by Screens; default 1.
func descriptionsItemSpan(it DescriptionsItem, screens ScreenMap) int {
	if it.Span > 0 {
		return it.Span
	}
	if n, ok := MatchScreenInt(screens, it.SpanMap); ok && n > 0 {
		return n
	}
	return 1
}

// descriptionsRowSpans resolves effective spans for one visual row: clamp to
// remaining columns, filled takes the remainder, last item expands to fill.
func descriptionsRowSpans(row []int, items []DescriptionsItem, column int, screens ScreenMap) []int {
	spans := make([]int, len(row))
	used := 0
	for i, idx := range row {
		it := items[idx]
		var span int
		if it.SpanFilled {
			span = column - used
		} else {
			span = descriptionsItemSpan(it, screens)
		}
		if span <= 0 {
			span = 1
		}
		if span > column-used {
			span = column - used
		}
		spans[i] = span
		used += span
	}
	if used < column && len(spans) > 0 {
		spans[len(spans)-1] += column - used
	}
	return spans
}

// descriptionsColonLabel returns "label:" text（官方 label::after ":" top
// -0.5 基线对齐——桌面直接拼进同一 label run，基线语义等价）.
func descriptionsColonLabel(label string, r ResolvedDescriptions) string {
	if r.Colon {
		return label + ":"
	}
	return label
}

// descriptionsTextColor picks per-cell text color（bordered label 列
// colorTextSecondary）.
func descriptionsTextColor(r ResolvedDescriptions, label bool) (theme.Color, text.FontWeight) {
	if label && r.Bordered {
		return r.BorderedLabelColor, 0
	}
	if label {
		return r.LabelColor, 0
	}
	return r.ContentColor, 0
}
