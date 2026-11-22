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

// timelineAPITable 桌面等价功能行（官方 Timeline 9 + Items 8 逐名镜像 + 扩展）。
func timelineAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "mode", Type: "start | alternate | end", Default: "start", Desc: "[Timeline] 布局模式（vertical）"},
		{Name: "pending", Type: "ReactNode", Default: "false", Desc: "[Timeline] 幽灵节点（文本）"},
		{Name: "pendingDot", Type: "ReactNode", Default: "LoadingOutlined", Desc: "[Timeline] 幽灵节点图标（默认 loading spin）"},
		{Name: "reverse", Type: "boolean", Default: "false", Desc: "[Timeline] 逆序"},
		{Name: "items", Type: "Items[]", Default: "-", Desc: "[Timeline] 时间轴项"},
		{Name: "orientation", Type: "vertical | horizontal", Default: "vertical", Desc: "[Timeline] 方向（horizontal 挂账 DIFF-004）"},
		{Name: "titleSpan", Type: "number | string", Default: "12", Desc: "[Timeline] 标题跨度（horizontal 面，挂账 DIFF-004）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Timeline] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Timeline] 语义样式（类型化面 DIFF-005）"},
		{Name: "items[].color", Type: "string", Default: "blue", Desc: "[Items] 颜色（blue/red/green/gray）"},
		{Name: "items[].content", Type: "ReactNode", Default: "-", Desc: "[Items] 内容"},
		{Name: "items[].children", Type: "ReactNode", Default: "-", Desc: "[Items] 内容（同 content）"},
		{Name: "items[].dot", Type: "ReactNode", Default: "-", Desc: "[Items] 自定义圆点（桌面类型化：图标名）"},
		{Name: "items[].icon", Type: "ReactNode", Default: "-", Desc: "[Items] 图标（同 dot 面）"},
		{Name: "items[].label", Type: "ReactNode", Default: "-", Desc: "[Items] 交替模式标签"},
		{Name: "items[].loading", Type: "boolean", Default: "false", Desc: "[Items] 点旋转"},
		{Name: "items[].placement", Type: "start | end", Default: "-", Desc: "[Items] 交替显式位置（mode=alternate 挂账 DIFF-006）"},
		{Name: "items[].position", Type: "start | end", Default: "-", Desc: "[Items] legacy 位置（同 placement）"},
		{Name: "items[].title", Type: "ReactNode", Default: "-", Desc: "[Items] horizontal 标题（挂账 DIFF-004）"},
		{Name: "items[].variant", Type: "filled | outlined", Default: "outlined", Desc: "[Items] 点形态（挂账 DIFF-006）"},
	}
}
