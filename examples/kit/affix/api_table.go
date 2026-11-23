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

// affixAPITable 桌面等价功能行（官方 4 逐名镜像）。
func affixAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "offsetBottom", Type: "number", Default: "-", Desc: "距离窗口底部达到指定偏移量后触发"},
		{Name: "offsetTop", Type: "number", Default: "0", Desc: "距离窗口顶部达到指定偏移量后触发"},
		{Name: "target", Type: "() => Window | HTMLElement | null", Default: "() => window", Desc: "设置 `Affix` 需要监听其滚动事件的元素，值为一个返回对应 DOM 元素的函数"},
		{Name: "onChange", Type: "(affixed?: boolean) => void", Default: "-", Desc: "固定状态改变时触发的回调函数"},
	}
}
