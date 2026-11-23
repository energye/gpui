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

// breadcrumbAPITable 桌面等价功能行（官方 15 去重逐名镜像，含 ItemType）。
func breadcrumbAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "dropdownIcon", Type: "ReactNode", Default: "<DownOutlined />", Desc: "自定义下拉图标"},
		{Name: "items", Type: "[ItemType\\[\\]](#itemtype)", Default: "-", Desc: "路由栈信息（>=5.3.0 推荐使用，旧版请使用 `Breadcrumb.Item` 子"},
		{Name: "itemRender", Type: "(route, params, routes, paths) => ReactNode", Default: "-", Desc: "自定义链接函数，和 react-router 配合使用，详见[示例](#use-with"},
		{Name: "params", Type: "object", Default: "-", Desc: "路由的参数"},
		{Name: "separator", Type: "ReactNode", Default: "/", Desc: "分隔符自定义"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "className", Type: "string", Default: "-", Desc: "自定义类名"},
		{Name: "dropdownProps", Type: "[Dropdown](/components/dropdown-cn)", Default: "-", Desc: "弹出下拉菜单的自定义配置"},
		{Name: "href", Type: "string", Default: "-", Desc: "链接的目的地，不能和 `path` 共用"},
		{Name: "path", Type: "string", Default: "-", Desc: "拼接路径，每一层都会拼接前一个 `path` 信息。不能和 `href` 共用"},
		{Name: "menu", Type: "[MenuProps](/components/menu-cn/#api)", Default: "-", Desc: "菜单配置项"},
		{Name: "onClick", Type: "(e:MouseEvent) => void", Default: "-", Desc: "单击事件"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "名称"},
		{Name: "type", Type: "separator", Default: "-", Desc: "标记为分隔符"},
	}
}
