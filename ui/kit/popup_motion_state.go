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

// popup_motion_state.go — 弹层（Tooltip/Popover/Popconfirm/Modal/Drawer）
// 共用的帧 ticker 启停接线；实例仍保留各自 enter/leave 回调。

import (
	"github.com/energye/gpui/ui/scheduler"
)

// popupMotionTicker drives one popupMotionState owner（generic scheduler ticker）.
type popupMotionTicker struct {
	ctx     BuildContext
	advance func(float64) bool
	onStop  func()
}

var _ scheduler.Ticker = (*popupMotionTicker)(nil)

func (t *popupMotionTicker) Tick(dt float64) bool {
	if t == nil || t.advance == nil {
		return false
	}
	if !t.advance(dt) {
		if t.ctx != nil && t.ctx.Window() != nil {
			t.ctx.Window().RemoveTicker(t)
		}
		if t.onStop != nil {
			t.onStop()
		}
		return false
	}
	return true
}

// syncPopupMotionTicker starts/stops a popup motion ticker for one owner.
func syncPopupMotionTicker(ctx BuildContext, ticker **popupMotionTicker, running bool, advance func(float64) bool) {
	w := ctx.Window()
	if w == nil {
		return
	}
	if running && *ticker == nil {
		t := &popupMotionTicker{ctx: ctx, advance: advance, onStop: func() { *ticker = nil }}
		*ticker = t
		w.AddTicker(t)
	}
	if !running && *ticker != nil {
		w.RemoveTicker(*ticker)
		*ticker = nil
	}
}
