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

// table_props.go — Table 配置面（官方 TableProps + Column + ColumnGroup +
// rowSelection + expandable + scroll + pagination 的 Go 类型化面）。

// TableFilter is one filter menu entry（官方 filters[]）.
type TableFilter struct {
	Text  string
	Value string
	// Children 树形筛选子项（官方 filterMode=tree 的层级面）.
	Children []TableFilter
}

// TableColumn configures one column（官方 Column）.
// TableFilterDropdownProps is the typed DropdownProps subset for filters.
type TableFilterDropdownProps struct {
	// Placement: bottomLeft(default) | bottomRight | topLeft | topRight.
	Placement string
	// DropdownRender wraps the filter menu（官方 DropdownProps.dropdownRender）.
	DropdownRender func(menu Widget) Widget
}

type TableColumn struct {
	Key   string
	Title string
	// TitleWidget 自定义表头（优先于 Title）。
	TitleWidget Widget
	// DataIndex 取值路径（点路径 a.b）.
	DataIndex string
	// Width 显式列宽（0 = 均分剩余宽度）.
	Width float64
	// MinWidth 最小宽（0 = 不限）.
	MinWidth float64
	// Align left | center | right.
	Align string
	// Ellipsis 单行省略（官方 ellipsis）.
	Ellipsis              bool
	EllipsisCustomTooltip bool // DIFF: 自定义省略提示 builder 未接（挂差异）
	// Fixed left | right（固定列）.
	Fixed string
	// Hidden 隐藏列（官方 hidden）.
	Hidden bool
	// Responsive 断点列（官方 responsive，按 Table.Breakpoint 过滤）.
	Responsive []string
	// Render 自定义单元格（官方 render）.
	Render func(value any, row map[string]any, index int) Widget
	// Sorter 排序器（官方 sorter）。
	Sorter func(a, b map[string]any) int
	// SortOrder 受控排序方向 ascend | descend | "".
	SortOrder string
	// SortDirections 允许方向（默认 ascend/descend）.
	SortDirections []string
	// SortIcon custom sort icon names（官方 sortIcon；空=默认 caret）.
	SortIcon string
	// Filters 筛选菜单项（官方 filters）.
	Filters []TableFilter
	// FilteredValue 受控筛选值.
	FilteredValue    []string
	FilteredValueSet bool
	// FilterMultiple 多选筛选（默认 true）.
	FilterMultiple *bool
	// OnFilter 行过滤函数（官方 onFilter）.
	OnFilter func(value any, row map[string]any) bool
	// FilterMode: menu (default) | tree（官方 filterMode）.
	FilterMode string
	// FilterSearch 筛选面板带搜索框（官方 filterSearch）.
	FilterSearch bool
	// FilterSearchFunc 自定义搜索匹配（官方 filterSearch function 等价）.
	FilterSearchFunc func(input string, filter TableFilter) bool
	// FilterOnClose 关闭面板时应用当前勾选（官方 filterOnClose；nil=默认 true）.
	FilterOnClose *bool
	// ShowSorterTooltip 表头排序 tooltip（官方 showSorterTooltip；nil=默认 true）.
	ShowSorterTooltip *bool
	// SorterTooltipTarget: full-header (default) | sorter-icon.
	SorterTooltipTarget string
	// FilterDropdown 自定义筛选面板（官方 filterDropdown；nil = 默认勾选列表）.
	FilterDropdown func(fs TableFilterState) Widget
	// FilterDropdownProps 筛选下拉属性（官方 filterDropdownProps typed 子集）.
	FilterDropdownProps *TableFilterDropdownProps
	// FilterIcon 自定义筛选图标名（官方 filterIcon；空=filter）.
	FilterIcon string
	// ColSpan/RowSpan 单元格合并（官方 onCell 等价，按行返回）.
	ColSpan func(row map[string]any, index int) int
	RowSpan func(row map[string]any, index int) int
	// ShouldCellUpdate 单元格是否需重建（官方 shouldCellUpdate；返回 false=
	// 跳过该格内容更新，复用上帧）。
	ShouldCellUpdate func(value any, row map[string]any, col TableColumn) bool
	// OnCell 单元格级渲染控制（官方 onCell 等价：返回列合并/对齐等修饰）。
	OnCell func(row map[string]any, index int) TableCellMods
	// OnHeaderCell 表头单元格修饰（官方 onHeaderCell 等价）。
	OnHeaderCell func() TableCellMods
	// Children 列分组（官方 ColumnGroup）.
	Children []TableColumn
}

