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

// notification_state.go — NotificationHost 声明式 Widget（Flutter W1-W7）。

import "github.com/energye/gpui/ui/scheduler"

// NotificationHost builds one Notification host（声明式入口）.
func NotificationHost(props NoticeQueueProps) Widget { return notificationHostWidget{props: props} }

// NotificationStack builds a Notification host seeded with initial cards
// (declarative app/demo use: OpenCard applied once at first build).
func NotificationStack(props NoticeQueueProps, initial []NotificationProps) Widget {
	return notificationHostWidget{props: props, initial: initial}
}

type notificationHostWidget struct {
	props   NoticeQueueProps
	initial []NotificationProps
}

func (w notificationHostWidget) CreateState() State {
	return &notificationHostState{props: w.props, initial: w.initial}
}

type notificationHostState struct {
	StateBase
	props   NoticeQueueProps
	initial []NotificationProps
	inst    *NotificationHostInstance
	ticker  *notificationHostTicker
}

func (s *notificationHostState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(notificationHostWidget); ok {
		s.props = w.props
	}
}

func (s *notificationHostState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildNotificationHost(ctx.ScopeCtx(), s.props)
		for _, c := range s.initial {
			s.inst.OpenCard(c)
		}
		s.inst.settleAnim() // 种子栈按已入场展示（入场动效仅用户触发）
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.syncTicker(ctx)
	if w := ctx.Window(); w != nil {
		band := s.props.OverlayBand
		if band == "" {
			band = "notification"
		}
		w.SetOverlayCount(band, s.inst.Count())
	}
	ww, hh := s.inst.Size()
	return SizedBox(ww, hh, renderObjectWidget{ro: s.inst.Outer()})
}

// syncTicker 启停 duration 时钟：限时卡片/进度条期间持续推进 Core.Tick。
func (s *notificationHostState) syncTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.HasTimed() || s.inst.Animating()
	if want && s.ticker == nil {
		s.ticker = &notificationHostTicker{state: s}
		w.AddTicker(s.ticker)
	}
	if !want && s.ticker != nil {
		w.RemoveTicker(s.ticker)
		s.ticker = nil
	}
}

// notificationHostTicker drives the NoticeQueue clock + live progress repaint.
type notificationHostTicker struct{ state *notificationHostState }

var _ scheduler.Ticker = (*notificationHostTicker)(nil)

func (t *notificationHostTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	before := s.inst.Count()
	s.inst.core.Tick(dt)
	if s.inst.Count() != before {
		s.inst.refresh()
		s.SetState(func() {})
	} else if s.inst.HasProgress() {
		s.inst.MarkProgressPaint()
	}
	s.inst.advanceAnim(dt)
	return s.inst.HasTimed() || s.inst.Animating()
}

func (s *notificationHostState) Dispose() {
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.inst = nil
}
