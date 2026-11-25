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

// date_picker_state.go — DatePicker 声明式 Widget（Flutter W1-W7）。

// DatePicker builds one antd DatePicker（声明式入口）.
func DatePicker(props DatePickerProps) Widget { return datePickerWidget{props: props} }

type datePickerWidget struct{ props DatePickerProps }

func (w datePickerWidget) CreateState() State { return &datePickerState{props: w.props} }

type datePickerState struct {
	StateBase
	props DatePickerProps
	inst  *DatePickerInstance
}

func (s *datePickerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(datePickerWidget); ok {
		s.props = w.props
	}
}

func (s *datePickerState) scopeProps(ctx BuildContext) DatePickerProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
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
		s.inst.popups = w.Popups()
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *datePickerState) Dispose() { s.inst = nil }
