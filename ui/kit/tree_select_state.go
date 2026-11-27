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

// tree_select_state.go — TreeSelect 声明式 Widget（Flutter W1-W7）。

// TreeSelect builds one antd TreeSelect（声明式入口）.
func TreeSelect(props TreeSelectProps) Widget { return treeSelectWidget{props: props} }

type treeSelectWidget struct{ props TreeSelectProps }

func (w treeSelectWidget) CreateState() State { return &treeSelectState{props: w.props} }

type treeSelectState struct {
	StateBase
	props TreeSelectProps
	inst  *TreeSelectInstance
	win   *Window
}

func (s *treeSelectState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(treeSelectWidget); ok {
		s.props = w.props
	}
}

func (s *treeSelectState) scopeProps(ctx BuildContext) TreeSelectProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	return p
}

func (s *treeSelectState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildTreeSelect(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.win = w
		s.inst.popups = w.Popups()
		// 搜索编辑器焦点节点须登记到窗口焦点管理器，键盘事件才会路由到它。
		if n := s.inst.SearchFocusNode(); n != nil {
			w.FocusManager().Register(n)
		}
	}
	// 初始即 open（defaultOpen/受控 open）也要把出流面板登记到 PopupHost，
	// 否则首帧面板不显示、需一次交互才出现。
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("tree-select", n)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *treeSelectState) Dispose() {
	if s.win != nil && s.inst != nil {
		if n := s.inst.SearchFocusNode(); n != nil {
			s.win.FocusManager().Unregister(n)
		}
	}
	s.inst = nil
}
