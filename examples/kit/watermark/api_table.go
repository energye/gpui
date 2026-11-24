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

// watermarkAPITable 桌面等价功能行（官方 19 行逐名镜像：Watermark ＋
// WatermarkText ＋ Font 三张表）。
func watermarkAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "width", Type: "number", Default: "120", Desc: "水印的宽度，`content` 的默认值为自身的宽度"},
		{Name: "height", Type: "number", Default: "64", Desc: "水印的高度，`content` 的默认值为自身的高度"},
		{Name: "inherit", Type: "boolean", Default: "true", Desc: "是否将水印传导给弹出组件如 Modal、Drawer"},
		{Name: "rotate", Type: "number", Default: "-22", Desc: "水印绘制时，旋转的角度，单位 `°`"},
		{Name: "zIndex", Type: "number", Default: "999", Desc: "追加的水印元素的 z-index"},
		{Name: "image", Type: "string", Default: "-", Desc: "图片源，建议导出 2 倍或 3 倍图，优先级高 (支持 base64 格式)"},
		{Name: "content", Type: "string | [WatermarkText](#watermarktext) | (string | [Wat", Default: "-", Desc: "水印文字内容"},
		{Name: "font", Type: "[Font](#font)", Default: "[Font](#font)", Desc: "文字样式"},
		{Name: "gap", Type: "\\[number, number\\]", Default: "\\[100, 100\\]", Desc: "水印之间的间距"},
		{Name: "offset", Type: "\\[number, number\\]", Default: "\\[gap\\[0\\]/2, gap\\[1\\]/2\\]", Desc: "水印距离容器左上角的偏移量，默认为 `gap/2`"},
		{Name: "onRemove", Type: "`() => void`", Default: "-", Desc: "水印因 DOM 变更被移除时触发的回调"},
		{Name: "font", Type: "[Font](#font)", Default: "-", Desc: "自定义单行文字样式（WatermarkText）"},
		{Name: "text", Type: "string", Default: "-", Desc: "单行文字内容（WatermarkText）"},
		{Name: "color", Type: "CanvasFillStrokeStyles.fillStyle", Default: "rgba(0,0,0,.15)", Desc: "字体颜色"},
		{Name: "fontSize", Type: "number", Default: "16", Desc: "字体大小"},
		{Name: "fontWeight", Type: "`normal` | `lighter` | `bold` | `bolder` | number", Default: "normal", Desc: "字体粗细"},
		{Name: "fontFamily", Type: "string", Default: "sans-serif", Desc: "字体类型"},
		{Name: "fontStyle", Type: "`none` | `normal` | `italic` | `oblique`", Default: "normal", Desc: "字体样式"},
		{Name: "textAlign", Type: "CanvasTextAlign", Default: "`center`", Desc: "指定文本对齐方向"},
	}
}