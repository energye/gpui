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

// tabsAPITable 桌面等价功能行（官方 35 去重逐名镜像，含 TabItemType）。
func tabsAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "activeKey", Type: "string", Default: "-", Desc: "当前激活 tab 面板的 key"},
		{Name: "addIcon", Type: "ReactNode", Default: "<PlusOutlined />", Desc: "自定义添加按钮，设置 `type=\"editable-card\"` 时有效"},
		{Name: "animated", Type: "boolean| { inkBar: boolean, tabPane: boolean }", Default: "{ inkBar: true, tabPane: false }", Desc: "是否使用动画切换 Tabs"},
		{Name: "centered", Type: "boolean", Default: "false", Desc: "标签居中展示"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultActiveKey", Type: "string", Default: "第一个面板的 key", Desc: "初始化选中面板的 key，如果没有设置 activeKey"},
		{Name: "hideAdd", Type: "boolean", Default: "false", Desc: "是否隐藏加号图标，在 `type=\"editable-card\"` 时有效"},
		{Name: "indicator", Type: "{ size?: number | (origin: number) => number; alig", Default: "-", Desc: "自定义指示条的长度和对齐方式"},
		{Name: "items", Type: "[TabItemType](#tabitemtype)", Default: "[]", Desc: "配置选项卡内容"},
		{Name: "more", Type: "[MoreProps](#moreprops)", Default: "{ icon: <EllipsisOutlined /> , trigger: 'hover' }", Desc: "自定义折叠菜单属性"},
		{Name: "removeIcon", Type: "ReactNode", Default: "<CloseOutlined />", Desc: "自定义删除按钮，设置 `type=\"editable-card\"` 时有效"},
		{Name: "popupClassName", Type: "string", Default: "-", Desc: "更多菜单的 `className`, 请使用 `classNames.popup` 替换"},
		{Name: "renderTabBar", Type: "(props: DefaultTabBarProps, DefaultTabBar: React.C", Default: "-", Desc: "替换 TabBar，用于二次封装标签头"},
		{Name: "size", Type: "large | medium | small", Default: "medium", Desc: "大小，提供 `large` `medium` 和 `small` 三种大小"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "tabBarExtraContent", Type: "ReactNode | {left?: ReactNode, right?: ReactNode}", Default: "-", Desc: "tab bar 上额外的元素"},
		{Name: "tabBarGutter", Type: "number", Default: "-", Desc: "tabs 之间的间隙"},
		{Name: "tabBarStyle", Type: "CSSProperties", Default: "-", Desc: "tab bar 的样式对象"},
		{Name: "tabPlacement", Type: "top | end | bottom | start", Default: "top", Desc: "页签位置，可选值有 `top` `end` `bottom` `start`"},
		{Name: "tabPosition", Type: "top | right | bottom | left", Default: "top", Desc: "页签位置，可选值有 `top` `right` `bottom` `left`，请使用 "},
		{Name: "destroyInactiveTabPane", Type: "boolean", Default: "false", Desc: "被隐藏时是否销毁 DOM 结构，使用 `destroyOnHidden` 代替"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "被隐藏时是否销毁 DOM 结构"},
		{Name: "type", Type: "line | card | editable-card", Default: "line", Desc: "页签的基本样式，可选 `line`、`card` `editable-card` 类型"},
		{Name: "onChange", Type: "(activeKey: string) => void", Default: "-", Desc: "切换面板的回调"},
		{Name: "onEdit", Type: "(action === 'add' ? event : targetKey, action) => ", Default: "-", Desc: "新增和删除页签的回调，在 `type=\"editable-card\"` 时有效"},
		{Name: "onTabClick", Type: "(key: string, event: MouseEvent) => void", Default: "-", Desc: "tab 被点击的回调"},
		{Name: "onTabScroll", Type: "({ direction: left | right | top | bottom }) => vo", Default: "-", Desc: "tab 滚动时触发"},
		{Name: "closeIcon", Type: "ReactNode", Default: "-", Desc: "自定义关闭图标，在 `type=\"editable-card\"` 时有效。5.7.0：设"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "禁用某一项"},
		{Name: "forceRender", Type: "boolean", Default: "false", Desc: "被隐藏时是否渲染 DOM 结构"},
		{Name: "key", Type: "string", Default: "-", Desc: "对应 activeKey"},
		{Name: "label", Type: "ReactNode", Default: "-", Desc: "选项卡头部文字元素"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "选项卡头部图标元素"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "选项卡内容元素"},
		{Name: "closable", Type: "boolean", Default: "true", Desc: "是否显示选项卡的关闭按钮，在 `type=\"editable-card\"` 时有效"},
		{Name: "[DropdownProps]", Type: "DropdownProps", Default: "-", Desc: "下拉菜单配置（TabItemType menu）"},
	}
}
