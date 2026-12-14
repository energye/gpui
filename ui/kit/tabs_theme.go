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

// tabs_theme.go — Tabs 几何/颜色（官方 prepareComponentToken verbatim）。
// horizontalItemGutter=32 / horizontalItemPadding=paddingSM·0 / itemColor=colorText /
// itemSelectedColor=colorPrimary / inkBarColor=colorPrimary / cardHeight=controlHeightLG=40 /
// cardBg=colorFillAlter / titleFontSize=fontSize。

import (
	"github.com/energye/gpui/ui/theme"
)

// TabsResolved carries tabs geometry + colors.
type TabsResolved struct {
	Gutter          float64 // horizontalItemGutter = 32
	ItemPadV        float64 // paddingSM
	CardHeight      float64 // controlHeightLG = 40
	CardPadH        float64 // padding = 16
	CardGutter      float64 // marginXXS / 2 = 2（官方 cardGutter）
	InnerGap        float64 // marginXS = 8（tab-remove marginInlineStart）
	CloseOverhang   float64 // marginXXS = 4（tab-remove marginInlineEnd -4）
	FontSizeSM      float64 // fontSizeSM = 12（tab-remove 图标字号）
	VerticalPadV    float64 // paddingXS（verticalItemPadding 纵向）
	VerticalPadH    float64 // paddingLG（verticalItemPadding 横向）
	VerticalGap     float64 // margin（verticalItemMargin）
	MoreW           float64 // nav-more 按钮宽（40）
	InkBarHeight    float64 // 2
	NavGap          float64 // horizontalMargin 下距 = margin（16/8）
	ItemColor       theme.Color
	ItemSelColor    theme.Color
	ItemHoverColor  theme.Color
	ItemActiveColor theme.Color
	IconColor       theme.Color
	TextHeading     theme.Color
	InkBarColor     theme.Color
	CardBg          theme.Color
	CardBorder      theme.Color
	ContentBg       theme.Color
	TitleFontSize   float64
	FontSizeLG      float64
}

// ResolveTabs resolves tabs geometry/colors from seed + props.
func ResolveTabs(seed theme.Tokens, p TabsProps) TabsResolved {
	r := TabsResolved{
		Gutter:          32,
		ItemPadV:        seed.PaddingSM,
		CardHeight:      seed.ControlHeightLG,
		CardPadH:        seed.Padding,
		CardGutter:      seed.MarginXXS / 2,
		InnerGap:        seed.MarginXS,
		CloseOverhang:   seed.MarginXXS,
		FontSizeSM:      seed.FontSizeSM,
		VerticalPadV:    seed.PaddingXS,
		VerticalPadH:    seed.PaddingLG,
		VerticalGap:     seed.Margin,
		MoreW:           40,
		InkBarHeight:    2,
		NavGap:          seed.Margin,
		ItemColor:       seed.ColorText,
		ItemSelColor:    seed.ColorPrimary,
		ItemHoverColor:  seed.ColorPrimaryHover,
		ItemActiveColor: seed.ColorPrimaryActive,
		IconColor:       seed.ColorTextTertiary,
		TextHeading:     seed.ColorTextHeading,
		InkBarColor:     seed.ColorPrimary,
		CardBg:          seed.ColorFillAlter,
		CardBorder:      seed.ColorBorderSecondary,
		ContentBg:       seed.ColorBgContainer,
		TitleFontSize:   seed.FontSize,
		FontSizeLG:      seed.FontSizeLG,
	}
	switch p.Size {
	case "small":
		r.CardHeight = seed.ControlHeight
		r.CardPadH = seed.PaddingXS
	case "large":
		r.CardHeight = seed.ControlHeightLG + 8
		r.CardPadH = seed.Padding
		r.TitleFontSize = seed.FontSizeLG
	}
	return r
}
