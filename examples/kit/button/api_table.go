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

// buttonAPITable 桌面等价功能行（官方 21 逐名镜像 + 扩展）。
func buttonAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "color", Type: "default | primary | danger | Preset", Default: "solid 时 primary", Desc: "[Button] 颜色（preset 20 色挂账 DIFF-004）"},
		{Name: "variant", Type: "solid | outlined | dashed | filled | text | link", Default: "solid", Desc: "[Button] 变体"},
		{Name: "title/children", Type: "ReactNode", Default: "-", Desc: "[Button] 内容"},
		{Name: "size", Type: "large | middle | small", Default: "middle", Desc: "[Button] 尺寸（32/24/40）"},
		{Name: "disabled", Type: "boolean", Default: "false", Desc: "[Button] 禁用（containerDisabled 底/textDisabled 字）"},
		{Name: "loading", Type: "boolean | {delay, icon}", Default: "false", Desc: "[Button] 加载（spin 图标+阻断点击；delay 挂账 DIFF-006）"},
		{Name: "block", Type: "boolean", Default: "false", Desc: "[Button] 铺满容器宽"},
		{Name: "ghost", Type: "boolean", Default: "false", Desc: "[Button] 透明底（outlined/dashed ghost 面）"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[Button] 图标（桌面类型化：图标名 outlined）"},
		{Name: "iconPlacement", Type: "start | end", Default: "start", Desc: "[Button] 图标位置"},
		{Name: "autoInsertSpace", Type: "boolean", Default: "true", Desc: "[Button] 两汉字插空格"},
		{Name: "href", Type: "string", Default: "-", Desc: "[Button] 链接（a 标签渲染挂账 DIFF-006）"},
		{Name: "danger", Type: "boolean", Default: "false", Desc: "[Button] legacy danger（=color danger）"},
		{Name: "htmlType", Type: "submit | reset | button", Default: "button", Desc: "[Button] html 类型（web 专属）"},
		{Name: "onTap/onClick", Type: "(e)=>void", Default: "-", Desc: "[Button] 点击回调"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Button] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Button] 语义样式（类型化 Bg/Color）"},
		{Name: "Group", Type: "legacy", Default: "-", Desc: "[Button] 按钮组（legacy 挂账 DIFF-006）"},
	}
}
