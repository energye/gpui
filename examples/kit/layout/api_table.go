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

// layoutAPITable 桌面等价功能行（官方 15 去重逐名镜像，含 Sider）。
func layoutAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "hasSider", Type: "boolean", Default: "-", Desc: "表示子元素里有 Sider，一般不用指定。可用于服务端渲染时避免样式闪动"},
		{Name: "breakpoint", Type: "xs | sm | md | lg | xl | xxl | xxxl", Default: "-", Desc: "触发响应式布局的[断点](/components/grid-cn#col)"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义 Sider 组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "collapsed", Type: "boolean", Default: "-", Desc: "当前收起状态"},
		{Name: "collapsedWidth", Type: "number", Default: "80", Desc: "收缩宽度，设置为 0 会出现特殊 trigger"},
		{Name: "collapsible", Type: "boolean", Default: "false", Desc: "是否可收起"},
		{Name: "defaultCollapsed", Type: "boolean", Default: "false", Desc: "是否默认收起"},
		{Name: "reverseArrow", Type: "boolean", Default: "false", Desc: "翻转折叠提示箭头的方向，当 Sider 在右边时可以使用"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义 Sider 组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "theme", Type: "light | dark", Default: "dark", Desc: "主题颜色"},
		{Name: "trigger", Type: "ReactNode", Default: "-", Desc: "自定义 trigger，设置为 null 时隐藏 trigger"},
		{Name: "width", Type: "number | string", Default: "200", Desc: "宽度"},
		{Name: "zeroWidthTriggerStyle", Type: "object", Default: "-", Desc: "指定当 `collapsedWidth` 为 0 时出现的特殊 trigger 的样式"},
		{Name: "onBreakpoint", Type: "(broken) => {}", Default: "-", Desc: "触发响应式布局[断点](/components/grid-cn#api)时的回调"},
		{Name: "onCollapse", Type: "(collapsed, type) => {}", Default: "-", Desc: "展开-收起时的回调函数，有点击 trigger 以及响应式反馈两种方式可以触发"},
	}
}
