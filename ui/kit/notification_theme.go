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

// notification_theme.go — Notification 卡片几何（官方 notification/style verbatim）。

import "github.com/energye/gpui/ui/theme"

// NotificationChrome is the theme-resolved notification card geometry/colors.
type NotificationChrome struct {
	Width     float64 // default 384
	PadV      float64 // paddingMD
	PadH      float64 // paddingContentHorizontalLG（官方 notificationPadding）
	Radius    float64 // borderRadiusLG
	TitleFont float64 // fontSizeLG
	TitleLine float64 // lineHeightLG × fontSizeLG
	DescFont  float64 // fontSize
	DescLine  float64 // lineHeight × fontSize
	SectionGap float64 // marginXS（标题/描述/操作纵向间距）
	IconSize  float64 // fontSizeLG × lineHeightLG
	IconGap   float64 // marginSM（图标与正文）
	CloseSize float64 // controlHeightLG × 0.55
	StackGap  float64 // margin（卡片间距）
	ActionH   float64 // controlHeightSM
	ActionPad float64 // 8 − lineWidth
	ActionR   float64 // borderRadiusSM
	ActionFont float64
	ActionGap float64 // marginXS
	ProgressH float64

	Bg, Title, Desc, Icon, Progress, Primary, OnPrimary theme.Color
}

// ResolveNotificationChrome maps the official token chain (default/compact).
func ResolveNotificationChrome(seed theme.Tokens) NotificationChrome {
	return NotificationChrome{
		Width:      384,
		PadV:       seed.PaddingMD,
		PadH:       seed.PaddingContentHorizontalLG,
		Radius:     seed.RadiusLG,
		TitleFont:  seed.FontSizeLG,
		TitleLine:  seed.LineHeightLG * seed.FontSizeLG,
		DescFont:   seed.FontSize,
		DescLine:   seed.LineHeight * seed.FontSize,
		SectionGap: seed.MarginXS,
		IconSize:   seed.FontSizeLG * seed.LineHeightLG,
		IconGap:    seed.MarginSM,
		CloseSize:  seed.ControlHeightLG * 0.55,
		StackGap:   seed.Margin,
		ActionH:    seed.ControlHeightSM,
		ActionPad:  8 - seed.LineWidth,
		ActionR:    seed.RadiusSM,
		ActionFont: seed.FontSize,
		ActionGap:  seed.MarginXS,
		ProgressH:  2,
		Bg:         seed.ColorBgElevated,
		Title:      seed.ColorTextHeading,
		Desc:       seed.ColorText,
		Icon:       seed.ColorTextTertiary,
		Progress:   seed.ColorPrimary,
		Primary:    seed.ColorPrimary,
		OnPrimary:  seed.ColorTextLightSolid,
	}
}
