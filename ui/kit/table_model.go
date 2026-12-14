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

// table_model.go — Table 数据状态机：列布局/树展平/筛选/多列排序/分页/
// 行选择/展开/行宽。纯逻辑（无渲染），由 Window 层单测钉死。

import (
	"sort"
	"strconv"
	"strings"

	"github.com/energye/gpui/ui/kit/internal/prim"
	"github.com/energye/gpui/ui/theme"
)

// tableLeaf is one visible leaf column with resolved geometry.
type tableLeaf struct {
	col        TableColumn
	key        string // column key（空则用 dataIndex）
	width      float64
	x          float64
	fixed      string
	groupTitle string
	group      bool // 分组子列（第二行表头）
	selCol     bool // 选择列
	expandCol  bool // 展开列
	dragCol    bool // 拖拽手柄列
}

// tableRowView is one rendered row after tree/filter/sort/page.
type tableRowView struct {
	Key         string
	Data        map[string]any
	Display     map[string]any
	Index       int // 当前页内序号
	Abs         int // 全量可见序
	Level       int
	HasChildren bool
	Expanded    bool
	Extent      float64
}

// tableCellSpan is one cell's resolved span（1/1 = 普通单元格）.
type tableCellSpan struct {
	RowSpan int
	ColSpan int
	Covered bool
}

// tableModel is one build's immutable snapshot.
type tableModel struct {
	leaves      []tableLeaf
	headerRows  int
	contentW    float64
	rows        []tableRowView
	totalRows   int // 过滤排序后总数（分页前）
	extents     []float64
	offsets     []float64
	selKeys     map[string]bool
	selOrder    []string
	showHeader  bool
	expandColOn bool
	selColOn    bool
	headerH     float64
	bodyExtent  float64
	spans       [][]tableCellSpan
}

type tableSortEntry struct {
	key   string
	order string
	seq   int
}

func tablePathGet(row map[string]any, path string) any {
	if path == "" {
		return nil
	}
	cur := any(row)
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[seg]
	}
	return cur
}

func tableValueString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case int:
		return strconv.Itoa(x)
	}
	return ""
}

func tableRowKeyFn(p TableProps) func(map[string]any, int) string {
	return func(row map[string]any, idx int) string {
		if p.RowKey != nil {
			if k := p.RowKey(row); k != "" {
				return k
			}
		}
		if k := tableValueString(row["key"]); k != "" {
			return k
		}
		return strconv.Itoa(idx)
	}
}

func tableResponsiveOK(resp []string, breakpoint string) bool {
	if len(resp) == 0 {
		return true
	}
	for _, r := range resp {
		if r == breakpoint {
			return true
		}
	}
	return false
}

