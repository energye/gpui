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

// descriptionsAPITable 桌面等价功能行（官方 12+4 逐名镜像 + 扩展）。
func descriptionsAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "bordered", Type: "boolean", Default: "false", Desc: "[Descriptions] 边框网格（colorSplit 边框+label 列 colorFillAlter 底）"},
		{Name: "colon", Type: "boolean", Default: "true", Desc: "[Descriptions] label 冒号（bordered 恒无）"},
		{Name: "column", Type: "number | Record<Breakpoint,number>", Default: "3", Desc: "[Descriptions] 每行列数（responsive 断点挂账 DIFF-004）"},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "[Descriptions] 操作区（header 右端 marginInlineStart auto）"},
		{Name: "items", Type: "DescriptionsItem[]", Default: "-", Desc: "[Descriptions] 描述项（label/children/span）"},
		{Name: "layout", Type: "horizontal | vertical", Default: "horizontal", Desc: "[Descriptions] 布局"},
		{Name: "size", Type: "large | medium | small", Default: "large", Desc: "[Descriptions] 尺寸（medium paddingSM/small paddingXS）"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "[Descriptions] 标题（fontSizeLG fontWeightStrong）"},
		{Name: "labelStyle", Type: "CSSProperties", Default: "-", Desc: "[Descriptions] label 样式（DIFF-005 类型化 LabelBg/LabelColor）"},
		{Name: "contentStyle", Type: "CSSProperties", Default: "-", Desc: "[Descriptions] 内容样式（类型化 ContentBg/ContentColor）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Descriptions] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Descriptions] 语义样式（类型化面）"},
		{Name: "items[].label", Type: "ReactNode", Default: "-", Desc: "[DescriptionsItem] 标签"},
		{Name: "items[].children", Type: "ReactNode", Default: "-", Desc: "[DescriptionsItem] 内容（桌面 string 或 Widget 组合）"},
		{Name: "items[].span", Type: "number | filled", Default: "1", Desc: "[DescriptionsItem] 占列数（filled 全行挂账 DIFF-006）"},
		{Name: "items[].labelStyle", Type: "CSSProperties", Default: "-", Desc: "[DescriptionsItem] label 样式（样式面挂账 DIFF-005）"},
	}
}
