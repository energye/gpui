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

// tagAPITable 渲染 antd 6.5.1 官方 API 的桌面等价形态功能行（官方 22 行镜像
// 在 spec.api 保留对账；web 专属 classNames×3/styles×3/target 剔除=C11；
// 文档扩展行 closable/onClick/onKeyDown/option 子字段来自官方源码与 demo）。
// 行数 23 ≥ official.json api 数 22，audit L1 apiRows 断言数据源。
func tagAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "closeIcon", Type: "ReactNode", Default: "false", Desc: "[Tag] 自定义关闭图标（桌面：图标名/文本）"},
		{Name: "color", Type: "string", Default: "-", Desc: "[Tag] 标签色：预设/状态/自定义（variant 联动）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Tag] 禁用标签"},
		{Name: "href", Type: "string", Default: "-", Desc: "[Tag] 链接标签（桌面：OnLinkClick 回调等价，DIFF 导航语义）"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[Tag] 设置图标（桌面：antd 图标名/自定义 SVG）"},
		{Name: "onClose", Type: "(e) => void", Default: "-", Desc: "[Tag] 关闭回调（桌面：返回 true=preventDefault 保持打开）"},
		{Name: "variant", Type: "'filled' | 'solid' | 'outlined'", Default: "'filled'", Desc: "[Tag] 变体（6.x）"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "[Tag] 是否有边框（deprecated：false→variant=filled）"},
		{Name: "closable", Type: "boolean | {closeIcon, aria-label}", Default: "false", Desc: "[Tag 文档扩展] 可关闭（demo basic真源）"},
		{Name: "checked", Type: "boolean", Default: "false", Desc: "[CheckableTag] 选中状态（完全受控）"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[CheckableTag] 设置图标（5.27.0）"},
		{Name: "onChange", Type: "(checked) => void", Default: "-", Desc: "[CheckableTag] 点击回调（!checked）"},
		{Name: "onClick", Type: "(e) => void", Default: "-", Desc: "[CheckableTag 文档扩展] 点击回调（源码真源）"},
		{Name: "onKeyDown", Type: "(e) => void", Default: "-", Desc: "[CheckableTag 文档扩展] 键盘回调（Space 切换）"},
		{Name: "defaultValue", Type: "string | number | Array", Default: "-", Desc: "[Group] 默认值（非受控）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Group] 禁用整组"},
		{Name: "multiple", Type: "boolean", Default: "false", Desc: "[Group] 多选模式"},
		{Name: "options", Type: "Array<{value, label, disabled}>", Default: "-", Desc: "[Group] 选项列表"},
		{Name: "value", Type: "string | number | Array", Default: "-", Desc: "[Group] 当前值（受控）"},
		{Name: "onChange", Type: "(value) => void", Default: "-", Desc: "[Group] 值变化回调"},
		{Name: "option.value", Type: "string | number", Default: "-", Desc: "[Group options 子字段] 选项值"},
		{Name: "option.label", Type: "ReactNode", Default: "-", Desc: "[Group options 子字段] 选项文案"},
		{Name: "option.disabled", Type: "boolean", Default: "false", Desc: "[Group options 子字段] 选项禁用"},
	}
}