// buildLayout flattens grouped columns into leaves + computes widths.
// ctx 供 auto 布局测量列内容宽（fixed 布局不测量）。
func (s *tableState) buildLayout(ctx ScopeCtx, r TableResolved) ([]tableLeaf, int, float64, bool, bool, bool) {
	p := s.props
	showHeader := TableShowHeader(p)
	expandCol := p.Expandable != nil && p.Expandable.ExpandedRowRender != nil
	if p.Expandable != nil && p.Expandable.ShowExpandColumn != nil {
		expandCol = *p.Expandable.ShowExpandColumn
	}
	selCol := p.RowSelection != nil
	leaves := make([]tableLeaf, 0, len(p.Columns)+2)
	selW, selFixed := r.SelectionW, ""
	if p.RowSelection != nil {
		if p.RowSelection.ColumnWidth > 0 {
			selW = p.RowSelection.ColumnWidth
		}
		selFixed = p.RowSelection.ColumnFixed
	}
	if selCol {
		leaves = append(leaves, tableLeaf{key: "__selection__", width: selW, selCol: true, fixed: selFixed})
	}
	expW, expFixed := r.SelectionW, ""
	if p.Expandable != nil {
		if p.Expandable.ColumnWidth > 0 {
			expW = p.Expandable.ColumnWidth
		}
		expFixed = p.Expandable.ColumnFixed
	}
	if expandCol {
		leaves = append(leaves, tableLeaf{key: "__expand__", width: expW, expandCol: true, fixed: expFixed})
	}
	if p.DragSorting {
		leaves = append(leaves, tableLeaf{key: "__drag__", width: 40, dragCol: true})
	}
	var walk func(cols []TableColumn, group string, grouped bool)
	walk = func(cols []TableColumn, group string, grouped bool) {
		for _, c := range cols {
			if c.Hidden || !tableResponsiveOK(c.Responsive, p.Breakpoint) {
				continue
			}
			key := c.Key
			if key == "" {
				key = c.DataIndex
			}
			if len(c.Children) > 0 {
				g := c.Title
				walk(c.Children, g, true)
				continue
			}
			leaves = append(leaves, tableLeaf{col: c, key: key, fixed: c.Fixed, groupTitle: group, group: grouped})
		}
	}
	walk(p.Columns, "", false)
	// widths: explicit first; remaining distributed over unspecified leaves.
	totalW := p.Scroll.X
	if totalW <= 0 {
		totalW = FormWidthOfTable(p)
	}
	autoLayout := p.TableLayout == "auto"
	explicit := 0.0
	auto := 0
	for i := range leaves {
		if leaves[i].width > 0 {
			explicit += leaves[i].width
			continue
		}
		if leaves[i].col.Width > 0 {
			leaves[i].width = leaves[i].col.Width
			explicit += leaves[i].width
			continue
		}
		// auto 布局：测量列内容宽（表头标题 + 各行单元格文本）作为列宽。
		if autoLayout && leaves[i].col.Key != "" {
			leaves[i].width = tableAutoColWidth(ctx, r, leaves[i].col, p.Rows)
			explicit += leaves[i].width
			continue
		}
		auto++
	}
	if auto > 0 {
		remain := totalW - explicit
		if remain < float64(auto)*40 {
			remain = float64(auto) * 40
		}
		w := remain / float64(auto)
		for i := range leaves {
			if leaves[i].width <= 0 {
				leaves[i].width = w
			}
		}
	}
	contentW := 0.0
	for i := range leaves {
		if leaves[i].col.MinWidth > 0 && leaves[i].width < leaves[i].col.MinWidth {
			leaves[i].width = leaves[i].col.MinWidth
		}
		leaves[i].x = contentW
		contentW += leaves[i].width
	}
	if p.Scroll.X > contentW {
		contentW = p.Scroll.X
	}
	headerRows := 1
	for _, l := range leaves {
		if l.group && headerRows < 2 {
			headerRows = 2
		}
	}
	return leaves, headerRows, contentW, showHeader, expandCol, selCol
}

// tableAutoColWidth 测量一列的内容宽（表头标题 + 各行单元格文本），取最大
// 并加内距、兜底最小宽（官方 tableLayout=auto 等价）。
func tableAutoColWidth(ctx ScopeCtx, r TableResolved, col TableColumn, rows []map[string]any) float64 {
	face := ctx.Face
	seed := ctx.Theme
	measure := func(s string) float64 {
		if s == "" {
			return 0
		}
		lbl := prim.NewLabel(prim.LabelProps{
			Text:  s,
			Style: prim.TextStyle{FontSize: r.FontSize, Weight: 400},
			Seed:  seed,
			Face:  face,
		})
		return lbl.MeasureWidth(s)
	}
	w := measure(col.Title)
	for _, row := range rows {
		v := tablePathGet(row, col.DataIndex)
		if tw := measure(tableValueString(v)); tw > w {
			w = tw
		}
	}
	minW := col.MinWidth
	if minW <= 0 {
		minW = 40
	}
	need := w + 2*r.CellPadInline
	if need < minW {
		need = minW
	}
	return need
}

