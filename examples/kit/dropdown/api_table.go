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

// dropdownAPITable 桌面等价功能行（官方 17 逐名镜像）。
func dropdownAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "arrow", Type: "boolean | { pointAtCenter: boolean }", Default: "false", Desc: "下拉框箭头是否显示"},
		{Name: "autoAdjustOverflow", Type: "boolean", Default: "true", Desc: "下拉框被遮挡时自动调整位置"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义 Dropdown 组件内部各语义化结构的 c"},
		{Name: "disabled", Type: "boolean", Default: "-", Desc: "菜单是否禁用"},
		{Name: "destroyPopupOnHide", Type: "boolean", Default: "false", Desc: "关闭后是否销毁 Dropdown，使用 `destroy"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "关闭后是否销毁 Dropdown"},
		{Name: "dropdownRender", Type: "(menus: ReactNode) => ReactNode", Default: "-", Desc: "自定义下拉框内容，使用 `popupRender` 替换"},
		{Name: "popupRender", Type: "(menus: ReactNode) => ReactNode", Default: "-", Desc: "自定义弹出框内容"},
		{Name: "getPopupContainer", Type: "(triggerNode: HTMLElement) => HTMLElement", Default: "() => document", Desc: "菜单渲染父节点。默认渲染到 body 上，如果你遇到菜单"},
		{Name: "menu", Type: "[MenuProps](/components/menu-cn#api)", Default: "-", Desc: "菜单配置项"},
		{Name: "overlayClassName", Type: "string", Default: "-", Desc: "下拉根元素的类名称, 请使用 `classNames.r"},
		{Name: "overlayStyle", Type: "CSSProperties", Default: "-", Desc: "下拉根元素的样式，请使用 `styles.root`"},
		{Name: "placement", Type: "string", Default: "`bottomLeft`", Desc: "菜单弹出位置：`top` `topLeft` `topR"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom) , CSSPro", Default: "-", Desc: "用于自定义 Dropdown 组件内部各语义化结构的行内"},
		{Name: "trigger", Type: "Array&lt;`click`|`hover`|`contextMenu`>", Default: "\\[`hover`]", Desc: "触发下拉的行为，移动端不支持 hover"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "菜单是否显示"},
		{Name: "onOpenChange", Type: "(open: boolean, info: { source: 'trigger' | ", Default: "-", Desc: "菜单显示状态改变时调用，点击菜单按钮导致的消失不会触发"},
	}
}
