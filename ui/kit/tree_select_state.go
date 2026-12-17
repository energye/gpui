//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// 实现模式：INSTANCE（State 持 *TreeSelectInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

import (
	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/rendering"
)

// tree_select_state.go — TreeSelect。

// TreeSelect builds one antd TreeSelect.
func TreeSelect(props TreeSelectProps) Widget { return treeSelectWidget{props: props} }

type treeSelectWidget struct{ props TreeSelectProps }

func (w treeSelectWidget) CreateState() State { return &treeSelectState{props: w.props} }

type treeSelectState struct {
	StateBase
	props     TreeSelectProps
	inst      *TreeSelectInstance
	win       *Window
	nodeTrees map[string]*elementTree
	tagTrees  map[string]*elementTree
}

func (s *treeSelectState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(treeSelectWidget); ok {
		s.props = w.props
	}
}

func (s *treeSelectState) scopeProps(ctx BuildContext) TreeSelectProps {
	p := s.props
	scopeInputProps(ctx, &p.Size, &p.Variant, &p.VariantSet, &p.Disabled)
	return p
}

func (s *treeSelectState) Build(ctx BuildContext) Widget {
	p := s.scopeProps(ctx)
	if s.inst == nil {
		s.inst = BuildTreeSelect(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	s.inst.onChanged = func() { s.SetState(func() {}) }
	s.buildNodeOverlay(ctx)
	s.inst.popups = nil
	if w := ctx.Window(); w != nil {
		s.win = w
		s.inst.popups = w.Popups()
		// 搜索编辑器焦点节点须登记到窗口焦点管理器，键盘事件才会路由到它。
		if n := s.inst.SearchFocusNode(); n != nil {
			w.FocusManager().Register(n)
		}
	}
	// 初始即 open（defaultOpen/受控 open）也要把出流面板登记到 PopupHost，
	// 否则首帧面板不显示、需一次交互才出现。
	s.inst.syncPopup()
	if w := ctx.Window(); w != nil {
		n := 0
		if s.inst.IsOpen() {
			n = 1
		}
		w.SetOverlayCount("tree-select", n)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

// buildNodeOverlay builds treeTitleRender Widget rows.
func (s *treeSelectState) buildNodeOverlay(ctx BuildContext) {
	if s.props.NodeRender == nil || !s.inst.IsOpen() {
		for k, t := range s.nodeTrees {
			t.Unmount()
			delete(s.nodeTrees, k)
		}
		s.inst.SetNodeOverlay(nil)
		return
	}
	if s.nodeTrees == nil {
		s.nodeTrees = map[string]*elementTree{}
	}
	rects := s.inst.NodeOverlayRects()
	seen := map[string]bool{}
	var items []rendering.StackItem
	for _, rc := range rects {
		key := rc.Node.Value
		seen[key] = true
		slot := hitTransparentWidget{child: SizedBox(rc.W, rc.H, s.props.NodeRender(rc.Node))}
		t := s.nodeTrees[key]
		if t == nil {
			t = newElementTreeFor(ctx.ScopeCtx(), ctx.Face(), ctx.Window(), ctx.App(), slot)
			s.nodeTrees[key] = t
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
	for k, t := range s.nodeTrees {
		if !seen[k] {
			t.Unmount()
			delete(s.nodeTrees, k)
		}
	}
	if len(items) == 0 {
		s.inst.SetNodeOverlay(nil)
		return
	}
	s.inst.SetNodeOverlay(renderObjectWidget{ro: prim.NewStackBox(items)})
}

func (s *treeSelectState) Dispose() {
	if s.win != nil && s.inst != nil {
		unregisterFocusNodeOn(s.win, s.inst.SearchFocusNode())
	}
	for k, t := range s.nodeTrees {
		t.Unmount()
		delete(s.nodeTrees, k)
	}
	for k, t := range s.tagTrees {
		t.Unmount()
		delete(s.tagTrees, k)
	}
	s.inst = nil
}
