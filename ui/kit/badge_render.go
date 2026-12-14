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
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// badgeCircle builds a filled circle with shadow ring (dot / status dot).
func badgeCircle(size float64, bg, shadow theme.Color, shadowSize float64) Widget {
	return SizedBox(size, size, DecoratedBox(PrimDecorSpec{
		FixedW: size, FixedH: size,
		Bg: bg, Radius: size / 2,
		Border: shadow, BorderWidth: shadowSize,
	}, nil))
}

// badgeIndicatorSize returns the indicator box edges (count pill width
// measures text; dot/status square).
func badgeIndicatorSize(ctx BuildContext, res ResolvedBadge, p BadgeProps) (float64, float64) {
	switch res.Mode {
	case "dot":
		return res.DotSize, res.DotSize
	case "status":
		return res.StatusSize, res.StatusSize
	case "count":
		h := res.IndicatorHeight
		if p.CountWidget != nil {
			w, wh := measureBadgeWidget(ctx, p.CountWidget)
			w += res.PaddingInline * 2
			if w < h {
				w = h
			}
			if wh > h {
				h = wh
			}
			return w, h
		}
		if p.CountIcon != "" {
			return h, h
		}
		w := h
		if res.MultipleWords {
			label := prim.NewLabel(prim.LabelProps{
				Text:  res.OverflowText,
				Style: prim.TextStyle{FontSize: res.FontSize, Color: res.TextColor, HasColor: true, Weight: 400},
				Seed:  ctx.Theme(),
				Face:  ctx.Face(),
			})
			w = label.MeasureWidth(res.OverflowText) + res.PaddingInline*2
			if w < h {
				w = h
			}
		}
		return w, h
	}
	return 0, 0
}

// badgeCountIndicator builds the count pill (text or custom icon).
func badgeCountIndicator(ctx BuildContext, res ResolvedBadge, p BadgeProps) Widget {
	h := res.IndicatorHeight
	if p.CountWidget != nil {
		w, _ := badgeIndicatorSize(ctx, res, p)
		return SizedBox(w, h, DecoratedBox(PrimDecorSpec{
			FixedW: w, FixedH: h,
			Bg: res.Bg, Radius: res.Radius,
			Border: res.ShadowColor, BorderWidth: res.ShadowSize,
		}, Center(p.CountWidget)))
	}
	if p.CountIcon != "" {
		ip := DefaultIconProps(p.CountIcon)
		ip.Variant = "outlined"
		ip.Size, ip.SizeSet = h*0.7, true
		ip.Color, ip.ColorSet = colorString(res.Bg), true
		return SizedBox(h, h, Center(Icon(ip)))
	}
	text := res.OverflowText
	w, _ := badgeIndicatorSize(ctx, res, p)
	return SizedBox(w, h, DecoratedBox(PrimDecorSpec{
		FixedW: w, FixedH: h,
		Bg: res.Bg, Radius: res.Radius,
		Border: res.ShadowColor, BorderWidth: res.ShadowSize,
	}, Center(Text(text, TextSize(res.FontSize), TextColor(res.TextColor)))))
}

// badgeIndicator dispatches the indicator form by resolved mode.
func badgeIndicator(ctx BuildContext, res ResolvedBadge, p BadgeProps) Widget {
	switch res.Mode {
	case "dot":
		return badgeCircle(res.DotSize, res.Bg, res.ShadowColor, res.ShadowSize)
	case "count":
		return badgeCountIndicator(ctx, res, p)
	case "status":
		return badgeCircle(res.StatusSize, res.Bg, theme.Color{}, 0)
	}
	return SizedBox(0, 0, nil)
}

// measureBadgeWidget measures a count ReactNode slot in a detached tree.
func measureBadgeWidget(ctx BuildContext, w Widget) (float64, float64) {
	if w == nil {
		return 0, 0
	}
	tree := newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, w)
	defer tree.Unmount()
	ro := tree.RenderObject()
	if ro == nil {
		return 0, 0
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: 200})
	return sz.Width, sz.Height
}

// ---- processing 脉冲点（render 级 ticker：ring scale 0.8→2.4 / opacity 0.5→0，1.2s） ----

type processingDotWidget struct {
	bg         theme.Color
	size       float64
	shadow     theme.Color
	shadowSize float64
}

func (w processingDotWidget) CreateState() State { return &processingDotState{props: w} }

type processingDotState struct {
	StateBase
	props  processingDotWidget
	inst   *processingDotInstance
	ticker *processingTicker
}

func (s *processingDotState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = buildProcessingDot(ctx.ScopeCtx(), s.props)
	}
	if s.ticker == nil && ctx.ScopeCtx().Motion.MotionEnabled() {
		s.ticker = &processingTicker{state: s}
		ctx.Window().AddTicker(s.ticker)
	}
	return renderObjectWidget{ro: s.inst.outer}
}

func (s *processingDotState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(processingDotWidget); ok {
		s.props = w
	}
}

func (s *processingDotState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.inst = nil
}

type processingTicker struct{ state *processingDotState }

func (t *processingTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	s.inst.phase += dt / 1.2 // badgeProcessingDuration
	if s.inst.phase >= 1 {
		s.inst.phase -= 1
	}
	ph := s.inst.phase
	scale := 0.8 + 1.6*ph
	s.inst.trans.SetScale(scale, scale)
	s.inst.op.SetOpacity(0.5 * (1 - ph))
	return true
}

