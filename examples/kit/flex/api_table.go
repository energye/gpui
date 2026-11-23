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

// flexAPITable 桌面等价功能行（官方 8 逐名镜像）。
func flexAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "vertical", Type: "boolean", Default: "false", Desc: "flex 主轴的方向是否垂直，使用 `flex-direction: column`"},
		{Name: "wrap", Type: "[flex-wrap](https://developer.mozilla.org/zh-CN/do", Default: "nowrap", Desc: "设置元素单行显示还是多行显示"},
		{Name: "justify", Type: "[justify-content](https://developer.mozilla.org/zh", Default: "normal", Desc: "设置元素在主轴方向上的对齐方式"},
		{Name: "align", Type: "[align-items](https://developer.mozilla.org/zh-CN/", Default: "normal", Desc: "设置元素在交叉轴方向上的对齐方式"},
		{Name: "flex", Type: "[flex](https://developer.mozilla.org/zh-CN/docs/We", Default: "normal", Desc: "flex CSS 简写属性"},
		{Name: "gap", Type: "small | medium | large | string | number", Default: "-", Desc: "设置网格之间的间隙"},
		{Name: "component", Type: "React.ComponentType", Default: "div", Desc: "自定义元素类型"},
		{Name: "orientation", Type: "horizontal | vertical", Default: "horizontal", Desc: "主轴的方向类型"},
	}
}
