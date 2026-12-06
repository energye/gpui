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

// segmented_theme.go — Segmented 几何/颜色解析（官方 segmented/style/index.ts
// prepareComponentToken + genSegmentedStyle verbatim）。

import (
	"github.com/energye/gpui/ui/theme"
)

// SegmentedResolved carries the resolved geometry + colors for one Segmented.
type SegmentedResolved struct {
	// 几何（官方 genSegmentedStyle 尺寸档）。
	TrackPadding float64 // lineWidthBold=2
	LabelHeight  float64 // controlHeight - 2*trackPadding（28/20/36）
	PadH         float64 // segmentedPaddingHorizontal（11/7/11）
	FontSize     float64 // 14/14/16
	TrackRadius  float64 // 6/4/8
	ItemRadius   float64 // 4/2/6
	IconGap      float64 // marginSM/2 = 6
	OuterHeight  float64 // controlHeight（32/24/40）
	IconSize     float64 // fontSize（图标=字号）

	// 颜色（官方 prepareComponentToken verbatim）。
	TrackBg           theme.Color // colorBgLayout
	ItemColor         theme.Color // colorTextLabel（=colorTextSecondary）
	ItemHoverColor    theme.Color // colorText
	ItemHoverBg       theme.Color // colorFillSecondary
	ItemActiveBg      theme.Color // colorFill
	ItemSelectedBg    theme.Color // colorBgElevated
	ItemSelectedColor theme.Color // colorText
	DisabledColor     theme.Color // colorTextDisabled
}

// ResolveSegmented resolves geometry + colors from seed + props.
func ResolveSegmented(seed theme.Tokens, props SegmentedProps) SegmentedResolved {
	r := SegmentedResolved{
		TrackPadding:      seed.LineWidthBold, // lineWidthBold=2
		IconGap:           seed.MarginSM / 2,  // marginSM/2=6
		TrackBg:           seed.ColorBgLayout,
		ItemColor:         seed.ColorTextLabel,
		ItemHoverColor:    seed.ColorText,
		ItemHoverBg:       seed.ColorFillSecondary,
		ItemActiveBg:      seed.ColorFill,
		ItemSelectedBg:    seed.ColorBgElevated,
		ItemSelectedColor: seed.ColorText,
		DisabledColor:     seed.ColorTextDisabled,
	}
	tp2 := r.TrackPadding * 2
	switch props.Size {
	case SegmentedSizeSmall:
		r.OuterHeight = seed.ControlHeightSM // 24
		r.LabelHeight = seed.ControlHeightSM - tp2
		r.PadH = 8 - seed.LineWidth // controlPaddingHorizontalSM - lineWidth = 7
		r.FontSize = seed.FontSize  // sm 档不缩字号
		r.TrackRadius = seed.RadiusSM
		r.ItemRadius = seed.RadiusXS
	case SegmentedSizeLarge:
		r.OuterHeight = seed.ControlHeightLG // 40
		r.LabelHeight = seed.ControlHeightLG - tp2
		r.PadH = 12 - seed.LineWidth // controlPaddingHorizontal - lineWidth = 11
		r.FontSize = seed.FontSizeLG
		r.TrackRadius = seed.RadiusLG
		r.ItemRadius = seed.Radius
	default: // medium
		r.OuterHeight = seed.ControlHeight // 32
		r.LabelHeight = seed.ControlHeight - tp2
		r.PadH = 12 - seed.LineWidth // 11
		r.FontSize = seed.FontSize
		r.TrackRadius = seed.Radius
		r.ItemRadius = seed.RadiusSM
	}
	r.IconSize = r.FontSize

	// shape=round：胶囊圆角（track + item）。
	if props.Shape == SegmentedShapeRound {
		r.TrackRadius = 9999
		r.ItemRadius = 9999
	}

	// Styles 覆盖。
	if props.Styles.RootBg != nil {
		if c := theme.Hex(*props.Styles.RootBg); c.A > 0 {
			r.TrackBg = c
		}
	}
	if props.Styles.RootRadius != nil {
		r.TrackRadius = *props.Styles.RootRadius
	}
	if props.Styles.IconColor != nil {
		if c := theme.Hex(*props.Styles.IconColor); c.A > 0 {
			r.ItemColor = c
		}
	}
	if props.Styles.LabelColor != nil {
		if c := theme.Hex(*props.Styles.LabelColor); c.A > 0 {
			r.ItemColor = c
		}
	}
	return r
}

// SegmentedItemWidth measures one item's intrinsic width（label 文本宽 + 2×padH
// + 可选 icon；icon 后间距 marginSM/2 只对后继 label 生效，官方 &-icon + *）.
func SegmentedItemWidth(r SegmentedResolved, labelW float64, hasIcon bool) float64 {
	w := labelW + 2*r.PadH
	if hasIcon {
		w += r.IconSize
		if labelW > 0 {
			w += r.IconGap
		}
	}
	return w
}
