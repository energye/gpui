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

// 实现模式：INSTANCE（State 持 *ButtonInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

import "time"

// Button builds one antd Button.
func Button(props ButtonProps) Widget { return buttonWidget{props: props} }

type buttonWidget struct{ props ButtonProps }

func (w buttonWidget) CreateState() State { return &buttonState{props: w.props} }

type buttonState struct {
	StateBase
	props  ButtonProps
	inst   *ButtonInstance
	ticker *kitMotionTicker
	// loading delay (official loading.delay): spinner appears after the timer
	// fires once; false resets both timer and shown state.
	loadingShown        bool
	loadingDelayStarted bool
	loadingTimer        *time.Timer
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
	p.Loading = s.syncLoading(p)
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

// syncLoading resolves the delayed loading state.
func (s *buttonState) syncLoading(p ButtonProps) bool {
	if p.LoadingDelayMS > 0 && p.Loading {
		if !s.loadingDelayStarted && !s.loadingShown {
			s.loadingDelayStarted = true
			var win *Window
			if c := s.Context(); c != nil {
				win = c.Window()
			}
			s.loadingTimer = time.AfterFunc(time.Duration(p.LoadingDelayMS)*time.Millisecond, func() {
				if win == nil {
					return
				}
				win.Post(func() {
					s.SetState(func() { s.loadingShown = true })
				})
			})
		}
		return s.loadingShown
	}
	if s.loadingTimer != nil {
		s.loadingTimer.Stop()
		s.loadingTimer = nil
	}
	s.loadingDelayStarted = false
	s.loadingShown = p.Loading
	return p.Loading
}

// syncWaveTicker 启停 wave 波纹 ticker（仅在运行时存在）。
func (s *buttonState) syncWaveTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.ticker, s.inst != nil && s.inst.waveRunning(), s.inst.advanceWave)
}

func (s *buttonState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	if s.loadingTimer != nil {
		s.loadingTimer.Stop()
		s.loadingTimer = nil
	}
	s.inst = nil
}