// FormWidthOfTable resolves the table width（默认 900）.
func FormWidthOfTable(p TableProps) float64 {
	if p.Width > 0 {
		return p.Width
	}
	return 900
}

// ---- state mutations ----

func (s *tableState) sortEntries(leaves []tableLeaf) []tableSortEntry {
	// controlled: any column SortOrder set.
	controlled := false
	for _, l := range leaves {
		if l.col.SortOrder != "" {
			controlled = true
			break
		}
	}
	if controlled {
		var out []tableSortEntry
		for _, l := range leaves {
			if l.col.SortOrder != "" {
				out = append(out, tableSortEntry{key: l.key, order: l.col.SortOrder})
			}
		}
		return out
	}
	out := make([]tableSortEntry, 0, len(s.sort))
	for _, e := range s.sort {
		if e.order != "" {
			out = append(out, *e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].seq < out[j].seq })
	return out
}

func (s *tableState) toggleSort(l tableLeaf) {
	p := s.props
	dirs := l.col.SortDirections
	if len(dirs) == 0 {
		dirs = p.SortDirections
	}
	if len(dirs) == 0 {
		dirs = []string{"ascend", "descend"}
	}
	cur := ""
	if e, ok := s.sort[l.key]; ok {
		cur = e.order
	}
	next := ""
	switch cur {
	case "":
		next = dirs[0]
	default:
		idx := -1
		for i, d := range dirs {
			if d == cur {
				idx = i
				break
			}
		}
		if idx >= 0 && idx+1 < len(dirs) {
			next = dirs[idx+1]
		}
	}
	s.sortSeq++
	s.sort[l.key] = &tableSortEntry{key: l.key, order: next, seq: s.sortSeq}
	if p.OnSorterChange != nil {
		entries := make([]tableSortEntry, 0, len(s.sort))
		for _, e := range s.sort {
			if e.order != "" {
				entries = append(entries, *e)
			}
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].seq < entries[j].seq })
		st := TableSorterState{}
		if len(entries) > 0 {
			st.ColumnKey, st.Order = entries[len(entries)-1].key, entries[len(entries)-1].order
			for _, e := range entries {
				st.Multi = append(st.Multi, TableSorterState{ColumnKey: e.key, Order: e.order})
			}
		}
		p.OnSorterChange(st)
	}
	s.fireChange()
	s.requestWake()
}

func (s *tableState) filterValues(l tableLeaf) []string {
	if l.col.FilteredValueSet {
		return l.col.FilteredValue
	}
	return s.filters[l.key]
}

func (s *tableState) setFilterValues(key string, vals []string) {
	s.filters[key] = vals
	if s.props.OnFilterChange != nil {
		all := map[string][]string{}
		for k, v := range s.filters {
			if len(v) > 0 {
				all[k] = v
			}
		}
		s.props.OnFilterChange(all)
	}
	s.fireChange()
	s.requestWake()
}

func (s *tableState) fireChange() {
	p := s.props
	if p.OnChange == nil {
		return
	}
	filters := map[string][]string{}
	for _, l := range s.model.leaves {
		vals := s.filterValues(l)
		if len(vals) > 0 {
			filters[l.key] = vals
		}
	}
	page := s.currentPage()
	ps := s.pageSize()
	p.OnChange(TablePaginationState{Current: page, PageSize: ps, Total: s.model.totalRows}, filters,
		TableSorterState{})
}

func (s *tableState) currentPage() int {
	if s.props.Pagination != nil && s.props.Pagination.Current > 0 {
		return s.props.Pagination.Current
	}
	if s.page <= 0 {
		s.page = 1
	}
	return s.page
}

func (s *tableState) pageSize() int {
	if s.props.Pagination != nil && s.props.Pagination.PageSize > 0 {
		return s.props.Pagination.PageSize
	}
	if s.pageSizeVal <= 0 {
		s.pageSizeVal = 10
	}
	return s.pageSizeVal
}

