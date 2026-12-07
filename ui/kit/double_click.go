//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// double_click.go — 双击判定共享常量（Slider 手柄双击 / Tree 节点双击）。
// 官方 400ms 窗口；命中半径沿用桌面 4px 抖动容差。

import "time"

const (
	doubleClickWindow = 400 * time.Millisecond
	doubleClickSlop   = 4.0
)
