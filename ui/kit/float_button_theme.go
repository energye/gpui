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

// float_button_theme.go — FloatButton 几何/颜色解析（官方 style/index.ts
// mergeToken + style/button.ts + style/group.ts verbatim）。

import (
	"github.com/energye/gpui/ui/theme"
)

// FloatButtonResolved carries geometry + colors for one FloatButton.
type FloatButtonResolved struct {
	Size       float64 // floatButtonSize = controlHeightLG = 40
	IconSize   float64 // floatButtonIconSize = fontSizeIcon*1.5 = 18
	PadY       float64 // paddingXXS = 4（上下）
	Gap        float64 // paddingXXS/2 = 2（icon↔content）
	Radius     float64 // circle: size/2；square: borderRadius=6
	InsetEnd   float64 // floatButtonInsetInlineEnd = marginLG = 24
	InsetBlock float64 // floatButtonInsetBlockEnd = marginXXL = 48
	ContentFont float64 // fontSizeSM = 12

	// 颜色。
	Bg          theme.Color // default: colorBgElevated；primary: colorPrimary
	Fg          theme.Color // default: colorText；primary: colorTextLightSolid
	HoverBg     theme.Color
	HoverFg     theme.Color
	DisabledBg  theme.Color
	DisabledFg  theme.Color
	Shadow      theme.Color
}

// ResolveFloatButton resolves geometry + colors from seed + props.
func ResolveFloatButton(seed theme.Tokens, props FloatButtonProps) FloatButtonResolved {
	r := FloatButtonResolved{
		Size:        seed.ControlHeightLG,               // 40
		IconSize:    seed.FontSizeIcon * 1.5,            // 18
		PadY:        seed.PaddingXXS,                    // 4
		Gap:         seed.PaddingXXS / 2,                // 2
		InsetEnd:    seed.MarginLG,                      // 24
		InsetBlock:  seed.MarginXXL,                     // 48
		ContentFont: seed.FontSizeSM,                    // 12
		Shadow:      seed.ColorShadow,
	}
	if props.Shape == FloatButtonShapeCircle {
		r.Radius = r.Size / 2
	} else {
		r.Radius = seed.Radius // borderRadius=6
	}
	if props.Type == FloatButtonTypePrimary {
		r.Bg = seed.ColorPrimary
		r.Fg = seed.ColorTextLightSolid
		r.HoverBg = seed.ColorPrimaryHover
		r.HoverFg = seed.ColorTextLightSolid
	} else {
		r.Bg = seed.ColorBgElevated
		r.Fg = seed.ColorText
		r.HoverBg = seed.ColorBgElevated
		r.HoverFg = seed.ColorPrimary
	}
	r.DisabledBg = seed.ColorBgContainerDisabled
	r.DisabledFg = seed.ColorTextDisabled
	return r
}
