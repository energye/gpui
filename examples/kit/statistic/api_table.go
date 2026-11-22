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

// statisticAPITable 桌面等价功能行（官方 Statistic 12 + Timer 8 = 20 逐名
// 镜像 + 扩展；animated 第三方 CountUp/component-token/style-class 挂账）。
func statisticAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "value", Type: "string | number", Default: "-", Desc: "[Statistic] 数值（number 千分位格式化；string 原样直出）"},
		{Name: "precision", Type: "number", Default: "-", Desc: "[Statistic] 小数位（number 值补齐）"},
		{Name: "groupSeparator", Type: "string", Default: ",", Desc: "[Statistic] 千分位分隔符"},
		{Name: "decimalSeparator", Type: "string", Default: ".", Desc: "[Statistic] 小数点分隔符"},
		{Name: "formatter", Type: "(value)=>ReactNode", Default: "-", Desc: "[Statistic] 自定义渲染（桌面类型化：数值→字符串函数；第三方 CountUp 挂账 DIFF-004）"},
		{Name: "prefix", Type: "ReactNode", Default: "-", Desc: "[Statistic] 前缀（Widget 组合；marginInlineEnd marginXXS）"},
		{Name: "suffix", Type: "ReactNode", Default: "-", Desc: "[Statistic] 后缀（marginInlineStart marginXXS）"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "[Statistic] 标题（colorTextDescription fontSize 14）"},
		{Name: "loading", Type: "boolean", Default: "false", Desc: "[Statistic] 加载态（待 F5 Skeleton DIFF-003）"},
		{Name: "valueStyle", Type: "CSSProperties", Default: "-", Desc: "[Statistic] 数值样式（DIFF-005 类型化 ValueColor）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Statistic] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Statistic] 语义样式（类型化 ValueColor/TitleColor）"},
		{Name: "Timer.format", Type: "string", Default: "HH:mm:ss", Desc: "[Timer] 时间格式（date-engine token HH/mm/ss/D/H/m/s）"},
		{Name: "Timer.value", Type: "number", Default: "-", Desc: "[Timer] 时间锚（countdown 剩余/countup 已过毫秒）"},
		{Name: "Timer.type", Type: "countdown | countup", Default: "countdown", Desc: "[Timer] 类型"},
		{Name: "Timer.prefix", Type: "ReactNode", Default: "-", Desc: "[Timer] 前缀"},
		{Name: "Timer.suffix", Type: "ReactNode", Default: "-", Desc: "[Timer] 后缀"},
		{Name: "Timer.title", Type: "ReactNode", Default: "-", Desc: "[Timer] 标题"},
		{Name: "Timer.valueStyle", Type: "CSSProperties", Default: "-", Desc: "[Timer] 数值样式（同 DIFF-005）"},
		{Name: "Timer.onFinish", Type: "()=>void", Default: "-", Desc: "[Timer] 倒计时归零回调（单次）"},
		{Name: "Timer.onChange", Type: "(val)=>void", Default: "-", Desc: "[Timer] 每整秒回调"},
		{Name: "Timer.TimeRange/正计时", Type: "-", Default: "-", Desc: "[Timer] 官方无此面；countup 已过毫秒面等价"},
	}
}
