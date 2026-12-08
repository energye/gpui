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

// popup_chrome.go — 气泡类组件共用件：箭头盒定位 + 悬停开合延时。
// Tooltip/Popover（后续 Dropdown/Menu）共用单一实现，避免第二份副本。

import (
	"github.com/energye/gpui/ui/overlay"
)

// PopupArrowBox resolves the caret box in popup-local coordinates.
// 官方 DOM 读数：主边盒贴气泡边凸出 box（顶/底）、角位水平 12 / 垂直 8 内缩、
// 居中位对齐触发中心并夹在气泡内。
func PopupArrowBox(actual overlay.Placement, ow, oh, anchorCx, anchorCy, originX, originY, box float64) (x, y float64) {
	return PopupArrowBoxPoint(actual, ow, oh, anchorCx, anchorCy, originX, originY, box, false)
}

// PopupArrowBoxPoint is PopupArrowBox with official arrow.pointAtCenter:
// corner arrows aim at the anchor center instead of pinning to 12/8 insets.
func PopupArrowBoxPoint(actual overlay.Placement, ow, oh, anchorCx, anchorCy, originX, originY, box float64, pointAtCenter bool) (x, y float64) {
	cx := anchorCx - originX
	cy := anchorCy - originY
	clampF := func(v, lo, hi float64) float64 {
		if hi < lo {
			hi = lo
		}
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	switch actual {
	case overlay.Top, overlay.TopLeft, overlay.TopRight:
		y = oh
		switch actual {
		case overlay.TopLeft:
			if pointAtCenter {
				x = clampF(cx-box/2, 12, ow-box-12)
			} else {
				x = 12
			}
		case overlay.TopRight:
			if pointAtCenter {
				x = clampF(cx-box/2, 12, ow-box-12)
			} else {
				x = ow - box - 12
			}
		default:
			x = clampF(cx-box/2, 12, ow-box-12)
		}
	case overlay.Bottom, overlay.BottomLeft, overlay.BottomRight:
		y = -box
		switch actual {
		case overlay.BottomLeft:
			if pointAtCenter {
				x = clampF(cx-box/2, 12, ow-box-12)
			} else {
				x = 12
			}
		case overlay.BottomRight:
			if pointAtCenter {
				x = clampF(cx-box/2, 12, ow-box-12)
			} else {
				x = ow - box - 12
			}
		default:
			x = clampF(cx-box/2, 12, ow-box-12)
		}
	case overlay.Left, overlay.LeftTop, overlay.LeftBottom:
		x = ow
		switch actual {
		case overlay.LeftTop:
			if pointAtCenter {
				y = clampF(cy-box/2, 8, oh-box-8)
			} else {
				y = 8
			}
		case overlay.LeftBottom:
			if pointAtCenter {
				y = clampF(cy-box/2, 8, oh-box-8)
			} else {
				y = oh - box - 8
			}
		default:
			y = clampF(cy-box/2, 8, oh-box-8)
		}
	case overlay.Right, overlay.RightTop, overlay.RightBottom:
		x = -box
		switch actual {
		case overlay.RightTop:
			if pointAtCenter {
				y = clampF(cy-box/2, 8, oh-box-8)
			} else {
				y = 8
			}
		case overlay.RightBottom:
			if pointAtCenter {
				y = clampF(cy-box/2, 8, oh-box-8)
			} else {
				y = oh - box - 8
			}
		default:
			y = clampF(cy-box/2, 8, oh-box-8)
		}
	}
	return x, y
}

// hoverDelay fires one pending hover open/close after the configured
// mouseEnterDelay/mouseLeaveDelay through the window frame ticker.
type hoverDelay struct {
	win     *Window
	ticker  *hoverDelayTicker
	delay   float64
	elapsed float64
	fire    func()
}

type hoverDelayTicker struct{ d *hoverDelay }

func (t *hoverDelayTicker) Tick(dt float64) bool {
	d := t.d
	d.elapsed += dt
	if d.elapsed < d.delay {
		return true
	}
	fire := d.fire
	d.fire = nil
	if fire != nil {
		fire()
	}
	return false
}

// Schedule arms the delay; delay<=0 fires immediately.
func (d *hoverDelay) Schedule(delay float64, fire func()) {
	if delay <= 0 {
		d.Cancel()
		fire()
		return
	}
	d.delay = delay
	d.elapsed = 0
	d.fire = fire
	if d.win != nil {
		if d.ticker == nil {
			d.ticker = &hoverDelayTicker{d: d}
		}
		d.win.AddTicker(d.ticker)
	}
}

// Cancel unregisters a pending action.
func (d *hoverDelay) Cancel() {
	d.fire = nil
	if d.win != nil && d.ticker != nil {
		d.win.RemoveTicker(d.ticker)
	}
}
