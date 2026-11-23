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

// mentionsAPITable 桌面等价功能行（官方 31 逐名镜像）。
func mentionsAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean | { clearIcon?: ReactNode, disabled?: bool", Default: "false", Desc: "可以点击清除图标删除内容"},
		{Name: "autoSize", Type: "boolean | object", Default: "false", Desc: "自适应内容高度，可设置为 true | false 或对象：{ mi"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultValue", Type: "string", Default: "-", Desc: "默认值"},
		{Name: "filterOption", Type: "false | (input: string, option: OptionProps) => bo", Default: "-", Desc: "自定义过滤逻辑"},
		{Name: "getPopupContainer", Type: "() => HTMLElement", Default: "-", Desc: "指定建议框挂载的 HTML 节点"},
		{Name: "notFoundContent", Type: "ReactNode", Default: "`Not Found`", Desc: "当下拉列表为空时显示的内容"},
		{Name: "placement", Type: "`top` | `bottom`", Default: "`bottom`", Desc: "弹出层展示位置"},
		{Name: "prefix", Type: "string | string\\[]", Default: "`@`", Desc: "设置触发关键字"},
		{Name: "split", Type: "string", Default: "` `", Desc: "设置选中项前后分隔符"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "-", Desc: "控件大小"},
		{Name: "status", Type: "'error' | 'warning' | 'success' | 'validating'", Default: "-", Desc: "设置校验状态"},
		{Name: "validateSearch", Type: "(text: string, props: MentionsProps) => void", Default: "-", Desc: "自定义触发验证逻辑"},
		{Name: "value", Type: "string", Default: "-", Desc: "设置值"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underlined", Default: "`outlined`", Desc: "形态变体"},
		{Name: "onBlur", Type: "() => void", Default: "-", Desc: "失去焦点时触发"},
		{Name: "onChange", Type: "(text: string) => void", Default: "-", Desc: "值改变时触发"},
		{Name: "onClear", Type: "() => void", Default: "-", Desc: "按下清除按钮的回调"},
		{Name: "onFocus", Type: "() => void", Default: "-", Desc: "获得焦点时触发"},
		{Name: "onResize", Type: "function({ width, height })", Default: "-", Desc: "resize 回调"},
		{Name: "onSearch", Type: "(text: string, prefix: string) => void", Default: "-", Desc: "搜索时触发"},
		{Name: "onSelect", Type: "(option: OptionProps, prefix: string) => void", Default: "-", Desc: "选择选项时触发"},
		{Name: "onPopupScroll", Type: "(event: Event) => void", Default: "-", Desc: "滚动时触发"},
		{Name: "options", Type: "[Options](#option)", Default: "[]", Desc: "选项配置"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "Option:value", Type: "string", Default: "-", Desc: "选择时填充的值"},
		{Name: "Option:label", Type: "React.ReactNode", Default: "-", Desc: "选项的标题"},
		{Name: "Option:key", Type: "string", Default: "-", Desc: "选项的 key 值"},
		{Name: "Option:disabled", Type: "boolean", Default: "-", Desc: "是否可选"},
		{Name: "Option:className", Type: "string", Default: "-", Desc: "css 类名"},
		{Name: "Option:style", Type: "React.CSSProperties", Default: "-", Desc: "选项样式"},
	}
}
