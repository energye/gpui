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

// 实现模式：INSTANCE（State 持 *ListInstance，Build 返回 renderObjectWidget{ro: inst.Outer()}）。

import "strconv"

// list_state.go — List。

// List builds one antd List.
func List(props ListProps) Widget { return listWidget{props: props} }

type listWidget struct{ props ListProps }

func (w listWidget) CreateState() State { return &listState{props: w.props} }

type listState struct {
	StateBase
	props    ListProps
	inst     *ListInstance
	page     int
	pageSize int
}

func (s *listState) DidUpdateWidget(old, next Widget) {
	if w, ok := next.(listWidget); ok {
		s.props = w.props
	}
}

func (s *listState) Build(ctx BuildContext) Widget {
	p := s.props
	if p.Controller != nil {
		p.Controller.state = s
	}
	total := len(p.Items)
	origin := 0
	if p.Pagination != nil {
		ps := p.Pagination.PageSize
		if ps <= 0 {
			ps = 10
		}
		if s.pageSize == 0 {
			s.pageSize = ps
		}
		if s.page <= 0 {
			s.page = p.Pagination.Current
			if s.page <= 0 {
				s.page = 1
			}
		}
		pageCount := (total + s.pageSize - 1) / s.pageSize
		if pageCount < 1 {
			pageCount = 1
		}
		if s.page > pageCount {
			s.page = pageCount
		}
		origin = (s.page - 1) * s.pageSize
		end := origin + s.pageSize
		if end > total {
			end = total
		}
		if origin > total {
			origin = total
		}
		p.Items = append([]ListItem{}, p.Items[origin:end]...)
	}
	if s.inst == nil {
		s.inst = BuildList(ctx.ScopeCtx(), p)
	} else {
		s.inst.updateProps(p)
	}
	listW := Widget(renderObjectWidget{ro: s.inst.Outer()})
	if p.RenderItem != nil {
		overlays := []Widget{listW}
		for i, it := range p.Items {
			x, y, w, h := s.inst.ItemRect(i)
			itemWidget := p.RenderItem(it, origin+i)
			if p.TrackID != "" {
				key := strconv.Itoa(origin + i)
				if p.RowKey != nil {
					if rk := p.RowKey(it, origin+i); rk != "" {
						key = rk
					}
				}
				itemWidget = TrackedRect(p.TrackID+"#item"+key, itemWidget)
			}
			overlays = append(overlays, Positioned(x, y, SizedBox(w, h, itemWidget)))
		}
		listW = Stack(overlays...)
	}
	if p.Pagination == nil {
		return listW
	}
	page := s.page
	pageSize := s.pageSize
	pp := DefaultPaginationProps()
	pp.Total = total
	pp.Current, pp.CurrentSet = page, true
	pp.PageSize, pp.PageSizeSet = pageSize, true
	pp.ShowTotal = p.Pagination.ShowTotal
	pp.ShowSizeChanger = p.Pagination.ShowSizeChanger
	pp.Align = p.Pagination.Align
	if pp.Align == "" {
		pp.Align = "start"
	}
	pp.OnChange = func(nextPage, nextSize int) {
		s.page, s.pageSize = nextPage, nextSize
		if p.Pagination.OnChange != nil {
			p.Pagination.OnChange(nextPage, nextSize)
		}
		s.SetState(func() {})
	}
	pager := Widget(Pagination(pp))
	if p.Pagination.Position == "top" {
		return ColumnSpacing(8, pager, listW)
	}
	return ColumnSpacing(8, listW, pager)
}

// Page / PageSize / Total / ScrollOffset expose live list state.
func (c *ListController) Page() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.page
}
func (c *ListController) PageSize() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.pageSize
}
func (c *ListController) Total() int {
	if c == nil || c.state == nil {
		return 0
	}
	return len(c.state.props.Items)
}
func (c *ListController) ScrollOffset() float64 {
	if c == nil || c.state == nil || c.state.inst == nil {
		return 0
	}
	return c.state.inst.ScrollOffset()
}

func (s *listState) Dispose() { s.inst = nil }
