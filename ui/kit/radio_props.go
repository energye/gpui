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

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/theme"
)

// Radio group button styles.
const (
	RadioStyleOutline = "outline"
	RadioStyleSolid   = "solid"
)

// Radio sizes（Group 档位，作用于 Radio.Button 面高/圆角）.
const (
	RadioSizeLarge  = "large"
	RadioSizeMedium = "medium"
	RadioSizeSmall  = "small"
)

// RadioProps configures one antd Radio（官方 API Radio/Radio.Button 面；
// name 表单面挂账；children ReactNode → Label 文本等价）.
type RadioProps struct {
	// Checked 三态受控值（Group 内由 Group 单值驱动）.
	Checked    bool
	CheckedSet bool
	// DefaultChecked 非受控初值.
	DefaultChecked bool
	// Disabled blocks toggle.
	Disabled bool
	// AutoFocus requests keyboard focus when mounted (official autoFocus).
	AutoFocus bool
	// Label is the official children face（文本等价）.
	Label string
	// Icon is the desktop equivalent of an icon+text children block（官方
	// radiogroup demo 的 Flex(vertical, gap small) 组合）：icon 名（antd
	// 图标名，如 line-chart）纵排于文案上方、居中对齐。
	Icon string
	// Value is the group option key.
	Value string
	// Button renders the Radio.Button face（官方 Radio.Button 子件 → 开关）.
	Button bool
	// BtnFirst/BtnLast 组内位次旗标（Group 直出按钮组的摆位语义——首项圆左
	// 角、末项圆右角、中项方角；独立 Button 恒双圆）.
	BtnFirst bool
	BtnLast  bool
	// OnChange fires on select（官方 onChange(e)）.
	OnChange func(checked bool)
	Styles   RadioStyles
	TrackID  string

	// tabStop marks the group's roving tab stop (checked option, else first
	// enabled). onNode hands the focus node to the group, and onKey is the
	// group's arrow-key router. Standalone radios leave them zero.
	tabStop bool
	onNode  func(value string, n *focus.FocusNode)
	onKey   func(e focus.KeyEvent) bool
}

// RadioStyles typed semantic overrides（C11 最小面；剩余面挂账 C11）.
type RadioStyles struct {
	// DotColor overrides the checked dot/border color（官方 styles.icon）.
	DotColor *theme.Color
	// LabelColor overrides the label color.
	LabelColor *theme.Color
}

// RadioOption is one Radio.Group option（官方 string|number|option 三态）.
type RadioOption struct {
	Label    string
	Value    string
	Disabled bool
	// Icon renders an icon above the label（官方 radiogroup demo 组合
	// label 的桌面等价；18px 图标 + marginXS 间距）。
	Icon string
}

// RadioGroupProps configures one antd Radio.Group（官方 API；name/
// orientation vertical/badge 内嵌挂账）.
type RadioGroupProps struct {
	// Options: 选项（string 等价 {Label: s, Value: s}）.
	Options []RadioOption
	// Value 三态受控单值（radio 恒单选）.
	Value    string
	ValueSet bool
	// DefaultValue 非受控初值.
	DefaultValue string
	// Disabled 整组失效.
	Disabled bool
	// ButtonStyle: outline (default) | solid（作用于 Radio.Button 面）.
	ButtonStyle string
	// OptionType: default (radio 圆点) | button（options 直出按钮组）.
	OptionType string
	// Size: large | medium | small（Radio.Button 面高/圆角档）.
	Size string
	// Orientation: horizontal (default) | vertical（官方 orientation）.
	Orientation string
	// Vertical is the deprecated alias of orientation=vertical.
	Vertical bool
	// Block makes each option a block-level row (official block).
	Block bool
	// Width is the host-measured group width for block rows (0=content width).
	Width float64
	// Name is the typed group identity（官方 input name 的桌面等价，用于焦点
	// 语义标签/控制器读回）.
	Name string
	// OnFocus/OnBlur fire when any group member gains/loses focus（官方
	// Radio.Group onFocus/onBlur）.
	OnFocus func()
	OnBlur  func()
	// Controller exposes imperative focus()/blur()（官方 Group ref）.
	Controller *RadioGroupController
	// OnChange fires with the selected value（官方 onChange(e)）.
	OnChange func(value string)
	TrackID  string
}

// RadioGroupController is the typed Radio.Group ref（focus/blur/Name）.
type RadioGroupController struct {
	state *radioGroupState
}

// Name reports the configured group identity.
func (c *RadioGroupController) Name() string {
	if c == nil || c.state == nil {
		return ""
	}
	return c.state.props.Name
}

// Focus focuses the group's checked/first option（官方 focus()）.
func (c *RadioGroupController) Focus() {
	if c == nil || c.state == nil {
		return
	}
	c.state.focusGroup()
}

// Blur removes focus from the group（官方 blur()）.
func (c *RadioGroupController) Blur() {
	if c == nil || c.state == nil {
		return
	}
	c.state.blurGroup()
}

// DefaultRadioProps returns official defaults.
func DefaultRadioProps() RadioProps { return RadioProps{} }

// DefaultRadioGroupProps returns official defaults.
func DefaultRadioGroupProps() RadioGroupProps { return RadioGroupProps{} }