func (s *tableState) setPage(page, size int) {
	controlled := s.props.Pagination != nil && s.props.Pagination.Current > 0
	if size > 0 {
		s.pageSizeVal = size
	}
	if !controlled {
		if page <= 0 {
			page = 1
		}
		s.page = page
	}
	if s.props.Pagination != nil && s.props.Pagination.OnChange != nil {
		s.props.Pagination.OnChange(page, s.pageSize())
	}
	s.fireChange()
	s.requestWake()
}

func (s *tableState) selKey(row map[string]any, idx int) string {
	return tableRowKeyFn(s.props)(row, idx)
}

func (s *tableState) isSelected(key string) bool {
	if s.props.RowSelection != nil && s.props.RowSelection.SelectedRowKeysSet {
		for _, k := range s.props.RowSelection.SelectedRowKeys {
			if k == key {
				return true
			}
		}
		return false
	}
	return s.selected[key]
}

func (s *tableState) toggleRow(row map[string]any, idx int, selected bool) {
	p := s.props
	if p.RowSelection == nil {
		return
	}
	key := s.selKey(row, idx)
	controlled := p.RowSelection.SelectedRowKeysSet
	if !controlled {
		if selected {
			s.selected[key] = true
			s.selectedOrder = append(s.selectedOrder, key)
		} else {
			delete(s.selected, key)
			for i, k := range s.selectedOrder {
				if k == key {
					s.selectedOrder = append(s.selectedOrder[:i], s.selectedOrder[i+1:]...)
					break
				}
			}
		}
	}
	keys := s.selectedKeys()
	rows := s.selectedRows()
	if p.RowSelection.OnSelect != nil {
		p.RowSelection.OnSelect(row, selected, rows)
	}
	if p.RowSelection.OnChange != nil {
		p.RowSelection.OnChange(keys, rows)
	}
	s.requestWake()
}

func (s *tableState) selectedKeys() []string {
	if s.props.RowSelection == nil {
		return nil
	}
	if s.props.RowSelection.SelectedRowKeysSet {
		return append([]string{}, s.props.RowSelection.SelectedRowKeys...)
	}
	return append([]string{}, s.selectedOrder...)
}

func (s *tableState) selectedRows() []map[string]any {
	var out []map[string]any
	for _, rv := range s.model.rows {
		if s.isSelected(rv.Key) {
			out = append(out, rv.Data)
		}
	}
	return out
}

func (s *tableState) toggleAll(selected bool) {
	p := s.props
	if p.RowSelection == nil {
		return
	}
	controlled := p.RowSelection.SelectedRowKeysSet
	var changed []map[string]any
	for i, rv := range s.model.rows {
		if cb := p.RowSelection.GetCheckboxProps; cb != nil && cb(rv.Data).Disabled {
			continue
		}
		// checkStrictly：树表全选跳过父行（父子选择独立）。
		if p.RowSelection.CheckStrictly && rv.HasChildren {
			continue
		}
		if !controlled {
			if selected {
				s.selected[rv.Key] = true
				found := false
				for _, k := range s.selectedOrder {
					if k == rv.Key {
						found = true
						break
					}
				}
				if !found {
					s.selectedOrder = append(s.selectedOrder, rv.Key)
				}
			} else {
				delete(s.selected, rv.Key)
				for j, k := range s.selectedOrder {
					if k == rv.Key {
						s.selectedOrder = append(s.selectedOrder[:j], s.selectedOrder[j+1:]...)
						break
					}
				}
			}
		}
		changed = append(changed, rv.Data)
		_ = i
	}
	keys := s.selectedKeys()
	rows := s.selectedRows()
	if p.RowSelection.OnSelectAll != nil {
		p.RowSelection.OnSelectAll(selected, rows, changed)
	}
	if p.RowSelection.OnChange != nil {
		p.RowSelection.OnChange(keys, rows)
	}
	s.requestWake()
}

