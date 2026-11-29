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
	HeaderPadT   float64 // medium paddingSM=12 / small paddingXS=8 / large padding=16
	HeaderPadR   float64 // medium padding=16 / small paddingSM=12 / large paddingLG=24
	HeaderPadB   float64
	HeaderPadL   float64 // medium padding=16 / small paddingXS=8 / large padding=16
	ContentPadV  float64 // medium padding=16 / small paddingSM=12 / large paddingLG=24
	ContentPadH  float64
	HeaderBg     theme.Color // 容器底 colorFillAlter（bordered 非 ghost；header 透明继承）
	ContentBg    theme.Color
	Border       theme.Color
	Radius       float64 // borderRadiusLG=8
	Text         theme.Color
	IconColor    theme.Color
	FontSize     float64 // large → fontSizeLG
	LineHeight   float64 // large → lineHeightLG
	IconSize     float64 // fontSizeIcon 字形
	IconGapStart float64 // expand-icon marginInlineStart（medium 0 / small 4 / large 8）
	IconGapEnd   float64 // expand-icon marginInlineEnd = marginSM
}

// ResolveCollapse resolves collapse geometry/colors from seed + props.
func ResolveCollapse(seed theme.Tokens, p CollapseProps) CollapseResolved {
	r := CollapseResolved{
		HeaderPadT:   seed.PaddingSM,
		HeaderPadR:   seed.Padding,
		HeaderPadB:   seed.PaddingSM,
		HeaderPadL:   seed.Padding,
		ContentPadV:  seed.Padding,
		ContentPadH:  16, // contentPadding = padding 16（固定值）
		HeaderBg:     seed.ColorFillAlter,
		ContentBg:    seed.ColorBgContainer,
		Border:       seed.ColorBorder,
		Radius:       seed.RadiusLG,
		Text:         seed.ColorText,
		IconColor:    seed.ColorTextDescription,
		FontSize:     seed.FontSize,
		LineHeight:   seed.LineHeight,
		IconSize:     seed.FontSizeIcon,
		IconGapStart: 0,
		IconGapEnd:   seed.MarginSM,
	}
	switch p.Size {
	case "small":
		// headerPaddingSM = paddingXS paddingSM paddingXS paddingXS
		r.HeaderPadT = seed.PaddingXS
		r.HeaderPadR = seed.PaddingSM
		r.HeaderPadB = seed.PaddingXS
		r.HeaderPadL = seed.PaddingXS
		r.ContentPadV = seed.PaddingSM
		r.ContentPadH = seed.PaddingSM
		r.IconGapStart = seed.PaddingSM - seed.PaddingXS
	case "large":
		// headerPaddingLG = padding paddingLG padding padding；字号/行高升档
		r.HeaderPadT = seed.Padding
		r.HeaderPadR = seed.PaddingLG
		r.HeaderPadB = seed.Padding
		r.HeaderPadL = seed.Padding
		r.ContentPadV = seed.PaddingLG
		r.ContentPadH = seed.PaddingLG
		r.FontSize = seed.FontSizeLG
		r.LineHeight = seed.LineHeightLG
		r.IconGapStart = seed.PaddingLG - seed.Padding
	}
	return r
}
