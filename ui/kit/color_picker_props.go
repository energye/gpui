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
	ColorPickerHex   ColorPickerFormat = "hex"
	ColorPickerRgb   ColorPickerFormat = "rgb"
	ColorPickerHsb   ColorPickerFormat = "hsb"
)

// ColorPickerProps configures one ColorPicker.
type ColorPickerProps struct {
	Value        ColorModelColor
	ValueSet     bool
	DefaultValue ColorModelColor
	DefaultSet   bool
	Disabled     bool
	DisabledAlpha bool
	AllowClear   bool
	ShowText     bool
	Format       ColorPickerFormat
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Presets      []ColorModelColor
	Open         bool
	OpenSet      bool
	Width        float64
	OnChange     func(ColorModelColor)
	OnOpenChange func(bool)
	TrackID      string
}

// DefaultColorPickerProps returns antd 6.5.1 aligned defaults.
func DefaultColorPickerProps() ColorPickerProps {
	return ColorPickerProps{
		Format: ColorPickerHex,
		Size:   InputSizeMedium,
		Width:  234,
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
