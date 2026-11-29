//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import "github.com/energye/gpui/examples/internal/doc"

// appAPITable 桌面等价功能行（官方 App API 3 行 + useApp 返回 3 项）。
func appAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "component", Type: "ComponentType | false", Default: "div", Desc: "设置渲染元素，为 false 则不创建 DOM 节点"},
		{Name: "message", Type: "MessageConfig", Default: "-", Desc: "App 内 Message 的全局配置（消费 maxCount）"},
		{Name: "notification", Type: "NotificationConfig", Default: "-", Desc: "App 内 Notification 的全局配置（消费 placement）"},
		{Name: "useApp().message", Type: "MessageInstance", Default: "-", Desc: "App 子树内触发 message（success/info/error/warning）"},
		{Name: "useApp().notification", Type: "NotificationInstance", Default: "-", Desc: "App 子树内触发 notification（info/success/error/warning）"},
		{Name: "useApp().modal", Type: "ModalHookAPI", Default: "-", Desc: "App 子树内触发 modal（confirm/warning/info/error）"},
	}
}