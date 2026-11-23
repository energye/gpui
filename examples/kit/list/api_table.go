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

// listAPITable 桌面等价功能行（官方 32 去重逐名镜像，含 List.Item）。
func listAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "bordered", Type: "boolean", Default: "false", Desc: "是否展示边框"},
		{Name: "dataSource", Type: "any\\[]", Default: "-", Desc: "列表数据源"},
		{Name: "footer", Type: "ReactNode", Default: "-", Desc: "列表底部"},
		{Name: "grid", Type: "[object](#list-grid-props)", Default: "-", Desc: "列表栅格配置"},
		{Name: "header", Type: "ReactNode", Default: "-", Desc: "列表头部"},
		{Name: "itemLayout", Type: "string", Default: "-", Desc: "设置 `List.Item` 布局，设置成 `vertical` 则竖直样式显示，默认横"},
		{Name: "loading", Type: "boolean | [object](/components/spin-cn#api) ([更多](", Default: "false", Desc: "当卡片内容还在加载中时，可以用 `loading` 展示一个占位"},
		{Name: "loadMore", Type: "ReactNode", Default: "-", Desc: "加载更多"},
		{Name: "locale", Type: "object", Default: "{emptyText: 暂无数据}", Desc: "默认文案设置，目前包括空数据文案"},
		{Name: "pagination", Type: "boolean | object", Default: "false", Desc: "对应的 `pagination` 配置，设置 false 不显示"},
		{Name: "renderItem", Type: "(item: T, index: number) => ReactNode", Default: "-", Desc: "当使用 dataSource 时，可以用 `renderItem` 自定义渲染列表项"},
		{Name: "rowKey", Type: "keyof T | (item: T) => React.Key", Default: "\"key\"", Desc: "当 `renderItem` 自定义渲染列表项有效时，自定义每一行的 `key` 的获取"},
		{Name: "size", Type: "default | large | small", Default: "default", Desc: "list 的尺寸"},
		{Name: "split", Type: "boolean", Default: "true", Desc: "是否展示分割线"},
		{Name: "position", Type: "top | bottom | both", Default: "bottom", Desc: "指定分页显示的位置"},
		{Name: "align", Type: "start | center | end", Default: "end", Desc: "指定分页对齐的位置"},
		{Name: "column", Type: "number", Default: "-", Desc: "列数"},
		{Name: "gutter", Type: "number", Default: "0", Desc: "栅格间隔"},
		{Name: "xs", Type: "number", Default: "-", Desc: "`<576px` 展示的列数"},
		{Name: "sm", Type: "number", Default: "-", Desc: "`≥576px` 展示的列数"},
		{Name: "md", Type: "number", Default: "-", Desc: "`≥768px` 展示的列数"},
		{Name: "lg", Type: "number", Default: "-", Desc: "`≥992px` 展示的列数"},
		{Name: "xl", Type: "number", Default: "-", Desc: "`≥1200px` 展示的列数"},
		{Name: "xxl", Type: "number", Default: "-", Desc: "`≥1600px` 展示的列数"},
		{Name: "xxxl", Type: "number", Default: "-", Desc: "`≥1920px` 展示的列数"},
		{Name: "actions", Type: "Array&lt;ReactNode>", Default: "-", Desc: "列表操作组，根据 `itemLayout` 的不同，位置在卡片底部或者最右侧"},
		{Name: "classNames", Type: "[Record<actions | extra, string>](#semantic-dom)", Default: "-", Desc: "语义化结构 className"},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "额外内容，通常用在 `itemLayout` 为 `vertical` 的情况下，展示右"},
		{Name: "styles", Type: "[Record<actions | extra, CSSProperties>](#semantic", Default: "-", Desc: "语义化结构 style"},
		{Name: "avatar", Type: "ReactNode", Default: "-", Desc: "列表元素的图标"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "列表元素的描述内容"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "列表元素的标题"},
	}
}
