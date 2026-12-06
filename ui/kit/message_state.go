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

import "github.com/energye/gpui/ui/scheduler"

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
	ticker  *messageHostTicker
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
		s.inst.settleAnim() // 种子栈按已入场展示（入场动效仅用户触发）
	} else {
		s.inst.updateProps(s.props)
	}
	s.syncTicker(ctx)
	if w := ctx.Window(); w != nil {
		band := s.props.OverlayBand
		if band == "" {
			band = "message"
		}
		w.SetOverlayCount(band, s.inst.Count())
	}
	ww, hh := s.inst.Size()
	return SizedBox(ww, hh, renderObjectWidget{ro: s.inst.Outer()})
}

// syncTicker 启停 duration 时钟：存在限时消息期间持续推进 Core.Tick。
func (s *messageHostState) syncTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.HasTimed() || s.inst.Animating()
	if want && s.ticker == nil {
		s.ticker = &messageHostTicker{state: s}
		w.AddTicker(s.ticker)
	}
	if !want && s.ticker != nil {
		w.RemoveTicker(s.ticker)
		s.ticker = nil
	}
}

// messageHostTicker drives the NoticeQueue clock (duration auto-close).
type messageHostTicker struct{ state *messageHostState }

var _ scheduler.Ticker = (*messageHostTicker)(nil)

func (t *messageHostTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	before := s.inst.Count()
	s.inst.core.Tick(dt)
	if s.inst.Count() != before {
		s.inst.RefreshForFacts()
		s.SetState(func() {})
	}
	s.inst.advanceAnim(dt)
	return s.inst.HasTimed() || s.inst.Animating()
}

func (s *messageHostState) Dispose() {
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.inst = nil
}
