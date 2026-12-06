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

// modal_state.go — Modal 声明式 Widget（Flutter W1-W7）。open 时全屏叠遮罩+面板；
// Build 注册 modal 浮层计数（K4）与窗口 Esc 拦截（keyboard 选项）。

import (
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/scheduler"
)

// Modal builds one antd Modal（声明式入口）.
func Modal(props ModalProps) Widget { return modalWidget{props: props} }

type modalWidget struct{ props ModalProps }

func (w modalWidget) CreateState() State { return &modalState{props: w.props} }

type modalState struct {
	StateBase
	props        ModalProps
	inst         *ModalInstance
	removeKey    func()
	motionTicker *modalMotionTicker
}

func (s *modalState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(modalWidget); ok {
		s.props = w.props
	}
}

func (s *modalState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildModal(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() { s.syncMotionTicker(ctx) }
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.syncMotionTicker(ctx)
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("modal", n)
		s.syncKeyHandler(w)
	}
	if !s.inst.Visible() {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncMotionTicker 启停 modal 出入场动效 ticker.
func (s *modalState) syncMotionTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.motionRunning()
	if want && s.motionTicker == nil {
		s.motionTicker = &modalMotionTicker{state: s}
		w.AddTicker(s.motionTicker)
	}
	if !want && s.motionTicker != nil {
		w.RemoveTicker(s.motionTicker)
		s.motionTicker = nil
	}
}

type modalMotionTicker struct{ state *modalState }

var _ scheduler.Ticker = (*modalMotionTicker)(nil)

func (t *modalMotionTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	if !s.inst.advanceMotion(dt) {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(t)
			s.motionTicker = nil
		}
		return false
	}
	return true
}

// syncKeyHandler keeps one window escape interceptor while the modal is open.
func (s *modalState) syncKeyHandler(w *Window) {
	if s.inst.IsOpen() && s.removeKey == nil {
		in := s.inst
		s.removeKey = w.AddKeyHandler(func(ev input.KeyEvent) bool { return in.HandleKey(ev) })
	} else if !s.inst.IsOpen() && s.removeKey != nil {
		s.removeKey()
		s.removeKey = nil
	}
}

func (s *modalState) Dispose() {
	if s.motionTicker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.motionTicker)
		}
		s.motionTicker = nil
	}
	if s.removeKey != nil {
		s.removeKey()
		s.removeKey = nil
	}
	s.inst = nil
}
