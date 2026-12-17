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

// 实现模式：INSTANCE（State 持 *CascaderInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// cascader_state.go — Cascader。

// Cascader builds one antd Cascader.
func Cascader(props CascaderProps) Widget { return cascaderWidget{props: props} }

type cascaderWidget struct{ props CascaderProps }

func (w cascaderWidget) CreateState() State { return &cascaderState{props: w.props} }

type cascaderState struct {
	StateBase
	props CascaderProps
	inst  *CascaderInstance
	win   *Window
}

func (s *cascaderState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(cascaderWidget); ok {
		s.props = w.props
	}
}

func (s *cascaderState) scopeProps(ctx BuildContext) CascaderProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *cascaderState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildCascader(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.win = w
		s.inst.popups = w.Popups()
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
		w.SetOverlayCount("cascader", n)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *cascaderState) Dispose() {
	if s.win != nil && s.inst != nil {
		unregisterFocusNodeOn(s.win, s.inst.SearchFocusNode())
	}
	s.inst = nil
}
