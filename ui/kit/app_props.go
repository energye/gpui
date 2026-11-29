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

// app_props.go — App 配置面（antd App：component/message/notification + useApp 控制器）。
// 与 kit 运行时类型 App 区分：组件名 AppShell（语义等价 antd <App>）。

// AppProps configures the App wrapper.
type AppProps struct {
	Child  Widget
	Width  float64 // wrapper 宽（默认 360）
	Height float64 // wrapper 高（默认 220）

	// message 全局配置（官方 message={{...}}）：当前消费 maxCount.
	MessageMax    int
	MessageMaxSet bool

	// notification 全局配置（官方 notification={{placement}}）.
	NotificationPlacement    NoticeQueuePlacement
	NotificationPlacementSet bool

	Controller *AppController
	TrackID    string
}