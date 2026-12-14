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

// spaceAPITable 桌面等价功能行（官方 16 逐名镜像，Space + Space.Compact + Space.Addon）。
func spaceAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "align", Type: "start | end |center |baseline", Default: "-", Desc: "对齐方式"},
		{Name: "classNames", Type: "Record<[SemanticDOM](#semantic-dom), string> | (in", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class，支持对象或函数"},
		{Name: "direction", Type: "vertical | horizontal", Default: "horizontal", Desc: "间距方向"},
		{Name: "orientation", Type: "vertical | horizontal", Default: "horizontal", Desc: "间距方向"},
		{Name: "size", Type: "[Size](#size) | [Size\\[\\]](#size)", Default: "small", Desc: "间距大小"},
		{Name: "split", Type: "ReactNode", Default: "-", Desc: "设置分隔符, 请使用 `separator` 替换"},
		{Name: "separator", Type: "ReactNode", Default: "-", Desc: "设置分隔符"},
		{Name: "styles", Type: "Record<[SemanticDOM](#semantic-dom), CSSProperties", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style，支持对象或函数"},
		{Name: "vertical", Type: "boolean", Default: "false", Desc: "是否垂直，和 `orientation` 同时配置以 `orientation` 优先"},
		{Name: "wrap", Type: "boolean", Default: "false", Desc: "是否自动换行，仅在 `horizontal` 时有效"},
		{Name: "direction (Compact)", Type: "vertical | horizontal", Default: "horizontal", Desc: "[Compact] 排列方向"},
		{Name: "orientation (Compact)", Type: "vertical | horizontal", Default: "horizontal", Desc: "[Compact] 排列方向（优先）"},
		{Name: "size (Compact)", Type: "Size", Default: "small", Desc: "[Compact] 子组件大小级联"},
		{Name: "vertical (Compact)", Type: "boolean", Default: "false", Desc: "[Compact] 是否垂直"},
		{Name: "block", Type: "boolean", Default: "false", Desc: "将宽度调整为父元素宽度的选项"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "自定义内容"},
	}
}
