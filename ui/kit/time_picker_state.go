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

// 实现模式：INSTANCE（State 持 *TimePickerInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// time_picker_state.go — TimePicker。

// TimePicker builds one antd TimePicker.
func TimePicker(props TimePickerProps) Widget { return timePickerWidget{props: props} }

type timePickerWidget struct{ props TimePickerProps }

func (w timePickerWidget) CreateState() State { return &timePickerState{props: w.props} }

type timePickerState struct {
	StateBase
	props TimePickerProps
	inst  *TimePickerInstance
	win   *Window
}

func (s *timePickerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(timePickerWidget); ok {
		s.props = w.props
	}
}

func (s *timePickerState) scopeProps(ctx BuildContext) TimePickerProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *timePickerState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildTimePicker(ctx.ScopeCtx(), p)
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
	// 初始即 open（受控 open）也要登记出流面板。
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("time-picker", n)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *timePickerState) Dispose() {
	if s.win != nil && s.inst != nil {
		unregisterFocusNodeOn(s.win, s.inst.InputFocusNode())
	}
	s.inst = nil
}
