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

// input_state.go — Input 声明式 Widget（Flutter W1-W7）。编辑内核走
// textinput.Box；焦点节点在 Build 时注册到窗口 FocusManager，Dispose 注销。

import (
	"github.com/energye/gpui/ui/focus"
)

// Input builds one antd Input（声明式入口）.
func Input(props InputProps) Widget { return inputWidget{props: props} }

type inputWidget struct{ props InputProps }

func (w inputWidget) CreateState() State { return &inputState{props: w.props} }

type inputState struct {
	StateBase
	props          InputProps
	inst           *InputInstance
	registeredNode *focus.FocusNode
}

func (s *inputState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(inputWidget); ok {
		s.props = w.props
	}
}

// scopeProps applies ConfigProvider subtree overrides with
//「显式 props > ctx > 组件默认」precedence (size / variant / disabled).
func (s *inputState) scopeProps(ctx BuildContext) InputProps {
	p := s.props
	if p.Size == "" {
		p.Size = InputSize(string(ctx.Size()))
	}
	if !p.VariantSet {
		if cv := string(ctx.ScopeCtx().Variant); cv != "" {
			p.Variant = InputVariant(cv)
		}
	}
	if ctx.Disabled() {
		p.Disabled = true
	}
	return p
}

func (s *inputState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildInput(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	// 焦点节点注册：实例 updateProps 可能重建编辑内核（新节点），按节点
	// 身份重新注册——只注册首建节点会让后续点击聚焦失败（Form 键入实测）。
	if fm := ctx.Window(); fm != nil {
		if mgr := fm.FocusManager(); mgr != nil {
			if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil && n != s.registeredNode {
				hadFocus := s.registeredNode != nil && s.registeredNode.HasFocus()
				if s.registeredNode != nil {
					mgr.Unregister(s.registeredNode)
				}
				prev := n.OnFocusChange
				n.OnFocusChange = func(focused bool) {
					if prev != nil {
						prev(focused)
					}
					if focused && s.props.OnFocus != nil {
						s.props.OnFocus()
					}
					if !focused && s.props.OnBlur != nil {
						s.props.OnBlur()
					}
				}
				mgr.Register(n)
				if hadFocus {
					n.RequestFocus()
				}
				s.registeredNode = n
			}
		}
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

func (s *inputState) Dispose() {
	if s.registeredNode != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.registeredNode)
			}
		}
	}
	s.registeredNode = nil
	s.inst = nil
}
