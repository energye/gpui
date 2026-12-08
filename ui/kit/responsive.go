//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// responsive.go — 响应式断点共享面（官方 _util/responsiveObserver 的桌面等价）。
// 官方用 matchMedia 订阅窗口宽度；即时模式在每次 rebuild 由宽度算 ScreenMap，
// 窗口 resize 经既有 OnResize 驱动重建，不做媒体查询监听。

// Breakpoint names one responsive breakpoint.
type Breakpoint string

const (
	BreakpointXXXL Breakpoint = "xxxl" // >=1920
	BreakpointXXL  Breakpoint = "xxl"  // >=1600
	BreakpointXL   Breakpoint = "xl"   // >=1200
	BreakpointLG   Breakpoint = "lg"   // >=992
	BreakpointMD   Breakpoint = "md"   // >=768
	BreakpointSM   Breakpoint = "sm"   // >=576
	BreakpointXS   Breakpoint = "xs"   // <576
)

// ResponsiveArray lists breakpoints largest first (official order).
var ResponsiveArray = []Breakpoint{
	BreakpointXXXL, BreakpointXXL, BreakpointXL, BreakpointLG,
	BreakpointMD, BreakpointSM, BreakpointXS,
}

// ScreenMap reports which breakpoints the viewport currently satisfies.
type ScreenMap map[string]bool

// ScreenSizeMap maps a breakpoint to a numeric value.
type ScreenSizeMap map[string]float64

// BreakpointMin returns the min width (official screen<BP>Min token).
func BreakpointMin(b Breakpoint) float64 {
	switch b {
	case BreakpointXXXL:
		return 1920
	case BreakpointXXL:
		return 1600
	case BreakpointXL:
		return 1200
	case BreakpointLG:
		return 992
	case BreakpointMD:
		return 768
	case BreakpointSM:
		return 576
	}
	return 0
}

// BreakpointValid reports whether b is one of the official breakpoints.
func BreakpointValid(b Breakpoint) bool {
	switch b {
	case BreakpointXXXL, BreakpointXXL, BreakpointXL, BreakpointLG,
		BreakpointMD, BreakpointSM, BreakpointXS:
		return true
	}
	return false
}

// BreakpointMax returns the upper bound (official screen<BP>Max token):
// xs 575, sm 767, md 991, lg 1199, xl 1599, xxl 1919, xxxl ∞.
func BreakpointMax(b Breakpoint) float64 {
	switch b {
	case BreakpointXS:
		return 575
	case BreakpointSM:
		return 767
	case BreakpointMD:
		return 991
	case BreakpointLG:
		return 1199
	case BreakpointXL:
		return 1599
	case BreakpointXXL:
		return 1919
	}
	return 0
}

// ScreensOf builds the ScreenMap for a viewport width.
func ScreensOf(width float64) ScreenMap {
	return ScreenMap{
		"xs":   width < BreakpointMin(BreakpointSM),
		"sm":   width >= BreakpointMin(BreakpointSM),
		"md":   width >= BreakpointMin(BreakpointMD),
		"lg":   width >= BreakpointMin(BreakpointLG),
		"xl":   width >= BreakpointMin(BreakpointXL),
		"xxl":  width >= BreakpointMin(BreakpointXXL),
		"xxxl": width >= BreakpointMin(BreakpointXXXL),
	}
}

// BreakpointOf returns the largest breakpoint the width satisfies.
func BreakpointOf(width float64) Breakpoint {
	screens := ScreensOf(width)
	for _, b := range ResponsiveArray {
		if screens[string(b)] {
			return b
		}
	}
	return BreakpointXS
}

// MatchScreen returns the value of the largest matching breakpoint (official
// matchScreen: responsiveArray order, first active key with a value wins).
func MatchScreen(screens ScreenMap, sizes ScreenSizeMap) (float64, bool) {
	if screens == nil || sizes == nil {
		return 0, false
	}
	for _, b := range ResponsiveArray {
		if screens[string(b)] {
			if v, ok := sizes[string(b)]; ok {
				return v, true
			}
		}
	}
	return 0, false
}

// MatchScreenInt is MatchScreen for int maps (responsive columns etc).
func MatchScreenInt(screens ScreenMap, sizes map[string]int) (int, bool) {
	if screens == nil || sizes == nil {
		return 0, false
	}
	for _, b := range ResponsiveArray {
		if screens[string(b)] {
			if v, ok := sizes[string(b)]; ok {
				return v, true
			}
		}
	}
	return 0, false
}

// BreakpointBelow reports whether width is below the breakpoint's max (official
// Sider `max-width: dimensionMaxMap[breakpoint]` MQL).
func BreakpointBelow(width float64, b Breakpoint) bool {
	if b == BreakpointXS {
		return width <= BreakpointMax(BreakpointXS)
	}
	return width < BreakpointMin(b)
}

// screensFor resolves the ScreenMap for a build: an explicit prop wins, else
// the live window width (auto resize plumbing), else nil (headless/no window).
func screensFor(ctx BuildContext, explicit ScreenMap) ScreenMap {
	if explicit != nil {
		return explicit
	}
	if ctx != nil {
		if w := ctx.Window(); w != nil {
			return w.Screens()
		}
	}
	return nil
}
