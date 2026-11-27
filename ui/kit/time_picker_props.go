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

// time_picker_props.go — TimePicker 配置面（官方 TimePickerProps，时/分/秒列）。

// TimePickerProps configures one TimePicker.
type TimePickerProps struct {
	Value        DateEngineDate
	ValueSet     bool
	DefaultValue DateEngineDate
	DefaultSet   bool
	Placeholder  string
	Format       string // 默认 HH:mm:ss
	Size         InputSize
	Variant      InputVariant
	VariantSet   bool
	Status       InputStatus
	Disabled     bool
	AllowClear   bool
	Open         bool
	OpenSet      bool
	Use12Hours   bool
	HourStep     int
	MinuteStep   int
	SecondStep   int
	ShowNow      bool
	DisabledTime func(now DateEngineDate) DateEngineDisabledTime
	Width        float64
	OnChange     func(DateEngineDate)
	OnOpenChange func(bool)
	OnClear      func()
	TrackID      string
}

// DefaultTimePickerProps returns antd 6.5.1 aligned defaults.
func DefaultTimePickerProps() TimePickerProps {
	return TimePickerProps{
		Size:       InputSizeMedium,
		Variant:    InputVariantOutlined,
		Format:     "HH:mm:ss",
		HourStep:   1,
		MinuteStep: 1,
		SecondStep: 1,
		Width:      200,
	}
}

// TimePickerStep returns a clamped step (>=1).
func TimePickerStep(v int) int {
	if v <= 0 {
		return 1
	}
	return v
}
