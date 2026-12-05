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

import "github.com/energye/gpui/ui/focus"

// Switch builds one antd Switch（render 实例模式）.
func Switch(props SwitchProps) Widget { return switchWidget{props: props} }

type switchWidget struct{ props SwitchProps }

func (w switchWidget) CreateState() State { return &switchState{props: w.props} }

type switchState struct {
	StateBase
	props      SwitchProps
	inst       *SwitchInstance
	node       *focus.FocusNode
	autoFocused bool
}

func (s *switchState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(switchWidget); ok {
		s.props = w.props
	}
}

func (s *switchState) scopeProps(ctx BuildContext) SwitchProps {
	p := s.props
	p.Size = scopeSize(ctx, p.Size)
	return p
}

func (s *switchState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildSwitch(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.registerFocus(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// registerFocus wires the keyboard node with the window ring; the region
// rebuilds on prop refresh, so carry focus across node identity changes.
func (s *switchState) registerFocus(ctx BuildContext) {
	n := s.inst.FocusNode()
	if n == nil {
		if s.node != nil {
			if w := ctx.Window(); w != nil && w.FocusManager() != nil {
				w.FocusManager().Unregister(s.node)
			}
			s.node = nil
		}
		return
	}
	w := ctx.Window()
	if w == nil {
		return
	}
	mgr := w.FocusManager()
	if mgr == nil {
		return
	}
	if n == s.node {
		if s.props.AutoFocus && !s.autoFocused {
			s.autoFocused = true
			n.RequestFocus()
		}
		return
	}
	hadFocus := s.node != nil && s.node.HasFocus()
	if s.node != nil {
		mgr.Unregister(s.node)
	}
	mgr.Register(n)
	if hadFocus || (s.props.AutoFocus && !s.autoFocused) {
		s.autoFocused = true
		n.RequestFocus()
	}
	s.node = n
}

func (s *switchState) Dispose() {
	if s.node != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.node)
			}
		}
	}
	s.node = nil
	s.inst = nil
}
