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

import (
	"math"

	"github.com/energye/gpui/ui/theme"
)

// ColorPickerResolved carries geometry for one ColorPicker panel.
type ColorPickerResolved struct {
	InputResolved               // 触发框复用 Input 几何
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
	if props.Size == InputSizeSmall {
		base.Height = math.Round(base.FontSize*seed.LineHeight) + 2*seed.LineWidth
	}
	r := ColorPickerResolved{
		InputResolved:   base,
		PanelWidth:      234,
		HandlerSize:     16,
		HandlerSizeSM:   12,
		PresetColorSize: 24,
		SliderHeight:    8,
		PreviewSize:     8*2 + seed.MarginSM,
		PanelBg:         seed.ColorBgElevated,
	}
	return r
}

// ColorPickerPanelHeight returns the panel height (saturation block + sliders
// + optional preset / gradient rows).
func ColorPickerPanelHeight(r ColorPickerResolved, props ColorPickerProps) float64 {
	h := (r.PanelWidth - 16) + (r.SliderHeight+8)*2 + 16
	if len(props.Presets) > 0 {
		h += r.PresetColorSize + 8
	}
	if len(props.GradientPresets) > 0 {
		h += r.PresetColorSize + 8
	}
	return h
}
