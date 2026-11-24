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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// ResolvedCheckbox is the theme-resolved Checkbox face（官方
// checkbox/style/index.ts genCheckboxStyle verbatim）.
type ResolvedCheckbox struct {
	// Size=controlInteractiveSize=controlHeight/2=16；Radius=borderRadiusSM.
	Size   float64
	Radius float64
	// 边框：lineWidth colorBorder；hover 边框 colorPrimary（未选/半选）.
	LineWidth      float64
	BoxBg          theme.Color // colorBgContainer
	BoxBorder      theme.Color // colorBorder
	BoxBorderHover theme.Color // colorPrimary
	// 勾选：bg/border colorPrimary；hover bg colorPrimaryHover + 边透明.
	BoxBgChecked      theme.Color
	BoxBgCheckedHover theme.Color
	// 勾笔：lineWidthBold colorWhite；disabled colorTextDisabled.
	LineWidthBold    float64
	CheckColor       theme.Color
	CheckDisabledCol theme.Color
	// 半选方块：fontSizeLG/2，bg colorPrimary（disabled colorTextDisabled）.
	IndeterminateSize        float64
	IndeterminateColor       theme.Color
	IndeterminateDisabledCol theme.Color
	// 失效盒：colorBgContainerDisabled + colorBorder 边.
	BoxBgDisabled theme.Color
	// 文案：colorText；disabled colorTextDisabled；两侧 paddingXS.
	LabelColor         theme.Color
	LabelColorDisabled theme.Color
	LabelPad           float64
	TextFontSize       float64
	// Group 列距 marginXS.
	GroupGap float64
}

// ResolveCheckbox merges props > theme seed（官方 genCheckboxStyle 值源）.
func ResolveCheckbox(seed theme.Tokens, p CheckboxProps) ResolvedCheckbox {
	r := ResolvedCheckbox{
		Size:                     seed.ControlInteractiveSize,
		Radius:                   seed.RadiusSM,
		LineWidth:                seed.LineWidth,
		LineWidthBold:            seed.LineWidthBold,
		BoxBg:                    seed.ColorBgContainer,
		BoxBorder:                seed.ColorBorder,
		BoxBorderHover:           seed.ColorPrimary,
		BoxBgChecked:             seed.ColorPrimary,
		BoxBgCheckedHover:        seed.ColorPrimaryHover,
		CheckColor:               seed.ColorWhite,
		CheckDisabledCol:         seed.ColorTextDisabled,
		IndeterminateSize:        seed.FontSizeLG / 2,
		IndeterminateColor:       seed.ColorPrimary,
		IndeterminateDisabledCol: seed.ColorTextDisabled,
		BoxBgDisabled:            seed.ColorBgContainerDisabled,
		LabelColor:               seed.ColorText,
		LabelColorDisabled:       seed.ColorTextDisabled,
		LabelPad:                 seed.PaddingXS,
		TextFontSize:             seed.FontSize,
		GroupGap:                 seed.MarginXS,
	}
	if p.Styles.BoxBg != nil {
		r.BoxBg = *p.Styles.BoxBg
	}
	if p.Styles.BoxBorderColor != nil {
		r.BoxBorder = *p.Styles.BoxBorderColor
	}
	if p.Styles.LabelColor != nil {
		r.LabelColor = *p.Styles.LabelColor
	}
	return r
}

// checkboxWrapSize reports the wrapper edges（官方 inline-flex baseline：
// 文本行盒 22 与盒 16 取大；无文案=盒高）.
func checkboxWrapSize(seed theme.Tokens, face Face, r ResolvedCheckbox, label string) (float64, float64) {
	lineH := seed.FontSize * seed.LineHeight
	w := r.Size
	h := r.Size
	if label != "" {
		lb := prim.NewLabel(prim.LabelProps{
			Text:  label,
			Style: prim.TextStyle{FontSize: r.TextFontSize, Weight: 400, LineMult: seed.LineHeight},
			Seed:  seed,
			Face:  face,
		})
		w += r.LabelPad*2 + lb.MeasureWidth(label)
		if lineH > h {
			h = lineH
		}
	}
	return w, h
}

// CheckMarkSegs returns the check stroke segments（官方 ::after L 形旋转
// 45° 的视觉等价折线：短臂+长臂，比例锚定 ::after w=5/14s h=8/14s）.
func CheckMarkSegs(size float64) [4]float64 {
	k := size / 16
	// 短臂 (4.6,8.4)→(7.1,10.9)，长臂 (7.1,10.9)→(12.4,5.6)。
	return [4]float64{4.6 * k, 8.4 * k, 12.4 * k, 5.6 * k}
}
