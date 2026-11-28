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
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		w.SetOverlayCount("notification", s.inst.Count())
	}
	ww, hh := s.inst.Size()
	return SizedBox(ww, hh, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *notificationHostState) Dispose() { s.inst = nil }
