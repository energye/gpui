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

import "github.com/energye/gpui/ui/scheduler"

// Button builds one antd Button（render 实例模式）.
func Button(props ButtonProps) Widget { return buttonWidget{props: props} }

type buttonWidget struct{ props ButtonProps }

func (w buttonWidget) CreateState() State { return &buttonState{props: w.props} }

type buttonState struct {
	StateBase
	props  ButtonProps
	inst   *ButtonInstance
	ticker *buttonWaveTicker
}

func (s *buttonState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(buttonWidget); ok {
		s.props = w.props
	}
}

func (s *buttonState) scopeProps(ctx BuildContext) ButtonProps {
	p := s.props
	p.Size = scopeSize(ctx, p.Size)
	if ctx.Disabled() {
		p.Disabled = true
	}
	return p
}

func (s *buttonState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildButton(ctx.ScopeCtx(), p)
		s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	} else {
		s.inst.updateProps(p)
		s.inst.onWaveStart = func() { s.syncWaveTicker(ctx) }
	}
	s.syncWaveTicker(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncWaveTicker 启停 wave 波纹 ticker（仅在运行时存在）。
func (s *buttonState) syncWaveTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.waveRunning()
	if want && s.ticker == nil {
		s.ticker = &buttonWaveTicker{state: s}
		w.AddTicker(s.ticker)
	}
	if !want && s.ticker != nil {
		w.RemoveTicker(s.ticker)
		s.ticker = nil
	}
}

// buttonWaveTicker drives one Button ripple.
type buttonWaveTicker struct{ state *buttonState }

var _ scheduler.Ticker = (*buttonWaveTicker)(nil)

func (t *buttonWaveTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	if !s.inst.advanceWave(dt) {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(t)
			s.ticker = nil
		}
		return false
	}
	return true
}

func (s *buttonState) Dispose() {
	if s.ticker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.inst = nil
}
