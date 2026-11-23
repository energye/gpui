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

// floatButtonAPITable 桌面等价功能行（官方 25 逐名镜像：共同14+Group7+BackTop4）。
func floatButtonAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[FloatButton] 自定义图标（图标名等价）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[FloatButton] 语义类名（C11 DIFF-003）"},
		{Name: "content", Type: "ReactNode", Default: "-", Desc: "[FloatButton] 文字内容（square 显示）"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "[FloatButton] 废弃，用 content"},
		{Name: "tooltip", Type: "ReactNode | TooltipProps", Default: "-", Desc: "[FloatButton] 气泡内容（F4 DIFF-001）"},
		{Name: "type", Type: "default | primary", Default: "default", Desc: "[FloatButton] 按钮类型"},
		{Name: "shape", Type: "circle | square", Default: "circle", Desc: "[FloatButton] 形状"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[FloatButton] 语义样式（C11）"},
		{Name: "onClick", Type: "(e)=>void", Default: "-", Desc: "[FloatButton] 点击回调"},
		{Name: "href", Type: "string", Default: "-", Desc: "[FloatButton] 跳转地址（DIFF-004 无 a）"},
		{Name: "target", Type: "string", Default: "-", Desc: "[FloatButton] a target（DIFF-004）"},
		{Name: "htmlType", Type: "submit | reset | button", Default: "button", Desc: "[FloatButton] 原生类型（DIFF-005）"},
		{Name: "badge", Type: "BadgeProps", Default: "-", Desc: "[FloatButton] 角标数字"},
		{Name: "disabled", Type: "boolean", Default: "-", Desc: "[FloatButton] 禁用"},
		{Name: "shape (Group)", Type: "circle | square", Default: "circle", Desc: "[Group] 包含按钮形状"},
		{Name: "trigger (Group)", Type: "click | hover", Default: "-", Desc: "[Group] 触发方式（菜单模式）"},
		{Name: "open (Group)", Type: "boolean", Default: "-", Desc: "[Group] 受控展开"},
		{Name: "closeIcon (Group)", Type: "ReactNode", Default: "CloseOutlined", Desc: "[Group] 自定义关闭按钮"},
		{Name: "placement (Group)", Type: "top | left | right | bottom", Default: "top", Desc: "[Group] 菜单弹出位置"},
		{Name: "onOpenChange (Group)", Type: "(open)=>void", Default: "-", Desc: "[Group] 展开收起回调"},
		{Name: "onClick (Group)", Type: "(e)=>void", Default: "-", Desc: "[Group] 菜单模式点击回调"},
		{Name: "duration (BackTop)", Type: "number", Default: "450", Desc: "[BackTop] 回顶时间"},
		{Name: "target (BackTop)", Type: "()=>HTMLElement", Default: "window", Desc: "[BackTop] 滚动宿主（DIFF-006）"},
		{Name: "visibilityHeight (BackTop)", Type: "number", Default: "400", Desc: "[BackTop] 出现高度阈值"},
		{Name: "onClick (BackTop)", Type: "()=>void", Default: "-", Desc: "[BackTop] 点击回调"},
	}
}