// TableCellMods 单元格级修饰（官方 onCell/onHeaderCell 返回值等价）。
type TableCellMods struct {
	ColSpan int
	RowSpan int
	Align   string
}

// TableSelection 自定义选择菜单项（官方 selections）。
type TableSelection struct {
	Label string
	Value string
}

// TableRowSelection configures row selection（官方 rowSelection）.
type TableRowSelection struct {
	Type                   string // checkbox（默认）| radio
	SelectedRowKeys        []string
	SelectedRowKeysSet     bool
	DefaultSelectedRowKeys []string
	// GetCheckboxProps 行勾选可用性（官方 getCheckboxProps）.
	GetCheckboxProps func(row map[string]any) TableCheckboxProps
	// PreserveSelectedRowKeys 保留跨页选中（官方 preserveSelectedRowKeys）.
	PreserveSelectedRowKeys bool
	// RenderCell custom checkbox column render（官方 renderCell）.
	RenderCell func(checked bool, row map[string]any, index int) Widget
	// HideSelectAll 隐藏全选（官方 hideSelectAll）.
	HideSelectAll bool
	// CheckStrictly 父子选择独立（官方 checkStrictly；树表）。
	CheckStrictly bool
	// 选择列定制（官方 columnTitle/columnWidth/fixed/align）.
	ColumnTitle string
	ColumnWidth float64
	ColumnFixed string
	Align       string
	// Selections 自定义选择菜单项（官方 selections）。
	Selections  []TableSelection
	OnChange    func(keys []string, rows []map[string]any)
	OnSelect    func(row map[string]any, selected bool, rows []map[string]any)
	OnSelectAll func(selected bool, rows []map[string]any, changed []map[string]any)
}

// TableCheckboxProps 行勾选可用性（官方 getCheckboxProps 返回值）.
type TableCheckboxProps struct {
	Disabled bool
}

// TableExpandable configures expandable rows（官方 expandable）.
type TableExpandable struct {
	ExpandedRowKeys        []string
	ExpandedRowKeysSet     bool
	DefaultExpandAllRows   bool
	DefaultExpandedRowKeys []string
	ExpandedRowRender      func(row map[string]any, index int) Widget
	// RowExpandable 行是否可展开（官方 rowExpandable）.
	RowExpandable func(row map[string]any) bool
	// ExpandedRowByClick 行点击展开（官方 expandRowByClick）.
	ExpandedRowByClick bool
	ShowExpandColumn   *bool
	// ExpandIcon custom expand icon（官方 expandIcon）.
	ExpandIcon func(expanded bool, row map[string]any, toggle func()) Widget
	// ExpandedExtraHeight 展开内容高度（桌面虚拟列表必需的显式度量；官方自动测高）。
	ExpandedExtraHeight float64
	// 展开列定制（官方 childrenColumnName/indentSize/expandedRowOffset/
	// expandedRowClassName/columnTitle/columnWidth/fixed）.
	ChildrenColumnName   string
	IndentSize           float64
	ExpandedRowOffset    float64
	ExpandedRowClassName func(row map[string]any) string
	ColumnTitle          string
	ColumnWidth          float64
	ColumnFixed          string
	OnExpand             func(expanded bool, row map[string]any)
	OnExpandedRowsChange func(keys []string)
}

// TableScroll configures scrolling（官方 scroll）.
type TableScroll struct {
	X       float64 // 内容宽（0 = 撑满容器）
	Y       float64 // 表体固定高度（0 = 自动高度）
	Virtual bool    // 虚拟滚动（需 Y>0）
}

// TablePagination configures the footer pagination（官方 pagination；false = 不显示）.
type TablePagination struct {
	Enabled bool
	// Position lists pagination placements (official pagination.position, at
	// most two: one top + one bottom). Empty defaults bottomRight.
	Position []string
	Current  int
	PageSize int
	// PageSizeOptions 每页条数选项.
	PageSizeOptions []int
	// ShowSizeChanger ShowQuickJumper ShowTotal.
	ShowSizeChanger bool
	ShowQuickJumper bool
	ShowTotal       bool
	OnChange        func(page, pageSize int)
}

// Table pagination placements (official topLeft/topCenter/topRight/bottom*).
const (
	TablePaginationTopLeft      = "topLeft"
	TablePaginationTopCenter    = "topCenter"
	TablePaginationTopRight     = "topRight"
	TablePaginationBottomLeft   = "bottomLeft"
	TablePaginationBottomCenter = "bottomCenter"
	TablePaginationBottomRight  = "bottomRight"
	TablePaginationTopStart     = "topStart"
	TablePaginationTopEnd       = "topEnd"
	TablePaginationBottomStart  = "bottomStart"
	TablePaginationBottomEnd    = "bottomEnd"
	TablePaginationNone         = "none"
)

