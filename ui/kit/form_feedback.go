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

// form_feedback.go — Form hasFeedback / feedbackIcons：官方 zoomIn 入场
// （motionDurationMid / motionEaseOutBack）+ validating LoadingOutlined 1s 转圈。

import (
	"math"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/theme"
)

// formFeedbackStatus derives the official feedback status (validating > error > warning > success).
func formFeedbackStatus(st FormFieldState) string {
	if st.ValidateStatus != "" {
		return st.ValidateStatus
	}
	if st.Validating {
		return "validating"
	}
	if len(st.Errors) > 0 {
		return "error"
	}
	if len(st.Warn) > 0 {
		return "warning"
	}
	if st.Touched {
		return "success"
	}
	return ""
}

// formFeedbackIconSpec resolves icon name/variant/color by status.
func formFeedbackIconSpec(icons *FormFeedbackIcons, status string, seed theme.Tokens) (name, variant string, color theme.Color) {
	variant = "filled"
	switch status {
	case "success":
		name, color = "check-circle", seed.ColorSuccess
		if icons != nil && icons.Success != "" {
			name, variant = icons.Success, "outlined"
		}
	case "error":
		name, color = "close-circle", seed.ColorError
		if icons != nil && icons.Error != "" {
			name, variant = icons.Error, "outlined"
		}
	case "warning":
		name, color = "exclamation-circle", seed.ColorWarning
		if icons != nil && icons.Warning != "" {
			name, variant = icons.Warning, "outlined"
		}
	default: // validating
		name, variant, color = "loading", "outlined", seed.ColorPrimary
		if icons != nil && icons.Validating != "" {
			name = icons.Validating
		}
	}
	return
}

// formFeedbackIconFrame maps zoomIn t to scale/alpha (0% scale .2 opacity 0 →
// 100% scale 1 opacity 1, motionEaseOutBack).
func formFeedbackIconFrame(t float64) (scale, alpha float64) {
	e := cubicBezierY(t, 0.12, 0.4, 0.29, 1.46)
	scale = 0.2 + 0.8*e
	alpha = e
	if alpha < 0 {
		alpha = 0
	} else if alpha > 1 {
		alpha = 1
	}
	return
}

// formFeedbackControl overlays the feedback icon on the field control
// (wrapperW>0 = grid column; inline = append after control).
func formFeedbackControl(ctx BuildContext, r FormResolved, ctrl Widget, wrapperW float64, status string, icons *FormFeedbackIcons) Widget {
	name, variant, color := formFeedbackIconSpec(icons, status, ctx.Theme())
	size := r.LabelFontSize
	w := formFeedbackIconWidget{Status: status, Name: name, Variant: variant, Color: color, Size: size}
	if wrapperW > 0 {
		top := (r.ControlHeight - size) / 2
		if top < 0 {
			top = 0
		}
		return Stack(ctrl, Positioned(wrapperW-size-8, top, w))
	}
	return RowMin(ctrl, SizedBox(6, 0, nil), w)
}

type formFeedbackIconWidget struct {
	Status  string
	Name    string
	Variant string
	Color   theme.Color
	Size    float64
}

func (w formFeedbackIconWidget) CreateState() State { return &formFeedbackIconState{props: w} }

type formFeedbackIconState struct {
	StateBase
	props   formFeedbackIconWidget
	t       float64
	phase   float64
	started bool
	face    *rendering.RenderBox
	ticker  *kitMotionTicker
}

func (s *formFeedbackIconState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(formFeedbackIconWidget); ok {
		if w.Status != s.props.Status {
			s.t = 0
			s.phase = 0
			s.started = false
		}
		s.props = w
		if s.face != nil {
			s.face.MarkNeedsPaint()
		}
	}
}

func (s *formFeedbackIconState) motionOn(ctx BuildContext) bool {
	m := ctx.ScopeCtx().Motion
	return m.MotionEnabled() && !m.ReducedMotion
}

func (s *formFeedbackIconState) Build(ctx BuildContext) Widget {
	if s.face == nil {
		s.face = prim.NewCustomPaint(s.props.Size, s.props.Size, s.paint, true, nil)
		s.face.SetDebugName("form-feedback")
	}
	if !s.started {
		s.started = true
		if !s.motionOn(ctx) {
			s.t = 1
		}
	}
	syncKitMotionTicker(ctx, &s.ticker, s.motionOn(ctx) && (s.t < 1 || s.props.Status == "validating"), s.advance)
	return renderObjectWidget{ro: s.face}
}

func (s *formFeedbackIconState) advance(dt float64) bool {
	if s.t < 1 {
		s.t += dt / 0.2
		if s.t >= 1 {
			s.t = 1
		}
	}
	if s.props.Status == "validating" {
		s.phase = math.Mod(s.phase+dt, 1.0)
	}
	if s.face != nil {
		s.face.MarkNeedsPaint()
	}
	return s.t < 1 || s.props.Status == "validating"
}

func (s *formFeedbackIconState) paint(pc *rendering.PaintContext, size rendering.Size) {
	if pc == nil || pc.DC == nil || s.props.Size <= 0 {
		return
	}
	scale, alpha := formFeedbackIconFrame(s.t)
	rot := 0.0
	if s.props.Status == "validating" {
		rot = 2 * math.Pi * s.phase
	}
	c := s.props.Color
	c.A *= alpha
	pc.Save()
	pc.Translate(size.Width/2, size.Height/2)
	if rot != 0 {
		pc.Rotate(rot)
	}
	pc.ScaleXY(scale, scale)
	pc.Translate(-size.Width/2, -size.Height/2)
	prim.PaintAntdIcon(pc, size.Width, s.props.Name, s.props.Variant, c, c, false)
	pc.RestoreCanvas()
}

func (s *formFeedbackIconState) Dispose() {
	if s.ticker != nil {
		removeStateTicker(s.Context(), s.ticker)
		s.ticker = nil
	}
	s.face = nil
}
