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

// qrCodeAPITable 桌面等价功能行（官方 15 逐名镜像 + 扩展）。
// 行数 ≥ official.json API 数（audit L1 apiRows 断言数据源）。
func qrCodeAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "value", Type: "string | string[]", Default: "-", Desc: "[QRCode] 扫描内容（空→不渲染；string[] 取首值编码）"},
		{Name: "type", Type: "canvas | svg", Default: "canvas", Desc: "[QRCode] 渲染类型（桌面同画矩阵，仅语义标签 DIFF-005）"},
		{Name: "icon", Type: "string", Default: "-", Desc: "[QRCode] 中心图（禁图资产：IconBuf 内存缓冲；字符串画占位 DIFF-004）"},
		{Name: "size", Type: "number", Default: "160", Desc: "[QRCode] 外框边长"},
		{Name: "iconSize", Type: "number | {w,h}", Default: "40", Desc: "[QRCode] 中心图尺寸"},
		{Name: "color", Type: "string", Default: "#000", Desc: "[QRCode] 模块前景色（默认走 colorText）"},
		{Name: "classNames", Type: "Record<SemanticDOM,string>", Default: "-", Desc: "[QRCode] 语义类名（桌面无 class 语义 DIFF-003）"},
		{Name: "bgColor", Type: "string", Default: "transparent", Desc: "[QRCode] 模块背景色"},
		{Name: "marginSize", Type: "number", Default: "0", Desc: "[QRCode] 安静区模块数（0=无留白）"},
		{Name: "bordered", Type: "boolean", Default: "true", Desc: "[QRCode] 是否边框+内边距"},
		{Name: "errorLevel", Type: "L | M | Q | H", Default: "M", Desc: "[QRCode] 纠错等级"},
		{Name: "boostLevel", Type: "boolean", Default: "true", Desc: "[QRCode] 自动抬升纠错等级"},
		{Name: "status", Type: "active | expired | loading | scanned", Default: "active", Desc: "[QRCode] 二维码状态"},
		{Name: "statusRender", Type: "(info)=>Widget", Default: "-", Desc: "[QRCode] 自定义状态渲染器"},
		{Name: "styles", Type: "Record<SemanticDOM,CSSProperties>", Default: "-", Desc: "[QRCode] 语义样式（类型化 RootBg/RootBorder/CoverBg/CoverColor）"},
	}
}
