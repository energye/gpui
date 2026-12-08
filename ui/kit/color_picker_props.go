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

import "strings"

// color_picker_props.go — ColorPicker 配置面（官方 ColorPickerProps）。

// ColorPickerFormat selects the value text format.
type ColorPickerFormat string

const (
	ColorPickerHex ColorPickerFormat = "hex"
	ColorPickerRgb ColorPickerFormat = "rgb"
	ColorPickerHsb ColorPickerFormat = "hsb"
)

// ColorPickerMode selects the panel editing mode (official mode: single /
// gradient)。Mode 单值=只允许该模式；ModeOptions 多值=显示面板 Segmented。
const (
	ColorPickerModeSingle   = "single"
	ColorPickerModeGradient = "gradient"
)

// ColorPickerProps configures one ColorPicker.
type ColorPickerProps struct {
	Value          ColorModelColor
	ValueSet       bool
	DefaultValue   ColorModelColor
	DefaultSet     bool
	Disabled       bool
	DisabledAlpha  bool
	DisabledFormat bool
	AllowClear     bool
	ShowText       bool
	Format         ColorPickerFormat
	Size           InputSize
	Variant        InputVariant
	VariantSet     bool
	Status         InputStatus
	Presets        []ColorModelColor
	// Mode/ModeOptions：官方 mode；ModeOptions 多值显示 Segmented（单色/渐变）。
	Mode        string
	ModeOptions []string
	// Gradient/Stops：线性渐变值（line-gradient 基本形态，两段；90deg）。
	Gradient         bool
	GradientStops    []ColorModelStop
	GradientStopsSet bool
	// GradientPresets：渐变预设（每项一段渐变）。
	GradientPresets [][]ColorModelStop
	// Locale：组件级 locale 覆盖（空=scope）。
	Locale           string
	OnChangeGradient func(stops []ColorModelStop)
	Open             bool
	OpenSet          bool
	Width            float64 // 触发框宽覆盖；0=按内容自适应（官方 inline-flex 语义）
	OnChange         func(ColorModelColor)
	// OnChangeComplete：交互完成（取色点击/渐变拖动结束）触发一次，携带
	// 当前聚合值（单色或渐变 stops），官方 onChangeComplete 语义。
	OnChangeComplete func(ColorModelValue)
	OnOpenChange     func(bool)
	OnClear          func()
	OnFormatChange   func(ColorPickerFormat)
	TrackID          string
}

// DefaultColorPickerProps returns antd 6.5.1 aligned defaults.
func DefaultColorPickerProps() ColorPickerProps {
	return ColorPickerProps{
		Format: ColorPickerHex,
		Size:   InputSizeMedium,
	}
}

// ColorPickerFormatString renders the value text in the chosen format.
func ColorPickerFormatString(c ColorModelColor, f ColorPickerFormat) string {
	switch f {
	case ColorPickerRgb:
		return c.ToRgbString()
	case ColorPickerHsb:
		return c.ToHsbString()
	default:
		return c.ToHexString()
	}
}

// ColorPickerLocaleText carries component copy (官方 locale).
type ColorPickerLocaleText struct {
	Locale        string
	Presets       string
	Clear         string
	SingleColor   string
	GradientColor string
}

// ResolveColorPickerLocale pulls copy from the unified locale packs; "Presets"
// is a kit section title (official panel exposes no such locale key).
func ResolveColorPickerLocale(locale string) ColorPickerLocaleText {
	lang := normalizeLocale(locale)
	return ColorPickerLocaleText{
		Locale:        strings.ReplaceAll(lang, "-", "_"),
		Presets:       LocaleText(lang, "ColorPicker.presets"),
		Clear:         LocaleText(lang, "DatePicker.lang.clear"),
		SingleColor:   LocaleText(lang, "ColorPicker.singleColor"),
		GradientColor: LocaleText(lang, "ColorPicker.gradientColor"),
	}
}

// ColorPickerNextFormat cycles HEX→HSB→RGB (官方 format 下拉的选项集合；
// 面板以点击循环替代下拉，见 DIFF-008).
func ColorPickerNextFormat(f ColorPickerFormat) ColorPickerFormat {
	switch f {
	case ColorPickerHsb:
		return ColorPickerRgb
	case ColorPickerRgb:
		return ColorPickerHex
	default:
		return ColorPickerHsb
	}
}
