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

import (
	"strconv"

	"github.com/energye/gpui/ui/theme"
)

// ResolvedBadge is the theme-resolved Badge appearance face（官方
// style/index.ts prepareToken/prepareComponentToken + genSharedBadgeStyle）。
type ResolvedBadge struct {
	Mode            string // count | dot | status | hidden
	Status          string
	ColorKind       string // default | preset | custom | status
	OverflowText    string // 封顶显示文本（"99+"）；空=非封顶
	IndicatorHeight float64
	DotSize         float64
	StatusSize      float64
	FontSize        float64
	FontWeight      float64
	Bg              theme.Color
	TextColor       theme.Color
	ShadowColor     theme.Color
	ShadowSize      float64
	Radius          float64
	PaddingInline   float64
	MultipleWords   bool
	Processing      bool
	Offset          [2]float64
}

// badgeOverflowDefault is the official overflowCount default.
const badgeOverflowDefault = 99

// badgeStatusColor maps status → dot color (genSharedBadgeStyle -status-*).
func badgeStatusColor(t theme.Tokens, status string) (theme.Color, bool) {
	switch status {
	case "success":
		return t.ColorSuccess, true
	case "processing":
		return t.ColorInfo, true
	case "default":
		return t.ColorTextPlaceholder, true
	case "error":
		return t.ColorError, true
	case "warning":
		return t.ColorWarning, true
	}
	return theme.Color{}, false
}

// ResolveBadge merges props > color rules > theme seed.
func ResolveBadge(seed theme.Tokens, p BadgeProps) ResolvedBadge {
	r := ResolvedBadge{
		IndicatorHeight: float64(int(seed.FontSize*seed.LineHeight+0.5)) - 2*seed.LineWidth,
		DotSize:         seed.FontSizeSM / 2,
		StatusSize:      seed.FontSizeSM / 2,
		FontSize:        seed.FontSizeSM,
		FontWeight:      400,                   // textFontWeight normal
		TextColor:       theme.Hex("#ffffff"),  // colorTextLightSolid
		ShadowColor:     seed.ColorBgContainer, // colorBorderBg
		ShadowSize:      seed.LineWidth,
		PaddingInline:   seed.PaddingXS,
		ColorKind:       "default",
		Offset:          p.Offset,
	}
	if p.Size == BadgeSmall {
		r.IndicatorHeight = seed.FontSize // indicatorHeightSM = fontSize
	}
	r.Radius = r.IndicatorHeight / 2

	// 默认徽标色 = colorError（prepareToken badgeColor）。
	r.Bg = seed.ColorError

	// color rules: preset → darkColor(pal[5]); custom → hex.
	if p.Color != "" {
		if base, ok := theme.PresetBaseColors[p.Color]; ok {
			r.ColorKind = "preset"
			pal := theme.GeneratePalette(theme.Hex(base), false)
			r.Bg = pal[5]
		} else {
			r.ColorKind = "custom"
			r.Bg = theme.ParseCSSColor(p.Color)
		}
	}

	switch {
	case p.Status != "":
		r.Mode = "status"
		r.Status = p.Status
		r.ColorKind = "status"
		if c, ok := badgeStatusColor(seed, p.Status); ok {
			r.Bg = c
		}
		r.Processing = p.Status == "processing"
	case p.Color != "" && p.Text != "":
		// colorful 形态：color+text → 色点+文本（官方 ant-badge-status-dot）。
		r.Mode = "status"
	case p.Dot:
		r.Mode = "dot"
	case p.CountWidget != nil:
		r.Mode = "count"
		r.MultipleWords = true
	case p.CountSet:
		if p.Count == 0 && !p.ShowZero {
			r.Mode = "hidden"
		} else {
			r.Mode = "count"
			overflow := p.OverflowCount
			if overflow <= 0 {
				overflow = badgeOverflowDefault
			}
			if p.Count > overflow {
				r.OverflowText = strconv.Itoa(overflow) + "+"
				r.MultipleWords = true
			} else {
				r.OverflowText = strconv.Itoa(p.Count)
				r.MultipleWords = len(r.OverflowText) > 1
			}
		}
	default:
		r.Mode = "hidden"
	}

	if p.Styles.IndicatorBg != nil {
		r.Bg = *p.Styles.IndicatorBg
	}
	if p.Styles.IndicatorColor != nil {
		r.TextColor = *p.Styles.IndicatorColor
	}
	heightKey := "indicatorHeight"
	if p.Size == BadgeSmall {
		heightKey = "indicatorHeightSM"
	}
	r.IndicatorHeight = theme.ComponentTokenNumber(seed, "Badge", heightKey, r.IndicatorHeight)
	r.DotSize = theme.ComponentTokenNumber(seed, "Badge", "dotSize", r.DotSize)
	r.StatusSize = theme.ComponentTokenNumber(seed, "Badge", "statusSize", r.StatusSize)
	fontKey := "textFontSize"
	if p.Size == BadgeSmall {
		fontKey = "textFontSizeSM"
	}
	r.FontSize = theme.ComponentTokenNumber(seed, "Badge", fontKey, r.FontSize)
	r.FontWeight = theme.ComponentTokenNumber(seed, "Badge", "textFontWeight", r.FontWeight)
	return r
}

// ResolvedRibbon is the Badge.Ribbon appearance face（style/ribbon.ts）。
type ResolvedRibbon struct {
	Bg          theme.Color
	TextColor   theme.Color
	CornerColor theme.Color
	Placement   string
	Height      float64 // badgeFontHeight = fontHeight
	PaddingH    float64 // paddingXS
	Radius      float64 // borderRadiusSM
	Offset      float64 // badgeRibbonOffset = marginXS
	ColorKind   string
}

// ResolveRibbon merges props > preset/custom > theme seed.
func ResolveRibbon(seed theme.Tokens, p RibbonProps) ResolvedRibbon {
	r := ResolvedRibbon{
		Bg:        seed.ColorPrimary,
		TextColor: theme.Hex("#ffffff"),
		Placement: "end",
		Height:    seed.FontHeight,
		PaddingH:  seed.PaddingXS,
		Radius:    seed.RadiusSM,
		Offset:    seed.MarginXS,
		ColorKind: "default",
	}
	if p.Placement == "start" {
		r.Placement = "start"
	}
	if p.Color != "" {
		if base, ok := theme.PresetBaseColors[p.Color]; ok {
			r.ColorKind = "preset"
			pal := theme.GeneratePalette(theme.Hex(base), false)
			r.Bg = pal[5]
		} else {
			r.ColorKind = "custom"
			r.Bg = theme.ParseCSSColor(p.Color)
		}
	}
	// corner = brightness(75%) of ribbon color（官方 filter）.
	r.CornerColor = theme.Color{R: r.Bg.R * 0.75, G: r.Bg.G * 0.75, B: r.Bg.B * 0.75, A: r.Bg.A}
	return r
}
