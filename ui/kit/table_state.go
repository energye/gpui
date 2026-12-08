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

import (
	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/rendering"
)

// table_state.go — Table 声明式 Widget 的 state（管道状态 + 控制器接线）。

// Table builds one antd Table（声明式入口；渲染见 table_render.go）.
func Table(props TableProps) Widget { return tableWidget{props: props} }

type tableWidget struct{ props TableProps }

func (w tableWidget) CreateState() State { return &tableState{props: w.props} }

type tableState struct {
	StateBase
	props TableProps

	sort          map[string]*tableSortEntry
	sortSeq       int
	filters       map[string][]string
	page          int
	pageSizeVal   int
	selected      map[string]bool
	selectedOrder []string
	expanded      map[string]bool
	edits         map[string]map[string]any
	selInit       bool
	expandInit    bool

	openFilter    string
	filterClose   func()
	headerScrollX float64
	sortable      behavior.Sortable

	model   tableModel
	wake    func()
	ctrl    TableController
	mounted bool

	bodyVP   *rendering.RenderViewport
	headerVP *rendering.RenderViewport
	window   *ScrollWindow
}

func (s *tableState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(tableWidget); ok {
		s.props = w.props
	}
}

func (s *tableState) Build(ctx BuildContext) Widget {
	s.wake = func() { s.SetState(func() {}) }
	if !s.mounted {
		s.page = 1
		s.sortable.Cancel()
		s.mounted = true
	}
	s.ctrl.state = s
	if s.props.Controller != nil {
		s.props.Controller.state = s
	}
	r := ResolveTable(ctx.Theme(), s.props)
	s.buildModel(ctx.ScopeCtx(), r)
	return s.buildTable(ctx, r)
}

func (s *tableState) requestWake() {
	if s.wake != nil {
		s.wake()
	}
}

func (s *tableState) Dispose() {
	s.wake = nil
	s.mounted = false
	s.bodyVP, s.headerVP = nil, nil
}
