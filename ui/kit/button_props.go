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

// Button variants.
const (
	ButtonVariantSolid    = "solid"
	ButtonVariantOutlined = "outlined"
	ButtonVariantDashed   = "dashed"
	ButtonVariantFilled   = "filled"
	ButtonVariantText     = "text"
	ButtonVariantLink     = "link"
)

// Button colors（主色三件 + preset 色挂账 DIFF-004）.
const (
	ButtonColorDefault   = "default"
	ButtonColorPrimary   = "primary"
	ButtonColorDanger    = "danger"
	ButtonColorDangerous = "dangerous" // legacy 别名同 danger
)

// Button sizes.
const (
	ButtonSizeLarge  = "large"
	ButtonSizeMiddle = "middle"
	ButtonSizeSmall  = "small"
)

// ButtonProps configures one antd Button（官方 API 21 行基础面；href 已接、
// htmlType/prefixCls 平台声明；preset 20 色挂账 DIFF-004——色阶基建另轮）.
type ButtonProps struct {
	// Color: default | primary | danger（preset 色挂账 DIFF-004）.
	Color string
	// Danger is the official legacy boolean alias for color=danger.
	Danger bool
	// Variant: solid (color primary 默认) | outlined (color default 默认) |
	// dashed | filled | text | link.
	Variant string
	// Title is the official children face.
	Title string
	// Size: large | middle | small.
	Size string
	// Disabled blocks taps and paints the disabled face.
	Disabled bool
	// Loading shows the spinner and blocks taps.
	Loading bool
	// LoadingDelayMS delays the spinner start (official loading.delay ms;
	// 0=立即). Timer fires once then Loading stays rendered until false.
	LoadingDelayMS int
	// Block stretches to the container width.
	Block bool
	// Wave 点击波纹开关（nil=默认开；官方全局 wave 配置的桌面类型化面）.
	Wave *bool
	// Ghost 透明底（outlined/dashed 文字/边框走 ghost 面）.
	Ghost bool
	// Icon 自定义图标名（官方 icon ReactNode → 图标名）.
	Icon string
	// IconPlacement: start (default) | end（官方 iconPlacement）.
	IconPlacement string
	// AutoInsertSpace inserts a space between two CJK chars（默认 true）.
	AutoInsertSpace    bool
	AutoInsertSpaceSet bool
	// Href/Target mirror official anchor props; desktop fires OnLinkClick
	// instead of navigating（宿主打开 URL 的 typed 回调）.
	Href        string
	Target      string
	OnLinkClick func(url, target string)
	// Shape: 圆形/圆角（官方 circle/round 挂账 DIFF-006）.
	OnTap   func()
	Styles  ButtonStyles
	TrackID string
}

// ButtonStyles typed semantic overrides（C11 styles 类型化最小面）.
type ButtonStyles struct {
	Bg    *theme.Color
	Color *theme.Color
	// Gradient paints the rest-state background as a two-stop linear
	// gradient (官方 linear-gradient demo 的 typed 等价面).
	Gradient *ButtonGradient
}

// ButtonGradient is one two-stop linear gradient (135deg).
type ButtonGradient struct {
	From theme.Color
	To   theme.Color
}

// ButtonGroupProps configures Button.Group (official Group deprecated to
// Space.Compact; size cascades to children through ConfigProvider).
type ButtonGroupProps struct {
	Size     string
	Children []Widget
}

// DefaultButtonProps returns official defaults (primary solid).
func DefaultButtonProps() ButtonProps {
	return ButtonProps{Color: ButtonColorPrimary, Variant: ButtonVariantSolid}
}
