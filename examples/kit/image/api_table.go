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

// imageAPITable 桌面等价功能行（官方 Image 9 镜像 + 扩展；Preview 全家桶
// 挂账 DIFF-003/F4）。行数 ≥ 官方 9。
func imageAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "src", Type: "string", Default: "-", Desc: "[Image] 图片地址（桌面等价：SrcBuf 内存缓冲；外源 URL 挂账 DIFF-002）"},
		{Name: "fallback", Type: "string", Default: "-", Desc: "[Image] 加载失败占位（缓冲等价）"},
		{Name: "width", Type: "string | number", Default: "-", Desc: "[Image] 宽（默认缓冲原始宽）"},
		{Name: "height", Type: "string | number", Default: "-", Desc: "[Image] 高（默认缓冲原始高）"},
		{Name: "alt", Type: "string", Default: "-", Desc: "[Image] 语义名（无障碍）"},
		{Name: "placeholder", Type: "ReactNode", Default: "-", Desc: "[Image] 加载占位（垫层）"},
		{Name: "preview", Type: "boolean | PreviewType", Default: "true", Desc: "[Image] 预览（F4 Modal/浮层挂账 DIFF-003）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[Image] 语义类名（DIFF-002 C11）"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[Image] 语义样式（类型化 Radius）"},
		{Name: "onError", Type: "(event)=>void", Default: "-", Desc: "[Image] 加载失败回调（fallback 链触发面挂账 DIFF-003）"},
		{Name: "Preview 全家桶", Type: "PreviewConfig/PreviewGroup", Default: "-", Desc: "[Image] 预览浮层/缩放/旋转/分组（F4 整面挂账 DIFF-003）"},
	}
}
