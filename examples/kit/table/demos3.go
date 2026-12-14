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

	"github.com/energye/gpui/ui/kit"
)

// demos3.go — 固定列/固定头/虚拟/分组/合并/拖拽/编辑/嵌套/动态（20 卡）。

var (
	tbOrderRows   = tbUserRows()
	tbDragRows    = tbUserRows()
	tbDragCols    = tbBaseColumns()
	tbEditCellIdx = map[string]string{}
	tbEditRowKey  = ""
	tbDynamic     = &struct{ bordered, showHeader, pagination bool }{}
	tbResponsiveBp = "lg"
)

func tbWideColumns() []kit.TableColumn {
	return []kit.TableColumn{
		{Key: "name", Title: "Name", DataIndex: "name", Width: 150, Fixed: "left"},
		{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center"},
		{Key: "address", Title: "Address", DataIndex: "address", Width: 260},
		{Key: "email", Title: "Email", DataIndex: "email", Width: 220},
		{Key: "phone", Title: "Phone", DataIndex: "phone", Width: 140},
		{Key: "op", Title: "Action", Width: 120, Fixed: "right",
			Render: func(_ any, row map[string]any, _ int) kit.Widget {
				return kit.Button(kit.ButtonProps{Title: "View", Variant: kit.ButtonVariantLink, Size: kit.ButtonSizeSmall,
					OnTap: func() {}})
			}},
	}
}

func tbWideRows(n int) []map[string]any {
	rows := tbManyRows(n)
	for _, r := range rows {
		k := fmt.Sprint(r["key"])
		r["email"] = "user" + k + "@example.com"
		r["phone"] = "138-0000-" + k
	}
	return rows
}

func tbDemosFixed() []tbDemoDef {
	return []tbDemoDef{
		{ID: "fixed-header", Title: "固定表头", Note: "官方 fixed-header：scroll.y=160 表体滚动。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-fixed-header"
			p.Controller = tbController("fixed-header")
			p.Width = 700
			p.Scroll.Y = 160
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 200},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 100, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Width: 400},
			}
			p.Rows = tbManyRows(15)
			return tbTracked("fixed-header", kit.Table(p))
		}},
		{ID: "fixed-columns", Title: "固定列", Note: "官方 fixed-columns：左冻结 Name + 右冻结 Action + 横向滚动。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-fixed-columns"
			p.Controller = tbController("fixed-columns")
			p.Width = 700
			p.Scroll.X = 1000
			p.Columns = tbWideColumns()
			p.Rows = tbWideRows(6)
			return tbTracked("fixed-columns", kit.Table(p))
		}},
		{ID: "fixed-columns-header", Title: "固定头和列", Note: "官方 fixed-columns-header：固定头 + 冻结列同时。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-fixed-columns-header"
			p.Controller = tbController("fixed-columns-header")
			p.Width = 700
			p.Scroll.X = 1000
			p.Scroll.Y = 160
			p.Columns = tbWideColumns()
			p.Rows = tbWideRows(12)
			return tbTracked("fixed-columns-header", kit.Table(p))
		}},
		{ID: "fixed-gapped-columns", Title: "堆叠固定列", Note: "官方 fixed-gapped-columns：左右冻结列叠加。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-fixed-gapped-columns"
			p.Controller = tbController("fixed-gapped-columns")
			p.Width = 700
			p.Scroll.X = 1100
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 140, Fixed: "left"},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 100, Fixed: "left", Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Width: 300},
				{Key: "email", Title: "Email", DataIndex: "email", Width: 240},
				{Key: "phone", Title: "Phone", DataIndex: "phone", Width: 160},
				{Key: "op1", Title: "A", Width: 80, Fixed: "right", Render: func(any, map[string]any, int) kit.Widget {
					return kit.Button(kit.ButtonProps{Title: "A", Variant: kit.ButtonVariantLink, Size: kit.ButtonSizeSmall})
				}},
				{Key: "op2", Title: "B", Width: 80, Fixed: "right", Render: func(any, map[string]any, int) kit.Widget {
					return kit.Button(kit.ButtonProps{Title: "B", Variant: kit.ButtonVariantLink, Size: kit.ButtonSizeSmall})
				}},
			}
			p.Rows = tbWideRows(8)
			return tbTracked("fixed-gapped-columns", kit.Table(p))
		}},
		{ID: "sticky", Title: "随页面滚动的固定表头", Note: "官方 sticky：页面滚动时表头钉在可视顶。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-sticky"
			p.Controller = tbController("sticky")
			p.Width = 700
			p.Sticky = true
			p.Scroll.X = 1000
			p.Columns = tbWideColumns()
			p.Rows = tbWideRows(18)
			return tbTracked("sticky", kit.Table(p))
		}},
		{ID: "virtual-list", Title: "虚拟列表", Note: "官方 virtual-list：500 行虚拟滚动。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-virtual-list"
			p.Controller = tbController("virtual-list")
			p.Width = 700
			p.Scroll.X = 900
			p.Scroll.Y = 300
			p.Scroll.Virtual = true
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 220},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 100, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Width: 380},
				{Key: "email", Title: "Email", DataIndex: "email", Width: 200},
			}
			p.Rows = tbWideRows(500)
			return tbTracked("virtual-list", kit.Table(p))
		}},
		{ID: "grouping-columns", Title: "表头分组", Note: "官方 grouping-columns：两级分组表头。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-grouping-columns"
			p.Controller = tbController("grouping-columns")
			p.Width = 600
			p.Bordered = true
			p.Columns = []kit.TableColumn{
				{Key: "g1", Title: "Personal", Children: []kit.TableColumn{
					{Key: "name", Title: "Name", DataIndex: "name", Width: 180},
					{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center"},
				}},
				{Key: "g2", Title: "Location", Children: []kit.TableColumn{
					{Key: "address", Title: "Address", DataIndex: "address"},
				}},
			}
			p.Rows = tbUserRows()
			return tbTracked("grouping-columns", kit.Table(p))
		}},
		{ID: "colspan-rowspan", Title: "表格行/列合并", Note: "官方 colspan-rowspan：colSpan/rowSpan 合并。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-colspan-rowspan"
			p.Controller = tbController("colspan-rowspan")
			p.Width = 600
			p.Bordered = true
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 180,
					ColSpan: func(_ map[string]any, idx int) int {
						if idx == 0 {
							return 2
						}
						return 1
					}},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center",
					RowSpan: func(_ map[string]any, idx int) int {
						if idx == 0 {
							return 2
						}
						return 1
					}},
				{Key: "address", Title: "Address", DataIndex: "address"},
			}
			p.Rows = []map[string]any{
				{"key": "1", "name": "John Brown", "age": 32.0, "address": "New York"},
				{"key": "2", "name": "Jim Green", "age": 42.0, "address": "London"},
				{"key": "3", "name": "Joe Black", "age": 22.0, "address": "Sydney"},
			}
			return tbTracked("colspan-rowspan", kit.Table(p))
		}},
		{ID: "hidden-columns", Title: "隐藏列", Note: "官方 hidden-columns：hidden 列不渲染。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-hidden-columns"
			p.Controller = tbController("hidden-columns")
			p.Width = 600
			cols := tbBaseColumns()
			cols[2].Hidden = true
			p.Columns = cols
			p.Rows = tbUserRows()
			return tbTracked("hidden-columns", kit.Table(p))
		}},
		{ID: "order-column", Title: "排序控制列", Note: "官方 order-column：操作列上下移动行。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-order-column"
			p.Controller = tbController("order-column")
			p.Width = 700
			cols := tbBaseColumns()
			cols = append(cols, kit.TableColumn{Key: "order", Title: "Order", Width: 120,
				Render: func(_ any, row map[string]any, idx int) kit.Widget {
					key := fmt.Sprint(row["key"])
					up := kit.Button(kit.ButtonProps{Title: "Up", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantLink,
						OnTap: func() {
							for i, r := range tbOrderRows {
								if fmt.Sprint(r["key"]) == key && i > 0 {
									tbOrderRows[i], tbOrderRows[i-1] = tbOrderRows[i-1], tbOrderRows[i]
									break
								}
							}
							refresh()
						}})
					down := kit.Button(kit.ButtonProps{Title: "Down", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantLink,
						OnTap: func() {
							for i, r := range tbOrderRows {
								if fmt.Sprint(r["key"]) == key && i+1 < len(tbOrderRows) {
									tbOrderRows[i], tbOrderRows[i+1] = tbOrderRows[i+1], tbOrderRows[i]
									break
								}
							}
							refresh()
						}})
					return kit.RowSpacing(2, up, down)
				}})
			p.Columns = cols
			p.Rows = tbOrderRows
			tbExtraFacts["edit-cell.editing"] = func() any { return len(tbEditCellIdx) > 0 }
			tbExtraFacts["order-column.first"] = func() any { return fmt.Sprint(tbOrderRows[0]["key"]) }
			return tbTracked("order-column", kit.Table(p))
		}},
		{ID: "drag-sorting", Title: "拖拽排序", Note: "官方 drag-sorting：手柄拖拽重排行。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-drag-sorting"
			p.Controller = tbController("drag-sorting")
			p.Width = 700
			p.DragSorting = true
			p.Columns = tbBaseColumns()
			p.Rows = tbDragRows
			p.OnRowDrag = func(from, to int) {
				if from < 0 || to < 0 || from >= len(tbDragRows) || to >= len(tbDragRows) || from == to {
					return
				}
				moved := tbDragRows[from]
				tbDragRows = append(tbDragRows[:from], tbDragRows[from+1:]...)
				out := append([]map[string]any{}, tbDragRows[:to]...)
				out = append(out, moved)
				tbDragRows = append(out, tbDragRows[to:]...)
				refresh()
			}
			tbExtraFacts["drag-sorting.first"] = func() any { return fmt.Sprint(tbDragRows[0]["key"]) }
			return tbTracked("drag-sorting", kit.Table(p))
		}},
		{ID: "drag-sorting-handler", Title: "拖拽手柄列", Note: "官方 drag-sorting-handler：显式手柄列重排。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-drag-sorting-handler"
			p.Controller = tbController("drag-sorting-handler")
			p.Width = 700
			p.DragSorting = true
			p.Columns = tbBaseColumns()
			p.Rows = tbDragRows
			p.OnRowDrag = func(from, to int) {
				if from < 0 || to < 0 || from >= len(tbDragRows) || to >= len(tbDragRows) || from == to {
					return
				}
				moved := tbDragRows[from]
				tbDragRows = append(tbDragRows[:from], tbDragRows[from+1:]...)
				out := append([]map[string]any{}, tbDragRows[:to]...)
				out = append(out, moved)
				tbDragRows = append(out, tbDragRows[to:]...)
				refresh()
			}
			return tbTracked("drag-sorting-handler", kit.Table(p))
		}},
		{ID: "drag-column-sorting", Title: "列拖拽排序", Note: "官方 drag-column-sorting：拖动表头重排列。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-drag-column-sorting"
			p.Controller = tbController("drag-column-sorting")
			p.Width = 600
			p.Columns = tbDragCols
			p.Rows = tbUserRows()
			tbExtraFacts["drag-column-sorting.first"] = func() any { return tbDragCols[0].Key }
			p.OnColumnDrag = func(from, to int) {
				n := len(tbDragCols)
				if from < 0 || to < 0 || from >= n || to >= n {
					return
				}
				// 只重排数据列（跳过选择/展开列由 Table 内部处理，这里 from/to 为叶子序）。
				cols := append([]kit.TableColumn{}, tbDragCols...)
				moved := cols[from]
				cols = append(cols[:from], cols[from+1:]...)
				out := append([]kit.TableColumn{}, cols[:to]...)
				out = append(out, moved)
				tbDragCols = append(out, cols[to:]...)
				refresh()
			}
			return tbTracked("drag-column-sorting", kit.Table(p))
		}},
		{ID: "edit-cell", Title: "可编辑单元格", Note: "官方 edit-cell：点单元格进入编辑（Input 复用）。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-edit-cell"
			p.Controller = tbController("edit-cell")
			p.Width = 600
			cols := tbBaseColumns()
			editCell := func(field string) func(any, map[string]any, int) kit.Widget {
				return func(v any, row map[string]any, idx int) kit.Widget {
					key := fmt.Sprint(row["key"]) + ":" + field
					if tbEditCellIdx[key] != "" {
						val := tbEditCellIdx[key]
						return kit.Input(kit.InputProps{Value: val, ValueSet: true, Width: 140,
							OnChange: func(s string) { tbEditCellIdx[key] = s },
							OnBlur: func() { row[field] = tbEditCellIdx[key]; tbEditCellIdx[key] = ""; refresh() }})
					}
					return kit.RowSpacing(4, kit.Text(fmt.Sprint(v), kit.TextSize(14)),
						kit.TrackedRect("tb-edit-cell#edit-"+fmt.Sprint(row["key"]), kit.Button(kit.ButtonProps{Title: "Edit", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantLink,
							OnTap: func() {
								tbEditCellIdx[key] = fmt.Sprint(v)
								refresh()
							}})))
				}
			}
			cols[0].Render = editCell("name")
			cols[2].Render = editCell("address")
			p.Columns = cols
			p.Rows = tbUserRows()
			return tbTracked("edit-cell", kit.Table(p))
		}},
		{ID: "edit-row", Title: "可编辑行", Note: "官方 edit-row：整行编辑态 + Save/Cancel。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-edit-row"
			p.Controller = tbController("edit-row")
			p.Width = 700
			cols := tbBaseColumns()
			cols = append(cols, kit.TableColumn{Key: "op", Title: "Operation", Width: 160,
				Render: func(_ any, row map[string]any, _ int) kit.Widget {
					key := fmt.Sprint(row["key"])
					if tbEditRowKey == key {
						return kit.RowSpacing(6,
							kit.Button(kit.ButtonProps{Title: "Save", Size: kit.ButtonSizeSmall, Color: kit.ButtonColorPrimary, Variant: kit.ButtonVariantSolid,
								OnTap: func() { tbEditRowKey = ""; refresh() }}),
							kit.Button(kit.ButtonProps{Title: "Cancel", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
								OnTap: func() { tbEditRowKey = ""; refresh() }}))
					}
					return kit.TrackedRect("tb-edit-row#edit-"+key, kit.Button(kit.ButtonProps{Title: "Edit", Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantLink,
						OnTap: func() { tbEditRowKey = key; refresh() }}))
				}})
			for ci := 0; ci < 3; ci++ {
				field := []string{"name", "age", "address"}[ci]
				cols[ci].Render = func(field string) func(any, map[string]any, int) kit.Widget {
					return func(v any, row map[string]any, _ int) kit.Widget {
						if tbEditRowKey == fmt.Sprint(row["key"]) {
							return kit.Input(kit.InputProps{Value: fmt.Sprint(v), ValueSet: true, Width: 160,
								OnChange: func(s string) { row[field] = s }})
						}
						return kit.Text(fmt.Sprint(v), kit.TextSize(14))
					}
				}(field)
			}
			p.Columns = cols
			p.Rows = tbUserRows()
			tbExtraFacts["edit-row.editing"] = func() any { return tbEditRowKey }
			return tbTracked("edit-row", kit.Table(p))
		}},
		{ID: "nested-table", Title: "嵌套子表格", Note: "官方 nested-table：展开行内嵌子表。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-nested-table"
			p.Controller = tbController("nested-table")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			p.Expandable = &kit.TableExpandable{
				ExpandedExtraHeight: 150,
				ExpandedRowRender: func(row map[string]any, _ int) kit.Widget {
					inner := kit.DefaultTableProps()
					inner.Width = 520
					inner.Columns = []kit.TableColumn{
						{Key: "item", Title: "Item", DataIndex: "item", Width: 120},
						{Key: "qty", Title: "Qty", DataIndex: "qty", Width: 80, Align: "center"},
						{Key: "memo", Title: "Memo", DataIndex: "memo"},
					}
					inner.Rows = []map[string]any{
						{"key": "i1", "item": "Notebook", "qty": 2.0, "memo": "for " + fmt.Sprint(row["name"])},
						{"key": "i2", "item": "Pen", "qty": 5.0, "memo": "black"},
					}
					return kit.Table(inner)
				},
			}
			return tbTracked("nested-table", kit.Table(p))
		}},
		{ID: "custom-filter-panel", Title: "自定义筛选菜单", Note: "官方 custom-filter-panel：自定义面板控件。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-custom-filter-panel"
			p.Controller = tbController("custom-filter-panel")
			p.Width = 600
			cols := tbBaseColumns()
			cols[2].Filters = []kit.TableFilter{
				{Text: "New York", Value: "New York No. 1 Lake Park"},
				{Text: "London", Value: "London No. 1 Lake Park"},
				{Text: "Sydney", Value: "Sydney No. 1 Lake Park"},
			}
			cols[2].FilterDropdown = func(st kit.TableFilterState) kit.Widget {
				return tbQuickFilter{st: st}
			}
			cols[2].FilterDropdownProps = &kit.TableFilterDropdownProps{
				Placement: "bottomRight",
				DropdownRender: func(menu kit.Widget) kit.Widget {
					return kit.Padding(kit.EdgeInsetsAll(4), menu)
				},
			}
			p.Columns = cols
			p.Rows = tbUserRows()
			return tbTracked("custom-filter-panel", kit.Table(p))
		}},
		{ID: "ellipsis-custom-tooltip", Title: "自定义单元格省略提示", Note: "官方 ellipsis-custom-tooltip：省略 + Tooltip 浮层。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-ellipsis-custom-tooltip"
			p.Controller = tbController("ellipsis-custom-tooltip")
			p.Width = 600
			long := "This is a very long address line used for custom tooltip demonstration in the table cell"
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 160},
				{Key: "address", Title: "Address", DataIndex: "address", Width: 220,
					Render: func(v any, _ map[string]any, _ int) kit.Widget {
						tt := kit.DefaultTooltipProps()
						tt.Title = long
						tt.Child = kit.Text(fmt.Sprint(v), kit.TextSize(14), kit.TextMaxWidth(180), kit.TextEllipsis())
						return kit.Tooltip(tt)
					}},
			}
			p.Rows = []map[string]any{{"key": "1", "name": "John", "address": long}}
			return tbTracked("ellipsis-custom-tooltip", kit.Table(p))
		}},
		{ID: "dynamic-settings", Title: "动态控制表格属性", Note: "官方 dynamic-settings：按钮切换边框/表头/分页。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-dynamic-settings"
			p.Controller = tbController("dynamic-settings")
			p.Width = 600
			p.Bordered = tbDynamic.bordered
			showHeader := tbDynamic.showHeader
			p.ShowHeader = &showHeader
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			tbExtraFacts["dynamic-settings.bordered"] = func() any { return tbDynamic.bordered }
			if tbDynamic.pagination {
				p.Pagination = &kit.TablePagination{Enabled: true, PageSize: 2}
			}
			toggle := func(cur *bool, label string) kit.Widget {
				return kit.Button(kit.ButtonProps{Title: label, Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
					OnTap: func() { *cur = !*cur; refresh() }})
			}
			return kit.ColumnSpacing(8,
				kit.RowSpacing(8, toggle(&tbDynamic.bordered, "Bordered"), toggle(&tbDynamic.showHeader, "Header"), toggle(&tbDynamic.pagination, "Pagination")),
				tbTracked("dynamic-settings", kit.Table(p)))
		}},
		{ID: "responsive", Title: "响应式", Note: "官方 responsive：断点列（md/lg 切换）。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-responsive"
			p.Controller = tbController("responsive")
			p.Width = 600
			p.Breakpoint = tbResponsiveBp
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 180, Responsive: []string{"md", "lg"}},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Responsive: []string{"lg"}},
			}
			p.Rows = tbUserRows()
			tbExtraFacts["responsive.bp"] = func() any { return tbResponsiveBp }
			setBp := func(bp string) kit.Widget {
				return kit.TrackedRect("tb-responsive#bp-"+bp, kit.Button(kit.ButtonProps{Title: bp, Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantOutlined,
					OnTap: func() { tbResponsiveBp = bp; refresh() }}))
			}
			return kit.ColumnSpacing(8, kit.RowSpacing(8, setBp("md"), setBp("lg")), tbTracked("responsive", kit.Table(p)))
		}},
	}
}

