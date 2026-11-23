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

// breadcrumb_theme.go — Breadcrumb 颜色/间距（官方 prepareComponentToken verbatim）。
// itemColor=colorTextDescription / lastItemColor=colorText /
// separatorColor=colorTextDescription / separatorMargin=marginXS=8 /
// paddingXXS=4 / iconFontSize=fontSize。

import (
	"github.com/energye/gpui/ui/theme"
)

// BreadcrumbResolved carries breadcrumb colors + spacing.
type BreadcrumbResolved struct {
	ItemColor      theme.Color
	LastItemColor  theme.Color
	LinkColor      theme.Color
	LinkHoverColor theme.Color
	SeparatorColor theme.Color
	SeparatorMargin float64 // marginXS = 8
	PaddingXXS     float64 // 4
	FontSize       float64
	IconFontSize   float64
}

// ResolveBreadcrumb resolves breadcrumb colors/spacing from the theme seed.
func ResolveBreadcrumb(seed theme.Tokens) BreadcrumbResolved {
	return BreadcrumbResolved{
		ItemColor:       seed.ColorTextDescription,
		LastItemColor:   seed.ColorText,
		LinkColor:       seed.ColorTextDescription,
		LinkHoverColor:  seed.ColorText,
		SeparatorColor:  seed.ColorTextDescription,
		SeparatorMargin: seed.MarginXS,
		PaddingXXS:      seed.PaddingXXS,
		FontSize:        seed.FontSize,
		IconFontSize:    seed.FontSize,
	}
}