func (s *tableState) isExpanded(key string) bool {
	if s.props.Expandable != nil && s.props.Expandable.ExpandedRowKeysSet {
		for _, k := range s.props.Expandable.ExpandedRowKeys {
			if k == key {
				return true
			}
		}
		return false
	}
	return s.expanded[key]
}

func (s *tableState) toggleExpand(row map[string]any, idx int, expanded bool) {
	p := s.props
	if p.Expandable == nil {
		return
	}
	key := s.selKey(row, idx)
	controlled := p.Expandable.ExpandedRowKeysSet
	if !controlled {
		if expanded {
			s.expanded[key] = true
		} else {
			delete(s.expanded, key)
		}
	}
	if p.Expandable.OnExpand != nil {
		p.Expandable.OnExpand(expanded, row)
	}
	if p.Expandable.OnExpandedRowsChange != nil {
		var keys []string
		if controlled {
			keys = append(keys, p.Expandable.ExpandedRowKeys...)
		} else {
			for k := range s.expanded {
				keys = append(keys, k)
			}
		}
		p.Expandable.OnExpandedRowsChange(keys)
	}
	s.requestWake()
}

// expandChildrenName resolves the tree-children field name（官方
// childrenColumnName，默认 "children"）。
func expandChildrenName(p TableProps) string {
	if p.Expandable != nil && p.Expandable.ChildrenColumnName != "" {
		return p.Expandable.ChildrenColumnName
	}
	return "children"
}

