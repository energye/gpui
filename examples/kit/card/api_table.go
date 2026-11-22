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

// cardAPITable 桌面等价功能行（官方 24 镜像 spec.api；web 专属标注 DIFF；
// loading/tabs 待 F5；扩展 children/body）。行数 26 ≥ 官方 24。
func cardAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "actions", Type: "Array<ReactNode>", Default: "-", Desc: "[Card] 底部操作组（图标名）"},
		{Name: "activeTabKey", Type: "string", Default: "-", Desc: "[Card] 当前页签（待 F5 Tabs）"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "[Card] 边框（legacy→variant）"},
		{Name: "bodyStyle", Type: "CSSProperties", Default: "-", Desc: "[Card] body 样式（DIFF-001 C11）"},
		{Name: "variant", Type: "outlined | borderless", Default: "outlined", Desc: "[Card] 变体"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Card] 语义类名（DIFF-002 C11）"},
		{Name: "cover", Type: "ReactNode", Default: "-", Desc: "[Card] 封面（禁图资产挂账）"},
		{Name: "defaultActiveTabKey", Type: "string", Default: "第一个", Desc: "[Card] 默认页签（待 F5）"},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "[Card] 右上角内容"},
		{Name: "hoverable", Type: "boolean", Default: "false", Desc: "[Card] 悬停阴影"},
		{Name: "headStyle", Type: "CSSProperties", Default: "-", Desc: "[Card] head 样式（DIFF-001 C11）"},
		{Name: "loading", Type: "boolean", Default: "false", Desc: "[Card] 加载（待 F5 Skeleton）"},
		{Name: "size", Type: "medium | small", Default: "medium", Desc: "[Card] 尺寸"},
		{Name: "tabBarExtraContent", Type: "ReactNode", Default: "-", Desc: "[Card] 页签额外（待 F5）"},
		{Name: "tabList", Type: "TabItemType[]", Default: "-", Desc: "[Card] 页签列表（待 F5）"},
		{Name: "tabProps", Type: "-", Default: "-", Desc: "[Card] 页签属性（待 F5）"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "[Card] 标题"},
		{Name: "type", Type: "string", Default: "-", Desc: "[Card] 类型（inner）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Card] 语义样式（CardStyles 类型化）"},
		{Name: "onTabChange", Type: "(key)=>void", Default: "-", Desc: "[Card] 页签切换（待 F5）"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Card 文档扩展] body 内容"},
		{Name: "body", Type: "Widget", Default: "-", Desc: "[Card 文档扩展] 自定义 body"},
		{Name: "avatar", Type: "ReactNode", Default: "-", Desc: "[Meta] 头像（组合窗另案）"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "[Meta] 描述"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "[Meta] 标题"},
		{Name: "hoverable", Type: "boolean", Default: "true", Desc: "[Grid] 悬停阴影"},
	}
}
