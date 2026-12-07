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

// motion_ease.go — 官方 CSS 缓动曲线的共享求值器（cubic-bezier）。

// motionEase evaluates CSS `ease` = cubic-bezier(0.25, 0.1, 0.25, 1).
func motionEase(p float64) float64 {
	return cubicBezierY(p, 0.25, 0.1, 0.25, 1)
}

// cubicBezierY solves x(t)=p for a CSS cubic-bezier then reads y(t).
func cubicBezierY(p, x1, y1, x2, y2 float64) float64 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	bez := func(t, a, b float64) float64 {
		mt := 1 - t
		return 3*mt*mt*t*a + 3*mt*t*t*b + t*t*t
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		if bez(mid, x1, x2) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return bez((lo+hi)/2, y1, y2)
}
