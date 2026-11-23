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

// inputNumberAPITable 桌面等价功能行（官方 31 逐名镜像）。
func inputNumberAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "addonAfter", Type: "ReactNode", Default: "-", Desc: "带标签的 input，设置后置标签，请使用 Space.Compact "},
		{Name: "addonBefore", Type: "ReactNode", Default: "-", Desc: "带标签的 input，设置前置标签，请使用 Space.Compact "},
		{Name: "changeOnBlur", Type: "boolean", Default: "true", Desc: "是否在失去焦点时，触发 `onChange` 事件（例如值超出范围时，重"},
		{Name: "changeOnWheel", Type: "boolean", Default: "-", Desc: "允许鼠标滚轮改变数值"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (info: {", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "controls", Type: "boolean | { upIcon?: React.ReactNode; downIcon?: React.", Default: "-", Desc: "是否显示增减按钮，也可设置自定义箭头图标"},
		{Name: "decimalSeparator", Type: "string", Default: "-", Desc: "小数点"},
		{Name: "placeholder", Type: "string", Default: "-", Desc: "占位符"},
		{Name: "defaultValue", Type: "number", Default: "-", Desc: "初始值"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "禁用"},
		{Name: "formatter", Type: "function(value: number | string, info: { userTyping: bo", Default: "-", Desc: "指定输入框展示值的格式"},
		{Name: "keyboard", Type: "boolean", Default: "true", Desc: "是否启用键盘快捷行为"},
		{Name: "max", Type: "number", Default: "[Number.MAX_SAFE_I", Desc: "最大值"},
		{Name: "min", Type: "number", Default: "[Number.MIN_SAFE_I", Desc: "最小值"},
		{Name: "parser", Type: "function(string): number", Default: "-", Desc: "指定从 `formatter` 里转换回数字的方式，和 `formatt"},
		{Name: "precision", Type: "number", Default: "-", Desc: "数值精度，配置 `formatter` 时会以 `formatter` "},
		{Name: "readOnly", Type: "boolean", Default: "false", Desc: "只读"},
		{Name: "status", Type: "'error' | 'warning'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties> | (", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "带有前缀图标的 input"},
		{Name: "suffix", Type: "ReactNode", Default: "-", Desc: "带有后缀图标的 input"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "-", Desc: "输入框大小"},
		{Name: "step", Type: "number | string", Default: "1", Desc: "每次改变步数，可以为小数"},
		{Name: "stringMode", Type: "boolean", Default: "false", Desc: "字符值模式，开启后支持高精度小数。同时 `onChange` 将返回 s"},
		{Name: "mode", Type: "`'input' | 'spinner'`", Default: "`'input'`", Desc: "展示输入框或拨轮"},
		{Name: "value", Type: "number", Default: "-", Desc: "当前值"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underlined`", Default: "`outlined`", Desc: "形态变体"},
		{Name: "onChange", Type: "function(value: number | string | null)", Default: "-", Desc: "变化回调"},
		{Name: "onPressEnter", Type: "function(e)", Default: "-", Desc: "按下回车的回调"},
		{Name: "onStep", Type: "(value: number, info: { offset: number, type: 'up' | 'd", Default: "-", Desc: "点击上下箭头、键盘、滚轮的回调"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "是否带边框，请使用 `variant` 替代"},
	}
}
