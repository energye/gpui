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

// messageAPITable 桌面等价功能行（官方 21 逐名镜像）。
func messageAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "content", Type: "ReactNode | config", Default: "-", Desc: "提示内容"},
		{Name: "duration", Type: "number", Default: "3", Desc: "自动关闭的延时，单位秒。设为 0 时不自动关闭"},
		{Name: "onClose", Type: "function", Default: "-", Desc: "关闭时触发的回调函数"},
		{Name: "className", Type: "string", Default: "-", Desc: "自定义 CSS class"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或"},
		{Name: "content", Type: "ReactNode", Default: "-", Desc: "提示内容"},
		{Name: "duration", Type: "number", Default: "3", Desc: "自动关闭的延时，单位秒。设为 0 时不自动关闭"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "自定义图标"},
		{Name: "pauseOnHover", Type: "boolean", Default: "true", Desc: "悬停时是否暂停计时器"},
		{Name: "key", Type: "string | number", Default: "-", Desc: "当前提示的唯一标志"},
		{Name: "style", Type: "[CSSProperties](https://github.com/Definitel", Default: "-", Desc: "自定义内联样式"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对"},
		{Name: "onClick", Type: "function", Default: "-", Desc: "点击 message 时触发的回调函数"},
		{Name: "onClose", Type: "function", Default: "-", Desc: "关闭时触发的回调函数"},
		{Name: "message.config:duration", Type: "number", Default: "3", Desc: "默认自动关闭延时，单位秒"},
		{Name: "message.config:getContainer", Type: "() => HTMLElement", Default: "() => document", Desc: "配置渲染节点的输出位置，但依旧为全屏展示"},
		{Name: "message.config:maxCount", Type: "number", Default: "-", Desc: "最大显示数，超过限制时，最早的消息会被自动关闭"},
		{Name: "message.config:prefixCls", Type: "string", Default: "`ant-message`", Desc: "消息节点的 className 前缀"},
		{Name: "message.config:rtl", Type: "boolean", Default: "false", Desc: "是否开启 RTL 模式"},
		{Name: "message.config:stack", Type: "boolean | `{ threshold: number }`", Default: "false", Desc: "堆叠模式，超过阈值时会将所有消息收起。折叠状态下仅展示最"},
		{Name: "message.config:top", Type: "string | number", Default: "8", Desc: "消息距离顶部的位置"},
	}
}
