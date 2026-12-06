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

// popconfirm_state.go — Popconfirm 声明式 Widget。触发内容包一层交互区
// （click 默认 / hover），气泡由窗口 PopupHost 出流渲染。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/kit/internal/scope"
	"github.com/energye/gpui/ui/rendering"
	"github.com/energye/gpui/ui/scheduler"
)

// Popconfirm builds one antd Popconfirm（声明式入口）.
func Popconfirm(props PopconfirmProps) Widget { return popconfirmWidget{props: props} }

type popconfirmWidget struct{ props PopconfirmProps }

func (w popconfirmWidget) CreateState() State { return &popconfirmState{props: w.props} }

type popconfirmState struct {
	StateBase
	props        PopconfirmProps
	inst         *PopconfirmInstance
	retryPending bool
	motionTicker *popconfirmMotionTicker
}

func (s *popconfirmState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(popconfirmWidget); ok {
		s.props = w.props
	}
}

func (s *popconfirmState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildPopconfirm(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.onMotionStart = func() { s.syncMotionTicker(ctx) }
	s.syncMotionTicker(ctx)

	child := s.props.Child
	if child == nil {
		child = SizedBox(0, 0, nil)
	}

	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
		s.inst.popups = w.Popups()
		if a, b := w.Size(); a > 0 && b > 0 {
			s.inst.viewportW, s.inst.viewportH = float64(a), float64(b)
		}
		s.inst.scroll = w.PageScrollY()
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("popup", n)
		s.inst.syncPopup()
		// 首帧 layout 前 triggerRO 未捕获：提交一次重建，在已布局树上登记气泡。
		if s.inst.IsOpen() && s.inst.triggerRO == nil && !s.retryPending {
			s.retryPending = true
			w.Post(func() {
				s.retryPending = false
				s.SetState(func() {})
			})
		}
	}

	return popconfirmTriggerWidget{child: child, inst: s.inst}
}

func (s *popconfirmState) syncMotionTicker(ctx BuildContext) {
	w := ctx.Window()
	if w == nil || s.inst == nil {
		return
	}
	want := s.inst.motionRunning()
	if want && s.motionTicker == nil {
		s.motionTicker = &popconfirmMotionTicker{state: s}
		w.AddTicker(s.motionTicker)
	}
	if !want && s.motionTicker != nil {
		w.RemoveTicker(s.motionTicker)
		s.motionTicker = nil
	}
}

type popconfirmMotionTicker struct{ state *popconfirmState }

var _ scheduler.Ticker = (*popconfirmMotionTicker)(nil)

func (t *popconfirmMotionTicker) Tick(dt float64) bool {
	s := t.state
	if s == nil || s.inst == nil {
		return false
	}
	if !s.inst.advanceMotion(dt) {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(t)
			s.motionTicker = nil
		}
		return false
	}
	return true
}

func (s *popconfirmState) Dispose() {
	if s.motionTicker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.motionTicker)
		}
		s.motionTicker = nil
	}
	if s.inst != nil && s.inst.popups != nil {
		s.inst.popups.Clear(s.inst.popupID)
	}
	s.inst = nil
}

// popconfirmTriggerWidget captures the laid-out trigger render object (anchor)
// and wraps it with the click/hover interaction region.
type popconfirmTriggerWidget struct {
	child Widget
	inst  *PopconfirmInstance
}

func (w popconfirmTriggerWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w popconfirmTriggerWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 || children[0] == nil {
		return nil
	}
	inst := w.inst
	inst.triggerRO = children[0]
	if inst.props.OpenSet || inst.props.Trigger == "manual" || inst.props.Disabled {
		return children[0]
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: inst.props.TrackID}, children[0])
	reg.SetDebugName("popconfirm-region-" + inst.props.TrackID)
	if inst.props.Trigger == "hover" {
		reg.OnStateChange = func() {
			inst.SetOpen(reg.States().Has(scope.StateHover))
		}
	} else {
		reg.OnTap = inst.toggle
	}
	inst.region = reg
	inst.triggerRO = reg
	return reg
}
