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

// avatarAPITable 桌面等价功能行（官方 17 镜像在 spec.api；web 专属标注
// DIFF；文档扩展 children/sizeNum/group.children）。行数 20 ≥ 官方 17。
func avatarAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "alt", Type: "string", Default: "-", Desc: "[Avatar] 图像 alt（桌面 SrcBuf 等价）"},
		{Name: "gap", Type: "number", Default: "4", Desc: "[Avatar] 文本内边距"},
		{Name: "icon", Type: "ReactNode", Default: "-", Desc: "[Avatar] 图标（桌面图标名）"},
		{Name: "shape", Type: "circle | square", Default: "circle", Desc: "[Avatar] 形状"},
		{Name: "size", Type: "number | large | medium | small", Default: "medium", Desc: "[Avatar] 尺寸"},
		{Name: "src", Type: "string | ReactNode", Default: "-", Desc: "[Avatar] 图像（桌面 SrcBuf ImageBuf，DIFF 禁图资产）"},
		{Name: "onError", Type: "() => boolean", Default: "-", Desc: "[Avatar] 加载失败回退"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Avatar 文档扩展] 文本内容"},
		{Name: "sizeNum", Type: "number", Default: "-", Desc: "[Avatar 文档扩展] 自定义数值尺寸"},
		{Name: "srcSet", Type: "string", Default: "-", Desc: "[Avatar] 响应式图像（DIFF-001 web 专属）"},
		{Name: "crossOrigin", Type: "anonymous | use-credentials", Default: "-", Desc: "[Avatar] CORS（DIFF-002 web 专属）"},
		{Name: "draggable", Type: "boolean", Default: "false", Desc: "[Avatar] 拖拽（DIFF-003 web 专属）"},
		{Name: "max", Type: "{count, style}", Default: "-", Desc: "[Group] 最大数量+样式"},
		{Name: "maxCount", Type: "number", Default: "-", Desc: "[Group] 最大数量"},
		{Name: "maxStyle", Type: "CSSProperties", Default: "-", Desc: "[Group] +N 样式（DIFF-004 C11）"},
		{Name: "maxPopoverPlacement", Type: "top | bottom", Default: "top", Desc: "[Group] 弹出位置（待 F4 Popover）"},
		{Name: "maxPopoverTrigger", Type: "hover | focus | click", Default: "hover", Desc: "[Group] 弹出触发（待 F4 Popover）"},
		{Name: "size", Type: "number | large | medium | small", Default: "medium", Desc: "[Group] 统一尺寸"},
		{Name: "shape", Type: "circle | square", Default: "circle", Desc: "[Group] 统一形状"},
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "[Group 文档扩展] 头像列表"},
	}
}
