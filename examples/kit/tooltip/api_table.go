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

// tooltipAPITable 桌面等价功能行（官方 25 逐名镜像：Tooltip 4+共享 21）。
func tooltipAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "title", Type: "ReactNode | () => ReactNode", Default: "-", Desc: "提示文字"},
		{Name: "color", Type: "string", Default: "-", Desc: "设置背景颜色，使用该属性后内部文字颜色将自适应"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "语义化结构 class"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "语义化结构 style"},
		{Name: "共同:align", Type: "object", Default: "-", Desc: "请参考 [dom-align](https://gith"},
		{Name: "共同:arrow", Type: "boolean | { pointAtCenter: boolean }", Default: "true", Desc: "修改箭头的显示状态以及修改箭头是否指向目标元素中心"},
		{Name: "共同:autoAdjustOverflow", Type: "boolean", Default: "true", Desc: "气泡被遮挡时自动调整位置"},
		{Name: "共同:color", Type: "string", Default: "-", Desc: "背景颜色"},
		{Name: "共同:classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或"},
		{Name: "共同:defaultOpen", Type: "boolean", Default: "false", Desc: "默认是否显隐"},
		{Name: "共同:destroyTooltipOnHide", Type: "boolean", Default: "false", Desc: "关闭后是否销毁 dom"},
		{Name: "共同:destroyOnHidden", Type: "boolean", Default: "false", Desc: "关闭后是否销毁 dom"},
		{Name: "共同:fresh", Type: "boolean", Default: "false", Desc: "默认情况下，Tooltip 在关闭时会缓存内容。设置该属"},
		{Name: "共同:getPopupContainer", Type: "(triggerNode: HTMLElement) => HTMLElement", Default: "() => document", Desc: "浮层渲染父节点，默认渲染到 body 上"},
		{Name: "共同:mouseEnterDelay", Type: "number", Default: "0.1", Desc: "鼠标移入后延时多少才显示 Tooltip，单位：秒"},
		{Name: "共同:mouseLeaveDelay", Type: "number", Default: "0.1", Desc: "鼠标移出后延时多少才隐藏 Tooltip，单位：秒"},
		{Name: "共同:overlayClassName", Type: "string", Default: "-", Desc: "卡片类名, 请使用 `classNames.root` "},
		{Name: "共同:overlayStyle", Type: "React.CSSProperties", Default: "-", Desc: "卡片样式, 请使用 `styles.root` 替换"},
		{Name: "共同:overlayInnerStyle", Type: "React.CSSProperties", Default: "-", Desc: "卡片内容区域的样式对象, 请使用 `styles.con"},
		{Name: "共同:placement", Type: "string", Default: "`top`", Desc: "气泡框位置，可选 `top` `left` `right"},
		{Name: "共同:styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对"},
		{Name: "共同:trigger", Type: "string | string\\[]", Default: "`hover`", Desc: "触发行为，可选 `hover` | `focus` | "},
		{Name: "共同:open", Type: "boolean", Default: "false", Desc: "用于手动控制浮层显隐，小于 4.23.0 使用 `vis"},
		{Name: "共同:zIndex", Type: "number", Default: "-", Desc: "设置 Tooltip 的 `z-index`"},
		{Name: "共同:onOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "显示隐藏的回调"},
	}
}
