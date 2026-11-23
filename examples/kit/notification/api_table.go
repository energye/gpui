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

// notificationAPITable 桌面等价功能行（官方 43 逐名镜像）。
func notificationAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "actions", Type: "ReactNode", Default: "-", Desc: "自定义按钮组"},
		{Name: "btn", Type: "ReactNode", Default: "-", Desc: "自定义按钮组，请使用 `actions` 替换"},
		{Name: "className", Type: "string", Default: "-", Desc: "自定义 CSS class"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或"},
		{Name: "closable", Type: "boolean | [ClosableType](#closabletype)", Default: "true", Desc: "是否显示右上角的关闭按钮"},
		{Name: "closeIcon", Type: "ReactNode", Default: "true", Desc: "自定义关闭图标"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "通知提醒内容，必选"},
		{Name: "duration", Type: "number | false", Default: "4.5", Desc: "默认 4.5 秒后自动关闭，配置为 `0 | false"},
		{Name: "showProgress", Type: "boolean", Default: "-", Desc: "显示自动关闭通知框的进度条"},
		{Name: "pauseOnHover", Type: "boolean", Default: "true", Desc: "悬停时是否暂停计时器"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "自定义图标"},
		{Name: "key", Type: "string", Default: "-", Desc: "当前通知唯一标志"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "通知提醒标题"},
		{Name: "message", Type: "ReactNode", Default: "-", Desc: "通知提醒标题，请使用 `title` 替换"},
		{Name: "placement", Type: "string", Default: "`topRight`", Desc: "弹出位置，可选 `top` | `topLeft` | "},
		{Name: "role", Type: "`alert | status`", Default: "`alert`", Desc: "供屏幕阅读器识别的通知内容语义，默认为 `alert`。"},
		{Name: "style", Type: "[CSSProperties](https://github.com/Definitel", Default: "-", Desc: "自定义内联样式"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对"},
		{Name: "onClick", Type: "function", Default: "-", Desc: "点击通知时触发的回调函数"},
		{Name: "onClose", Type: "function", Default: "-", Desc: "当通知关闭时触发"},
		{Name: "props", Type: "Object", Default: "-", Desc: "透传至通知 `div` 上的 props 对象，支持传入"},
		{Name: "bottom", Type: "number", Default: "24", Desc: "消息从底部弹出时，距离底部的位置，单位像素"},
		{Name: "closeIcon", Type: "ReactNode", Default: "true", Desc: "自定义关闭图标"},
		{Name: "getContainer", Type: "() => HTMLNode", Default: "() => document", Desc: "配置渲染节点的输出位置"},
		{Name: "placement", Type: "string", Default: "`topRight`", Desc: "弹出位置，可选 `top` | `topLeft` | "},
		{Name: "showProgress", Type: "boolean", Default: "-", Desc: "显示自动关闭通知框的进度条"},
		{Name: "pauseOnHover", Type: "boolean", Default: "true", Desc: "悬停时是否暂停计时器"},
		{Name: "rtl", Type: "boolean", Default: "false", Desc: "是否开启 RTL 模式"},
		{Name: "stack", Type: "boolean | `{ threshold: number }`", Default: "`{ threshold: ", Desc: "堆叠模式，超过阈值时会将所有消息收起"},
		{Name: "top", Type: "number", Default: "24", Desc: "消息从顶部弹出时，距离顶部的位置，单位像素"},
		{Name: "maxCount", Type: "number", Default: "-", Desc: "最大显示数，超过限制时，最早的消息会被自动关闭"},
		{Name: "ClosableType:closeIcon", Type: "ReactNode", Default: "undefined", Desc: "自定义关闭图标"},
		{Name: "ClosableType:onClose", Type: "function", Default: "-", Desc: "当通知关闭时触发"},
		{Name: "notification.config:bottom", Type: "number", Default: "24", Desc: "消息从底部弹出时，距离底部的位置，单位像素"},
		{Name: "notification.config:closeIcon", Type: "ReactNode", Default: "true", Desc: "自定义关闭图标"},
		{Name: "notification.config:duration", Type: "number", Default: "4.5", Desc: "默认自动关闭延时，单位秒"},
		{Name: "notification.config:showProgress", Type: "boolean", Default: "-", Desc: "显示自动关闭通知框的进度条"},
		{Name: "notification.config:pauseOnHover", Type: "boolean", Default: "true", Desc: "悬停时是否暂停计时器"},
		{Name: "notification.config:getContainer", Type: "() => HTMLNode", Default: "() => document", Desc: "配置渲染节点的输出位置，但依旧为全屏展示"},
		{Name: "notification.config:placement", Type: "string", Default: "`topRight`", Desc: "弹出位置，可选 `top` `topLeft` `top"},
		{Name: "notification.config:rtl", Type: "boolean", Default: "false", Desc: "是否开启 RTL 模式"},
		{Name: "notification.config:top", Type: "number", Default: "24", Desc: "消息从顶部弹出时，距离顶部的位置，单位像素"},
		{Name: "notification.config:maxCount", Type: "number", Default: "-", Desc: "最大显示数，超过限制时，最早的消息会被自动关闭"},
	}
}
