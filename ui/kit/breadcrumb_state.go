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

// 实现模式：INSTANCE（State 持 *BreadcrumbInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// breadcrumb_state.go — Breadcrumb。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Breadcrumb builds one antd Breadcrumb.
func Breadcrumb(props BreadcrumbProps) Widget { return breadcrumbWidget{props: props} }

type breadcrumbWidget struct{ props BreadcrumbProps }

func (w breadcrumbWidget) CreateState() State { return &breadcrumbState{props: w.props} }

type breadcrumbState struct {
	StateBase
	props BreadcrumbProps
	inst  *BreadcrumbInstance
	trees map[int]*elementTree
}

func (s *breadcrumbState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(breadcrumbWidget); ok {
		s.props = w.props
	}
}

func (s *breadcrumbState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildBreadcrumb(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	widths := map[int]float64{}
	seen := map[int]bool{}
	for i := range s.props.Items {
		slot, ok := s.props.itemWidget(i)
		if !ok {
			continue
		}
		seen[i] = true
		if s.trees == nil {
			s.trees = map[int]*elementTree{}
		}
		t := s.trees[i]
		if t == nil {
			t = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), slot)
			s.trees[i] = t
		} else {
			t.SetCtx(ctx.ScopeCtx())
			t.SetRoot(slot)
		}
		ro := t.RenderObject()
		if ro == nil {
			continue
		}
		sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: 200})
		widths[i] = sz.Width
	}
	for i, t := range s.trees {
		if !seen[i] {
			t.Unmount()
			delete(s.trees, i)
		}
	}
	s.inst.SetItemWidgetWidths(widths)
	if w := ctx.Window(); w != nil {
		s.inst.SetWindow(w)
	}
	s.inst.syncPopup()
	if len(widths) == 0 {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	items := []rendering.StackItem{{Child: s.inst.Outer()}}
	for i := range widths {
		t := s.trees[i]
		if t == nil {
			continue
		}
		ro := t.RenderObject()
		if ro == nil {
			continue
		}
		sz := ro.Layout(rendering.Constraints{MinWidth: 0, MaxWidth: 400, MinHeight: 0, MaxHeight: 200})
		rc, ok := s.inst.ItemWidgetRect(i)
		if !ok {
			continue
		}
		items = append(items, rendering.StackItem{Child: ro, Positioned: true,
			X: rc.Min.X, Y: (s.inst.h - sz.Height) / 2, Width: rc.Max.X - rc.Min.X, Height: sz.Height})
	}
	return renderObjectWidget{ro: prim.NewStackBox(items)}
}

func (s *breadcrumbState) Dispose() {
	for i, t := range s.trees {
		t.Unmount()
		delete(s.trees, i)
	}
	s.inst = nil
}
