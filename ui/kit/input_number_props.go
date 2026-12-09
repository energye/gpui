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

// input_number_props.go — InputNumber 配置面（官方 InputNumberProps）。

// InputNumberFormatterInfo mirrors the official formatter info argument.
type InputNumberFormatterInfo struct {
	UserTyping bool
	Input      string
}

// InputNumberProps configures one InputNumber.
type InputNumberProps struct {
	Value        float64
	ValueSet     bool
	DefaultValue float64
	DefaultSet   bool
	// AddonBefore/AddonAfter deprecated→Space.Compact（官方仍渲染：与数字框
	// 贴边拼、共享边框；桌面用 Space.Compact 等价复用，文本等价）。
	AddonBefore string
	AddonAfter  string
	// StringMode carries the value as an exact decimal string instead of
	// float64 (official stringMode): large / high-precision numbers keep their
	// digits and step/clamp/precision run on decimal strings (no float round-
	// trip). When StringMode is on, ValueStr/ValueStrSet/DefaultValueStr and
	// OnChangeStr take over; OnChange(float64) is not used.
	StringMode      bool
	ValueStr        string
	ValueStrSet     bool
	DefaultValueStr string
	DefaultStrSet   bool
	Min             float64
	MinSet          bool
	Max             float64
	MaxSet          bool
	Step            float64
	StepSet         bool
	Precision       int
	PrecisionSet    bool
	Controls        bool
	ControlsSet     bool
	// Keyboard enables ↑/↓ step while focused (official keyboard, default true).
	Keyboard bool
	// ChangeOnWheel steps with the mouse wheel over the input (official
	// changeOnWheel); the wheel is consumed so the page does not scroll.
	ChangeOnWheel bool
	// ChangeOnBlur fires onChange on blur (official changeOnBlur, default
	// true): typing updates the internal value, blur clamps/formats and
	// notifies once when changed.
	ChangeOnBlur bool
	// Mode selects the official spinner visual mode ("spinner"; empty=default).
	Mode string
	// FormatterParser mirror the official formatter/parser (display/parse);
	// Formatter receives the userTyping/input info (official formatter info).
	Formatter   func(float64, InputNumberFormatterInfo) string
	Parser      func(string) float64
	Disabled    bool
	ReadOnly    bool
	Placeholder string
	Size        InputSize
	Variant     InputVariant
	VariantSet  bool
	// Bordered is the deprecated official alias; BorderedSet distinguishes
	// unset from explicit false (false → borderless variant).
	Bordered         bool
	BorderedSet      bool
	Status           InputStatus
	Prefix           string
	Suffix           string
	DecimalSeparator string
	Width            float64
	OnChange         func(float64)
	// OnChangeStr receives the exact decimal string in StringMode.
	OnChangeStr  func(string)
	OnStep       func(float64, int, string) // value, offset, emitter
	OnPressEnter func()                     // official onPressEnter
	TrackID      string
}

// DefaultInputNumberProps returns antd 6.5.1 aligned defaults.
func DefaultInputNumberProps() InputNumberProps {
	return InputNumberProps{
		Step:         1,
		StepSet:      false,
		Controls:     true,
		Keyboard:     true,
		ChangeOnBlur: true,
		Width:        90,
		Size:         InputSizeMedium,
		Variant:      InputVariantOutlined,
	}
}

// InputNumberStep returns the effective step (default 1).
func InputNumberStep(p InputNumberProps) float64 {
	if p.StepSet && p.Step != 0 {
		return p.Step
	}
	if p.Step != 0 {
		return p.Step
	}
	return 1
}

// InputNumberClamp clamps v into [min,max] then applies precision.
func InputNumberClamp(p InputNumberProps, v float64) float64 {
	if p.MinSet && v < p.Min {
		v = p.Min
	}
	if p.MaxSet && v > p.Max {
		v = p.Max
	}
	if p.PrecisionSet && p.Precision >= 0 {
		v = roundToPrecision(v, p.Precision)
	}
	return v
}
