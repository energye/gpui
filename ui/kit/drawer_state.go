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

// drawer_state.go — Drawer 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/scheduler"
)

// Drawer builds one antd Drawer（声明式入口）.
func Drawer(props DrawerProps) Widget { return drawerWidget{props: props} }

type drawerWidget struct{ props DrawerProps }

func (w drawerWidget) CreateState() State { return &drawerState{props: w.props} }

type drawerState struct {
	StateBase
	props        DrawerProps
	inst         *DrawerInstance
	removeKey    func()
	motionTicker *drawerMotionTicker
}

func (s *drawerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(drawerWidget); ok {
		s.props = w.props
	}
}

func (s *drawerState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildDrawer(ctx.ScopeCtx(), s.props)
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
		w.SetOverlayCount("drawer", n)
		s.syncKeyHandler(w)
	}
	if !s.inst.Visible() {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncMotionTicker 启停 drawer 出入场动效 ticker.
func (s *drawerState) syncMotionTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.motionRunning()
	if want && s.motionTicker == nil {
		s.motionTicker = &drawerMotionTicker{state: s}
		w.AddTicker(s.motionTicker)
	}
	if !want && s.motionTicker != nil {
		w.RemoveTicker(s.motionTicker)
		s.motionTicker = nil
	}
}

type drawerMotionTicker struct{ state *drawerState }

var _ scheduler.Ticker = (*drawerMotionTicker)(nil)

func (t *drawerMotionTicker) Tick(dt float64) bool {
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

// syncKeyHandler keeps one window escape interceptor while the drawer is open.
func (s *drawerState) syncKeyHandler(w *Window) {
	if s.inst.IsOpen() && s.removeKey == nil {
		in := s.inst
		s.removeKey = w.AddKeyHandler(func(ev input.KeyEvent) bool { return in.HandleKey(ev) })
	} else if !s.inst.IsOpen() && s.removeKey != nil {
		s.removeKey()
		s.removeKey = nil
	}
}

func (s *drawerState) Dispose() {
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
