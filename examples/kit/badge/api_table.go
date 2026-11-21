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

// badgeAPITable 桌面等价功能行（官方 17 行镜像在 spec.api；classNames×2/
// styles×2 web 专属剔除 C11；文档扩展 children/href/countIcon/ribbon.children）。
// 行数 17 ≥ official.json api 数 17。
func badgeAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "color", Type: "string", Default: "-", Desc: "[Badge] 预设/自定义色"},
		{Name: "count", Type: "ReactNode", Default: "-", Desc: "[Badge] 展示数字（桌面 int + CountIcon）"},
		{Name: "dot", Type: "boolean", Default: "false", Desc: "[Badge] 小红点"},
		{Name: "offset", Type: "[number, number]", Default: "-", Desc: "[Badge] 位置偏移"},
		{Name: "overflowCount", Type: "number", Default: "99", Desc: "[Badge] 封顶数值"},
		{Name: "showZero", Type: "boolean", Default: "false", Desc: "[Badge] 0 时显示"},
		{Name: "size", Type: "medium | small", Default: "medium", Desc: "[Badge] 大小"},
		{Name: "status", Type: "success | processing | default | error | warning", Default: "-", Desc: "[Badge] 状态点"},
		{Name: "text", Type: "ReactNode", Default: "-", Desc: "[Badge] 状态文本"},
		{Name: "title", Type: "string | null | false", Default: "-", Desc: "[Badge] 悬停标题"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Badge 文档扩展] 包裹件（桌面 Child Widget）"},
		{Name: "href", Type: "string", Default: "-", Desc: "[Badge 文档扩展] 链接（桌面 OnLinkClick 回调，DIFF 导航）"},
		{Name: "countIcon", Type: "ReactNode", Default: "-", Desc: "[Badge 文档扩展] 自定义计数图标（count ReactNode 等价）"},
		{Name: "color", Type: "string", Default: "-", Desc: "[Ribbon] 预设/自定义色"},
		{Name: "placement", Type: "start | end", Default: "end", Desc: "[Ribbon] 位置"},
		{Name: "text", Type: "ReactNode", Default: "-", Desc: "[Ribbon] 缎带文本"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Ribbon 文档扩展] 包裹件"},
	}
}
