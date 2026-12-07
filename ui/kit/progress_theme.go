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

// progress_theme.go — Progress 几何/颜色（官方 prepareComponentToken verbatim）。
// defaultColor=colorInfo / remainingColor=colorFillSecondary / lineBorderRadius=100 /
// circleTextColor=colorText。

import (
	"github.com/energye/gpui/ui/theme"
)

// ProgressResolved carries progress colors + geometry.
type ProgressResolved struct {
	DefaultColor   theme.Color // colorInfo
	RemainingColor theme.Color // colorFillSecondary
	CircleTextColor theme.Color // colorText
	SuccessColor   theme.Color // colorSuccess
	ErrorColor     theme.Color // colorError
	BgContainer    theme.Color // colorBgContainer（active 扫光色）
	LineBorderRadius float64 // 100
	LineHeightMedium float64 // 8
	LineHeightSmall  float64 // 6
	FontSize       float64
}

// ResolveProgress resolves progress colors/geometry from the theme seed.
func ResolveProgress(seed theme.Tokens) ProgressResolved {
	return ProgressResolved{
		DefaultColor:     seed.ColorInfo,
		RemainingColor:   seed.ColorFillSecondary,
		CircleTextColor:  seed.ColorText,
		SuccessColor:     seed.ColorSuccess,
		ErrorColor:       seed.ColorError,
		BgContainer:      seed.ColorBgContainer,
		LineBorderRadius: 100,
		LineHeightMedium: 8,
		LineHeightSmall:  6,
		FontSize:         seed.FontSize,
	}
}

// progressBarColor resolves the filled bar color by status/stroke override.
func progressBarColor(r ProgressResolved, p ProgressProps) theme.Color {
	switch p.Status {
	case "success":
		return r.SuccessColor
	case "exception":
		return r.ErrorColor
	}
	if p.StrokeColor != "" {
		return theme.ParseCSSColor(p.StrokeColor)
	}
	return r.DefaultColor
}
