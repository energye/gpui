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

// borderBeamAPITable 桌面等价功能行（官方 border-beam api 6 行逐名镜像）。
func borderBeamAPITable() []doc.APIRow {
	return []doc.APIRow{
		{Name: "children", Type: "ReactNode", Default: "-", Desc: "被装饰的容器内容（流光沿其边框运行）"},
		{Name: "color", Type: "string \\| { color: string; percent: number }[]", Default: "-", Desc: "流光颜色；单色或渐变停靠点数组，percent 用 0~100 输入区间，内部预留尾部透明过渡"},
		{Name: "duration", Type: "number", Default: "6", Desc: "流光完成一圈动画的时间（秒）"},
		{Name: "lineWidth", Type: "number \\| string", Default: "1px", Desc: "流光线宽，数字按像素"},
		{Name: "outset", Type: "number \\| string", Default: "-", Desc: "流光层相对容器边缘的外扩距离（负值外扩/px 字符串）"},
		{Name: "size", Type: "number \\| string", Default: "100", Desc: "流光可见段的长度，数字按像素"},
	}
}
