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

// steps_theme.go — Steps 几何/颜色（官方 prepareComponentToken verbatim）。
// iconSize=controlHeight=32 / iconSizeSM=fontSizeHeading3=24 / dotSize=controlHeight/4=8 /
// titleLineHeight=controlHeight=32；waitIconBg=colorFillContent / finishIconBg=controlItemBgActive /
// finishIconBorder=colorPrimary / waitIconColor=colorTextLabel。

import (
	"github.com/energye/gpui/ui/theme"
)

// StepsResolved carries steps geometry + colors.
type StepsResolved struct {
	IconSize       float64 // controlHeight = 32
	IconSizeSM     float64 // fontSizeHeading3 = 24
	DotSize        float64 // controlHeight/4 = 8
	DotCurrentSize float64 // controlHeightLG/4 = 10
	TitleLineHeight float64 // controlHeight = 32（容器标题行高基线）
	TitleFontSize   float64 // fontSizeLG = 16
	TitleLine       float64 // lineHeightLG × fontSizeLG = 24
	ContentFont     float64 // fontSize = 14
	ContentLine     float64 // lineHeight × fontSize = 22
	RailWidth       float64 // lineWidth = 1
	IconFontSize    float64 // fontSize = 14
	FinishIconBg   theme.Color
	FinishBorder   theme.Color
	WaitIconBg     theme.Color
	WaitIconColor  theme.Color
	ProcessColor   theme.Color
	ErrorColor     theme.Color
	TitleColor     theme.Color
	DescColor      theme.Color
	RailColor      theme.Color
}

// ResolveSteps resolves steps geometry/colors from the theme seed.
func ResolveSteps(seed theme.Tokens) StepsResolved {
	return StepsResolved{
		IconSize:        seed.ControlHeight,
		IconSizeSM:      seed.FontSizeHeading3,
		DotSize:         seed.ControlHeight / 4,
		DotCurrentSize:  seed.ControlHeightLG / 4,
		TitleLineHeight: seed.ControlHeight,
		TitleFontSize:   seed.FontSizeLG,
		TitleLine:       seed.LineHeightLG * seed.FontSizeLG,
		ContentFont:     seed.FontSize,
		ContentLine:     seed.LineHeight * seed.FontSize,
		RailWidth:       seed.LineWidth,
		IconFontSize:    seed.FontSize,
		FinishIconBg:    seed.ControlItemBgActive,
		FinishBorder:    seed.ColorPrimary,
		WaitIconBg:      seed.ColorFillQuaternary,
		WaitIconColor:   seed.ColorTextLabel,
		ProcessColor:    seed.ColorPrimary,
		ErrorColor:      seed.ColorError,
		TitleColor:      seed.ColorText,
		DescColor:       seed.ColorTextDescription,
		RailColor:       seed.ColorSplit,
	}
}
