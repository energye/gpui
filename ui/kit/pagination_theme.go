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

// pagination_theme.go — Pagination 几何/颜色（官方 prepareComponentToken verbatim）。
// itemSize=controlHeight / itemSizeSM=controlHeightSM / itemSizeLG=controlHeightLG；
// itemActiveColor=colorPrimary；itemActiveBg=colorBgContainer；itemBg=colorBgContainer。

import (
	"github.com/energye/gpui/ui/theme"
)

// PaginationResolved carries pagination geometry + colors.
type PaginationResolved struct {
	ItemSize        float64 // controlHeight = 32
	ItemSizeSM      float64 // 24
	ItemSizeLG      float64 // 40
	ItemGap         float64 // marginXS = 8（项间距）
	ItemBg          theme.Color
	ItemActiveBg    theme.Color
	ItemActiveColor theme.Color
	Border          theme.Color
	Text            theme.Color
	TextDisabled    theme.Color
	Radius          float64
	FontSize        float64
}

// ResolvePagination resolves pagination geometry/colors from the theme seed.
func ResolvePagination(seed theme.Tokens) PaginationResolved {
	return PaginationResolved{
		ItemSize:        seed.ControlHeight,
		ItemSizeSM:      seed.ControlHeightSM,
		ItemSizeLG:      seed.ControlHeightLG,
		ItemGap:         seed.MarginXS,
		ItemBg:          seed.ColorBgContainer,
		ItemActiveBg:    seed.ColorBgContainer,
		ItemActiveColor: seed.ColorPrimary,
		Border:          seed.ColorBorder,
		Text:            seed.ColorText,
		TextDisabled:    seed.ColorTextDisabled,
		Radius:          seed.Radius,
		FontSize:        seed.FontSize,
	}
}
