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

// tour_theme.go — Tour 引导卡片几何（官方 tour/style/index.ts verbatim）。

import "github.com/energye/gpui/ui/theme"

// TourChrome is the theme-resolved Tour card geometry/colors.
type TourChrome struct {
	MaxWidth   float64 // 面板最大宽 520（fit-content）
	Pad        float64 // padding
	PadXS      float64 // paddingXS
	Radius     float64 // borderRadiusLG
	CloseSize  float64 // fontSize × lineHeight
	TitleFont  float64
	DescFont   float64
	DescLine   float64
	ArrowSize  float64 // 16
	PanelGap   float64 // 洞口到面板 12
	Indicator  float64 // 6
	IndicatorGap float64
	BtnH       float64 // controlHeightSM
	BtnPad     float64 // 8 − lineWidth
	BtnRadius  float64 // borderRadiusSM
	BtnGap     float64 // marginXS
	BtnFont    float64

	Bg, Text, IndicatorOn, IndicatorOff, Primary, OnPrimary theme.Color
}

// ResolveTourChrome maps the official token chain (default/compact).
func ResolveTourChrome(seed theme.Tokens) TourChrome {
	return TourChrome{
		MaxWidth:     520,
		Pad:          seed.Padding,
		PadXS:        seed.PaddingXS,
		Radius:       seed.RadiusLG,
		CloseSize:    seed.FontSize * seed.LineHeight,
		TitleFont:    seed.FontSize,
		DescFont:     seed.FontSize,
		DescLine:     seed.LineHeight * seed.FontSize,
		ArrowSize:    16,
		PanelGap:     12,
		Indicator:    6,
		IndicatorGap: 6,
		BtnH:         seed.ControlHeightSM,
		BtnPad:       8 - seed.LineWidth,
		BtnRadius:    seed.RadiusSM,
		BtnGap:       seed.MarginXS,
		BtnFont:      seed.FontSize,
		Bg:           seed.ColorBgElevated,
		Text:         seed.ColorText,
		IndicatorOn:  seed.ColorPrimary,
		IndicatorOff: seed.ColorFill,
		Primary:      seed.ColorPrimary,
		OnPrimary:    seed.ColorTextLightSolid,
	}
}
