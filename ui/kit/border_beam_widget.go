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

// border_beam_widget.go — BorderBeam 声明式 Widget（Flutter W1-W7）：
// 包裹被装饰容器（随子尺寸），叠加沿圆角边框环跑动的渐变光带。
// 动效由框架 ticker 驱动（RenderBorderBeam.SetPhase）；reduced-motion 时
// 隐藏光带（对齐官方 prefers-reduced-motion 语义，亦用于指纹冻结）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// BorderBeam builds one antd BorderBeam.
func BorderBeam(props BorderBeamProps) Widget { return borderBeamWidget{props: props} }

type borderBeamWidget struct{ props BorderBeamProps }

func (w borderBeamWidget) CreateState() State { return &borderBeamState{props: w.props} }

type borderBeamState struct {
	StateBase
	props  BorderBeamProps
	res    BorderBeamResolved
	node   *rendering.RenderBorderBeam
	ticker *beamTicker
	phase  float64
}

func (s *borderBeamState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(borderBeamWidget); ok {
		s.props = w.props
	}
}

func (s *borderBeamState) Build(ctx BuildContext) Widget {
	s.res = ResolveBorderBeam(ctx.Theme(), s.props)
	if s.props.Controller != nil {
		s.props.Controller.st = s
	}
	enabled := ctx.ScopeCtx().Motion.MotionEnabled()
	if enabled && s.ticker == nil {
		if w := ctx.Window(); w != nil {
			s.ticker = &beamTicker{st: s}
			w.AddTicker(s.ticker)
		}
	} else if !enabled && s.ticker != nil {
		if w := ctx.Window(); w != nil {
			w.RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	return beamHostWidget{st: s}
}

func (s *borderBeamState) Dispose() {
	if s.ticker != nil {
		if c := s.Context(); c != nil && c.Window() != nil {
			c.Window().RemoveTicker(s.ticker)
		}
		s.ticker = nil
	}
	s.node = nil
}

// beamHostWidget wraps the decorated child; it builds the beam node sized to it.
type beamHostWidget struct{ st *borderBeamState }

func (w beamHostWidget) childWidget() Widget { return w.st.props.Child }

func (w beamHostWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	st := w.st
	r := st.res
	node := rendering.NewRenderBorderBeam()
	node.LineWidth = r.LineWidth
	node.BeamLen = r.Size
	node.Outset = r.Outset
	node.Radius = r.Radius
	node.Stops = r.Stops
	node.Phase = st.phase
	node.Visible = ctx.ScopeCtx().Motion.MotionEnabled()
	if child != nil {
		node.SetChild(child)
	}
	st.node = node
	return node
}

// beamTicker advances the beam phase each frame（渲染闭包按墙钟推进，非烘焙 D1）.
type beamTicker struct{ st *borderBeamState }

func (t *beamTicker) Tick(dt float64) bool {
	s := t.st
	if s == nil || s.node == nil {
		return false
	}
	d := s.res.Duration
	if d <= 0 {
		d = borderBeamDefaultDuration
	}
	s.phase += dt / d
	if s.phase >= 1 {
		s.phase -= float64(int(s.phase))
	}
	s.node.SetPhase(s.phase)
	return true
}

func (t *beamTicker) WantsFrame() bool { return true }