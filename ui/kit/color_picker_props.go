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

// color_picker_props.go — ColorPicker 配置面（官方 ColorPickerProps）。

// ColorPickerFormat selects the value text format.
type ColorPickerFormat string

const (
	ColorPickerHex ColorPickerFormat = "hex"
	ColorPickerRgb ColorPickerFormat = "rgb"
	ColorPickerHsb ColorPickerFormat = "hsb"
)

// ColorPickerProps configures one ColorPicker.
type ColorPickerProps struct {
	Value         ColorModelColor
	ValueSet      bool
	DefaultValue  ColorModelColor
	DefaultSet    bool
	Disabled      bool
	DisabledAlpha bool
	AllowClear    bool
	ShowText      bool
	Format        ColorPickerFormat
	Size          InputSize
	Variant       InputVariant
	VariantSet    bool
	Status        InputStatus
	Presets       []ColorModelColor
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
	OnOpenChange     func(bool)
	OnClear          func()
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
	Locale  string
	Presets string
	Clear   string
}

// ResolveColorPickerLocale returns en defaults with zh-CN overrides.
func ResolveColorPickerLocale(locale string) ColorPickerLocaleText {
	l := ColorPickerLocaleText{Locale: "en_US", Presets: "Presets", Clear: "Clear"}
	if len(locale) >= 2 && (locale[0] == 'z' || locale[0] == 'Z') {
		l.Locale = "zh_CN"
		l.Presets = "预设"
		l.Clear = "清除"
	}
	return l
}
