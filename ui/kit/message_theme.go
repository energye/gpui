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

// message_theme.go — Message toast 几何（官方 message/style/index.ts verbatim）。

import "github.com/energye/gpui/ui/theme"

// MessageChrome is the theme-resolved toast geometry/colors.
type MessageChrome struct {
	RowH     float64 // controlHeightLG
	PadV     float64 // (controlHeightLG − fontSize×lineHeight)/2
	PadH     float64 // paddingSM
	IconSize float64 // fontSizeLG
	Gap      float64 // marginXS（图标与文字）
	StackGap float64 // margin（相邻 toast 间距）
	Radius   float64 // borderRadiusLG
	FontSize float64
	LineH    float64
	Bg       theme.Color
	Text     theme.Color
}

// ResolveMessageChrome maps the official message token chain (default/compact).
func ResolveMessageChrome(seed theme.Tokens) MessageChrome {
	lineH := seed.LineHeight * seed.FontSize
	return MessageChrome{
		RowH:     seed.ControlHeightLG,
		PadV:     (seed.ControlHeightLG - lineH) / 2,
		PadH:     seed.PaddingSM,
		IconSize: seed.FontSizeLG,
		Gap:      seed.MarginXS,
		StackGap: seed.Margin,
		Radius:   seed.RadiusLG,
		FontSize: seed.FontSize,
		LineH:    lineH,
		Bg:       seed.ColorBgElevated,
		Text:     seed.ColorText,
	}
}
