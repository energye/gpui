package kit

import (
	"testing"

	"github.com/energye/gpui/ui/theme"
)

func tableTestRows() []map[string]any {
	return []map[string]any{
		{"key": "1", "name": "John", "age": 32.0, "addr": "NY"},
		{"key": "2", "name": "Jim", "age": 42.0, "addr": "LDN"},
		{"key": "3", "name": "Joe", "age": 22.0, "addr": "NY"},
	}
}

func tableTestProps() TableProps {
	p := DefaultTableProps()
	p.Width = 600
	p.Columns = []TableColumn{
		{Key: "name", Title: "Name", DataIndex: "name", Width: 200, Sorter: func(a, b map[string]any) int {
			as, bs := a["name"].(string), b["name"].(string)
			if as < bs {
				return -1
			}
			if as > bs {
				return 1
			}
			return 0
		}},
		{Key: "age", Title: "Age", DataIndex: "age", Width: 100},
		{Key: "addr", Title: "Address", DataIndex: "addr"},
	}
	p.Rows = tableTestRows()
	return p
}

func TestTableModel_SortFilterPage(t *testing.T) {
	st := &tableState{props: tableTestProps()}
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if len(st.model.rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(st.model.rows))
	}
	// widths: 200 + 100 + auto(300) = 600
	if st.model.contentW != 600 {
		t.Fatalf("contentW = %v, want 600", st.model.contentW)
	}
	// sort name ascend.
	var leaf tableLeaf
	for _, l := range st.model.leaves {
		if l.key == "name" {
			leaf = l
		}
	}
	st.toggleSort(leaf)
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if got := st.model.rows[0].Display["name"]; got != "Jim" {
		t.Fatalf("sorted first = %v, want Jim", got)
	}
	// filter addr = NY.
	st.setFilterValues("addr", []string{"NY"})
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if st.model.totalRows != 2 {
		t.Fatalf("filtered total = %d, want 2", st.model.totalRows)
	}
	// 分页：每页 1 条。
	st.filters["addr"] = nil
	st.sort = map[string]*tableSortEntry{}
	pg := &TablePagination{Enabled: true, PageSize: 1}
	st.props.Pagination = pg
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if len(st.model.rows) != 1 || st.model.totalRows != 3 {
		t.Fatalf("page rows/total = %d/%d, want 1/3", len(st.model.rows), st.model.totalRows)
	}
	st.setPage(2, 0)
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if st.currentPage() != 2 || st.model.rows[0].Key != "2" {
		t.Fatalf("page2 = %v/%v", st.currentPage(), st.model.rows[0].Key)
	}
}

func TestTableModel_SelectionTreeSpans(t *testing.T) {
	p := tableTestProps()
	p.RowSelection = &TableRowSelection{Type: "checkbox"}
	st := &tableState{props: p}
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	st.toggleAll(true)
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if got := st.selectedKeys(); len(got) != 3 {
		t.Fatalf("selected = %v, want 3", got)
	}
	st.toggleRow(st.model.rows[0].Data, 0, false)
	if got := len(st.selectedKeys()); got != 2 {
		t.Fatalf("after deselect = %d, want 2", got)
	}

	// tree rows.
	tp := tableTestProps()
	tp.Rows = []map[string]any{
		{"key": "p1", "name": "Parent", "age": 1.0, "addr": "X", "children": []map[string]any{
			{"key": "c1", "name": "Child", "age": 2.0, "addr": "Y"},
		}},
	}
	ts := &tableState{props: tp}
	ts.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), ts.props))
	if len(ts.model.rows) != 1 {
		t.Fatalf("collapsed tree rows = %d, want 1", len(ts.model.rows))
	}
	ts.toggleTree(ts.model.rows[0].Data, 0)
	ts.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), ts.props))
	if len(ts.model.rows) != 2 || ts.model.rows[1].Level != 1 {
		t.Fatalf("expanded tree = %+v", ts.model.rows)
	}

	// 合并列。
	cp := tableTestProps()
	cp.Columns = []TableColumn{
		{Key: "name", Title: "Name", DataIndex: "name", Width: 100, ColSpan: func(map[string]any, int) int { return 2 }},
		{Key: "age", Title: "Age", DataIndex: "age", Width: 100},
		{Key: "addr", Title: "Addr", DataIndex: "addr"},
	}
	cs := &tableState{props: cp}
	cs.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), cs.props))
	if !cs.model.spans[0][1].Covered || cs.model.spans[0][0].ColSpan != 2 {
		t.Fatalf("colspan spans = %+v", cs.model.spans[0])
	}
}

// auto 布局：列宽按内容测量（表头+行文本），非均分。
func TestTableAutoLayoutWidths(t *testing.T) {
	st := &tableState{props: TableProps{
		TableLayout: "auto",
		Columns: []TableColumn{
			{Key: "a", DataIndex: "a", Title: "A"},
			{Key: "b", DataIndex: "b", Title: "B"},
		},
		Rows: []map[string]any{
			{"a": "short", "b": "a-much-longer-value"},
			{"a": "x", "b": "y"},
		},
	}}
	ctx := DefaultScopeCtx()
	r := ResolveTable(theme.DefaultTokens(), st.props)
	leaves, _, _, _, _, _ := st.buildLayout(ctx, r)
	var wa, wb float64
	for _, l := range leaves {
		if l.key == "a" {
			wa = l.width
		}
		if l.key == "b" {
			wb = l.width
		}
	}
	if wb <= wa {
		t.Fatalf("auto: longer column must be wider (a=%v b=%v)", wa, wb)
	}
}

// OnCell 修饰：colSpan/rowSpan 与 Align 生效。
func TestTableOnCellMods(t *testing.T) {
	st := &tableState{props: TableProps{
		Columns: []TableColumn{
			{Key: "a", DataIndex: "a", Title: "A",
				OnCell: func(row map[string]any, _ int) TableCellMods {
					return TableCellMods{ColSpan: 2, Align: "right"}
				}},
			{Key: "b", DataIndex: "b", Title: "B"},
		},
		Rows: []map[string]any{{"a": "x", "b": "y"}},
	}}
	st.buildModel(DefaultScopeCtx(), ResolveTable(theme.DefaultTokens(), st.props))
	if st.model.spans[0][0].ColSpan != 2 {
		t.Fatalf("onCell colSpan = %v want 2", st.model.spans[0][0].ColSpan)
	}
	if !st.model.spans[0][1].Covered {
		t.Fatal("colSpan 覆盖的下一格应标记 covered")
	}
}
