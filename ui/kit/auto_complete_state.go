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

// auto_complete_state.go — AutoComplete 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/focus"
)

// AutoComplete builds one antd AutoComplete（声明式入口）.
func AutoComplete(props AutoCompleteProps) Widget { return autoCompleteWidget{props: props} }

type autoCompleteWidget struct{ props AutoCompleteProps }

func (w autoCompleteWidget) CreateState() State { return &autoCompleteState{props: w.props} }

type autoCompleteState struct {
	StateBase
	props      AutoCompleteProps
	inst       *AutoCompleteInstance
	registered bool
}

func (s *autoCompleteState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(autoCompleteWidget); ok {
		s.props = w.props
	}
}

func (s *autoCompleteState) scopeProps(ctx BuildContext) AutoCompleteProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	return p
}

func (s *autoCompleteState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildAutoComplete(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.inst.popups = w.Popups()
	}
	if !s.registered {
		if w := ctx.Window(); w != nil {
			if mgr := w.FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Register(n)
					s.registered = true
				}
			}
		}
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *autoCompleteState) Dispose() {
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
