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

// select_state.go — Select 声明式 Widget（Flutter W1-W7）。

import "github.com/energye/gpui/ui/focus"

// Select builds one antd Select（声明式入口）.
func Select(props SelectProps) Widget { return selectWidget{props: props} }

type selectWidget struct{ props SelectProps }

func (w selectWidget) CreateState() State { return &selectState{props: w.props} }

type selectState struct {
	StateBase
	props      SelectProps
	inst       *SelectInstance
	registered bool
}

func (s *selectState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(selectWidget); ok {
		s.props = w.props
	}
}

func (s *selectState) scopeProps(ctx BuildContext) SelectProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	return p
}

func (s *selectState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildSelect(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.inst.popups = w.Popups()
		if !s.registered {
			if mgr := w.FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Register(n)
					s.registered = true
				}
			}
		}
	}
	// 初始即 open（受控 open）也要把出流下拉登记到 PopupHost，否则首帧不显示。
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("select", n)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *selectState) Dispose() {
	if s.inst != nil && s.registered {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Unregister(n)
				}
			}
		}
	}
	s.registered = false
	s.inst = nil
}
