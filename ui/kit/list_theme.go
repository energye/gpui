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

// ListResolved carries list geometry + colors.
type ListResolved struct {
	ItemPadV      float64 // paddingContentVertical
	ItemPadH      float64 // 0 (default)
	ContentWidth  float64 // 220
	HeaderBg      theme.Color
	FooterBg      theme.Color
	Border        theme.Color
	Split         theme.Color
	Text          theme.Color
	DescColor     theme.Color
	DescFontSize  float64
	FontSize      float64
	FontSizeLG    float64
	ItemHeight    float64
}

// ResolveList resolves list geometry/colors from seed + props.
func ResolveList(seed theme.Tokens, p ListProps) ListResolved {
	r := ListResolved{
		ItemPadV:     seed.PaddingContentVertical,
		ItemPadH:     0,
		ContentWidth: 220,
		HeaderBg:     theme.RGBA(0, 0, 0, 0),
		FooterBg:     theme.RGBA(0, 0, 0, 0),
		Border:       seed.ColorBorder,
		Split:        seed.ColorSplit,
		Text:         seed.ColorText,
		DescColor:    seed.ColorTextDescription,
		DescFontSize: seed.FontSize,
		FontSize:     seed.FontSize,
		FontSizeLG:   seed.FontSizeLG,
		ItemHeight:   seed.FontSize*seed.LineHeight + seed.PaddingContentVertical*2,
	}
	switch p.Size {
	case "small":
		r.ItemPadV = seed.PaddingContentVerticalSM
		r.ItemPadH = seed.PaddingContentHorizontal
		r.ItemHeight = seed.FontSize*seed.LineHeight + seed.PaddingContentVerticalSM*2
	case "large":
		r.ItemPadV = seed.PaddingContentVertical
		r.ItemPadH = seed.PaddingContentHorizontalLG
		r.ItemHeight = seed.FontSizeLG*seed.LineHeight + seed.PaddingContentVertical*2
	}
	return r
}
