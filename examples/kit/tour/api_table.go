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

// tourAPITable 桌面等价功能行（官方 26 去重逐名镜像）。
func tourAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "actionsRender", Type: "(originNode, info) => ReactNode", Default: "-", Desc: "自定义操作按钮"},
		{Name: "arrow", Type: "boolean | { pointAtCenter: boolean}", Default: "true", Desc: "是否显示箭头，包含是否指向元素中心的配置"},
		{Name: "classNames", Type: "Record<SemanticDOM, string>", Default: "-", Desc: "用于自定义组件内部各语义化结构的 class"},
		{Name: "closeIcon", Type: "React.ReactNode", Default: "true", Desc: "自定义关闭按钮"},
		{Name: "cover", Type: "ReactNode", Default: "-", Desc: "展示的图片或者视频"},
		{Name: "current", Type: "number", Default: "-", Desc: "当前处于哪一步"},
		{Name: "description", Type: "ReactNode", Default: "-", Desc: "主要描述部分"},
		{Name: "disabledInteraction", Type: "boolean", Default: "false", Desc: "禁用高亮区域交互"},
		{Name: "gap", Type: "{ offset?; radius? }", Default: "{ offset?: 6 ; radius?: 2 }", Desc: "控制高亮区域的圆角边框和显示间距"},
		{Name: "getPopupContainer", Type: "(node) => HTMLElement", Default: "body", Desc: "设置 Tour 浮层的渲染节点"},
		{Name: "indicatorsRender", Type: "(current, total) => ReactNode", Default: "-", Desc: "自定义指示器"},
		{Name: "keyboard", Type: "boolean", Default: "true", Desc: "是否启用键盘快捷行为"},
		{Name: "mask", Type: "boolean | { style?; color? }", Default: "true", Desc: "是否启用蒙层，也可传入配置改变蒙层样式和填充色"},
		{Name: "nextButtonProps", Type: "{ children; onClick }", Default: "-", Desc: "下一步按钮的属性"},
		{Name: "onChange", Type: "(current: number) => void", Default: "-", Desc: "步骤改变时的回调"},
		{Name: "onClose", Type: "Function", Default: "-", Desc: "关闭引导时的回调函数"},
		{Name: "onFinish", Type: "Function", Default: "-", Desc: "引导完成时的回调"},
		{Name: "open", Type: "boolean", Default: "-", Desc: "打开引导"},
		{Name: "placement", Type: "enum(13)", Default: "bottom", Desc: "引导卡片相对于目标元素的位置"},
		{Name: "prevButtonProps", Type: "{ children; onClick }", Default: "-", Desc: "上一步按钮的属性"},
		{Name: "scrollIntoViewOptions", Type: "boolean | ScrollIntoViewOptions", Default: "true", Desc: "是否支持当前元素滚动到视窗内"},
		{Name: "styles", Type: "Record<SemanticDOM, CSSProperties>", Default: "-", Desc: "用于自定义组件内部各语义化结构的行内 style"},
		{Name: "target", Type: "() => HTMLElement | HTMLElement", Default: "-", Desc: "获取引导卡片指向的元素，为空时居中于屏幕"},
		{Name: "title", Type: "ReactNode", Default: "-", Desc: "标题"},
		{Name: "type", Type: "default | primary", Default: "default", Desc: "类型，影响底色与文字颜色"},
		{Name: "zIndex", Type: "number", Default: "1001", Desc: "Tour 的层级"},
	}
}
