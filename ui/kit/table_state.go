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

// 实现模式：STATE-COMPOSE（State Build 用 Widget 组合拼装）。

import (
	"fmt"
	"sort"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/behavior"
	"github.com/energye/gpui/ui/rendering"
)

// table_state.go — Table 组件 state（管道状态 + 控制器接线）。

// Table builds one antd Table（渲染见 table_render.go）.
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

	bodyVP    *rendering.RenderViewport
	headerVP  *rendering.RenderViewport
	window    *ScrollWindow
	res       TableResolved
	scrollSig string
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
	s.props.Columns = tableApplyColumnDefaults(s.props.Columns, s.props.ColumnDefaults)
	if s.props.Controller != nil {
		s.props.Controller.state = s
	}
	r := ResolveTable(ctx.Theme(), s.props)
	s.res = r
	s.buildModel(ctx.ScopeCtx(), r)
	sig := s.scrollChangeSignature()
	if s.props.ScrollToFirstRowOnChange && s.scrollSig != "" && sig != s.scrollSig && s.bodyVP != nil {
		s.bodyVP.SetScrollOffset(s.bodyVP.ScrollOffset().X, 0)
		s.requestWake()
	}
	s.scrollSig = sig
	return s.buildTable(ctx, r)
}

func (s *tableState) scrollChangeSignature() string {
	var b strings.Builder
	fmt.Fprintf(&b, "p=%d", s.currentPage())
	for _, v := range s.ctrl.ActiveSorters() {
		b.WriteString("|s:")
		b.WriteString(v)
	}
	f := s.ctrl.ActiveFilters()
	keys := make([]string, 0, len(f))
	for k := range f {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString("|f:")
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(strings.Join(f[k], ","))
	}
	return b.String()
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
