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

// tooltip_state.go — Tooltip 声明式 Widget（Flutter W1-W7）。
// 触发内容包一层交互区（hover/click），气泡由窗口 PopupHost 出流渲染
// （placement/flip/shift；组件自身 Size 只算触发区，不撑高、不被父裁剪）。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/rendering"
)

// Tooltip builds one antd Tooltip（声明式入口）.
func Tooltip(props TooltipProps) Widget { return tooltipWidget{props: props} }

type tooltipWidget struct{ props TooltipProps }

func (w tooltipWidget) CreateState() State { return &tooltipState{props: w.props} }

type tooltipState struct {
	StateBase
	props        TooltipProps
	inst         *TooltipInstance
	retryPending bool
	motionTicker *kitMotionTicker
}

func (s *tooltipState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tooltipWidget); ok {
		s.props = w.props
	}
}

func (s *tooltipState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTooltip(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.measureWidgets(ctx)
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

	return tooltipTriggerWidget{child: child, inst: s.inst}
}

func (s *tooltipState) measureWidgets(ctx BuildContext) {
	cw, ch, iw, ih := 0.0, 0.0, 0.0, 0.0
	if s.props.ContentWidget != nil {
		cw, ch = measureTooltipWidget(ctx, s.props.ContentWidget)
	}
	if s.props.IconWidget != nil {
		iw, ih = measureTooltipWidget(ctx, s.props.IconWidget)
	}
	s.inst.SetContentSize(cw, ch, iw, ih)
}

func measureTooltipWidget(ctx BuildContext, w Widget) (float64, float64) {
	tree := newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, SizedBox(0, 0, w))
	defer tree.Unmount()
	ro := tree.RenderObject()
	if ro == nil {
		return 0, 0
	}
	sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: rendering.Unbounded})
	return sz.Width, sz.Height
}

func (s *tooltipState) syncMotionTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.motionTicker, s.inst.motionRunning(), s.inst.advanceMotion)
}

func (s *tooltipState) Dispose() {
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

// tooltipTriggerWidget captures the laid-out trigger render object (anchor) and
// wraps it with the hover/click interaction region.
type tooltipTriggerWidget struct {
	child Widget
	inst  *TooltipInstance
}

func (w tooltipTriggerWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w tooltipTriggerWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 || children[0] == nil {
		return nil
	}
	inst := w.inst
	inst.triggerRO = children[0]
	if inst.props.OpenSet || inst.props.Trigger == "manual" {
		return children[0]
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: inst.props.TrackID}, children[0])
	reg.SetDebugName("tooltip-region-" + inst.props.TrackID)
	if inst.props.Trigger == "click" {
		reg.OnTap = inst.toggle
	}
	reg.OnStateChange = inst.onHoverChange
	inst.region = reg
	inst.triggerRO = reg
	return reg
}
