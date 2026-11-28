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

// tooltip_theme.go — Tooltip 几何/颜色（官方 6.5.1 tooltip/style + DOM 读数）。
//
// 官方读数（2026-11-28 styletruth 四主题）：
//   padding = paddingSM/2（纵）× paddingXS（横）→ 6/8（default）、4/4（compact）；
//   minHeight = controlHeight（32/28）；radius = borderRadius（6）；
//   fontSize = 14/12、lineHeight = 1.5714/1.6667；箭头盒 16×16；
//   气泡与触发区间距 12（overlay.Resolve 默认 Gap）；bg = colorBgSpotlight
//   （default rgba(0,0,0,0.85) / dark #424242）；自定义 color 时文字按
//   antd util.ts 亮度规则取 #FFF/#000（luminance<0.5 → 白）。

import (
	"github.com/energye/gpui/ui/theme"
)

// TooltipResolved carries geometry + colors for one Tooltip bubble.
type TooltipResolved struct {
	MaxWidth  float64     // 250
	Radius    float64     // borderRadius=6
	PadH      float64     // paddingXS=8/4
	PadV      float64     // paddingSM/2=6/4
	FontSize  float64     // fontSize=14/12
	MinHeight float64     // controlHeight=32/28
	ArrowSize float64     // 箭头盒 16×16
	Bg        theme.Color // colorBgSpotlight（color 覆盖）
	Fg        theme.Color // colorTextLightSolid（自定义 color 按亮度）
}

// ResolveTooltip resolves geometry + colors from seed + props.
func ResolveTooltip(seed theme.Tokens, props TooltipProps) TooltipResolved {
	bg := seed.ColorBgSpotlight
	fg := seed.ColorTextLightSolid
	if props.Color != "" {
		if c := theme.Hex(props.Color); c.A > 0 {
			bg = c
			luminance := 0.299*c.R + 0.587*c.G + 0.114*c.B
			if luminance < 0.5 {
				fg = theme.RGBA(255, 255, 255, 1)
			} else {
				fg = theme.RGBA(0, 0, 0, 1)
			}
		}
	}
	return TooltipResolved{
		MaxWidth:  250,
		Radius:    seed.Radius,
		PadH:      seed.PaddingXS,
		PadV:      seed.PaddingSM / 2,
		FontSize:  seed.FontSize,
		MinHeight: seed.ControlHeight,
		ArrowSize: 16,
		Bg:        bg,
		Fg:        fg,
	}
}
