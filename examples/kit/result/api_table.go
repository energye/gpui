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

// resultAPITable 桌面等价功能行（官方 7 镜像 + 扩展；web 专属标注 DIFF；
// extra Button 形态待 F2；_semantic/component-token/style-class 挂账）。
// 行数 ≥ 官方 7。
func resultAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "status", Type: "success | error | info | warning | 404 | 403 | 500", Default: "info", Desc: "[Result] 结果状态（404/403/500 走内置插画）"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "[Result] 标题（fontSizeHeading3 24 + lineHeightHeading3）"},
		{Name: "subTitle", Type: "ReactNode", Default: "-", Desc: "[Result] 副标题（colorTextDescription）"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[Result] 自定义图标（桌面类型化：图标名覆盖 status 默认 filled 图标）"},
		{Name: "extra", Type: "ReactNode", Default: "-", Desc: "[Result] 操作区（extraMargin paddingLG 0 0 0；Button 形态待 F2）"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Result] body 内容区（marginTop paddingLG + bg colorFillAlter）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Result] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Result] 语义样式（DIFF-003 类型化 IconColor）"},
		{Name: "Result.ErrorIconFill 等", Type: "内部", Default: "-", Desc: "[Result] 官方插画调色板（404/500/403 verbatim 实色）"},
	}
}
