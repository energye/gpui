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
	Title       string
	Description string
	ShowIcon    bool
	// Icon overrides the default type icon（官方 icon ReactNode → 图标名 filled）.
	Icon string
	// Closable shows the close face（CloseOutlined / closeText）.
	Closable  bool
	CloseText string
	// Variant outlined (default) | filled.
	Variant string
	// Action renders the trailing action area（官方 action ReactNode → Widget）.
	Action Widget
	Styles AlertStyles
	// OnClose fires on close click（点击时触发；元素随后做 smooth-closed 收起）.
	OnClose func()
	// AfterClose fires on the close animation end（官方 closable.afterClose）.
	AfterClose func()
	TrackID string
}

// AlertStyles typed semantic overrides（C11 styles 类型化最小面）.
type AlertStyles struct {
	Bg        *theme.Color
	IconColor *theme.Color
}

// DefaultAlertProps returns official defaults (type info, outlined).
func DefaultAlertProps() AlertProps { return AlertProps{Type: AlertTypeInfo} }
