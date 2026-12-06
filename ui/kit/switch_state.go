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

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/scheduler"
)

// Switch builds one antd Switch（render 实例模式）.
func Switch(props SwitchProps) Widget { return switchWidget{props: props} }

type switchWidget struct{ props SwitchProps }

func (w switchWidget) CreateState() State { return &switchState{props: w.props} }

type switchState struct {
	StateBase
	props       SwitchProps
	inst        *SwitchInstance
	node        *focus.FocusNode
	autoFocused bool
	ticker      *switchSpinTicker
	waveTicker  *switchWaveTicker
}

func (s *switchState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(switchWidget); ok {
		s.props = w.props
	}
}

func (s *switchState) scopeProps(ctx BuildContext) SwitchProps {
	p := s.props
	p.Size = scopeSize(ctx, p.Size)
	return p
}

func (s *switchState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildSwitch(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.registerFocus(ctx)
	s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	s.syncWaveTicker(ctx)
	s.syncSpinTicker(ctx, p)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncWaveTicker 启停 wave 波纹 ticker.
func (s *switchState) syncWaveTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.waveRunning()
	if want && s.waveTicker == nil {
		s.waveTicker = &switchWaveTicker{state: s}
		w.AddTicker(s.waveTicker)
	}
	if !want && s.waveTicker != nil {
		w.RemoveTicker(s.waveTicker)
		s.waveTicker = nil
	}
}

type switchWaveTicker struct{ state *switchState }

var _ scheduler.Ticker = (*switchWaveTicker)(nil)

func (t *switchWaveTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	if !s.inst.advanceWave(dt) {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(t)
			s.waveTicker = nil
		}
		return false
	}
	return true
}

// syncSpinTicker runs the loading spinner only while loading and motion is
// enabled (reduced-motion keeps the static glyph, fingerprint lane stable).
func (s *switchState) syncSpinTicker(ctx BuildContext, p SwitchProps) {
	motion := ctx.ScopeCtx().Motion
	run := p.Loading && motion.MotionEnabled() && !motion.ReducedMotion && ctx.Window() != nil
	if run && s.ticker == nil {
		s.ticker = &switchSpinTicker{state: s}
		ctx.Window().AddTicker(s.ticker)
	}
	if !run && s.ticker != nil {
		if w := ctx.Window(); w != nil {
			w.RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
}

// switchSpinTicker supplies the frame scheduler with the spin accumulator.
type switchSpinTicker struct{ state *switchState }

var _ scheduler.Ticker = (*switchSpinTicker)(nil)

func (t *switchSpinTicker) Tick(dt float64) bool {
	if t == nil || t.state == nil || t.state.inst == nil {
		return false
	}
	t.state.inst.AdvanceSpin(dt)
	return true
}

func (t *switchSpinTicker) WantsFrame() bool {
	return t != nil && t.state != nil && t.state.props.Loading
}

// registerFocus wires the keyboard node with the window ring; the region
// rebuilds on prop refresh, so carry focus across node identity changes.
func (s *switchState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if n == nil {
		if s.node != nil {
			if w := ctx.Window(); w != nil && w.FocusManager() != nil {
				w.FocusManager().Unregister(s.node)
			}
			s.node = nil
		}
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
		if s.props.AutoFocus && !s.autoFocused {
			s.autoFocused = true
			n.RequestFocus()
		}
		return
	}
	hadFocus := s.node != nil && s.node.HasFocus()
	if s.node != nil {
		mgr.Unregister(s.node)
	}
	mgr.Register(n)
	if hadFocus || (s.props.AutoFocus && !s.autoFocused) {
		s.autoFocused = true
		n.RequestFocus()
	}
	s.node = n
}

func (s *switchState) Dispose() {
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	if s.waveTicker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.waveTicker)
		}
		s.waveTicker = nil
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