// TableProps configures one antd Table（官方 112 行 API 面的桌面类型化子集）.
type TableProps struct {
	Columns      []TableColumn
	Rows         []map[string]any
	RowKey       func(row map[string]any) string
	RowClassName func(row map[string]any, index int) string
	OnRow        func(row map[string]any, index int) TableRowHandlers
	Bordered     bool
	// Size default | middle | small（官方 size）.
	Size    string
	Loading bool
	Title   string
	Footer  string
	// ShowHeader 是否显示表头（默认 true）.
	ShowHeader *bool
	// Sticky 页面滚动固定表头（官方 sticky）.
	Sticky bool
	// StickyOffset header sticky offset（官方 sticky.offsetHeader? typed minimal）.
	Scroll       TableScroll
	RowSelection *TableRowSelection
	Expandable   *TableExpandable
	Pagination   *TablePagination
	// ShowSorterTooltip 表头级排序提示开关（列级覆盖）.
	ShowSorterTooltip *bool
	// SorterTooltipTarget: full-header (default) | sorter-icon.
	SorterTooltipTarget string
	// Summary renders the summary row（官方 summary）.
	Summary func(rows []map[string]any) Widget
	// EmptyWidget 自定义空态（官方 locale.emptyText）.
	EmptyWidget Widget
	// Breakpoint 响应断点（responsive 列按此过滤）.
	Breakpoint string
	// RowHoverable 行 hover 背景（默认 true）.
	RowHoverable *bool
	// TableLayout fixed | auto（官方 tableLayout；桌面默认 fixed 列宽）.
	TableLayout string
	// OnChange sorting/filter/pagination 聚合回调（官方 onChange）.
	OnChange func(pagination TablePaginationState, filters map[string][]string, sorter TableSorterState)
	// OnSorterChange / OnFilterChange 分项回调.
	OnSorterChange func(sorter TableSorterState)
	OnFilterChange func(filters map[string][]string)
	// DragSorting 启用行拖拽排序手柄列（官方 dragSorting/dragSortingHandler）.
	DragSorting bool
	// OnRowDrag 行拖拽落位（官方 dragSorting；from→to 索引）.
	OnRowDrag func(from, to int)
	// OnColumnDrag 列拖拽落位（官方 dragColumnSorting；from→to 叶子列索引）.
	OnColumnDrag func(from, to int)
	// ColumnDefaults fills common column fields（官方 column 默认列配置）.
	ColumnDefaults *TableColumnDefaults
	// Locale overrides table copy（官方 locale）.
	Locale *TableLocale
	// SortDirections is the table-level default sort cycle（官方 sortDirections）.
	SortDirections []string
	// OnScroll reports the body viewport scroll offset（官方 onScroll）.
	OnScroll func(x, y float64)
	// ScrollToFirstRowOnChange scrolls body to top on page/sort/filter change.
	ScrollToFirstRowOnChange bool
	// Controller 外部表格实例（facts/方法调用；可选）.
	Controller *TableController
	// Width 表格宽度（自动高度布局与栅格宽度基准；默认 900）.
	Width   float64
	TrackID string
}

// TableColumnDefaults mirrors the official Table `column` partial config.
type TableColumnDefaults struct {
	Align               string
	Ellipsis            bool
	Width               float64
	MinWidth            float64
	Fixed               string
	SortDirections      []string
	ShowSorterTooltip   *bool
	SorterTooltipTarget string
	FilterMultiple      *bool
	FilterMode          string
	FilterSearch        bool
	FilterOnClose       *bool
}

// TableLocale is the typed official Table locale object.
type TableLocale struct {
	EmptyText               string
	FilterConfirm           string
	FilterReset             string
	FilterSearchPlaceholder string
	FilterEmptyText         string
	TriggerAsc              string
	TriggerDesc             string
	CancelSort              string
}

// TableScrollTo is the typed official TableRef scrollTo config.
type TableScrollTo struct {
	Index     int
	IndexSet  bool
	Key       string
	Top       float64
	TopSet    bool
	Offset    float64
	OffsetSet bool
	Align     string // start | center | end | nearest
}

// TableRowHandlers carries per-row事件（官方 onRow）.
type TableRowHandlers struct {
	OnClick func()
}

