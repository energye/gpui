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

// collapseAPITable 桌面等价功能行（官方 23 去重逐名镜像，含 ItemType）。
func collapseAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "accordion", Type: "boolean", Default: "false", Desc: "手风琴模式"},
		{Name: "activeKey", Type: "string\\[] | string <br/> number\\[] | number", Default: "[手风琴模式](#collapse-demo-accordion)下默认第一个元素", Desc: "当前激活 tab 面板的 key"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "带边框风格的折叠面板"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "collapsible", Type: "header | icon | disabled", Default: "-", Desc: "所有子面板是否可折叠或指定可折叠触发区域"},
		{Name: "defaultActiveKey", Type: "string\\[] | string<br/> number\\[] | number", Default: "-", Desc: "初始化选中面板的 key"},
		{Name: "destroyInactivePanel", Type: "boolean", Default: "false", Desc: "销毁折叠隐藏的面板"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "销毁折叠隐藏的面板"},
		{Name: "expandIcon", Type: "(panelProps) => ReactNode", Default: "-", Desc: "自定义切换图标"},
		{Name: "expandIconPlacement", Type: "start | end", Default: "start", Desc: "设置图标位置"},
		{Name: "expandIconPosition", Type: "start | end", Default: "-", Desc: "设置图标位置，请使用 `expandIconPlacement` 替换"},
		{Name: "ghost", Type: "boolean", Default: "false", Desc: "使折叠面板透明且无边框"},
		{Name: "size", Type: "large | medium | small", Default: "medium", Desc: "设置折叠面板大小"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "onChange", Type: "function", Default: "-", Desc: "切换面板的回调"},
		{Name: "items", Type: "[ItemType](#itemtype)", Default: "-", Desc: "折叠项目内容"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "body 区域内容"},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "自定义渲染每个面板右上角的内容"},
		{Name: "forceRender", Type: "boolean", Default: "false", Desc: "被隐藏时是否渲染 body 区域 DOM 结构"},
		{Name: "key", Type: "string | number", Default: "-", Desc: "对应 activeKey"},
		{Name: "label", Type: "ReactNode", Default: "-", Desc: "面板标题"},
		{Name: "showArrow", Type: "boolean", Default: "true", Desc: "是否展示当前面板上的箭头（为 false 时，collapsible 不能设为 icon"},
		{Name: "header", Type: "ReactNode", Default: "-", Desc: "面板标题"},
	}
}
