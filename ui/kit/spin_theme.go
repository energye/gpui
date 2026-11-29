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

// spin_theme.go — Spin 几何/颜色（官方 prepareComponentToken verbatim）。
// dotSize=controlHeightLG/2=20 / dotSizeSM=controlHeightLG*0.35=14 / dotSizeLG=controlHeight=32 /
// spinDotDefault=colorTextDescription / contentHeight=400。

import (
	"github.com/energye/gpui/ui/theme"
)

// SpinResolved carries spin geometry + colors.
type SpinResolved struct {
	DotSize       float64 // controlHeightLG/2 = 20
	DotSizeSM     float64 // controlHeightLG*0.35 = 14
	DotSizeLG     float64 // controlHeight = 32
	ContentHeight float64 // 400
	DotColor      theme.Color // 官方 .ant-spin-section color=colorPrimary（点/文字均主色蓝）
	DescColor     theme.Color
	DescGap       float64 // .ant-spin-section gap=paddingSM
	FontSize      float64
}

// ResolveSpin resolves spin geometry/colors from the theme seed.
func ResolveSpin(seed theme.Tokens) SpinResolved {
	return SpinResolved{
		DotSize:       seed.ControlHeightLG / 2,
		DotSizeSM:     seed.ControlHeightLG * 0.35,
		DotSizeLG:     seed.ControlHeight,
		ContentHeight: 400,
		DotColor:      seed.ColorPrimary,
		DescColor:     seed.ColorPrimary,
		DescGap:       seed.PaddingSM,
		FontSize:      seed.FontSize,
	}
}
