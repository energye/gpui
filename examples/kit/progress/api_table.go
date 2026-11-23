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

// progressAPITable 桌面等价功能行（官方 20 去重逐名镜像，含 Line/Circle/Dashboard）。
func progressAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "format", Type: "function(percent, successPercent)", Default: "(percent) => percent + %", Desc: "内容的模板函数"},
		{Name: "percent", Type: "number", Default: "0", Desc: "百分比"},
		{Name: "railColor", Type: "string", Default: "-", Desc: "未完成的分段的颜色"},
		{Name: "showInfo", Type: "boolean", Default: "true", Desc: "是否显示进度数值或状态图标"},
		{Name: "status", Type: "string", Default: "-", Desc: "状态，可选：`success` `exception` `normal` `active"},
		{Name: "strokeColor", Type: "string", Default: "-", Desc: "进度条的色彩"},
		{Name: "strokeLinecap", Type: "round | butt | square，区别详见 [stroke-linecap](https:", Default: "round", Desc: "进度条的样式"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "success", Type: "{ percent: number, strokeColor: string }", Default: "-", Desc: "成功进度条相关配置"},
		{Name: "trailColor", Type: "string", Default: "-", Desc: "未完成的分段的颜色。已废弃，请使用 `railColor`"},
		{Name: "type", Type: "string", Default: "line", Desc: "类型，可选 `line` `circle` `dashboard`"},
		{Name: "size", Type: "number | \\[number | string, number] | { width: num", Default: "\"medium\"", Desc: "进度条的尺寸"},
		{Name: "steps", Type: "number", Default: "-", Desc: "进度条总共步数"},
		{Name: "rounding", Type: "(step: number) => number", Default: "Math.round", Desc: "用于四舍五入数值的函数"},
		{Name: "percentPosition", Type: "{ align: string; type: string }", Default: "{ align: \\\"end\\\", type: \\\"outer\\\" }", Desc: "进度数值位置，传入对象，`align` 表示数值的水平位置，`type` 表示数值在进度"},
		{Name: "strokeWidth", Type: "number", Default: "6", Desc: "圆形进度条线的宽度，单位是进度条画布宽度的百分比"},
		{Name: "gapDegree", Type: "number", Default: "75", Desc: "仪表盘进度条缺口角度，可取值 0 ~ 295"},
		{Name: "gapPlacement", Type: "top | bottom | start | end", Default: "bottom", Desc: "仪表盘进度条缺口位置"},
		{Name: "gapPosition", Type: "top | bottom | left | right", Default: "bottom", Desc: "仪表盘进度条缺口位置，请使用 `gapPlacement` 替换"},
	}
}
