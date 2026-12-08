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

import "github.com/energye/gpui/ui/theme"

// CheckboxProps configures one antd Checkbox（官方 API 基础面；autoFocus/
// 键盘切换/wave 挂账；children ReactNode → Label 文本等价，图标组合挂账）.
type CheckboxProps struct {
	// Checked 三态受控值（Group 内由 Group 值列表驱动）.
	Checked    bool
	CheckedSet bool
	// DefaultChecked 非受控初值.
	DefaultChecked bool
	// Indeterminate 半选面（bg container + primary 方块；官方 -indeterminate）.
	Indeterminate bool
	// Disabled blocks toggle and paints the disabled face.
	Disabled bool
	// AutoFocus requests keyboard focus at mount（官方 autoFocus）.
	AutoFocus bool
	// Label is the official children face（文本等价）.
	Label string
	// Children renders a rich children face (official children ReactNode;
	// wins over Label; the child area toggles the checkbox on tap).
	Children Widget
	// Value is the group option key.
	Value string
	// OnChange fires on toggle（官方 onChange(e.target.checked)）.
	OnChange func(checked bool)
	Styles   CheckboxStyles
	TrackID  string
}

// CheckboxStyles typed semantic overrides（C11 styles 类型化最小面；官方
// root/icon/label 三节点——剩余面挂账 C11）.
type CheckboxStyles struct {
	// BoxBg overrides the box background（官方 styles.icon.background）.
	BoxBg *theme.Color
	// BoxBorderColor overrides the box border（官方 styles.icon.borderColor）.
	BoxBorderColor *theme.Color
	// LabelColor overrides the label color（官方 styles.label.color）.
	LabelColor *theme.Color
}

// CheckboxOption is one Checkbox.Group option（官方 string|number|option
// 三态 → 桌面结构体；string 等价 Label=Value）.
type CheckboxOption struct {
	Label string
	// LabelWidget renders a rich option label (wins over Label).
	LabelWidget Widget
	Value       string
	Disabled    bool
}

// CheckboxGroupChild is one typed Group child (official Checkbox.Group children
// with embedded Grid columns): Span is the 24-grid span; Build receives the
// group checked state and toggle callback.
type CheckboxGroupChild struct {
	Span  int
	Value string
	Build func(checked bool, onChange func(bool)) Widget
}

// CheckboxGroupProps configures one antd Checkbox.Group（官方 API；
// name autoFocus 挂账；layout Grid 内嵌挂账 DIFF）.
type CheckboxGroupProps struct {
	// Options: 选项（string 等价 {Label: s, Value: s}）.
	Options []CheckboxOption
	// Value 三态受控值列表.
	Value    []string
	ValueSet bool
	// DefaultCheckedValues 非受控初值.
	DefaultCheckedValues []string
	// Children typed group children with Grid spans (official children +
	// Row/Col span composition).
	Children []CheckboxGroupChild
	// Width host width for span layout (0=auto content width).
	Width float64
	// Disabled 整组失效.
	Disabled bool
	// OnChange fires on toggle（官方 onChange(checkedValues)）.
	OnChange func(checkedValues []string)
	TrackID  string
}

// DefaultCheckboxProps returns official defaults.
func DefaultCheckboxProps() CheckboxProps { return CheckboxProps{} }

// DefaultCheckboxGroupProps returns official defaults.
func DefaultCheckboxGroupProps() CheckboxGroupProps { return CheckboxGroupProps{} }
