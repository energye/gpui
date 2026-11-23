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

// carousel_theme.go — Carousel 几何/颜色（官方 prepareComponentToken verbatim）。
// arrowSize=16 / dotWidth=16 / dotHeight=3 / dotActiveWidth=24 / dotGap=marginXXS=4 /
// dotOffset=12 / arrowOffset=marginXS=8。

import (
	"github.com/energye/gpui/ui/theme"
)

// CarouselResolved carries carousel geometry + colors.
type CarouselResolved struct {
	ArrowSize      float64 // 16
	ArrowOffset    float64 // marginXS = 8
	DotWidth       float64 // 16
	DotHeight      float64 // 3
	DotActiveWidth float64 // 24
	DotGap         float64 // marginXXS = 4
	DotOffset      float64 // 12
	DotColor       theme.Color // rgba(255,255,255,0.3) on dark
	DotActiveColor theme.Color // #fff
	ArrowBg        theme.Color
	ArrowColor     theme.Color
}

// ResolveCarousel resolves carousel geometry/colors from the theme seed.
func ResolveCarousel(seed theme.Tokens) CarouselResolved {
	return CarouselResolved{
		ArrowSize:      16,
		ArrowOffset:    seed.MarginXS,
		DotWidth:       16,
		DotHeight:      3,
		DotActiveWidth: 24,
		DotGap:         seed.MarginXXS,
		DotOffset:      12,
		DotColor:       theme.RGBA(255, 255, 255, 0.3*255),
		DotActiveColor: theme.Hex("#ffffff"),
		ArrowBg:        theme.RGBA(0, 0, 0, 0.3*255),
		ArrowColor:     theme.Hex("#ffffff"),
	}
}
