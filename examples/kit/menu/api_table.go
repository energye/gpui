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

// menuAPITable 桌面等价功能行（官方 45 逐名镜像）。
func menuAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string>", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或"},
		{Name: "defaultOpenKeys", Type: "string\\[]", Default: "-", Desc: "初始展开的 SubMenu 菜单项 key 数组"},
		{Name: "defaultSelectedKeys", Type: "string\\[]", Default: "-", Desc: "初始选中的菜单项 key 数组"},
		{Name: "expandIcon", Type: "ReactNode | `(props: SubMenuProps & { isSubM", Default: "-", Desc: "自定义展开图标"},
		{Name: "forceSubMenuRender", Type: "boolean", Default: "false", Desc: "在子菜单展示之前就渲染进 DOM"},
		{Name: "inlineCollapsed", Type: "boolean", Default: "-", Desc: "inline 时菜单是否收起状态"},
		{Name: "inlineIndent", Type: "number", Default: "24", Desc: "inline 模式的菜单缩进宽度"},
		{Name: "items", Type: "[ItemType\\[\\]](#itemtype)", Default: "-", Desc: "菜单内容"},
		{Name: "mode", Type: "`vertical` | `horizontal` | `inline`", Default: "`vertical`", Desc: "菜单类型，现在支持垂直、水平、和内嵌模式三种"},
		{Name: "multiple", Type: "boolean", Default: "false", Desc: "是否允许多选"},
		{Name: "openKeys", Type: "string\\[]", Default: "-", Desc: "当前展开的 SubMenu 菜单项 key 数组"},
		{Name: "overflowedIndicator", Type: "ReactNode", Default: "`<EllipsisOutl", Desc: "用于自定义 Menu 水平空间不足时的省略收缩的图标"},
		{Name: "selectable", Type: "boolean", Default: "true", Desc: "是否允许选中"},
		{Name: "selectedKeys", Type: "string\\[]", Default: "-", Desc: "当前选中的菜单项 key 数组"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom) , CSSPro", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对"},
		{Name: "subMenuCloseDelay", Type: "number", Default: "0.1", Desc: "用户鼠标离开子菜单后关闭延时，单位：秒"},
		{Name: "subMenuOpenDelay", Type: "number", Default: "0", Desc: "用户鼠标进入子菜单后开启延时，单位：秒"},
		{Name: "tooltip", Type: "false | TooltipProps", Default: "-", Desc: "配置 inline 折叠时的 MenuItem 悬浮提示"},
		{Name: "theme", Type: "`light` | `dark`", Default: "`light`", Desc: "主题颜色"},
		{Name: "triggerSubMenuAction", Type: "`hover` | `click`", Default: "`hover`", Desc: "SubMenu 展开/关闭的触发行为"},
		{Name: "onClick", Type: "function({ key, keyPath, domEvent, itemData ", Default: "-", Desc: "点击 MenuItem 调用此函数"},
		{Name: "onDeselect", Type: "function({ key, keyPath, selectedKeys, domEv", Default: "-", Desc: "取消选中时调用，仅在 multiple 生效"},
		{Name: "onOpenChange", Type: "function(openKeys: string\\[])", Default: "-", Desc: "SubMenu 展开/关闭的回调"},
		{Name: "onSelect", Type: "function({ key, keyPath, selectedKeys, domEv", Default: "-", Desc: "被选中时调用"},
		{Name: "popupRender", Type: "(node: ReactElement, props: { item: SubMenuP", Default: "-", Desc: "自定义子菜单的弹出框"},
		{Name: "MenuItemType:danger", Type: "boolean", Default: "false", Desc: "展示错误状态样式"},
		{Name: "MenuItemType:disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "MenuItemType:extra", Type: "ReactNode", Default: "-", Desc: "额外节点"},
		{Name: "MenuItemType:icon", Type: "ReactNode", Default: "-", Desc: "菜单图标"},
		{Name: "MenuItemType:key", Type: "string", Default: "-", Desc: "item 的唯一标志"},
		{Name: "MenuItemType:label", Type: "ReactNode", Default: "-", Desc: "菜单项标题"},
		{Name: "MenuItemType:title", Type: "string", Default: "-", Desc: "设置收缩时展示的悬浮标题"},
		{Name: "SubMenuType:children", Type: "[ItemType\\[\\]](#itemtype)", Default: "-", Desc: "子菜单的菜单项"},
		{Name: "SubMenuType:disabled", Type: "boolean", Default: "false", Desc: "是否禁用"},
		{Name: "SubMenuType:icon", Type: "ReactNode", Default: "-", Desc: "菜单图标"},
		{Name: "SubMenuType:key", Type: "string", Default: "-", Desc: "唯一标志"},
		{Name: "SubMenuType:label", Type: "ReactNode", Default: "-", Desc: "菜单项标题"},
		{Name: "SubMenuType:popupClassName", Type: "string", Default: "-", Desc: "子菜单样式，`mode=\"inline\"` 时无效"},
		{Name: "SubMenuType:popupOffset", Type: "\\[number, number]", Default: "-", Desc: "子菜单偏移量，`mode=\"inline\"` 时无效"},
		{Name: "SubMenuType:onTitleClick", Type: "function({ key, domEvent })", Default: "-", Desc: "点击子菜单标题"},
		{Name: "SubMenuType:theme", Type: "`light` | `dark`", Default: "-", Desc: "设置子菜单的主题，默认从 Menu 上继承"},
		{Name: "SubMenuType:popupRender", Type: "(node: ReactElement, props: { item: SubMenuP", Default: "-", Desc: "自定义当前子菜单的弹出框"},
		{Name: "MenuItemGroupType:children", Type: "[MenuItemType\\[\\]](#menuitemtype)", Default: "-", Desc: "分组的菜单项"},
		{Name: "MenuItemGroupType:label", Type: "ReactNode", Default: "-", Desc: "分组标题"},
		{Name: "MenuDividerType:dashed", Type: "boolean", Default: "false", Desc: "是否虚线"},
	}
}
