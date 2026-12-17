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

// 实现模式：INSTANCE（State 持 *NotificationHostInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// notification_state.go — NotificationHost。

// NotificationHost builds one Notification host.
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
	ticker  *kitMotionTicker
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
	syncKitMotionTicker(ctx, &s.ticker, s.inst != nil && (s.inst.HasTimed() || s.inst.Animating()), s.advance)
}

// advance drives the NoticeQueue clock + progress/fade repaint.
func (s *notificationHostState) advance(dt float64) bool {
	if s.inst == nil {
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
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}
