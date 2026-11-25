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

// Switch builds one antd Switch（render 实例模式）.
func Switch(props SwitchProps) Widget { return switchWidget{props: props} }

type switchWidget struct{ props SwitchProps }

func (w switchWidget) CreateState() State { return &switchState{props: w.props} }

type switchState struct {
	StateBase
	props SwitchProps
	inst  *SwitchInstance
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
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *switchState) Dispose() { s.inst = nil }
