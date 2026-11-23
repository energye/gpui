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

// carouselAPITable 桌面等价功能行（官方 16 去重逐名镜像）。
func carouselAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "arrows", Type: "boolean", Default: "false", Desc: "是否显示箭头"},
		{Name: "autoplay", Type: "boolean | { dotDuration?: boolean }", Default: "false", Desc: "是否自动切换，如果为 object 可以指定 `dotDuration` 来展示指示点进"},
		{Name: "autoplaySpeed", Type: "number", Default: "3000", Desc: "自动切换的间隔（毫秒）"},
		{Name: "adaptiveHeight", Type: "boolean", Default: "false", Desc: "高度自适应"},
		{Name: "dotPlacement", Type: "string", Default: "bottom", Desc: "面板指示点位置，可选 `top` `bottom` `start` `end`"},
		{Name: "dotPosition", Type: "string", Default: "bottom", Desc: "面板指示点位置，可选 `top` `bottom` `left` `right` `st"},
		{Name: "dots", Type: "boolean | { className?: string }", Default: "true", Desc: "是否显示面板指示点，如果为 `object` 则可以指定 `dotsClass`"},
		{Name: "draggable", Type: "boolean", Default: "false", Desc: "是否启用拖拽切换"},
		{Name: "fade", Type: "boolean", Default: "false", Desc: "使用渐变切换动效"},
		{Name: "infinite", Type: "boolean", Default: "true", Desc: "是否无限循环切换（实现方式是复制两份 children 元素，如果子元素有副作用则可能会"},
		{Name: "speed", Type: "number", Default: "500", Desc: "切换动效的时间（毫秒）"},
		{Name: "easing", Type: "string", Default: "linear", Desc: "动画效果"},
		{Name: "effect", Type: "scrollx | fade", Default: "scrollx", Desc: "动画效果函数"},
		{Name: "afterChange", Type: "(current: number) => void", Default: "-", Desc: "切换面板的回调"},
		{Name: "beforeChange", Type: "(current: number, next: number) => void", Default: "-", Desc: "切换面板的回调"},
		{Name: "waitForAnimate", Type: "boolean", Default: "false", Desc: "是否等待切换动画"},
	}
}
