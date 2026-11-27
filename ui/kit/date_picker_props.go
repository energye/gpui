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

// date_picker_props.go — DatePicker 配置面（官方 DatePickerProps，日期面板形态）。

// DatePickerPicker selects the panel kind.
type DatePickerPicker string

const (
	DatePickerPickerDate    DatePickerPicker = "date"
	DatePickerPickerMonth   DatePickerPicker = "month"
	DatePickerPickerYear    DatePickerPicker = "year"
	DatePickerPickerWeek    DatePickerPicker = "week"
	DatePickerPickerQuarter DatePickerPicker = "quarter"
)

// DatePickerPreset is one shortcut entry (official presets).
// Value 单日期用第 1 项；区间用前 2 项；ValueFunc 优先。
type DatePickerPreset struct {
	Label     string
	Value     []DateEngineDate
	ValueFunc func() []DateEngineDate
}

// Resolve returns the preset dates.
func (p DatePickerPreset) Resolve() []DateEngineDate {
	if p.ValueFunc != nil {
		return p.ValueFunc()
	}
	return p.Value
}

// DatePickerProps configures one DatePicker.
type DatePickerProps struct {
	Picker           DatePickerPicker
	PickerSet        bool
	Mode             DatePickerPicker // 受控视图（date/month/year）
	ModeSet          bool
	NeedConfirm      bool // showTime 下是否需「确定」（默认 true）
	NeedConfirmSet   bool
	Value            DateEngineDate
	ValueSet         bool
	DefaultValue     DateEngineDate
	DefaultSet       bool
	Placeholder      string
	Locale           string // 组件级 locale 覆盖（空=scope locale）
	Mask             string // 键入掩码（9=数字、其余为占位字面量，官方 mask）
	Format           string // 显示格式（默认按 picker/showTime 派生）
	ShowTime         bool   // 日期+时间联合面板（官方 showTime）
	TimeFormat       string // showTime 时间列格式（默认 HH:mm:ss）
	DisabledTime     func(now DateEngineDate) DateEngineDisabledTime
	Size             InputSize
	Variant          InputVariant
	VariantSet       bool
	Status           InputStatus
	Disabled         bool
	AllowClear       bool
	Open             bool
	OpenSet          bool
	Width            float64
	MinDate          *DateEngineDate
	MaxDate          *DateEngineDate
	DisabledDate     func(DateEngineDate) bool
	OnChange         func(DateEngineDate)
	OnOpenChange     func(bool)
	OnClear          func()
	OnOk             func(value DateEngineDate)
	Presets          []DatePickerPreset
	Multiple         bool // 多日期选择（官方 multiple）
	ValueMultiple    []DateEngineDate
	ValueMultipleSet bool
	DefaultMultiple  []DateEngineDate
	MaxTagCount      int
	OnChangeMultiple func(dates []DateEngineDate)
	// OnPanelChange fires after header navigation with the new panel month
	// (official onPanelChange(value, mode) 的 value 面；mode 参数待面板族落地).
	OnPanelChange func(view DateEngineDate, mode DatePickerPicker)
	TrackID       string
}

// DefaultDatePickerProps returns antd 6.5.1 aligned defaults.
func DefaultDatePickerProps() DatePickerProps {
	return DefaultDatePickerProps2()
}

// DefaultDatePickerProps2 is the real default constructor (kept distinct to
// avoid clashing with any future overloads).
func DefaultDatePickerProps2() DatePickerProps {
	return DatePickerProps{
		Picker:  DatePickerPickerDate,
		Size:    InputSizeMedium,
		Variant: InputVariantOutlined,
		Width:   200,
	}
}

// DatePickerPickerKind resolves the effective picker kind.
func DatePickerPickerKind(p DatePickerProps) DatePickerPicker {
	if p.PickerSet && p.Picker != "" {
		return p.Picker
	}
	if p.Picker != "" {
		return p.Picker
	}
	return DatePickerPickerDate
}

// DatePickerNeedConfirm reports whether showTime requires the OK footer
// (official default true).
func DatePickerNeedConfirm(p DatePickerProps) bool {
	if p.NeedConfirmSet {
		return p.NeedConfirm
	}
	return true
}

// DatePickerIsDateDisabled applies min/max + custom disabledDate.
func DatePickerIsDateDisabled(p DatePickerProps, d DateEngineDate) bool {
	if p.MinDate != nil && compareDate(d, *p.MinDate) < 0 {
		return true
	}
	if p.MaxDate != nil && compareDate(d, *p.MaxDate) > 0 {
		return true
	}
	if p.DisabledDate != nil && p.DisabledDate(d) {
		return true
	}
	return false
}

// compareDate compares two dates by Y/M/D (std engine).
func compareDate(a, b DateEngineDate) int {
	return DefaultDateEngineGenerateConfig().Compare(a, b)
}

type DatePickerRangeProps struct {
	Value         [2]DateEngineDate
	ValueSet      bool
	DefaultValue  [2]DateEngineDate
	DefaultSet    bool
	Placeholder   [2]string
	Format        string
	Size          InputSize
	Variant       InputVariant
	VariantSet    bool
	Status        InputStatus
	Disabled      bool
	AllowClear    bool
	Open          bool
	OpenSet       bool
	Width         float64
	MinDate       *DateEngineDate
	MaxDate       *DateEngineDate
	DisabledDate  func(DateEngineDate) bool
	Order         bool // true=端点按时间升序（默认）；false=保持点击顺序
	OrderSet      bool
	ActiveBar     bool // 活动端下划线（默认 true）
	ActiveBarSet  bool
	ShowTime      bool   // 区间+时间联合面板（官方 range showTime）
	TimeFormat    string // 默认 HH:mm:ss
	DisabledTime  func(now DateEngineDate) DateEngineDisabledTime
	OnChangeRange func(start, end DateEngineDate)
	OnOpenChange  func(bool)
	OnClear       func()
	Presets       []DatePickerPreset
	TrackID       string
}

// DefaultDatePickerRangeProps returns antd aligned defaults.
func DefaultDatePickerRangeProps() DatePickerRangeProps {
	return DatePickerRangeProps{
		Size:    InputSizeMedium,
		Variant: InputVariantOutlined,
		Width:   306,
	}
}