// tbQuickFilter renders a custom quick filter panel（示例层面板组合）。
type tbQuickFilter struct{ st kit.TableFilterState }

func (w tbQuickFilter) CreateState() kit.State { return &tbQuickFilterState{st: w.st} }

type tbQuickFilterState struct {
	kit.StateBase
	st     kit.TableFilterState
	values map[string]bool
}

func (s *tbQuickFilterState) Build(ctx kit.BuildContext) kit.Widget {
	if s.values == nil {
		s.values = map[string]bool{}
	}
	var rows []kit.Widget
	for _, f := range s.st.Column.Filters {
		val := f.Value
		rows = append(rows, kit.Button(kit.ButtonProps{Title: f.Text, Size: kit.ButtonSizeSmall, Variant: kit.ButtonVariantLink,
			OnTap: func() {
				s.st.SetValues([]string{val})
				s.st.Confirm()
			}}))
	}
	return kit.ColumnSpacing(4, rows...)
}

func tbDemosHooks() []tbDemoDef {
	return []tbDemoDef{
		{ID: "auto", Title: "auto 布局", Note: "tableLayout=auto：列宽按内容测量（表头+行文本），非均分。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-auto"
			p.Controller = tbController("auto")
			p.Width = 600
			p.TableLayout = "auto"
			p.Columns = []kit.TableColumn{
				{Key: "a", DataIndex: "a", Title: "A"},
				{Key: "b", DataIndex: "b", Title: "B"},
			}
			p.Rows = []map[string]any{
				{"a": "short", "b": "a-much-longer-value"},
				{"a": "x", "b": "y"},
			}
			return tbTracked("auto", kit.Table(p))
		}},
		{ID: "hooks", Title: "单元格钩子", Note: "onCell colSpan 合并两列 + onHeaderCell 表头对齐。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-hooks"
			p.Controller = tbController("hooks")
			p.Width = 600
			p.Columns = []kit.TableColumn{
				{Key: "a", DataIndex: "a", Title: "A",
					OnCell: func(row map[string]any, _ int) kit.TableCellMods {
						return kit.TableCellMods{ColSpan: 2}
					},
					OnHeaderCell: func() kit.TableCellMods { return kit.TableCellMods{Align: "right"} }},
				{Key: "b", DataIndex: "b", Title: "B"},
			}
			p.Rows = []map[string]any{{"a": "合并", "b": "被覆盖"}}
			return tbTracked("hooks", kit.Table(p))
		}},
		{ID: "selexp", Title: "选择/展开细节", Note: "hideSelectAll 隐藏全选 + expandable indentSize/columnTitle。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-selexp"
			p.Controller = tbController("selexp")
			p.Width = 600
			p.RowSelection = &kit.TableRowSelection{HideSelectAll: true, ColumnTitle: "选"}
			p.Expandable = &kit.TableExpandable{
				ChildrenColumnName: "children", IndentSize: 32, ColumnTitle: "展",
				ExpandedRowRender: func(row map[string]any, _ int) kit.Widget {
					return kit.Text("展开内容")
				},
			}
			p.Columns = []kit.TableColumn{{Key: "name", DataIndex: "name", Title: "Name"}}
			p.Rows = []map[string]any{{"name": "Row1"}}
			return tbTracked("selexp", kit.Table(p))
		}},
	}
}
