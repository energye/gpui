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

// message_state.go — MessageHost 声明式 Widget（Flutter W1-W7）。渲染顶部居中
// toast 列表；OpenMessage/MessageSuccess 等控制动词走 Core。

// MessageHost builds one Message host（声明式入口）.
func MessageHost(props NoticeQueueProps) Widget { return messageHostWidget{props: props} }

// MessageStack builds a Message host seeded with initial toasts (declarative
// demo/app use: the same public control verbs, applied once at first build).
func MessageStack(props NoticeQueueProps, initial []MessageProps) Widget {
	return messageHostWidget{props: props, initial: initial}
}

type messageHostWidget struct {
	props   NoticeQueueProps
	initial []MessageProps
}

func (w messageHostWidget) CreateState() State {
	return &messageHostState{props: w.props, initial: w.initial}
}

type messageHostState struct {
	StateBase
	props   NoticeQueueProps
	initial []MessageProps
	inst    *MessageHostInstance
}

func (s *messageHostState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(messageHostWidget); ok {
		s.props = w.props
	}
}

func (s *messageHostState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildMessageHost(ctx.ScopeCtx(), s.props)
		for _, m := range s.initial {
			s.inst.OpenToast(m)
		}
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		w.SetOverlayCount("message", s.inst.Count())
	}
	ww, hh := s.inst.Size()
	return SizedBox(ww, hh, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *messageHostState) Dispose() { s.inst = nil }
