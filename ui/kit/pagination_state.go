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

// pagination_state.go — Pagination 声明式 Widget（Flutter W1-W7）。

// Pagination builds one antd Pagination（声明式入口）.
func Pagination(props PaginationProps) Widget { return paginationWidget{props: props} }

type paginationWidget struct{ props PaginationProps }

func (w paginationWidget) CreateState() State { return &paginationState{props: w.props} }

type paginationState struct {
	StateBase
	props PaginationProps
	inst  *PaginationInstance
}

func (s *paginationState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(paginationWidget); ok {
		s.props = w.props
	}
}

func (s *paginationState) Build(ctx BuildContext) Widget {
	if s.inst == nil {
		s.inst = BuildPagination(ctx.ScopeCtx(), s.props)
	} else {
		s.inst.updateProps(s.props)
	}
	if s.inst.PageCount() == 0 || (s.props.HideOnSinglePage && s.inst.PageCount() <= 1) {
		return SizedBox(0, 0, nil)
	}
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *paginationState) Dispose() { s.inst = nil }
