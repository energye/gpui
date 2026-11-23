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

// anchor_state.go — Anchor 声明式 Widget（Flutter W1-W7）。

// Anchor builds one antd Anchor（声明式入口）.
func Anchor(props AnchorProps) Widget { return anchorWidget{props: props} }

type anchorWidget struct{ props AnchorProps }

func (w anchorWidget) CreateState() State { return &anchorState{props: w.props} }

type anchorState struct {
	StateBase
	props AnchorProps
	inst  *AnchorInstance
}

func (s *anchorState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(anchorWidget); ok {
		s.props = w.props
	}
}

func (s *anchorState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildAnchor(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if len(s.props.Items) == 0 {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *anchorState) Dispose() { s.inst = nil }
