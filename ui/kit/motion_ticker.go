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

// motion_ticker.go — 动效/宿主共用的 enter/leave 相位状态机与帧 ticker
// （弹层五组件 + Message/Notification + Wave 四组件）；各组件只保留绘制/回调。

import (
	"github.com/energye/gpui/ui/scheduler"
)

// popupMotionState carries one transition phase.
type popupMotionState struct {
	Progress  float64
	Closing   bool
	Animating bool
}

// BeginOpen resets the state for an entrance（motionOn=false snaps to 1）.
func (m *popupMotionState) BeginOpen(motionOn bool) {
	m.Progress = 1
	m.Closing = false
	m.Animating = false
	if motionOn {
		m.Progress = 0
		m.Animating = true
	}
}

// BeginClose starts a leave transition; returns false when motion is off
// (caller should finish immediately).
func (m *popupMotionState) BeginClose(motionOn bool) bool {
	if !motionOn {
		return false
	}
	m.Closing = true
	m.Animating = true
	if m.Progress <= 0 {
		m.Progress = 1
	}
	return true
}

// Step advances the transition. done=true means it reached an end state.
func (m *popupMotionState) Step(dt, duration float64, motionOn bool) (done bool) {
	if !motionOn {
		m.Progress = 1
		m.Animating = false
		return m.Closing
	}
	if duration <= 0 {
		duration = 0.2
	}
	step := dt / duration
	if m.Closing {
		m.Progress -= step
		if m.Progress <= 0 {
			m.Progress = 0
			return true
		}
		return false
	}
	if m.Progress < 1 {
		m.Progress += step
		if m.Progress >= 1 {
			m.Progress = 1
			return true
		}
	}
	return false
}

// Running reports an active enter/leave transition.
func (m *popupMotionState) Running(motionOn bool) bool {
	return m.Animating && motionOn
}

// kitMotionTicker drives one motion-state owner（generic scheduler ticker）.
type kitMotionTicker struct {
	ctx     BuildContext
	advance func(float64) bool
	onStop  func()
}

var _ scheduler.Ticker = (*kitMotionTicker)(nil)

func (t *kitMotionTicker) Tick(dt float64) bool {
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

// syncKitMotionTicker starts/stops a popup motion ticker for one owner.
func syncKitMotionTicker(ctx BuildContext, ticker **kitMotionTicker, running bool, advance func(float64) bool) {
	w := ctx.Window()
	if w == nil {
		return
	}
	if running && *ticker == nil {
		t := &kitMotionTicker{ctx: ctx, advance: advance, onStop: func() { *ticker = nil }}
		*ticker = t
		w.AddTicker(t)
	}
	if !running && *ticker != nil {
		w.RemoveTicker(*ticker)
		*ticker = nil
	}
}
