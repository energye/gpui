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

import "github.com/energye/gpui/ui/focus"

// pagination_state.go — Pagination 声明式 Widget（Flutter W1-W7）。

// Pagination builds one antd Pagination（声明式入口）.
func Pagination(props PaginationProps) Widget { return paginationWidget{props: props} }

type paginationWidget struct{ props PaginationProps }

func (w paginationWidget) CreateState() State { return &paginationState{props: w.props} }

type paginationState struct {
	StateBase
	props      PaginationProps
	inst       *PaginationInstance
	jumperNode *focus.FocusNode
}

func (s *paginationState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(paginationWidget); ok {
		s.props = w.props
	}
}

func (s *paginationState) Build(ctx BuildContext) Widget {
	s.props.Screens = screensFor(ctx, s.props.Screens)
	if s.inst == nil {
		s.inst = BuildPagination(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	// quick jumper 焦点节点注册（键入需要窗口焦点管理）。
	if w := ctx.Window(); w != nil {
		if mgr := w.FocusManager(); mgr != nil {
			if n, ok := s.inst.JumperFocusNode().(*focus.FocusNode); ok && n != nil && n != s.jumperNode {
				if s.jumperNode != nil {
					mgr.Unregister(s.jumperNode)
				}
				mgr.Register(n)
				s.jumperNode = n
			}
		}
	}
	if s.inst.PageCount() == 0 || (s.props.HideOnSinglePage && s.inst.PageCount() <= 1) {
		return SizedBox(0, 0, nil)
	}
	custom := make([]bool, len(s.inst.items))
	var overlays []Widget
	if s.props.ItemRender != nil {
		for i, it := range s.inst.items {
			typ, ok := paginationItemRenderType(it.kind)
			if !ok {
				continue
			}
			w := s.props.ItemRender(it.page, typ, paginationOriginalWidget(it))
			if w == nil {
				continue
			}
			custom[i] = true
			overlays = append(overlays, Positioned(it.rect.Min.X, it.rect.Min.Y,
				hitTransparentWidget{child: SizedBox(it.rect.Max.X-it.rect.Min.X, it.rect.Max.Y-it.rect.Min.Y, w)}))
		}
	}
	s.inst.SetCustomItems(custom)
	if len(overlays) == 0 {
		return renderObjectWidget{ro: s.inst.Outer()}
	}
	w, h := s.inst.Size()
	layers := make([]Widget, 0, len(overlays)+1)
	layers = append(layers, renderObjectWidget{ro: s.inst.Outer()})
	layers = append(layers, overlays...)
	return SizedBox(w, h, Stack(layers...))
}

func paginationItemRenderType(kind string) (PaginationItemType, bool) {
	switch kind {
	case "page":
		return PaginationItemPage, true
	case "prev":
		return PaginationItemPrev, true
	case "next":
		return PaginationItemNext, true
	}
	return "", false
}

func paginationOriginalWidget(it paginationItem) Widget {
	return Text(it.label)
}

func (s *paginationState) Dispose() {
	if s.jumperNode != nil {
		if ctx := s.Context(); ctx != nil && ctx.Window() != nil {
			if mgr := ctx.Window().FocusManager(); mgr != nil {
				mgr.Unregister(s.jumperNode)
			}
		}
	}
	s.jumperNode = nil
	s.inst = nil
}
