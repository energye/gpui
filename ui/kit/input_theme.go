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

// input_theme.go — Input 几何/颜色解析（官方 style/token.ts initComponentToken
// + style/index.ts genBasicInputStyle verbatim）。

import (
	"math"

	"github.com/energye/gpui/ui/theme"
)

// InputResolved carries geometry + colors for one Input.
type InputResolved struct {
	Height        float64     // controlHeight（32/24/40）
	PadBlock      float64     // paddingBlock（4）
	PadInline     float64     // paddingInline（11）
	FontSize      float64     // inputFontSize（14/12/16）
	Radius        float64     // borderRadius（6/4/8）
	RadiusSM      float64     // borderRadiusSM（4；tag 圆角）
	AffixPadding  float64     // paddingXXS（4，前缀/后缀间距）
	ClearIconSize float64     // 清除图标边
	DisabledColor theme.Color // colorTextDisabled

	Bg                  theme.Color // colorBgContainer（filled=colorFillAlter）
	Border              theme.Color // colorBorder
	BorderHover         theme.Color // colorPrimaryHover
	BorderActive        theme.Color // colorPrimary
	TextColor           theme.Color // colorText
	PlaceholderColor    theme.Color // colorTextPlaceholder
	AddonBg             theme.Color // colorFillAlter
	ErrorBorder         theme.Color // colorError
	WarningBorder       theme.Color // colorWarning
	ActiveShadow        theme.Color // controlOutline（2px ring）
	ErrorActiveShadow   theme.Color
	WarningActiveShadow theme.Color
}

// ResolveInput resolves geometry + colors from seed + props.
func ResolveInput(seed theme.Tokens, props InputProps) InputResolved {
	r := InputResolved{
		AffixPadding:        seed.PaddingXXS, // 4
		Bg:                  seed.ColorBgContainer,
		Border:              seed.ColorBorder,
		BorderHover:         seed.ColorPrimaryHover,
		BorderActive:        seed.ColorPrimary,
		TextColor:           seed.ColorText,
		PlaceholderColor:    seed.ColorTextPlaceholder,
		AddonBg:             seed.ColorFillAlter,
		ErrorBorder:         seed.ColorError,
		WarningBorder:       seed.ColorWarning,
		ActiveShadow:        seed.ControlOutline,
		ErrorActiveShadow:   seed.ColorErrorOutline,
		WarningActiveShadow: seed.ColorWarningOutline,
	}

	// 尺寸档（官方 initComponentToken paddingBlock 派生）。
	switch props.Size {
	case InputSizeSmall:
		r.Height = seed.ControlHeightSM // 24
		r.FontSize = seed.FontSize      // 12→ 用 fontSize（官方 inputFontSizeSM||fontSize）
		r.Radius = seed.RadiusSM
		r.PadBlock = math.Max(math.Round(((seed.ControlHeightSM-r.FontSize*seed.LineHeight)/2)*10)/10-seed.LineWidth, 0)
		r.PadInline = 8 - seed.LineWidth // controlPaddingHorizontalSM - lineWidth = 7
	case InputSizeLarge:
		r.Height = seed.ControlHeightLG // 40
		r.FontSize = seed.FontSizeLG
		r.Radius = seed.RadiusLG
		r.PadBlock = math.Max(math.Ceil(((seed.ControlHeightLG-r.FontSize*seed.LineHeight)/2)*10)/10-seed.LineWidth, 0)
		r.PadInline = 12 - seed.LineWidth // controlPaddingHorizontal - lineWidth = 11
	default: // medium
		r.Height = seed.ControlHeight // 32
		r.FontSize = seed.FontSize
		r.Radius = seed.Radius
		r.PadBlock = math.Max(math.Round(((seed.ControlHeight-r.FontSize*seed.LineHeight)/2)*10)/10-seed.LineWidth, 0)
		r.PadInline = seed.PaddingSM - seed.LineWidth // paddingSM - lineWidth = 11
	}
	r.ClearIconSize = r.FontSize
	r.RadiusSM = seed.RadiusSM
	r.DisabledColor = seed.ColorTextDisabled

	switch InputResolveVariant(props) {
	case InputVariantFilled:
		r.Bg = seed.ColorFillAlter // 官方 filled 底 colorFillAlter
	case InputVariantBorderless, InputVariantUnderlined:
		r.Bg = theme.RGBA(0, 0, 0, 0) // 官方 borderless/underlined 底透明
		if InputResolveVariant(props) == InputVariantUnderlined {
			r.Radius = 0
			r.PadBlock += seed.LineWidth // 无上下边框 → paddingBlock +1（官方 5）
		}
	}
	// Styles 覆盖。
	if props.Styles.RootBg != nil {
		if c := theme.Hex(*props.Styles.RootBg); c.A > 0 {
			r.Bg = c
		}
	}
	if props.Styles.RootBorder != nil {
		if c := theme.Hex(*props.Styles.RootBorder); c.A > 0 {
			r.Border = c
		}
	}
	if props.Styles.InputColor != nil {
		if c := theme.Hex(*props.Styles.InputColor); c.A > 0 {
			r.TextColor = c
		}
	}
	return r
}

// InputBorderColor picks the border color per status/variant.
func InputBorderColor(r InputResolved, props InputProps, variant InputVariant) theme.Color {
	if variant == InputVariantBorderless {
		return theme.RGBA(0, 0, 0, 0)
	}
	switch props.Status {
	case InputStatusError:
		return r.ErrorBorder
	case InputStatusWarning:
		return r.WarningBorder
	}
	return r.Border
}

// InputActiveShadowColor picks the focus ring color per status.
func InputActiveShadowColor(r InputResolved, props InputProps) theme.Color {
	switch props.Status {
	case InputStatusError:
		return r.ErrorActiveShadow
	case InputStatusWarning:
		return r.WarningActiveShadow
	}
	return r.ActiveShadow
}
