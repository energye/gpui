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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

// dropdown_state.go — Dropdown。触发内容包一层交互区（hover 默认 /
// click），菜单由窗口 PopupHost 出流渲染。

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/rendering"
)

// Dropdown builds one antd Dropdown.
func Dropdown(props DropdownProps) Widget { return dropdownWidget{props: props} }

type dropdownWidget struct{ props DropdownProps }

func (w dropdownWidget) CreateState() State { return &dropdownState{props: w.props} }

type dropdownState struct {
	StateBase
	props        DropdownProps
	inst         *DropdownInstance
	retryPending bool
}

func (s *dropdownState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(dropdownWidget); ok {
		s.props = w.props
	}
}

func (s *dropdownState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildDropdown(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }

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
		// 首帧 layout 前 triggerRO 未捕获：提交一次重建，在已布局树上登记菜单。
		if s.inst.IsOpen() && s.inst.triggerRO == nil && !s.retryPending {
			s.retryPending = true
			w.Post(func() {
				s.retryPending = false
				s.SetState(func() {})
			})
		}
	}

	return dropdownTriggerWidget{child: child, inst: s.inst}
}

func (s *dropdownState) Dispose() {
	if s.inst != nil {
		s.inst.cancelDelay()
		if s.inst.popups != nil {
			s.inst.popups.Clear(s.inst.popupID)
		}
	}
	s.inst = nil
}

// dropdownTriggerWidget captures the laid-out trigger render object (anchor) and
// wraps it with the hover/click interaction region.
type dropdownTriggerWidget struct {
	child Widget
	inst  *DropdownInstance
}

func (w dropdownTriggerWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w dropdownTriggerWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 || children[0] == nil {
		return nil
	}
	inst := w.inst
	inst.triggerRO = children[0]
	if inst.props.OpenSet || inst.props.Disabled || inst.props.Trigger == "manual" || inst.props.Trigger == "contextMenu" {
		return children[0]
	}
	reg := behavior.NewInteractiveRegion(behavior.InteractiveConfig{Label: inst.props.TrackID}, children[0])
	reg.SetDebugName("dropdown-region-" + inst.props.TrackID)
	if inst.props.Trigger == "click" {
		reg.OnTap = inst.toggle
	} else {
		reg.OnStateChange = inst.onHoverChange
	}
	inst.region = reg
	inst.triggerRO = reg
	return reg
}
