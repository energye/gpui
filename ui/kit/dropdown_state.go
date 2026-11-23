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

// dropdown_state.go — Dropdown 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Dropdown builds one antd Dropdown（声明式入口）.
func Dropdown(props DropdownProps) Widget { return dropdownWidget{props: props} }

type dropdownWidget struct{ props DropdownProps }

func (w dropdownWidget) CreateState() State { return &dropdownState{props: w.props} }

type dropdownState struct {
	StateBase
	props DropdownProps
	inst  *DropdownInstance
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
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("popup", n)
	}
	child := s.props.Child
	if child == nil {
		child = SizedBox(0, 0, nil)
	}
	if !s.inst.IsOpen() {
		if !s.props.OpenSet && !s.props.Disabled && s.props.Trigger != "manual" {
			return Interactive(child, s.toggle, false, s.props.TrackID)
		}
		return child
	}
	return dropdownOverlayWidget{child: child, menu: renderObjectWidget{ro: s.inst.Outer()}, inst: s.inst}
}

func (s *dropdownState) toggle() {
	if s.inst == nil {
		return
	}
	s.inst.SetOpen(!s.inst.IsOpen())
	s.SetState(func() {})
}

func (s *dropdownState) Dispose() { s.inst = nil }

// dropdownOverlayWidget stacks the trigger + menu.
type dropdownOverlayWidget struct {
	child Widget
	menu  Widget
	inst  *DropdownInstance
}

func (w dropdownOverlayWidget) childWidgets() []Widget { return []Widget{w.child, w.menu} }

func (w dropdownOverlayWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	box := rendering.NewAbsoluteBox(0, 0)
	if len(children) > 0 && children[0] != nil {
		box.Place(children[0], 0, 0)
	}
	if len(children) > 1 && children[1] != nil {
		mw, _ := w.inst.MenuSize()
		_, my := w.inst.MenuOffset(mw, 0)
		box.Place(children[1], 0, my)
	}
	return box
}
