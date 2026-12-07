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

// tree_state.go — Tree 声明式 Widget（Flutter W1-W7）。Build 产出展平树面。

// Tree builds one antd Tree（声明式入口）.
func Tree(props TreeProps) Widget { return treeWidget{props: props} }

type treeWidget struct{ props TreeProps }

func (w treeWidget) CreateState() State { return &treeState{props: w.props} }

type treeState struct {
	StateBase
	props        TreeProps
	inst         *TreeInstance
	motionTicker *kitMotionTicker
}

func (s *treeState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(treeWidget); ok {
		s.props = w.props
	}
}

func (s *treeState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildTree(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	s.inst.onMotionStart = func() { s.syncMotionTicker(ctx) }
	s.syncMotionTicker(ctx)
	return renderObjectWidget{ro: s.inst.Outer()}
}

// syncMotionTicker 启停展开/收起过渡 ticker.
func (s *treeState) syncMotionTicker(ctx BuildContext) {
	syncKitMotionTicker(ctx, &s.motionTicker, s.inst != nil && s.inst.motionRunning(), s.inst.advanceMotion)
}

func (s *treeState) Dispose() {
	if s.motionTicker != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			ctx.Window().RemoveTicker(s.motionTicker)
		}
		s.motionTicker = nil
	}
	s.inst = nil
}
