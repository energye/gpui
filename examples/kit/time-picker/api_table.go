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

// timePickerAPITable 桌面等价功能行（官方 38 逐名镜像）。
func timePickerAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "allowClear", Type: "boolean | { clearIcon?: ReactNode }", Default: "true", Desc: "自定义清除按钮"},
		{Name: "addon", Type: "() => ReactNode", Default: "-", Desc: "TimePicker 面板底部的附加内容渲染函数，请使用 `"},
		{Name: "cellRender", Type: "(current: number, info: { originNode: React.Re", Default: "-", Desc: "自定义单元格的内容"},
		{Name: "changeOnScroll", Type: "boolean", Default: "false", Desc: "在滚动时改变选择值"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> |", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "defaultValue", Type: "[dayjs](http://day.js.org/)", Default: "-", Desc: "默认时间"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "禁用全部操作"},
		{Name: "disabledTime", Type: "[DisabledTime](#disabledtime)", Default: "-", Desc: "不可选择的时间"},
		{Name: "format", Type: "string", Default: "`HH:mm:ss`", Desc: "展示的时间格式"},
		{Name: "getPopupContainer", Type: "function(trigger)", Default: "-", Desc: "定义浮层的容器，默认为 body 上新建 div"},
		{Name: "hideDisabledOptions", Type: "boolean", Default: "false", Desc: "隐藏禁止选择的选项"},
		{Name: "hourStep", Type: "number", Default: "1", Desc: "小时选项间隔"},
		{Name: "inputReadOnly", Type: "boolean", Default: "false", Desc: "设置输入框为只读（避免在移动设备上打开虚拟键盘）"},
		{Name: "minuteStep", Type: "number", Default: "1", Desc: "分钟选项间隔"},
		{Name: "needConfirm", Type: "boolean", Default: "-", Desc: "是否需要确认按钮，为 `false` 时失去焦点即代表选择"},
		{Name: "open", Type: "boolean", Default: "false", Desc: "面板是否打开"},
		{Name: "placeholder", Type: "string | \\[string, string]", Default: "`请选择时间`", Desc: "没有值的时候显示的内容"},
		{Name: "placement", Type: "`bottomLeft` `bottomRight` `topLeft` `topRight", Default: "bottomLeft", Desc: "选择框弹出的位置"},
		{Name: "popupClassName", Type: "string", Default: "-", Desc: "弹出层类名，请使用 `classNames.popup` 替"},
		{Name: "popupStyle", Type: "object", Default: "-", Desc: "弹出层样式对象, 请使用 `styles.popup` 替换"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "自定义前缀"},
		{Name: "previewValue", Type: "false | hover", Default: "hover", Desc: "当用户选择时间悬停选项时，输入字段的值会发生临时更改"},
		{Name: "renderExtraFooter", Type: "() => ReactNode", Default: "-", Desc: "选择框底部显示自定义的内容"},
		{Name: "secondStep", Type: "number", Default: "1", Desc: "秒选项间隔"},
		{Name: "showNow", Type: "boolean", Default: "-", Desc: "面板是否显示“此刻”按钮"},
		{Name: "size", Type: "`large` | `medium` | `small`", Default: "-", Desc: "输入框大小，`large` 高度为 40px，`small`"},
		{Name: "status", Type: "'error' | 'warning' | 'success' | 'validating'", Default: "-", Desc: "设置校验状态"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProper", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或"},
		{Name: "suffixIcon", Type: "ReactNode", Default: "-", Desc: "自定义的选择框后缀图标"},
		{Name: "use12Hours", Type: "boolean", Default: "false", Desc: "使用 12 小时制，为 true 时 `format` 默认"},
		{Name: "value", Type: "[dayjs](http://day.js.org/)", Default: "-", Desc: "当前时间"},
		{Name: "variant", Type: "`outlined` | `borderless` | `filled` | `underl", Default: "`outlined`", Desc: "形态变体"},
		{Name: "onCalendarChange", Type: "function(dates: \\[dayjs, dayjs], dateStrings:", Default: "-", Desc: "待选日期发生变化的回调。`info` 参数自 4.4.0 添"},
		{Name: "onChange", Type: "function(time: dayjs, timeString: string): voi", Default: "-", Desc: "时间发生变化的回调"},
		{Name: "onClear", Type: "() => void", Default: "-", Desc: "点击清除按钮时的回调"},
		{Name: "onOpenChange", Type: "(open: boolean) => void", Default: "-", Desc: "面板打开/关闭时的回调"},
		{Name: "RangePicker:disabledTime", Type: "[RangeDisabledTime](#rangedisabledtime)", Default: "-", Desc: "不可选择的时间"},
		{Name: "RangePicker:order", Type: "boolean", Default: "true", Desc: "始末时间是否自动排序"},
	}
}
