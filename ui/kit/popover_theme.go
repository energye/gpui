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

// popover_theme.go — Popover 几何/颜色（官方 popover/style/index.ts
// prepareComponentToken verbatim）。

import (
	"github.com/energye/gpui/ui/theme"
)

// PopoverResolved carries geometry + colors for one Popover bubble.
type PopoverResolved struct {
	TitleMinWidth    float64 // 177
	InnerPadding     float64 // wireframe?0:12
	TitleMarginBottom float64 // wireframe?0:marginXS=8
	Radius           float64 // borderRadiusLG=8
	PadH             float64 // padding=16
	TitleFontSize    float64
	ContentFontSize  float64
	Bg               theme.Color // colorBgElevated
	TitleColor       theme.Color // colorTextHeading
	ContentColor     theme.Color // colorText
	Border           theme.Color // colorSplit（wireframe 分隔线）
	Shadow           theme.Color
}

// ResolvePopover resolves geometry + colors from seed + props.
func ResolvePopover(seed theme.Tokens, props PopoverProps) PopoverResolved {
	r := PopoverResolved{
		TitleMinWidth:     177,
		InnerPadding:      12,
		TitleMarginBottom: seed.MarginXS,
		Radius:            seed.RadiusLG,
		PadH:              seed.Padding,
		TitleFontSize:     seed.FontSize,
		ContentFontSize:   seed.FontSize,
		Bg:                seed.ColorBgElevated,
		TitleColor:        seed.ColorTextHeading,
		ContentColor:      seed.ColorText,
		Border:            seed.ColorSplit,
		Shadow:            seed.ColorShadow,
	}
	if props.Wireframe {
		r.InnerPadding = 0
		r.TitleMarginBottom = 0
	}
	if props.Color != "" {
		if c := theme.Hex(props.Color); c.A > 0 {
			r.Bg = c
		}
	}
	return r
}
