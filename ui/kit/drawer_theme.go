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

// drawer_theme.go — Drawer 主题几何（官方 drawer/style/index.ts verbatim）。

import (
	"github.com/energye/gpui/ui/theme"
)

// DrawerChrome is the theme-resolved Drawer geometry/colors.
type DrawerChrome struct {
	PadBlock, PadInline float64 // header padding: `padding paddingLG`
	FontSize            float64 // fontSizeLG
	LineHeight          float64 // lineHeightLG × fontSizeLG
	CloseSize           float64 // fontSizeLG + paddingXS
	CloseMargin         float64 // marginXS（关闭按钮与标题间距）
	BodyPad             float64 // paddingLG
	FooterPadBlock      float64 // paddingXS
	FooterPadInline     float64 // padding
	BorderWidth         float64 // lineWidth
	DraggerSize         float64 // draggerSize（拖拽手柄 4）

	PanelBg, Mask, Title, Body, Icon, Border, Primary theme.Color
}

// ResolveDrawerChrome maps the official token chain onto Drawer geometry.
func ResolveDrawerChrome(seed theme.Tokens) DrawerChrome {
	return DrawerChrome{
		PadBlock:        seed.Padding,
		PadInline:       seed.PaddingLG,
		FontSize:        seed.FontSizeLG,
		LineHeight:      seed.LineHeightLG * seed.FontSizeLG,
		CloseSize:       seed.FontSizeLG + seed.PaddingXS,
		CloseMargin:     seed.MarginXS,
		BodyPad:         seed.PaddingLG,
		FooterPadBlock:  seed.PaddingXS,
		FooterPadInline: seed.Padding,
		BorderWidth:     seed.LineWidth,
		DraggerSize:     4,
		PanelBg:         seed.ColorBgElevated,
		Mask:            seed.ColorBgMask,
		Title:           seed.ColorTextHeading,
		Body:            seed.ColorText,
		Icon:            seed.ColorTextTertiary,
		Border:          seed.ColorSplit,
		Primary:         seed.ColorPrimary,
	}
}
