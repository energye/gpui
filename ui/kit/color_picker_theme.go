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

// color_picker_theme.go — ColorPicker 几何（官方 style/index.ts mergeToken verbatim）。
//
// 触发框几何不是 Input 几何：官方 `&-trigger` 是「色块 + paddingXXS-lineWidth
// 内边距 + lineWidth 边框」，色块尺寸按尺寸档取 controlHeightSM/XS/LG，
// 高度 = 色块 + 2*paddingXXS（K15：compact 21+8=29，default 24+8=32）。

import (
	"github.com/energye/gpui/ui/theme"
)

// ColorPickerResolved carries geometry for one ColorPicker panel.
type ColorPickerResolved struct {
	InputResolved               // 字号/圆角/边框色等复用 Input 解析
	TriggerBlock    float64     // 触发框色块边长（controlHeightSM/XS/LG 按档）
	PanelWidth      float64     // 234
	HandlerSize     float64     // 16
	HandlerSizeSM   float64     // 12
	PresetColorSize float64     // 24
	SliderHeight    float64     // 8
	PreviewSize     float64     // sliderHeight*2+marginSM=28
	PanelBg         theme.Color // colorBgElevated
}

// ResolveColorPicker resolves geometry from seed + props.
func ResolveColorPicker(seed theme.Tokens, props ColorPickerProps) ColorPickerResolved {
	base := ResolveInput(seed, InputProps{Size: props.Size, Disabled: props.Disabled})
	var block, minH float64
	switch props.Size {
	case InputSizeSmall:
		block, minH = seed.ControlHeightXS, seed.ControlHeightSM
	case InputSizeLarge:
		block, minH = seed.ControlHeight, seed.ControlHeightLG
	default:
		block, minH = seed.ControlHeightSM, seed.ControlHeight
	}
	pad := seed.PaddingXXS // paddingXXS-lineWidth + lineWidth 边框 = paddingXXS
	h := block + 2*pad
	if h < minH {
		h = minH
	}
	base.Height = h
	base.PadBlock = pad
	base.PadInline = pad
	return ColorPickerResolved{
		InputResolved:   base,
		TriggerBlock:    block,
		PanelWidth:      234,
		HandlerSize:     16,
		HandlerSizeSM:   12,
		PresetColorSize: 24,
		SliderHeight:    8,
		PreviewSize:     8*2 + seed.MarginSM,
		PanelBg:         seed.ColorBgElevated,
	}
}

// colorPickerIsGradient reports gradient mode (panel shows the stop editor).
func colorPickerIsGradient(props ColorPickerProps) bool {
	return props.Gradient && len(props.GradientStops) >= 2
}

// ColorPickerPanelHeight returns the panel height (saturation block + sliders
// + optional gradient stop editor row + preset / gradient-preset rows).
func ColorPickerPanelHeight(r ColorPickerResolved, props ColorPickerProps) float64 {
	rows := 2.0 // 色相 + 透明度
	if props.DisabledAlpha {
		rows = 1
	}
	h := 8 + (r.PanelWidth - 16) + rows*(r.SliderHeight+8) + 8
	if colorPickerIsGradient(props) {
		h += r.SliderHeight + 8
	}
	if len(props.Presets) > 0 {
		h += r.PresetColorSize + 8
	}
	if len(props.GradientPresets) > 0 {
		h += r.PresetColorSize + 8
	}
	return h
}
