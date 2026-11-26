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

// mentions_state.go — Mentions 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/focus"
)

// Mentions builds one antd Mentions（声明式入口）.
func Mentions(props MentionsProps) Widget { return mentionsWidget{props: props} }

type mentionsWidget struct{ props MentionsProps }

func (w mentionsWidget) CreateState() State { return &mentionsState{props: w.props} }

type mentionsState struct {
	StateBase
	props      MentionsProps
	inst       *MentionsInstance
	registered bool
}

func (s *mentionsState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(mentionsWidget); ok {
		s.props = w.props
	}
}

func (s *mentionsState) scopeProps(ctx BuildContext) MentionsProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	return p
}

func (s *mentionsState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildMentions(ctx.ScopeCtx(), p)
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

func (s *mentionsState) Dispose() {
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
