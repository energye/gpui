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

// anchorAPITable 桌面等价功能行（官方 19 去重逐名镜像，含 AnchorItem）。
func anchorAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "affix", Type: "boolean | Omit<AffixProps, 'offsetTop' | 'target' ", Default: "true", Desc: "固定模式"},
		{Name: "bounds", Type: "number", Default: "5", Desc: "锚点区域边界"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "getContainer", Type: "() => HTMLElement", Default: "() => window", Desc: "指定滚动的容器（桌面 Window 滚动，平台面）"},
		{Name: "getCurrentAnchor", Type: "(activeLink: string) => string", Default: "-", Desc: "自定义高亮的锚点"},
		{Name: "offsetTop", Type: "number", Default: "0", Desc: "距离窗口顶部达到指定偏移量后触发"},
		{Name: "showInkInFixed", Type: "boolean", Default: "false", Desc: "`affix={false}` 时是否显示小方块"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "targetOffset", Type: "number", Default: "-", Desc: "锚点滚动偏移量，默认与 offsetTop 相同，[例子](#anchor-demo-t"},
		{Name: "onChange", Type: "(currentActiveLink: string) => void", Default: "-", Desc: "监听锚点链接改变"},
		{Name: "onClick", Type: "(e: MouseEvent, link: object) => void", Default: "-", Desc: "`click` 事件的 handler"},
		{Name: "items", Type: "{ key, href, title, target, children }\\[] [具体见](#a", Default: "-", Desc: "数据化配置选项内容，支持通过 children 嵌套"},
		{Name: "direction", Type: "vertical | horizontal", Default: "vertical", Desc: "设置导航方向"},
		{Name: "replace", Type: "boolean", Default: "false", Desc: "替换浏览器历史记录中项目的 href 而不是推送它"},
		{Name: "key", Type: "string | number", Default: "-", Desc: "唯一标志"},
		{Name: "href", Type: "string", Default: "-", Desc: "锚点链接"},
		{Name: "target", Type: "string", Default: "-", Desc: "该属性指定在何处显示链接的资源"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "文字内容"},
		{Name: "children", Type: "[AnchorItem](#anchoritem)\\[]", Default: "-", Desc: "嵌套的 Anchor Link，`注意：水平方向该属性不支持`"},
	}
}
