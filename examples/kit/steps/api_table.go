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

// stepsAPITable 桌面等价功能行（官方 25 去重逐名镜像，含 StepItem）。
func stepsAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "current", Type: "number", Default: "0", Desc: "指定当前步骤，从 0 开始记数。在子 Step 元素中，可以通过 `status` 属性"},
		{Name: "direction", Type: "string", Default: "horizontal", Desc: "指定步骤条方向。目前支持水平（`horizontal`）和竖直（`vertical`）两"},
		{Name: "iconRender", Type: "(oriNode, info: { index, active, item }) => ReactN", Default: "-", Desc: "自定义渲染图标，请优先使用 `items.icon`"},
		{Name: "initial", Type: "number", Default: "0", Desc: "起始序号，从 0 开始记数"},
		{Name: "labelPlacement", Type: "string", Default: "horizontal", Desc: "指定标签放置位置，默认水平放图标右侧，可选 `vertical` 放图标下方"},
		{Name: "maxCount", Type: "number", Default: "-", Desc: "最大可见步骤项数量（`>= 3`）。超出数量的步骤区间会聚合成禁用的省略号步骤。"},
		{Name: "orientation", Type: "string", Default: "horizontal", Desc: "指定步骤条方向。目前支持水平（`horizontal`）和竖直（`vertical`）两"},
		{Name: "percent", Type: "number", Default: "-", Desc: "当前 `process` 步骤显示的进度条进度（只对基本类型的 Steps 生效）"},
		{Name: "progressDot", Type: "boolean | (iconDot, { index, status, title, conten", Default: "false", Desc: "点状步骤条，可以设置为一个 function，请使用 `type=\"dot\"` 替代。`"},
		{Name: "responsive", Type: "boolean", Default: "true", Desc: "当屏幕宽度小于 `532px` 时自动变为垂直模式"},
		{Name: "size", Type: "string", Default: "medium", Desc: "指定大小，目前支持普通（`medium`）和迷你（`small`）"},
		{Name: "status", Type: "string", Default: "process", Desc: "指定当前步骤的状态，可选 `wait` `process` `finish` `erro"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "titlePlacement", Type: "string", Default: "horizontal", Desc: "指定标签放置位置，默认水平放图标右侧，可选 `vertical` 放图标下方"},
		{Name: "type", Type: "string", Default: "default", Desc: "步骤条类型，可选 `default` `dot` `inline` `navigatio"},
		{Name: "variant", Type: "filled | outlined", Default: "filled", Desc: "设置样式变体"},
		{Name: "onChange", Type: "(current) => void", Default: "-", Desc: "点击切换步骤时触发"},
		{Name: "items", Type: "[StepItem](#stepitem)", Default: "[]", Desc: "配置选项卡内容"},
		{Name: "content", Type: "ReactNode", Default: "-", Desc: "步骤的详情描述，可选"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "步骤的详情描述，可选"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "禁用点击"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "步骤图标的类型，可选"},
		{Name: "subTitle", Type: "ReactNode", Default: "-", Desc: "子标题"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "标题"},
	}
}
