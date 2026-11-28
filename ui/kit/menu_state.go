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

// menu_state.go — Menu 声明式 Widget。子菜单浮层（纵向/横向）经窗口 PopupHost 出流。

import (
	"github.com/energye/gpui/ui/rendering"
)

// Menu builds one antd Menu（声明式入口）.
func Menu(props MenuProps) Widget { return menuWidget{props: props} }

type menuWidget struct{ props MenuProps }

func (w menuWidget) CreateState() State { return &menuState{props: w.props} }

type menuState struct {
	StateBase
	props MenuProps
	inst  *MenuInstance
}

func (s *menuState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(menuWidget); ok {
		s.props = w.props
	}
}

func (s *menuState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildMenu(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
		s.inst.popups = w.Popups()
		if a, b := w.Size(); a > 0 && b > 0 {
			s.inst.viewportW, s.inst.viewportH = float64(a), float64(b)
		}
		s.inst.scroll = w.PageScrollY()
		n := 0
		if s.inst.activeKey != "" {
			n = 1
		}
		w.SetOverlayCount("popup", n)
	}
	return menuWrapWidget{child: renderObjectWidget{ro: s.inst.outer}, inst: s.inst}
}

func (s *menuState) Dispose() {
	if s.inst != nil {
		s.inst.delay.Cancel()
		s.inst.closePopup(false)
	}
	s.inst = nil
}

// menuWrapWidget captures the laid-out menu render object (popup anchor source).
type menuWrapWidget struct {
	child Widget
	inst  *MenuInstance
}

func (w menuWrapWidget) childWidgets() []Widget { return []Widget{w.child} }

func (w menuWrapWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if len(children) == 0 {
		return nil
	}
	w.inst.triggerRO = children[0]
	return children[0]
}
