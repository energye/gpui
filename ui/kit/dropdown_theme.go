//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// dropdown_theme.go — Dropdown 菜单几何/颜色（官方 6.5.1 menu + DOM 读数）。
//
// 官方读数（2026-11-28 styletruth 四主题）：
//   菜单：padding=paddingXXS=4、radius=borderRadiusLG=8、bg=colorBgElevated；
//   菜单项：高 controlHeight（32/28）、纵向内距=(高-行高)/2（5/4）、
//   横向内距 controlPaddingHorizontal=12（两主题一致）、圆角 borderRadiusSM=4；
//   图标：fontSizeSM（12/10），盒宽 +2（14/12），图标→文字 marginXS（8/4）；
//   分隔线 colorSplit；危险项 colorError；禁用 colorTextDisabled；
//   菜单与触发区偏移 4；箭头盒 16×16。

import (
	"github.com/energye/gpui/ui/theme"
)

// DropdownResolved carries geometry + colors for one Dropdown menu.
type DropdownResolved struct {
	Pad        float64 // paddingXXS=4
	Radius     float64 // borderRadiusLG=8
	ItemH      float64 // controlHeight（32/28）
	ItemPadV   float64 // (ItemH-lineHeight)/2（5/4）
	ItemPadH   float64 // controlPaddingHorizontal=12（两主题一致）
	ItemRadius float64 // borderRadiusSM=4
	IconSize   float64 // fontSizeSM（12/10）
	IconW      float64 // IconSize+2（14/12）
	IconGap    float64 // marginXS（8/4）
	FontSize   float64
	LineHeight float64
	ArrowSize  float64 // 16
	Gap        float64 // 4
	Bg         theme.Color
	TextColor  theme.Color
	DisabledColor theme.Color
	DangerColor   theme.Color
	SplitColor    theme.Color
}

// ResolveDropdown resolves geometry + colors from seed + props.
func ResolveDropdown(seed theme.Tokens, props DropdownProps) DropdownResolved {
	lineH := seed.FontSize * seed.LineHeight
	return DropdownResolved{
		Pad:        seed.PaddingXXS,
		Radius:     seed.RadiusLG,
		ItemH:      seed.ControlHeight,
		ItemPadV:   (seed.ControlHeight - lineH) / 2,
		ItemPadH:   12, // 官方 controlPaddingHorizontal（两主题均 12；Tokens 未暴露）
		ItemRadius: seed.RadiusSM,
		IconSize:   seed.FontSizeSM,
		IconW:      seed.FontSizeSM + 2,
		IconGap:    seed.MarginXS,
		FontSize:   seed.FontSize,
		LineHeight: seed.LineHeight,
		ArrowSize:  16,
		Gap:        4,
		Bg:         seed.ColorBgElevated,
		TextColor:  seed.ColorText,
		DisabledColor: seed.ColorTextDisabled,
		DangerColor:   seed.ColorError,
		SplitColor:    seed.ColorSplit,
	}
}
