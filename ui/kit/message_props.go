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

// message_props.go — Message 配置面（复用 G2 NoticeQueueMessageConfig；
// MessageHost 的宿主配置）。

// MessageProps configures one Message host (top-centered toast stack).
type MessageProps struct {
	// Content is the toast text.
	Content string
	// Duration is the auto-close delay in seconds (0 = never).
	Duration float64
	// DurationSet marks an explicit duration.
	DurationSet bool
	// Type is the toast semantic (success/error/info/warning/loading).
	Type NoticeQueueMessageType
	// IconName overrides the type icon.
	IconName string
	// Key dedups toasts sharing a key.
	Key string
	// PauseOnHover freezes the countdown while hovered.
	PauseOnHover    bool
	PauseOnHoverSet bool
	// OnClose fires when the toast closes.
	OnClose func(content string)
	// OnClick fires when the toast is clicked（官方 onClick）.
	OnClick func()
	// MaxCount caps the visible toast stack (0 = unlimited).
	MaxCount int
	// Width overrides the toast width (0 = 360 default).
	Width float64
}

// DefaultMessageProps returns antd 6.5.1 aligned defaults.
func DefaultMessageProps() MessageProps {
	return MessageProps{Width: 360}
}
