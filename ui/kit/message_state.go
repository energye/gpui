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

type messageHostWidget struct{ props NoticeQueueProps }

func (w messageHostWidget) CreateState() State { return &messageHostState{props: w.props} }

type messageHostState struct {
	StateBase
	props NoticeQueueProps
	inst  *MessageHostInstance
}

func (s *messageHostState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(messageHostWidget); ok {
		s.props = w.props
	}
}

func (s *messageHostState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildMessageHost(ctx.ScopeCtx(), s.props)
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
