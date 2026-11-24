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

// calendarAPITable 桌面等价功能行（官方 calendar api 17 行逐名镜像）。
func calendarAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "cellRender", Type: "(current: Date, info: { prefixCls, originNode, today, range, type, locale }) => ReactNode", Default: "-", Desc: "自定义单元格内容（type=date|month）"},
		{Name: "classNames", Type: "Record<SemanticDOM, string> | (info: { props }) => ...", Default: "-", Desc: "语义化结构的 class（C11 挂账）"},
		{Name: "dateFullCellRender", Type: "(date: Date) => ReactNode", Default: "-", Desc: "（废弃）自定义日期整格，使用 fullCellRender"},
		{Name: "fullCellRender", Type: "(current: Date, info: {...}) => ReactNode", Default: "-", Desc: "自定义整格渲染"},
		{Name: "defaultValue", Type: "Date", Default: "-", Desc: "默认展示/选中日期"},
		{Name: "disabledDate", Type: "(currentDate: Date) => boolean", Default: "-", Desc: "不可选择的日期"},
		{Name: "fullscreen", Type: "boolean", Default: "true", Desc: "是否全屏显示（false=卡片模式）"},
		{Name: "showWeek", Type: "boolean", Default: "false", Desc: "是否显示周数列"},
		{Name: "styles", Type: "Record<SemanticDOM, CSSProperties> | (info) => ...", Default: "-", Desc: "语义化结构的行内样式（C11 挂账）"},
		{Name: "headerRender", Type: "function(object:{ value, type, onChange, onTypeChange })", Default: "-", Desc: "自定义头部内容"},
		{Name: "locale", Type: "object", Default: "{ lang: ... }", Desc: "国际化配置"},
		{Name: "mode", Type: "`month` \\| `year`", Default: "`month`", Desc: "初始面板模式"},
		{Name: "validRange", Type: "[Date, Date]", Default: "-", Desc: "有效展示区间（含两端）"},
		{Name: "value", Type: "Date", Default: "-", Desc: "受控展示/选中日期"},
		{Name: "onChange", Type: "function(date: Date)", Default: "-", Desc: "日期变化回调（与旧值不同日）"},
		{Name: "onPanelChange", Type: "function(date: Date, mode: string)", Default: "-", Desc: "面板年月或模式变化回调"},
		{Name: "onSelect", Type: "function(date: Date, info: { source: 'year'\\|'month'\\|'date'\\|'customize' })", Default: "-", Desc: "选择回调（含来源）"},
	}
}