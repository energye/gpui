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

// 实现模式：INSTANCE（State 持 *DatePickerInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// date_picker_state.go — DatePicker。

// DatePicker builds one antd DatePicker.
func DatePicker(props DatePickerProps) Widget { return datePickerWidget{props: props} }

type datePickerWidget struct{ props DatePickerProps }

func (w datePickerWidget) CreateState() State { return &datePickerState{props: w.props} }

type datePickerState struct {
	StateBase
	props DatePickerProps
	inst  *DatePickerInstance
	win   *Window
}

func (s *datePickerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(datePickerWidget); ok {
		s.props = w.props
	}
}

func (s *datePickerState) scopeProps(ctx BuildContext) DatePickerProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *datePickerState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildDatePicker(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.win = w
		s.inst.popups = w.Popups()
		if n := s.inst.InputFocusNode(); n != nil {
			w.FocusManager().Register(n)
		}
	}
	// 初始即 open（受控 open）也要把出流面板登记到 PopupHost，
	// 否则首帧面板不显示、需一次交互才出现。
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("date-picker", n)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *datePickerState) Dispose() {
	if s.win != nil && s.inst != nil {
		unregisterFocusNodeOn(s.win, s.inst.InputFocusNode())
	}
	s.inst = nil
}
