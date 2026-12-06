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

// input_number_state.go — InputNumber 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/focus"
)

// InputNumber builds one antd InputNumber（声明式入口）.
func InputNumber(props InputNumberProps) Widget { return inputNumberWidget{props: props} }

type inputNumberWidget struct{ props InputNumberProps }

func (w inputNumberWidget) CreateState() State { return &inputNumberState{props: w.props} }

type inputNumberState struct {
	StateBase
	props      InputNumberProps
	inst       *InputNumberInstance
	registered bool
}

func (s *inputNumberState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputNumberWidget); ok {
		s.props = w.props
	}
}

func (s *inputNumberState) scopeProps(ctx BuildContext) InputNumberProps {
	p := s.props
	p.Size, p.Variant, p.VariantSet, p.Disabled = inputScope(ctx, p.Size, p.Variant, p.VariantSet, p.Disabled)
	return p
}

func (s *inputNumberState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildInputNumber(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	if !s.registered {
		if w := ctx.Window(); w != nil {
			if mgr := w.FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Register(n)
					s.registered = true
				}
			}
		}
	}
	w, h := s.inst.Size()
	instRO := renderObjectWidget{ro: s.inst.Outer()}
	// addon（官方 deprecated 但仍渲染）：Space.Compact 贴边拼、共享边框。
	if p.AddonBefore != "" || p.AddonAfter != "" {
		kids := []Widget{}
		if p.AddonBefore != "" {
			kids = append(kids, buildInputAddon(ctx, p.AddonBefore, h))
		}
		kids = append(kids, instRO)
		if p.AddonAfter != "" {
			kids = append(kids, buildInputAddon(ctx, p.AddonAfter, h))
		}
		return SpaceCompact(kids...)
	}
	return SizedBox(w, h, instRO)
}

func (s *inputNumberState) Dispose() {
	if s.inst != nil && s.registered {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Unregister(n)
				}
			}
		}
	}
	s.registered = false
	s.inst = nil
}
