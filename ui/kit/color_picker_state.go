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

// 实现模式：INSTANCE（State 持 *ColorPickerInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// color_picker_state.go — ColorPicker。

import "github.com/energye/gpui/ui/focus"

// ColorPicker builds one antd ColorPicker.
func ColorPicker(props ColorPickerProps) Widget { return colorPickerWidget{props: props} }

type colorPickerWidget struct{ props ColorPickerProps }

func (w colorPickerWidget) CreateState() State { return &colorPickerState{props: w.props} }

type colorPickerState struct {
	StateBase
	props      ColorPickerProps
	inst       *ColorPickerInstance
	win        *Window
	registered []*focus.FocusNode // 面板输入区已登记焦点节点（键盘路由）
}

func (s *colorPickerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(colorPickerWidget); ok {
		s.props = w.props
	}
}

func (s *colorPickerState) scopeProps(ctx BuildContext) ColorPickerProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *colorPickerState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildColorPicker(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.win = w
		s.inst.popups = w.Popups()
		s.syncPanelFocus(w)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

// syncPanelFocus keeps the panel color-input editors registered for keyboard
// routing (开/合与 format 切换会改变编辑器集合).
func (s *colorPickerState) syncPanelFocus(w *Window) {
	want := s.inst.PanelFocusNodes()
	keep := make(map[*focus.FocusNode]bool, len(want))
	for _, n := range want {
		keep[n] = true
	}
	for _, n := range s.registered {
		if !keep[n] {
			w.FocusManager().Unregister(n)
		}
	}
	for _, n := range want {
		w.FocusManager().Register(n)
	}
	s.registered = want
}

func (s *colorPickerState) Dispose() {
	if s.win != nil {
		for _, n := range s.registered {
			unregisterFocusNodeOn(s.win, n)
		}
	}
	s.registered = nil
	s.inst = nil
}
