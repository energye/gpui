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

// colorPickerAPITable 桌面等价功能行（官方 34 逐名镜像）。
func colorPickerAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean", Default: "false", Desc: "允许清除选择的颜色"},
		{Name: "arrow", Type: "`boolean | { pointAtCenter: boolean }`", Default: "true", Desc: "配置弹出的箭头"},
		{Name: "children", Type: "React.ReactNode", Default: "-", Desc: "颜色选择器的触发器"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> |", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultValue", Type: "[ColorType](#colortype)", Default: "-", Desc: "颜色默认的值"},
		{Name: "defaultFormat", Type: "`rgb` | `hex` | `hsb`", Default: "`hex`", Desc: "颜色格式默认的值"},
		{Name: "disabled", Type: "boolean", Default: "-", Desc: "禁用颜色选择器"},
		{Name: "disabledAlpha", Type: "boolean", Default: "-", Desc: "禁用透明度"},
		{Name: "disabledFormat", Type: "boolean", Default: "-", Desc: "禁用选择颜色格式"},
		{Name: "destroyTooltipOnHide", Type: "`boolean`", Default: "false", Desc: "关闭后是否销毁弹窗"},
		{Name: "destroyOnHidden", Type: "`boolean`", Default: "false", Desc: "关闭后是否销毁弹窗"},
		{Name: "format", Type: "`rgb` | `hex` | `hsb`", Default: "-", Desc: "颜色格式"},
		{Name: "mode", Type: "`'single' | 'gradient' | ('single' | 'gradient", Default: "`single`", Desc: "选择器模式，用于配置单色与渐变"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "是否显示弹出窗口"},
		{Name: "presets", Type: "[PresetColorType](#presetcolortype)", Default: "-", Desc: "预设的颜色"},
		{Name: "placement", Type: "同 `Tooltips` 组件的 [placement](/components/toolt", Default: "`bottomLeft`", Desc: "弹出窗口的位置"},
		{Name: "panelRender", Type: "`(panel: React.ReactNode, extra: { components:", Default: "-", Desc: "自定义渲染面板"},
		{Name: "showText", Type: "boolean | `(color: Color) => React.ReactNode`", Default: "-", Desc: "显示颜色文本"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "`medium`", Desc: "设置触发器大小"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProper", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或"},
		{Name: "trigger", Type: "`hover` | `click`", Default: "`click`", Desc: "颜色选择器的触发模式"},
		{Name: "value", Type: "[ColorType](#colortype)", Default: "-", Desc: "颜色的值"},
		{Name: "onChange", Type: "`(value: Color, css: string) => void`", Default: "-", Desc: "颜色变化的回调"},
		{Name: "onChangeComplete", Type: "`(value: Color) => void`", Default: "-", Desc: "颜色选择完成的回调，通过 `onChangeComplete"},
		{Name: "onFormatChange", Type: "`(format: 'hex' | 'rgb' | 'hsb') => void`", Default: "-", Desc: "颜色格式变化的回调"},
		{Name: "onOpenChange", Type: "`(open: boolean) => void`", Default: "-", Desc: "当 `open` 被改变时的回调"},
		{Name: "onClear", Type: "`() => void`", Default: "-", Desc: "清除的回调"},
		{Name: "Color:toCssString", Type: "`() => string`", Default: "-", Desc: "转换成 CSS 支持的格式"},
		{Name: "Color:toHex", Type: "`() => string`", Default: "-", Desc: "转换成 `hex` 格式字符，返回格式如：`1677ff`"},
		{Name: "Color:toHexString", Type: "`() => string`", Default: "-", Desc: "转换成 `hex` 格式颜色字符串，返回格式如：`#1677"},
		{Name: "Color:toHsb", Type: "`() => ({ h: number, s: number, b: number, a: ", Default: "-", Desc: "转换成 `hsb` 对象"},
		{Name: "Color:toHsbString", Type: "`() => string`", Default: "-", Desc: "转换成 `hsb` 格式颜色字符串，返回格式如：`hsb(2"},
		{Name: "Color:toRgb", Type: "`() => ({ r: number, g: number, b: number, a: ", Default: "-", Desc: "转换成 `rgb` 对象"},
		{Name: "Color:toRgbString", Type: "`() => string`", Default: "-", Desc: "转换成 `rgb` 格式颜色字符串，返回格式如：`rgb(2"},
	}
}