// tableHasChildren reports row children.
func tableRowChildren(row map[string]any, name string) []map[string]any {
	if v, ok := row[name].([]map[string]any); ok {
		return v
	}
	if v, ok := row[name].([]any); ok {
		out := make([]map[string]any, 0, len(v))
		for _, x := range v {
			if m, ok := x.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}

// buildModel runs the pipeline.
func (s *tableState) buildModel(ctx ScopeCtx, r TableResolved) {
	p := s.props
	leaves, headerRows, contentW, showHeader, expandCol, selCol := s.buildLayout(ctx, r)
	s.model = tableModel{
		leaves: leaves, headerRows: headerRows, contentW: contentW,
		showHeader: showHeader, expandColOn: expandCol, selColOn: selCol,
	}
	// init state containers.
	if s.sort == nil {
		s.sort = map[string]*tableSortEntry{}
	}
	if s.filters == nil {
		s.filters = map[string][]string{}
	}
	if s.selected == nil {
		s.selected = map[string]bool{}
	}
	if s.expanded == nil {
		s.expanded = map[string]bool{}
	}
	if s.edits == nil {
		s.edits = map[string]map[string]any{}
	}
	if p.RowSelection != nil && !p.RowSelection.SelectedRowKeysSet && !s.selInit {
		for _, k := range p.RowSelection.DefaultSelectedRowKeys {
			s.selected[k] = true
			s.selectedOrder = append(s.selectedOrder, k)
		}
		s.selInit = true
	}
	if p.Expandable != nil && !p.Expandable.ExpandedRowKeysSet && !s.expandInit {
		if p.Expandable.DefaultExpandAllRows {
			var mark func(rows []map[string]any)
			mark = func(rows []map[string]any) {
				for i, row := range rows {
					if len(tableRowChildren(row, expandChildrenName(p))) == 0 {
						continue
					}
					s.expanded[tableRowKeyFn(p)(row, i)] = true
					mark(tableRowChildren(row, expandChildrenName(p)))
				}
			}
			mark(p.Rows)
		}
		for _, k := range p.Expandable.DefaultExpandedRowKeys {
			s.expanded[k] = true
		}
		s.expandInit = true
	}

	// 1) flatten rows (tree) with filter.
	keyFn := tableRowKeyFn(p)
	var visible []tableRowView
	var walk func(rows []map[string]any, level int)
	walk = func(rows []map[string]any, level int) {
		for i, row := range rows {
			display := row
			key := keyFn(row, i)
			if ov, ok := s.edits[key]; ok {
				merged := map[string]any{}
				for k, v := range row {
					merged[k] = v
				}
				for k, v := range ov {
					merged[k] = v
				}
				display = merged
			}
			if !s.rowPassesFilters(display) {
				continue
			}
			children := tableRowChildren(row, expandChildrenName(p))
			expandableRow := len(children) > 0
			if !expandableRow && p.Expandable != nil && p.Expandable.ExpandedRowRender != nil {
				if p.Expandable.RowExpandable == nil || p.Expandable.RowExpandable(row) {
					expandableRow = true
				}
			}
			expanded := expandableRow && s.isExpanded(key)
			extent := r.RowExtent
			if expanded && p.Expandable != nil {
				extent += p.Expandable.ExpandedExtraHeight
			}
			visible = append(visible, tableRowView{Key: key, Data: row, Display: display, Level: level,
				HasChildren: expandableRow, Expanded: expanded, Extent: extent})
			if expanded {
				walk(children, level+1)
			}
		}
	}
	walk(p.Rows, 0)

	// 2) sorting（多列按 priority）。
	entries := s.sortEntries(leaves)
	if len(entries) > 0 {
		colByKey := map[string]TableColumn{}
		for _, l := range leaves {
			colByKey[l.key] = l.col
		}
		sort.SliceStable(visible, func(i, j int) bool {
			a, b := visible[i].Display, visible[j].Display
			for _, e := range entries {
				col := colByKey[e.key]
				if col.Sorter == nil {
					continue
				}
				c := col.Sorter(a, b)
				if c == 0 {
					continue
				}
				if e.order == "descend" {
					c = -c
				}
				return c < 0
			}
			return false
		})
	}
	// preserveSelectedRowKeys=false：选中键不在当前数据集内即丢弃（官方语义）。
	if p.RowSelection != nil && !p.RowSelection.PreserveSelectedRowKeys && !p.RowSelection.SelectedRowKeysSet {
		alive := map[string]bool{}
		for _, rv := range visible {
			alive[rv.Key] = true
		}
		for k := range s.selected {
			if !alive[k] {
				delete(s.selected, k)
			}
		}
		s.selectedOrder = s.selectedOrder[:0]
		for k := range s.selected {
			s.selectedOrder = append(s.selectedOrder, k)
		}
	}
	s.model.totalRows = len(visible)

	// 3) pagination.
	if p.Pagination != nil && p.Pagination.Enabled {
		size := s.pageSize()
		total := len(visible)
		pages := (total + size - 1) / size
		if pages < 1 {
			pages = 1
		}
		page := s.currentPage()
		if page > pages {
			page = pages
			if !(p.Pagination.Current > 0) {
				s.page = page
			}
		}
		start := (page - 1) * size
		end := start + size
		if start > total {
			start = total
		}
		if end > total {
			end = total
		}
		visible = visible[start:end]
	}
	for i := range visible {
		visible[i].Index = i
		visible[i].Abs = i
	}
	s.model.rows = visible
	s.model.selKeys = map[string]bool{}
	s.model.selOrder = s.selectedKeys()
	for _, k := range s.model.selOrder {
		s.model.selKeys[k] = true
	}
	// extents/offsets（虚拟滚动用）。
	s.model.extents = make([]float64, len(visible))
	s.model.offsets = make([]float64, len(visible))
	off := 0.0
	for i, rv := range visible {
		s.model.extents[i] = rv.Extent
		s.model.offsets[i] = off
		off += rv.Extent
	}
	s.model.bodyExtent = off
	s.model.headerH = float64(headerRows) * r.RowExtent
	// cell spans（官方 onCell colSpan/rowSpan；covered 标记被合并覆盖的格）。
	spans := make([][]tableCellSpan, len(visible))
	for i := range spans {
		spans[i] = make([]tableCellSpan, len(leaves))
		for j := range spans[i] {
			spans[i][j] = tableCellSpan{RowSpan: 1, ColSpan: 1}
		}
	}
	for i := range visible {
		for j := range leaves {
			l := leaves[j]
			if l.selCol || l.expandCol || l.dragCol {
				continue
			}
			// 单元格修饰：OnCell 优先，回退 ColSpan/RowSpan 函数。
			colSpan, rowSpan := 1, 1
			if l.col.OnCell != nil {
				m := l.col.OnCell(visible[i].Display, i)
				colSpan, rowSpan = m.ColSpan, m.RowSpan
			}
			if colSpan <= 1 && l.col.ColSpan != nil {
				if n := l.col.ColSpan(visible[i].Display, i); n > 1 {
					colSpan = n
				}
			}
			if rowSpan <= 1 && l.col.RowSpan != nil {
				if n := l.col.RowSpan(visible[i].Display, i); n > 1 {
					rowSpan = n
				}
			}
			spans[i][j].ColSpan = colSpan
			spans[i][j].RowSpan = rowSpan
			if colSpan > 1 {
				for k := 1; k < colSpan && j+k < len(leaves); k++ {
					spans[i][j+k].Covered = true
				}
			}
			if rowSpan > 1 {
				for k := 1; k < rowSpan && i+k < len(visible); k++ {
					if j < len(spans[i+k]) {
						spans[i+k][j].Covered = true
					}
				}
			}
		}
	}
	s.model.spans = spans
}

// isTreeExpanded / toggleTree drive tree-data rows（与 expandable 共用 expanded map）.
func (s *tableState) isTreeExpanded(key string) bool { return s.expanded[key] }

func (s *tableState) toggleTree(row map[string]any, idx int) {
	key := s.selKey(row, idx)
	if s.expanded[key] {
		delete(s.expanded, key)
	} else {
		s.expanded[key] = true
	}
	s.requestWake()
}

func (s *tableState) rowPassesFilters(row map[string]any) bool {
	for _, l := range s.model.leaves {
		if l.selCol || l.expandCol || l.dragCol {
			continue
		}
		vals := s.filterValues(l)
		if len(vals) == 0 {
			continue
		}
		hit := false
		for _, want := range vals {
			if l.col.OnFilter != nil {
				if l.col.OnFilter(tablePathGet(row, l.col.DataIndex), row) {
					hit = true
				}
			} else if tableValueString(tablePathGet(row, l.col.DataIndex)) == want {
				hit = true
			}
			if hit {
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

// TableController exposes read state + a few control verbs（facts/demo 方法调用）.
type TableController struct {
	state *tableState
}

// SelectedKeys returns the current selection.
func (c *TableController) SelectedKeys() []string {
	if c == nil || c.state == nil {
		return nil
	}
	return c.state.selectedKeys()
}

// CurrentPage returns the pagination page.
func (c *TableController) CurrentPage() int {
	if c == nil || c.state == nil {
		return 1
	}
	return c.state.currentPage()
}

// PageSize returns the pagination size.
func (c *TableController) PageSize() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.pageSize()
}

// VisibleRows returns the paginated visible row count.
func (c *TableController) VisibleRows() int {
	if c == nil || c.state == nil {
		return 0
	}
	return len(c.state.model.rows)
}

// TotalRows returns the filtered/sorted total (before pagination).
func (c *TableController) TotalRows() int {
	if c == nil || c.state == nil {
		return 0
	}
	return c.state.model.totalRows
}

// ActiveSorters lists the active sort keys in priority order.
func (c *TableController) ActiveSorters() []string {
	if c == nil || c.state == nil {
		return nil
	}
	var out []string
	for _, e := range c.state.sortEntries(c.state.model.leaves) {
		if e.order != "" {
			out = append(out, e.key+"="+e.order)
		}
	}
	return out
}

// ActiveFilters lists active filters（columnKey -> values）.
func (c *TableController) ActiveFilters() map[string][]string {
	out := map[string][]string{}
	if c == nil || c.state == nil {
		return out
	}
	for _, l := range c.state.model.leaves {
		if v := c.state.filterValues(l); len(v) > 0 {
			out[l.key] = append([]string{}, v...)
		}
	}
	return out
}

// ExpandedKeys lists expanded row keys（tree/expandable）.
func (c *TableController) ExpandedKeys() []string {
	if c == nil || c.state == nil {
		return nil
	}
	var out []string
	for k := range c.state.expanded {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// MountedRows reports the mounted virtual rows（虚拟化证据；无虚拟= visible）.
func (c *TableController) MountedRows() int {
	if c == nil || c.state == nil || c.state.window == nil {
		return c.VisibleRows()
	}
	return c.state.window.Mounted(len(c.state.model.rows))
}

// RowKeys lists the currently visible row keys in order.
func (c *TableController) RowKeys() []string {
	if c == nil || c.state == nil {
		return nil
	}
	out := make([]string, len(c.state.model.rows))
	for i, rv := range c.state.model.rows {
		out[i] = rv.Key
	}
	return out
}

// SetPage drives pagination（demo 方法调用）.
func (c *TableController) SetPage(page int) {
	if c == nil || c.state == nil {
		return
	}
	c.state.setPage(page, 0)
}

// SetFilter drives one column filter（demo 方法调用）.
func (c *TableController) SetFilter(key string, values []string) {
	if c == nil || c.state == nil {
		return
	}
	c.state.setFilterValues(key, values)
}

// ThemeColor alias unused guard.
var _ = theme.RGBA

// ScrollTop reports the body viewport vertical offset.
func (c *TableController) ScrollTop() float64 {
	if c == nil || c.state == nil || c.state.bodyVP == nil {
		return 0
	}
	return c.state.bodyVP.ScrollOffset().Y
}

// ScrollLeft reports the body viewport horizontal offset.
func (c *TableController) ScrollLeft() float64 {
	if c == nil || c.state == nil || c.state.bodyVP == nil {
		return 0
	}
	return c.state.bodyVP.ScrollOffset().X
}

// ScrollTo scrolls the body to a row/top offset（官方 TableRef scrollTo）.
func (c *TableController) ScrollTo(cfg TableScrollTo) {
	if c == nil || c.state == nil || c.state.bodyVP == nil {
		return
	}
	st := c.state
	rowH := st.res.RowExtent
	y := st.bodyVP.ScrollOffset().Y
	if cfg.TopSet {
		y = cfg.Top
	} else if cfg.Key != "" || cfg.IndexSet {
		idx := cfg.Index
		if cfg.Key != "" {
			for i, row := range st.model.rows {
				if row.Key == cfg.Key {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			return
		}
		y = float64(idx) * rowH
		if cfg.OffsetSet {
			y += cfg.Offset
		}
		if vh := st.bodyVP.Size().Height; vh > 0 {
			switch cfg.Align {
			case "center":
				y -= (vh - rowH) / 2
			case "end":
				y -= vh - rowH
			}
		}
	}
	if y < 0 {
		y = 0
	}
	maxY := st.model.bodyExtent - st.bodyVP.Size().Height
	if maxY < 0 {
		maxY = 0
	}
	if y > maxY {
		y = maxY
	}
	x := st.bodyVP.ScrollOffset().X
	st.bodyVP.SetScrollOffset(x, y)
	if st.headerVP != nil {
		st.headerVP.SetScrollOffset(x, 0)
	}
	st.requestWake()
}

// NativeElement is the typed table element handle（官方 nativeElement 的桌面
// 等价：引用即控制器本身）.
func (c *TableController) NativeElement() *TableController { return c }
