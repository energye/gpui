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

// color_picker_state.go — ColorPicker 声明式 Widget（Flutter W1-W7）。

// ColorPicker builds one antd ColorPicker（声明式入口）.
func ColorPicker(props ColorPickerProps) Widget { return colorPickerWidget{props: props} }

type colorPickerWidget struct{ props ColorPickerProps }

func (w colorPickerWidget) CreateState() State { return &colorPickerState{props: w.props} }

type colorPickerState struct {
	StateBase
	props ColorPickerProps
	inst  *ColorPickerInstance
}

func (s *colorPickerState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(colorPickerWidget); ok {
		s.props = w.props
	}
}

func (s *colorPickerState) scopeProps(ctx BuildContext) ColorPickerProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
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
		s.inst.popups = w.Popups()
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *colorPickerState) Dispose() { s.inst = nil }
