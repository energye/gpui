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

// notification_props.go — Notification 配置面（官方 NotificationArgsProps 子集）。

// NotificationProps configures one Notification card (corner toast).
type NotificationProps struct {
	Title           string
	Description     string
	Type            NoticeQueueNotificationType
	Duration        float64
	DurationSet     bool
	Key             string
	Placement       NoticeQueuePlacement
	PlacementSet    bool
	Closable        bool
	ClosableSet     bool
	ShowProgress    bool
	PauseOnHover    bool
	PauseOnHoverSet bool
	IconName        string
	Actions         []NoticeQueueAction
	OnClick         func()
	OnClose         func()
	Width           float64
}

// DefaultNotificationProps returns antd 6.5.1 aligned defaults.
func DefaultNotificationProps() NotificationProps {
	return NotificationProps{
		Type:      NoticeQueueNotificationInfo,
		Closable:  true,
		Placement: NoticeQueuePlacementTopRight,
		Width:     384,
	}
}
