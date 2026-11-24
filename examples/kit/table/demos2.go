//----------------------------------------
//
// Copyright © yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/energye/gpui/ui/kit"
)

// demos2.go — 选择/筛选/排序/展开/树数据（11 卡）。

var tbOpsRows = tbUserRows()
var tbOpsDeleted = 0.0

func tbDemosSelect() []tbDemoDef {
	return []tbDemoDef{
		{ID: "row-selection", Title: "可选择", Note: "官方 row-selection：行勾选 + 全选/半选。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-row-selection"
			p.Controller = tbController("row-selection")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			p.RowSelection = &kit.TableRowSelection{Type: "checkbox"}
			return tbTracked("row-selection", kit.Table(p))
		}},
		{ID: "row-selection-and-operation", Title: "选择和操作", Note: "官方 row-selection-and-operation：勾选 + 行操作。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-row-selection-and-operation"
			p.Controller = tbController("row-selection-and-operation")
			p.Width = 700
			cols := tbBaseColumns()
			cols = append(cols, kit.TableColumn{Key: "op", Title: "Operation", Width: 120,
				Render: func(_ any, row map[string]any, _ int) kit.Widget {
					key := fmt.Sprint(row["key"])
					return kit.Button(kit.ButtonProps{Title: "Delete", Color: kit.ButtonColorDanger, Variant: kit.ButtonVariantLink, Size: kit.ButtonSizeSmall,
						OnTap: func() {
							tbOpsDeleted++
							out := tbOpsRows[:0]
							for _, r := range tbOpsRows {
								if fmt.Sprint(r["key"]) != key {
									out = append(out, r)
								}
							}
							tbOpsRows = out
							refresh()
						}})
				}})
			p.Columns = cols
			p.Rows = tbOpsRows
			p.RowSelection = &kit.TableRowSelection{Type: "checkbox"}
			tbExtraFacts["row-selection-and-operation.deleted"] = func() any { return tbOpsDeleted }
			return tbTracked("row-selection-and-operation", kit.Table(p))
		}},
		{ID: "row-selection-custom", Title: "自定义选择项", Note: "官方 row-selection-custom：自定义勾选面 + 禁用行。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-row-selection-custom"
			p.Controller = tbController("row-selection-custom")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			p.RowSelection = &kit.TableRowSelection{
				Type: "checkbox",
				GetCheckboxProps: func(row map[string]any) kit.TableCheckboxProps {
					if fmt.Sprint(row["key"]) == "2" {
						return kit.TableCheckboxProps{Disabled: true}
					}
					return kit.TableCheckboxProps{}
				},
				RenderCell: func(checked bool, row map[string]any, _ int) kit.Widget {
					mark := ""
					if checked {
						mark = "Checked"
					}
					return kit.Text(mark, kit.TextSize(12))
				},
			}
			return tbTracked("row-selection-custom", kit.Table(p))
		}},
		{ID: "filter-in-tree", Title: "树型筛选菜单", Note: "官方 filter-in-tree：树形筛选面板。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-filter-in-tree"
			p.Controller = tbController("filter-in-tree")
			p.Width = 600
			cols := tbBaseColumns()
			cols[2].Filters = []kit.TableFilter{ // address
				{Text: "New York", Value: "New York No. 1 Lake Park"},
				{Text: "London", Value: "London No. 1 Lake Park"},
				{Text: "Sydney", Value: "Sydney No. 1 Lake Park"},
			}
			cols[2].FilterDropdown = func(st kit.TableFilterState) kit.Widget {
				return tbTreeFilter{st: st}
			}
			p.Columns = cols
			p.Rows = tbUserRows()
			return tbTracked("filter-in-tree", kit.Table(p))
		}},
		{ID: "filter-search", Title: "自定义筛选的搜索", Note: "官方 filter-search：筛选面板带搜索框。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-filter-search"
			p.Controller = tbController("filter-search")
			p.Width = 600
			cols := tbBaseColumns()
			cols[0].Filters = []kit.TableFilter{{Text: "John Brown", Value: "John Brown"}, {Text: "Jim Green", Value: "Jim Green"}, {Text: "Joe Black", Value: "Joe Black"}}
			cols[0].FilterDropdown = func(st kit.TableFilterState) kit.Widget {
				return tbSearchFilter{st: st}
			}
			p.Columns = cols
			p.Rows = tbUserRows()
			return tbTracked("filter-search", kit.Table(p))
		}},
		{ID: "reset-filter", Title: "重置筛选", Note: "官方 reset-filter：外部按钮清空筛选。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			c := tbController("reset-filter")
			p := kit.DefaultTableProps()
			p.TrackID = "tb-reset-filter"
			p.Controller = c
			p.Width = 600
			cols := tbBaseColumns()
			cols[1].Filters = []kit.TableFilter{{Text: "32", Value: "32"}, {Text: "42", Value: "42"}}
			cols[1].OnFilter = func(v any, row map[string]any) bool {
				return fmt.Sprint(row["age"]) == fmt.Sprint(v)
			}
			p.Columns = cols
			p.Rows = tbUserRows()
			reset := kit.TrackedRect("tb-reset-filter#reset", kit.Button(kit.ButtonProps{Title: "Reset filters", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
				OnTap: func() { c.SetFilter("age", nil) }}))
			apply := kit.TrackedRect("tb-reset-filter#apply42", kit.Button(kit.ButtonProps{Title: "Filter age=42", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
				OnTap: func() { c.SetFilter("age", []string{"42"}) }}))
			return kit.ColumnSpacing(8, tbTracked("reset-filter", kit.Table(p)), kit.RowMin(reset, apply))
		}},
		{ID: "multiple-sorter", Title: "多列排序", Note: "官方 multiple-sorter：多列优先级排序。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-multiple-sorter"
			p.Controller = tbController("multiple-sorter")
			p.Width = 600
			cols := tbBaseColumns()
			cols[0].Sorter = func(a, b map[string]any) int {
				as, bs := fmt.Sprint(a["name"]), fmt.Sprint(b["name"])
				if as < bs {
					return -1
				}
				if as > bs {
					return 1
				}
				return 0
			}
			cols[1].Sorter = func(a, b map[string]any) int {
				an, _ := a["age"].(float64)
				bn, _ := b["age"].(float64)
				if an < bn {
					return -1
				}
				if an > bn {
					return 1
				}
				return 0
			}
			p.Columns = cols
			p.Rows = tbUserRows()
			return tbTracked("multiple-sorter", kit.Table(p))
		}},
		{ID: "expand", Title: "可展开", Note: "官方 expand：展开行内容。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-expand"
			p.Controller = tbController("expand")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			p.Expandable = &kit.TableExpandable{
				ExpandedExtraHeight: 56,
				ExpandedRowRender: func(row map[string]any, _ int) kit.Widget {
					return kit.Text(fmt.Sprintf("Extra row content for %v", row["name"]), kit.TextSize(13))
				},
			}
			return tbTracked("expand", kit.Table(p))
		}},
		{ID: "expand-sticky", Title: "可展开（吸顶表头）", Note: "官方 expand-sticky：展开行 + scroll.y 固定表头。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-expand-sticky"
			p.Controller = tbController("expand-sticky")
			p.Width = 600
			p.Scroll.Y = 180
			p.Columns = tbBaseColumns()
			p.Rows = tbManyRows(10)
			p.Expandable = &kit.TableExpandable{
				ExpandedExtraHeight: 56,
				ExpandedRowRender: func(row map[string]any, _ int) kit.Widget {
					return kit.Text(fmt.Sprintf("Expanded %v", row["name"]), kit.TextSize(13))
				},
			}
			return tbTracked("expand-sticky", kit.Table(p))
		}},
		{ID: "tree-data", Title: "树形数据展示", Note: "官方 tree-data：children 树 + 展开切换。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-tree-data"
			p.Controller = tbController("tree-data")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbTreeRows()
			return tbTracked("tree-data", kit.Table(p))
		}},
		{ID: "tree-table-preserveSelectedRowKeys", Title: "树形选择保留", Note: "官方 preserveSelectedRowKeys：跨展开保留选中。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.Controller = tbController("tree-table-preserveSelectedRowKeys")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbTreeRows()
			p.RowSelection = &kit.TableRowSelection{Type: "checkbox", PreserveSelectedRowKeys: true}
			return tbTracked("tree-table-preserveSelectedRowKeys", kit.Table(p))
		}},
		{ID: "ajax", Title: "远程加载数据", Note: "官方 ajax：加载态 + 按钮模拟拉取。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-ajax"
			p.Controller = tbController("ajax")
			p.Width = 600
			p.Columns = tbBaseColumns()
			state := tbAjaxState
			p.Rows = state.rows
			p.Loading = state.loading
			btn := kit.Button(kit.ButtonProps{Title: "Reload", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
				OnTap: func() {
					state.loading = true
					refresh()
					go func() {
						time.Sleep(300 * time.Millisecond)
						state.loading = false
						state.rows = tbUserRows()
						refresh()
					}()
				}})
			return kit.TrackedRect("tb-ajax", kit.ColumnSpacing(8, kit.RowMin(btn), kit.Table(p)))
		}},
	}
}

