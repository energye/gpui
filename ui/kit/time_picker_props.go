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
	Format       string // 空=按 Use12Hours 取默认（HH:mm:ss / h:mm:ss a）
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
	// NeedConfirm：true=列选只更新草稿，需「确定」页脚提交（官方 needConfirm）。
	NeedConfirm    bool
	NeedConfirmSet bool
	// RenderExtraFooter：面板底部自定义插槽（组件树，占一行 28）。
	RenderExtraFooter Widget
	// Locale：组件级 locale 覆盖（空=scope）。
	Locale string
	// HideDisabledOptions 隐藏禁用列值（官方 hideDisabledOptions）。
	HideDisabledOptions bool
	// ChangeOnScroll 滚轮滚动即改值（官方 changeOnScroll）。
	ChangeOnScroll bool
	// Prefix 触发框前缀（图标名或文本）。
	Prefix       string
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
		HourStep:   1,
		MinuteStep: 1,
		SecondStep: 1,
		Width:      200,
	}
}

// TimePickerNeedConfirm reports the confirm-footer switch (official default false).
func TimePickerNeedConfirm(p TimePickerProps) bool {
	if p.NeedConfirmSet {
		return p.NeedConfirm
	}
	return false
}

// TimePickerStep returns a clamped step (>=1).
func TimePickerStep(v int) int {
	if v <= 0 {
		return 1
	}
	return v
}

// TimePickerRangeProps configures one time range picker (官方 TimePicker.RangePicker).
type TimePickerRangeProps struct {
	Value             [2]DateEngineDate
	ValueSet          bool
	DefaultValue      [2]DateEngineDate
	DefaultSet        bool
	Placeholder       [2]string
	Format            string // 空=按 Use12Hours 取默认（HH:mm:ss / h:mm:ss a）
	Size              InputSize
	Variant           InputVariant
	VariantSet        bool
	Status            InputStatus
	Disabled          bool
	AllowClear        bool
	Open              bool
	OpenSet           bool
	HourStep          int
	MinuteStep        int
	SecondStep        int
	Use12Hours        bool
	NeedConfirm       bool
	NeedConfirmSet    bool
	RenderExtraFooter Widget
	Locale            string
	Width             float64
	Order             bool
	OrderSet          bool
	OnCalendarChange  func(draft [2]DateEngineDate)
	OnChangeRange     func(start, end DateEngineDate)
	OnOpenChange      func(bool)
	OnClear           func()
	TrackID           string
}

// DefaultTimePickerRangeProps returns antd aligned defaults.
func DefaultTimePickerRangeProps() TimePickerRangeProps {
	return TimePickerRangeProps{
		Size:        InputSizeMedium,
		Variant:     InputVariantOutlined,
		HourStep:    1,
		MinuteStep:  1,
		SecondStep:  1,
		NeedConfirm: true,
		Width:       306,
	}
}

// TimePickerRangeOrder reports ascending order (default true).
func TimePickerRangeOrder(p TimePickerRangeProps) bool {
	if p.OrderSet {
		return p.Order
	}
	return true
}

// TimePickerRangeNeedConfirm reports the OK footer (official range default true).
func TimePickerRangeNeedConfirm(p TimePickerRangeProps) bool {
	if p.NeedConfirmSet {
		return p.NeedConfirm
	}
	return true
}
