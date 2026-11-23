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

// tooltip_theme.go — Tooltip 几何/颜色（官方 tooltip/style/index.ts
// prepareComponentToken verbatim）。

import (
	"github.com/energye/gpui/ui/theme"
)

// TooltipResolved carries geometry + colors for one Tooltip bubble.
type TooltipResolved struct {
	MaxWidth   float64 // 250
	Radius     float64 // borderRadius=6
	PadH       float64 // paddingXS=8
	PadV       float64 // paddingXXS=4
	FontSize   float64 // fontSize=14
	ArrowSize  float64 // 箭头尺寸
	Bg         theme.Color // colorBgSpotlight
	Fg         theme.Color // colorTextLightSolid
}

// ResolveTooltip resolves geometry + colors from seed + props.
func ResolveTooltip(seed theme.Tokens, props TooltipProps) TooltipResolved {
	bg := seed.ColorBgSpotlight
	if props.Color != "" {
		if c := theme.Hex(props.Color); c.A > 0 {
			bg = c
		}
	}
	return TooltipResolved{
		MaxWidth:  250,
		Radius:    seed.Radius,
		PadH:      seed.PaddingXS,
		PadV:      seed.PaddingXXS,
		FontSize:  seed.FontSize,
		ArrowSize: 8,
		Bg:        bg,
		Fg:        seed.ColorTextLightSolid,
	}
}
