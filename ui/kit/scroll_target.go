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

// ScrollTarget is the typed host scroll container contract used by Affix and
// FloatButton.BackTop（官方 target 自定义容器的桌面等价：宿主实现滚动读数/
// 订阅/回顶）。
type ScrollTarget interface {
	ScrollY() float64
	ViewportH() float64
	AddScrollHandler(func(y float64)) (remove func())
	ScrollToTop(durationMS int)
}