// TableSorterState is the sorter snapshot passed to callbacks.
type TableSorterState struct {
	ColumnKey string
	Order     string // ascend | descend | ""
	// Multi 多列排序时按优先序的全集.
	Multi []TableSorterState
}

// TablePaginationState is the pagination snapshot.
type TablePaginationState struct {
	Current  int
	PageSize int
	Total    int
}

// TableFilterState is handed to custom filter dropdown builders.
type TableFilterState struct {
	TrackID   string
	Column    *TableColumn
	Values    []string
	SetValues func(values []string)
	Confirm   func()
	Clear     func()
	Close     func()
	// Mode menu|tree（官方 filterMode）.
	Mode string
	// Search 筛选面板带搜索框（官方 filterSearch）.
	Search bool
	// SearchFunc 自定义搜索匹配（官方 filterSearch function 等价）.
	SearchFunc func(input string, filter TableFilter) bool
	// Locale carries the Table locale override for menu copy.
	Locale *TableLocale
	// OnClose 关闭时应用当前勾选（官方 filterOnClose，默认 true）.
	OnClose bool
	// SetCloseCommit lets the default menu install its commit-on-close hook
	// into the owning table (custom dropdowns may leave it nil).
	SetCloseCommit func(commit func())
}

// DefaultTableProps returns antd 6.5.1 aligned defaults.
func DefaultTableProps() TableProps {
	return TableProps{Size: "default", Width: 900}
}

// TableRowHoverable resolves row hover (default true).
func TableRowHoverable(p TableProps) bool {
	return p.RowHoverable == nil || *p.RowHoverable
}

// TableShowHeader resolves the header visibility (default true).
func TableShowHeader(p TableProps) bool {
	return p.ShowHeader == nil || *p.ShowHeader
}

// tableFilterMode resolves filterMode (default menu).
func tableFilterMode(col TableColumn) string {
	if col.FilterMode == "" {
		return "menu"
	}
	return col.FilterMode
}

// tableFilterOnClose resolves filterOnClose (default true).
func tableFilterOnClose(col TableColumn) bool {
	if col.FilterOnClose != nil {
		return *col.FilterOnClose
	}
	return true
}

// tableApplyColumnDefaults fills unset common fields（官方 column 默认配置）.
func tableApplyColumnDefaults(cols []TableColumn, d *TableColumnDefaults) []TableColumn {
	if d == nil {
		return cols
	}
	out := make([]TableColumn, len(cols))
	copy(out, cols)
	for i := range out {
		c := &out[i]
		if c.Align == "" {
			c.Align = d.Align
		}
		if !c.Ellipsis {
			c.Ellipsis = d.Ellipsis
		}
		if c.Width == 0 {
			c.Width = d.Width
		}
		if c.MinWidth == 0 {
			c.MinWidth = d.MinWidth
		}
		if c.Fixed == "" {
			c.Fixed = d.Fixed
		}
		if len(c.SortDirections) == 0 {
			c.SortDirections = append([]string{}, d.SortDirections...)
		}
		if c.ShowSorterTooltip == nil {
			c.ShowSorterTooltip = d.ShowSorterTooltip
		}
		if c.SorterTooltipTarget == "" {
			c.SorterTooltipTarget = d.SorterTooltipTarget
		}
		if c.FilterMultiple == nil {
			c.FilterMultiple = d.FilterMultiple
		}
		if c.FilterMode == "" {
			c.FilterMode = d.FilterMode
		}
		if !c.FilterSearch {
			c.FilterSearch = d.FilterSearch
		}
		if c.FilterOnClose == nil {
			c.FilterOnClose = d.FilterOnClose
		}
		if len(c.Children) > 0 {
			c.Children = tableApplyColumnDefaults(c.Children, d)
		}
	}
	return out
}

// TableLocaleText resolves one typed locale override, falling back to the
// scope locale table.
func TableLocaleText(scopeLocale string, loc *TableLocale, key string) string {
	if loc != nil {
		var v string
		switch key {
		case "Table.emptyText":
			v = loc.EmptyText
		case "Table.filterConfirm":
			v = loc.FilterConfirm
		case "Table.filterReset":
			v = loc.FilterReset
		case "Table.filterSearchPlaceholder":
			v = loc.FilterSearchPlaceholder
		case "Table.filterEmptyText":
			v = loc.FilterEmptyText
		case "Table.triggerAsc":
			v = loc.TriggerAsc
		case "Table.triggerDesc":
			v = loc.TriggerDesc
		case "Table.cancelSort":
			v = loc.CancelSort
		}
		if v != "" {
			return v
		}
	}
	return LocaleText(scopeLocale, key)
}
