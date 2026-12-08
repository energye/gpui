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

// demos1.go — 基础/尺寸/边框/头脚/空态/自动高度/分页/汇总/省略（14 卡）。

func tbDemosBasic() []tbDemoDef {
	return []tbDemoDef{
		{ID: "basic", Title: "基本用法", Note: "官方 basic：三列两行数据 + 分页。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-basic"
			p.Controller = tbController("basic")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			p.Pagination = &kit.TablePagination{Enabled: true, PageSize: 10}
			return tbTracked("basic", kit.Table(p))
		}},
		{ID: "jsx", Title: "JSX 风格的 API", Note: "官方 jsx：列数组写法（桌面同构）。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-jsx"
			p.Controller = tbController("jsx")
			p.Width = 600
			cols := []kit.TableColumn{}
			cols = append(cols, tbNameCol(), tbAgeCol(), tbAddrCol())
			p.Columns = cols
			p.Rows = tbUserRows()
			p.Pagination = &kit.TablePagination{Enabled: true, PageSize: 10}
			return tbTracked("jsx", kit.Table(p))
		}},
		{ID: "bordered", Title: "带边框", Note: "官方 bordered：外框 + 单元格竖线。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-bordered"
			p.Controller = tbController("bordered")
			p.Width = 600
			p.Bordered = true
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			return tbTracked("bordered", kit.Table(p))
		}},
		{ID: "size", Title: "紧凑型", Note: "官方 size：middle 尺寸（行距 12）。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-size"
			p.Controller = tbController("size")
			p.Width = 600
			p.Size = "middle"
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			return tbTracked("size", kit.Table(p))
		}},
		{ID: "narrow", Title: "窄表格", Note: "官方 narrow：窄容器自动列宽。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-narrow"
			p.Controller = tbController("narrow")
			p.Width = 300
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 100},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 60, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address"},
			}
			p.Rows = tbUserRows()
			return tbTracked("narrow", kit.Table(p))
		}},
		{ID: "head", Title: "标题和页脚", Note: "官方 head：Title/Footer 文本段。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-head"
			p.Controller = tbController("head")
			p.Width = 600
			p.Title = "Here is complex header"
			p.Footer = "Here is footer"
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 150},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address"},
			}
			p.Rows = tbUserRows()
			return tbTracked("head", kit.Table(p))
		}},
		{ID: "column-defaults", Title: "统一列配置", Note: "官方 columnDefaults：三列统一居中（桌面等价显式列）。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-column-defaults"
			p.Controller = tbController("column-defaults")
			p.Width = 600
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 180, Align: "center"},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 90, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Align: "center"},
			}
			p.Rows = tbUserRows()
			return tbTracked("column-defaults", kit.Table(p))
		}},
		{ID: "custom-empty", Title: "自定义空状态", Note: "官方 custom-empty：空数据 + 自定义文案。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-custom-empty"
			p.Controller = tbController("custom-empty")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = nil
			ep := kit.DefaultEmptyProps()
			ep.Description = "Nothing here"
			p.EmptyWidget = kit.Empty(ep)
			return tbTracked("custom-empty", kit.Table(p))
		}},
		{ID: "auto-height", Title: "自动高度", Note: "官方 auto-height：scroll.y=200 表体滚动。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-auto-height"
			p.Controller = tbController("auto-height")
			p.Width = 600
			p.Scroll.Y = 200
			p.Columns = tbBaseColumns()
			p.Rows = tbManyRows(20)
			return tbTracked("auto-height", kit.Table(p))
		}},
		{ID: "pagination", Title: "分页设置", Note: "官方 pagination：每页 2 条 + 条数切换。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-pagination"
			p.Controller = tbController("pagination")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbManyRows(7)
			p.Pagination = &kit.TablePagination{Enabled: true, PageSize: 2, PageSizeOptions: []int{2, 5, 10}, ShowSizeChanger: true}
			return tbTracked("pagination", kit.Table(p))
		}},
		{ID: "pagination-position", Title: "分页多位置", Note: "官方 pagination.position：topLeft + bottomRight 同页双分页。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-pagination-position"
			p.Controller = tbController("pagination-position")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbManyRows(7)
			p.Pagination = &kit.TablePagination{
				Enabled: true, PageSize: 2,
				Position: []string{kit.TablePaginationTopLeft, kit.TablePaginationBottomRight},
			}
			return tbTracked("pagination-position", kit.Table(p))
		}},
		{ID: "summary", Title: "总结栏", Note: "官方 summary：底行汇总（年龄合计）。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-summary"
			p.Controller = tbController("summary")
			p.Width = 600
			p.Columns = tbBaseColumns()
			p.Rows = tbUserRows()
			p.Summary = func(rows []map[string]any) kit.Widget {
				total := 0.0
				for _, row := range rows {
					if n, ok := row["age"].(float64); ok {
						total += n
					}
				}
				return kit.RowSpacing(0,
					kit.SizedBox(180, 0, kit.Text("Total Age", kit.TextSize(14), kit.TextWeight(600))),
					kit.SizedBox(90, 0, kit.Text(fmt.Sprintf("%.0f", total), kit.TextSize(14), kit.TextWeight(600))),
					kit.Text("", kit.TextSize(14)))
			}
			return tbTracked("summary", kit.Table(p))
		}},
		{ID: "ellipsis", Title: "单元格自动省略", Note: "官方 ellipsis：长文本单行省略。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-ellipsis"
			p.Controller = tbController("ellipsis")
			p.Width = 600
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 120, Ellipsis: true},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 80, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Width: 160, Ellipsis: true},
			}
			p.Rows = []map[string]any{
				{"key": "1", "name": "John Brown with a very long name tail", "age": 32.0, "address": "New York No. 1 Lake Park, a long address line for ellipsis"},
				{"key": "2", "name": "Jim Green", "age": 42.0, "address": "London No. 1 Lake Park"},
			}
			return tbTracked("ellipsis", kit.Table(p))
		}},
		{ID: "tree-table-ellipsis", Title: "树形数据省略", Note: "官方 tree-table-ellipsis：树数据 + 省略。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-tree-table-ellipsis"
			p.Controller = tbController("tree-table-ellipsis")
			p.Width = 600
			p.Columns = []kit.TableColumn{
				{Key: "name", Title: "Name", DataIndex: "name", Width: 220, Ellipsis: true},
				{Key: "age", Title: "Age", DataIndex: "age", Width: 80, Align: "center"},
				{Key: "address", Title: "Address", DataIndex: "address", Width: 180, Ellipsis: true},
			}
			p.Rows = tbTreeRows()
			return tbTracked("tree-table-ellipsis", kit.Table(p))
		}},
		{ID: "measure-row-render", Title: "测量行渲染", Note: "官方 measure-row-render：10 窄列测量行。", Build: func(ctx kit.BuildContext, refresh func()) kit.Widget {
			p := kit.DefaultTableProps()
			p.TrackID = "tb-measure-row-render"
			p.Controller = tbController("measure-row-render")
			p.Width = 600
			var cols []kit.TableColumn
			for i := 0; i < 10; i++ {
				cols = append(cols, kit.TableColumn{Key: fmt.Sprintf("c%d", i), Title: fmt.Sprintf("C%d", i),
					DataIndex: fmt.Sprintf("c%d", i), Width: 60, Align: "center"})
			}
			p.Columns = cols
			var rows []map[string]any
			for r := 0; r < 5; r++ {
				row := map[string]any{"key": fmt.Sprintf("r%d", r)}
				for i := 0; i < 10; i++ {
					row[fmt.Sprintf("c%d", i)] = fmt.Sprintf("%d-%d", r, i)
				}
				rows = append(rows, row)
			}
			p.Rows = rows
			return tbTracked("measure-row-render", kit.Table(p))
		}},
	}
}
