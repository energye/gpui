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

// Alert types.
const (
	AlertTypeSuccess = "success"
	AlertTypeInfo    = "info"
	AlertTypeWarning = "warning"
	AlertTypeError   = "error"
)

// Alert variants.
const (
	AlertVariantOutlined = "outlined"
	AlertVariantFilled   = "filled"
)

// AlertProps configures one antd Alert（官方 API：type/title(message)/
// description/showIcon/icon/closable/closeText/variant/banner/action/
// onClose/afterClose；banner 模式挂账 DIFF-005；error-boundary 挂账）.
type AlertProps struct {
	Type string // success | info | warning | error（banner 下默认 warning）
	// Title is the official message/title face.
	Title string
	// TitleWidget renders a rich title (official message ReactNode; wins over Title).
	TitleWidget Widget
	Description string
	ShowIcon    bool
	// ShowIconSet distinguishes explicit showIcon=false（banner 默认显示图标）.
	ShowIconSet bool
	// Banner renders the borderless/zero-radius banner face（官方 banner）；
	// 未显式 type 时默认 warning，未显式 showIcon 时默认显示图标.
	Banner bool
	// Icon overrides the default type icon（官方 icon ReactNode → 图标名 filled）.
	Icon string
	// IconWidget renders a custom icon node (official icon ReactNode; wins over
	// Icon, and renders even when ShowIcon=false like the official demo).
	IconWidget Widget
	// Per-type custom icon nodes (official successIcon/infoIcon/warningIcon/errorIcon).
	SuccessIcon Widget
	InfoIcon    Widget
	WarningIcon Widget
	ErrorIcon   Widget
	// Closable shows the close face（CloseOutlined / closeText）.
	Closable  bool
	CloseText string
	// CloseIcon renders a custom close node (official closeIcon; presence also
	// makes the alert closable).
	CloseIcon Widget
	// Variant outlined (default) | filled.
	Variant string
	// Action renders the trailing action area（官方 action ReactNode → Widget）.
	Action Widget
	Styles AlertStyles
	// OnClose fires on close click（点击时触发；元素随后做 smooth-closed 收起）.
	OnClose func()
	// AfterClose fires on the close animation end（官方 closable.afterClose）.
	AfterClose func()
	TrackID    string
}

// AlertStyles typed semantic overrides（C11 styles 类型化最小面）.
type AlertStyles struct {
	Bg        *theme.Color
	IconColor *theme.Color
	// RootAlign: "" (center) | "flex-start" (custom-title-alignment demo).
	RootAlign string
	// IconMarginTop/ActionMarginTop/CloseMarginTop align small icons with the
	// first title line (official styles demo values).
	IconMarginTop   float64
	ActionMarginTop float64
	CloseMarginTop  float64
}

// DefaultAlertProps returns official defaults (type info, outlined).
func DefaultAlertProps() AlertProps { return AlertProps{Type: AlertTypeInfo} }
