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

// list_theme.go — List 几何/颜色（官方 prepareComponentToken verbatim）。
// itemPadding=paddingContentVertical·0 / itemPaddingSM=paddingContentVerticalSM·paddingContentHorizontal /
// contentWidth=220 / headerBg·footerBg=transparent / descriptionFontSize=fontSize。

import (
	"github.com/energye/gpui/ui/theme"
)

// listHasDescription reports whether any item renders a second text line.
func listHasDescription(p ListProps) bool {
	for _, it := range p.Items {
		if it.Description != "" {
			return true
		}
	}
	return false
}

// ListResolved carries list geometry + colors.
type ListResolved struct {
	ItemPadV     float64 // paddingContentVertical
	ItemPadH     float64 // 0 (default)
	ContentWidth float64 // 220
	HeaderBg     theme.Color
	FooterBg     theme.Color
	Border       theme.Color
	Split        theme.Color
	SplitLine    float64
	Radius       float64 // bordered 圆角 borderRadiusLG
	Text         theme.Color
	DescColor    theme.Color
	DescFontSize float64
	FontSize     float64
	FontSizeLG   float64
	ItemHeight   float64
}

// ResolveList resolves list geometry/colors from seed + props.
func ResolveList(seed theme.Tokens, p ListProps) ListResolved {
	r := ListResolved{
		ItemPadV:     seed.PaddingContentVertical,
		ItemPadH:     0,
		ContentWidth: 220,
		SplitLine:    seed.LineWidth,
		Radius:       seed.RadiusLG,
		HeaderBg:     theme.RGBA(0, 0, 0, 0),
		FooterBg:     theme.RGBA(0, 0, 0, 0),
		Border:       seed.ColorBorder,
		Split:        seed.ColorSplit,
		Text:         seed.ColorText,
		DescColor:    seed.ColorTextDescription,
		DescFontSize: seed.FontSize,
		FontSize:     seed.FontSize,
		FontSizeLG:   seed.FontSizeLG,
	}
	switch p.Size {
	case "small":
		r.ItemPadV = seed.PaddingContentVerticalSM
		r.ItemPadH = seed.PaddingContentHorizontal // itemPaddingSM 横向
	case "large":
		r.ItemPadV = seed.PaddingContentVerticalLG
		r.ItemPadH = seed.PaddingContentHorizontalLG
		r.FontSize = seed.FontSizeLG
	}
	if p.Bordered {
		// 官方 bordered：header/footer/item paddingInline = paddingLG（sm 走 itemPaddingSM）。
		if p.Size != "small" {
			r.ItemPadH = seed.PaddingContentHorizontalLG
		}
	}
	r.ItemHeight = r.ItemPadV*2 + r.FontSize*seed.LineHeight
	if listHasDescription(p) {
		r.ItemHeight += seed.FontSize * seed.LineHeight
	}
	if ListSplit(p) {
		r.ItemHeight += r.SplitLine
	}
	return r
}