func (t *processingTicker) WantsFrame() bool { return true }

type processingDotInstance struct {
	outer *rendering.AbsoluteBox
	trans *rendering.RenderTransform
	op    *rendering.RenderOpacity
	phase float64
}

func buildProcessingDot(ctx scope.Ctx, p processingDotWidget) *processingDotInstance {
	size := p.size
	canvasW := size * 3
	center := canvasW / 2
	dot := prim.NewCustomPaint(size, size, func(pc *rendering.PaintContext, sz rendering.Size) {
		rendering.FillRoundRect(pc, 0, 0, sz.Width, sz.Height, sz.Width/2, p.bg.R, p.bg.G, p.bg.B, p.bg.A)
	}, false, nil)
	ring := prim.NewCustomPaint(size, size, func(pc *rendering.PaintContext, sz rendering.Size) {
		rendering.StrokeRectBorder(pc, 0, 0, sz.Width, sz.Height, sz.Width/2, 1, p.bg.R, p.bg.G, p.bg.B, p.bg.A)
	}, false, nil)
	trans := prim.NewTransformed(0, 0.8, 0.8, ring)
	trans.FixedWidth, trans.FixedHeight = size, size
	op := prim.NewOpacity(0.5, trans)
	canvas := rendering.NewAbsoluteBox(canvasW, canvasW)
	canvas.Place(op, center-size/2, center-size/2)
	canvas.Place(dot, center-size/2, center-size/2)
	return &processingDotInstance{outer: canvas, trans: trans, op: op}
}

// ---- Badge zoom enter/leave（官方 CSSMotion ant-zoom，visible 切换触发） ----

// badgeZoomWidget wraps one indicator and animates show/hide transitions.
type badgeZoomWidget struct {
	child   Widget
	visible bool
}

func (w badgeZoomWidget) CreateState() State { return &badgeZoomState{props: w} }

type badgeZoomState struct {
	StateBase
	props    badgeZoomWidget
	shown    Widget
	last     bool
	seeded   bool
	motion   popupMotionState
	motionOn bool
	dur      float64
	ticker   *kitMotionTicker
}

func (s *badgeZoomState) Build(ctx BuildContext) Widget {
	s.motionOn = ctx.ScopeCtx().Motion.MotionEnabled() && !ctx.ScopeCtx().Motion.ReducedMotion
	s.dur = motionSeconds(ctx.Theme().MotionDurationSlow)
	if s.dur <= 0 {
		s.dur = 0.3
	}
	want := s.props.visible
	if !s.seeded {
		s.seeded = true
		s.last = want
		if want {
			s.shown = s.props.child
			s.motion.Progress, s.motion.Animating = 1, false
		}
	} else if want != s.last {
		s.last = want
		if want {
			s.shown = s.props.child
			s.motion.BeginOpen(s.motionOn)
		} else if !s.motion.BeginClose(s.motionOn) {
			s.shown = nil
			s.motion = popupMotionState{}
		}
	} else if want {
		// count change while visible：官方不做 zoom，直接换数字。
		s.shown = s.props.child
	}
	syncKitMotionTicker(ctx, &s.ticker, s.motion.Running(s.motionOn), s.advance)
	content := s.shown
	if content == nil {
		return SizedBox(0, 0, nil)
	}
	scale, alpha := 1.0, 1.0
	if s.motion.Animating && s.motionOn {
		scale, alpha = badgeZoomFrames(s.motion.Progress, s.motion.Closing)
	}
	if scale <= 0 || alpha <= 0 {
		return SizedBox(0, 0, nil)
	}
	return Opacity(alpha, badgeScaleWidget{value: scale, child: content})
}

func (s *badgeZoomState) advance(dt float64) bool {
	done := s.motion.Step(dt, s.dur, s.motionOn)
	if done {
		s.motion.Animating = false
		if s.motion.Closing {
			s.shown = nil
			s.motion = popupMotionState{}
		}
	}
	s.SetState(func() {})
	return s.motion.Running(s.motionOn)
}

func (s *badgeZoomState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
}

// badgeScaleWidget scales its child about center（CSS transform-origin 50%）。
type badgeScaleWidget struct {
	value float64
	child Widget
}

func (w badgeScaleWidget) childWidget() Widget { return w.child }

func (w badgeScaleWidget) renderWithChild(ctx BuildContext, child rendering.RenderObject) rendering.RenderObject {
	return prim.NewTransformed(0, w.value, w.value, child)
}

// badgeZoomFrames maps the CSSMotion progress onto scale + opacity; enter
// runs 0→1, leave runs 1→0, both with motionEaseOutBack.
func badgeZoomFrames(progress float64, closing bool) (scale, alpha float64) {
	if closing {
		q := 1 - progress
		e := badgeEaseOutBack(q)
		return 1 - e, clampUnit(1 - e)
	}
	e := badgeEaseOutBack(progress)
	return e, clampUnit(e)
}

// badgeEaseOutBack = cubic-bezier(0.12, 0.4, 0.29, 1.46).
func badgeEaseOutBack(p float64) float64 {
	return cubicBezierY(p, 0.12, 0.4, 0.29, 1.46)
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
