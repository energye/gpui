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

// 实现模式：INSTANCE（State 持 *SelectInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// select_state.go — Select。

import (
	"github.com/energye/gpui/ui/focus"
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Select builds one antd Select.
func Select(props SelectProps) Widget { return selectWidget{props: props} }

type selectWidget struct{ props SelectProps }

func (w selectWidget) CreateState() State { return &selectState{props: w.props} }

type selectState struct {
	StateBase
	props      SelectProps
	inst       *SelectInstance
	registered bool
	optTrees   map[int]*elementTree
}

func (s *selectState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(selectWidget); ok {
		s.props = w.props
	}
}

func (s *selectState) scopeProps(ctx BuildContext) SelectProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *selectState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildSelect(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.buildOptionOverlay(ctx)
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.inst.popups = w.Popups()
		if !s.registered {
			if mgr := w.FocusManager(); mgr != nil {
				if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok && n != nil {
					mgr.Register(n)
					s.registered = true
				}
			}
		}
	}
	// 初始即 open（受控 open）也要把出流下拉登记到 PopupHost，否则首帧不显示。
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("select", n)
	}
	w, h := s.inst.Size()
	return SizedBox(w, h, renderObjectWidget{ro: s.inst.Outer()})
}

// buildOptionOverlay builds the optionRender Widget rows (official optionRender).
func (s *selectState) buildOptionOverlay(ctx BuildContext) {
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

func (s *selectState) Dispose() {
	if s.inst != nil && s.registered {
		if n, ok := s.inst.FocusNode().(*focus.FocusNode); ok {
			unregisterFocusNode(s.Context(), n)
		}
	}
	for i, t := range s.optTrees {
		t.Unmount()
		delete(s.optTrees, i)
	}
	s.registered = false
	s.inst = nil
}
