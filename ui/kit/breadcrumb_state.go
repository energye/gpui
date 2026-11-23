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

// breadcrumb_state.go — Breadcrumb 声明式 Widget（Flutter W1-W7）。

// Breadcrumb builds one antd Breadcrumb（声明式入口）.
func Breadcrumb(props BreadcrumbProps) Widget { return breadcrumbWidget{props: props} }

type breadcrumbWidget struct{ props BreadcrumbProps }

func (w breadcrumbWidget) CreateState() State { return &breadcrumbState{props: w.props} }

type breadcrumbState struct {
	StateBase
	props BreadcrumbProps
	inst  *BreadcrumbInstance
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
	return renderObjectWidget{ro: s.inst.Outer()}
}

func (s *breadcrumbState) Dispose() { s.inst = nil }