// tbAjaxState is demo-local async state（模拟远程拉取）。
var tbAjaxState = &struct {
	loading bool
	rows    []map[string]any
}{loading: true}

// tbTreeFilter renders a nested-tree filter panel（示例层面板组合）。
type tbTreeFilter struct{ st kit.TableFilterState }

func (w tbTreeFilter) CreateState() kit.State { return &tbTreeFilterState{st: w.st} }

type tbTreeFilterState struct {
	kit.StateBase
	st     kit.TableFilterState
	values map[string]bool
}

func (s *tbTreeFilterState) Build(ctx kit.BuildContext) kit.Widget {
	if s.values == nil {
		s.values = map[string]bool{}
		for _, v := range s.st.Values {
			s.values[v] = true
		}
	}
	mk := func(group string, kids []kit.TableFilter) []kit.Widget {
		out := []kit.Widget{kit.Text(group, kit.TextSize(12), kit.TextWeight(600))}
		for _, f := range kids {
			val := f.Value
			out = append(out, kit.Padding(kit.EdgeInsets{Left: 16}, kit.Checkbox(kit.CheckboxProps{
				Checked: s.values[val], CheckedSet: true, Label: f.Text,
				OnChange: func(v bool) {
					if v {
						s.values[val] = true
					} else {
						delete(s.values, val)
					}
					s.SetState(func() {})
				},
			})))
		}
		return out
	}
	kids := mk("Cities", s.st.Column.Filters)
	ok := kit.Button(kit.ButtonProps{Title: "OK", Size: kit.ButtonSizeSmall, Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantSolid,
		OnTap: func() {
			var vals []string
			for k := range s.values {
				vals = append(vals, k)
			}
			s.st.SetValues(vals)
			s.st.Confirm()
		}})
	return kit.ColumnSpacing(6, kids[0], kit.ColumnSpacing(2, kids[1:]...), kit.RowMin(ok))
}

