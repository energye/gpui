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

// collapse_theme.go — Collapse 几何/颜色（官方 prepareComponentToken verbatim）。
// headerPadding=paddingSM·padding / headerBg=colorFillAlter / contentPadding=padding·16 /
// contentBg=colorBgContainer / borderRadius=borderRadiusLG=8；size 三档 padding。

import (
	"github.com/energye/gpui/ui/theme"
)

// CollapseResolved carries collapse geometry + colors.
type CollapseResolved struct {
	HeaderPadV float64 // paddingSM=12 (medium)
	HeaderPadH float64 // padding=16
	ContentPadV float64 // padding=16
	ContentPadH float64 // 16
	HeaderBg   theme.Color
	ContentBg  theme.Color
	Border     theme.Color
	Radius     float64 // borderRadiusLG=8
	Text       theme.Color
	IconColor  theme.Color
	FontSize   float64
}

// ResolveCollapse resolves collapse geometry/colors from seed + props.
func ResolveCollapse(seed theme.Tokens, p CollapseProps) CollapseResolved {
	r := CollapseResolved{
		HeaderPadV:  seed.PaddingSM,
		HeaderPadH:  seed.Padding,
		ContentPadV: seed.Padding,
		ContentPadH: 16,
		HeaderBg:    seed.ColorFillAlter,
		ContentBg:   seed.ColorBgContainer,
		Border:      seed.ColorBorder,
		Radius:      seed.RadiusLG,
		Text:        seed.ColorText,
		IconColor:   seed.ColorTextDescription,
		FontSize:    seed.FontSize,
	}
	switch p.Size {
	case "small":
		r.HeaderPadV = seed.PaddingXS
		r.HeaderPadH = seed.PaddingSM
		r.ContentPadV = seed.PaddingSM
		r.ContentPadH = seed.PaddingSM
	case "large":
		r.HeaderPadV = seed.Padding
		r.HeaderPadH = seed.PaddingLG
		r.ContentPadV = seed.PaddingLG
		r.ContentPadH = seed.PaddingLG
	}
	return r
}
