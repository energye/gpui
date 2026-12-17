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

// 实现模式：INSTANCE（State 持 *SplitterInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

// splitter_state.go — Splitter。

import (
	"fmt"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// Splitter builds one antd Splitter（面板内容按 Panels 顺序对应 children）.
func Splitter(props SplitterProps, children ...Widget) Widget {
	return splitterWidget{props: props, children: children}
}

type splitterWidget struct {
	props    SplitterProps
	children []Widget
}

func (w splitterWidget) CreateState() State {
	return &splitterState{props: w.props, children: w.children}
}

type splitterState struct {
	StateBase
	props     SplitterProps
	children  []Widget
	inst          *SplitterInstance
	iconTrees     map[int]*elementTree
	collapseTrees map[string]*elementTree
}

func (s *splitterState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(splitterWidget); ok {
		s.props = w.props
		s.children = w.children
	}
}

func (s *splitterState) Build(ctx BuildContext) Widget {
	if len(s.props.Panels) == 0 {
		return SizedBox(0, 0, nil)
	}
	return splitterBodyWidget{st: s, props: s.props, children: s.children}
}

func (s *splitterState) Dispose() {
	for _, t := range s.iconTrees {
		if t != nil {
			t.Unmount()
		}
	}
	for _, t := range s.collapseTrees {
		if t != nil {
			t.Unmount()
		}
	}
	s.iconTrees = nil
	s.collapseTrees = nil
	s.inst = nil
}

// splitterBodyWidget hosts panel content through SplitterInstance; drag
// updates request a rebuild so panel content re-lays with new extents.
type splitterBodyWidget struct {
	st       *splitterState
	props    SplitterProps
	children []Widget
}

func (w splitterBodyWidget) childWidgets() []Widget { return w.children }

func (w splitterBodyWidget) renderWithChildren(ctx BuildContext, children []rendering.RenderObject) rendering.RenderObject {
	if w.st.inst == nil {
		w.st.inst = BuildSplitter(ctx.ScopeCtx(), w.props, children...)
	} else {
		w.st.inst.Update(ctx.ScopeCtx(), w.props, children)
	}
	items := []rendering.StackItem{{Child: w.st.inst.Outer()}}
	if w.props.DraggerIcon == nil {
		for i, t := range w.st.iconTrees {
			if t != nil {
				t.Unmount()
			}
			delete(w.st.iconTrees, i)
		}
	} else {
		if w.st.iconTrees == nil {
			w.st.iconTrees = map[int]*elementTree{}
		}
		for i, bar := range w.st.inst.BarRects() {
			root := hitTransparentWidget{child: SizedBox(w.st.inst.r.DraggableSize, w.st.inst.r.DraggableSize, w.props.DraggerIcon)}
			// DraggerIcon widget is shared by all bars; use one element tree per
			// bar so stateful icons do not steal one another's state.
			if w.st.iconTrees[i] == nil {
				w.st.iconTrees[i] = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, root)
			} else {
				w.st.iconTrees[i].SetCtx(ctx.ScopeCtx())
				w.st.iconTrees[i].SetRoot(root)
			}
			icon := w.st.iconTrees[i].RenderObject()
			if icon == nil {
				continue
			}
			centerX := (bar.Min.X + bar.Max.X) / 2
			centerY := (bar.Min.Y + bar.Max.Y) / 2
			items = append(items, rendering.StackItem{Child: icon, Positioned: true,
				X: centerX - w.st.inst.r.DraggableSize/2, Y: centerY - w.st.inst.r.DraggableSize/2,
				Width: w.st.inst.r.DraggableSize, Height: w.st.inst.r.DraggableSize})
		}
	}
	used := map[string]bool{}
	if w.props.CollapsibleIcon != nil {
		if w.st.collapseTrees == nil {
			w.st.collapseTrees = map[string]*elementTree{}
		}
		for _, z := range w.st.inst.CollapseZones() {
			iconW := SplitterCollapseIconFor(w.props, z.Side)
			if iconW == nil {
				continue
			}
			key := fmt.Sprintf("%d-%s", z.Index, z.Side)
			used[key] = true
			root := hitTransparentWidget{child: SizedBox(w.st.inst.r.DraggableSize, w.st.inst.r.DraggableSize, iconW)}
			if w.st.collapseTrees[key] == nil {
				w.st.collapseTrees[key] = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), nil, nil, root)
			} else {
				w.st.collapseTrees[key].SetCtx(ctx.ScopeCtx())
				w.st.collapseTrees[key].SetRoot(root)
			}
			icon := w.st.collapseTrees[key].RenderObject()
			if icon == nil {
				continue
			}
			cx := (z.Rect.Min.X + z.Rect.Max.X) / 2
			cy := (z.Rect.Min.Y + z.Rect.Max.Y) / 2
			items = append(items, rendering.StackItem{Child: icon, Positioned: true,
				X: cx - w.st.inst.r.DraggableSize/2, Y: cy - w.st.inst.r.DraggableSize/2,
				Width: w.st.inst.r.DraggableSize, Height: w.st.inst.r.DraggableSize})
		}
	}
	for key, t := range w.st.collapseTrees {
		if used[key] {
			continue
		}
		if t != nil {
			t.Unmount()
		}
		delete(w.st.collapseTrees, key)
	}
	if len(items) == 1 {
		return w.st.inst.Outer()
	}
	return prim.NewStackBox(items)
}
