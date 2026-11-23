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

// affix_state.go — Affix 声明式 Widget（Flutter W1-W7）。

// Affix builds one antd Affix（声明式入口）.
func Affix(props AffixProps) Widget { return affixWidget{props: props} }

type affixWidget struct{ props AffixProps }

func (w affixWidget) CreateState() State { return &affixState{props: w.props} }

type affixState struct {
	StateBase
	props AffixProps
	inst  *AffixInstance
}

func (s *affixState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(affixWidget); ok {
		s.props = w.props
	}
}

func (s *affixState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildAffix(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *affixState) Dispose() { s.inst = nil }
