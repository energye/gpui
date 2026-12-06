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

// segmented_state.go — Segmented 声明式 Widget（Flutter W1-W7：Widget 不可变
// 配置 + CreateState + Build 纯函数）。实例产单 paint 面，切换选中零重建；
// thumb 滑动/键盘焦点/Tooltip 走实例通道。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/scheduler"
)

// Segmented builds one antd Segmented（声明式入口）.
func Segmented(props SegmentedProps) Widget { return segmentedWidget{props: props} }

type segmentedWidget struct{ props SegmentedProps }

func (w segmentedWidget) CreateState() State { return &segmentedState{props: w.props} }

type segmentedState struct {
	StateBase
	props       SegmentedProps
	inst        *SegmentedInstance
	node        *focus.FocusNode
	thumbTicker *segmentedThumbTicker
}

func (s *segmentedState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(segmentedWidget); ok {
		s.props = w.props
	}
}

func (s *segmentedState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildSegmented(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
	}
	s.registerFocus(ctx)
	s.inst.onAnimChange = func() { s.syncThumbTicker(ctx) }
	s.syncThumbTicker(ctx)
	if s.props.Block {
		if ro := s.inst.BlockOuter(); ro != nil {
			return renderObjectWidget{ro: ro}
		}
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *segmentedState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if n == nil {
		return
	}
	w := ctx.Window()
	if w == nil {
		return
	}
	mgr := w.FocusManager()
	if mgr == nil {
		return
	}
	if n == s.node {
		return
	}
	hadFocus := s.node != nil && s.node.HasFocus()
	if s.node != nil {
		mgr.Unregister(s.node)
	}
	mgr.Register(n)
	if hadFocus {
		n.RequestFocus()
	}
	s.node = n
}

// syncThumbTicker 启停 thumb 滑动过渡：仅在进度未到目标位时持续。
func (s *segmentedState) syncThumbTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := !s.inst.thumbSettled()
	if want && s.thumbTicker == nil {
		s.thumbTicker = &segmentedThumbTicker{state: s}
		w.AddTicker(s.thumbTicker)
	}
	if !want && s.thumbTicker != nil {
		w.RemoveTicker(s.thumbTicker)
		s.thumbTicker = nil
	}
}

// segmentedThumbTicker 驱动 thumb transform+width 过渡进度。
type segmentedThumbTicker struct{ state *segmentedState }

var _ scheduler.Ticker = (*segmentedThumbTicker)(nil)

func (t *segmentedThumbTicker) Tick(dt float64) bool {
	if t == nil || t.state == nil || t.state.inst == nil {
		return false
	}
	if !t.state.inst.advanceThumb(dt) {
		if w := t.state.Context(); w != nil {
			if win := w.Window(); win != nil {
				win.RemoveTicker(t)
				t.state.thumbTicker = nil
			}
		}
		return false
	}
	return true
}

func (s *segmentedState) Dispose() {
	if s.inst != nil {
		s.inst.ClearPopup()
	}
	if s.thumbTicker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.thumbTicker)
		}
		s.thumbTicker = nil
	}
	if s.node != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.node)
			}
		}
	}
	s.node = nil
	s.inst = nil
}
