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

// gridAPITable 桌面等价功能行（官方 17 去重逐名镜像，Row+Col）。
func gridAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "align", Type: "top | middle | bottom | stretch | {[key in 'xs' | ", Default: "top", Desc: "垂直对齐方式"},
		{Name: "gutter", Type: "number | string | object | array", Default: "0", Desc: "栅格间隔，可以写成[字符串CSS单位](https://developer.mozill"},
		{Name: "justify", Type: "start | end | center | space-around | space-betwee", Default: "start", Desc: "水平排列方式"},
		{Name: "wrap", Type: "boolean", Default: "true", Desc: "是否自动换行"},
		{Name: "flex", Type: "string | number", Default: "-", Desc: "flex 布局属性。数字类型对应 'flex: n n auto'；字符串类型直接透传（"},
		{Name: "offset", Type: "number", Default: "0", Desc: "栅格左侧的间隔格数，间隔内不可以有栅格"},
		{Name: "order", Type: "number", Default: "0", Desc: "栅格顺序"},
		{Name: "pull", Type: "number", Default: "0", Desc: "栅格向左移动格数"},
		{Name: "push", Type: "number", Default: "0", Desc: "栅格向右移动格数"},
		{Name: "span", Type: "number", Default: "-", Desc: "栅格占位格数，为 0 时相当于 `display: none`"},
		{Name: "xs", Type: "number | object", Default: "-", Desc: "`窗口宽度 < 576px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
		{Name: "sm", Type: "number | object", Default: "-", Desc: "`窗口宽度 ≥ 576px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
		{Name: "md", Type: "number | object", Default: "-", Desc: "`窗口宽度 ≥ 768px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
		{Name: "lg", Type: "number | object", Default: "-", Desc: "`窗口宽度 ≥ 992px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
		{Name: "xl", Type: "number | object", Default: "-", Desc: "`窗口宽度 ≥ 1200px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
		{Name: "xxl", Type: "number | object", Default: "-", Desc: "`窗口宽度 ≥ 1600px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
		{Name: "xxxl", Type: "number | object", Default: "-", Desc: "`窗口宽度 ≥ 1920px` 响应式栅格，可为栅格数或一个包含其他属性的对象"},
	}
}
