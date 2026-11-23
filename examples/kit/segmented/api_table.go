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

// segmentedAPITable 桌面等价功能行（官方 13 主表 + SegmentedItemType 6 = 19 逐名镜像）。
// 行数 ≥ official.json API 数（audit L1 apiRows 断言数据源）。
func segmentedAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "block", Type: "boolean", Default: "false", Desc: "[Segmented] 宽度调整为父元素宽度的选项"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Segmented] 语义类名（桌面无 class 语义 DIFF-003）"},
		{Name: "defaultValue", Type: "string | number", Default: "options 首项", Desc: "[Segmented] 默认选中的值"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Segmented] 是否禁用"},
		{Name: "onChange", Type: "(value)=>void", Default: "-", Desc: "[Segmented] 选项变化回调"},
		{Name: "options", Type: "string[] | number[] | ItemType[]", Default: "[]", Desc: "[Segmented] 数据化配置选项"},
		{Name: "orientation", Type: "horizontal | vertical", Default: "horizontal", Desc: "[Segmented] 排列方向（与 vertical 优先）"},
		{Name: "size", Type: "large | medium | small", Default: "medium", Desc: "[Segmented] 控件尺寸"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Segmented] 语义样式（类型化 RootBg/RootRadius/IconColor/LabelColor）"},
		{Name: "vertical", Type: "boolean", Default: "false", Desc: "[Segmented] 垂直方向（orientation 优先）"},
		{Name: "value", Type: "string | number", Default: "-", Desc: "[Segmented] 当前选中值"},
		{Name: "shape", Type: "default | round", Default: "default", Desc: "[Segmented] 形状"},
		{Name: "name", Type: "string", Default: "-", Desc: "[Segmented] radio name（桌面无 input DIFF-004）"},
		{Name: "className", Type: "string", Default: "-", Desc: "[ItemType] 自定义类名（C11）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[ItemType] 分段项禁用"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[ItemType] 分段项图标（图标名等价）"},
		{Name: "label", Type: "ReactNode", Default: "-", Desc: "[ItemType] 分段项文本"},
		{Name: "tooltip", Type: "string | TooltipProps", Default: "-", Desc: "[ItemType] 工具提示（F4 浮层 DIFF-001）"},
		{Name: "value", Type: "string | number", Default: "-", Desc: "[ItemType] 分段项的值"},
	}
}
