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

// auto_complete_state.go — AutoComplete 声明式 Widget（Flutter W1-W7）。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/input"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// AutoComplete builds one antd AutoComplete（声明式入口）.
func AutoComplete(props AutoCompleteProps) Widget { return autoCompleteWidget{props: props} }

type autoCompleteWidget struct{ props AutoCompleteProps }

func (w autoCompleteWidget) CreateState() State { return &autoCompleteState{props: w.props} }

type autoCompleteState struct {
	StateBase
	props          AutoCompleteProps
	inst           *AutoCompleteInstance
	registeredNode *focus.FocusNode
	optTrees       map[int]*elementTree
}

func (s *autoCompleteState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(autoCompleteWidget); ok {
		s.props = w.props
	}
}

func (s *autoCompleteState) scopeProps(ctx BuildContext) AutoCompleteProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *autoCompleteState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildAutoComplete(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.buildOptionOverlay(ctx)
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.inst.popups = w.Popups()
		s.inst.syncPopup()
	}
	if w := ctx.Window(); w != nil {
		if mgr := w.FocusManager(); mgr != nil {
			if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil && n != s.registeredNode {
				var hadFocus bool
				if s.registeredNode != nil {
					hadFocus = s.registeredNode.HasFocus()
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
				// onInputKeyDown 走焦点节点全键通道：可打印字符由输入路由器先插入、
				// 不再经过 Box.OnKey（只有编辑键经过），焦点钩子是唯一覆盖全键的入口。
				prevKey := n.OnKey
				n.OnKey = func(e focus.KeyEvent) bool {
					if prevKey != nil && prevKey(e) {
						return true
					}
					if e.Pressed {
						s.inst.NotifyInputKey(inputKeyFromFocus(e))
					}
					return false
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

// buildOptionOverlay builds the optionRender Widget rows (official optionRender).
func (s *autoCompleteState) buildOptionOverlay(ctx BuildContext) {
	if s.props.OptionRender == nil || !s.inst.IsOpen() {
		for i, t := range s.optTrees {
			t.Unmount()
			delete(s.optTrees, i)
		}
		s.inst.SetOptionOverlay(nil)
		return
	}
	if s.optTrees == nil {
		s.optTrees = map[int]*elementTree{}
	}
	rects := s.inst.OptionOverlayRects()
	seen := map[int]bool{}
	var items []rendering.StackItem
	for _, rc := range rects {
		seen[rc.Index] = true
		slot := hitTransparentWidget{child: SizedBox(rc.W, rc.H, s.props.OptionRender(rc.Option, rc.Index))}
		t := s.optTrees[rc.Index]
		if t == nil {
			t = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), slot)
			s.optTrees[rc.Index] = t
		} else {
			t.SetCtx(ctx.ScopeCtx())
			t.SetRoot(slot)
		}
		ro := t.RenderObject()
		if ro == nil {
			continue
		}
		items = append(items, rendering.StackItem{Child: ro, Positioned: true, X: rc.X, Y: rc.Y, Width: rc.W, Height: rc.H})
	}
	for i, t := range s.optTrees {
		if !seen[i] {
			t.Unmount()
			delete(s.optTrees, i)
		}
	}
	if len(items) == 0 {
		s.inst.SetOptionOverlay(nil)
		return
	}
	s.inst.SetOptionOverlay(renderObjectWidget{ro: prim.NewStackBox(items)})
}

func (s *autoCompleteState) Dispose() {
	if s.inst != nil && s.registeredNode != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.registeredNode)
			}
		}
	}
	s.registeredNode = nil
	for i, t := range s.optTrees {
		t.Unmount()
		delete(s.optTrees, i)
	}
	s.inst = nil
}

// inputKeyFromFocus maps a focus-layer key event back to the input-layer one
// (onInputKeyDown 的桌面事件面：focus KeyCode → input.Key，未知码保留 rune)。
func inputKeyFromFocus(e focus.KeyEvent) input.KeyEvent {
	var k input.Key
	switch e.KeyCode {
	case focus.KeyTab, focus.KeyTabASCII:
		k = input.KeyTab
	case focus.KeyEnter, focus.KeyEnterASCII:
		k = input.KeyEnter
	case focus.KeySpace:
		k = input.KeySpace
	case focus.KeyShiftL, focus.KeyShiftR:
		k = input.KeyShift
	case 0xffe3:
		k = input.KeyControl
	case 0xffe9:
		k = input.KeyAlt
	case 0xffeb:
		k = input.KeyMeta
	case 0xff50:
		k = input.KeyHome
	case 0xff57:
		k = input.KeyEnd
	case 0xff55:
		k = input.KeyPageUp
	case 0xff56:
		k = input.KeyPageDown
	case 0xff51:
		k = input.KeyArrowLeft
	case 0xff52:
		k = input.KeyArrowUp
	case 0xff53:
		k = input.KeyArrowRight
	case 0xff54:
		k = input.KeyArrowDown
	}
	return input.KeyEvent{Key: k, Rune: e.Rune, Pressed: e.Pressed}
}
