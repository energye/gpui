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

// popconfirmAPITable 桌面等价功能行（官方 34 逐名镜像）。
func popconfirmAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "cancelButtonProps", Type: "[ButtonProps](/components/button-cn#api)", Default: "-", Desc: "cancel 按钮 props"},
		{Name: "cancelText", Type: "string", Default: "`取消`", Desc: "取消按钮文字"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "阻止点击 Popconfirm 子元素时弹出确认框"},
		{Name: "icon", Type: "ReactNode", Default: "&lt;Exclamatio", Desc: "自定义弹出气泡 Icon 图标"},
		{Name: "okButtonProps", Type: "[ButtonProps](/components/button-cn#api)", Default: "-", Desc: "ok 按钮 props"},
		{Name: "okText", Type: "string", Default: "`确定`", Desc: "确认按钮文字"},
		{Name: "okType", Type: "string", Default: "`primary`", Desc: "确认按钮类型"},
		{Name: "showCancel", Type: "boolean", Default: "true", Desc: "是否显示取消按钮"},
		{Name: "title", Type: "ReactNode | () => ReactNode", Default: "-", Desc: "确认框标题"},
		{Name: "description", Type: "ReactNode | () => ReactNode", Default: "-", Desc: "确认内容的详细描述"},
		{Name: "onCancel", Type: "function(e)", Default: "-", Desc: "点击取消的回调"},
		{Name: "onConfirm", Type: "function(e)", Default: "-", Desc: "点击确认回调（支持 Promise 异步关闭/loading）"},
		{Name: "onPopupClick", Type: "function(e)", Default: "-", Desc: "弹出气泡点击事件"},
		{Name: "align", Type: "object", Default: "-", Desc: "请参考 [dom-align](https://gith"},
		{Name: "arrow", Type: "boolean | { pointAtCenter: boolean }", Default: "true", Desc: "修改箭头的显示状态以及修改箭头是否指向目标元素中心"},
		{Name: "autoAdjustOverflow", Type: "boolean", Default: "true", Desc: "气泡被遮挡时自动调整位置"},
		{Name: "color", Type: "string", Default: "-", Desc: "背景颜色"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或"},
		{Name: "defaultOpen", Type: "boolean", Default: "false", Desc: "默认是否显隐"},
		{Name: "destroyTooltipOnHide", Type: "boolean", Default: "false", Desc: "关闭后是否销毁 dom"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "关闭后是否销毁 dom"},
		{Name: "fresh", Type: "boolean", Default: "false", Desc: "默认情况下，Tooltip 在关闭时会缓存内容。设置该属"},
		{Name: "getPopupContainer", Type: "(triggerNode: HTMLElement) => HTMLElement", Default: "() => document", Desc: "浮层渲染父节点，默认渲染到 body 上"},
		{Name: "mouseEnterDelay", Type: "number", Default: "0.1", Desc: "鼠标移入后延时多少才显示 Tooltip，单位：秒"},
		{Name: "mouseLeaveDelay", Type: "number", Default: "0.1", Desc: "鼠标移出后延时多少才隐藏 Tooltip，单位：秒"},
		{Name: "overlayClassName", Type: "string", Default: "-", Desc: "卡片类名, 请使用 `classNames.root` "},
		{Name: "overlayStyle", Type: "React.CSSProperties", Default: "-", Desc: "卡片样式, 请使用 `styles.root` 替换"},
		{Name: "overlayInnerStyle", Type: "React.CSSProperties", Default: "-", Desc: "卡片内容区域的样式对象, 请使用 `styles.con"},
		{Name: "placement", Type: "string", Default: "`top`", Desc: "气泡框位置，可选 `top` `left` `right"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProp", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对"},
		{Name: "trigger", Type: "string | string\\[]", Default: "`hover`", Desc: "触发行为，可选 `hover` | `focus` | "},
		{Name: "open", Type: "boolean", Default: "false", Desc: "用于手动控制浮层显隐，小于 4.23.0 使用 `vis"},
		{Name: "zIndex", Type: "number", Default: "-", Desc: "设置 Tooltip 的 `z-index`"},
		{Name: "onOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "显示隐藏的回调"},
	}
}