// tbSearchFilter renders a searchable filter panel（示例层面板组合）。
type tbSearchFilter struct{ st kit.TableFilterState }

func (w tbSearchFilter) CreateState() kit.State { return &tbSearchFilterState{st: w.st} }

type tbSearchFilterState struct {
	kit.StateBase
	st     kit.TableFilterState
	query  string
	values map[string]bool
}

func (s *tbSearchFilterState) Build(ctx kit.BuildContext) kit.Widget {
	if s.values == nil {
		s.values = map[string]bool{}
		for _, v := range s.st.Values {
			s.values[v] = true
		}
	}
	search := kit.Input(kit.InputProps{Value: s.query, ValueSet: true, Placeholder: "Search name", Width: 200,
		OnChange: func(v string) { s.query = v; s.SetState(func() {}) }})
	var opts []kit.Widget
	for _, f := range s.st.Column.Filters {
		if s.query != "" && !containsFold(f.Text, s.query) {
			continue
		}
		val := f.Value
		opts = append(opts, kit.Checkbox(kit.CheckboxProps{Checked: s.values[val], CheckedSet: true, Label: f.Text,
			OnChange: func(v bool) {
				if v {
					s.values[val] = true
				} else {
					delete(s.values, val)
				}
				s.SetState(func() {})
			}}))
	}
	ok := kit.Button(kit.ButtonProps{Title: "OK", Size: kit.ButtonSizeSmall, Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantSolid,
		OnTap: func() {
			var vals []string
			for k := range s.values {
				vals = append(vals, k)
			}
			s.st.SetValues(vals)
			s.st.Confirm()
		}})
	return kit.ColumnSpacing(6, search, kit.ColumnSpacingMin(2, opts...), kit.RowMin(ok))
}

func containsFold(s, q string) bool {
	if q == "" {
		return true
	}
	ls, lq := []rune(s), []rune(q)
	if len(lq) > len(ls) {
		return false
	}
	for i := 0; i+len(lq) <= len(ls); i++ {
		ok := true
		for j := range lq {
			a, b := ls[i+j], lq[j]
			if a >= 'A' && a <= 'Z' {
				a += 'a' - 'A'
			}
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

var _ = strconv.Itoa
