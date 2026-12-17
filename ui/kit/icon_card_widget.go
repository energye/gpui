//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
//----------------------------------------

package kit

// 实现模式：INSTANCE（State 持 *IconCardInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// IconCard builds one interactive icon catalog card (antd icon overview
// page parity): hover highlights with primary tokens, click fires the
// hook, disabled swallows. The example layer only passes demo data — the
// hover/click state machine lives here (组件行为只能在组件层).
func IconCard(props IconCardProps) Widget { return iconCardWidget{props: props} }

type iconCardWidget struct{ props IconCardProps }

func (w iconCardWidget) CreateState() State { return &iconCardState{props: w.props} }

// iconCardState builds the card instance once; the instance owns the
// behavior region, whose hover/pressed state survives rebuilds (paint-time
// state reads — a hover flip never rebuilds this subtree).
type iconCardState struct {
	StateBase
	props IconCardProps
	inst  *IconCardInstance
}

func (s *iconCardState) Build(ctx BuildContext) Widget {
	p := s.props
	if p.Face == nil {
		p.Face = ctx.Face()
	}
	if s.inst == nil {
		s.inst = BuildIconCard(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

// Dispose clears the instance (the region unmounts with the render tree).
func (s *iconCardState) Dispose() { s.inst = nil }
