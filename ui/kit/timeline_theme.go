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

// ResolvedTimeline is the theme-resolved Timeline face（官方
// timeline/style/index.ts prepareComponentToken + genVerticalStyle）.
type ResolvedTimeline struct {
	DotSize           float64     // itemHeadSize=10
	TailWidth         float64     // lineWidthBold
	DotBorderWidth    float64     // dotBorderWidth（默认 lineWidthBold）
	TailColor         theme.Color // colorSplit
	ItemPaddingBottom float64     // padding×1.25=20
	ItemMinHeight     float64     // 官方 DOM 计算 minHeight=48（v6 head-span 24×2）
	ContentFontSize   float64     // fontSize
	ContentColor      theme.Color // colorText
	ContentGap        float64     // dot 列到内容（dot 10 + 16=26，alternate-gap 同值语义）
	LineHeight        float64
	PendingIconSize   float64 // 自定义 dot/icon 16
}

// ResolveTimeline merges props > theme seed.
func ResolveTimeline(seed theme.Tokens, _ TimelineProps) ResolvedTimeline {
	r := ResolvedTimeline{
		DotSize:           10, // itemHeadSize（mergeToken 固定值）
		TailWidth:         seed.LineWidthBold,
		DotBorderWidth:    seed.LineWidthBold,
		TailColor:         seed.ColorSplit,
		ItemPaddingBottom: seed.Padding * 1.25,
		ItemMinHeight:     48,
		ContentFontSize:   seed.FontSize,
		ContentColor:      seed.ColorText,
		ContentGap:        16,
		LineHeight:        seed.LineHeight,
		PendingIconSize:   seed.FontSize,
	}
	r.TailColor = theme.ComponentTokenColor(seed, "Timeline", "tailColor", r.TailColor)
	r.TailWidth = theme.ComponentTokenNumber(seed, "Timeline", "tailWidth", r.TailWidth)
	r.DotBorderWidth = theme.ComponentTokenNumber(seed, "Timeline", "dotBorderWidth", r.DotBorderWidth)
	r.DotSize = theme.ComponentTokenNumber(seed, "Timeline", "dotSize", r.DotSize)
	r.ItemPaddingBottom = theme.ComponentTokenNumber(seed, "Timeline", "itemPaddingBottom", r.ItemPaddingBottom)
	return r
}

// TimelineItemColor maps the preset color to the seed token（官方
// colorPrimary/colorError/colorSuccess/colorTextDisabled）.
func TimelineItemColor(seed theme.Tokens, color string) theme.Color {
	switch color {
	case TimelineColorRed:
		return seed.ColorError
	case TimelineColorGreen:
		return seed.ColorSuccess
	case TimelineColorGray:
		return seed.ColorTextDisabled
	default:
		return seed.ColorPrimary
	}
}

// TimelineVariant resolves the dot variant (default outlined).
func TimelineVariant(p TimelineProps) string {
	if p.Variant == "filled" {
		return "filled"
	}
	return "outlined"
}
