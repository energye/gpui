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

import "github.com/energye/gpui/ui/theme"

// ResolvedAlert is the theme-resolved Alert face（官方 alert/style/index.ts
// prepareComponentToken + genBaseStyle/genTypeStyle verbatim）.
type ResolvedAlert struct {
	Type    string
	Variant string

	Bg          theme.Color // colorXxxBg
	IconColor   theme.Color // colorXxx
	BorderColor theme.Color // colorXxxBorder（filled=transparent）

	PadV, PadH                 float64 // defaultPadding：paddingContentVerticalSM(sizeXS)=8 / 12
	WithDescPadV, WithDescPadH float64 // withDescriptionPadding：paddingMD=16 / paddingContentHorizontalLG(sizeLG)=24

	Radius           float64
	IconSize         float64 // fontSizeIcon=16（无 description）
	DescIconSize     float64 // withDescriptionIconSize=fontSizeHeading3=24
	IconMarginEnd    float64 // marginXS=8（with-description marginSM=12）
	TitleFontSize    float64 // fontSize（单行）/ fontSizeLG（with description）
	DescFontSize     float64 // fontSize
	TitleColor       theme.Color
	DescColor        theme.Color
	CloseMarginStart float64 // marginXS
	CloseFontSize    float64 // fontSizeIcon
	HasDescription   bool
	IconName         string // 默认类型图标（filled）
	CloseIconName    string // close-outlined
}

// ResolveAlert merges props > theme seed.
func ResolveAlert(seed theme.Tokens, p AlertProps) ResolvedAlert {
	r := ResolvedAlert{
		Type:         p.Type,
		Variant:      p.Variant,
		PadV:         seed.SizeXS,
		PadH:         12, // 官方 paddingHorizontal 固定值（prepareComponentToken）
		WithDescPadV: seed.PaddingMD,
		WithDescPadH: seed.SizeLG,

		Radius:           seed.RadiusLG,
		IconSize:         seed.FontSizeIcon,
		DescIconSize:     seed.FontSizeHeading3,
		IconMarginEnd:    seed.MarginXS,
		TitleFontSize:    seed.FontSize,
		DescFontSize:     seed.FontSize,
		TitleColor:       seed.ColorTextHeading,
		DescColor:        seed.ColorText,
		CloseMarginStart: seed.MarginXS,
		CloseFontSize:    seed.FontSizeIcon,
		HasDescription:   p.Description != "",
		CloseIconName:    "close",
	}
	if r.Variant == "" {
		r.Variant = AlertVariantOutlined
	}
	if r.Type == "" {
		if p.Banner {
			r.Type = AlertTypeWarning
		} else {
			r.Type = AlertTypeInfo
		}
	}
	switch r.Type {
	case AlertTypeSuccess:
		r.Bg, r.IconColor, r.BorderColor = seed.ColorSuccessBg, seed.ColorSuccess, seed.ColorSuccessBorder
		r.IconName = "check-circle"
	case AlertTypeInfo:
		r.Bg, r.IconColor, r.BorderColor = seed.ColorInfoBg, seed.ColorInfo, seed.ColorInfoBorder
		r.IconName = "info-circle"
	case AlertTypeWarning:
		r.Bg, r.IconColor, r.BorderColor = seed.ColorWarningBg, seed.ColorWarning, seed.ColorWarningBorder
		r.IconName = "warning-circle"
	case AlertTypeError:
		r.Bg, r.IconColor, r.BorderColor = seed.ColorErrorBg, seed.ColorError, seed.ColorErrorBorder
		r.IconName = "close-circle"
	}
	if r.Variant == AlertVariantFilled {
		r.BorderColor = theme.Color{}
	}
	if p.Banner {
		// 官方 alert-banner：marginBottom 0 / border 0 / borderRadius 0。
		r.Radius = 0
		r.BorderColor = theme.Color{}
	}
	if p.Styles.Bg != nil {
		r.Bg = *p.Styles.Bg
	}
	if p.Styles.IconColor != nil {
		r.IconColor = *p.Styles.IconColor
	}
	if p.Icon != "" {
		r.IconName = p.Icon
	}
	if r.HasDescription {
		r.TitleFontSize = seed.FontSizeLG
		r.IconMarginEnd = seed.MarginSM
	}
	r.PadV, r.PadH = theme.ComponentTokenPadding(seed, "Alert", "defaultPadding", r.PadV, r.PadH)
	r.WithDescPadV, r.WithDescPadH = theme.ComponentTokenPadding(seed, "Alert", "withDescriptionPadding", r.WithDescPadV, r.WithDescPadH)
	r.DescIconSize = theme.ComponentTokenNumber(seed, "Alert", "withDescriptionIconSize", r.DescIconSize)
	return r
}

// AlertDefaultIconName returns the filled icon key per type.
func AlertDefaultIconName(t string) string {
	switch t {
	case AlertTypeSuccess:
		return "check-circle"
	case AlertTypeWarning:
		return "warning-circle"
	case AlertTypeError:
		return "close-circle"
	default:
		return "info-circle"
	}
}
