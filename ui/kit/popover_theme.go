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

// popover_theme.go — Popover 几何/颜色（官方 6.5.1 popover/style 读数）。
//
// 官方读数（2026-11-28 styletruth 四主题）：
//   普通：innerPadding=12（固定）、titleMarginBottom=marginXS（8/4）、
//   radius=borderRadiusLG=8、titleMinWidth=177、行高 22/20；
//   线框：innerPadding 0、标题 padding=(controlHeight-fontHeight)/2 上下
//   （底再减 lineWidth）、横向 padding（16/8）、内容 padding=paddingSM×padding
//   （12×16 / 8×8）、标题底 1px colorSplit 分隔线、无 titleMarginBottom；
//   气泡距触发区 12，箭头盒 16×16。

import (
	"github.com/energye/gpui/ui/theme"
)

// PopoverResolved carries geometry + colors for one Popover bubble.
type PopoverResolved struct {
	TitleMinWidth     float64 // 177
	InnerPadding      float64 // 12（wireframe 0）
	TitleMarginBottom float64 // marginXS（wireframe 0）
	Radius            float64 // borderRadiusLG=8
	PadH              float64 // padding（Popconfirm 共享面沿用；Popover 普通档用 InnerPadding）
	TitleFontSize     float64
	ContentFontSize   float64
	LineHeight        float64
	// 线框专用内距（官方 titlePadding / innerContentPadding）。
	TitlePadTop    float64 // (controlHeight-fontHeight)/2
	TitlePadBottom float64 // 上距 - lineWidth
	TitlePadH      float64 // padding
	ContentPadV    float64 // paddingSM
	ContentPadH    float64 // padding
	BorderWidth    float64 // 线框标题底分隔线 1
	Bg             theme.Color
	TitleColor     theme.Color
	ContentColor   theme.Color
	Border         theme.Color
	ArrowSize      float64
}

// ResolvePopover resolves geometry + colors from seed + props.
func ResolvePopover(seed theme.Tokens, props PopoverProps) PopoverResolved {
	fontH := seed.FontSize * seed.LineHeight
	titlePadTop := (seed.ControlHeight - fontH) / 2
	r := PopoverResolved{
		TitleMinWidth:     177,
		InnerPadding:      12,
		TitleMarginBottom: seed.MarginXS,
		Radius:            seed.RadiusLG,
		PadH:              seed.Padding,
		TitleFontSize:     seed.FontSize,
		ContentFontSize:   seed.FontSize,
		LineHeight:        seed.LineHeight,
		TitlePadTop:       titlePadTop,
		TitlePadBottom:    titlePadTop - 1,
		TitlePadH:         seed.Padding,
		ContentPadV:       seed.PaddingSM,
		ContentPadH:       seed.Padding,
		BorderWidth:       1,
		Bg:                seed.ColorBgElevated,
		TitleColor:        seed.ColorTextHeading,
		ContentColor:      seed.ColorText,
		Border:            seed.ColorSplit,
		ArrowSize:         16,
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
