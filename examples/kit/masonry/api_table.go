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

// masonryAPITable 桌面等价功能行（官方 13 行逐名镜像）。
func masonryAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (info: { prop", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "columns", Type: "`number | { xs?: number; sm?: number; md?: number }`", Default: "`3`", Desc: "列数，可以是固定值或响应式配置"},
		{Name: "fresh", Type: "`boolean`", Default: "`false`", Desc: "是否持续监听子项尺寸变化"},
		{Name: "gutter", Type: "[Gap](#gap) | \\[[Gap](#gap), [Gap](#gap)\\]", Default: "`0`", Desc: "间距，可以是固定值、响应式配置或水平垂直间距配置"},
		{Name: "items", Type: "[MasonryItem](#masonryitem)[]", Default: "-", Desc: "瀑布流项"},
		{Name: "itemRender", Type: "`(item: MasonryItem) => React.ReactNode`", Default: "-", Desc: "自定义项渲染"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties> | ((info", Default: "-", Desc: "语义化结构 style，支持对象和函数形式"},
		{Name: "onLayoutChange", Type: "`({ key: React.Key; column: number }[]) => void`", Default: "-", Desc: "列排序回调"},
		{Name: "children", Type: "`React.ReactNode`", Default: "-", Desc: "自定义展示内容，相对 `itemRender` 具有更高优先级"},
		{Name: "column", Type: "`number`", Default: "-", Desc: "自定义所在列"},
		{Name: "data", Type: "`T`", Default: "-", Desc: "自定义存储数据"},
		{Name: "height", Type: "`number`", Default: "-", Desc: "高度"},
		{Name: "key", Type: "`string` | `number`", Default: "-", Desc: "唯一标识"},
	}
}
