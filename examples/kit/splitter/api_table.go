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

// splitterAPITable 桌面等价功能行（官方 20 去重逐名镜像，含 Splitter.Panel）。
func splitterAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "collapsible", Type: "{ motion?: boolean; icon?: { start?: ReactNode; en", Default: "-", Desc: "`motion` 是否开启折叠动画，`icon` 自定义折叠图标"},
		{Name: "collapsibleIcon", Type: "{start?: ReactNode; end?: ReactNode}", Default: "-", Desc: "折叠图标"},
		{Name: "destroyOnHidden", Type: "boolean", Default: "false", Desc: "折叠时（size 为 0）销毁面板内容，应用于所有面板，可在单个面板上覆盖"},
		{Name: "draggerIcon", Type: "ReactNode", Default: "-", Desc: "拖拽图标"},
		{Name: "layout", Type: "horizontal | vertical", Default: "horizontal", Desc: "布局方向"},
		{Name: "lazy", Type: "boolean", Default: "false", Desc: "延迟渲染模式"},
		{Name: "onCollapse", Type: "(collapsed: boolean[], sizes: number[]) => void", Default: "-", Desc: "展开-收起时回调"},
		{Name: "orientation", Type: "horizontal | vertical", Default: "horizontal", Desc: "布局方向"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "vertical", Type: "boolean", Default: "false", Desc: "排列方向，与 `orientation` 同时存在，以 `orientation` 优先"},
		{Name: "onDraggerDoubleClick", Type: "(index: number) => void", Default: "-", Desc: "双击拖拽条回调"},
		{Name: "onResize", Type: "(sizes: number[]) => void", Default: "-", Desc: "面板大小变化回调"},
		{Name: "onResizeEnd", Type: "(sizes: number[]) => void", Default: "-", Desc: "拖拽结束回调"},
		{Name: "onResizeStart", Type: "(sizes: number[]) => void", Default: "-", Desc: "开始拖拽之前回调"},
		{Name: "defaultSize", Type: "number | string", Default: "-", Desc: "初始面板大小，支持数字 px 或者文字 '百分比%' 类型"},
		{Name: "max", Type: "number | string", Default: "-", Desc: "最大阈值，支持数字 px 或者文字 '百分比%' 类型"},
		{Name: "min", Type: "number | string", Default: "-", Desc: "最小阈值，支持数字 px 或者文字 '百分比%' 类型"},
		{Name: "resizable", Type: "boolean", Default: "true", Desc: "是否开启拖拽伸缩"},
		{Name: "size", Type: "number | string", Default: "-", Desc: "受控面板大小，支持数字 px 或者文字 '百分比%' 类型"},
	}
}
