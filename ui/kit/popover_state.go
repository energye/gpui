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

// popover_state.go — Popover 声明式 Widget。触发内容包一层交互区（hover/click），
// 气泡由窗口 PopupHost 出流渲染（placement/flip/shift；组件尺寸只算触发区）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/rendering"
)

// Popover builds one antd Popover（声明式入口）.
func Popover(props PopoverProps) Widget { return popoverWidget{props: props} }

type popoverWidget struct{ props PopoverProps }

func (w popoverWidget) CreateState() State { return &popoverState{props: w.props} }

type popoverState struct {
	StateBase
	props        PopoverProps
	inst         *PopoverInstance
	retryPending bool
	motionTicker *kitMotionTicker
}

func (s *popoverState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(popoverWidget); ok {
		s.props = w.props
	}
}

func (s *popoverState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildPopover(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.measureContent(ctx)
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

	return popoverTriggerWidget{child: child, inst: s.inst}
}

// measureContent measures a custom content Widget in a detached tree so the
// bubble reserves the official content area before PopupHost renders it.
func (s *popoverState) measureContent(ctx BuildContext) {
	if s.props.ContentWidget == nil {
		s.inst.SetContentSize(0, 0)
		return
	}
	root := SizedBox(0, 0, s.props.ContentWidget)
	tree := newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, root)
	defer tree.Unmount()
	ro := tree.RenderObject()
	if ro == nil {
		return
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: rendering.Unbounded})
	s.inst.SetContentSize(sz.Width, sz.Height)
}

func (s *popoverState) syncMotionTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.motionTicker, s.inst.motionRunning(), s.inst.advanceMotion)
}

func (s *popoverState) Dispose() {
	if s.motionTicker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.motionTicker)
		}
		s.motionTicker = nil
	}
	if s.inst != nil {
		s.inst.cancelDelay()
		if s.inst.popups != nil {
			s.inst.popups.Clear(s.inst.popupID)
		}
	}
	s.inst = nil
}

// popoverTriggerWidget captures the laid-out trigger render object (anchor) and
// wraps it with the hover/click interaction region.
type popoverTriggerWidget struct {
	child Widget
	inst  *PopoverInstance
}

func (w popoverTriggerWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w popoverTriggerWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 || children[0] == nil {
		return nil
	}
	inst := w.inst
	inst.triggerRO = children[0]
	if inst.props.OpenSet || inst.props.Trigger == "manual" {
		return children[0]
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: inst.props.TrackID}, children[0])
	reg.SetDebugName("popover-region-" + inst.props.TrackID)
	if inst.props.Trigger == "click" {
		reg.OnTap = inst.toggle
	}
	reg.OnStateChange = inst.onHoverChange
	inst.region = reg
	inst.triggerRO = reg
	return reg
}
